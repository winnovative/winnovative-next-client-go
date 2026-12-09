package winnovativenext

import (
	"errors"
	"strings"
)

// NewPdfHtmlElement creates an element from an HTML string and a base URL that resolves its
// relative references; an empty base URL means none.
func NewPdfHtmlElement(html, htmlBaseUrl string) *PdfHtmlElement {
	element := newPdfHtmlElement()
	element.html, element.htmlBaseUrl = html, htmlBaseUrl
	return element
}

// NewPdfHtmlElementFromUrl creates an element from the HTML page at a URL.
func NewPdfHtmlElementFromUrl(htmlSourceUrl string) (*PdfHtmlElement, error) {
	if htmlSourceUrl == "" {
		return nil, errors.New("the URL cannot be empty")
	}
	element := newPdfHtmlElement()
	element.htmlSourceUrl = htmlSourceUrl
	return element, nil
}

// NewPdfHtmlImageElement creates an element that renders an HTML string as an image, with a base
// URL that resolves its relative references; an empty base URL means none.
func NewPdfHtmlImageElement(html, htmlBaseUrl string) *PdfHtmlImageElement {
	element := newPdfHtmlImageElement()
	element.Html, element.BaseUrl = html, htmlBaseUrl
	return element
}

// NewPdfHtmlImageElementFromUrl creates an element that renders the HTML page at a URL as an image.
func NewPdfHtmlImageElementFromUrl(htmlSourceUrl string) (*PdfHtmlImageElement, error) {
	if htmlSourceUrl == "" {
		return nil, errors.New("the URL cannot be empty")
	}
	element := newPdfHtmlImageElement()
	element.Url = htmlSourceUrl
	return element, nil
}

// NewPdfPageElement creates an element that draws a page of a PDF document; the page number is
// 1-based.
func NewPdfPageElement(pdfData []byte, pageNumber int) (*PdfPageElement, error) {
	if len(pdfData) == 0 {
		return nil, errors.New("the PDF data cannot be empty")
	}
	if pageNumber < 1 {
		return nil, errors.New("the page number must be 1 or greater")
	}
	element := newPdfPageElement()
	element.pdfData, element.PageNumber = pdfData, pageNumber
	return element, nil
}

// NewPdfPageElementFromFile creates an element that draws a page of a PDF file; the page number
// is 1-based.
func NewPdfPageElementFromFile(filePath string, pageNumber int) (*PdfPageElement, error) {
	data, err := readFile(filePath)
	if err != nil {
		return nil, err
	}
	return NewPdfPageElement(data, pageNumber)
}

// NewPdfWordElement creates an element from the bytes of a Word document (DOCX).
func NewPdfWordElement(wordData []byte) (*PdfWordElement, error) {
	if len(wordData) == 0 {
		return nil, errors.New("the Word document data cannot be empty")
	}
	element := newPdfWordElement()
	element.wordData = wordData
	return element, nil
}

// NewPdfWordElementFromFile creates an element from a Word document file (DOCX).
func NewPdfWordElementFromFile(filePath string) (*PdfWordElement, error) {
	data, err := readFile(filePath)
	if err != nil {
		return nil, err
	}
	return NewPdfWordElement(data)
}

// NewPdfExcelElement creates an element from the bytes of an Excel workbook (XLSX).
func NewPdfExcelElement(excelData []byte) (*PdfExcelElement, error) {
	if len(excelData) == 0 {
		return nil, errors.New("the Excel workbook data cannot be empty")
	}
	element := newPdfExcelElement()
	element.excelData = excelData
	return element, nil
}

// NewPdfExcelElementFromFile creates an element from an Excel workbook file (XLSX).
func NewPdfExcelElementFromFile(filePath string) (*PdfExcelElement, error) {
	data, err := readFile(filePath)
	if err != nil {
		return nil, err
	}
	return NewPdfExcelElement(data)
}

// NewPdfRtfElement creates an element from the bytes of an RTF document.
func NewPdfRtfElement(rtfData []byte) (*PdfRtfElement, error) {
	if len(rtfData) == 0 {
		return nil, errors.New("the RTF document data cannot be empty")
	}
	element := newPdfRtfElement()
	element.rtfData = rtfData
	return element, nil
}

// NewPdfRtfElementFromString creates an element from RTF content (a string that contains the RTF
// header) or from the path of an RTF file.
func NewPdfRtfElementFromString(rtfContentOrFilePath string) (*PdfRtfElement, error) {
	if rtfContentOrFilePath == "" {
		return nil, errors.New("the RTF content or file path cannot be empty")
	}
	if strings.Contains(rtfContentOrFilePath, `{\rtf`) {
		return NewPdfRtfElement([]byte(rtfContentOrFilePath))
	}
	data, err := readFile(rtfContentOrFilePath)
	if err != nil {
		return nil, err
	}
	return NewPdfRtfElement(data)
}

// NewPdfMarkdownElement creates an element from Markdown content and a base URL that resolves its
// relative links and images; an empty base URL means none.
func NewPdfMarkdownElement(markdownContent, baseUrl string) *PdfMarkdownElement {
	element := newPdfMarkdownElement()
	element.markdownContent, element.baseUrl = markdownContent, baseUrl
	return element
}

// NewPdfMarkdownElementFromFile creates an element from a Markdown file. Relative links and images
// are not resolved; to resolve them, create the element from the content and a base URL.
func NewPdfMarkdownElementFromFile(filePath string) (*PdfMarkdownElement, error) {
	if filePath == "" {
		return nil, errors.New("the Markdown file path cannot be empty")
	}
	data, err := readFile(filePath)
	if err != nil {
		return nil, err
	}
	return NewPdfMarkdownElement(string(data), ""), nil
}
