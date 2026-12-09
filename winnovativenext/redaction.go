package winnovativenext

import (
	"context"
	"errors"
)

// PdfRedactionArea is an area of a page removed by a PdfRedactor, with the fill and the overlay
// drawn over it. A member left unset takes the value of the redactor.
type PdfRedactionArea struct {
	pageNumber        int
	bounds            PdfRectangleF
	assigned          map[string]bool
	fillColor         PdfColor
	overlayText       string
	overlayTextColor  PdfColor
	overlayFontSize   float32
	repeatOverlayText bool
	overlayImage      []byte
	keepAspect        bool
	resolveBounds     func() (PdfRectangleF, error)
}

func newRedactionArea(pageNumber int) *PdfRedactionArea {
	return &PdfRedactionArea{pageNumber: pageNumber, assigned: map[string]bool{}, fillColor: PdfColorNone,
		overlayTextColor: PdfColorNone, keepAspect: true}
}

// NewPdfRedactionArea creates an area of a page to redact: the 1-based page number and the area,
// in points from the top-left corner of the page.
func NewPdfRedactionArea(pageNumber int, bounds PdfRectangleF) (*PdfRedactionArea, error) {
	if pageNumber < 1 {
		return nil, errors.New("the page number must be 1 or greater")
	}
	area := newRedactionArea(pageNumber)
	area.bounds = bounds
	return area, nil
}

// PageNumber returns the 1-based number of the page.
func (a *PdfRedactionArea) PageNumber() int { return a.pageNumber }

// Bounds returns the area, in points from the top-left corner of the page.
func (a *PdfRedactionArea) Bounds() (PdfRectangleF, error) {
	if a.resolveBounds != nil {
		resolve := a.resolveBounds
		bounds, err := resolve()
		if err != nil {
			return PdfRectangleF{}, err
		}
		a.resolveBounds, a.bounds = nil, bounds
	}
	return a.bounds, nil
}

// FillColor returns the color that fills the area, or PdfColorNone.
func (a *PdfRedactionArea) FillColor() PdfColor { return a.fillColor }

// SetFillColor sets the color that fills the area; PdfColorNone leaves it empty.
func (a *PdfRedactionArea) SetFillColor(color PdfColor) {
	a.fillColor = color
	a.assigned["fillColor"] = true
}

// OverlayText returns the text drawn over the area.
func (a *PdfRedactionArea) OverlayText() string { return a.overlayText }

// SetOverlayText sets the text drawn over the area; an empty text draws none.
func (a *PdfRedactionArea) SetOverlayText(text string) {
	a.overlayText = text
	a.assigned["overlayText"] = true
}

// OverlayTextColor returns the color of the overlay text.
func (a *PdfRedactionArea) OverlayTextColor() PdfColor { return a.overlayTextColor }

// SetOverlayTextColor sets the color of the overlay text.
func (a *PdfRedactionArea) SetOverlayTextColor(color PdfColor) {
	a.overlayTextColor = color
	a.assigned["overlayTextColor"] = true
}

// OverlayFontSize returns the font size of the overlay text in points; 0 fits the text to the area.
func (a *PdfRedactionArea) OverlayFontSize() float32 { return a.overlayFontSize }

// SetOverlayFontSize sets the font size of the overlay text in points; 0 fits the text to the area.
func (a *PdfRedactionArea) SetOverlayFontSize(size float32) {
	a.overlayFontSize = size
	a.assigned["overlayFontSize"] = true
}

// RepeatOverlayText reports whether the overlay text is repeated to fill the area.
func (a *PdfRedactionArea) RepeatOverlayText() bool { return a.repeatOverlayText }

// SetRepeatOverlayText repeats the overlay text to fill the area.
func (a *PdfRedactionArea) SetRepeatOverlayText(repeat bool) {
	a.repeatOverlayText = repeat
	a.assigned["repeatOverlayText"] = true
}

// SetOverlayImage sets the image drawn over the area, from image data (JPEG, PNG or WebP); nil
// removes the image of the redactor from this area.
func (a *PdfRedactionArea) SetOverlayImage(imageData []byte, keepAspect bool) {
	a.overlayImage, a.keepAspect = imageData, keepAspect
	a.assigned["overlayImage"] = true
}

// SetOverlayImageFromFile sets the image drawn over the area, from an image file (JPEG, PNG or WebP).
func (a *PdfRedactionArea) SetOverlayImageFromFile(imageFile string, keepAspect bool) error {
	data, err := readFile(imageFile)
	if err != nil {
		return err
	}
	a.SetOverlayImage(data, keepAspect)
	return nil
}

func (a *PdfRedactionArea) hasOverrides() bool { return len(a.assigned) > 0 }

func (a *PdfRedactionArea) overrides() wireMap {
	fields := wireMap{}
	if a.assigned["fillColor"] {
		fields = append(fields, wireField{"fillColor", colorArg(a.fillColor)})
	}
	if a.assigned["overlayText"] {
		fields = append(fields, wireField{"overlayText", a.overlayText})
	}
	if a.assigned["overlayTextColor"] {
		fields = append(fields, wireField{"overlayTextColor", colorArg(a.overlayTextColor)})
	}
	if a.assigned["overlayFontSize"] {
		fields = append(fields, wireField{"overlayFontSize", a.overlayFontSize})
	}
	if a.assigned["repeatOverlayText"] {
		fields = append(fields, wireField{"repeatOverlayText", a.repeatOverlayText})
	}
	if a.assigned["overlayImage"] {
		if a.overlayImage == nil {
			fields = append(fields, wireField{"overlayImage", "none"})
		} else {
			fields = append(fields, wireField{"overlayImage", &overlayImage{a.overlayImage, a.keepAspect}})
		}
	}
	return fields
}

func readRedactionArea(node any) *PdfRedactionArea {
	area := newRedactionArea(jsonInt(node, "pageNumber", 0))
	area.bounds = readRectValue(jsonNode(node, "bounds"))
	return area
}

type overlayImage struct {
	data       []byte
	keepAspect bool
}

func (o *overlayImage) writeWire(w *jsonWriter) {
	w.buf.WriteString(`{"imageData":`)
	w.writeBytes(o.data)
	if o.keepAspect {
		w.buf.WriteString(`,"keepAspect":true}`)
	} else {
		w.buf.WriteString(`,"keepAspect":false}`)
	}
}

type redactorSettings struct {
	FillColor                     PdfColor            `wire:"fillColor"`
	OverlayText                   string              `wire:"overlayText"`
	OverlayTextColor              PdfColor            `wire:"overlayTextColor"`
	OverlayFontSize               float32             `wire:"overlayFontSize"`
	OverlayTextLanguage           string              `wire:"overlayTextLanguage"`
	RepeatOverlayText             bool                `wire:"repeatOverlayText"`
	OverlayImage                  *overlayImage       `wire:"overlayImage"`
	RemoveEmbeddedFiles           bool                `wire:"removeEmbeddedFiles"`
	RemoveHiddenContent           bool                `wire:"removeHiddenContent"`
	RemoveIntersectingAnnotations bool                `wire:"removeIntersectingAnnotations"`
	RemoveJavaScript              bool                `wire:"removeJavaScript"`
	RemoveMetadata                bool                `wire:"removeMetadata"`
	PdfDocumentInfo               *PdfDocumentInfo    `wire:"pdfDocumentInfo"`
	PdfSecurityOptions            *PdfSecurityOptions `wire:"pdfSecurityOptions"`
	PdfViewerPreferences          *ViewerPreferences  `wire:"pdfViewerPreferences"`
}

func newRedactorSettings() *redactorSettings {
	return &redactorSettings{FillColor: PdfColorBlack, OverlayTextColor: PdfColorWhite, RemoveIntersectingAnnotations: true,
		PdfDocumentInfo: NewPdfDocumentInfo(), PdfSecurityOptions: NewPdfSecurityOptions(), PdfViewerPreferences: NewViewerPreferences()}
}

func init() {
	registerDefaults(func() any { return newRedactorSettings() })
}

type redactionElement struct {
	args        wireMap
	area        *PdfRedactionArea
	writeBounds bool
	areas       []*PdfRedactionArea
}

func (e *redactionElement) fields() wireMap {
	fields := wireMap{}
	for _, field := range e.args {
		if field.Value != nil {
			fields = append(fields, field)
		}
	}
	if e.area != nil {
		if e.writeBounds {
			bounds, _ := e.area.Bounds()
			fields = append(fields, wireField{"bounds", bounds})
		}
		fields = append(fields, e.area.overrides()...)
	}
	last := -1
	for i, area := range e.areas {
		if area.hasOverrides() {
			last = i
		}
	}
	if last >= 0 {
		var areas []wireMap
		for _, area := range e.areas[:last+1] {
			areas = append(areas, area.overrides())
		}
		fields = append(fields, wireField{"areas", areas})
	}
	return fields
}

func (e *redactionElement) writeWire(w *jsonWriter) {
	w.writeMap(e.fields())
}

// PdfRedactor removes text, images and graphics from areas of the pages of a PDF document. Areas
// are given as rectangles or whole pages, found by searching the text or the personal data of the
// document, or read from the redaction annotations of the document.
type PdfRedactor struct {
	// Connection is the connection used for the requests of this object; nil means the package default.
	Connection *ServiceConnection
	// FillColor is the color that fills the redacted areas; PdfColorNone leaves them empty. The
	// default value is black.
	FillColor PdfColor
	// OverlayText is the text drawn over the redacted areas; empty for none.
	OverlayText string
	// OverlayTextColor is the color of the overlay text. The default value is white.
	OverlayTextColor PdfColor
	// OverlayFontSize is the font size of the overlay text in points; 0, the default, fits the text
	// to each area.
	OverlayFontSize float32
	// OverlayTextLanguage is the language of the overlay text, for example "en-US", written for accessibility.
	OverlayTextLanguage string
	// RepeatOverlayText repeats the overlay text to fill each area. The default value is false.
	RepeatOverlayText bool
	// RemoveEmbeddedFiles removes the files embedded in the document. The default value is false.
	RemoveEmbeddedFiles bool
	// RemoveHiddenContent removes hidden content: hidden layers, text drawn invisible and content
	// outside the pages. The default value is false.
	RemoveHiddenContent bool
	// RemoveIntersectingAnnotations removes the annotations that intersect the redacted areas. The
	// default value is true.
	RemoveIntersectingAnnotations bool
	// RemoveJavaScript removes the JavaScript of the document. The default value is false.
	RemoveJavaScript bool
	// RemoveMetadata removes the document metadata. The default value is false.
	RemoveMetadata bool
	// PdfDocumentInfo is the document information written to the redacted document.
	PdfDocumentInfo *PdfDocumentInfo
	// PdfSecurityOptions holds the encryption and permissions applied to the redacted document.
	PdfSecurityOptions *PdfSecurityOptions
	// PdfViewerPreferences holds the viewer preferences written to the redacted document.
	PdfViewerPreferences *ViewerPreferences
	// Result holds the counts of what the last save removed, or nil before the document is saved.
	Result *PdfRedactionResult

	source          []byte
	password        string
	overlayImage    *overlayImage
	commands        []*pdfCommand
	results         map[int]any
	info            any
	redactions      any
	redactionsCount int
}

// NewPdfRedactor creates a redactor of the PDF given as bytes; the password opens an encrypted one.
func NewPdfRedactor(pdf []byte, password string) (*PdfRedactor, error) {
	if len(pdf) == 0 {
		return nil, errors.New("the PDF data cannot be empty")
	}
	return &PdfRedactor{FillColor: PdfColorBlack, OverlayTextColor: PdfColorWhite, RemoveIntersectingAnnotations: true,
		PdfDocumentInfo: NewPdfDocumentInfo(), PdfSecurityOptions: NewPdfSecurityOptions(), PdfViewerPreferences: NewViewerPreferences(),
		source: pdf, password: password, results: map[int]any{}, redactionsCount: -1}, nil
}

// NewPdfRedactorFromFile creates a redactor of the PDF at the given path.
func NewPdfRedactorFromFile(filePath, password string) (*PdfRedactor, error) {
	data, err := readFile(filePath)
	if err != nil {
		return nil, err
	}
	return NewPdfRedactor(data, password)
}

func (r *PdfRedactor) connection() *ServiceConnection {
	return resolveConnection(r.Connection)
}

// SetOverlayImage sets the image drawn over the redacted areas, from image data (JPEG, PNG or WebP);
// keepAspect keeps the aspect ratio of the image.
func (r *PdfRedactor) SetOverlayImage(imageData []byte, keepAspect bool) error {
	if len(imageData) == 0 {
		return errors.New("the image data cannot be empty")
	}
	r.overlayImage = &overlayImage{imageData, keepAspect}
	return nil
}

// SetOverlayImageFromFile sets the image drawn over the redacted areas, from an image file.
func (r *PdfRedactor) SetOverlayImageFromFile(imageFile string, keepAspect bool) error {
	data, err := readFile(imageFile)
	if err != nil {
		return err
	}
	return r.SetOverlayImage(data, keepAspect)
}

func (r *PdfRedactor) queue(op string, pageNumber *int, element *redactionElement) int {
	r.commands = append(r.commands, &pdfCommand{op: op, page: pageNumber, element: element})
	return len(r.commands) - 1
}

// AddRedaction adds an area of a page to redact and returns it: the 1-based page number and the
// area, in points from the top-left corner of the page.
func (r *PdfRedactor) AddRedaction(pageNumber int, area PdfRectangleF) (*PdfRedactionArea, error) {
	redaction, err := NewPdfRedactionArea(pageNumber, area)
	if err != nil {
		return nil, err
	}
	return redaction, r.AddRedactionArea(redaction)
}

// AddRedactionArea adds an area to redact.
func (r *PdfRedactor) AddRedactionArea(area *PdfRedactionArea) error {
	if area == nil {
		return errors.New("a redaction area is required")
	}
	r.queue("addRedaction", page(area.pageNumber), &redactionElement{area: area, writeBounds: true})
	return nil
}

// AddRedactionMatch adds the areas of a text match to redact, one per rectangle of the match, and
// returns them; the match comes from FindText, FindTextPattern or FindPersonalData of this redactor.
func (r *PdfRedactor) AddRedactionMatch(match *PdfTextMatch) ([]*PdfRedactionArea, error) {
	if match == nil {
		return nil, errors.New("a match is required")
	}
	if match.search == nil {
		return nil, errors.New("the match must come from FindText or FindPersonalData of this redactor")
	}
	areas := []*PdfRedactionArea{}
	element := &redactionElement{args: wireMap{{"find", match.search}, {"matchIndex", match.searchIndex}}}
	index := r.queue("addRedactionMatch", nil, element)
	count := len(match.Bounds)
	if count == 0 {
		count = 1
	}
	for i := 0; i < count; i++ {
		area := newRedactionArea(match.PageNumber)
		area.resolveBounds = r.areaBounds(index, i)
		areas = append(areas, area)
	}
	element.areas = areas
	return areas, nil
}

// RedactPage redacts a whole page and returns its area.
func (r *PdfRedactor) RedactPage(pageNumber int) *PdfRedactionArea {
	element := &redactionElement{}
	index := r.queue("redactPage", page(pageNumber), element)
	element.area = newRedactionArea(pageNumber)
	element.area.resolveBounds = r.areaBounds(index, 0)
	return element.area
}

// RedactPages redacts a range of whole pages and returns their areas, one per page; the page
// numbers are 1-based.
func (r *PdfRedactor) RedactPages(firstPage, lastPage int) ([]*PdfRedactionArea, error) {
	if firstPage < 1 || lastPage < firstPage {
		return nil, errors.New("the page range is not valid")
	}
	element := &redactionElement{args: wireMap{{"firstPage", firstPage}, {"lastPage", lastPage}}}
	index := r.queue("redactPages", nil, element)
	for pageNumber := firstPage; pageNumber <= lastPage; pageNumber++ {
		area := newRedactionArea(pageNumber)
		area.resolveBounds = r.areaBounds(index, pageNumber-firstPage)
		element.areas = append(element.areas, area)
	}
	return element.areas, nil
}

func (r *PdfRedactor) areaBounds(index, position int) func() (PdfRectangleF, error) {
	return func() (PdfRectangleF, error) {
		result, err := r.resultOf(context.Background(), index)
		if err != nil {
			return PdfRectangleF{}, err
		}
		items := jsonItems(jsonNode(result, "areas"))
		if position < len(items) {
			return readRectValue(jsonNode(items[position], "bounds")), nil
		}
		return PdfRectangleF{}, nil
	}
}

// RedactText redacts every occurrence of a text and returns the number of occurrences.
func (r *PdfRedactor) RedactText(text string, matchCase, wholeWord bool) (int, error) {
	return r.RedactTextContext(context.Background(), text, matchCase, wholeWord)
}

// RedactTextContext is RedactText with a context.
func (r *PdfRedactor) RedactTextContext(ctx context.Context, text string, matchCase, wholeWord bool) (int, error) {
	args, err := textArgs(text, matchCase, wholeWord)
	if err != nil {
		return 0, err
	}
	return r.count(ctx, "redactText", args)
}

// RedactTextPattern redacts every match of a regular expression and returns the number of matches.
// The pattern and its options are applied by the service with .NET regular expression syntax; the
// options are names of the .NET RegexOptions members: IgnoreCase, Multiline, ExplicitCapture,
// Compiled, Singleline, IgnorePatternWhitespace, RightToLeft, ECMAScript, CultureInvariant and
// NonBacktracking.
func (r *PdfRedactor) RedactTextPattern(pattern string, regexOptions []string) (int, error) {
	return r.RedactTextPatternContext(context.Background(), pattern, regexOptions)
}

// RedactTextPatternContext is RedactTextPattern with a context.
func (r *PdfRedactor) RedactTextPatternContext(ctx context.Context, pattern string, regexOptions []string) (int, error) {
	args, err := patternArgs(pattern, regexOptions)
	if err != nil {
		return 0, err
	}
	return r.count(ctx, "redactText", args)
}

// RedactPersonalData redacts the personal data of the given types and returns the number of matches.
func (r *PdfRedactor) RedactPersonalData(types PdfPersonalDataTypes) (int, error) {
	return r.RedactPersonalDataContext(context.Background(), types)
}

// RedactPersonalDataContext is RedactPersonalData with a context.
func (r *PdfRedactor) RedactPersonalDataContext(ctx context.Context, types PdfPersonalDataTypes) (int, error) {
	return r.count(ctx, "redactPersonalData", typesArgs(types))
}

// AddRedactionAnnotations redacts the areas marked by the redaction annotations of the document
// and returns their number.
func (r *PdfRedactor) AddRedactionAnnotations() (int, error) {
	return r.AddRedactionAnnotationsContext(context.Background())
}

// AddRedactionAnnotationsContext is AddRedactionAnnotations with a context.
func (r *PdfRedactor) AddRedactionAnnotationsContext(ctx context.Context) (int, error) {
	return r.count(ctx, "addRedactionAnnotations", nil)
}

// FindText finds the occurrences of a text; the matches can be redacted with AddRedactionMatch.
func (r *PdfRedactor) FindText(text string, matchCase, wholeWord bool) ([]*PdfTextMatch, error) {
	return r.FindTextContext(context.Background(), text, matchCase, wholeWord)
}

// FindTextContext is FindText with a context.
func (r *PdfRedactor) FindTextContext(ctx context.Context, text string, matchCase, wholeWord bool) ([]*PdfTextMatch, error) {
	args, err := textArgs(text, matchCase, wholeWord)
	if err != nil {
		return nil, err
	}
	return r.find(ctx, "findText", args)
}

// FindTextPattern finds the matches of a regular expression, applied by the service with .NET
// regular expression syntax; the options are as for RedactTextPattern.
func (r *PdfRedactor) FindTextPattern(pattern string, regexOptions []string) ([]*PdfTextMatch, error) {
	return r.FindTextPatternContext(context.Background(), pattern, regexOptions)
}

// FindTextPatternContext is FindTextPattern with a context.
func (r *PdfRedactor) FindTextPatternContext(ctx context.Context, pattern string, regexOptions []string) ([]*PdfTextMatch, error) {
	args, err := patternArgs(pattern, regexOptions)
	if err != nil {
		return nil, err
	}
	return r.find(ctx, "findText", args)
}

// FindPersonalData finds the personal data of the given types.
func (r *PdfRedactor) FindPersonalData(types PdfPersonalDataTypes) ([]*PdfTextMatch, error) {
	return r.FindPersonalDataContext(context.Background(), types)
}

// FindPersonalDataContext is FindPersonalData with a context.
func (r *PdfRedactor) FindPersonalDataContext(ctx context.Context, types PdfPersonalDataTypes) ([]*PdfTextMatch, error) {
	return r.find(ctx, "findPersonalData", typesArgs(types))
}

func textArgs(text string, matchCase, wholeWord bool) (wireMap, error) {
	if text == "" {
		return nil, errors.New("the text cannot be empty")
	}
	return wireMap{{"text", text}, {"matchCase", matchCase}, {"wholeWord", wholeWord}}, nil
}

func patternArgs(pattern string, regexOptions []string) (wireMap, error) {
	if pattern == "" {
		return nil, errors.New("the pattern cannot be empty")
	}
	args := wireMap{{"pattern", pattern}}
	if len(regexOptions) > 0 {
		args = append(args, wireField{"regexOptions", regexOptions})
	}
	return args, nil
}

func typesArgs(types PdfPersonalDataTypes) wireMap {
	if types == PdfPersonalDataTypesAll {
		return nil
	}
	return wireMap{{"types", types}}
}

func (r *PdfRedactor) count(ctx context.Context, op string, args wireMap) (int, error) {
	index := r.queue(op, nil, &redactionElement{args: args})
	result, err := r.resultOf(ctx, index)
	if err != nil {
		return 0, err
	}
	return jsonInt(result, "count", 0), nil
}

func (r *PdfRedactor) find(ctx context.Context, op string, args wireMap) ([]*PdfTextMatch, error) {
	search := wireMap{{"op", op}}
	search = append(search, args...)
	commands := r.preview(len(r.commands))
	commands = append(commands, previewCommand(len(r.commands), &pdfCommand{op: op, element: &redactionElement{args: args}}))
	tree, err := r.postPreview(ctx, commands, false)
	if err != nil {
		return nil, err
	}
	matches := []*PdfTextMatch{}
	for _, result := range jsonItems(jsonNode(tree, "results")) {
		if jsonInt(result, "index", -1) != len(r.commands) {
			continue
		}
		for _, node := range jsonItems(jsonNode(result, "matches")) {
			match := readTextMatch(node)
			match.search, match.searchIndex = search, len(matches)
			matches = append(matches, match)
		}
	}
	return matches, nil
}

func readTextMatch(node any) *PdfTextMatch {
	match := NewPdfTextMatch()
	match.PageNumber = jsonInt(node, "pageNumber", 0)
	match.Text = jsonText(node, "text", "")
	match.Bounds = []PdfRectangleF{}
	for _, item := range jsonItems(jsonNode(node, "bounds")) {
		match.Bounds = append(match.Bounds, readRectValue(item))
	}
	match.Quads = []PdfQuadF{}
	for _, item := range jsonItems(jsonNode(node, "quads")) {
		if quad := readQuad(item); quad != nil {
			match.Quads = append(match.Quads, *quad)
		}
	}
	match.PersonalDataType = PdfPersonalDataTypes(readFlags(jsonNode(node, "personalDataType"), pdfPersonalDataTypesNames))
	return match
}

func (r *PdfRedactor) preview(count int) []wireMap {
	commands := []wireMap{}
	for i := 0; i < count; i++ {
		commands = append(commands, previewCommand(i, r.commands[i]))
	}
	return commands
}

func previewCommand(index int, command *pdfCommand) wireMap {
	entry := wireMap{{"index", index}, {"op", command.op}}
	if command.page != nil {
		entry = append(entry, wireField{"page", *command.page})
	}
	if element, ok := command.element.(*redactionElement); ok && len(element.fields()) > 0 {
		entry = append(entry, wireField{"element", element})
	}
	return entry
}

func (r *PdfRedactor) resultOf(ctx context.Context, index int) (any, error) {
	if cached, ok := r.results[index]; ok {
		return cached, nil
	}
	tree, err := r.postPreview(ctx, r.preview(index+1), false)
	if err != nil {
		return nil, err
	}
	for _, result := range jsonItems(jsonNode(tree, "results")) {
		r.results[jsonInt(result, "index", -1)] = result
	}
	return r.results[index], nil
}

func (r *PdfRedactor) postPreview(ctx context.Context, commands []wireMap, includeRedactions bool) (any, error) {
	resources := newResourceBag()
	body := wireMap{{"source", r.source}}
	if r.password != "" {
		body = append(body, wireField{"sourcePassword", r.password})
	}
	body = append(body, wireField{"commands", commands})
	if includeRedactions {
		body = append(body, wireField{"includeRedactions", true})
	}
	body = append(body, wireField{"resources", resources.Entries()})
	return r.connection().postJSON(ctx, "redact/preview", body, resources)
}

// Redactions returns the areas redacted by the commands so far, as the service computes them.
func (r *PdfRedactor) Redactions() ([]*PdfRedactionArea, error) {
	if r.redactionsCount != len(r.commands) {
		tree, err := r.postPreview(context.Background(), r.preview(len(r.commands)), true)
		if err != nil {
			return nil, err
		}
		r.redactions, r.redactionsCount = jsonNode(tree, "redactions"), len(r.commands)
	}
	areas := []*PdfRedactionArea{}
	for _, node := range jsonItems(r.redactions) {
		areas = append(areas, readRedactionArea(node))
	}
	return areas, nil
}

func (r *PdfRedactor) sourceInfo() (any, error) {
	if r.info == nil {
		tree, err := postInfo(context.Background(), r.connection(), r.source, r.password, "")
		if err != nil {
			return nil, err
		}
		r.info = tree
	}
	return r.info, nil
}

// PageCount returns the number of pages of the document.
func (r *PdfRedactor) PageCount() (int, error) {
	tree, err := r.sourceInfo()
	if err != nil {
		return 0, err
	}
	return jsonInt(tree, "pageCount", 0), nil
}

// GetPdfPageInfo returns the size and boxes of a page of the document.
func (r *PdfRedactor) GetPdfPageInfo(pageNumber int) (*PdfPageInfo, error) {
	tree, err := r.sourceInfo()
	if err != nil {
		return nil, err
	}
	return findPageInfo(jsonNode(tree, "pages"), pageNumber)
}

// Save applies the redactions and returns the redacted document.
func (r *PdfRedactor) Save() ([]byte, error) {
	return r.SaveContext(context.Background())
}

// SaveContext is Save with a context.
func (r *PdfRedactor) SaveContext(ctx context.Context) ([]byte, error) {
	return r.send(ctx, false)
}

// SaveToFile applies the redactions and writes the redacted document to a file.
func (r *PdfRedactor) SaveToFile(filePath string) error {
	pdf, err := r.Save()
	if err != nil {
		return err
	}
	return writeFile(filePath, pdf)
}

// SaveRedactionMarks returns the document with the areas marked by redaction annotations, for
// review before they are applied; nothing is removed.
func (r *PdfRedactor) SaveRedactionMarks() ([]byte, error) {
	return r.SaveRedactionMarksContext(context.Background())
}

// SaveRedactionMarksContext is SaveRedactionMarks with a context.
func (r *PdfRedactor) SaveRedactionMarksContext(ctx context.Context) ([]byte, error) {
	return r.send(ctx, true)
}

// SaveRedactionMarksToFile writes the document with the areas marked by redaction annotations to a file.
func (r *PdfRedactor) SaveRedactionMarksToFile(filePath string) error {
	pdf, err := r.SaveRedactionMarks()
	if err != nil {
		return err
	}
	return writeFile(filePath, pdf)
}

func (r *PdfRedactor) settings() *redactorSettings {
	return &redactorSettings{FillColor: r.FillColor, OverlayText: r.OverlayText, OverlayTextColor: r.OverlayTextColor,
		OverlayFontSize: r.OverlayFontSize, OverlayTextLanguage: r.OverlayTextLanguage, RepeatOverlayText: r.RepeatOverlayText,
		OverlayImage: r.overlayImage, RemoveEmbeddedFiles: r.RemoveEmbeddedFiles, RemoveHiddenContent: r.RemoveHiddenContent,
		RemoveIntersectingAnnotations: r.RemoveIntersectingAnnotations, RemoveJavaScript: r.RemoveJavaScript,
		RemoveMetadata: r.RemoveMetadata, PdfDocumentInfo: r.PdfDocumentInfo, PdfSecurityOptions: r.PdfSecurityOptions,
		PdfViewerPreferences: r.PdfViewerPreferences}
}

func (r *PdfRedactor) send(ctx context.Context, redactionMarks bool) ([]byte, error) {
	resources := newResourceBag()
	commands := []wireMap{}
	for _, command := range r.commands {
		entry := wireMap{{"op", command.op}}
		if command.page != nil {
			entry = append(entry, wireField{"page", *command.page})
		}
		if element, ok := command.element.(*redactionElement); ok && len(element.fields()) > 0 {
			entry = append(entry, wireField{"element", element})
		}
		commands = append(commands, entry)
	}
	body := wireMap{{"source", r.source}}
	if r.password != "" {
		body = append(body, wireField{"sourcePassword", r.password})
	}
	body = append(body, wireField{"settings", r.settings()}, wireField{"commands", commands})
	if redactionMarks {
		body = append(body, wireField{"saveRedactionMarks", true})
	}
	body = append(body, wireField{"resources", resources.Entries()})
	answer, err := r.connection().post(ctx, "redact", body, resources, "application/pdf")
	if err != nil {
		return nil, err
	}
	r.Result = nil
	if header := answer.Header.Get("X-Winnovative-Redaction-Result"); header != "" {
		if tree, err := parseJSON([]byte(header)); err == nil {
			r.Result = readRedactionResult(tree)
		}
	}
	return answer.Body, nil
}

func readRedactionResult(node any) *PdfRedactionResult {
	if node == nil {
		return nil
	}
	result := NewPdfRedactionResult()
	result.RemovedCharacters = jsonInt(node, "removedCharacters", 0)
	result.RemovedImages = jsonInt(node, "removedImages", 0)
	result.RedactedImages = jsonInt(node, "redactedImages", 0)
	result.RedactedShapes = jsonInt(node, "redactedShapes", 0)
	result.RemovedAnnotations = jsonInt(node, "removedAnnotations", 0)
	result.RemovedFormFields = jsonInt(node, "removedFormFields", 0)
	result.RemovedSignatures = jsonInt(node, "removedSignatures", 0)
	result.RemovedHiddenItems = jsonInt(node, "removedHiddenItems", 0)
	return result
}

// Dispose releases the object; it holds no resource on the service.
func (r *PdfRedactor) Dispose() {
	r.commands = nil
	r.results = map[int]any{}
}
