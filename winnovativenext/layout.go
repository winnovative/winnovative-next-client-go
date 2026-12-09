package winnovativenext

import (
	"errors"
	"math"
)

var (
	fixedPageProperties = []string{"PdfPageSize", "PdfPageOrientation", "AutoResizePdfPageWidth", "AutoResizePdfPageHeight"}
	marginProperties    = []string{"LeftMargin", "RightMargin", "TopMargin", "BottomMargin"}
)

func (c *HtmlToPdfConverter) isForced(field string) bool {
	return c.forced[field]
}

// LayoutMethod returns the layout method in use: the last layout method called, or Manual after
// SetHtmlViewerZoom or SetHtmlViewerWidth was called. A new converter uses FitBrowserWindowToPage.
func (c *HtmlToPdfConverter) LayoutMethod() PageLayoutMethod {
	return c.layoutMethod
}

// HtmlViewerWidth returns the width of the browser window in pixels: the value set or, after a
// conversion whose layout computed it, the computed value, unless the layout is Manual.
func (c *HtmlToPdfConverter) HtmlViewerWidth() int {
	if c.layoutMethod != PageLayoutMethodManual && c.computedViewerWidth != nil {
		return *c.computedViewerWidth
	}
	return c.htmlViewerWidth
}

// SetHtmlViewerWidth sets the width of the browser window in pixels. The HTML is loaded and laid
// out in this window, then printed to the PDF page. Setting a value ends the automatic layout of
// the layout methods: the layout switches to Manual and the value is used as it is, until a
// layout method is called again. The default value is 1024.
func (c *HtmlToPdfConverter) SetHtmlViewerWidth(width int) {
	c.htmlViewerWidth = width
	c.onLayoutValueSet()
}

// HtmlViewerZoom returns the zoom percentage: the value set or, after a conversion whose layout
// computed it, the computed value, unless the layout is Manual.
func (c *HtmlToPdfConverter) HtmlViewerZoom() float64 {
	if c.layoutMethod != PageLayoutMethodManual && c.computedZoom != nil {
		return *c.computedZoom
	}
	return c.htmlViewerZoom
}

// SetHtmlViewerZoom sets the zoom percentage, from 10 to 200, decimals allowed, like the zoom of
// a browser when it prints: a lower zoom fits more content on a page, at a smaller size. Setting
// a value ends the automatic layout of the layout methods: the layout switches to Manual and the
// value is used as it is, until a layout method is called again. The default value is 100.
func (c *HtmlToPdfConverter) SetHtmlViewerZoom(zoom float64) {
	c.htmlViewerZoom = zoom
	c.onLayoutValueSet()
}

func (c *HtmlToPdfConverter) setComputedLayout(viewerWidth *int, zoom *float64) {
	c.computedViewerWidth = viewerWidth
	c.computedZoom = zoom
}

func (c *HtmlToPdfConverter) onLayoutValueSet() {
	c.setLayout(PageLayoutMethodManual,
		[]string{"LayoutMethod", "HtmlViewerWidth", "HtmlViewerZoom"},
		[]string{"AutoResizePdfPageWidth"})
}

func (c *HtmlToPdfConverter) setLayout(method PageLayoutMethod, converterProperties []string, documentProperties []string) {
	c.layoutMethod = method
	c.setComputedLayout(nil, nil)
	c.forced = map[string]bool{}
	for _, name := range converterProperties {
		c.forced[name] = true
	}
	c.PdfDocumentOptions.forced = map[string]bool{}
	for _, name := range documentProperties {
		c.PdfDocumentOptions.forced[name] = true
	}
}

func (c *HtmlToPdfConverter) setFixedPage(pageSize PdfPageSize, orientation PdfPageOrientation) error {
	if pageSize.IsZero() {
		return errors.New("a page size is required")
	}
	if orientation == "" {
		orientation = PdfPageOrientationPortrait
	}
	options := c.PdfDocumentOptions
	options.AutoResizePdfPageWidth = false
	options.AutoResizePdfPageHeight = false
	options.PdfPageSize = pageSize
	options.PdfPageOrientation = orientation
	return nil
}

func checkZoom(zoom float64) error {
	if zoom < 10 || zoom > 200 {
		return errors.New("the zoom must be between 10 and 200")
	}
	return nil
}

func join(groups ...[]string) []string {
	var all []string
	for _, group := range groups {
		all = append(all, group...)
	}
	return all
}

// PageWidthFromBrowserWindow makes the page width follow the browser window width and renders
// the HTML without scaling, one CSS pixel being 0.75 points. Margins set after the call are added
// to the page width, and the page size and the orientation give the page height.
//
// windowWidth is the browser window width in pixels (1024 by default in the native library);
// singlePage renders the whole HTML on one page, as tall as the content; zoom is the zoom in
// percent, 10 to 200: the layout of the window drawn at this size, on a page that grows with it,
// 100 drawing one CSS pixel as 0.75 points.
func (c *HtmlToPdfConverter) PageWidthFromBrowserWindow(windowWidth int, singlePage bool, zoom float64) error {
	if windowWidth <= 0 {
		return errors.New("the window width must be positive")
	}
	if err := checkZoom(zoom); err != nil {
		return err
	}
	options := c.PdfDocumentOptions
	options.AutoResizePdfPageWidth = true
	options.AutoResizePdfPageHeight = singlePage
	c.htmlViewerWidth = windowWidth
	c.htmlViewerZoom = zoom
	c.setLayout(PageLayoutMethodPageWidthFromBrowserWindow,
		[]string{"LayoutMethod", "HtmlViewerWidth", "HtmlViewerZoom"},
		[]string{"AutoResizePdfPageWidth", "AutoResizePdfPageHeight"})
	return nil
}

// FitBrowserWindowToPage renders the HTML in a browser window of the given width and scales the
// result to fit the page width, reducing it on a page narrower than the window and enlarging it
// on a wider one. The scale is computed by the service when the PDF is generated, from the page
// size, the orientation and the margins. This is the layout of a new converter, with an A4 page
// in portrait orientation and a 1024 pixel browser window.
//
// orientation is portrait when empty; windowWidth is the browser window width in pixels, 1024
// for the desktop layout of a page, 412 for its phone layout; singlePage produces one page as
// tall as the content instead of pages of the given size.
func (c *HtmlToPdfConverter) FitBrowserWindowToPage(pageSize PdfPageSize, orientation PdfPageOrientation, windowWidth int, singlePage bool) error {
	if windowWidth <= 0 {
		return errors.New("the window width must be positive")
	}
	if err := c.setFixedPage(pageSize, orientation); err != nil {
		return err
	}
	c.htmlViewerWidth = windowWidth
	c.PdfDocumentOptions.AutoResizePdfPageHeight = singlePage
	c.setLayout(PageLayoutMethodFitBrowserWindowToPage,
		[]string{"LayoutMethod", "HtmlViewerWidth"},
		fixedPageProperties)
	return nil
}

// LayoutAtPageWidth renders the HTML at the width of the page, without scaling, with the screen
// media type unless another media type is given. For HTML templates designed for a paper size,
// like invoices and reports.
//
// orientation is portrait when empty; preferCssPageSize lets a @page size rule in the HTML set
// the page size; mediaType is the CSS media type, "screen" or "print" ("screen" when empty); zoom
// is the zoom in percent, 10 to 200, at which the HTML is drawn: the window holds the width of
// the page at that zoom, so 100 draws one CSS pixel as 0.75 points and 80 fits more content on
// the page; singlePage produces one page as tall as the content.
func (c *HtmlToPdfConverter) LayoutAtPageWidth(pageSize PdfPageSize, orientation PdfPageOrientation, preferCssPageSize bool, mediaType string, zoom float64, singlePage bool) error {
	if err := checkZoom(zoom); err != nil {
		return err
	}
	if err := c.setFixedPage(pageSize, orientation); err != nil {
		return err
	}
	if mediaType == "" {
		mediaType = "screen"
	}
	options := c.PdfDocumentOptions
	options.PreferCssPageSize = preferCssPageSize
	c.MediaType = mediaType
	c.htmlViewerZoom = zoom
	options.AutoResizePdfPageHeight = singlePage
	c.setLayout(PageLayoutMethodLayoutAtPageWidth,
		[]string{"LayoutMethod", "MediaType", "HtmlViewerZoom"},
		join(fixedPageProperties, []string{"PreferCssPageSize"}))
	return nil
}

// PrintLikeChrome renders the HTML the way the Chrome browser prints it to PDF: print media
// type, margins of 1 cm on each side and no background colors or images. The margins,
// PrintBackgrounds and the other options can be changed after the call.
//
// orientation is portrait when empty; zoom is the zoom in percent, 10 to 200, the Scale option
// of the Chrome print dialog; singlePage produces one page as tall as the content.
func (c *HtmlToPdfConverter) PrintLikeChrome(pageSize PdfPageSize, orientation PdfPageOrientation, zoom float64, singlePage bool) error {
	const chromeMarginPt = 28
	options := c.PdfDocumentOptions
	options.LeftMargin = chromeMarginPt
	options.RightMargin = chromeMarginPt
	options.TopMargin = chromeMarginPt
	options.BottomMargin = chromeMarginPt
	options.PrintBackgrounds = false
	if err := c.LayoutAtPageWidth(pageSize, orientation, false, "print", zoom, singlePage); err != nil {
		return err
	}
	c.setLayout(PageLayoutMethodPrintLikeChrome,
		[]string{"LayoutMethod", "MediaType", "HtmlViewerZoom"},
		join(fixedPageProperties, marginProperties, []string{"PreferCssPageSize", "PrintBackgrounds"}))
	return nil
}

// SinglePageOfWidth renders the HTML on a single page of the given width, as tall as the
// content. For receipts and tickets: 80 mm paper is 227 points, 58 mm paper is 164 points. The
// page has exactly the given width; margins set after the call narrow the content, as on any
// fixed page.
//
// widthPt is the page width in points (227 by default in the native library) and marginPt the
// margin on each side in points (14 by default).
func (c *HtmlToPdfConverter) SinglePageOfWidth(widthPt int, marginPt int) error {
	if widthPt <= 0 || marginPt < 0 || marginPt*2 >= widthPt {
		return errors.New("the width must be positive and wider than the two margins")
	}
	contentWidthPx := float64(widthPt-2*marginPt) * 96.0 / 72.0
	options := c.PdfDocumentOptions
	options.LeftMargin = marginPt
	options.RightMargin = marginPt
	options.TopMargin = marginPt
	options.BottomMargin = marginPt
	options.PdfPageSize = NewPdfPageSize(widthPt, widthPt)
	options.AutoResizePdfPageWidth = false
	options.AutoResizePdfPageHeight = true
	c.htmlViewerWidth = int(math.Floor(contentWidthPx))
	c.HtmlViewerHeight = 1
	c.htmlViewerZoom = 100
	c.setLayout(PageLayoutMethodSinglePageOfWidth,
		[]string{"LayoutMethod", "HtmlViewerWidth", "HtmlViewerHeight", "HtmlViewerZoom"},
		join(marginProperties, []string{"PdfPageSize", "AutoResizePdfPageWidth", "AutoResizePdfPageHeight"}))
	return nil
}
