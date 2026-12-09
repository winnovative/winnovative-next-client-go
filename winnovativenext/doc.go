// Package winnovativenext is the Go client of the Winnovative PDF Next Self-hosted Service: the converters of HTML,
// Word, Excel, RTF and Markdown documents to PDF, of HTML pages and PDF pages to images and of
// HTML, Word, Excel, RTF and PDF documents to Markdown, the types that create, edit, merge,
// split, redact and tag PDF documents, and the extraction of text and images from PDF.
//
// The address of the service and the API key are set once, at application start, with
// [SetDefaultConnection] and [NewServiceConnection]; the converters and the other types created
// afterwards use that connection. Every call that reaches the service returns an error as its
// last value, a [*ServiceError] with the error code, the HTTP status and the request id when
// the service refused the request or failed.
//
//	connection := winnovativenext.NewServiceConnection("http://127.0.0.1:8460", os.Getenv("WINNOVATIVE_API_KEY"))
//	winnovativenext.SetDefaultConnection(connection)
//
//	converter := winnovativenext.NewHtmlToPdfConverter()
//	if err := converter.ConvertUrlToFile("https://www.example.com", "page.pdf"); err != nil {
//		log.Fatal(err)
//	}
package winnovativenext
