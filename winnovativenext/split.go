package winnovativenext

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// PdfSplit extracts pages from a PDF document into new PDF documents: a range of pages, the pages
// selected by page ranges, the document split in parts of a given number of pages, or the
// document without some of its pages.
type PdfSplit struct {
	// Connection is the connection used for the requests of this object; nil means the package default.
	Connection *ServiceConnection
	// PdfDocumentInfo is the document information written to the produced documents.
	PdfDocumentInfo *PdfDocumentInfo
	// PdfSecurityOptions holds the encryption and permissions applied to the produced documents.
	PdfSecurityOptions *PdfSecurityOptions
	// PdfViewerPreferences holds the viewer preferences written to the produced documents.
	PdfViewerPreferences *ViewerPreferences

	source   []byte
	password string
	info     any
}

// NewPdfSplit creates a split of the PDF given as bytes; the password opens an encrypted one.
func NewPdfSplit(pdf []byte, password string) (*PdfSplit, error) {
	if len(pdf) == 0 {
		return nil, errors.New("the PDF data cannot be empty")
	}
	return &PdfSplit{PdfDocumentInfo: NewPdfDocumentInfo(), PdfSecurityOptions: NewPdfSecurityOptions(),
		PdfViewerPreferences: NewViewerPreferences(), source: pdf, password: password}, nil
}

// NewPdfSplitFromFile creates a split of the PDF at the given path.
func NewPdfSplitFromFile(filePath, password string) (*PdfSplit, error) {
	data, err := readFile(filePath)
	if err != nil {
		return nil, err
	}
	return NewPdfSplit(data, password)
}

func (s *PdfSplit) connection() *ServiceConnection {
	return resolveConnection(s.Connection)
}

// PageCount returns the number of pages of the document.
func (s *PdfSplit) PageCount() (int, error) {
	if s.info == nil {
		tree, err := postInfo(context.Background(), s.connection(), s.source, s.password, "")
		if err != nil {
			return 0, err
		}
		s.info = tree
	}
	return jsonInt(s.info, "pageCount", 0), nil
}

// ExtractPage extracts a page into a new PDF document; the page number is 1-based.
func (s *PdfSplit) ExtractPage(pageNumber int) ([]byte, error) {
	return s.ExtractPageContext(context.Background(), pageNumber)
}

// ExtractPageContext is ExtractPage with a context.
func (s *PdfSplit) ExtractPageContext(ctx context.Context, pageNumber int) ([]byte, error) {
	return s.one(ctx, "extractPage", wireField{"pageNumber", pageNumber})
}

// ExtractPages extracts a range of pages into a new PDF document; the page numbers are 1-based.
func (s *PdfSplit) ExtractPages(firstPage, lastPage int) ([]byte, error) {
	return s.ExtractPagesContext(context.Background(), firstPage, lastPage)
}

// ExtractPagesContext is ExtractPages with a context.
func (s *PdfSplit) ExtractPagesContext(ctx context.Context, firstPage, lastPage int) ([]byte, error) {
	return s.one(ctx, "extractPages", wireField{"firstPage", firstPage}, wireField{"lastPage", lastPage})
}

// ExtractPagesByRanges extracts the pages selected by page ranges, for example "1-3,7", into a new
// PDF document.
func (s *PdfSplit) ExtractPagesByRanges(pageRanges string) ([]byte, error) {
	return s.ExtractPagesByRangesContext(context.Background(), pageRanges)
}

// ExtractPagesByRangesContext is ExtractPagesByRanges with a context.
func (s *PdfSplit) ExtractPagesByRangesContext(ctx context.Context, pageRanges string) ([]byte, error) {
	if pageRanges == "" {
		return nil, errors.New("the page ranges cannot be empty")
	}
	return s.one(ctx, "extractPages", wireField{"pageRanges", pageRanges})
}

// RemovePages returns a new PDF document without the pages selected by page ranges.
func (s *PdfSplit) RemovePages(pageRanges string) ([]byte, error) {
	return s.RemovePagesContext(context.Background(), pageRanges)
}

// RemovePagesContext is RemovePages with a context.
func (s *PdfSplit) RemovePagesContext(ctx context.Context, pageRanges string) ([]byte, error) {
	if pageRanges == "" {
		return nil, errors.New("the page ranges cannot be empty")
	}
	return s.one(ctx, "removePages", wireField{"pageRanges", pageRanges})
}

// SplitByPageCount splits the document into parts of the given number of pages; the last part can
// have fewer pages.
func (s *PdfSplit) SplitByPageCount(pagesPerDocument int) ([][]byte, error) {
	return s.SplitByPageCountContext(context.Background(), pagesPerDocument)
}

// SplitByPageCountContext is SplitByPageCount with a context.
func (s *PdfSplit) SplitByPageCountContext(ctx context.Context, pagesPerDocument int) ([][]byte, error) {
	return s.many(ctx, "splitByPageCount", wireField{"pagesPerDocument", pagesPerDocument})
}

// SplitByPageRanges splits the document into one document per page ranges entry, for example
// {"1-2", "3,5"}.
func (s *PdfSplit) SplitByPageRanges(pageRanges []string) ([][]byte, error) {
	return s.SplitByPageRangesContext(context.Background(), pageRanges)
}

// SplitByPageRangesContext is SplitByPageRanges with a context.
func (s *PdfSplit) SplitByPageRangesContext(ctx context.Context, pageRanges []string) ([][]byte, error) {
	if pageRanges == nil {
		return nil, errors.New("the page ranges are required")
	}
	return s.many(ctx, "splitByPageRanges", wireField{"pageRanges", pageRanges})
}

// ExtractPagesToFile extracts a range of pages into a new PDF file.
func (s *PdfSplit) ExtractPagesToFile(firstPage, lastPage int, filePath string) error {
	pdf, err := s.ExtractPages(firstPage, lastPage)
	if err != nil {
		return err
	}
	return writeFile(filePath, pdf)
}

// ExtractPagesByRangesToFile extracts the pages selected by page ranges into a new PDF file.
func (s *PdfSplit) ExtractPagesByRangesToFile(pageRanges string, filePath string) error {
	pdf, err := s.ExtractPagesByRanges(pageRanges)
	if err != nil {
		return err
	}
	return writeFile(filePath, pdf)
}

// SplitByPageCountToFiles splits the document into parts of the given number of pages written to
// files and returns their paths; the path of each part is the format with the 1-based part
// number in place of {0}, for example "part-{0}.pdf".
func (s *PdfSplit) SplitByPageCountToFiles(pagesPerDocument int, filePathFormat string) ([]string, error) {
	parts, err := s.SplitByPageCount(pagesPerDocument)
	if err != nil {
		return nil, err
	}
	paths := []string{}
	for i, part := range parts {
		path := strings.ReplaceAll(filePathFormat, "{0}", fmt.Sprint(i+1))
		if err := writeFile(path, part); err != nil {
			return nil, err
		}
		paths = append(paths, path)
	}
	return paths, nil
}

func (s *PdfSplit) body(op string, args []wireField) wireMap {
	body := wireMap{{"source", s.source}}
	if s.password != "" {
		body = append(body, wireField{"password", s.password})
	}
	body = append(body, wireField{"op", op})
	body = append(body, args...)
	for _, option := range []wireField{{"pdfDocumentInfo", s.PdfDocumentInfo}, {"pdfSecurityOptions", s.PdfSecurityOptions},
		{"pdfViewerPreferences", s.PdfViewerPreferences}} {
		if text := serialize(option.Value, nil); text != "{}" && text != "null" {
			body = append(body, option)
		}
	}
	return body
}

func (s *PdfSplit) one(ctx context.Context, op string, args ...wireField) ([]byte, error) {
	r, err := s.connection().post(ctx, "split", s.body(op, args), nil, "application/pdf")
	if err != nil {
		return nil, err
	}
	return r.Body, nil
}

func (s *PdfSplit) many(ctx context.Context, op string, args ...wireField) ([][]byte, error) {
	tree, err := s.connection().postJSON(ctx, "split", s.body(op, args), nil)
	if err != nil {
		return nil, err
	}
	documents := [][]byte{}
	for _, item := range jsonItems(jsonNode(tree, "documents")) {
		text, _ := item.(string)
		data, err := base64.StdEncoding.DecodeString(text)
		if err != nil {
			return nil, err
		}
		documents = append(documents, data)
	}
	return documents, nil
}

// Dispose releases the document; the object holds no resource on the service.
func (s *PdfSplit) Dispose() {}
