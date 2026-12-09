// Smoke test of the Winnovative.Pdf.Next Go client against a running Winnovative.Pdf.Next service.
//
// Nine checks against a running service.
//
//	go run ./samples/smoke [endpoint] [api-key]      default http://127.0.0.1:8460
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/winnovative/winnovative-next-client-go/v21/winnovativenext"
)

var (
	outDir     = filepath.Join(os.TempDir(), "winnovative-next-smoke")
	connection *winnovativenext.ServiceConnection
	failed     = 0
)

func main() {
	endpoint := "http://127.0.0.1:8460"
	apiKey := os.Getenv("WINNOVATIVE_API_KEY")
	if len(os.Args) > 1 {
		endpoint = os.Args[1]
	}
	if len(os.Args) > 2 {
		apiKey = os.Args[2]
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	connection = winnovativenext.SetDefaultConnection(winnovativenext.NewServiceConnection(endpoint, apiKey))

	check("service info", serviceInfo)
	check("HTML to PDF with native options", htmlToPdf)
	check("PdfDocument with lazy measure, shapes and HTML template", documentWithLazyMeasure)
	check("PdfEditor with stamp and security", editWithSecurity)
	check("PdfMerge with merge info", merge)
	check("PDF to text and find text", textAndFind)
	check("HTML and PDF to Markdown", markdown)
	check("PDF tagging and tagged PDF to Markdown", tagging)
	check("typed error", typedError)

	if failed == 0 {
		fmt.Println("All checks passed.")
	} else {
		fmt.Printf("%d check(s) failed.\n", failed)
	}
	os.Exit(failed)
}

func check(name string, test func() (string, error)) {
	result, err := test()
	if err != nil {
		failed++
		fmt.Printf("FAIL %s: %v\n", name, err)
		return
	}
	fmt.Printf("PASS %s: %s\n", name, result)
}

func serviceInfo() (string, error) {
	info, err := connection.GetServiceInfo()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("service %s, api %d, engine %s, %s", info.ServiceVersion, info.ApiVersion, info.EngineVersion, info.LicenseMode), nil
}

func htmlToPdf() (string, error) {
	converter := winnovativenext.NewHtmlToPdfConverter()
	converter.SetHtmlViewerWidth(800)
	converter.HtmlElementsInfoSelector = "h1"
	converter.PdfDocumentOptions.PdfPageSize = winnovativenext.PdfPageSizeA4
	converter.PdfDocumentOptions.PdfPageOrientation = winnovativenext.PdfPageOrientationLandscape
	converter.PdfDocumentOptions.TopMargin = 20
	converter.PdfDocumentOptions.PdfHtmlFooter.Html = "<div style='text-align:center'>Page {page_number} of {total_pages}</div>"
	converter.PdfSecurityOptions.OwnerPassword = "secret"
	converter.PdfSecurityOptions.CanPrint = false
	converter.HttpRequestHeaders.Add("X-Tenant", "acme")

	pdf, err := converter.ConvertHtml("<h1>Invoice 12</h1><p>native names</p>", "")
	if err != nil {
		return "", err
	}
	if err := write("html.pdf", pdf); err != nil {
		return "", err
	}
	page := "none"
	if elements := converter.HtmlElementsInfo.Elements(); len(elements) > 0 && len(elements[0].RenderedRectangles) > 0 {
		page = fmt.Sprint(elements[0].RenderedRectangles[0].PageNumber)
	}
	return fmt.Sprintf("%d bytes, %d page(s), h1 on page %s", len(pdf), converter.ConversionInfo.TotalPages, page), nil
}

func documentWithLazyMeasure() (string, error) {
	settings := winnovativenext.NewPdfDocumentCreateSettings()
	settings.PageSize = winnovativenext.PdfPageSizeA4
	settings.Margins = winnovativenext.NewPdfMarginsAll(36)
	document := winnovativenext.NewPdfDocument(settings)
	document.PdfDocumentInfo.Title = "Smoke test"
	font := winnovativenext.PdfFontManager.CreateStandardFont(winnovativenext.PdfStandardFontHelveticaBold, 14, winnovativenext.PdfFontStyleNormal, winnovativenext.PdfColorDarkBlue)
	title := winnovativenext.NewPdfTextElementWithFont("Hello from the Winnovative.Pdf.Next client", font)
	title.Width = float32(document.ContentWidth())
	info := document.AddText(title)
	rectangle, err := info.LastPageRectangle()
	if err != nil {
		return "", err
	}
	bottom := rectangle.Bounds.Bottom()
	box := winnovativenext.NewPdfRectangleElementAt(0, bottom+10, float32(document.ContentWidth()), 40)
	box.FillColor = winnovativenext.PdfColorLightYellow
	box.BorderColor = winnovativenext.PdfColorNone
	document.AddRectangle(box)
	line := winnovativenext.NewPdfLineElementAt(0, bottom+60, float32(document.ContentWidth()), bottom+60)
	line.LineColor = winnovativenext.PdfColorRed
	document.AddLine(line)
	document.AddHtmlTemplate(0, document.ContentHeight()-30, document.ContentWidth(), 0,
		"<div style='font-size:10px'>Template on every page</div>", "")
	pdf, err := document.Save()
	if err != nil {
		return "", err
	}
	if err := write("document.pdf", pdf); err != nil {
		return "", err
	}
	return fmt.Sprintf("%d bytes, title bottom at %.1f", len(pdf), bottom), nil
}

func editWithSecurity() (string, error) {
	editor, err := winnovativenext.NewPdfEditorFromFile(filepath.Join(outDir, "document.pdf"), "")
	if err != nil {
		return "", err
	}
	pages, err := editor.PageCount()
	if err != nil {
		return "", err
	}
	stamp := winnovativenext.NewPdfTextElementWithFont("CONFIDENTIAL",
		winnovativenext.PdfFontManager.CreateStandardFont(winnovativenext.PdfStandardFontHelvetica, 40, winnovativenext.PdfFontStyleNormal, winnovativenext.PdfColorRed))
	stamp.X, stamp.Y = 100, 300
	stamp.RotationDegrees = -30
	stamp.Opacity = 0.5
	editor.AddText(1, stamp)
	editor.PdfSecurityOptions.UserPassword = "reader"
	pdf, err := editor.Save()
	if err != nil {
		return "", err
	}
	if err := write("edited.pdf", pdf); err != nil {
		return "", err
	}
	return fmt.Sprintf("%d page(s) in, %d bytes out", pages, len(pdf)), nil
}

func merge() (string, error) {
	request := winnovativenext.NewPdfMerge()
	first, err := request.AddPdfFromFile(filepath.Join(outDir, "html.pdf"), "")
	if err != nil {
		return "", err
	}
	second, err := request.AddPdfFromFile(filepath.Join(outDir, "document.pdf"), "")
	if err != nil {
		return "", err
	}
	if _, err := request.Save(); err != nil {
		return "", err
	}
	return fmt.Sprintf("documents start on pages %d and %d, %d pages out", first, second, request.PdfMergeInfo.TotalPagesProduced), nil
}

func textAndFind() (string, error) {
	source, err := os.ReadFile(filepath.Join(outDir, "document.pdf"))
	if err != nil {
		return "", err
	}
	converter := winnovativenext.NewPdfToTextConverter()
	text, err := converter.ConvertToText(source)
	if err != nil {
		return "", err
	}
	hits, err := converter.FindText(source, "Winnovative", false, false)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d chars, 'Winnovative' found %d time(s)", len(text), len(hits)), nil
}

func markdown() (string, error) {
	fromHtml, err := winnovativenext.NewHtmlToMarkdownConverter().ConvertHtml("<h1>Invoice 12</h1><p>client <a href='https://example.com/'>link</a></p>", "")
	if err != nil {
		return "", err
	}
	if !strings.Contains(fromHtml, "# Invoice 12") {
		return "", errors.New("the heading is missing")
	}
	fromPdf, err := winnovativenext.NewPdfToMarkdownConverter().ConvertFileToMarkdown(filepath.Join(outDir, "document.pdf"))
	if err != nil {
		return "", err
	}
	if !strings.Contains(fromPdf, "Hello from the Winnovative.Pdf.Next client") {
		return "", errors.New("the text is missing")
	}
	return fmt.Sprintf("%d and %d characters", len(fromHtml), len(fromPdf)), nil
}

func tagging() (string, error) {
	tagger, err := winnovativenext.NewPdfTaggerFromFile(filepath.Join(outDir, "document.pdf"), "")
	if err != nil {
		return "", err
	}
	defer tagger.Dispose()
	wasTagged, err := tagger.IsTagged()
	if err != nil {
		return "", err
	}
	tagger.Title = "Smoke test"
	if err := tagger.AutoTag(); err != nil {
		return "", err
	}
	if err := tagger.SaveToFile(filepath.Join(outDir, "tagged.pdf")); err != nil {
		return "", err
	}
	pdf, _ := tagger.Save()
	converter := winnovativenext.NewTaggedPdfToMarkdownConverter()
	if _, err := converter.ConvertToMarkdown(pdf); err != nil {
		return "", err
	}
	if wasTagged || !converter.DocumentStructureUsed {
		return "", errors.New("the document structure was not used")
	}
	pages, _ := tagger.PageCount()
	result := tagger.Result()
	return fmt.Sprintf("%d page(s), %d heading(s), %d paragraph(s), title '%s'", pages, result.Headings, result.Paragraphs, result.Title), nil
}

func typedError() (string, error) {
	converter := winnovativenext.NewHtmlToPdfConverter()
	converter.NavigationTimeout = -5
	_, err := converter.ConvertHtml("<p>x</p>", "")
	var serviceErr *winnovativenext.ServiceError
	if errors.As(err, &serviceErr) {
		category := "no category"
		if errors.Is(err, winnovativenext.ErrInvalidOptions) {
			category = "ErrInvalidOptions"
		}
		return fmt.Sprintf("%s %s (%d)", category, serviceErr.Code, serviceErr.HTTPStatus), nil
	}
	if err != nil {
		return "", err
	}
	return "", errors.New("no error returned")
}

func write(name string, data []byte) error {
	return os.WriteFile(filepath.Join(outDir, name), data, 0o644)
}
