package winnovativenext

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"
)

// PdfColor is an RGB or CMYK color, with the same names and factories as the native class. A
// color is a value: compare it with Equals, and use PdfColorNone where the native code passes
// null, for a shape without fill or without border.
type PdfColor struct {
	// R is the red component, 0 to 255.
	R int
	// G is the green component, 0 to 255.
	G int
	// B is the blue component, 0 to 255.
	B int
	// CyanComponent is the cyan component of a CMYK color, 0 to 100.
	CyanComponent float32
	// MagentaComponent is the magenta component of a CMYK color, 0 to 100.
	MagentaComponent float32
	// YellowComponent is the yellow component of a CMYK color, 0 to 100.
	YellowComponent float32
	// BlackComponent is the black component of a CMYK color, 0 to 100.
	BlackComponent float32
	// ColorModel is the model of the color, RGB unless created with PdfColorFromCmyk.
	ColorModel PdfColorModel
	// Name is the name of a named color, empty for a color given by its components.
	Name string
	none bool
}

// PdfColorNone is the absence of a color, the value of a color property the native code sets
// to null: a shape without fill or without border. It is written as "none".
var PdfColorNone = PdfColor{none: true}

// NewPdfColor creates an RGB color from its components, each clamped to 0 to 255.
func NewPdfColor(r, g, b int) PdfColor {
	return PdfColor{R: clamp(r), G: clamp(g), B: clamp(b), ColorModel: PdfColorModelRgb}
}

// PdfColorFromRgb creates a color from red, green and blue components.
func PdfColorFromRgb(red, green, blue int) PdfColor {
	return NewPdfColor(red, green, blue)
}

// PdfColorFromCmyk creates a color from cyan, magenta, yellow and black components, 0 to 100.
func PdfColorFromCmyk(cyan, magenta, yellow, black float32) PdfColor {
	c := PdfColor{CyanComponent: cyan, MagentaComponent: magenta, YellowComponent: yellow, BlackComponent: black,
		ColorModel: PdfColorModelCmyk}
	c.R = clamp(int(255*(1-float64(cyan)/100)*(1-float64(black)/100) + 0.5))
	c.G = clamp(int(255*(1-float64(magenta)/100)*(1-float64(black)/100) + 0.5))
	c.B = clamp(int(255*(1-float64(yellow)/100)*(1-float64(black)/100) + 0.5))
	return c
}

// PdfColorFromHex creates a color from a hexadecimal string, #RGB or #RRGGBB.
func PdfColorFromHex(value string) (PdfColor, error) {
	text := strings.TrimPrefix(strings.TrimSpace(value), "#")
	if len(text) == 3 {
		text = string([]byte{text[0], text[0], text[1], text[1], text[2], text[2]})
	}
	if len(text) != 6 {
		return PdfColorNone, errors.New("a hex color is #RGB or #RRGGBB")
	}
	number, err := strconv.ParseUint(text, 16, 32)
	if err != nil {
		return PdfColorNone, errors.New("a hex color is #RGB or #RRGGBB")
	}
	return NewPdfColor(int(number>>16)&0xFF, int(number>>8)&0xFF, int(number)&0xFF), nil
}

// PdfColorFromName returns a color by its name, as the named constants spell it.
func PdfColorFromName(name string) (PdfColor, error) {
	color, ok := PdfColorTryFromName(name)
	if !ok {
		return PdfColorNone, fmt.Errorf("unknown color name: %s", name)
	}
	return color, nil
}

// PdfColorTryFromName returns the named color and true, or false when the name is not one of the
// constants; spaces and dashes in the name are ignored, as is its case.
func PdfColorTryFromName(name string) (PdfColor, bool) {
	key := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(name, " ", ""), "-", ""))
	color, ok := namedColors[key]
	return color, ok
}

// IsNone reports whether this is the absence of a color.
func (c PdfColor) IsNone() bool { return c.none }

// IsRgb reports whether the color uses the RGB model.
func (c PdfColor) IsRgb() bool { return !c.none && c.ColorModel != PdfColorModelCmyk }

// IsCmyk reports whether the color uses the CMYK model.
func (c PdfColor) IsCmyk() bool { return !c.none && c.ColorModel == PdfColorModelCmyk }

// CreateBrighter returns a brighter shade of this color.
func (c PdfColor) CreateBrighter() PdfColor {
	return NewPdfColor(c.R+(255-c.R)*3/10, c.G+(255-c.G)*3/10, c.B+(255-c.B)*3/10)
}

// CreateDarker returns a darker shade of this color.
func (c PdfColor) CreateDarker() PdfColor {
	return NewPdfColor(c.R*7/10, c.G*7/10, c.B*7/10)
}

// ToHex returns the color as #RRGGBB.
func (c PdfColor) ToHex() string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

// Equals reports whether the two colors have the same model and components; the name is ignored.
func (c PdfColor) Equals(other PdfColor) bool {
	if c.none || other.none {
		return c.none == other.none
	}
	return c.IsCmyk() == other.IsCmyk() && c.R == other.R && c.G == other.G && c.B == other.B &&
		c.CyanComponent == other.CyanComponent && c.MagentaComponent == other.MagentaComponent &&
		c.YellowComponent == other.YellowComponent && c.BlackComponent == other.BlackComponent
}

// String returns the hex form of an RGB color, the components of a CMYK one, or "none".
func (c PdfColor) String() string {
	if c.none {
		return "none"
	}
	if c.IsCmyk() {
		return fmt.Sprintf("cmyk(%g,%g,%g,%g)", c.CyanComponent, c.MagentaComponent, c.YellowComponent, c.BlackComponent)
	}
	return c.ToHex()
}

func clamp(value int) int {
	if value < 0 {
		return 0
	}
	if value > 255 {
		return 255
	}
	return value
}

// PdfPageSize is a page size in points; the named sizes are the native constants. The zero value
// means "not set" where the native code passes null.
type PdfPageSize struct {
	// Width is the page width in points.
	Width int
	// Height is the page height in points.
	Height int
	// Name is the name of a named size, empty for a custom size.
	Name string
}

// NewPdfPageSize creates a custom page size in points.
func NewPdfPageSize(width, height int) PdfPageSize {
	return PdfPageSize{Width: width, Height: height}
}

// Equals reports whether the two sizes have the same width and height; the name is ignored.
func (s PdfPageSize) Equals(other PdfPageSize) bool {
	return s.Width == other.Width && s.Height == other.Height
}

// IsZero reports whether the size is not set.
func (s PdfPageSize) IsZero() bool {
	return s.Width == 0 && s.Height == 0 && s.Name == ""
}

// String returns the name of a named size, or widthxheight.
func (s PdfPageSize) String() string {
	if s.Name != "" {
		return s.Name
	}
	return fmt.Sprintf("%dx%d", s.Width, s.Height)
}

// PdfMargins holds the margins of a PDF page, in points.
type PdfMargins struct {
	Left   int `wire:"left"`
	Right  int `wire:"right"`
	Top    int `wire:"top"`
	Bottom int `wire:"bottom"`
}

// NewPdfMargins creates the four margins, in points.
func NewPdfMargins(left, right, top, bottom int) PdfMargins {
	return PdfMargins{Left: left, Right: right, Top: top, Bottom: bottom}
}

// NewPdfMarginsAll creates four equal margins, as the native single-argument constructor does.
func NewPdfMarginsAll(all int) PdfMargins {
	return PdfMargins{Left: all, Right: all, Top: all, Bottom: all}
}

// PdfPadding holds the padding of a PDF element, in points.
type PdfPadding struct {
	Left   int `wire:"left"`
	Right  int `wire:"right"`
	Top    int `wire:"top"`
	Bottom int `wire:"bottom"`
}

// NewPdfPadding creates the four paddings, in points.
func NewPdfPadding(left, right, top, bottom int) PdfPadding {
	return PdfPadding{Left: left, Right: right, Top: top, Bottom: bottom}
}

// PdfPointF is a point in the PDF coordinate space of the library.
type PdfPointF struct {
	X float32 `wire:"x"`
	Y float32 `wire:"y"`
}

// NewPdfPointF creates a point.
func NewPdfPointF(x, y float32) PdfPointF {
	return PdfPointF{X: x, Y: y}
}

// PdfRectangleF is a rectangle in the PDF coordinate space of the library.
type PdfRectangleF struct {
	X      float32 `wire:"x"`
	Y      float32 `wire:"y"`
	Width  float32 `wire:"width"`
	Height float32 `wire:"height"`
}

// NewPdfRectangleF creates a rectangle from its position and size.
func NewPdfRectangleF(x, y, width, height float32) PdfRectangleF {
	return PdfRectangleF{X: x, Y: y, Width: width, Height: height}
}

// Left returns the left edge.
func (r PdfRectangleF) Left() float32 { return r.X }

// Top returns the top edge.
func (r PdfRectangleF) Top() float32 { return r.Y }

// Right returns the right edge.
func (r PdfRectangleF) Right() float32 { return r.X + r.Width }

// Bottom returns the bottom edge.
func (r PdfRectangleF) Bottom() float32 { return r.Y + r.Height }

// PdfRectangleFFromRectangle returns the rectangle of whole points as a floating-point rectangle.
func PdfRectangleFFromRectangle(rectangle PdfRectangle) PdfRectangleF {
	return PdfRectangleF{X: float32(rectangle.X), Y: float32(rectangle.Y), Width: float32(rectangle.Width), Height: float32(rectangle.Height)}
}

// ToRectangle returns the rectangle rounded to whole points.
func (r PdfRectangleF) ToRectangle() PdfRectangle {
	return PdfRectangle{X: round(r.X), Y: round(r.Y), Width: round(r.Width), Height: round(r.Height)}
}

func round(value float32) int {
	return int(math.RoundToEven(float64(value)))
}

// PdfRectangle is a rectangle in whole points.
type PdfRectangle struct {
	X      int `wire:"x"`
	Y      int `wire:"y"`
	Width  int `wire:"width"`
	Height int `wire:"height"`
}

// NewPdfRectangle creates a rectangle from its position and size.
func NewPdfRectangle(x, y, width, height int) PdfRectangle {
	return PdfRectangle{X: x, Y: y, Width: width, Height: height}
}

// Left returns the left edge.
func (r PdfRectangle) Left() int { return r.X }

// Top returns the top edge.
func (r PdfRectangle) Top() int { return r.Y }

// Right returns the right edge.
func (r PdfRectangle) Right() int { return r.X + r.Width }

// Bottom returns the bottom edge.
func (r PdfRectangle) Bottom() int { return r.Y + r.Height }

// PdfQuadF holds the four transformed corners of a rectangle in page space.
type PdfQuadF struct {
	TopLeft     PdfPointF `wire:"topLeft"`
	TopRight    PdfPointF `wire:"topRight"`
	BottomRight PdfPointF `wire:"bottomRight"`
	BottomLeft  PdfPointF `wire:"bottomLeft"`
}

// PdfPathOperation is one drawing operation of a PdfPathElement; use the factory functions.
type PdfPathOperation struct {
	OperationType PdfPathOperationType `wire:"operationType"`
	Control1      *PdfPointF           `wire:"control1"`
	Control2      *PdfPointF           `wire:"control2"`
	Point         *PdfPointF           `wire:"point"`
}

// PdfPathMoveTo begins a new subpath at the point, without drawing a segment.
func PdfPathMoveTo(x, y float32) PdfPathOperation {
	return PdfPathOperation{OperationType: PdfPathOperationTypeMoveTo, Point: &PdfPointF{X: x, Y: y}}
}

// PdfPathLineTo appends a straight segment from the current point to the point.
func PdfPathLineTo(x, y float32) PdfPathOperation {
	return PdfPathOperation{OperationType: PdfPathOperationTypeLineTo, Point: &PdfPointF{X: x, Y: y}}
}

// PdfPathCurveTo appends a cubic Bezier segment with two control points, ending at the third point.
func PdfPathCurveTo(x1, y1, x2, y2, x3, y3 float32) PdfPathOperation {
	return PdfPathOperation{OperationType: PdfPathOperationTypeCurveTo, Point: &PdfPointF{X: x3, Y: y3},
		Control1: &PdfPointF{X: x1, Y: y1}, Control2: &PdfPointF{X: x2, Y: y2}}
}

// PdfPathClose closes the current subpath with a segment back to its start.
func PdfPathClose() PdfPathOperation {
	return PdfPathOperation{OperationType: PdfPathOperationTypeClose}
}

// PdfLinkPageLocation tells where a link annotation lands on its target page; use the factory
// functions.
type PdfLinkPageLocation struct {
	// Fit is how the target page is fitted in the viewport.
	Fit PdfLinkPageFit
	// Left is the horizontal position, when the fit needs one.
	Left *float32
	// Top is the vertical position, when the fit needs one.
	Top *float32
	// Zoom is the zoom factor of a coordinates destination; nil keeps the viewer's zoom.
	Zoom *float32
}

// PdfLinkPageLocationFitPage fits the whole page in the viewport.
func PdfLinkPageLocationFitPage() *PdfLinkPageLocation {
	return &PdfLinkPageLocation{Fit: PdfLinkPageFitFitPage}
}

// PdfLinkPageLocationFitWidth fits the page width, with the top edge at the given distance from the top.
func PdfLinkPageLocationFitWidth(top float32) *PdfLinkPageLocation {
	return &PdfLinkPageLocation{Fit: PdfLinkPageFitFitWidth, Top: &top}
}

// PdfLinkPageLocationFitHeight fits the page height, with the left edge at the given distance from the left.
func PdfLinkPageLocationFitHeight(left float32) *PdfLinkPageLocation {
	return &PdfLinkPageLocation{Fit: PdfLinkPageFitFitHeight, Left: &left}
}

// PdfLinkPageLocationAtCoordinates puts the given point at the top-left of the viewport, at the
// given zoom; a zoom of 0 keeps the viewer's zoom.
func PdfLinkPageLocationAtCoordinates(left, top, zoom float32) *PdfLinkPageLocation {
	location := &PdfLinkPageLocation{Fit: PdfLinkPageFitAtCoordinates, Left: &left, Top: &top}
	if zoom != 0 {
		location.Zoom = &zoom
	}
	return location
}

func readLocation(node any) *PdfLinkPageLocation {
	if node == nil {
		return nil
	}
	optional := func(key string) *float32 {
		if jsonNode(node, key) == nil {
			return nil
		}
		value := float32(jsonFloat(node, key, 0))
		return &value
	}
	switch jsonText(node, "mode", "") {
	case "FitWidth":
		return &PdfLinkPageLocation{Fit: PdfLinkPageFitFitWidth, Top: optional("top")}
	case "FitHeight":
		return &PdfLinkPageLocation{Fit: PdfLinkPageFitFitHeight, Left: optional("left")}
	case "Coordinates":
		return &PdfLinkPageLocation{Fit: PdfLinkPageFitAtCoordinates, Left: optional("left"), Top: optional("top"), Zoom: optional("zoom")}
	}
	return PdfLinkPageLocationFitPage()
}

// NameValuePairsCollection is the native name and value list used for HTTP headers, cookies and
// POST fields.
type NameValuePairsCollection struct {
	items []*NameValuePair
}

// NewNameValuePairsCollection creates an empty collection.
func NewNameValuePairsCollection() *NameValuePairsCollection {
	return &NameValuePairsCollection{}
}

// Count returns the number of pairs in the collection.
func (c *NameValuePairsCollection) Count() int { return len(c.items) }

// Add appends a pair and returns it.
func (c *NameValuePairsCollection) Add(name, value string) *NameValuePair {
	pair := NewNameValuePairOf(name, value)
	c.items = append(c.items, pair)
	return pair
}

// GetByIndex returns the pair at the given position.
func (c *NameValuePairsCollection) GetByIndex(index int) *NameValuePair { return c.items[index] }

// GetByName returns the first pair with the given name, ignoring case, or nil.
func (c *NameValuePairsCollection) GetByName(name string) *NameValuePair {
	for _, pair := range c.items {
		if strings.EqualFold(pair.Name, name) {
			return pair
		}
	}
	return nil
}

// Clear removes every pair.
func (c *NameValuePairsCollection) Clear() { c.items = nil }

// Items returns the pairs in order.
func (c *NameValuePairsCollection) Items() []*NameValuePair { return c.items }

// PdfUnicodeRange is a range of Unicode code points, inclusive, for a font embedded with a
// restricted character set.
type PdfUnicodeRange [2]int

// The Unicode ranges of the native PdfUnicodeRanges class.
var (
	PdfUnicodeRangeBasicLatin           = PdfUnicodeRange{0x0020, 0x007F}
	PdfUnicodeRangeLatin1Supplement     = PdfUnicodeRange{0x0080, 0x00FF}
	PdfUnicodeRangeLatinExtendedA       = PdfUnicodeRange{0x0100, 0x017F}
	PdfUnicodeRangeCyrillic             = PdfUnicodeRange{0x0400, 0x04FF}
	PdfUnicodeRangeCjkUnifiedIdeographs = PdfUnicodeRange{0x4E00, 0x9FFF}
	PdfUnicodeRangeHiragana             = PdfUnicodeRange{0x3040, 0x309F}
	PdfUnicodeRangeKatakana             = PdfUnicodeRange{0x30A0, 0x30FF}
	PdfUnicodeRangeHangulSyllables      = PdfUnicodeRange{0xAC00, 0xD7AF}

	PdfUnicodeRangesWesternEuropean   = []PdfUnicodeRange{PdfUnicodeRangeBasicLatin, PdfUnicodeRangeLatin1Supplement, PdfUnicodeRangeLatinExtendedA}
	PdfUnicodeRangesFullLatin         = []PdfUnicodeRange{PdfUnicodeRangeBasicLatin, PdfUnicodeRangeLatin1Supplement, PdfUnicodeRangeLatinExtendedA, {0x0180, 0x024F}, {0x1E00, 0x1EFF}}
	PdfUnicodeRangesChineseSimplified = []PdfUnicodeRange{PdfUnicodeRangeBasicLatin, PdfUnicodeRangeCjkUnifiedIdeographs, {0x3000, 0x303F}, {0xFF00, 0xFFEF}}
)

// PdfBaseFont is a font as the service receives it: a standard PDF font, a font registered on the
// service, a CJK font, or a font file sent with the request. Created through PdfFontManager.
type PdfBaseFont struct {
	// Standard is the name of one of the fourteen standard PDF fonts, when the font is one.
	Standard string
	// Registered is the name or alias of a font registered on the service, when the font is one.
	Registered string
	// Cjk holds the name and the encoding of a standard CJK font, when the font is one.
	Cjk []string
	// FileBytes holds the font file sent with the request, when the font is one.
	FileBytes []byte
	// CollectionIndex is the index of the font in a TrueType collection sent with the request; 0 for
	// a single font.
	CollectionIndex int
	// Subset is true when the font is written to the PDF as a subset.
	Subset bool
	// UnicodeRanges restricts the characters embedded with the font; nil embeds all.
	UnicodeRanges []PdfUnicodeRange
}

// IsSubset reports whether the font is written to the PDF as a subset.
func (f *PdfBaseFont) IsSubset() bool { return f.Subset }

// CreateFont returns a font of this base font, with the given size, style and color;
// PdfColorNone means black.
func (f *PdfBaseFont) CreateFont(size float32, style PdfFontStyle, color PdfColor) *PdfFont {
	return newPdfFont(f, size, style, color)
}

func newPdfFont(baseFont *PdfBaseFont, size float32, style PdfFontStyle, color PdfColor) *PdfFont {
	if color.IsNone() {
		color = PdfColorBlack
	}
	return &PdfFont{BaseFont: baseFont, Size: size, Style: style, Color: color}
}

// PdfFont is a font used to render text in a PDF document.
type PdfFont struct {
	// BaseFont is the font face.
	BaseFont *PdfBaseFont
	// Size is the font size in points.
	Size float32
	// Style is the combination of PdfFontStyle flags.
	Style PdfFontStyle
	// Color is the text color; black unless given.
	Color PdfColor

	metricsMutex sync.Mutex
	ascent       *float32
	descent      *float32
	widths       map[string]float32
}

// Ascent returns the distance in points from the baseline to the top of the tallest glyphs of the
// font at its size.
func (f *PdfFont) Ascent() (float32, error) {
	if err := f.ensureMetrics(); err != nil {
		return 0, err
	}
	return *f.ascent, nil
}

// Descent returns the distance in points from the baseline to the bottom of the lowest glyphs of
// the font at its size.
func (f *PdfFont) Descent() (float32, error) {
	if err := f.ensureMetrics(); err != nil {
		return 0, err
	}
	return *f.descent, nil
}

// GetTextWidth measures the width in points of a single line of text drawn with this font.
func (f *PdfFont) GetTextWidth(text string) (float32, error) {
	return f.GetTextWidthContext(context.Background(), text)
}

// GetTextWidthContext is GetTextWidth with a context.
func (f *PdfFont) GetTextWidthContext(ctx context.Context, text string) (float32, error) {
	f.metricsMutex.Lock()
	cached, ok := f.widths[text]
	f.metricsMutex.Unlock()
	if ok {
		return cached, nil
	}
	if err := f.metrics(ctx, &text); err != nil {
		return 0, err
	}
	f.metricsMutex.Lock()
	defer f.metricsMutex.Unlock()
	return f.widths[text], nil
}

func (f *PdfFont) ensureMetrics() error {
	f.metricsMutex.Lock()
	known := f.ascent != nil
	f.metricsMutex.Unlock()
	if known {
		return nil
	}
	return f.metrics(context.Background(), nil)
}

func (f *PdfFont) metrics(ctx context.Context, text *string) error {
	resources := newResourceBag()
	texts := []string{}
	if text != nil {
		texts = append(texts, *text)
	}
	body := wireMap{{"font", f}, {"texts", texts}, {"resources", resources.Entries()}}
	tree, err := DefaultConnection().postJSON(ctx, "fonts/metrics", body, resources)
	if err != nil {
		return err
	}
	f.metricsMutex.Lock()
	defer f.metricsMutex.Unlock()
	ascent, descent := float32(jsonFloat(tree, "ascent", 0)), float32(jsonFloat(tree, "descent", 0))
	f.ascent, f.descent = &ascent, &descent
	if text != nil {
		if f.widths == nil {
			f.widths = map[string]float32{}
		}
		widths := jsonItems(jsonNode(tree, "textWidths"))
		width := float32(0)
		if len(widths) > 0 {
			if number, ok := widths[0].(float64); ok {
				width = float32(number)
			}
		}
		f.widths[*text] = width
	}
	return nil
}

// Create returns a font with the same base font and the given size, style and color.
func (f *PdfFont) Create(size float32, style PdfFontStyle, color PdfColor) *PdfFont {
	return newPdfFont(f.BaseFont, size, style, color)
}

// CreateWithSize returns a font with the same base font, style and color, in another size.
func (f *PdfFont) CreateWithSize(size float32) *PdfFont {
	return newPdfFont(f.BaseFont, size, f.Style, f.Color)
}

// CreateWithStyle returns a font with the same base font, size and color, in another style.
func (f *PdfFont) CreateWithStyle(style PdfFontStyle) *PdfFont {
	return newPdfFont(f.BaseFont, f.Size, style, f.Color)
}

// CreateWithColor returns a font with the same base font, size and style, in another color.
func (f *PdfFont) CreateWithColor(color PdfColor) *PdfFont {
	return newPdfFont(f.BaseFont, f.Size, f.Style, color)
}

type pdfFontManager struct{}

// PdfFontManager gives access to the font factories, as the native static class does.
var PdfFontManager pdfFontManager

func (pdfFontManager) CreateBaseFont(fontData []byte, collectionIndex int, subset bool, unicodeRanges []PdfUnicodeRange) (*PdfBaseFont, error) {
	if len(fontData) == 0 {
		return nil, errors.New("the font data cannot be empty")
	}
	if collectionIndex < 0 {
		return nil, errors.New("the collection index cannot be negative")
	}
	return &PdfBaseFont{FileBytes: fontData, CollectionIndex: collectionIndex, Subset: subset, UnicodeRanges: unicodeRanges}, nil
}

func (pdfFontManager) CreateBaseFontFromFile(fontPath string, subset bool, unicodeRanges []PdfUnicodeRange) (*PdfBaseFont, error) {
	data, err := os.ReadFile(fontPath)
	if err != nil {
		return nil, err
	}
	return &PdfBaseFont{FileBytes: data, Subset: subset, UnicodeRanges: unicodeRanges}, nil
}

func (pdfFontManager) CreateStandardBaseFont(standardFont PdfStandardFont) *PdfBaseFont {
	return &PdfBaseFont{Standard: string(standardFont), Subset: true}
}

func (pdfFontManager) CreateCjkBaseFont(cjkFontName, cjkEncoding string) *PdfBaseFont {
	return &PdfBaseFont{Cjk: []string{cjkFontName, cjkEncoding}, Subset: true}
}

func (pdfFontManager) GetRegisteredBaseFont(fontNameOrAlias string, subset bool, unicodeRanges []PdfUnicodeRange) *PdfBaseFont {
	return &PdfBaseFont{Registered: fontNameOrAlias, Subset: subset, UnicodeRanges: unicodeRanges}
}

func (m pdfFontManager) CreateFont(fontFile []byte, size float32, style PdfFontStyle, color PdfColor) (*PdfFont, error) {
	base, err := m.CreateBaseFont(fontFile, 0, true, nil)
	if err != nil {
		return nil, err
	}
	return base.CreateFont(size, style, color), nil
}

func (m pdfFontManager) CreateFontFromFile(fontPath string, size float32, style PdfFontStyle, color PdfColor) (*PdfFont, error) {
	base, err := m.CreateBaseFontFromFile(fontPath, true, nil)
	if err != nil {
		return nil, err
	}
	return base.CreateFont(size, style, color), nil
}

func (m pdfFontManager) CreateStandardFont(standardFont PdfStandardFont, size float32, style PdfFontStyle, color PdfColor) *PdfFont {
	return m.CreateStandardBaseFont(standardFont).CreateFont(size, style, color)
}

func (m pdfFontManager) CreateCjkFont(cjkFontName, cjkEncoding string, size float32, style PdfFontStyle, color PdfColor) *PdfFont {
	return m.CreateCjkBaseFont(cjkFontName, cjkEncoding).CreateFont(size, style, color)
}

func (m pdfFontManager) CreateRegisteredFont(fontNameOrAlias string, size float32, style PdfFontStyle, color PdfColor, subset bool, unicodeRanges []PdfUnicodeRange) *PdfFont {
	return m.GetRegisteredBaseFont(fontNameOrAlias, subset, unicodeRanges).CreateFont(size, style, color)
}

func (m pdfFontManager) GetRegisteredFonts(connection *ServiceConnection) ([]string, error) {
	return m.fonts(connection, "fonts")
}

func (m pdfFontManager) GetRegisteredFamilies(connection *ServiceConnection) ([]string, error) {
	return m.fonts(connection, "families")
}

func (m pdfFontManager) IsFontRegistered(fontNameOrAlias string, connection *ServiceConnection) (bool, error) {
	fonts, err := m.GetRegisteredFonts(connection)
	if err != nil {
		return false, err
	}
	for _, name := range fonts {
		if strings.EqualFold(name, fontNameOrAlias) {
			return true, nil
		}
	}
	return false, nil
}

func (pdfFontManager) fonts(connection *ServiceConnection, key string) ([]string, error) {
	tree, err := resolveConnection(connection).getJSON(context.Background(), "fonts")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, item := range jsonItems(jsonNode(tree, key)) {
		if name, ok := item.(string); ok {
			names = append(names, name)
		}
	}
	return names, nil
}

func readFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func download(address string) ([]byte, error) {
	response, err := http.Get(address)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode >= 400 {
		return nil, fmt.Errorf("downloading %s answered %s", address, response.Status)
	}
	return io.ReadAll(response.Body)
}

func downloadName(address string) string {
	parsed, err := url.Parse(address)
	if err != nil {
		return "attachment"
	}
	name := path.Base(parsed.Path)
	if name == "" || name == "." || name == "/" {
		return "attachment"
	}
	return name
}

// ElectronicInvoice is a Factur-X / ZUGFeRD electronic invoice (or credit note, corrected
// invoice and the other invoice types) or an Order-X electronic order: the XML in the UN/CEFACT
// Cross Industry syntax that is embedded in a PDF/A-3 document together with the identification
// metadata the receiving software looks for.
//
// Create an instance with NewElectronicInvoiceFromXml, NewElectronicInvoiceFromXmlString or
// NewElectronicInvoiceFromFile, then pass it to AddElectronicInvoice on the HTML to PDF document
// options, on the PDF document or on the PDF editor. The profile, the document number and the
// document type are read from the XML by the service, on the first read of one of them. For an
// invoice that is also an accessible PDF/UA-1 document, generate it with PdfStandardPdfUa1PdfA3a.
type ElectronicInvoice struct {
	// Xml is the invoice or order XML.
	Xml []byte
	// Connection is the connection that reads the invoice data; nil means the package default.
	Connection *ServiceConnection
	// Relationship is the relationship between the embedded XML and the visible document, written
	// as AFRelationship. The default is Alternative: the XML and the page carry the same document.
	// Source and Data can also be used. For the MINIMUM and BASIC WL profiles the relationship
	// written is always Data, as the standard requires.
	Relationship PdfAttachmentRelationship
	description  *string
	info         any
}

// NewElectronicInvoiceFromXml creates an electronic invoice or order from its XML bytes.
func NewElectronicInvoiceFromXml(invoiceXml []byte) (*ElectronicInvoice, error) {
	if len(invoiceXml) == 0 {
		return nil, errors.New("the invoice XML is required")
	}
	return &ElectronicInvoice{Xml: invoiceXml, Relationship: PdfAttachmentRelationshipAlternative}, nil
}

// NewElectronicInvoiceFromXmlString creates an electronic invoice or order from its XML text.
func NewElectronicInvoiceFromXmlString(invoiceXml string) (*ElectronicInvoice, error) {
	return NewElectronicInvoiceFromXml([]byte(invoiceXml))
}

// NewElectronicInvoiceFromFile creates an electronic invoice or order from an XML file.
func NewElectronicInvoiceFromFile(filePath string) (*ElectronicInvoice, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	return NewElectronicInvoiceFromXml(data)
}

func (e *ElectronicInvoice) writeWire(w *jsonWriter) {
	w.buf.WriteString(`{"xml":`)
	w.writeBytes(e.Xml)
	if e.description != nil {
		w.buf.WriteString(`,"description":`)
		w.writeString(*e.description)
	}
	if e.Relationship != PdfAttachmentRelationshipAlternative {
		w.buf.WriteString(`,"relationship":`)
		w.writeString(string(e.Relationship))
	}
	w.buf.WriteByte('}')
}

func (e *ElectronicInvoice) infoTree() (any, error) {
	if e.info == nil {
		tree, err := resolveConnection(e.Connection).postJSON(context.Background(), "einvoice/info", wireMap{{"xml", e.Xml}}, nil)
		if err != nil {
			return nil, err
		}
		e.info = tree
	}
	return e.info, nil
}

func (e *ElectronicInvoice) value(key string, fallback string) (string, error) {
	tree, err := e.infoTree()
	if err != nil {
		return "", err
	}
	return jsonText(tree, key, fallback), nil
}

// Profile returns the profile of the document, read from the guideline identifier in the XML.
func (e *ElectronicInvoice) Profile() (ElectronicInvoiceProfile, error) {
	value, err := e.value("profile", "")
	return ElectronicInvoiceProfile(value), err
}

// DocumentType returns the type of the document, read from its document type code: an invoice,
// a credit note, a corrected invoice, an order and the other types of ElectronicDocumentType.
func (e *ElectronicInvoice) DocumentType() (ElectronicDocumentType, error) {
	value, err := e.value("documentType", "")
	return ElectronicDocumentType(value), err
}

// InvoiceNumber returns the invoice number, or the order number for an Order-X document, or an
// empty string when the XML does not contain one.
func (e *ElectronicInvoice) InvoiceNumber() (string, error) {
	return e.value("invoiceNumber", "")
}

// DocumentTypeCode returns the document type code of the document (UNTDID 1001), for example
// 380 for a commercial invoice, 381 for a credit note or 220 for an order, or an empty string
// when the XML does not contain one.
func (e *ElectronicInvoice) DocumentTypeCode() (string, error) {
	return e.value("documentTypeCode", "")
}

// IsOrder reports true for an Order-X order, order change or order response, false for a
// Factur-X / ZUGFeRD invoice.
func (e *ElectronicInvoice) IsOrder() (bool, error) {
	tree, err := e.infoTree()
	if err != nil {
		return false, err
	}
	return jsonBool(tree, "isOrder", false), nil
}

// FileName returns the name of the embedded XML file prescribed by the standard: factur-x.xml,
// xrechnung.xml for the XRECHNUNG profile, or order-x.xml for an Order-X document.
func (e *ElectronicInvoice) FileName() (string, error) {
	return e.value("fileName", "")
}

// Description returns the description shown next to the file name in the Attachments panel of
// PDF viewers: the value set with SetDescription, or the default, which names the standard and
// the type of the document, followed by its number, for example "Factur-X/ZUGFeRD credit note
// GS-2026-0007".
func (e *ElectronicInvoice) Description() (string, error) {
	if e.description != nil {
		return *e.description, nil
	}
	return e.value("description", "")
}

// SetDescription sets the description shown next to the file name in the Attachments panel.
func (e *ElectronicInvoice) SetDescription(description string) {
	e.description = &description
}

// PdfMergeInfo tells what a merge produced: the total pages and the pages of each source.
type PdfMergeInfo struct {
	// TotalPagesProduced is the number of pages of the merged document.
	TotalPagesProduced int
	// PagesPerDocument holds the number of pages each source contributed, in order.
	PagesPerDocument []int
}

// PdfTextPageRenderInfo tells where a text element was drawn on one page, with the text drawn there.
type PdfTextPageRenderInfo struct {
	// RenderedRectangle is the area the text occupies on that page.
	RenderedRectangle *PdfRenderedRectangle
	// RenderedText is the part of the text drawn on that page, when the service reports it.
	RenderedText string
}

type lazyRenderInfo struct {
	resolve func() error
}

func (l *lazyRenderInfo) ensure() error {
	resolve := l.resolve
	l.resolve = nil
	if resolve == nil {
		return nil
	}
	if err := resolve(); err != nil {
		if l.resolve == nil {
			l.resolve = resolve
		}
		return err
	}
	return nil
}

// PdfTextRenderInfo is the position and size of the content added by AddText.
type PdfTextRenderInfo struct {
	lazyRenderInfo
	pages      []*PdfTextPageRenderInfo
	rectangles []*PdfRenderedRectangle
}

// Pages returns one entry per page a portion of the text was drawn on.
func (i *PdfTextRenderInfo) Pages() ([]*PdfTextPageRenderInfo, error) {
	if err := i.ensure(); err != nil {
		return nil, err
	}
	return i.pages, nil
}

// RenderedRectangles returns the per-page rectangles, parallel with Pages.
func (i *PdfTextRenderInfo) RenderedRectangles() ([]*PdfRenderedRectangle, error) {
	if err := i.ensure(); err != nil {
		return nil, err
	}
	return i.rectangles, nil
}

// LastPageRectangle returns the last rectangle, or nil when the text was not rendered.
func (i *PdfTextRenderInfo) LastPageRectangle() (*PdfRenderedRectangle, error) {
	rectangles, err := i.RenderedRectangles()
	if err != nil || len(rectangles) == 0 {
		return nil, err
	}
	return rectangles[len(rectangles)-1], nil
}

// LastPage returns the last page entry, or nil when the text was not rendered.
func (i *PdfTextRenderInfo) LastPage() (*PdfTextPageRenderInfo, error) {
	pages, err := i.Pages()
	if err != nil || len(pages) == 0 {
		return nil, err
	}
	return pages[len(pages)-1], nil
}

func (i *PdfTextRenderInfo) set(rectangles []*PdfRenderedRectangle, pages []*PdfTextPageRenderInfo) {
	i.resolve = nil
	i.rectangles = rectangles
	i.pages = pages
}

// PdfImageRenderInfo is the position and size of the content added by AddImage or AddHtmlImage.
type PdfImageRenderInfo struct {
	lazyRenderInfo
	page          int
	lastPage      int
	boundingBox   PdfRectangleF
	quadPoints    *PdfQuadF
	visibleBounds *PdfRectangleF
	pageWidth     float32
	pageHeight    float32
	rectangles    []*PdfRenderedRectangle
}

// RenderedRectangles returns the areas where the image was rendered, one per page, in order. An
// image that continues on the next pages produces one entry for each page.
func (i *PdfImageRenderInfo) RenderedRectangles() ([]*PdfRenderedRectangle, error) {
	if err := i.ensure(); err != nil {
		return nil, err
	}
	return i.rectangles, nil
}

// LastPageRectangle returns the last entry of RenderedRectangles, or nil when the image was not rendered.
func (i *PdfImageRenderInfo) LastPageRectangle() (*PdfRenderedRectangle, error) {
	rectangles, err := i.RenderedRectangles()
	if err != nil || len(rectangles) == 0 {
		return nil, err
	}
	return rectangles[len(rectangles)-1], nil
}

// LastPage returns the 1-based number of the last page on which the image was rendered.
func (i *PdfImageRenderInfo) LastPage() (int, error) {
	if err := i.ensure(); err != nil {
		return 0, err
	}
	return i.lastPage, nil
}

// Page returns the 1-based page the image was drawn on.
func (i *PdfImageRenderInfo) Page() (int, error) {
	if err := i.ensure(); err != nil {
		return 0, err
	}
	return i.page, nil
}

// BoundingBox returns the axis-aligned bounds of the drawn image, in points from the top-left.
func (i *PdfImageRenderInfo) BoundingBox() (PdfRectangleF, error) {
	if err := i.ensure(); err != nil {
		return PdfRectangleF{}, err
	}
	return i.boundingBox, nil
}

// QuadPoints returns the four corners of the drawn image after rotation, or nil when unknown.
func (i *PdfImageRenderInfo) QuadPoints() (*PdfQuadF, error) {
	if err := i.ensure(); err != nil {
		return nil, err
	}
	return i.quadPoints, nil
}

// VisibleBounds returns the part of the bounds that falls inside the page, or nil when the image
// is fully outside the page.
func (i *PdfImageRenderInfo) VisibleBounds() (*PdfRectangleF, error) {
	if err := i.ensure(); err != nil {
		return nil, err
	}
	return i.visibleBounds, nil
}

// PageWidth returns the width of the page the image was drawn on, in points.
func (i *PdfImageRenderInfo) PageWidth() (float32, error) {
	if err := i.ensure(); err != nil {
		return 0, err
	}
	return i.pageWidth, nil
}

// PageHeight returns the height of the page the image was drawn on, in points.
func (i *PdfImageRenderInfo) PageHeight() (float32, error) {
	if err := i.ensure(); err != nil {
		return 0, err
	}
	return i.pageHeight, nil
}

// PdfElementRenderInfo is the position and size of an added shape (rectangle, line, path and
// the rest).
type PdfElementRenderInfo struct {
	lazyRenderInfo
	rectangles []*PdfRenderedRectangle
}

// RenderedRectangles returns the areas where the element was drawn, in order.
func (i *PdfElementRenderInfo) RenderedRectangles() ([]*PdfRenderedRectangle, error) {
	if err := i.ensure(); err != nil {
		return nil, err
	}
	return i.rectangles, nil
}

// LastPageRectangle returns the last area, or nil when the element was not drawn.
func (i *PdfElementRenderInfo) LastPageRectangle() (*PdfRenderedRectangle, error) {
	rectangles, err := i.RenderedRectangles()
	if err != nil || len(rectangles) == 0 {
		return nil, err
	}
	return rectangles[len(rectangles)-1], nil
}

func (i *PdfElementRenderInfo) set(rectangles []*PdfRenderedRectangle) {
	i.resolve = nil
	i.rectangles = rectangles
}

// PdfContentRenderInfo is the pages and areas where a content element (HTML, Word, Excel, RTF or
// Markdown) was rendered in a PDF document.
type PdfContentRenderInfo struct {
	lazyRenderInfo
	first, last, count int
	rectangles         []*PdfRenderedRectangle
}

// NewPdfContentRenderInfo creates a render info with the pages and areas of the rendered content.
func NewPdfContentRenderInfo(firstPageNumber, lastPageNumber int, renderedRectangles []*PdfRenderedRectangle) *PdfContentRenderInfo {
	info := &PdfContentRenderInfo{first: firstPageNumber, last: lastPageNumber, rectangles: renderedRectangles}
	if lastPageNumber >= firstPageNumber && firstPageNumber > 0 {
		info.count = lastPageNumber - firstPageNumber + 1
	}
	return info
}

// FirstPageNumber returns the 1-based number of the first page on which the content was rendered.
func (i *PdfContentRenderInfo) FirstPageNumber() (int, error) {
	if err := i.ensure(); err != nil {
		return 0, err
	}
	return i.first, nil
}

// LastPageNumber returns the 1-based number of the last page on which the content was rendered.
func (i *PdfContentRenderInfo) LastPageNumber() (int, error) {
	if err := i.ensure(); err != nil {
		return 0, err
	}
	return i.last, nil
}

// PagesCount returns the number of pages on which the content was rendered.
func (i *PdfContentRenderInfo) PagesCount() (int, error) {
	if err := i.ensure(); err != nil {
		return 0, err
	}
	return i.count, nil
}

// RenderedRectangles returns the areas where the content was rendered, one per page, in order.
func (i *PdfContentRenderInfo) RenderedRectangles() ([]*PdfRenderedRectangle, error) {
	if err := i.ensure(); err != nil {
		return nil, err
	}
	return i.rectangles, nil
}

// LastPageRectangle returns the last entry of RenderedRectangles, or nil when the content was not rendered.
func (i *PdfContentRenderInfo) LastPageRectangle() (*PdfRenderedRectangle, error) {
	rectangles, err := i.RenderedRectangles()
	if err != nil || len(rectangles) == 0 {
		return nil, err
	}
	return rectangles[len(rectangles)-1], nil
}

func (i *PdfContentRenderInfo) set(first, last, count int, rectangles []*PdfRenderedRectangle) {
	i.resolve = nil
	i.first, i.last, i.count, i.rectangles = first, last, count, rectangles
}

// PdfHtmlRenderInfo is the pages and areas where an HTML element was rendered in a PDF document,
// and the positions of the HTML elements selected by its HtmlElementsInfoSelector.
type PdfHtmlRenderInfo struct {
	PdfContentRenderInfo
	elements HtmlElementInfoCollection
}

// HtmlElementsInfo returns the positions of the HTML elements selected by the
// HtmlElementsInfoSelector of the HTML element.
func (i *PdfHtmlRenderInfo) HtmlElementsInfo() (*HtmlElementInfoCollection, error) {
	if err := i.ensure(); err != nil {
		return nil, err
	}
	return &i.elements, nil
}

// HtmlElementInfoCollection holds the HTML elements a conversion reported for HtmlElementsInfoSelector.
type HtmlElementInfoCollection struct {
	elements []*HtmlElementInfo
}

// Elements returns every collected element.
func (c *HtmlElementInfoCollection) Elements() []*HtmlElementInfo { return c.elements }

// Len returns the number of collected elements.
func (c *HtmlElementInfoCollection) Len() int { return len(c.elements) }

// Reset replaces the collection with the elements of the last conversion.
func (c *HtmlElementInfoCollection) Reset(elements []*HtmlElementInfo) { c.elements = elements }

// Add adds an HTML element to the collection.
func (c *HtmlElementInfoCollection) Add(element *HtmlElementInfo) {
	c.elements = append(c.elements, element)
}

// FindById returns every element with this id.
func (c *HtmlElementInfoCollection) FindById(id string) []*HtmlElementInfo {
	var found []*HtmlElementInfo
	for _, element := range c.elements {
		if element.Id == id {
			found = append(found, element)
		}
	}
	return found
}

// FindByClass returns every element carrying this CSS class.
func (c *HtmlElementInfoCollection) FindByClass(className string) []*HtmlElementInfo {
	var found []*HtmlElementInfo
	for _, element := range c.elements {
		for _, name := range strings.Split(element.CssClass, " ") {
			if name == className {
				found = append(found, element)
				break
			}
		}
	}
	return found
}

// FindByTagName returns every element with this tag name, ignoring case.
func (c *HtmlElementInfoCollection) FindByTagName(tagName string) []*HtmlElementInfo {
	var found []*HtmlElementInfo
	for _, element := range c.elements {
		if strings.EqualFold(element.TagName, tagName) {
			found = append(found, element)
		}
	}
	return found
}

func init() {
	registerDefaults(func() any { return &PdfMargins{} })
	registerDefaults(func() any { return &PdfPadding{} })
	registerDefaults(func() any { return &PdfRectangleF{} })
	registerDefaults(func() any { return &PdfRectangle{} })
}
