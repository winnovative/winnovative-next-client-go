package winnovativenext

import (
	"context"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
)

type pdfCommand struct {
	op      string
	page    *int
	element any
}

type pdfDocumentSettings struct {
	PageSize             PdfPageSize                 `wire:"pageSize"`
	PageOrientation      PdfPageOrientation          `wire:"pageOrientation"`
	Margins              PdfMargins                  `wire:"margins"`
	PdfStandard          PdfStandard                 `wire:"pdfStandard"`
	Language             string                      `wire:"language"`
	PdfDocumentInfo      *PdfDocumentInfo            `wire:"pdfDocumentInfo"`
	PdfSecurityOptions   *PdfSecurityOptions         `wire:"pdfSecurityOptions"`
	PdfViewerPreferences *ViewerPreferences          `wire:"pdfViewerPreferences"`
	DigitalSignature     *PdfDigitalSignature        `wire:"digitalSignature"`
	Flatten              bool                        `wire:"flatten"`
	TableOfContents      *PdfDocumentTableOfContents `wire:"tableOfContents"`
	Bookmarks            *PdfBookmarkCollection      `wire:"bookmarks"`
	OpenAction           any                         `wire:"openAction"`
	KeepFieldsSeparate   *bool                       `wire:"keepFieldsSeparate"`
	KeepSourceBookmarks  *bool                       `wire:"keepSourceBookmarks"`
}

func newPdfDocumentSettings() *pdfDocumentSettings {
	return &pdfDocumentSettings{PageOrientation: PdfPageOrientationPortrait, PdfStandard: PdfStandardNone,
		TableOfContents: NewPdfDocumentTableOfContents()}
}

type pageSizeCommand struct {
	PageSize    PdfPageSize        `wire:"pageSize"`
	Orientation PdfPageOrientation `wire:"orientation"`
}

func init() {
	registerDefaults(func() any { return newPdfDocumentSettings() })
}

func pageArgs(pageSize PdfPageSize, orientation PdfPageOrientation, more ...wireField) any {
	args := wireMap{}
	for _, field := range more {
		if field.Value != nil {
			args = append(args, field)
		}
	}
	if !pageSize.IsZero() {
		args = append(args, wireField{"pageSize", pageSize})
	}
	if orientation == PdfPageOrientationLandscape {
		args = append(args, wireField{"orientation", "Landscape"})
	}
	if len(args) == 0 {
		return nil
	}
	return args
}

var nonGeometryOps = map[string]bool{
	"addFileAttachment": true, "addSignatureField": true, "addElectronicInvoice": true, "addLongTermValidation": true,
	"addFormField": true, "addJavaScript": true,
}

func isMeasured(op string) bool {
	return !(strings.HasSuffix(op, "Annotation") || strings.HasPrefix(op, "form.") || nonGeometryOps[op])
}

var pageOps = map[string]bool{
	"addPage": true, "insertPage": true, "movePage": true, "removePage": true, "removePages": true,
	"rotatePage": true, "setPageRotation": true,
}

type pendingInfo struct {
	index   int
	info    any
	flowing bool
}

// PdfCommandQueue is what PdfDocument, PdfEditor and PdfMerge share: the document settings and
// the measurement of the content they add.
type PdfCommandQueue struct {
	// Connection is the connection used for the requests of this object; nil means the package default.
	Connection *ServiceConnection
	// PdfDocumentInfo is the document information written at Save.
	PdfDocumentInfo *PdfDocumentInfo
	// PdfSecurityOptions holds the encryption and permissions applied at Save; untouched means no encryption.
	PdfSecurityOptions *PdfSecurityOptions
	// PdfViewerPreferences holds the viewer preferences written at Save.
	PdfViewerPreferences *ViewerPreferences
	// DigitalSignature is the digital signature applied at Save, or nil.
	DigitalSignature *PdfDigitalSignature

	settings          *pdfDocumentSettings
	commands          []*pdfCommand
	pending           []pendingInfo
	version           int
	pageVersion       int
	measured          map[int]string
	measuredPageCount int
	reachedPage       int
	measureContext    func() (wireMap, error)
	replaySource      func() ([]byte, string)
	replayPageCount   int
	replayPages       any
	replayPageVersion int
	replayHasPages    bool
	failure           error
}

func newPdfCommandQueue() PdfCommandQueue {
	return PdfCommandQueue{
		PdfDocumentInfo:      NewPdfDocumentInfo(),
		PdfSecurityOptions:   NewPdfSecurityOptions(),
		PdfViewerPreferences: NewViewerPreferences(),
		settings:             newPdfDocumentSettings(),
		measured:             map[int]string{},
		replayPageVersion:    -1,
	}
}

func (q *PdfCommandQueue) connection() *ServiceConnection {
	return resolveConnection(q.Connection)
}

// Commands returns the number of operations added so far.
func (q *PdfCommandQueue) Commands() int {
	return len(q.commands)
}

func (q *PdfCommandQueue) fail(err error) {
	if q.failure == nil {
		q.failure = err
	}
}

func (q *PdfCommandQueue) queue(op string, element any, page *int) *pdfCommand {
	return q.queueFlowing(op, element, page, false)
}

func (q *PdfCommandQueue) queueFlowing(op string, element any, page *int, flowing bool) *pdfCommand {
	command := &pdfCommand{op: op, element: element, page: page}
	q.commands = append(q.commands, command)
	q.version++
	if flowing || pageOps[op] {
		q.pageVersion++
	}
	return command
}

func (q *PdfCommandQueue) queueMeasured(op string, element any, page *int, info any, flowing bool) {
	q.queueFlowing(op, element, page, flowing)
	q.pending = append(q.pending, pendingInfo{len(q.commands) - 1, info, flowing})
}

func (q *PdfCommandQueue) hasPendingFlow() bool {
	for _, pending := range q.pending {
		if pending.flowing {
			return true
		}
	}
	return false
}

func (q *PdfCommandQueue) queueText(element *PdfTextElement, page *int) *PdfTextRenderInfo {
	info := &PdfTextRenderInfo{}
	if element == nil {
		q.fail(errors.New("a text element is required"))
		info.resolve = func() error { return q.failure }
		return info
	}
	info.resolve = q.resolver()
	q.queueMeasured("addText", element, page, info, element.ContinueOnNextPage)
	if element.OnBeforePageRender != nil || element.OnAfterPageRender != nil || element.OnPageRendered != nil {
		commandIndex := len(q.commands) - 1
		if err := q.measurePending(context.Background()); err != nil {
			q.fail(err)
			return info
		}
		q.unrollWithCallbacks(element, info, commandIndex, page)
	}
	return info
}

func (q *PdfCommandQueue) unrollWithCallbacks(element *PdfTextElement, info *PdfTextRenderInfo, commandIndex int, editPage *int) {
	pages := info.pages
	if len(pages) == 0 {
		return
	}
	if element.OnBeforePageRender == nil && element.OnAfterPageRender == nil {
		for _, page := range pages {
			if page.RenderedRectangle != nil {
				element.OnPageRendered(page.RenderedRectangle.PageNumber, page.RenderedRectangle.Bounds)
			}
		}
		return
	}
	q.commands = append(q.commands[:commandIndex], q.commands[commandIndex+1:]...)
	q.version++
	for i := range q.pending {
		if q.pending[i].index > commandIndex {
			q.pending[i].index--
		}
	}
	for position, page := range pages {
		if element.OnBeforePageRender != nil {
			element.OnBeforePageRender(page)
		}
		if page.RenderedText == "" {
			if element.OnAfterPageRender != nil {
				element.OnAfterPageRender(page)
			}
			if editPage == nil && position < len(pages)-1 {
				q.queue("addPage", nil, nil)
			}
			continue
		}
		fragment := element.copyForFragment(page.RenderedText)
		if page.RenderedRectangle != nil && element.RotationDegrees == 0 {
			fragment.X = page.RenderedRectangle.Bounds.X
			fragment.Y = page.RenderedRectangle.Bounds.Y
		}
		var target *int
		if editPage != nil {
			number := *editPage
			if page.RenderedRectangle != nil {
				number = page.RenderedRectangle.PageNumber
			}
			target = &number
		}
		q.queue("addText", fragment, target)
		if page.RenderedRectangle != nil && element.OnPageRendered != nil {
			element.OnPageRendered(page.RenderedRectangle.PageNumber, page.RenderedRectangle.Bounds)
		}
		if element.OnAfterPageRender != nil {
			element.OnAfterPageRender(page)
		}
		if editPage == nil && position < len(pages)-1 {
			q.queue("addPage", nil, nil)
		}
	}
}

func (q *PdfCommandQueue) queueImage(element *PdfImageElement, page *int) *PdfImageRenderInfo {
	info := &PdfImageRenderInfo{}
	if element == nil {
		q.fail(errors.New("an image element is required"))
		info.resolve = func() error { return q.failure }
		return info
	}
	info.resolve = q.resolver()
	q.queueMeasured("addImage", element, page, info, element.ContinueOnNextPage)
	return info
}

func (q *PdfCommandQueue) queueShape(op string, element any, page *int) *PdfElementRenderInfo {
	info := &PdfElementRenderInfo{}
	if isNilElement(element) {
		q.fail(errors.New("an element is required"))
		info.resolve = func() error { return q.failure }
		return info
	}
	info.resolve = q.resolver()
	q.queueMeasured(op, element, page, info, false)
	return info
}

func (q *PdfCommandQueue) queueHtml(element *PdfHtmlElement, page *int) *PdfHtmlRenderInfo {
	info := &PdfHtmlRenderInfo{}
	if element == nil {
		q.fail(errors.New("an HTML element is required"))
		info.resolve = func() error { return q.failure }
		return info
	}
	info.resolve = q.resolver()
	q.queueMeasured("addHtml", element, page, info, true)
	return info
}

func (q *PdfCommandQueue) queueHtmlImage(element *PdfHtmlImageElement, page *int) *PdfImageRenderInfo {
	info := &PdfImageRenderInfo{}
	if element == nil {
		q.fail(errors.New("an HTML image element is required"))
		info.resolve = func() error { return q.failure }
		return info
	}
	info.resolve = q.resolver()
	q.queueMeasured("addHtmlImage", element, page, info, element.ContinueOnNextPage)
	return info
}

func (q *PdfCommandQueue) queueContent(op string, element any, what string) *PdfContentRenderInfo {
	info := &PdfContentRenderInfo{}
	if isNilElement(element) {
		q.fail(fmt.Errorf("%s is required", what))
		info.resolve = func() error { return q.failure }
		return info
	}
	info.resolve = q.resolver()
	q.queueMeasured(op, element, nil, info, true)
	return info
}

func (q *PdfCommandQueue) queueElement(op string, element any, what string) error {
	if isNilElement(element) {
		err := fmt.Errorf("%s is required", what)
		q.fail(err)
		return err
	}
	q.queue(op, element, nil)
	return nil
}

func (q *PdfCommandQueue) queueFormField(formField PdfFormFieldElement) error {
	if formField == nil || reflect.ValueOf(formField).IsNil() {
		err := errors.New("a form field is required")
		q.fail(err)
		return err
	}
	q.queue("addFormField", formField, nil)
	return nil
}

func (q *PdfCommandQueue) queueJavaScript(code string) error {
	if code == "" {
		err := errors.New("the JavaScript code cannot be empty")
		q.fail(err)
		return err
	}
	q.queue("addJavaScript", wireMap{{"code", code}}, nil)
	return nil
}

func isNilElement(element any) bool {
	if element == nil {
		return true
	}
	value := reflect.ValueOf(element)
	return value.Kind() == reflect.Ptr && value.IsNil()
}

func (q *PdfCommandQueue) resolver() func() error {
	return func() error { return q.measurePending(context.Background()) }
}

// AddHtmlTemplate repeats an HTML string on the produced pages; a height of 0 means the content
// height. The alignment of the returned template wins over x and y when set.
func (q *PdfCommandQueue) AddHtmlTemplate(x, y, width, height int, html, htmlBaseUrl string) *PdfHtmlTemplate {
	template := newHtmlTemplateFromHtml(x, y, width, height, html, htmlBaseUrl)
	q.queue("addHtmlTemplate", template, nil)
	return template
}

// AddHtmlTemplateFromUrl repeats the page at a URL on the produced pages; a height of 0 means the
// content height.
func (q *PdfCommandQueue) AddHtmlTemplateFromUrl(x, y, width, height int, htmlSourceUrl string) *PdfHtmlTemplate {
	template := newHtmlTemplateFromUrl(x, y, width, height, htmlSourceUrl)
	q.queue("addHtmlTemplate", template, nil)
	return template
}

// AddPdfTemplate creates a template drawn with its own elements and repeated on the produced pages.
func (q *PdfCommandQueue) AddPdfTemplate(x, y, width, height int, hAlign PdfTemplateHorizontalAlign, vAlign PdfTemplateVerticalAlign) *PdfTemplate {
	template := newPdfTemplate(x, y, width, height, hAlign, vAlign)
	q.queue("addPdfTemplate", template, nil)
	return template
}

// AddFileAttachment attaches a file at document level (the attachments panel of the viewer).
func (q *PdfCommandQueue) AddFileAttachment(fileAttachment *PdfFileAttachment) error {
	return q.queueElement("addFileAttachment", fileAttachment, "an attachment")
}

// AddFileAttachmentAnnotation attaches a file and places its icon on a page.
func (q *PdfCommandQueue) AddFileAttachmentAnnotation(annotation *PdfFileAttachmentAnnotation) error {
	return q.queueElement("addFileAttachmentAnnotation", annotation, "an annotation")
}

// AddTextAnnotation adds a sticky-note annotation on a page.
func (q *PdfCommandQueue) AddTextAnnotation(annotation *PdfTextAnnotation) error {
	return q.queueElement("addTextAnnotation", annotation, "an annotation")
}

// AddLinkAnnotation adds a clickable area opening a URL or jumping to a page.
func (q *PdfCommandQueue) AddLinkAnnotation(annotation *PdfLinkAnnotation) error {
	return q.queueElement("addLinkAnnotation", annotation, "an annotation")
}

// Measure measures every render info not yet read. Optional: a render info is measured when
// one of its properties is first read.
func (q *PdfCommandQueue) Measure() error {
	return q.measurePending(context.Background())
}

// MeasureContext is Measure with a context.
func (q *PdfCommandQueue) MeasureContext(ctx context.Context) error {
	return q.measurePending(ctx)
}

func commandEntry(index int, command *pdfCommand, withIndex bool) wireMap {
	entry := wireMap{}
	if withIndex {
		entry = append(entry, wireField{"index", index})
	}
	entry = append(entry, wireField{"op", command.op})
	if command.page != nil {
		entry = append(entry, wireField{"page", *command.page})
	}
	if command.element != nil {
		entry = append(entry, wireField{"element", command.element})
	}
	if template, ok := command.element.(*PdfTemplate); ok && len(template.commands) > 0 {
		var inner []wireMap
		for _, item := range template.commands {
			inner = append(inner, wireMap{{"op", item.op}, {"element", item.element}})
		}
		entry = append(entry, wireField{"commands", inner})
	}
	return entry
}

func (q *PdfCommandQueue) measurePending(ctx context.Context) error {
	if q.failure != nil {
		return q.failure
	}
	if len(q.pending) == 0 {
		return nil
	}
	if q.replaySource != nil {
		return q.replay(ctx, false)
	}
	resources := newResourceBag()

	type bodyEntry struct {
		index int
		entry wireMap
		text  string
	}
	var body []bodyEntry
	replayAll := false
	for index, command := range q.commands {
		if !isMeasured(command.op) {
			continue
		}
		entry := commandEntry(index, command, true)
		text := serialize(entry, newResourceBag())
		body = append(body, bodyEntry{index, entry, text})
		if measuredAs, ok := q.measured[index]; ok && measuredAs != text {
			replayAll = true
		}
	}
	var elements []wireMap
	for _, item := range body {
		if _, ok := q.measured[item.index]; replayAll || !ok {
			elements = append(elements, item.entry)
		}
	}
	if len(elements) == 0 {
		q.pending = nil
		return nil
	}
	contextMap, err := q.measureContext()
	if err != nil {
		return err
	}
	if !replayAll && len(q.measured) > 0 && q.measuredPageCount > 0 {
		contextMap = append(contextMap, wireField{"currentPage", q.measuredPageCount})
	}
	request := wireMap{{"context", contextMap}, {"elements", elements}, {"resources", resources.Entries()}}
	tree, err := q.connection().postJSON(ctx, "measure", request, resources)
	if err != nil {
		return err
	}
	q.fillPending(tree)
	for _, item := range body {
		q.measured[item.index] = item.text
	}
	return nil
}

func (q *PdfCommandQueue) replay(ctx context.Context, includePages bool) error {
	if q.failure != nil {
		return q.failure
	}
	source, password := q.replaySource()
	resources := newResourceBag()
	elements := []wireMap{}
	for index, command := range q.commands {
		if isMeasured(command.op) {
			elements = append(elements, commandEntry(index, command, true))
		}
	}
	request := wireMap{{"source", source}}
	if password != "" {
		request = append(request, wireField{"sourcePassword", password})
	}
	if includePages {
		request = append(request, wireField{"includePages", true})
	}
	request = append(request, wireField{"elements", elements}, wireField{"resources", resources.Entries()})
	tree, err := q.connection().postJSON(ctx, "measure", request, resources)
	if err != nil {
		return err
	}
	q.fillPending(tree)
	q.replayPageCount = jsonInt(tree, "pageCount", 0)
	q.replayPages = jsonNode(tree, "pages")
	q.replayHasPages = includePages
	q.replayPageVersion = q.pageVersion
	return nil
}

func (q *PdfCommandQueue) fillPending(tree any) {
	byIndex := map[int]any{}
	for _, measurement := range jsonItems(jsonNode(tree, "measurements")) {
		byIndex[jsonInt(measurement, "index", 0)] = measurement
		if lastPage := jsonInt(measurement, "lastPage", 0); lastPage > q.measuredPageCount {
			q.measuredPageCount = lastPage
		}
	}
	for _, pending := range q.pending {
		measurement := byIndex[pending.index]
		rectangles := readRectangles(jsonNode(measurement, "renderedRectangles"))
		image := jsonNode(measurement, "image")
		if image != nil && jsonNode(image, "renderedRectangles") != nil {
			rectangles = readRectangles(jsonNode(image, "renderedRectangles"))
		}
		for _, rectangle := range rectangles {
			if rectangle != nil && rectangle.PageNumber > q.reachedPage {
				q.reachedPage = rectangle.PageNumber
			}
		}
		if lastPageNumber := jsonInt(measurement, "lastPageNumber", 0); lastPageNumber > q.reachedPage {
			q.reachedPage = lastPageNumber
		}
		switch info := pending.info.(type) {
		case *PdfTextRenderInfo:
			var pages []*PdfTextPageRenderInfo
			for _, page := range jsonItems(jsonNode(measurement, "pages")) {
				pages = append(pages, &PdfTextPageRenderInfo{RenderedRectangle: readRectangle(jsonNode(page, "rectangle")),
					RenderedText: jsonText(page, "renderedText", "")})
			}
			if len(pages) == 0 {
				for _, rectangle := range rectangles {
					pages = append(pages, &PdfTextPageRenderInfo{RenderedRectangle: rectangle})
				}
			}
			info.set(rectangles, pages)
		case *PdfImageRenderInfo:
			var first *PdfRenderedRectangle
			if len(rectangles) > 0 {
				first = rectangles[0]
			}
			info.resolve = nil
			if image != nil {
				info.page = jsonInt(image, "pageNumber", 0)
				info.boundingBox = readRectValue(jsonNode(image, "bounds"))
				info.visibleBounds = readRect(jsonNode(image, "visibleBounds"))
				info.quadPoints = readQuad(jsonNode(image, "quadPoints"))
				info.pageWidth = float32(jsonFloat(image, "pageWidth", 0))
				info.pageHeight = float32(jsonFloat(image, "pageHeight", 0))
			} else if first != nil {
				info.page = first.PageNumber
				info.boundingBox = first.Bounds
				info.visibleBounds = first.VisibleBounds
				info.quadPoints = first.QuadPoints
				info.pageWidth = first.PageWidth
				info.pageHeight = first.PageHeight
			}
			info.rectangles = rectangles
			switch {
			case jsonNode(image, "lastPage") != nil:
				info.lastPage = jsonInt(image, "lastPage", 0)
			case len(rectangles) > 0:
				info.lastPage = rectangles[len(rectangles)-1].PageNumber
			default:
				info.lastPage = info.page
			}
			if info.lastPage > q.reachedPage {
				q.reachedPage = info.lastPage
			}
		case *PdfHtmlRenderInfo:
			info.set(jsonInt(measurement, "firstPageNumber", 0), jsonInt(measurement, "lastPageNumber", 0),
				jsonInt(measurement, "pagesCount", 0), rectangles)
			info.elements.Reset(readElements(jsonNode(measurement, "htmlElementsInfo")))
			if element, ok := q.commands[pending.index].element.(*PdfHtmlElement); ok && element.Converter != nil {
				element.Converter.ConversionInfo = readConversionInfo(jsonNode(measurement, "conversionInfo"))
			}
		case *PdfContentRenderInfo:
			info.set(jsonInt(measurement, "firstPageNumber", 0), jsonInt(measurement, "lastPageNumber", 0),
				jsonInt(measurement, "pagesCount", 0), rectangles)
		case *PdfElementRenderInfo:
			info.set(rectangles)
		}
	}
	q.pending = nil
}

func (q *PdfCommandQueue) sendBatch(ctx context.Context, path string, extra wireMap) ([]byte, *PdfMergeInfo, error) {
	if q.failure != nil {
		return nil, nil, q.failure
	}
	resources := newResourceBag()
	settings := *q.settings
	settings.PdfDocumentInfo = q.PdfDocumentInfo
	settings.PdfSecurityOptions = q.PdfSecurityOptions
	settings.PdfViewerPreferences = q.PdfViewerPreferences
	settings.DigitalSignature = q.DigitalSignature
	var commands []wireMap
	for index, command := range q.commands {
		commands = append(commands, commandEntry(index, command, false))
	}
	if commands == nil {
		commands = []wireMap{}
	}
	request := wireMap{{"settings", &settings}, {"commands", commands}}
	request = append(request, extra...)
	request = append(request, wireField{"resources", resources.Entries()})
	r, err := q.connection().post(ctx, path, request, resources, "application/pdf")
	if err != nil {
		return nil, nil, err
	}
	var mergeInfo *PdfMergeInfo
	if header := r.Header.Get("X-Winnovative-Conversion-Info"); header != "" {
		if tree, err := parseJSON([]byte(header)); err == nil {
			mergeInfo = readMergeInfo(tree)
		}
	}
	return r.Body, mergeInfo, nil
}

// Dispose releases the object; it holds no resource on the service.
func (q *PdfCommandQueue) Dispose() {
	q.commands = nil
	q.pending = nil
	q.measured = map[int]string{}
}

// PdfDocument is a new PDF document being constructed in memory.
type PdfDocument struct {
	PdfCommandQueue
	// Flatten is true when the produced PDF is flattened.
	Flatten bool
	// Bookmarks is the outline of the document: the bookmarks shown in the bookmarks panel of the viewer.
	Bookmarks *PdfBookmarkCollection
	// OpenAction is the action run when the document is opened, or nil.
	OpenAction PdfFieldAction
	// TableOfContents is the table of contents generated from the headings of the HTML content added
	// to the document.
	TableOfContents *PdfDocumentTableOfContents

	pageSize    PdfPageSize
	orientation PdfPageOrientation
	pageNumber  int
}

// NewPdfDocument creates a document with the given settings; nil means A4, portrait, no margins.
func NewPdfDocument(settings *PdfDocumentCreateSettings) *PdfDocument {
	if settings == nil {
		settings = NewPdfDocumentCreateSettings()
	}
	document := &PdfDocument{PdfCommandQueue: newPdfCommandQueue(), pageNumber: 1,
		Bookmarks: NewPdfBookmarkCollection(), TableOfContents: NewPdfDocumentTableOfContents()}
	document.settings.PageSize = settings.PageSize
	if document.settings.PageSize.IsZero() {
		document.settings.PageSize = PdfPageSizeA4
	}
	document.settings.PageOrientation = settings.PageOrientation
	if document.settings.PageOrientation == "" {
		document.settings.PageOrientation = PdfPageOrientationPortrait
	}
	document.settings.Margins = settings.Margins
	document.settings.PdfStandard = settings.PdfStandard
	if document.settings.PdfStandard == "" {
		document.settings.PdfStandard = PdfStandardNone
	}
	document.settings.Language = settings.Language
	document.pageSize = document.settings.PageSize
	document.orientation = document.settings.PageOrientation
	document.measureContext = document.context
	return document
}

func (d *PdfDocument) context() (wireMap, error) {
	context := wireMap{{"pageSize", d.pageSize}}
	if d.orientation == PdfPageOrientationLandscape {
		context = append(context, wireField{"orientation", "Landscape"})
	}
	context = append(context, wireField{"margins", d.settings.Margins}, wireField{"pdfStandard", d.settings.PdfStandard})
	return context, nil
}

// PageNumber returns the current page number in the document (1-based). Content that continues on
// the next pages moves the current page to the last page it reached, known after it is measured.
func (d *PdfDocument) PageNumber() (int, error) {
	if d.hasPendingFlow() {
		if err := d.measurePending(context.Background()); err != nil {
			return 0, err
		}
	}
	if d.reachedPage > d.pageNumber {
		return d.reachedPage, nil
	}
	return d.pageNumber, nil
}

// PageSize returns the size of the current page, orientation applied.
func (d *PdfDocument) PageSize() PdfPageSize {
	if d.orientation == PdfPageOrientationLandscape && d.pageSize.Width < d.pageSize.Height {
		return NewPdfPageSize(d.pageSize.Height, d.pageSize.Width)
	}
	return d.pageSize
}

// Margins returns the margins used when adding new elements.
func (d *PdfDocument) Margins() PdfMargins {
	return d.settings.Margins
}

// SetMargins sets the margins used when adding new elements.
func (d *PdfDocument) SetMargins(margins PdfMargins) {
	d.settings.Margins = margins
}

// ContentWidth returns the width available between the left and right margins, in points.
func (d *PdfDocument) ContentWidth() int {
	return d.PageSize().Width - d.settings.Margins.Left - d.settings.Margins.Right
}

// ContentHeight returns the height available between the top and bottom margins, in points.
func (d *PdfDocument) ContentHeight() int {
	return d.PageSize().Height - d.settings.Margins.Top - d.settings.Margins.Bottom
}

// PdfStandard returns the PDF standard targeted by this document.
func (d *PdfDocument) PdfStandard() PdfStandard {
	return d.settings.PdfStandard
}

// AddPage adds a page of the current page size and returns its 1-based number.
func (d *PdfDocument) AddPage() (int, error) {
	return d.AddPageWithSize(PdfPageSize{}, PdfPageOrientationPortrait)
}

// AddPageWithSize adds a page and returns its 1-based number; a page size and orientation given
// here become the current ones, as with SetPageSize, and the zero page size keeps the current one.
func (d *PdfDocument) AddPageWithSize(pageSize PdfPageSize, pageOrientation PdfPageOrientation) (int, error) {
	current, err := d.PageNumber()
	if err != nil {
		return 0, err
	}
	if pageSize.IsZero() {
		d.queue("addPage", nil, nil)
	} else {
		d.pageSize, d.orientation = pageSize, pageOrientation
		d.queue("addPage", pageArgs(pageSize, pageOrientation), nil)
	}
	d.pageNumber = current + 1
	return d.pageNumber, nil
}

// SetPageSize sets the size of the pages created from here on. The settings the document starts
// with stay as they are; only the geometry a measurement is taken against follows the change.
func (d *PdfDocument) SetPageSize(pageSize PdfPageSize, pageOrientation PdfPageOrientation) error {
	if pageSize.IsZero() {
		err := errors.New("a page size is required")
		d.fail(err)
		return err
	}
	if pageOrientation == "" {
		pageOrientation = PdfPageOrientationPortrait
	}
	d.pageSize = pageSize
	d.orientation = pageOrientation
	d.queue("setPageSize", &pageSizeCommand{PageSize: pageSize, Orientation: pageOrientation}, nil)
	return nil
}

// AddHtml adds HTML content to the document, starting on the current page and continuing on as many
// pages as it needs, and returns the pages and areas where it was rendered.
func (d *PdfDocument) AddHtml(htmlElement *PdfHtmlElement) *PdfHtmlRenderInfo {
	return d.queueHtml(htmlElement, nil)
}

// AddHtmlImage adds HTML content rendered as an image to the current page.
func (d *PdfDocument) AddHtmlImage(htmlImageElement *PdfHtmlImageElement) *PdfImageRenderInfo {
	return d.queueHtmlImage(htmlImageElement, nil)
}

// AddPdfPage draws a page of another PDF document on the current page.
func (d *PdfDocument) AddPdfPage(pageElement *PdfPageElement) *PdfElementRenderInfo {
	return d.queueShape("addPdfPage", pageElement, nil)
}

// AddWord adds a Word document to the PDF document, starting on the current page and continuing on
// as many pages as it needs.
func (d *PdfDocument) AddWord(wordElement *PdfWordElement) *PdfContentRenderInfo {
	return d.queueContent("addWord", wordElement, "a Word element")
}

// AddExcel adds an Excel workbook to the PDF document, starting on the current page and continuing
// on as many pages as it needs.
func (d *PdfDocument) AddExcel(excelElement *PdfExcelElement) *PdfContentRenderInfo {
	return d.queueContent("addExcel", excelElement, "an Excel element")
}

// AddRtf adds an RTF document to the PDF document, starting on the current page and continuing on
// as many pages as it needs.
func (d *PdfDocument) AddRtf(rtfElement *PdfRtfElement) *PdfContentRenderInfo {
	return d.queueContent("addRtf", rtfElement, "an RTF element")
}

// AddMarkdown adds a Markdown document to the PDF document, starting on the current page and
// continuing on as many pages as it needs.
func (d *PdfDocument) AddMarkdown(markdownElement *PdfMarkdownElement) *PdfContentRenderInfo {
	return d.queueContent("addMarkdown", markdownElement, "a Markdown element")
}

// AddFormField adds an interactive form field to the document.
func (d *PdfDocument) AddFormField(formField PdfFormFieldElement) error {
	return d.queueFormField(formField)
}

// AddJavaScript adds document-level JavaScript code, run when the document is opened; the
// functions it defines can be called by the field actions.
func (d *PdfDocument) AddJavaScript(code string) error {
	return d.queueJavaScript(code)
}

// AddText adds a text element to the current page.
func (d *PdfDocument) AddText(textElement *PdfTextElement) *PdfTextRenderInfo {
	return d.queueText(textElement, nil)
}

// AddImage adds an image element to the current page.
func (d *PdfDocument) AddImage(imageElement *PdfImageElement) *PdfImageRenderInfo {
	return d.queueImage(imageElement, nil)
}

// AddRectangle adds a rectangle to the current page.
func (d *PdfDocument) AddRectangle(element *PdfRectangleElement) *PdfElementRenderInfo {
	return d.queueShape("addRectangle", element, nil)
}

// AddRoundedRectangle adds a rectangle with rounded corners to the current page.
func (d *PdfDocument) AddRoundedRectangle(element *PdfRoundedRectangleElement) *PdfElementRenderInfo {
	return d.queueShape("addRoundedRectangle", element, nil)
}

// AddLine adds a straight line to the current page.
func (d *PdfDocument) AddLine(element *PdfLineElement) *PdfElementRenderInfo {
	return d.queueShape("addLine", element, nil)
}

// AddCircle adds a circle to the current page.
func (d *PdfDocument) AddCircle(element *PdfCircleElement) *PdfElementRenderInfo {
	return d.queueShape("addCircle", element, nil)
}

// AddEllipse adds an ellipse to the current page.
func (d *PdfDocument) AddEllipse(element *PdfEllipseElement) *PdfElementRenderInfo {
	return d.queueShape("addEllipse", element, nil)
}

// AddArc adds an elliptical arc to the current page.
func (d *PdfDocument) AddArc(element *PdfArcElement) *PdfElementRenderInfo {
	return d.queueShape("addArc", element, nil)
}

// AddPolyline adds an open polyline to the current page.
func (d *PdfDocument) AddPolyline(element *PdfPolylineElement) *PdfElementRenderInfo {
	return d.queueShape("addPolyline", element, nil)
}

// AddPolygon adds a closed polygon to the current page.
func (d *PdfDocument) AddPolygon(element *PdfPolygonElement) *PdfElementRenderInfo {
	return d.queueShape("addPolygon", element, nil)
}

// AddPath adds a path of move, line and curve operations to the current page.
func (d *PdfDocument) AddPath(element *PdfPathElement) *PdfElementRenderInfo {
	return d.queueShape("addPath", element, nil)
}

// AddSignatureField adds an empty signature field to a page of the document, to be signed later
// by a digital signature with the same field name. A form with a field for each signer is
// prepared this way, and each signer fills in a field in turn.
func (d *PdfDocument) AddSignatureField(signatureField *PdfSignatureField) error {
	return d.queueElement("addSignatureField", signatureField, "a signature field")
}

// AddElectronicInvoice embeds a Factur-X / ZUGFeRD electronic invoice or an Order-X electronic
// order in the document, with the identification metadata the receiving software looks for. The
// document standard must be PDF/A-3 (PdfA3b, PdfA3u, PdfA3a or PdfUa1PdfA3a).
func (d *PdfDocument) AddElectronicInvoice(invoice *ElectronicInvoice) error {
	return d.queueElement("addElectronicInvoice", invoice, "an invoice")
}

// Save finalizes the document and returns it as bytes.
func (d *PdfDocument) Save() ([]byte, error) {
	return d.SaveContext(context.Background())
}

// SaveContext is Save with a context.
func (d *PdfDocument) SaveContext(ctx context.Context) ([]byte, error) {
	d.settings.Flatten = d.Flatten
	d.settings.Bookmarks = d.Bookmarks
	d.settings.TableOfContents = d.TableOfContents
	d.settings.OpenAction = nil
	if !isNilAction(d.OpenAction) {
		d.settings.OpenAction = d.OpenAction
	}
	pdf, _, err := d.sendBatch(ctx, "documents/render", nil)
	return pdf, err
}

// SaveToFile finalizes the document and writes it to a file.
func (d *PdfDocument) SaveToFile(filePath string) error {
	pdf, err := d.Save()
	if err != nil {
		return err
	}
	return writeFile(filePath, pdf)
}

// PdfEditor applies elements, page operations, form changes, metadata, security and a signature to
// an existing PDF. Elements and security options can be set on the same editor.
type PdfEditor struct {
	PdfCommandQueue
	// Flatten is true when the produced PDF is flattened.
	Flatten bool

	source             []byte
	password           string
	info               any
	bookmarks          *PdfBookmarkCollection
	openAction         PdfFieldAction
	loadedOpenAction   PdfFieldAction
	openActionAssigned bool
	openActionLoaded   bool
	form               *PdfForm
	pageCount          int
	pageCountVersion   int
}

// NewPdfEditor creates an editor of the PDF given as bytes; the password opens an encrypted one.
func NewPdfEditor(pdf []byte, password string) *PdfEditor {
	editor := &PdfEditor{PdfCommandQueue: newPdfCommandQueue(), source: pdf, password: password, pageCountVersion: -1}
	editor.replaySource = func() ([]byte, string) { return editor.source, editor.password }
	return editor
}

// NewPdfEditorFromFile creates an editor of the PDF at the given path.
func NewPdfEditorFromFile(filePath, password string) (*PdfEditor, error) {
	data, err := readFile(filePath)
	if err != nil {
		return nil, err
	}
	return NewPdfEditor(data, password), nil
}

// AddPage appends a page after the last page of the document, including the pages added by
// flowing content, and returns the number of the new page.
func (e *PdfEditor) AddPage() (int, error) {
	count, err := e.PageCount()
	if err != nil {
		return 0, err
	}
	delta := 1
	return e.queuePageChange("addPage", nil, nil, &delta, count+1), nil
}

// AddPageWithSize appends a page of the given size and orientation after the last page of the
// document and returns its number.
func (e *PdfEditor) AddPageWithSize(pageSize PdfPageSize, pageOrientation PdfPageOrientation) (int, error) {
	if pageSize.IsZero() {
		return 0, errors.New("a page size is required")
	}
	count, err := e.PageCount()
	if err != nil {
		return 0, err
	}
	delta := 1
	return e.queuePageChange("addPage", nil, pageArgs(pageSize, pageOrientation), &delta, count+1), nil
}

// InsertPage inserts a new page before the given page and returns the number of the new page; a
// page number after the last page appends the page. The zero page size means the size of the first
// page of the document.
func (e *PdfEditor) InsertPage(pageNumber int, pageSize PdfPageSize, pageOrientation PdfPageOrientation) (int, error) {
	if pageNumber < 1 {
		return 0, errors.New("the page number must be 1 or greater")
	}
	result := 1
	if pageNumber != 1 {
		count, err := e.PageCount()
		if err != nil {
			return 0, err
		}
		result = min(pageNumber, count+1)
	}
	delta := 1
	return e.queuePageChange("insertPage", page(pageNumber), pageArgs(pageSize, pageOrientation), &delta, result), nil
}

// MovePage moves a page to a new position in the document; both numbers are 1-based.
func (e *PdfEditor) MovePage(pageNumber int, newPageNumber int) {
	delta := 0
	e.queuePageChange("movePage", page(pageNumber), wireMap{{"newPageNumber", newPageNumber}}, &delta, 0)
}

// RemovePage removes a page from the document.
func (e *PdfEditor) RemovePage(pageNumber int) {
	delta := -1
	e.queuePageChange("removePage", page(pageNumber), nil, &delta, 0)
}

// RemovePages removes the pages selected by page ranges, for example "2-3,7".
func (e *PdfEditor) RemovePages(pageRanges string) error {
	if pageRanges == "" {
		err := errors.New("the page ranges cannot be empty")
		e.fail(err)
		return err
	}
	e.queuePageChange("removePages", nil, wireMap{{"pageRanges", pageRanges}}, nil, 0)
	return nil
}

// RotatePage rotates a page clockwise by the given number of degrees, a multiple of 90, added to
// its current rotation.
func (e *PdfEditor) RotatePage(pageNumber int, degrees int) {
	delta := 0
	e.queuePageChange("rotatePage", page(pageNumber), wireMap{{"degrees", degrees}}, &delta, 0)
}

// SetPageRotation sets the rotation of a page, a multiple of 90 degrees.
func (e *PdfEditor) SetPageRotation(pageNumber int, rotation int) {
	delta := 0
	e.queuePageChange("setPageRotation", page(pageNumber), wireMap{{"rotation", rotation}}, &delta, 0)
}

func (e *PdfEditor) queuePageChange(op string, pageNumber *int, element any, delta *int, result int) int {
	known := e.pageCountVersion == e.pageVersion
	e.queue(op, element, pageNumber)
	if known && delta != nil {
		e.pageCount += *delta
		e.pageCountVersion = e.pageVersion
	}
	return result
}

// PageCount returns the number of pages of the document, including the pages added, inserted or
// removed by the operations added so far and the pages flowing content reaches.
func (e *PdfEditor) PageCount() (int, error) {
	if e.pageCountVersion == e.pageVersion {
		return e.pageCount, nil
	}
	if e.pageVersion == 0 {
		tree, err := e.sourceInfo()
		if err != nil {
			return 0, err
		}
		e.pageCount = jsonInt(tree, "pageCount", 0)
	} else {
		if e.replayPageVersion != e.pageVersion {
			if err := e.replay(context.Background(), false); err != nil {
				return 0, err
			}
		}
		e.pageCount = e.replayPageCount
	}
	e.pageCountVersion = e.pageVersion
	return e.pageCount, nil
}

func page(number int) *int {
	return &number
}

// AddText adds a text element to the given page.
func (e *PdfEditor) AddText(pageNumber int, textElement *PdfTextElement) *PdfTextRenderInfo {
	return e.queueText(textElement, page(pageNumber))
}

// AddImage adds an image element to the given page.
func (e *PdfEditor) AddImage(pageNumber int, imageElement *PdfImageElement) *PdfImageRenderInfo {
	return e.queueImage(imageElement, page(pageNumber))
}

// AddRectangle adds a rectangle to the given page.
func (e *PdfEditor) AddRectangle(pageNumber int, element *PdfRectangleElement) *PdfElementRenderInfo {
	return e.queueShape("addRectangle", element, page(pageNumber))
}

// AddRoundedRectangle adds a rectangle with rounded corners to the given page.
func (e *PdfEditor) AddRoundedRectangle(pageNumber int, element *PdfRoundedRectangleElement) *PdfElementRenderInfo {
	return e.queueShape("addRoundedRectangle", element, page(pageNumber))
}

// AddLine adds a straight line to the given page.
func (e *PdfEditor) AddLine(pageNumber int, element *PdfLineElement) *PdfElementRenderInfo {
	return e.queueShape("addLine", element, page(pageNumber))
}

// AddCircle adds a circle to the given page.
func (e *PdfEditor) AddCircle(pageNumber int, element *PdfCircleElement) *PdfElementRenderInfo {
	return e.queueShape("addCircle", element, page(pageNumber))
}

// AddEllipse adds an ellipse to the given page.
func (e *PdfEditor) AddEllipse(pageNumber int, element *PdfEllipseElement) *PdfElementRenderInfo {
	return e.queueShape("addEllipse", element, page(pageNumber))
}

// AddArc adds an elliptical arc to the given page.
func (e *PdfEditor) AddArc(pageNumber int, element *PdfArcElement) *PdfElementRenderInfo {
	return e.queueShape("addArc", element, page(pageNumber))
}

// AddPolyline adds an open polyline to the given page.
func (e *PdfEditor) AddPolyline(pageNumber int, element *PdfPolylineElement) *PdfElementRenderInfo {
	return e.queueShape("addPolyline", element, page(pageNumber))
}

// AddPolygon adds a closed polygon to the given page.
func (e *PdfEditor) AddPolygon(pageNumber int, element *PdfPolygonElement) *PdfElementRenderInfo {
	return e.queueShape("addPolygon", element, page(pageNumber))
}

// AddPath adds a path of move, line and curve operations to the given page.
func (e *PdfEditor) AddPath(pageNumber int, element *PdfPathElement) *PdfElementRenderInfo {
	return e.queueShape("addPath", element, page(pageNumber))
}

// AddSignatureField adds an empty signature field to a page of the document, to be signed later
// by a digital signature with the same field name.
func (e *PdfEditor) AddSignatureField(signatureField *PdfSignatureField) error {
	return e.queueElement("addSignatureField", signatureField, "a signature field")
}

// AddElectronicInvoice embeds a Factur-X / ZUGFeRD electronic invoice or an Order-X electronic
// order in the document. The document standard must be PDF/A-3 (PdfA3b, PdfA3u, PdfA3a or
// PdfUa1PdfA3a).
func (e *PdfEditor) AddElectronicInvoice(invoice *ElectronicInvoice) error {
	return e.queueElement("addElectronicInvoice", invoice, "an invoice")
}

// AddLongTermValidation adds long-term validation data to the signatures of the document: the
// certificate chains and their revocation information, and a document timestamp when a timestamp
// server is set, so the signatures remain verifiable after the certificates expire.
func (e *PdfEditor) AddLongTermValidation(options *PdfLongTermValidationOptions) error {
	return e.queueElement("addLongTermValidation", options, "the long-term validation options")
}

// AddHtml adds HTML content to a page of the document; the content continues on the following
// pages of the document, or on inserted pages, as it needs.
func (e *PdfEditor) AddHtml(pageNumber int, htmlElement *PdfHtmlElement) *PdfHtmlRenderInfo {
	return e.queueHtml(htmlElement, page(pageNumber))
}

// AddHtmlImage adds HTML content rendered as an image to a page of the document.
func (e *PdfEditor) AddHtmlImage(pageNumber int, htmlImageElement *PdfHtmlImageElement) *PdfImageRenderInfo {
	return e.queueHtmlImage(htmlImageElement, page(pageNumber))
}

// AddPdfPage draws a page of another PDF document on a page of the document.
func (e *PdfEditor) AddPdfPage(pageNumber int, pageElement *PdfPageElement) *PdfElementRenderInfo {
	return e.queueShape("addPdfPage", pageElement, page(pageNumber))
}

// AddFormField adds an interactive form field to the document.
func (e *PdfEditor) AddFormField(formField PdfFormFieldElement) error {
	return e.queueFormField(formField)
}

// AddJavaScript adds document-level JavaScript code, run when the document is opened; the
// functions it defines can be called by the field actions.
func (e *PdfEditor) AddJavaScript(code string) error {
	return e.queueJavaScript(code)
}

func (e *PdfEditor) sourceInfo() (any, error) {
	if e.info == nil {
		tree, err := postInfo(context.Background(), e.connection(), e.source, e.password, "")
		if err != nil {
			return nil, err
		}
		e.info = tree
	}
	return e.info, nil
}

func postInfo(ctx context.Context, connection *ServiceConnection, source []byte, password, pageRanges string) (any, error) {
	body := wireMap{{"source", source}}
	if password != "" {
		body = append(body, wireField{"password", password})
	}
	body = append(body, wireField{"includePages", true}, wireField{"includeOutline", true})
	if pageRanges != "" {
		body = append(body, wireField{"pageRanges", pageRanges})
	}
	return connection.postJSON(ctx, "pdf/info", body, nil)
}

func (e *PdfEditor) sourceFlag(key string) (bool, error) {
	tree, err := e.sourceInfo()
	if err != nil {
		return false, err
	}
	return jsonBool(tree, key, false), nil
}

// IsTaggedPdf reports whether the loaded document has a structure tree.
func (e *PdfEditor) IsTaggedPdf() (bool, error) { return e.sourceFlag("isTaggedPdf") }

// IsSigned reports whether the loaded document carries at least one digital signature.
func (e *PdfEditor) IsSigned() (bool, error) { return e.sourceFlag("isSigned") }

// IsLinearized reports whether the loaded document is linearized for fast web view.
func (e *PdfEditor) IsLinearized() (bool, error) { return e.sourceFlag("isLinearized") }

// ContainsForm reports whether the loaded document has an interactive form.
func (e *PdfEditor) ContainsForm() (bool, error) { return e.sourceFlag("containsForm") }

// ContainsJavaScript reports whether the loaded document contains JavaScript.
func (e *PdfEditor) ContainsJavaScript() (bool, error) { return e.sourceFlag("containsJavaScript") }

// ContainsEmbeddedFiles reports whether the loaded document has file attachments.
func (e *PdfEditor) ContainsEmbeddedFiles() (bool, error) {
	return e.sourceFlag("containsEmbeddedFiles")
}

// PdfVersion returns the PDF specification version of the loaded document.
func (e *PdfEditor) PdfVersion() (string, error) {
	tree, err := e.sourceInfo()
	if err != nil {
		return "", err
	}
	return jsonText(tree, "pdfVersion", ""), nil
}

// GetPdfPageInfo returns the size and boxes of a page of the document, after the page
// operations and the pages flowing content reaches.
func (e *PdfEditor) GetPdfPageInfo(pageNumber int) (*PdfPageInfo, error) {
	var pages any
	if e.pageVersion == 0 {
		tree, err := e.sourceInfo()
		if err != nil {
			return nil, err
		}
		pages = jsonNode(tree, "pages")
	} else {
		if e.replayPageVersion != e.pageVersion || !e.replayHasPages {
			if err := e.replay(context.Background(), true); err != nil {
				return nil, err
			}
		}
		pages = e.replayPages
	}
	return findPageInfo(pages, pageNumber)
}

func findPageInfo(pages any, pageNumber int) (*PdfPageInfo, error) {
	for _, entry := range jsonItems(pages) {
		if jsonInt(entry, "pageNumber", 0) == pageNumber {
			return readPageInfo(entry), nil
		}
	}
	return nil, fmt.Errorf("the document has no page %d", pageNumber)
}

func readPageInfo(entry any) *PdfPageInfo {
	info := NewPdfPageInfo()
	info.PageNumber = jsonInt(entry, "pageNumber", 0)
	info.Rotation = jsonInt(entry, "rotation", 0)
	if size := jsonNode(entry, "pageSize"); size != nil {
		info.PageSize = NewPdfPageSize(int(math.Round(jsonFloat(size, "width", 0))), int(math.Round(jsonFloat(size, "height", 0))))
	}
	info.MediaBox = readRectValue(jsonNode(entry, "mediaBox"))
	info.CropBox = readRect(jsonNode(entry, "cropBox"))
	info.BleedBox = readRect(jsonNode(entry, "bleedBox"))
	info.TrimBox = readRect(jsonNode(entry, "trimBox"))
	info.ArtBox = readRect(jsonNode(entry, "artBox"))
	return info
}

// DocumentInfo returns the metadata read from the loaded document.
func (e *PdfEditor) DocumentInfo() (*PdfDocumentInfo, error) {
	tree, err := e.sourceInfo()
	if err != nil {
		return nil, err
	}
	info := NewPdfDocumentInfo()
	node := jsonNode(tree, "documentInfo")
	if node == nil {
		return info, nil
	}
	info.Title = jsonText(node, "title", "")
	info.AuthorName = jsonText(node, "author", "")
	info.Subject = jsonText(node, "subject", "")
	info.Keywords = jsonText(node, "keywords", "")
	info.Creator = jsonText(node, "creator", "")
	info.Language = jsonText(node, "language", "")
	return info, nil
}

// ViewerPreferencesInfo returns the viewer preferences read from the loaded document.
func (e *PdfEditor) ViewerPreferencesInfo() (*ViewerPreferences, error) {
	tree, err := e.sourceInfo()
	if err != nil {
		return nil, err
	}
	preferences := NewViewerPreferences()
	node := jsonNode(tree, "viewerPreferences")
	if node == nil {
		return preferences, nil
	}
	preferences.HideToolbar = jsonBool(node, "hideToolbar", false)
	preferences.HideMenuBar = jsonBool(node, "hideMenuBar", false)
	preferences.HideWindowUI = jsonBool(node, "hideWindowUI", false)
	preferences.FitWindow = jsonBool(node, "fitWindow", false)
	preferences.CenterWindow = jsonBool(node, "centerWindow", false)
	preferences.DisplayDocTitle = jsonBool(node, "displayDocTitle", false)
	if value := jsonText(node, "pageMode", ""); value != "" {
		preferences.PageMode = ViewerPageMode(value)
	}
	if value := jsonText(node, "pageLayout", ""); value != "" {
		preferences.PageLayout = ViewerPageLayout(value)
	}
	if value := jsonText(node, "direction", ""); value != "" {
		preferences.Direction = ViewerTextOrder(value)
	}
	if value := jsonText(node, "nonFullScreenPageMode", ""); value != "" {
		preferences.NonFullScreenPageMode = ViewerFullScreenExitMode(value)
	}
	return preferences, nil
}

// SecurityInfo returns the encryption and permissions of the loaded document.
func (e *PdfEditor) SecurityInfo() (*PdfSecurityInfo, error) {
	tree, err := e.sourceInfo()
	if err != nil {
		return nil, err
	}
	info := NewPdfSecurityInfo()
	node := jsonNode(tree, "securityInfo")
	if node == nil {
		return info, nil
	}
	info.IsEncrypted = jsonBool(node, "isEncrypted", false)
	info.IsOwnerPasswordUsed = jsonBool(node, "isOwnerPasswordUsed", false)
	info.CanPrint = jsonBool(node, "canPrint", false)
	info.CanCopyContent = jsonBool(node, "canCopyContent", false)
	info.CanEditContent = jsonBool(node, "canEditContent", false)
	info.CanEditAnnotations = jsonBool(node, "canEditAnnotations", false)
	info.CanFillFormFields = jsonBool(node, "canFillFormFields", false)
	info.CanAssembleDocument = jsonBool(node, "canAssembleDocument", false)
	info.CanCopyAccessibilityContent = jsonBool(node, "canCopyAccessibilityContent", false)
	info.CanPrintHighResolution = jsonBool(node, "canPrintHighResolution", false)
	if value := jsonText(node, "keySize", ""); value != "" {
		info.KeySize = EncryptionKeySize(value)
	}
	if value := jsonText(node, "encryptionAlgorithm", ""); value != "" {
		info.EncryptionAlgorithm = EncryptionAlgorithm(value)
	}
	return info, nil
}

// SignatureInfo returns the signatures of the loaded document.
func (e *PdfEditor) SignatureInfo() (*PdfSignatureInfo, error) {
	tree, err := e.sourceInfo()
	if err != nil {
		return nil, err
	}
	info := NewPdfSignatureInfo()
	node := jsonNode(tree, "signatureInfo")
	if node == nil {
		return info, nil
	}
	info.IsSigned = jsonBool(node, "isSigned", false)
	info.SignatureCount = jsonInt(node, "signatureCount", 0)
	info.IsCertified = jsonBool(node, "isCertified", false)
	info.ContainsTimestamp = jsonBool(node, "containsTimestamp", false)
	if value := jsonText(node, "certificationLevel", ""); value != "" {
		level := PdfCertificationLevel(value)
		info.CertificationLevel = &level
	}
	return info, nil
}

// Bookmarks returns the outline of the document: the bookmarks read from the loaded PDF, which can
// be changed, removed or added to.
func (e *PdfEditor) Bookmarks() (*PdfBookmarkCollection, error) {
	if e.bookmarks == nil {
		tree, err := e.sourceInfo()
		if err != nil {
			return nil, err
		}
		outline := NewPdfBookmarkCollection()
		for _, node := range jsonItems(jsonNode(tree, "bookmarks")) {
			outline.load(readBookmark(node))
		}
		e.bookmarks = outline
	}
	return e.bookmarks, nil
}

// OpenAction returns the action run when the document is opened: the one read from the loaded PDF
// until another is assigned with SetOpenAction.
func (e *PdfEditor) OpenAction() (PdfFieldAction, error) {
	if e.openActionAssigned {
		return e.openAction, nil
	}
	if !e.openActionLoaded {
		tree, err := e.sourceInfo()
		if err != nil {
			return nil, err
		}
		e.loadedOpenAction = readFieldAction(jsonNode(tree, "openAction"))
		e.openActionLoaded = true
	}
	return e.loadedOpenAction, nil
}

// SetOpenAction sets the action run when the document is opened; nil removes the loaded one.
func (e *PdfEditor) SetOpenAction(action PdfFieldAction) {
	e.openAction = action
	e.openActionAssigned = true
}

// Form returns the interactive form of the document: its fields can be read, filled, changed,
// renamed, removed and flattened.
func (e *PdfEditor) Form() *PdfForm {
	if e.form == nil {
		e.form = &PdfForm{editor: e, generateAppearances: true, stateVersion: -1}
	}
	return e.form
}

// Save saves the edited PDF and returns it as bytes.
func (e *PdfEditor) Save() ([]byte, error) {
	return e.SaveContext(context.Background())
}

// SaveContext is Save with a context.
func (e *PdfEditor) SaveContext(ctx context.Context) ([]byte, error) {
	e.settings.Flatten = e.Flatten
	e.settings.Bookmarks = nil
	if e.bookmarks != nil && e.bookmarks.modified {
		e.settings.Bookmarks = e.bookmarks
	}
	e.settings.OpenAction = nil
	if e.openActionAssigned {
		if isNilAction(e.openAction) {
			e.settings.OpenAction = "none"
		} else {
			e.settings.OpenAction = e.openAction
		}
	}
	extra := wireMap{{"source", e.source}}
	if e.password != "" {
		extra = append(extra, wireField{"sourcePassword", e.password})
	}
	pdf, _, err := e.sendBatch(ctx, "edit", extra)
	return pdf, err
}

// SaveToFile saves the edited PDF to a file.
func (e *PdfEditor) SaveToFile(filePath string) error {
	pdf, err := e.Save()
	if err != nil {
		return err
	}
	return writeFile(filePath, pdf)
}

// PdfMerge merges PDF documents, page ranges of documents, blank pages and image pages into one
// document, with elements and settings applied to the result.
type PdfMerge struct {
	PdfCommandQueue
	// Flatten is true when the merged PDF is flattened.
	Flatten bool
	// KeepFieldsSeparate keeps the form fields of the merged documents separate when they have the
	// same names; false merges fields with the same name into one field. The default value is true.
	KeepFieldsSeparate bool
	// KeepSourceBookmarks keeps the bookmarks of the merged documents in the outline of the merged
	// document. The default value is true.
	KeepSourceBookmarks bool
	// Bookmarks holds the bookmarks added to the outline of the merged document.
	Bookmarks *PdfBookmarkCollection
	// OpenAction is the action run when the merged document is opened, or nil.
	OpenAction PdfFieldAction
	// PdfMergeInfo holds the pages produced and the pages of each merged document, filled at Save.
	PdfMergeInfo *PdfMergeInfo

	pageCount int
	inputs    int
}

// NewPdfMerge creates a merge without inputs.
func NewPdfMerge() *PdfMerge {
	merge := &PdfMerge{PdfCommandQueue: newPdfCommandQueue(), PdfMergeInfo: &PdfMergeInfo{},
		KeepFieldsSeparate: true, KeepSourceBookmarks: true, Bookmarks: NewPdfBookmarkCollection()}
	merge.measureContext = func() (wireMap, error) { return wireMap{}, nil }
	return merge
}

// PageCount returns the number of pages of the merged document from the documents and pages added so far.
func (m *PdfMerge) PageCount() int {
	return m.pageCount
}

func (m *PdfMerge) add(op string, element wireMap, pages int) int {
	first := m.pageCount + 1
	m.queue(op, element, nil)
	m.pageCount += pages
	m.inputs++
	return first
}

func sourceArgs(pdf []byte, password string, more ...wireField) wireMap {
	element := wireMap{{"pdf", pdf}}
	element = append(element, more...)
	if password != "" {
		element = append(element, wireField{"password", password})
	}
	return element
}

// AddPdf adds a PDF document, given as bytes, at the end of the merged document and returns the
// number of its first page in the merged document; the password opens an encrypted document.
func (m *PdfMerge) AddPdf(pdf []byte, password string) (int, error) {
	return m.AddPdfContext(context.Background(), pdf, password)
}

// AddPdfContext is AddPdf with a context.
func (m *PdfMerge) AddPdfContext(ctx context.Context, pdf []byte, password string) (int, error) {
	if pdf == nil {
		return 0, errors.New("the PDF is required")
	}
	tree, err := postInfo(ctx, m.connection(), pdf, password, "")
	if err != nil {
		return 0, err
	}
	return m.add("addPdf", sourceArgs(pdf, password), jsonInt(tree, "pageCount", 0)), nil
}

// AddPdfFromFile adds the PDF at the given path and returns the number of its first page in the
// merged document.
func (m *PdfMerge) AddPdfFromFile(filePath, password string) (int, error) {
	data, err := readFile(filePath)
	if err != nil {
		return 0, err
	}
	return m.AddPdf(data, password)
}

// AddPdfPages adds a range of pages of a PDF document and returns the number of the first added
// page in the merged document; the page numbers are 1-based.
func (m *PdfMerge) AddPdfPages(pdf []byte, firstPage, lastPage int, password string) (int, error) {
	if pdf == nil {
		return 0, errors.New("the PDF is required")
	}
	tree, err := postInfo(context.Background(), m.connection(), pdf, password, "")
	if err != nil {
		return 0, err
	}
	count := jsonInt(tree, "pageCount", 0)
	if firstPage < 1 || firstPage > count {
		return 0, fmt.Errorf("the first page must be between 1 and %d", count)
	}
	if lastPage < firstPage || lastPage > count {
		return 0, fmt.Errorf("the last page must be between %d and %d", firstPage, count)
	}
	element := sourceArgs(pdf, password, wireField{"firstPage", firstPage}, wireField{"lastPage", lastPage})
	return m.add("addPdfPages", element, lastPage-firstPage+1), nil
}

// AddPdfPagesByRanges adds the pages of a PDF document selected by page ranges, for example
// "1-3,7", and returns the number of the first added page in the merged document.
func (m *PdfMerge) AddPdfPagesByRanges(pdf []byte, pageRanges string, password string) (int, error) {
	if pdf == nil {
		return 0, errors.New("the PDF is required")
	}
	if pageRanges == "" {
		return 0, errors.New("the page ranges cannot be empty")
	}
	tree, err := postInfo(context.Background(), m.connection(), pdf, password, pageRanges)
	if err != nil {
		return 0, err
	}
	element := sourceArgs(pdf, password, wireField{"pageRanges", pageRanges})
	return m.add("addPdfPages", element, jsonInt(tree, "selectedPageCount", 0)), nil
}

// AddPdfPagesFromFile adds a range of pages of a PDF file and returns the number of the first
// added page in the merged document.
func (m *PdfMerge) AddPdfPagesFromFile(filePath string, firstPage, lastPage int, password string) (int, error) {
	data, err := readFile(filePath)
	if err != nil {
		return 0, err
	}
	return m.AddPdfPages(data, firstPage, lastPage, password)
}

// AddPdfPagesFromFileByRanges adds the pages of a PDF file selected by page ranges and returns the
// number of the first added page in the merged document.
func (m *PdfMerge) AddPdfPagesFromFileByRanges(filePath string, pageRanges string, password string) (int, error) {
	data, err := readFile(filePath)
	if err != nil {
		return 0, err
	}
	return m.AddPdfPagesByRanges(data, pageRanges, password)
}

// AddBlankPage adds a blank page of the given size and orientation and returns its number in the
// merged document.
func (m *PdfMerge) AddBlankPage(pageSize PdfPageSize, pageOrientation PdfPageOrientation) (int, error) {
	if pageSize.IsZero() {
		return 0, errors.New("a page size is required")
	}
	return m.add("addBlankPage", pageArgs(pageSize, pageOrientation).(wireMap), 1), nil
}

// AddImagePage adds a page showing an image and returns its number in the merged document; the
// zero page size gives the page the size of the image.
func (m *PdfMerge) AddImagePage(imageData []byte, pageSize PdfPageSize, pageOrientation PdfPageOrientation) (int, error) {
	if len(imageData) == 0 {
		return 0, errors.New("the image data cannot be empty")
	}
	return m.add("addImagePage", pageArgs(pageSize, pageOrientation, wireField{"imageData", imageData}).(wireMap), 1), nil
}

// AddImagePageFromFile adds a page showing an image file and returns its number in the merged document.
func (m *PdfMerge) AddImagePageFromFile(imagePath string, pageSize PdfPageSize, pageOrientation PdfPageOrientation) (int, error) {
	data, err := readFile(imagePath)
	if err != nil {
		return 0, err
	}
	return m.AddImagePage(data, pageSize, pageOrientation)
}

// Save merges the PDFs and returns the result as bytes.
func (m *PdfMerge) Save() ([]byte, error) {
	return m.SaveContext(context.Background())
}

// SaveContext is Save with a context. A merge without inputs is refused before any request.
func (m *PdfMerge) SaveContext(ctx context.Context) ([]byte, error) {
	if m.inputs == 0 {
		return nil, errors.New("add at least one PDF before saving the merge")
	}
	m.settings.Flatten = m.Flatten
	m.settings.Bookmarks = m.Bookmarks
	m.settings.OpenAction = nil
	if !isNilAction(m.OpenAction) {
		m.settings.OpenAction = m.OpenAction
	}
	m.settings.KeepFieldsSeparate, m.settings.KeepSourceBookmarks = nil, nil
	if !m.KeepFieldsSeparate {
		m.settings.KeepFieldsSeparate = new(bool)
	}
	if !m.KeepSourceBookmarks {
		m.settings.KeepSourceBookmarks = new(bool)
	}
	pdf, mergeInfo, err := m.sendBatch(ctx, "merge", nil)
	if err != nil {
		return nil, err
	}
	if mergeInfo != nil {
		m.PdfMergeInfo.TotalPagesProduced = mergeInfo.TotalPagesProduced
		m.PdfMergeInfo.PagesPerDocument = mergeInfo.PagesPerDocument
	}
	return pdf, nil
}

// SaveToFile merges the PDFs and writes the result to a file.
func (m *PdfMerge) SaveToFile(filePath string) error {
	pdf, err := m.Save()
	if err != nil {
		return err
	}
	return writeFile(filePath, pdf)
}
