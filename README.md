# Winnovative.Pdf.Next Client SDK for Go

The native Winnovative.Pdf.Next classes over the Winnovative PDF Next Self-hosted Service, for Go applications. Same class and member names, constructors and default values as the library, in Go spelling: point the connection at the service, drop the licensing call, and the rest of the code reads like the native one. Go 1.24 or later, standard library only.

Where to read more: the [Go guide](https://www.winnovative-software.com/help/winnovative-pdf-next-dotnet/html/getting-started-in-go.htm) and the [API reference](https://www.winnovative-software.com/help/winnovative-pdf-next-client-go/index.html) on winnovative-software.com.

```
go get github.com/winnovative/winnovative-next-client-go/v21
```

```go
import "github.com/winnovative/winnovative-next-client-go/v21/winnovativenext"

winnovativenext.SetDefaultConnection(winnovativenext.NewServiceConnection("http://127.0.0.1:8460", apiKey))

converter := winnovativenext.NewHtmlToPdfConverter()
converter.PdfDocumentOptions.PdfPageSize = winnovativenext.PdfPageSizeA4
converter.PdfDocumentOptions.PdfHtmlFooter.Html = "<div>Page {page_number} of {total_pages}</div>"
converter.PdfSecurityOptions.OwnerPassword = "secret"
pdf, err := converter.ConvertHtml(html, baseUrl)
pages := converter.ConversionInfo.TotalPages
```

A document is built with the native Add and Save shape, and an Add returns the render information of the element it adds.

```go
settings := winnovativenext.NewPdfDocumentCreateSettings()
settings.PageSize = winnovativenext.PdfPageSizeA4
settings.Margins = winnovativenext.NewPdfMarginsAll(36)
document := winnovativenext.NewPdfDocument(settings)

font := winnovativenext.PdfFontManager.CreateStandardFont(winnovativenext.PdfStandardFontHelvetica, 12, winnovativenext.PdfFontStyleNormal, winnovativenext.PdfColorBlack)
title := winnovativenext.NewPdfTextElementWithFont("Hello", font)
title.Width = float32(document.ContentWidth())
info := document.AddText(title)
rectangle, err := info.LastPageRectangle()
nextY := rectangle.Bounds.Bottom() + 10

box := winnovativenext.NewPdfRectangleElementAt(0, nextY, float32(document.ContentWidth()), 40)
box.FillColor = winnovativenext.PdfColorLightYellow
box.BorderColor = winnovativenext.PdfColorNone
document.AddRectangle(box)
pdf, err := document.Save()

editor := winnovativenext.NewPdfEditor(pdf, "")
count, err := editor.PageCount()
editor.AddHtmlTemplate(0, 0, 200, 0, "<b>CONFIDENTIAL</b>", "")
stamped, err := editor.Save()
```

Content elements, form fields, bookmarks, page operations, form filling, merge, split and redaction keep the native shape:

```go
report := winnovativenext.NewPdfDocument(winnovativenext.NewPdfDocumentCreateSettings())
element, err := winnovativenext.NewPdfHtmlElementFromUrl("https://www.example.com/report")
report.AddHtml(element)                                         // flows over the pages it needs
err = report.AddFormField(winnovativenext.NewPdfTextField("email", 1, 36, 36, 260, 22))
_, err = report.Bookmarks.Add("Report", 1, winnovativenext.PdfLinkPageLocationFitPage())
reportPdf, err := report.Save()

form := winnovativenext.NewPdfEditor(reportPdf, "")
_, err = form.InsertPage(1, winnovativenext.PdfPageSizeA4, winnovativenext.PdfPageOrientationPortrait)
form.Form().SetValue("email", "jane@example.com")
filled, err := form.Save()

merge := winnovativenext.NewPdfMerge()
first, err := merge.AddPdf(filled, "")                          // the first page of this PDF in the merged one
_, err = merge.AddPdfPagesByRanges(reportPdf, "1-2", "")
_, err = merge.AddBlankPage(winnovativenext.PdfPageSizeA4, winnovativenext.PdfPageOrientationPortrait)
merged, err := merge.Save()

split, err := winnovativenext.NewPdfSplit(merged, "")
parts, err := split.SplitByPageCount(2)

redactor, err := winnovativenext.NewPdfRedactor(merged, "")
found, err := redactor.RedactText("Jane Doe", false, false)
_, err = redactor.RedactTextPattern(`\b\d{3}-\d{2}-\d{4}\b`, nil)   // a regular expression, .NET syntax
_, err = redactor.RedactPersonalData(winnovativenext.PdfPersonalDataTypesEmailAddress | winnovativenext.PdfPersonalDataTypesPhoneNumber)
redacted, err := redactor.Save()

width, err := font.GetTextWidth("Total")
```

## Markdown and PDF tagging

The converters to Markdown and the PDF tagger keep the native shape too. With the File image mode the images are written in the images folder of the converter, a folder of the application, and the Markdown links name that folder.

```go
page, err := winnovativenext.NewHtmlToMarkdownConverter().ConvertUrl("https://www.example.com")

word := winnovativenext.NewWordToMarkdownConverter()
word.ImageMode = winnovativenext.WordToMarkdownImageModeFile
word.ImagesFolder = "out/images"
err = word.ConvertFileToMarkdownFile("contract.docx", "out/contract.md")

fromPdf, err := winnovativenext.NewPdfToMarkdownConverter().ConvertToMarkdownPages(pdf, 1, 3)

tagger, err := winnovativenext.NewPdfTagger(pdf, "")
defer tagger.Dispose()
tagger.Language = "en-US"
tagger.ImageAlternativeTextProvider = func(image *winnovativenext.PdfTaggedImage) string {
	if image.PageNumber == 1 {
		return "Company logo"
	}
	return ""
}
err = tagger.AutoTag()
tagged, err := tagger.Save()
headings := tagger.Result().Headings

fromTags := winnovativenext.NewTaggedPdfToMarkdownConverter()
text, err := fromTags.ConvertToMarkdown(tagged)
usedTags := fromTags.DocumentStructureUsed
```

## Documentation

- [API reference of the `winnovativenext` package](https://www.winnovative-software.com/help/winnovative-pdf-next-client-go/index.html): all its types, functions and constants, the main types with an example.
- [Getting Started with Winnovative PDF Next in Go](https://www.winnovative-software.com/help/winnovative-pdf-next-dotnet/html/getting-started-in-go.htm): the module, the connection to the service and a first conversion.
- [Use the code samples of the documentation in Go](https://www.winnovative-software.com/help/winnovative-pdf-next-dotnet/html/use-the-code-samples-in-other-languages.htm): how the C# samples of the Winnovative PDF Next documentation read in Go. The option names are the same.
- [Winnovative PDF Next for Go](https://www.winnovative-software.com/winnovative-pdf-next-client-go), the page of this module, and the [Winnovative PDF Next Self-hosted Service](https://www.winnovative-software.com/winnovative-pdf-next-service) it works with, started in Docker or installed on Windows, Linux and macOS.
- [Go example program](https://github.com/winnovative/winnovative-next-samples/tree/main/service-clients/go) in the samples repository, ready to build and run.

## Samples

`samples/smoke` checks the main types against a running service: `go run ./samples/smoke http://127.0.0.1:8460 [api-key]`.

## Porting native code

Three changes, as in .NET, Java, Python and Node:

```go
import "github.com/winnovative/winnovative-next-client-go/v21/winnovativenext"       // instead of the native namespace
winnovativenext.SetDefaultConnection(winnovativenext.NewServiceConnection(endpoint, apiKey))   // instead of the license key
converter := winnovativenext.NewHtmlToPdfConverter()                    // or converter.Connection = connection
```

Names keep the engine's spelling: `ConvertHtml`, `PdfDocumentOptions.PdfPageSize`, `HtmlElementsInfoSelector`, `PdfStandardFontHelveticaBold`. Where Go has no counterpart of a native construct, the rule is the same everywhere in the package:

- Every type is created by its constructor, which holds the native default values: `NewHtmlToPdfConverter()`, `NewPdfTextElement()`, `NewPdfRectangleElement()`. Use the constructors: a struct literal does not have the default values.
- The parametered native constructors are named by what they take: `NewPdfTextElementWithFont(text, font)`, `NewPdfRectangleElementAt(x, y, width, height)`, `NewPdfRectangleElementIn(rectangle)`, `NewPdfImageElementFromBytes(bytes)`, `NewPdfImageElementFromFile(path)`, `NewPdfDigitalSignatureFromFile(path, password)`, `NewPdfSignatureFieldAt(name, page, x, y, width, height)`, `NewPdfPolygonElementWith(points...)`.
- Enumerations are typed string constants prefixed with the enumeration name: `PdfPageOrientationLandscape`, `PdfStandardPdfUa1`, `PdfTemplateHorizontalAlignNone`. `PdfFontStyle` stays a set of flags: `PdfFontStyleBold | PdfFontStyleUnderline`.
- A color is a value: `PdfColorRed`, `PdfColorFromHex("#123456")`, `PdfColorFromCmyk(10, 20, 30, 40)`. Where the native code sets a color property to null (no fill, no border), set `PdfColorNone`.
- Named page sizes are `PdfPageSizeA4`, `PdfPageSizeLetter` and the rest; a custom size is `NewPdfPageSize(width, height)`.
- Static classes are package-level values: `PdfFontManager.CreateStandardFont(...)`; optional parameters are given in full (`CreateStandardFont(font, size, PdfFontStyleNormal, PdfColorBlack)`, `CreateRegisteredFont(name, size, style, color, true, nil)`).
- A member that can be absent is a pointer, `nil` when the service reports none: `PdfRenderedRectangle.VisibleBounds` and `QuadPoints`, `PdfImageRenderInfo.VisibleBounds()`.
- The `Add` methods of a `PdfTemplate` return render information that stays empty: template elements are not measured.
- The properties the native library computes in a getter are methods: `converter.HtmlViewerWidth()` and `SetHtmlViewerWidth(...)`, `HtmlViewerZoom()` and `SetHtmlViewerZoom(...)` (setting either switches `LayoutMethod()` to Manual, as the native setters do), `info.LastPageRectangle()`, the invoice's `Profile()`, the editor's `PageCount()` and `IsTaggedPdf()`, a font's `Ascent()` and `GetTextWidth(text)`. Everything that can reach the service returns an error as its last value; nothing panics on a service failure.
- The layout methods take every parameter: `FitBrowserWindowToPage(pageSize, orientation, windowWidth, singlePage)`, `LayoutAtPageWidth(pageSize, orientation, preferCssPageSize, mediaType, zoom, singlePage)`, `PrintLikeChrome(pageSize, orientation, zoom, singlePage)`, `PageWidthFromBrowserWindow(windowWidth, singlePage, zoom)`, `SinglePageOfWidth(widthPt, marginPt)`. An empty orientation means portrait and an empty media type means screen; the native defaults are 1024 pixels, 100 percent, 227 and 14 points.
- An `Add` method with an argument that cannot be used (a nil element) records the error, which `Save`, `Measure` and the render infos return.

Every conversion, save and method that calls the service has a `...Context` twin taking a `context.Context` for cancellation and deadlines: `ConvertHtmlContext`, `ConvertToPdfContext`, `SaveContext`, `MeasureContext`, `AddPdfContext`, `SplitByPageCountContext`, `RedactTextContext`, `GetTextWidthContext`.

Where .NET overloads a method on the type of an argument, Go names the variant: `PdfMerge.AddPdfPagesByRanges`, `PdfSplit.ExtractPagesByRanges`, `PdfRedactor.RedactTextPattern` and `FindTextPattern` (a regular expression with the names of its .NET `RegexOptions`), `PdfDocument.AddPageWithSize`, and the `...FromFile` constructors and methods that read a file.

## Not available in the client

Server-side by nature: licensing, global settings, installation, the loader path properties, the GPU and elevation switches, the local-file access switches, the font registration methods and the `OnPageRendering` predicate of templates, which runs inside the engine (read `PdfTextRenderInfo.Pages()`, `LastPageRectangle()`, `PdfImageRenderInfo` and use the `ShowIn*` page selection instead; `PdfTextElement.OnBeforePageRender`, `OnAfterPageRender` and `OnPageRendered` run in your application). Local files (fonts, font files of the converters, images, PDFs, certificates, attachments, form data) are read by the client, from the machine of your application. A proxy set in `ProxyOptions` is used by the service to load the page. A regular expression given to `PdfRedactor` is evaluated by the service with the .NET syntax.

## Errors

A failed request returns a `*ServiceError` with `Code`, `HTTPStatus`, `Detail` and `RequestID`, wrapping the category of its code: `ErrAuth`, `ErrInvalidOptions`, `ErrPayloadTooLarge`, `ErrRenderTimeout`, `ErrSourcePdf`, `ErrConversion`, `ErrServiceBusy`, `ErrLicense`, `ErrVersionMismatch`. `errors.Is(err, winnovativenext.ErrServiceBusy)` picks the category and `errors.As(err, &serviceError)` the details. Network failures surface as the errors of `net/http`. `connection.RetryOnBusy = true` resends a request answered `503 service_busy` or `429 rate_limited`, honoring `Retry-After` or backing off 1, 2, 4 seconds.
