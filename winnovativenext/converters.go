package winnovativenext

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type pdfConversionResult struct {
	pdf          []byte
	info         *HtmlToPdfConversionInfo
	infoTree     any
	elementsInfo []*HtmlElementInfo
	mergeInfo    *PdfMergeInfo
	requestID    string
}

func postPdf(ctx context.Context, connection *ServiceConnection, path string, body wireMap, options any, envelope bool) (*pdfConversionResult, error) {
	body = append(body, wireField{"options", options})
	if envelope {
		body = append(body, wireField{"output", "json"})
	}
	r, err := connection.post(ctx, path, body, nil, "application/pdf")
	if err != nil {
		return nil, err
	}
	result := &pdfConversionResult{requestID: r.Header.Get("X-Winnovative-Request-Id")}
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		tree, err := parseJSON(r.Body)
		if err != nil {
			return nil, err
		}
		result.pdf = jsonBytes(tree, "pdf")
		result.infoTree = jsonNode(tree, "conversionInfo")
		result.info = readConversionInfo(result.infoTree)
		result.elementsInfo = readElements(jsonNode(tree, "htmlElementsInfo"))
		result.mergeInfo = readMergeInfo(jsonNode(tree, "mergeInfo"))
		return result, nil
	}
	result.pdf = r.Body
	if header := r.Header.Get("X-Winnovative-Conversion-Info"); header != "" {
		tree, err := parseJSON([]byte(header))
		if err != nil {
			return nil, err
		}
		if jsonNode(tree, "totalPages") != nil {
			result.infoTree = tree
			result.info = readConversionInfo(tree)
		}
		if jsonNode(tree, "totalPagesProduced") != nil {
			result.mergeInfo = readMergeInfo(tree)
		}
	}
	return result, nil
}

func postImage(ctx context.Context, connection *ServiceConnection, path string, body wireMap, options any) ([]byte, error) {
	body = append(body, wireField{"options", options})
	r, err := connection.post(ctx, path, body, nil, "image/*")
	if err != nil {
		return nil, err
	}
	return r.Body, nil
}

func readSize(node any) *PdfSizeF {
	if node == nil {
		return NewPdfSizeF()
	}
	return NewPdfSizeFOf(float32(jsonFloat(node, "width", 0)), float32(jsonFloat(node, "height", 0)))
}

func readRect(node any) *PdfRectangleF {
	if node == nil {
		return nil
	}
	return &PdfRectangleF{X: float32(jsonFloat(node, "x", 0)), Y: float32(jsonFloat(node, "y", 0)),
		Width: float32(jsonFloat(node, "width", 0)), Height: float32(jsonFloat(node, "height", 0))}
}

func readRectValue(node any) PdfRectangleF {
	if rect := readRect(node); rect != nil {
		return *rect
	}
	return PdfRectangleF{}
}

func readPoint(node any) PdfPointF {
	return PdfPointF{X: float32(jsonFloat(node, "x", 0)), Y: float32(jsonFloat(node, "y", 0))}
}

func readQuad(node any) *PdfQuadF {
	if node == nil {
		return nil
	}
	return &PdfQuadF{TopLeft: readPoint(jsonNode(node, "topLeft")), TopRight: readPoint(jsonNode(node, "topRight")),
		BottomRight: readPoint(jsonNode(node, "bottomRight")), BottomLeft: readPoint(jsonNode(node, "bottomLeft"))}
}

func readRectangle(node any) *PdfRenderedRectangle {
	if node == nil {
		return nil
	}
	rectangle := NewPdfRenderedRectangle()
	rectangle.PageNumber = jsonInt(node, "pageNumber", 0)
	rectangle.PageWidth = float32(jsonFloat(node, "pageWidth", 0))
	rectangle.PageHeight = float32(jsonFloat(node, "pageHeight", 0))
	rectangle.Bounds = readRectValue(jsonNode(node, "bounds"))
	rectangle.VisibleBounds = readRect(jsonNode(node, "visibleBounds"))
	rectangle.QuadPoints = readQuad(jsonNode(node, "quadPoints"))
	return rectangle
}

func readRectangles(node any) []*PdfRenderedRectangle {
	var rectangles []*PdfRenderedRectangle
	for _, entry := range jsonItems(node) {
		rectangles = append(rectangles, readRectangle(entry))
	}
	return rectangles
}

func readElements(node any) []*HtmlElementInfo {
	if node == nil {
		return nil
	}
	elements := []*HtmlElementInfo{}
	for _, entry := range jsonItems(node) {
		element := NewHtmlElementInfo()
		element.TagName = jsonText(entry, "tagName", "")
		element.Id = jsonText(entry, "id", "")
		element.CssClass = jsonText(entry, "cssClass", "")
		element.Text = jsonText(entry, "text", "")
		element.RenderedRectangles = readRectangles(jsonNode(entry, "renderedRectangles"))
		elements = append(elements, element)
	}
	return elements
}

func readConversionInfo(node any) *HtmlToPdfConversionInfo {
	if node == nil {
		return nil
	}
	info := NewHtmlToPdfConversionInfo()
	info.TotalPagesInsertedBefore = jsonInt(node, "totalPagesInsertedBefore", 0)
	info.ExternalPagesInsertedBefore = jsonInt(node, "externalPagesInsertedBefore", 0)
	info.TocPagesInsertedBefore = jsonInt(node, "tocPagesInsertedBefore", 0)
	info.PagesFromHtml = jsonInt(node, "pagesFromHtml", 0)
	info.ExternalPagesInsertedAfter = jsonInt(node, "externalPagesInsertedAfter", 0)
	info.TotalPages = jsonInt(node, "totalPages", 0)
	info.PrintZoom = jsonFloat(node, "printZoom", 0)
	return info
}

func readMergeInfo(node any) *PdfMergeInfo {
	if node == nil {
		return nil
	}
	info := &PdfMergeInfo{TotalPagesProduced: jsonInt(node, "totalPagesProduced", 0)}
	for _, entry := range jsonItems(jsonNode(node, "pagesPerDocument")) {
		if number, ok := entry.(float64); ok {
			info.PagesPerDocument = append(info.PagesPerDocument, int(number))
		}
	}
	return info
}

func readComputedInt(node any, key string) *int {
	if jsonNode(node, key) == nil {
		return nil
	}
	value := jsonInt(node, key, 0)
	return &value
}

func readComputedFloat(node any, key string) *float64 {
	if jsonNode(node, key) == nil {
		return nil
	}
	value := jsonFloat(node, key, 0)
	return &value
}

func writeFile(path string, data []byte) error {
	return os.WriteFile(path, data, 0o644)
}

// ConvertHtml converts an HTML string to PDF; the base URL resolves the relative links of the HTML.
func (c *HtmlToPdfConverter) ConvertHtml(html, baseUrl string) ([]byte, error) {
	return c.ConvertHtmlContext(context.Background(), html, baseUrl)
}

// ConvertHtmlContext is ConvertHtml with a context.
func (c *HtmlToPdfConverter) ConvertHtmlContext(ctx context.Context, html, baseUrl string) ([]byte, error) {
	body := wireMap{{"html", html}}
	if baseUrl != "" {
		body = append(body, wireField{"baseUrl", baseUrl})
	}
	return c.run(ctx, "convert/html", body)
}

// ConvertUrl converts the page at the URL to PDF.
func (c *HtmlToPdfConverter) ConvertUrl(url string) ([]byte, error) {
	return c.ConvertUrlContext(context.Background(), url)
}

// ConvertUrlContext is ConvertUrl with a context.
func (c *HtmlToPdfConverter) ConvertUrlContext(ctx context.Context, url string) ([]byte, error) {
	return c.run(ctx, "convert/url", wireMap{{"url", url}})
}

// ConvertHtmlToFile converts an HTML string to PDF and writes the result to a file.
func (c *HtmlToPdfConverter) ConvertHtmlToFile(html, baseUrl, outFile string) error {
	pdf, err := c.ConvertHtml(html, baseUrl)
	if err != nil {
		return err
	}
	return writeFile(outFile, pdf)
}

// ConvertUrlToFile converts the page at the URL to PDF and writes the result to a file.
func (c *HtmlToPdfConverter) ConvertUrlToFile(url, outFile string) error {
	pdf, err := c.ConvertUrl(url)
	if err != nil {
		return err
	}
	return writeFile(outFile, pdf)
}

func (c *HtmlToPdfConverter) run(ctx context.Context, path string, body wireMap) ([]byte, error) {
	envelope := c.HtmlElementsInfoSelector != ""
	result, err := postPdf(ctx, resolveConnection(c.Connection), path, body, c, envelope)
	if err != nil {
		return nil, err
	}
	c.ConversionInfo = result.info
	c.setComputedLayout(readComputedInt(result.infoTree, "htmlViewerWidth"), readComputedFloat(result.infoTree, "htmlViewerZoom"))
	c.HtmlElementsInfo.Reset(result.elementsInfo)
	header, footer := c.PdfDocumentOptions.PdfHtmlHeader, c.PdfDocumentOptions.PdfHtmlFooter
	header.DestinationSize = readSize(jsonNode(result.infoTree, "htmlHeaderSize"))
	header.RenderedSize = readSize(jsonNode(result.infoTree, "htmlHeaderRenderedSize"))
	footer.DestinationSize = readSize(jsonNode(result.infoTree, "htmlFooterSize"))
	footer.RenderedSize = readSize(jsonNode(result.infoTree, "htmlFooterRenderedSize"))
	return result.pdf, nil
}

// ConvertHtml renders an HTML string to an image of the given type.
func (c *HtmlToImageConverter) ConvertHtml(html, baseUrl string, imageType ImageType) ([]byte, error) {
	return c.ConvertHtmlContext(context.Background(), html, baseUrl, imageType)
}

// ConvertHtmlContext is ConvertHtml with a context.
func (c *HtmlToImageConverter) ConvertHtmlContext(ctx context.Context, html, baseUrl string, imageType ImageType) ([]byte, error) {
	body := wireMap{{"html", html}}
	if baseUrl != "" {
		body = append(body, wireField{"baseUrl", baseUrl})
	}
	body = append(body, wireField{"imageType", imageType})
	return postImage(ctx, resolveConnection(c.Connection), "convert/html/image", body, c)
}

// ConvertUrl renders the page at the URL to an image of the given type.
func (c *HtmlToImageConverter) ConvertUrl(url string, imageType ImageType) ([]byte, error) {
	return c.ConvertUrlContext(context.Background(), url, imageType)
}

// ConvertUrlContext is ConvertUrl with a context.
func (c *HtmlToImageConverter) ConvertUrlContext(ctx context.Context, url string, imageType ImageType) ([]byte, error) {
	return postImage(ctx, resolveConnection(c.Connection), "convert/url/image", wireMap{{"url", url}, {"imageType", imageType}}, c)
}

// ConvertHtmlToFile renders an HTML string to an image and writes it to a file.
func (c *HtmlToImageConverter) ConvertHtmlToFile(html, baseUrl string, imageType ImageType, outFile string) error {
	image, err := c.ConvertHtml(html, baseUrl, imageType)
	if err != nil {
		return err
	}
	return writeFile(outFile, image)
}

// ConvertUrlToFile renders the page at the URL to an image and writes it to a file.
func (c *HtmlToImageConverter) ConvertUrlToFile(url string, imageType ImageType, outFile string) error {
	image, err := c.ConvertUrl(url, imageType)
	if err != nil {
		return err
	}
	return writeFile(outFile, image)
}

type documentInfo struct {
	totalPages, pagesFromDocument, totalPagesInsertedBefore, externalPagesInsertedBefore int
	tocPagesInsertedBefore, externalPagesInsertedAfter                                   int
}

func readDocumentInfo(node any) *documentInfo {
	if node == nil {
		return nil
	}
	return &documentInfo{
		totalPages:                  jsonInt(node, "totalPages", 0),
		pagesFromDocument:           jsonInt(node, "pagesFromDocument", 0),
		totalPagesInsertedBefore:    jsonInt(node, "totalPagesInsertedBefore", 0),
		externalPagesInsertedBefore: jsonInt(node, "externalPagesInsertedBefore", 0),
		tocPagesInsertedBefore:      jsonInt(node, "tocPagesInsertedBefore", 0),
		externalPagesInsertedAfter:  jsonInt(node, "externalPagesInsertedAfter", 0),
	}
}

func convertDocument(ctx context.Context, connection *ServiceConnection, path string, body wireMap, options any) ([]byte, *documentInfo, error) {
	result, err := postPdf(ctx, connection, path, body, options, false)
	if err != nil {
		return nil, nil, err
	}
	return result.pdf, readDocumentInfo(result.infoTree), nil
}

func (i *documentInfo) word() *WordToPdfConversionInfo {
	if i == nil {
		return nil
	}
	return &WordToPdfConversionInfo{TotalPages: i.totalPages, PagesFromDocument: i.pagesFromDocument,
		TotalPagesInsertedBefore: i.totalPagesInsertedBefore, ExternalPagesInsertedBefore: i.externalPagesInsertedBefore,
		TocPagesInsertedBefore: i.tocPagesInsertedBefore, ExternalPagesInsertedAfter: i.externalPagesInsertedAfter}
}

func (i *documentInfo) excel() *ExcelToPdfConversionInfo {
	if i == nil {
		return nil
	}
	return &ExcelToPdfConversionInfo{TotalPages: i.totalPages, PagesFromDocument: i.pagesFromDocument,
		TotalPagesInsertedBefore: i.totalPagesInsertedBefore, ExternalPagesInsertedBefore: i.externalPagesInsertedBefore,
		TocPagesInsertedBefore: i.tocPagesInsertedBefore, ExternalPagesInsertedAfter: i.externalPagesInsertedAfter}
}

func (i *documentInfo) rtf() *RtfToPdfConversionInfo {
	if i == nil {
		return nil
	}
	return &RtfToPdfConversionInfo{TotalPages: i.totalPages, PagesFromDocument: i.pagesFromDocument,
		TotalPagesInsertedBefore: i.totalPagesInsertedBefore, ExternalPagesInsertedBefore: i.externalPagesInsertedBefore,
		TocPagesInsertedBefore: i.tocPagesInsertedBefore, ExternalPagesInsertedAfter: i.externalPagesInsertedAfter}
}

func (i *documentInfo) markdown() *MarkdownToPdfConversionInfo {
	if i == nil {
		return nil
	}
	return &MarkdownToPdfConversionInfo{TotalPages: i.totalPages, PagesFromDocument: i.pagesFromDocument,
		TotalPagesInsertedBefore: i.totalPagesInsertedBefore, ExternalPagesInsertedBefore: i.externalPagesInsertedBefore,
		TocPagesInsertedBefore: i.tocPagesInsertedBefore, ExternalPagesInsertedAfter: i.externalPagesInsertedAfter}
}

// ConvertToPdf converts a Word document (DOCX), given as bytes, to PDF.
func (c *WordToPdfConverter) ConvertToPdf(docx []byte) ([]byte, error) {
	return c.ConvertToPdfContext(context.Background(), docx)
}

// ConvertToPdfContext is ConvertToPdf with a context.
func (c *WordToPdfConverter) ConvertToPdfContext(ctx context.Context, docx []byte) ([]byte, error) {
	pdf, info, err := convertDocument(ctx, resolveConnection(c.Connection), "convert/word", wireMap{{"document", docx}}, c)
	if err != nil {
		return nil, err
	}
	c.ConversionInfo = info.word()
	return pdf, nil
}

// ConvertFileToPdf converts the Word document at the given path to PDF.
func (c *WordToPdfConverter) ConvertFileToPdf(docxFile string) ([]byte, error) {
	data, err := readFile(docxFile)
	if err != nil {
		return nil, err
	}
	return c.ConvertToPdf(data)
}

// ConvertToPdfFile converts a Word document, given as bytes, and writes the produced PDF to a file.
func (c *WordToPdfConverter) ConvertToPdfFile(docx []byte, outFile string) error {
	pdf, err := c.ConvertToPdf(docx)
	if err != nil {
		return err
	}
	return writeFile(outFile, pdf)
}

// ConvertFileToPdfFile converts the Word document at the given path and writes the produced PDF to a file.
func (c *WordToPdfConverter) ConvertFileToPdfFile(docxFile, outFile string) error {
	pdf, err := c.ConvertFileToPdf(docxFile)
	if err != nil {
		return err
	}
	return writeFile(outFile, pdf)
}

// ConvertToPdf converts an Excel workbook (XLSX), given as bytes, to PDF.
func (c *ExcelToPdfConverter) ConvertToPdf(xlsx []byte) ([]byte, error) {
	return c.ConvertToPdfContext(context.Background(), xlsx)
}

// ConvertToPdfContext is ConvertToPdf with a context.
func (c *ExcelToPdfConverter) ConvertToPdfContext(ctx context.Context, xlsx []byte) ([]byte, error) {
	pdf, info, err := convertDocument(ctx, resolveConnection(c.Connection), "convert/excel", wireMap{{"document", xlsx}}, c)
	if err != nil {
		return nil, err
	}
	c.ConversionInfo = info.excel()
	return pdf, nil
}

// ConvertFileToPdf converts the Excel workbook at the given path to PDF.
func (c *ExcelToPdfConverter) ConvertFileToPdf(xlsxFile string) ([]byte, error) {
	data, err := readFile(xlsxFile)
	if err != nil {
		return nil, err
	}
	return c.ConvertToPdf(data)
}

// ConvertToPdfFile converts an Excel workbook, given as bytes, and writes the produced PDF to a file.
func (c *ExcelToPdfConverter) ConvertToPdfFile(xlsx []byte, outFile string) error {
	pdf, err := c.ConvertToPdf(xlsx)
	if err != nil {
		return err
	}
	return writeFile(outFile, pdf)
}

// ConvertFileToPdfFile converts the Excel workbook at the given path and writes the produced PDF to a file.
func (c *ExcelToPdfConverter) ConvertFileToPdfFile(xlsxFile, outFile string) error {
	pdf, err := c.ConvertFileToPdf(xlsxFile)
	if err != nil {
		return err
	}
	return writeFile(outFile, pdf)
}

// ConvertToPdf converts an RTF document, given as bytes, to PDF.
func (c *RtfToPdfConverter) ConvertToPdf(rtf []byte) ([]byte, error) {
	return c.ConvertToPdfContext(context.Background(), rtf)
}

// ConvertToPdfContext is ConvertToPdf with a context.
func (c *RtfToPdfConverter) ConvertToPdfContext(ctx context.Context, rtf []byte) ([]byte, error) {
	return c.run(ctx, wireMap{{"document", rtf}})
}

func (c *RtfToPdfConverter) run(ctx context.Context, body wireMap) ([]byte, error) {
	pdf, info, err := convertDocument(ctx, resolveConnection(c.Connection), "convert/rtf", body, c)
	if err != nil {
		return nil, err
	}
	c.ConversionInfo = info.rtf()
	return pdf, nil
}

// ConvertStringToPdf converts raw RTF markup to PDF.
func (c *RtfToPdfConverter) ConvertStringToPdf(rtf string) ([]byte, error) {
	return c.ConvertStringToPdfContext(context.Background(), rtf)
}

// ConvertStringToPdfContext is ConvertStringToPdf with a context.
func (c *RtfToPdfConverter) ConvertStringToPdfContext(ctx context.Context, rtf string) ([]byte, error) {
	return c.run(ctx, wireMap{{"rtf", rtf}})
}

// ConvertFileToPdf converts the RTF document at the given path to PDF.
func (c *RtfToPdfConverter) ConvertFileToPdf(rtfFile string) ([]byte, error) {
	data, err := readFile(rtfFile)
	if err != nil {
		return nil, err
	}
	return c.ConvertToPdf(data)
}

// ConvertStreamToPdf converts the RTF document read from a reader, up to its end, to PDF.
func (c *RtfToPdfConverter) ConvertStreamToPdf(rtf io.Reader) ([]byte, error) {
	if rtf == nil {
		return nil, fmt.Errorf("a reader is required")
	}
	data, err := io.ReadAll(rtf)
	if err != nil {
		return nil, err
	}
	return c.ConvertToPdf(data)
}

// ConvertToPdfFile converts an RTF document, given as bytes, and writes the produced PDF to a file.
func (c *RtfToPdfConverter) ConvertToPdfFile(rtf []byte, outFile string) error {
	pdf, err := c.ConvertToPdf(rtf)
	if err != nil {
		return err
	}
	return writeFile(outFile, pdf)
}

// ConvertStringToPdfFile converts raw RTF markup and writes the produced PDF to a file.
func (c *RtfToPdfConverter) ConvertStringToPdfFile(rtf, outFile string) error {
	pdf, err := c.ConvertStringToPdf(rtf)
	if err != nil {
		return err
	}
	return writeFile(outFile, pdf)
}

// ConvertFileToPdfFile converts the RTF document at the given path and writes the produced PDF to a file.
func (c *RtfToPdfConverter) ConvertFileToPdfFile(rtfFile, outFile string) error {
	pdf, err := c.ConvertFileToPdf(rtfFile)
	if err != nil {
		return err
	}
	return writeFile(outFile, pdf)
}

// ConvertStringToPdf converts a Markdown string to PDF; the base URL resolves relative links.
func (c *MarkdownToPdfConverter) ConvertStringToPdf(markdown, baseUrl string) ([]byte, error) {
	return c.ConvertStringToPdfContext(context.Background(), markdown, baseUrl)
}

// ConvertStringToPdfContext is ConvertStringToPdf with a context.
func (c *MarkdownToPdfConverter) ConvertStringToPdfContext(ctx context.Context, markdown, baseUrl string) ([]byte, error) {
	body := wireMap{{"markdown", markdown}}
	if baseUrl != "" {
		body = append(body, wireField{"baseUrl", baseUrl})
	}
	pdf, info, err := convertDocument(ctx, resolveConnection(c.Connection), "convert/markdown", body, c)
	if err != nil {
		return nil, err
	}
	c.ConversionInfo = info.markdown()
	return pdf, nil
}

// ConvertFileToPdf converts a Markdown file to PDF.
//
// The file is read on this machine and sent as text, without a base URL: a path on this
// machine means nothing to the service. For a document with relative links or images,
// use ConvertStringToPdf with a base URL the service can reach.
func (c *MarkdownToPdfConverter) ConvertFileToPdf(markdownFile string) ([]byte, error) {
	data, err := readFile(markdownFile)
	if err != nil {
		return nil, err
	}
	return c.ConvertStringToPdf(string(data), "")
}

// ConvertStringToPdfFile converts a Markdown string and writes the produced PDF to a file.
func (c *MarkdownToPdfConverter) ConvertStringToPdfFile(markdown, baseUrl, outFile string) error {
	pdf, err := c.ConvertStringToPdf(markdown, baseUrl)
	if err != nil {
		return err
	}
	return writeFile(outFile, pdf)
}

// ConvertFileToPdfFile converts a Markdown file and writes the produced PDF to a file.
func (c *MarkdownToPdfConverter) ConvertFileToPdfFile(markdownFile, outFile string) error {
	pdf, err := c.ConvertFileToPdf(markdownFile)
	if err != nil {
		return err
	}
	return writeFile(outFile, pdf)
}

// ConvertToText extracts the text of every page of a PDF given as bytes.
func (c *PdfToTextConverter) ConvertToText(pdf []byte) (string, error) {
	return c.ConvertToTextContext(context.Background(), pdf, 1, 0)
}

// ConvertToTextPages extracts the text of the pages from fromPage to toPage (1-based, 0 meaning
// the last page) of a PDF given as bytes.
func (c *PdfToTextConverter) ConvertToTextPages(pdf []byte, fromPage, toPage int) (string, error) {
	return c.ConvertToTextContext(context.Background(), pdf, fromPage, toPage)
}

// ConvertFileToText extracts the text of every page of the PDF at the given path.
func (c *PdfToTextConverter) ConvertFileToText(pdfFile string) (string, error) {
	data, err := readFile(pdfFile)
	if err != nil {
		return "", err
	}
	return c.ConvertToText(data)
}

// ConvertToTextContext is ConvertToTextPages with a context.
func (c *PdfToTextConverter) ConvertToTextContext(ctx context.Context, pdf []byte, fromPage, toPage int) (string, error) {
	body := wireMap{{"source", pdf}, {"fromPage", fromPage}, {"toPage", toPage}, {"options", c}}
	tree, err := resolveConnection(c.Connection).postJSON(ctx, "pdf/text", body, nil)
	if err != nil {
		return "", err
	}
	c.ConversionInfo = &PdfToTextConversionInfo{PageCount: jsonInt(tree, "pageCount", 0)}
	return jsonText(tree, "text", ""), nil
}

// FindText finds a text in every page of a PDF and reports where it is.
func (c *PdfToTextConverter) FindText(pdf []byte, text string, matchCase, matchWholeWord bool) ([]*FindTextLocation, error) {
	return c.FindTextContext(context.Background(), pdf, text, 1, 0, matchCase, matchWholeWord)
}

// FindTextPages finds a text in the pages from fromPage to toPage (1-based, 0 meaning the last
// page) of a PDF and reports where it is.
func (c *PdfToTextConverter) FindTextPages(pdf []byte, text string, fromPage, toPage int, matchCase, matchWholeWord bool) ([]*FindTextLocation, error) {
	return c.FindTextContext(context.Background(), pdf, text, fromPage, toPage, matchCase, matchWholeWord)
}

// FindTextContext is FindTextPages with a context.
func (c *PdfToTextConverter) FindTextContext(ctx context.Context, pdf []byte, text string, fromPage, toPage int, matchCase, matchWholeWord bool) ([]*FindTextLocation, error) {
	body := wireMap{{"source", pdf}, {"text", text}, {"fromPage", fromPage}, {"toPage", toPage},
		{"matchCase", matchCase}, {"matchWholeWord", matchWholeWord}, {"options", c}}
	tree, err := resolveConnection(c.Connection).postJSON(ctx, "pdf/find-text", body, nil)
	if err != nil {
		return nil, err
	}
	c.ConversionInfo = &PdfToTextConversionInfo{PageCount: jsonInt(tree, "pageCount", 0)}
	locations := []*FindTextLocation{}
	for _, entry := range jsonItems(jsonNode(tree, "locations")) {
		location := NewFindTextLocation()
		location.PageNumber = jsonInt(entry, "pageNumber", 0)
		location.X = float32(jsonFloat(entry, "x", 0))
		location.Y = float32(jsonFloat(entry, "y", 0))
		location.Width = float32(jsonFloat(entry, "width", 0))
		location.Height = float32(jsonFloat(entry, "height", 0))
		locations = append(locations, location)
	}
	return locations, nil
}

// ConvertToImages renders every page of a PDF given as bytes to images.
func (c *PdfToImageConverter) ConvertToImages(pdf []byte) ([]*PdfPageImage, error) {
	return c.ConvertToImagesContext(context.Background(), pdf, 1, 0)
}

// ConvertToImagesPages renders the pages from fromPage to toPage (1-based, 0 meaning the last
// page) of a PDF to images.
func (c *PdfToImageConverter) ConvertToImagesPages(pdf []byte, fromPage, toPage int) ([]*PdfPageImage, error) {
	return c.ConvertToImagesContext(context.Background(), pdf, fromPage, toPage)
}

// ConvertToImagesContext is ConvertToImagesPages with a context.
func (c *PdfToImageConverter) ConvertToImagesContext(ctx context.Context, pdf []byte, fromPage, toPage int) ([]*PdfPageImage, error) {
	body := wireMap{{"source", pdf}, {"fromPage", fromPage}, {"toPage", toPage}, {"options", c}}
	tree, err := resolveConnection(c.Connection).postJSON(ctx, "pdf/images", body, nil)
	if err != nil {
		return nil, err
	}
	c.ConversionInfo = &PdfToImageConversionInfo{PageCount: jsonInt(tree, "pageCount", 0)}
	pages := []*PdfPageImage{}
	for _, entry := range jsonItems(jsonNode(tree, "pages")) {
		page := NewPdfPageImage()
		page.PageNumber = jsonInt(entry, "pageNumber", 0)
		page.ImageData = jsonBytes(entry, "image")
		pages = append(pages, page)
	}
	return pages, nil
}

// ConvertToImageFiles renders every page of a PDF and writes one PNG per page in the directory,
// named with the prefix and the page number.
func (c *PdfToImageConverter) ConvertToImageFiles(pdf []byte, outDirectory, filePrefix string) error {
	pages, err := c.ConvertToImages(pdf)
	if err != nil {
		return err
	}
	for _, page := range pages {
		if err := writeFile(filepath.Join(outDirectory, fmt.Sprintf("%s%d.png", filePrefix, page.PageNumber)), page.ImageData); err != nil {
			return err
		}
	}
	return nil
}

// ExtractImages extracts the images embedded in every page of a PDF, as one list per page.
func (c *PdfImagesExtractor) ExtractImages(pdf []byte) ([][]*ExtractedImage, error) {
	return c.ExtractImagesContext(context.Background(), pdf, 1, 0)
}

// ExtractImagesPages extracts the images embedded in the pages from fromPage to toPage (1-based,
// 0 meaning the last page) of a PDF, as one list per page.
func (c *PdfImagesExtractor) ExtractImagesPages(pdf []byte, fromPage, toPage int) ([][]*ExtractedImage, error) {
	return c.ExtractImagesContext(context.Background(), pdf, fromPage, toPage)
}

// ExtractImagesContext is ExtractImagesPages with a context.
func (c *PdfImagesExtractor) ExtractImagesContext(ctx context.Context, pdf []byte, fromPage, toPage int) ([][]*ExtractedImage, error) {
	body := wireMap{{"source", pdf}, {"fromPage", fromPage}, {"toPage", toPage}, {"options", c}}
	tree, err := resolveConnection(c.Connection).postJSON(ctx, "pdf/extract-images", body, nil)
	if err != nil {
		return nil, err
	}
	var perPage []int
	for _, entry := range jsonItems(jsonNode(tree, "imagesPerPage")) {
		if number, ok := entry.(float64); ok {
			perPage = append(perPage, int(number))
		}
	}
	c.ExtractionInfo = &PdfImagesExtractionInfo{PageCount: jsonInt(tree, "pageCount", 0), ImagesPerPage: perPage}
	byPage := map[int][]*ExtractedImage{}
	for _, entry := range jsonItems(jsonNode(tree, "images")) {
		image := NewExtractedImage()
		image.PageNumber = jsonInt(entry, "pageNumber", 0)
		image.ImageData = jsonBytes(entry, "image")
		byPage[image.PageNumber] = append(byPage[image.PageNumber], image)
	}
	first := fromPage
	if first < 1 {
		first = 1
	}
	pages := make([][]*ExtractedImage, len(perPage))
	for index := range perPage {
		pages[index] = byPage[first+index]
		if pages[index] == nil {
			pages[index] = []*ExtractedImage{}
		}
	}
	return pages, nil
}
