package winnovativenext

import (
	"errors"
	"path/filepath"
)

// AddStartPdf adds a PDF, given as bytes, before the converted content.
func (o *PdfDocumentOptions) AddStartPdf(pdf []byte) {
	o.StartPdfs = append(o.StartPdfs, pdf)
}

// AddStartPdfFromFile adds the PDF at the given path before the converted content.
func (o *PdfDocumentOptions) AddStartPdfFromFile(pdfFilePath string) error {
	data, err := readFile(pdfFilePath)
	if err != nil {
		return err
	}
	o.AddStartPdf(data)
	return nil
}

// AddEndPdf adds a PDF, given as bytes, after the converted content.
func (o *PdfDocumentOptions) AddEndPdf(pdf []byte) {
	o.EndPdfs = append(o.EndPdfs, pdf)
}

// AddEndPdfFromFile adds the PDF at the given path after the converted content.
func (o *PdfDocumentOptions) AddEndPdfFromFile(pdfFilePath string) error {
	data, err := readFile(pdfFilePath)
	if err != nil {
		return err
	}
	o.AddEndPdf(data)
	return nil
}

// AddFileAttachment attaches a file to the produced document (the attachments panel of the viewer).
func (o *PdfDocumentOptions) AddFileAttachment(fileAttachment *PdfFileAttachment) error {
	if fileAttachment == nil {
		return errors.New("an attachment is required")
	}
	o.FileAttachments = append(o.FileAttachments, fileAttachment)
	return nil
}

// AddElectronicInvoice embeds a Factur-X / ZUGFeRD electronic invoice or an Order-X electronic
// order in the produced PDF/A-3 document, with the identification metadata the receiving software
// looks for. The document standard must be PDF/A-3 (PdfA3b, PdfA3u, PdfA3a or PdfUa1PdfA3a).
func (o *PdfDocumentOptions) AddElectronicInvoice(invoice *ElectronicInvoice) error {
	if invoice == nil {
		return errors.New("an invoice is required")
	}
	o.ElectronicInvoice = invoice
	return nil
}

// AddHtmlTemplate adds an HTML template repeated on the produced pages, rendering an HTML string;
// a height of 0 means the content height. The alignment of the returned template wins over x and
// y when set.
func (o *PdfDocumentOptions) AddHtmlTemplate(x, y, width, height int, html, htmlBaseUrl string) *PdfHtmlTemplate {
	template := newHtmlTemplateFromHtml(x, y, width, height, html, htmlBaseUrl)
	o.HtmlTemplates = append(o.HtmlTemplates, template)
	return template
}

// AddHtmlTemplateFromUrl adds an HTML template repeated on the produced pages, rendering the page
// at a URL; a height of 0 means the content height.
func (o *PdfDocumentOptions) AddHtmlTemplateFromUrl(x, y, width, height int, htmlSourceUrl string) *PdfHtmlTemplate {
	template := newHtmlTemplateFromUrl(x, y, width, height, htmlSourceUrl)
	o.HtmlTemplates = append(o.HtmlTemplates, template)
	return template
}

// AddStartPdf adds a PDF, given as bytes, before the converted content.
func (o *WordToPdfDocumentOptions) AddStartPdf(pdf []byte) {
	o.StartPdfs = append(o.StartPdfs, pdf)
}

// AddStartPdfFromFile adds the PDF at the given path before the converted content.
func (o *WordToPdfDocumentOptions) AddStartPdfFromFile(pdfFilePath string) error {
	data, err := readFile(pdfFilePath)
	if err != nil {
		return err
	}
	o.AddStartPdf(data)
	return nil
}

// AddEndPdf adds a PDF, given as bytes, after the converted content.
func (o *WordToPdfDocumentOptions) AddEndPdf(pdf []byte) {
	o.EndPdfs = append(o.EndPdfs, pdf)
}

// AddEndPdfFromFile adds the PDF at the given path after the converted content.
func (o *WordToPdfDocumentOptions) AddEndPdfFromFile(pdfFilePath string) error {
	data, err := readFile(pdfFilePath)
	if err != nil {
		return err
	}
	o.AddEndPdf(data)
	return nil
}

// AddFileAttachment attaches a file to the produced document (the attachments panel of the viewer).
func (o *WordToPdfDocumentOptions) AddFileAttachment(fileAttachment *PdfFileAttachment) error {
	if fileAttachment == nil {
		return errors.New("an attachment is required")
	}
	o.FileAttachments = append(o.FileAttachments, fileAttachment)
	return nil
}

// AddElectronicInvoice embeds a Factur-X / ZUGFeRD electronic invoice or an Order-X electronic
// order in the produced PDF/A-3 document. The document standard must be PDF/A-3 (PdfA3b, PdfA3u,
// PdfA3a or PdfUa1PdfA3a).
func (o *WordToPdfDocumentOptions) AddElectronicInvoice(invoice *ElectronicInvoice) error {
	if invoice == nil {
		return errors.New("an invoice is required")
	}
	o.ElectronicInvoice = invoice
	return nil
}

// AddStartPdf adds a PDF, given as bytes, before the converted content.
func (o *ExcelToPdfDocumentOptions) AddStartPdf(pdf []byte) {
	o.StartPdfs = append(o.StartPdfs, pdf)
}

// AddStartPdfFromFile adds the PDF at the given path before the converted content.
func (o *ExcelToPdfDocumentOptions) AddStartPdfFromFile(pdfFilePath string) error {
	data, err := readFile(pdfFilePath)
	if err != nil {
		return err
	}
	o.AddStartPdf(data)
	return nil
}

// AddEndPdf adds a PDF, given as bytes, after the converted content.
func (o *ExcelToPdfDocumentOptions) AddEndPdf(pdf []byte) {
	o.EndPdfs = append(o.EndPdfs, pdf)
}

// AddEndPdfFromFile adds the PDF at the given path after the converted content.
func (o *ExcelToPdfDocumentOptions) AddEndPdfFromFile(pdfFilePath string) error {
	data, err := readFile(pdfFilePath)
	if err != nil {
		return err
	}
	o.AddEndPdf(data)
	return nil
}

// AddFileAttachment attaches a file to the produced document (the attachments panel of the viewer).
func (o *ExcelToPdfDocumentOptions) AddFileAttachment(fileAttachment *PdfFileAttachment) error {
	if fileAttachment == nil {
		return errors.New("an attachment is required")
	}
	o.FileAttachments = append(o.FileAttachments, fileAttachment)
	return nil
}

// AddElectronicInvoice embeds a Factur-X / ZUGFeRD electronic invoice or an Order-X electronic
// order in the produced PDF/A-3 document. The document standard must be PDF/A-3 (PdfA3b, PdfA3u,
// PdfA3a or PdfUa1PdfA3a).
func (o *ExcelToPdfDocumentOptions) AddElectronicInvoice(invoice *ElectronicInvoice) error {
	if invoice == nil {
		return errors.New("an invoice is required")
	}
	o.ElectronicInvoice = invoice
	return nil
}

// AddStartPdf adds a PDF, given as bytes, before the converted content.
func (o *RtfToPdfDocumentOptions) AddStartPdf(pdf []byte) {
	o.StartPdfs = append(o.StartPdfs, pdf)
}

// AddStartPdfFromFile adds the PDF at the given path before the converted content.
func (o *RtfToPdfDocumentOptions) AddStartPdfFromFile(pdfFilePath string) error {
	data, err := readFile(pdfFilePath)
	if err != nil {
		return err
	}
	o.AddStartPdf(data)
	return nil
}

// AddEndPdf adds a PDF, given as bytes, after the converted content.
func (o *RtfToPdfDocumentOptions) AddEndPdf(pdf []byte) {
	o.EndPdfs = append(o.EndPdfs, pdf)
}

// AddEndPdfFromFile adds the PDF at the given path after the converted content.
func (o *RtfToPdfDocumentOptions) AddEndPdfFromFile(pdfFilePath string) error {
	data, err := readFile(pdfFilePath)
	if err != nil {
		return err
	}
	o.AddEndPdf(data)
	return nil
}

// AddFileAttachment attaches a file to the produced document (the attachments panel of the viewer).
func (o *RtfToPdfDocumentOptions) AddFileAttachment(fileAttachment *PdfFileAttachment) error {
	if fileAttachment == nil {
		return errors.New("an attachment is required")
	}
	o.FileAttachments = append(o.FileAttachments, fileAttachment)
	return nil
}

// AddElectronicInvoice embeds a Factur-X / ZUGFeRD electronic invoice or an Order-X electronic
// order in the produced PDF/A-3 document. The document standard must be PDF/A-3 (PdfA3b, PdfA3u,
// PdfA3a or PdfUa1PdfA3a).
func (o *RtfToPdfDocumentOptions) AddElectronicInvoice(invoice *ElectronicInvoice) error {
	if invoice == nil {
		return errors.New("an invoice is required")
	}
	o.ElectronicInvoice = invoice
	return nil
}

// AddStartPdf adds a PDF, given as bytes, before the converted content.
func (o *MarkdownToPdfDocumentOptions) AddStartPdf(pdf []byte) {
	o.StartPdfs = append(o.StartPdfs, pdf)
}

// AddStartPdfFromFile adds the PDF at the given path before the converted content.
func (o *MarkdownToPdfDocumentOptions) AddStartPdfFromFile(pdfFilePath string) error {
	data, err := readFile(pdfFilePath)
	if err != nil {
		return err
	}
	o.AddStartPdf(data)
	return nil
}

// AddEndPdf adds a PDF, given as bytes, after the converted content.
func (o *MarkdownToPdfDocumentOptions) AddEndPdf(pdf []byte) {
	o.EndPdfs = append(o.EndPdfs, pdf)
}

// AddEndPdfFromFile adds the PDF at the given path after the converted content.
func (o *MarkdownToPdfDocumentOptions) AddEndPdfFromFile(pdfFilePath string) error {
	data, err := readFile(pdfFilePath)
	if err != nil {
		return err
	}
	o.AddEndPdf(data)
	return nil
}

// AddFileAttachment attaches a file to the produced document (the attachments panel of the viewer).
func (o *MarkdownToPdfDocumentOptions) AddFileAttachment(fileAttachment *PdfFileAttachment) error {
	if fileAttachment == nil {
		return errors.New("an attachment is required")
	}
	o.FileAttachments = append(o.FileAttachments, fileAttachment)
	return nil
}

// AddElectronicInvoice embeds a Factur-X / ZUGFeRD electronic invoice or an Order-X electronic
// order in the produced PDF/A-3 document. The document standard must be PDF/A-3 (PdfA3b, PdfA3u,
// PdfA3a or PdfUa1PdfA3a).
func (o *MarkdownToPdfDocumentOptions) AddElectronicInvoice(invoice *ElectronicInvoice) error {
	if invoice == nil {
		return errors.New("an invoice is required")
	}
	o.ElectronicInvoice = invoice
	return nil
}

func (o *PdfDocumentOptions) isForced(field string) bool {
	return o.forced[field]
}

func newHtmlTemplateFromHtml(x, y, width, height int, html, htmlBaseUrl string) *PdfHtmlTemplate {
	template := NewPdfHtmlTemplate()
	template.X, template.Y, template.Width, template.Height = x, y, width, height
	template.Html = html
	template.HtmlBaseUrl = htmlBaseUrl
	return template
}

func newHtmlTemplateFromUrl(x, y, width, height int, htmlSourceUrl string) *PdfHtmlTemplate {
	template := NewPdfHtmlTemplate()
	template.X, template.Y, template.Width, template.Height = x, y, width, height
	template.HtmlSourceUrl = htmlSourceUrl
	return template
}

// Align sets the alignment of the template on the page, which wins over X and Y, and returns the template.
func (t *PdfHtmlTemplate) Align(horizontalAlign PdfTemplateHorizontalAlign, verticalAlign PdfTemplateVerticalAlign) *PdfHtmlTemplate {
	t.HorizontalAlign = horizontalAlign
	t.VerticalAlign = verticalAlign
	return t
}

func newPdfTemplate(x, y, width, height int, hAlign PdfTemplateHorizontalAlign, vAlign PdfTemplateVerticalAlign) *PdfTemplate {
	template := NewPdfTemplate()
	template.X, template.Y, template.Width, template.Height = x, y, width, height
	template.HorizontalAlign, template.VerticalAlign = hAlign, vAlign
	return template
}

func (t *PdfTemplate) add(op string, element any) {
	t.commands = append(t.commands, &pdfCommand{op: op, element: element})
}

// AddText draws text in the template.
func (t *PdfTemplate) AddText(element *PdfTextElement) *PdfTextRenderInfo {
	t.add("addText", element)
	return &PdfTextRenderInfo{}
}

// AddImage draws an image in the template.
func (t *PdfTemplate) AddImage(element *PdfImageElement) *PdfImageRenderInfo {
	t.add("addImage", element)
	return &PdfImageRenderInfo{}
}

// AddRectangle draws a rectangle in the template.
func (t *PdfTemplate) AddRectangle(element *PdfRectangleElement) *PdfElementRenderInfo {
	t.add("addRectangle", element)
	return &PdfElementRenderInfo{}
}

// AddRoundedRectangle draws a rectangle with rounded corners in the template.
func (t *PdfTemplate) AddRoundedRectangle(element *PdfRoundedRectangleElement) *PdfElementRenderInfo {
	t.add("addRoundedRectangle", element)
	return &PdfElementRenderInfo{}
}

// AddLine draws a straight line in the template.
func (t *PdfTemplate) AddLine(element *PdfLineElement) *PdfElementRenderInfo {
	t.add("addLine", element)
	return &PdfElementRenderInfo{}
}

// AddCircle draws a circle in the template.
func (t *PdfTemplate) AddCircle(element *PdfCircleElement) *PdfElementRenderInfo {
	t.add("addCircle", element)
	return &PdfElementRenderInfo{}
}

// AddEllipse draws an ellipse in the template.
func (t *PdfTemplate) AddEllipse(element *PdfEllipseElement) *PdfElementRenderInfo {
	t.add("addEllipse", element)
	return &PdfElementRenderInfo{}
}

// AddArc draws an elliptical arc in the template.
func (t *PdfTemplate) AddArc(element *PdfArcElement) *PdfElementRenderInfo {
	t.add("addArc", element)
	return &PdfElementRenderInfo{}
}

// AddPolyline draws an open polyline in the template.
func (t *PdfTemplate) AddPolyline(element *PdfPolylineElement) *PdfElementRenderInfo {
	t.add("addPolyline", element)
	return &PdfElementRenderInfo{}
}

// AddPolygon draws a closed polygon in the template.
func (t *PdfTemplate) AddPolygon(element *PdfPolygonElement) *PdfElementRenderInfo {
	t.add("addPolygon", element)
	return &PdfElementRenderInfo{}
}

// AddPath draws a path of move, line and curve operations in the template.
func (t *PdfTemplate) AddPath(element *PdfPathElement) *PdfElementRenderInfo {
	t.add("addPath", element)
	return &PdfElementRenderInfo{}
}

// Commands returns the number of drawing operations added to the template.
func (t *PdfTemplate) Commands() int {
	return len(t.commands)
}

// MoveTo begins a new subpath at the point and returns the element, so calls can be chained.
func (e *PdfPathElement) MoveTo(x, y float32) *PdfPathElement {
	e.Operations = append(e.Operations, PdfPathMoveTo(x, y))
	return e
}

// LineTo draws a straight line from the current point to the point and returns the element.
func (e *PdfPathElement) LineTo(x, y float32) *PdfPathElement {
	e.Operations = append(e.Operations, PdfPathLineTo(x, y))
	return e
}

// CurveTo draws a cubic Bezier curve with two control points, ending at the third point, and
// returns the element.
func (e *PdfPathElement) CurveTo(x1, y1, x2, y2, x3, y3 float32) *PdfPathElement {
	e.Operations = append(e.Operations, PdfPathCurveTo(x1, y1, x2, y2, x3, y3))
	return e
}

// Close closes the current subpath back to its starting point and returns the element.
func (e *PdfPathElement) Close() *PdfPathElement {
	e.Operations = append(e.Operations, PdfPathClose())
	return e
}

func (e *PdfTextElement) copyForFragment(fragment string) *PdfTextElement {
	element := NewPdfTextElementWithFont(fragment, e.Font)
	element.X, element.Y, element.Width = e.X, e.Y, e.Width
	element.Alignment, element.Leading, element.Direction = e.Alignment, e.Leading, e.Direction
	element.RotationDegrees, element.RotationPivot, element.Opacity = e.RotationDegrees, e.RotationPivot, e.Opacity
	element.BackgroundColor, element.BackgroundOpacity = e.BackgroundColor, e.BackgroundOpacity
	element.Accessibility = e.Accessibility
	element.ContinueOnNextPage = false
	return element
}

// SetImage sets the background image of the appearance from image data (JPEG, PNG or WebP);
// keepAspect preserves the aspect ratio of the image.
func (a *PdfDigitalSignatureAppearance) SetImage(imageData []byte, keepAspect bool) error {
	if len(imageData) == 0 {
		return errors.New("the image data is required")
	}
	a.Image = imageData
	a.KeepAspect = keepAspect
	return nil
}

// SetImageFromFile sets the background image of the appearance from an image file.
func (a *PdfDigitalSignatureAppearance) SetImageFromFile(imageFile string, keepAspect bool) error {
	data, err := readFile(imageFile)
	if err != nil {
		return err
	}
	return a.SetImage(data, keepAspect)
}

// NewPdfFileAttachmentFromBytes creates an attachment from bytes, embedded in the produced PDF.
func NewPdfFileAttachmentFromBytes(data []byte, fileName string) (*PdfFileAttachment, error) {
	if fileName == "" {
		return nil, errors.New("a file name is required")
	}
	if data == nil {
		return nil, errors.New("the attachment data is required")
	}
	attachment := NewPdfFileAttachment()
	attachment.Data = data
	attachment.FileName = fileName
	return attachment, nil
}

// NewPdfFileAttachmentFromFile creates an attachment read from disk; the name comes from the path.
func NewPdfFileAttachmentFromFile(filePath string) (*PdfFileAttachment, error) {
	data, err := readFile(filePath)
	if err != nil {
		return nil, err
	}
	return NewPdfFileAttachmentFromBytes(data, filepath.Base(filePath))
}

// NewPdfFileAttachmentFromExternalPath creates an attachment from a file on this machine; the
// service cannot reach a path here, so the file is embedded like NewPdfFileAttachmentFromFile.
func NewPdfFileAttachmentFromExternalPath(filePath string) (*PdfFileAttachment, error) {
	return NewPdfFileAttachmentFromFile(filePath)
}

// NewPdfFileAttachmentFromUrl creates an attachment downloaded here and embedded in the produced PDF.
func NewPdfFileAttachmentFromUrl(address string) (*PdfFileAttachment, error) {
	data, err := download(address)
	if err != nil {
		return nil, err
	}
	return NewPdfFileAttachmentFromBytes(data, downloadName(address))
}

// NewPdfFileAttachmentAnnotationFromBytes creates an attachment annotation from bytes, with its
// icon on the given page.
func NewPdfFileAttachmentAnnotationFromBytes(data []byte, fileName string, pageNumber int, x, y float32) (*PdfFileAttachmentAnnotation, error) {
	if fileName == "" {
		return nil, errors.New("a file name is required")
	}
	if data == nil {
		return nil, errors.New("the attachment data is required")
	}
	annotation := NewPdfFileAttachmentAnnotation()
	annotation.Data = data
	annotation.FileName = fileName
	annotation.PageNumber = pageNumber
	annotation.X, annotation.Y = x, y
	return annotation, nil
}

// NewPdfFileAttachmentAnnotationFromFile creates an attachment annotation read from disk, with
// its icon on the given page; the name shown is the file name.
func NewPdfFileAttachmentAnnotationFromFile(filePath string, pageNumber int, x, y float32) (*PdfFileAttachmentAnnotation, error) {
	data, err := readFile(filePath)
	if err != nil {
		return nil, err
	}
	return NewPdfFileAttachmentAnnotationFromBytes(data, filepath.Base(filePath), pageNumber, x, y)
}

// NewPdfFileAttachmentAnnotationFromExternalPath creates an attachment annotation from a file on
// this machine; the service cannot reach a path here, so the file is embedded.
func NewPdfFileAttachmentAnnotationFromExternalPath(filePath string, pageNumber int, x, y float32) (*PdfFileAttachmentAnnotation, error) {
	return NewPdfFileAttachmentAnnotationFromFile(filePath, pageNumber, x, y)
}

// NewPdfFileAttachmentAnnotationFromUrl creates an attachment annotation downloaded here and
// embedded in the produced PDF; the name shown is the last path segment of the URL.
func NewPdfFileAttachmentAnnotationFromUrl(address string, pageNumber int, x, y float32) (*PdfFileAttachmentAnnotation, error) {
	data, err := download(address)
	if err != nil {
		return nil, err
	}
	return NewPdfFileAttachmentAnnotationFromBytes(data, downloadName(address), pageNumber, x, y)
}

// CreatePdfTextAnnotation creates a sticky-note annotation; the contents are also the accessible
// description.
func CreatePdfTextAnnotation(contents string, pageNumber int, x, y float32) (*PdfTextAnnotation, error) {
	if contents == "" {
		return nil, errors.New("the contents of the annotation are required")
	}
	annotation := NewPdfTextAnnotation()
	annotation.Contents = contents
	annotation.PageNumber = pageNumber
	annotation.X, annotation.Y = x, y
	return annotation, nil
}

func placeLink(pageNumber int, x, y, width, height float32) (*PdfLinkAnnotation, error) {
	if width <= 0 {
		return nil, errors.New("the width must be greater than 0")
	}
	if height <= 0 {
		return nil, errors.New("the height must be greater than 0")
	}
	annotation := NewPdfLinkAnnotation()
	annotation.PageNumber = pageNumber
	annotation.X, annotation.Y, annotation.Width, annotation.Height = x, y, width, height
	return annotation, nil
}

// NewPdfLinkAnnotationFromUrl creates a clickable area that opens an external URL.
func NewPdfLinkAnnotationFromUrl(address string, pageNumber int, x, y, width, height float32) (*PdfLinkAnnotation, error) {
	if address == "" {
		return nil, errors.New("a URL is required")
	}
	annotation, err := placeLink(pageNumber, x, y, width, height)
	if err != nil {
		return nil, err
	}
	annotation.Url = address
	return annotation, nil
}

// NewPdfLinkAnnotationToPage creates a clickable area that jumps to another page, fitting the whole page.
func NewPdfLinkAnnotationToPage(targetPageNumber int, pageNumber int, x, y, width, height float32) (*PdfLinkAnnotation, error) {
	annotation, err := placeLink(pageNumber, x, y, width, height)
	if err != nil {
		return nil, err
	}
	annotation.TargetPage = targetPageNumber
	return annotation, nil
}

// NewPdfLinkAnnotationToPageLocation creates a clickable area that jumps to a location on another page.
func NewPdfLinkAnnotationToPageLocation(targetPageNumber int, location *PdfLinkPageLocation, pageNumber int, x, y, width, height float32) (*PdfLinkAnnotation, error) {
	if location == nil {
		return nil, errors.New("a location is required")
	}
	annotation, err := NewPdfLinkAnnotationToPage(targetPageNumber, pageNumber, x, y, width, height)
	if err != nil {
		return nil, err
	}
	annotation.Location = location
	return annotation, nil
}
