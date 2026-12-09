package winnovativenext

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func postMarkdown(ctx context.Context, connection *ServiceConnection, path string, body wireMap, options any, jsonOutput, fileMode bool,
	imagesFolder, imagesLinkPath string) (any, error) {
	if fileMode {
		if imagesFolder == "" {
			return nil, errors.New("the images folder is not set")
		}
		if folderName := lastSegment(strings.TrimRight(imagesFolder, `/\`)); imagesLinkPath == "" && folderName != "" {
			body = append(body, wireField{"imagesLinkPath", folderName})
		}
	}
	body = append(body, wireField{"options", options})
	if jsonOutput {
		body = append(body, wireField{"output", "json"})
	}
	tree, err := resolveConnection(connection).postJSON(ctx, path, body, nil)
	if err != nil {
		return nil, err
	}
	if fileMode {
		if err := os.MkdirAll(imagesFolder, 0o755); err != nil {
			return nil, err
		}
		for _, image := range jsonItems(jsonNode(tree, "images")) {
			if err := writeFile(filepath.Join(imagesFolder, lastSegment(jsonText(image, "fileName", ""))), jsonBytes(image, "image")); err != nil {
				return nil, err
			}
		}
	}
	return tree, nil
}

func lastSegment(path string) string {
	return path[strings.LastIndexAny(path, `/\`)+1:]
}

func writeMarkdown(outFile, markdown string, err error) error {
	if err != nil {
		return err
	}
	return writeFile(outFile, []byte(markdown))
}

// ConvertHtml converts an HTML string to Markdown; the base URL resolves the relative links of the HTML.
func (c *HtmlToMarkdownConverter) ConvertHtml(html, baseUrl string) (string, error) {
	return c.ConvertHtmlContext(context.Background(), html, baseUrl)
}

// ConvertHtmlContext is ConvertHtml with a context.
func (c *HtmlToMarkdownConverter) ConvertHtmlContext(ctx context.Context, html, baseUrl string) (string, error) {
	body := wireMap{{"html", html}}
	if baseUrl != "" {
		body = append(body, wireField{"baseUrl", baseUrl})
	}
	return c.run(ctx, "convert/html/markdown", body)
}

// ConvertUrl converts the page at the URL to Markdown.
func (c *HtmlToMarkdownConverter) ConvertUrl(url string) (string, error) {
	return c.ConvertUrlContext(context.Background(), url)
}

// ConvertUrlContext is ConvertUrl with a context.
func (c *HtmlToMarkdownConverter) ConvertUrlContext(ctx context.Context, url string) (string, error) {
	return c.run(ctx, "convert/url/markdown", wireMap{{"url", url}})
}

// ConvertHtmlToFile converts an HTML string to Markdown and writes the text to a file in UTF-8 encoding.
func (c *HtmlToMarkdownConverter) ConvertHtmlToFile(html, baseUrl, outFile string) error {
	markdown, err := c.ConvertHtml(html, baseUrl)
	return writeMarkdown(outFile, markdown, err)
}

// ConvertUrlToFile converts the page at the URL to Markdown and writes the text to a file in UTF-8 encoding.
func (c *HtmlToMarkdownConverter) ConvertUrlToFile(url, outFile string) error {
	markdown, err := c.ConvertUrl(url)
	return writeMarkdown(outFile, markdown, err)
}

func (c *HtmlToMarkdownConverter) run(ctx context.Context, path string, body wireMap) (string, error) {
	tree, err := postMarkdown(ctx, c.Connection, path, body, c, true, false, "", "")
	if err != nil {
		return "", err
	}
	return jsonText(tree, "markdown", ""), nil
}

// ConvertToMarkdown converts a Word document (DOCX), given as bytes, to Markdown.
func (c *WordToMarkdownConverter) ConvertToMarkdown(docx []byte) (string, error) {
	return c.ConvertToMarkdownContext(context.Background(), docx)
}

// ConvertToMarkdownContext is ConvertToMarkdown with a context.
func (c *WordToMarkdownConverter) ConvertToMarkdownContext(ctx context.Context, docx []byte) (string, error) {
	tree, err := postMarkdown(ctx, c.Connection, "convert/word/markdown", wireMap{{"document", docx}}, c, true,
		c.ImageMode == WordToMarkdownImageModeFile, c.ImagesFolder, c.ImagesLinkPath)
	if err != nil {
		return "", err
	}
	return jsonText(tree, "markdown", ""), nil
}

// ConvertFileToMarkdown converts the Word document at the given path to Markdown.
func (c *WordToMarkdownConverter) ConvertFileToMarkdown(docxFile string) (string, error) {
	data, err := readFile(docxFile)
	if err != nil {
		return "", err
	}
	return c.ConvertToMarkdown(data)
}

// ConvertToMarkdownFile converts a Word document to Markdown and writes the text to a file in UTF-8 encoding.
func (c *WordToMarkdownConverter) ConvertToMarkdownFile(docx []byte, outFile string) error {
	markdown, err := c.ConvertToMarkdown(docx)
	return writeMarkdown(outFile, markdown, err)
}

// ConvertFileToMarkdownFile converts the Word document at the given path to Markdown and writes the text to a file in UTF-8 encoding.
func (c *WordToMarkdownConverter) ConvertFileToMarkdownFile(docxFile, outFile string) error {
	markdown, err := c.ConvertFileToMarkdown(docxFile)
	return writeMarkdown(outFile, markdown, err)
}

// ConvertToMarkdown converts an Excel workbook (XLSX), given as bytes, to Markdown.
func (c *ExcelToMarkdownConverter) ConvertToMarkdown(xlsx []byte) (string, error) {
	return c.ConvertToMarkdownContext(context.Background(), xlsx)
}

// ConvertToMarkdownContext is ConvertToMarkdown with a context.
func (c *ExcelToMarkdownConverter) ConvertToMarkdownContext(ctx context.Context, xlsx []byte) (string, error) {
	tree, err := postMarkdown(ctx, c.Connection, "convert/excel/markdown", wireMap{{"document", xlsx}}, c, true,
		c.ImageMode == ExcelToMarkdownImageModeFile, c.ImagesFolder, c.ImagesLinkPath)
	if err != nil {
		return "", err
	}
	return jsonText(tree, "markdown", ""), nil
}

// ConvertFileToMarkdown converts the Excel workbook at the given path to Markdown.
func (c *ExcelToMarkdownConverter) ConvertFileToMarkdown(xlsxFile string) (string, error) {
	data, err := readFile(xlsxFile)
	if err != nil {
		return "", err
	}
	return c.ConvertToMarkdown(data)
}

// ConvertToMarkdownFile converts an Excel workbook to Markdown and writes the text to a file in UTF-8 encoding.
func (c *ExcelToMarkdownConverter) ConvertToMarkdownFile(xlsx []byte, outFile string) error {
	markdown, err := c.ConvertToMarkdown(xlsx)
	return writeMarkdown(outFile, markdown, err)
}

// ConvertFileToMarkdownFile converts the Excel workbook at the given path to Markdown and writes the text to a file in UTF-8 encoding.
func (c *ExcelToMarkdownConverter) ConvertFileToMarkdownFile(xlsxFile, outFile string) error {
	markdown, err := c.ConvertFileToMarkdown(xlsxFile)
	return writeMarkdown(outFile, markdown, err)
}

// ConvertToMarkdown converts an RTF document, given as bytes, to Markdown.
func (c *RtfToMarkdownConverter) ConvertToMarkdown(rtf []byte) (string, error) {
	return c.ConvertToMarkdownContext(context.Background(), rtf)
}

// ConvertToMarkdownContext is ConvertToMarkdown with a context.
func (c *RtfToMarkdownConverter) ConvertToMarkdownContext(ctx context.Context, rtf []byte) (string, error) {
	return c.run(ctx, wireMap{{"document", rtf}})
}

func (c *RtfToMarkdownConverter) run(ctx context.Context, body wireMap) (string, error) {
	tree, err := postMarkdown(ctx, c.Connection, "convert/rtf/markdown", body, c, true,
		c.ImageMode == RtfToMarkdownImageModeFile, c.ImagesFolder, c.ImagesLinkPath)
	if err != nil {
		return "", err
	}
	return jsonText(tree, "markdown", ""), nil
}

// ConvertStringToMarkdown converts raw RTF markup to Markdown.
func (c *RtfToMarkdownConverter) ConvertStringToMarkdown(rtf string) (string, error) {
	return c.ConvertStringToMarkdownContext(context.Background(), rtf)
}

// ConvertStringToMarkdownContext is ConvertStringToMarkdown with a context.
func (c *RtfToMarkdownConverter) ConvertStringToMarkdownContext(ctx context.Context, rtf string) (string, error) {
	return c.run(ctx, wireMap{{"rtf", rtf}})
}

// ConvertFileToMarkdown converts the RTF document at the given path to Markdown.
func (c *RtfToMarkdownConverter) ConvertFileToMarkdown(rtfFile string) (string, error) {
	data, err := readFile(rtfFile)
	if err != nil {
		return "", err
	}
	return c.ConvertToMarkdown(data)
}

// ConvertStreamToMarkdown converts the RTF document read from a reader, up to its end, to Markdown.
func (c *RtfToMarkdownConverter) ConvertStreamToMarkdown(rtf io.Reader) (string, error) {
	if rtf == nil {
		return "", fmt.Errorf("a reader is required")
	}
	data, err := io.ReadAll(rtf)
	if err != nil {
		return "", err
	}
	return c.ConvertToMarkdown(data)
}

// ConvertToMarkdownFile converts an RTF document to Markdown and writes the text to a file in UTF-8 encoding.
func (c *RtfToMarkdownConverter) ConvertToMarkdownFile(rtf []byte, outFile string) error {
	markdown, err := c.ConvertToMarkdown(rtf)
	return writeMarkdown(outFile, markdown, err)
}

// ConvertStringToMarkdownFile converts raw RTF markup to Markdown and writes the text to a file in UTF-8 encoding.
func (c *RtfToMarkdownConverter) ConvertStringToMarkdownFile(rtf, outFile string) error {
	markdown, err := c.ConvertStringToMarkdown(rtf)
	return writeMarkdown(outFile, markdown, err)
}

// ConvertFileToMarkdownFile converts the RTF document at the given path to Markdown and writes the text to a file in UTF-8 encoding.
func (c *RtfToMarkdownConverter) ConvertFileToMarkdownFile(rtfFile, outFile string) error {
	markdown, err := c.ConvertFileToMarkdown(rtfFile)
	return writeMarkdown(outFile, markdown, err)
}

// ConvertToMarkdown converts every page of a PDF given as bytes to Markdown.
func (c *PdfToMarkdownConverter) ConvertToMarkdown(pdf []byte) (string, error) {
	return c.ConvertToMarkdownContext(context.Background(), pdf, 1, 0)
}

// ConvertToMarkdownPages converts the pages from fromPage to toPage (1-based, 0 meaning the last
// page) of a PDF given as bytes to Markdown.
func (c *PdfToMarkdownConverter) ConvertToMarkdownPages(pdf []byte, fromPage, toPage int) (string, error) {
	return c.ConvertToMarkdownContext(context.Background(), pdf, fromPage, toPage)
}

// ConvertFileToMarkdown converts every page of the PDF at the given path to Markdown.
func (c *PdfToMarkdownConverter) ConvertFileToMarkdown(pdfFile string) (string, error) {
	data, err := readFile(pdfFile)
	if err != nil {
		return "", err
	}
	return c.ConvertToMarkdown(data)
}

// ConvertToMarkdownContext is ConvertToMarkdownPages with a context.
func (c *PdfToMarkdownConverter) ConvertToMarkdownContext(ctx context.Context, pdf []byte, fromPage, toPage int) (string, error) {
	body := wireMap{{"source", pdf}, {"fromPage", fromPage}, {"toPage", toPage}}
	tree, err := postMarkdown(ctx, c.Connection, "pdf/markdown", body, c, false,
		c.ImageMode == PdfToMarkdownImageModeFile, c.ImagesFolder, c.ImagesLinkPath)
	if err != nil {
		return "", err
	}
	return jsonText(tree, "markdown", ""), nil
}

// ConvertToMarkdown converts every page of a tagged PDF given as bytes to Markdown.
func (c *TaggedPdfToMarkdownConverter) ConvertToMarkdown(pdf []byte) (string, error) {
	return c.ConvertToMarkdownContext(context.Background(), pdf, 1, 0)
}

// ConvertToMarkdownPages converts the pages from fromPage to toPage (1-based, 0 meaning the last
// page) of a tagged PDF given as bytes to Markdown.
func (c *TaggedPdfToMarkdownConverter) ConvertToMarkdownPages(pdf []byte, fromPage, toPage int) (string, error) {
	return c.ConvertToMarkdownContext(context.Background(), pdf, fromPage, toPage)
}

// ConvertFileToMarkdown converts every page of the tagged PDF at the given path to Markdown.
func (c *TaggedPdfToMarkdownConverter) ConvertFileToMarkdown(pdfFile string) (string, error) {
	data, err := readFile(pdfFile)
	if err != nil {
		return "", err
	}
	return c.ConvertToMarkdown(data)
}

// ConvertToMarkdownContext is ConvertToMarkdownPages with a context.
func (c *TaggedPdfToMarkdownConverter) ConvertToMarkdownContext(ctx context.Context, pdf []byte, fromPage, toPage int) (string, error) {
	body := wireMap{{"source", pdf}, {"fromPage", fromPage}, {"toPage", toPage}}
	tree, err := postMarkdown(ctx, c.Connection, "pdf/tagged-markdown", body, c, false,
		c.ImageMode == TaggedPdfToMarkdownImageModeFile, c.ImagesFolder, c.ImagesLinkPath)
	if err != nil {
		return "", err
	}
	c.DocumentStructureUsed = jsonBool(tree, "documentStructureUsed", false)
	return jsonText(tree, "markdown", ""), nil
}

// NewPdfTagger creates a tagger of the PDF given as bytes; the password opens an encrypted one.
func NewPdfTagger(pdf []byte, password string) (*PdfTagger, error) {
	if len(pdf) == 0 {
		return nil, errors.New("the PDF data cannot be empty")
	}
	tagger := newPdfTagger()
	tagger.source = pdf
	tagger.password = password
	return tagger, nil
}

// NewPdfTaggerFromFile creates a tagger of the PDF at the given path.
func NewPdfTaggerFromFile(filePath, password string) (*PdfTagger, error) {
	data, err := readFile(filePath)
	if err != nil {
		return nil, err
	}
	return NewPdfTagger(data, password)
}

// PageCount returns the number of pages of the loaded document.
func (t *PdfTagger) PageCount() (int, error) {
	tree, err := t.sourceInfo()
	if err != nil {
		return 0, err
	}
	return jsonInt(tree, "pageCount", 0), nil
}

// IsTagged reports whether the loaded document is already a tagged PDF.
func (t *PdfTagger) IsTagged() (bool, error) {
	tree, err := t.sourceInfo()
	if err != nil {
		return false, err
	}
	return jsonBool(tree, "isTagged", false), nil
}

// Result returns what the tagging added to the document; nil before AutoTag.
func (t *PdfTagger) Result() *PdfTaggingResult {
	return t.result
}

// AutoTag finds the structure of the document and adds it as tags.
func (t *PdfTagger) AutoTag() error {
	return t.AutoTagContext(context.Background())
}

// AutoTagContext is AutoTag with a context.
func (t *PdfTagger) AutoTagContext(ctx context.Context) error {
	var texts []any
	if t.ImageAlternativeTextProvider != nil {
		preview, err := t.post(ctx, "pdf/tag/preview", nil, true)
		if err != nil {
			return err
		}
		if found := readTaggingResult(jsonNode(preview, "taggingResult")); found != nil {
			for _, image := range found.Images {
				if text := t.ImageAlternativeTextProvider(image); text != "" {
					texts = append(texts, wireMap{{"pageNumber", image.PageNumber}, {"index", image.Index}, {"alternativeText", text}})
				}
			}
		}
	}
	tree, err := t.post(ctx, "pdf/tag", texts, true)
	if err != nil {
		return err
	}
	t.tagged = jsonBytes(tree, "pdf")
	t.result = readTaggingResult(jsonNode(tree, "taggingResult"))
	return nil
}

// Save returns the tagged document.
func (t *PdfTagger) Save() ([]byte, error) {
	if t.tagged == nil {
		return nil, errors.New("the document was not tagged: call AutoTag before saving the document")
	}
	return t.tagged, nil
}

// SaveToFile writes the tagged document to a file.
func (t *PdfTagger) SaveToFile(filePath string) error {
	pdf, err := t.Save()
	if err != nil {
		return err
	}
	return writeFile(filePath, pdf)
}

// Dispose releases the document held by the tagger.
func (t *PdfTagger) Dispose() {
	t.source = nil
	t.tagged = nil
	t.disposed = true
}

func (t *PdfTagger) sourceInfo() (any, error) {
	if t.info == nil {
		tree, err := t.post(context.Background(), "pdf/tag/preview", nil, false)
		if err != nil {
			return nil, err
		}
		t.info = tree
	}
	return t.info, nil
}

func (t *PdfTagger) post(ctx context.Context, path string, texts []any, tag bool) (any, error) {
	if t.disposed {
		return nil, errors.New("this tagger has been disposed")
	}
	body := wireMap{{"source", t.source}}
	if t.password != "" {
		body = append(body, wireField{"sourcePassword", t.password})
	}
	body = append(body, wireField{"options", t})
	if len(texts) > 0 {
		body = append(body, wireField{"imageAlternativeTexts", texts})
	}
	if path == "pdf/tag" {
		body = append(body, wireField{"output", "json"})
	} else if !tag {
		body = append(body, wireField{"autoTag", false})
	}
	return resolveConnection(t.Connection).postJSON(ctx, path, body, nil)
}

func readTaggingResult(node any) *PdfTaggingResult {
	if node == nil {
		return nil
	}
	result := &PdfTaggingResult{
		AlreadyTagged: jsonBool(node, "alreadyTagged", false), Language: jsonText(node, "language", ""), Title: jsonText(node, "title", ""),
		Headings: jsonInt(node, "headings", 0), Paragraphs: jsonInt(node, "paragraphs", 0), Lists: jsonInt(node, "lists", 0),
		ListItems: jsonInt(node, "listItems", 0), Tables: jsonInt(node, "tables", 0), Captions: jsonInt(node, "captions", 0),
		Notes: jsonInt(node, "notes", 0), TableOfContentsItems: jsonInt(node, "tableOfContentsItems", 0), Links: jsonInt(node, "links", 0),
		FormFields: jsonInt(node, "formFields", 0), Annotations: jsonInt(node, "annotations", 0), Bookmarks: jsonInt(node, "bookmarks", 0),
		Images: []*PdfTaggedImage{}, PagesWithoutText: jsonInts(jsonNode(node, "pagesWithoutText")), UntaggedPages: jsonInts(jsonNode(node, "untaggedPages")),
		FontsNotEmbedded: jsonStrings(jsonNode(node, "fontsNotEmbedded")), StandardFontsReplaced: jsonStrings(jsonNode(node, "standardFontsReplaced")),
		FontsWithoutUnicode: jsonStrings(jsonNode(node, "fontsWithoutUnicode")),
	}
	for _, entry := range jsonItems(jsonNode(node, "images")) {
		result.Images = append(result.Images, &PdfTaggedImage{
			PageNumber: jsonInt(entry, "pageNumber", 0), Index: jsonInt(entry, "index", 0), Bounds: readRectValue(jsonNode(entry, "bounds")),
			AlternativeText: jsonText(entry, "alternativeText", ""), IsDrawing: jsonBool(entry, "isDrawing", false),
		})
	}
	return result
}

func jsonInts(node any) []int {
	values := []int{}
	for _, item := range jsonItems(node) {
		if number, ok := item.(float64); ok {
			values = append(values, int(number))
		}
	}
	return values
}

func jsonStrings(node any) []string {
	values := []string{}
	for _, item := range jsonItems(node) {
		if text, ok := item.(string); ok {
			values = append(values, text)
		}
	}
	return values
}
