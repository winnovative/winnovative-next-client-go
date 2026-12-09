package winnovativenext

import (
	"os"
	"time"
)

// HtmlToPdfConverter: This class is the main class of the HTML to PDF Converter which offers the
// necessary methods to create a PDF document from a web page at given URL or from a HTML string.
// The generated PDF document can be saved into a memory buffer or into a file. A new converter uses
// the layout set by FitBrowserWindowToPage: A4 pages in portrait orientation, with the HTML laid
// out as in a 1024 pixel browser window and scaled to the page width. The other layout methods
// change it. The HTML to PDF conversion features require installing the corresponding core runtime
// in addition to the core library. It is recommended to use at least the HTML to PDF Converter
// NuGet package (or a meta-package depending on it) which provides the correct dependencies for all
// the HTML conversion features in the core library.
type HtmlToPdfConverter struct {
	// This property controls if the HTML viewer will be automatically resized to the HTML content
	// height. The auto resized height is limited by the MaxHtmlViewerHeight property. This is useful
	// to render web pages which load only the content which is visible in browser viewport. By default
	// this property is false.
	AutoResizeHtmlViewerHeight bool `wire:"autoResizeHtmlViewerHeight"`
	// This property controls if the ConversionDelay is also applied during the initial loading when
	// the HTML content size is determined. This property has effect only if the
	// AutoResizeHtmlViewerHeight flag is on. By default this property is false for faster conversion.
	UseDelayForViewerResize bool `wire:"useDelayForViewerResize"`
	// A flag indicating whether the browser window grows to the width of the HTML content when the
	// content is wider than the window, so that the whole content fits the page instead of being
	// scaled down or cut by the browser. The default value is true.
	AutoResizeHtmlViewerWidth bool `wire:"autoResizeHtmlViewerWidth"`
	// A flag indicating whether the lazy images are loaded during the HTML to PDF conversion. By
	// default, this property is set to true. For optimal performance, you can set this property to
	// false.
	LoadLazyImages bool `wire:"loadLazyImages"`
	// The lazy image loading mode used by the HTML to PDF converter. This flag has effect only if
	// LoadLazyImages is also true. The default mode is Browser.
	LazyImagesLoadMode LazyImagesLoadMode `wire:"lazyImagesLoadMode"`
	// A flag indicating if JavaScript execution is enabled in HTML to PDF converter. The default is
	// true.
	JavaScriptEnabled bool `wire:"javaScriptEnabled"`
	// Enables site isolation, which renders the frames of a page that come from different sites in
	// separate processes. The default value is false.
	EnableSiteIsolation bool `wire:"enableSiteIsolation"`
	// Disables web security features such as CORS and same-origin policy. The default value is false.
	DisableWebSecurity bool `wire:"disableWebSecurity"`
	// Allows loading insecure HTTP content in secure HTTPS pages. The default value is false.
	AllowInsecureContent bool `wire:"allowInsecureContent"`
	// Ignores certificate validation errors such as expired, self-signed or invalid certificates. The
	// default value is false.
	IgnoreCertificateErrors bool `wire:"ignoreCertificateErrors"`
	// The conversion triggering mode used by the HTML to PDF converter. The default value is Auto.
	TriggeringMode TriggeringMode `wire:"triggeringMode"`
	// An additional time in seconds to wait for asynchronous items to be completely loaded or for a
	// web page redirect to finish before starting the rendering in HTML to PDF converter. It is used
	// when the conversion triggering mode is Auto. Default value is 0.
	ConversionDelay int `wire:"conversionDelay"`
	// A JavaScript code to execute immediately after the page was loaded. It can be used to
	// automatically click buttons or for other operations before conversion. By default this property
	// is null.
	ScriptToExecuteAfterLoad string `wire:"scriptToExecuteAfterLoad"`
	// A flag indicating if the HTML to PDF converter should wait for the script specified by
	// ScriptToExecuteAfterLoad to finish execution before continuing conversion. By default, this flag
	// is set to false and the HTML to PDF conversion continues immediately after the script is
	// injected.
	WaitForAfterLoadScript bool `wire:"waitForAfterLoadScript"`
	// Gets or sets the CSS selector of an element to wait for before starting the conversion. The
	// conversion starts when the HTML document contains an element matching the selector and ends with
	// a navigation timeout error if no such element appears. By default this property is null.
	WaitForSelector string `wire:"waitForSelector"`
	// Gets or sets the maximum number of JavaScript-initiated redirects to follow in the main frame
	// after the initial page load and before starting PDF rendering. Set this value to 0 to disable
	// following JavaScript redirects. The default value is 10.
	MaxJsRedirects  int `wire:"maxJsRedirects"`
	htmlViewerWidth int `wire:"htmlViewerWidth"`
	// Gets or sets the initial HTML viewer height, in pixels. The default value is 2048 pixels. A page
	// as tall as the content does not depend on this value.
	HtmlViewerHeight int `wire:"htmlViewerHeight"`
	// Gets or sets the maximum HTML viewer height in pixels. Value 0 means unlimited. The default
	// value is 32000 pixels.
	MaxHtmlViewerHeight int              `wire:"maxHtmlViewerHeight"`
	htmlViewerZoom      float64          `wire:"htmlViewerZoom"`
	layoutMethod        PageLayoutMethod `wire:"layoutMethod"`
	// The HTML to PDF converter navigation timeout in seconds. Default value is 120.
	NavigationTimeout int `wire:"navigationTimeout"`
	// This property can be set with a username and password to authenticate with the web server before
	// accessing the HTML page.
	AuthenticationOptions *AuthenticationOptions `wire:"authenticationOptions"`
	// The network proxy used to load the HTML page and its resources. By default no proxy is set and
	// the network settings of the system are used.
	ProxyOptions *ProxyOptions `wire:"proxyOptions"`
	// Gets a collection of custom HTTP headers to be sent by the HTML to PDF converter to the web
	// server when the web page is requested from a URL. A custom HTTP header is defined by a name and
	// a value pair that can be added to the collection using the Add method of the HttpRequestHeaders
	// property. A valid HTTP header name and a printable ASCII value must be provided. The custom HTTP
	// headers can be used to define cookies, authentication options, URL referrer or any other HTTP
	// header to be sent to the web browser. The preferred method to send cookies is to use the
	// HttpRequestCookies property.
	HttpRequestHeaders *NameValuePairsCollection `wire:"httpRequestHeaders"`
	// This property can be set to true to instruct the HTML to PDF converter to send the custom
	// headers defined by the HttpRequestHeaders property whenever an external resource (e.g., images,
	// CSS, etc.) referenced by the web page is requested. The default value of this property is false.
	PersistentHttpRequestHeaders bool `wire:"persistentHttpRequestHeaders"`
	// Gets a collection of custom HTTP cookies to be sent by the HTML to PDF converter to the web
	// server when the web page to convert and the resources (image, css, etc) referenced by the web
	// page are requested. A cookie is defined by a name and a value pair that can be added to the
	// collection using the Add method of the HttpRequestCookies property. A valid cookie name and a
	// RFC 6265-encoded value must be provided.
	HttpRequestCookies *NameValuePairsCollection `wire:"httpRequestCookies"`
	// Returns the collection of HTTP POST fields to be used when accessing a web page in HTML to PDF
	// converter. Each entry contains a parameter name and value. By default the converter
	// form-urlencodes the names and values when building the POST body; see EncodeHttpPostFields if
	// the values are already encoded. If there are elements in collection then the converter will make
	// a POST request to the web page URL with the fields from this collection, otherwise it will make
	// a GET request.
	HttpPostFields *NameValuePairsCollection `wire:"httpPostFields"`
	// When true (default), the converter applies application/x-www-form-urlencoded encoding to the
	// names and values in the HttpPostFields collection when building the POST request body: spaces
	// are encoded as '+' and reserved characters are percent-encoded. Set to false only if the names
	// and values are already form-urlencoded by the caller.
	EncodeHttpPostFields bool `wire:"encodeHttpPostFields"`
	// A list of hosts the converter is not allowed to access when loading the page and its resources.
	// An entry also blocks the subdomains of the host. Hosts are compared by name, so blocking an IP
	// address does not block the host names that resolve to it.
	BlockedHosts []string `wire:"blockedHosts"`
	// Gets a reference to the object controlling the conversion process and the generated PDF document
	// properties like PDF document margins, PDF page size and orientation, PDF document header and
	// footer.
	PdfDocumentOptions *PdfDocumentOptions `wire:"pdfDocumentOptions"`
	// Gets a reference to the object controlling the generated PDF document information like the
	// document title, author, subject or creation date.
	PdfDocumentInfo *PdfDocumentInfo `wire:"pdfDocumentInfo"`
	// Gets a reference to the object controlling the generated PDF document security settings like
	// user and owner password, restrict printing or editing of the generated PDF document.
	PdfSecurityOptions *PdfSecurityOptions `wire:"pdfSecurityOptions"`
	// Gets a reference to the object controlling how the generated PDF is displayed by a PDF viewer.
	PdfViewerPreferences *ViewerPreferences `wire:"pdfViewerPreferences"`
	// The digital signature to apply to generated PDF document.
	DigitalSignature *PdfDigitalSignature `wire:"digitalSignature"`
	// Gets or sets the CSS media type used to render the HTML: "screen", the default, or "print". The
	// print media type is also applied when RepeatTableHeaderFooter is true or when a header or footer
	// hidden on some pages has ReserveSpaceAlways set to false.
	MediaType string `wire:"mediaType"`
	// Gets or sets the CSS selector used to identify the elements to include in the PDF. If this is
	// not set or matches no elements, the entire HTML document will be converted.
	ConvertedElementsSelector string `wire:"convertedElementsSelector"`
	// Gets or sets a value indicating whether elements that are not matched by
	// ConvertedElementsSelector should be completely removed from the layout rather than just hidden.
	// The default value is true.
	RemoveUnselectedElements bool `wire:"removeUnselectedElements"`
	// Gets or sets the CSS selector used to identify elements that should be excluded from the PDF
	// output. These elements will be hidden or removed based on configuration.
	ExcludedElementsSelector string `wire:"excludedElementsSelector"`
	// Gets or sets a value indicating whether elements matched by ExcludedElementsSelector should be
	// completely removed from the layout rather than just hidden. The default value is true.
	RemoveExcludedElements bool `wire:"removeExcludedElements"`
	// Gets or sets the CSS selector used to identify HTML elements for metadata collection in the
	// HtmlElementsInfo object. If or empty, element data will not be collected.
	HtmlElementsInfoSelector string `wire:"htmlElementsInfoSelector"`
	// Gets or sets the CSS selector used to identify collected HTML elements that will be hidden in
	// the generated PDF. If or empty, no collected HTML elements are hidden. The default value is.
	HtmlElementsInfoHiddenElementsSelector string `wire:"htmlElementsInfoHiddenElementsSelector"`
	// Gets or sets a value indicating whether HtmlElementsInfoSelector is also applied to iframes. The
	// default value is.
	HtmlElementsInfoIncludeIFrames bool `wire:"htmlElementsInfoIncludeIFrames"`
	// Connection is the connection used for the requests of this converter; nil means the package default.
	Connection *ServiceConnection `wire:"-"`
	// ConversionInfo is the conversion information of the last conversion; nil before one. For the
	// converter of an HTML element added to a document, it is filled by the measurement of the
	// document, taken when a render info is read or with Measure.
	ConversionInfo *HtmlToPdfConversionInfo `wire:"-"`
	// HtmlElementsInfo holds the HTML elements the last conversion reported for HtmlElementsInfoSelector.
	HtmlElementsInfo    *HtmlElementInfoCollection `wire:"-"`
	computedViewerWidth *int
	computedZoom        *float64
	forced              map[string]bool
}

// NewHtmlToPdfConverter creates a HtmlToPdfConverter with the native default values.
func NewHtmlToPdfConverter() *HtmlToPdfConverter {
	v := &HtmlToPdfConverter{}
	v.AutoResizeHtmlViewerWidth = true
	v.LoadLazyImages = true
	v.LazyImagesLoadMode = LazyImagesLoadModeBrowser
	v.JavaScriptEnabled = true
	v.TriggeringMode = TriggeringModeAuto
	v.MaxJsRedirects = 10
	v.htmlViewerWidth = 1024
	v.HtmlViewerHeight = 2048
	v.MaxHtmlViewerHeight = 32000
	v.htmlViewerZoom = 100
	v.layoutMethod = PageLayoutMethodFitBrowserWindowToPage
	v.NavigationTimeout = 120
	v.AuthenticationOptions = NewAuthenticationOptions()
	v.ProxyOptions = NewProxyOptions()
	v.HttpRequestHeaders = NewNameValuePairsCollection()
	v.HttpRequestCookies = NewNameValuePairsCollection()
	v.HttpPostFields = NewNameValuePairsCollection()
	v.EncodeHttpPostFields = true
	v.PdfDocumentOptions = NewPdfDocumentOptions()
	v.PdfDocumentInfo = NewPdfDocumentInfo()
	v.PdfSecurityOptions = NewPdfSecurityOptions()
	v.PdfViewerPreferences = NewViewerPreferences()
	v.MediaType = "screen"
	v.RemoveUnselectedElements = true
	v.RemoveExcludedElements = true
	v.HtmlElementsInfoIncludeIFrames = true
	v.HtmlElementsInfo = &HtmlElementInfoCollection{}
	v.forced = map[string]bool{}
	return v
}

// HtmlToImageConverter: This class offers the necessary methods to create a raster image from a web
// page at given URL or from a HTML string. The generated image can be saved into a memory buffer or
// into a file. The HTML to PDF conversion features require installing the corresponding core
// runtime in addition to the core library. It is recommended to use at least the HTML to PDF
// Converter NuGet package (or a meta-package depending on it) which provides the correct
// dependencies for all the HTML conversion features in the core library.
type HtmlToImageConverter struct {
	// This property controls if the entire HTML page content will be captured in screenshot or only
	// the area specified by the HtmlViewerHeight property. The captured content is limited by the
	// MaxHtmlViewerHeight property. By default this property is true.
	CaptureEntirePage bool `wire:"captureEntirePage"`
	// The content loading mode used by the HTML to Image converter. This flag has effect only if
	// CaptureEntirePage is also true. The default mode is Browser.
	CaptureEntirePageMode CaptureEntirePageMode `wire:"captureEntirePageMode"`
	// This property controls if the HTML viewer will be automatically resized to the HTML content
	// height. The auto resized height is limited by the MaxHtmlViewerHeight property. This is useful
	// to render web pages which load only the content which is visible in browser viewport. By default
	// this property is false.
	AutoResizeHtmlViewerHeight bool `wire:"autoResizeHtmlViewerHeight"`
	// This property controls if the ConversionDelay is also applied during the initial loading when
	// the HTML content size is determined. This property has effect only if the
	// AutoResizeHtmlViewerHeight flag is on. By default this property is false for faster conversion.
	UseDelayForViewerResize bool `wire:"useDelayForViewerResize"`
	// A flag indicating if JavaScript execution is enabled in HTML to Image converter The default is
	// true.
	JavaScriptEnabled bool `wire:"javaScriptEnabled"`
	// Enables site isolation, which renders the frames of a page that come from different sites in
	// separate processes. The default value is false.
	EnableSiteIsolation bool `wire:"enableSiteIsolation"`
	// Disables web security features such as CORS and same-origin policy. The default value is false.
	DisableWebSecurity bool `wire:"disableWebSecurity"`
	// Allows loading insecure HTTP content in secure HTTPS pages. The default value is false.
	AllowInsecureContent bool `wire:"allowInsecureContent"`
	// Ignores certificate validation errors such as expired, self-signed or invalid certificates. The
	// default value is false.
	IgnoreCertificateErrors bool `wire:"ignoreCertificateErrors"`
	// The conversion triggering mode used by the HTML to Image converter. The default value is Auto.
	TriggeringMode TriggeringMode `wire:"triggeringMode"`
	// An additional time in seconds to wait for asynchronous items to be completely loaded or for a
	// web page redirect to finish before starting the rendering in HTML to Image converter. It is used
	// when the conversion triggering mode is Auto. Default value is 0.
	ConversionDelay int `wire:"conversionDelay"`
	// A JavaScript code to execute immediately after the page was loaded. It can be used to
	// automatically click buttons or for other operations before conversion. By default this property
	// is null.
	ScriptToExecuteAfterLoad string `wire:"scriptToExecuteAfterLoad"`
	// A flag indicating if the HTML to PDF converter should wait for the script specified by
	// ScriptToExecuteAfterLoad to finish execution before continuing conversion. By default, this flag
	// is set to false and the HTML to PDF conversion continues immediately after the script is
	// injected.
	WaitForAfterLoadScript bool `wire:"waitForAfterLoadScript"`
	// Gets or sets the CSS selector of an element to wait for before starting the conversion. The
	// conversion starts when the HTML document contains an element matching the selector and ends with
	// a navigation timeout error if no such element appears. By default this property is null.
	WaitForSelector string `wire:"waitForSelector"`
	// Gets or sets the maximum number of JavaScript-initiated redirects to follow in the main frame
	// after the initial page load and before starting image rendering. Set this value to 0 to disable
	// following JavaScript redirects. The default value is 10.
	MaxJsRedirects int `wire:"maxJsRedirects"`
	// The resolution of the generated image in DPI. The image has the content size in pixels
	// multiplied by Resolution / 96, with the layout of the page unchanged; PNG and JPEG files record
	// the resolution. The default value is 96.
	Resolution int `wire:"resolution"`
	// Gets or sets the preferred HTML viewer width in pixels. The default value is 1024 pixels.
	HtmlViewerWidth int `wire:"htmlViewerWidth"`
	// Gets or sets the initial HTML viewer height in pixels. The default value is 2048 pixels.
	HtmlViewerHeight int `wire:"htmlViewerHeight"`
	// Gets or sets the maximum HTML viewer height in pixels. Value 0 means unlimited. The default
	// value is 32000 pixels.
	MaxHtmlViewerHeight int `wire:"maxHtmlViewerHeight"`
	// The HTML to Image converter navigation timeout in seconds. Default value is 120.
	NavigationTimeout int `wire:"navigationTimeout"`
	// This property can be set with a username and password to authenticate with the web server before
	// accessing the HTML page.
	AuthenticationOptions *AuthenticationOptions `wire:"authenticationOptions"`
	// The network proxy used to load the HTML page and its resources. By default no proxy is set and
	// the network settings of the system are used.
	ProxyOptions *ProxyOptions `wire:"proxyOptions"`
	// Gets a collection of custom HTTP headers to be sent by the HTML to Image converter to the web
	// server when the web page is requested from a URL. A custom HTTP header is defined by a name and
	// a value pair that can be added to the collection using the Add method of the HttpRequestHeaders
	// property. A valid HTTP header name and a printable ASCII value must be provided. The custom HTTP
	// headers can be used to define cookies, authentication options, URL referrer or any other HTTP
	// header to be sent to the web browser. The preferred method to send cookies is to use the
	// HttpRequestCookies property.
	HttpRequestHeaders *NameValuePairsCollection `wire:"httpRequestHeaders"`
	// This property can be set to true to instruct the HTML to PDF converter to send the custom
	// headers defined by the HttpRequestHeaders property whenever an external resource (e.g., images,
	// CSS, etc.) referenced by the web page is requested. The default value of this property is false.
	PersistentHttpRequestHeaders bool `wire:"persistentHttpRequestHeaders"`
	// Gets a collection of custom HTTP cookies to be sent by the HTML to Image converter to the web
	// server when the web page to convert and the resources (image, css, etc) referenced by the web
	// page are requested. A cookie is defined by a name and a value pair that can be added to the
	// collection using the Add method of the HttpRequestCookies property. A valid cookie name and a
	// RFC 6265-encoded value must be provided.
	HttpRequestCookies *NameValuePairsCollection `wire:"httpRequestCookies"`
	// Returns the collection of HTTP POST fields to be used when accessing a web page in HTML to Image
	// converter. Each entry contains a parameter name and value. By default the converter
	// form-urlencodes the names and values when building the POST body; see EncodeHttpPostFields if
	// the values are already encoded. If there are elements in collection then the converter will make
	// a POST request to the web page URL with the fields from this collection, otherwise it will make
	// a GET request.
	HttpPostFields *NameValuePairsCollection `wire:"httpPostFields"`
	// When true (default), the converter applies application/x-www-form-urlencoded encoding to the
	// names and values in the HttpPostFields collection when building the POST request body: spaces
	// are encoded as '+' and reserved characters are percent-encoded. Set to false only if the names
	// and values are already form-urlencoded by the caller.
	EncodeHttpPostFields bool `wire:"encodeHttpPostFields"`
	// A list of hosts the converter is not allowed to access when loading the page and its resources.
	// An entry also blocks the subdomains of the host. Hosts are compared by name, so blocking an IP
	// address does not block the host names that resolve to it.
	BlockedHosts []string `wire:"blockedHosts"`
	// Gets or sets the media type of the HTML document used by the HTML to Image converter. By default
	// is not set to any value and the rendering will be for 'screen' CSS media.
	MediaType string `wire:"mediaType"`
	// Gets or sets the CSS selector used to identify the elements to include in the image. If this is
	// not set or matches no elements, the entire HTML document will be converted.
	ConvertedElementsSelector string `wire:"convertedElementsSelector"`
	// Gets or sets a value indicating whether elements that are not matched by
	// ConvertedElementsSelector should be completely removed from the layout rather than just hidden.
	// The default value is true.
	RemoveUnselectedElements bool `wire:"removeUnselectedElements"`
	// Gets or sets the CSS selector used to identify elements that should be excluded from the image
	// output. These elements will be hidden or removed based on configuration.
	ExcludedElementsSelector string `wire:"excludedElementsSelector"`
	// Gets or sets a value indicating whether elements matched by ExcludedElementsSelector should be
	// completely removed from the layout rather than just hidden. The default value is true.
	RemoveExcludedElements bool `wire:"removeExcludedElements"`
	// Connection is the connection used for the requests of this converter; nil means the package default.
	Connection *ServiceConnection `wire:"-"`
}

// NewHtmlToImageConverter creates a HtmlToImageConverter with the native default values.
func NewHtmlToImageConverter() *HtmlToImageConverter {
	v := &HtmlToImageConverter{}
	v.CaptureEntirePage = true
	v.CaptureEntirePageMode = CaptureEntirePageModeBrowser
	v.JavaScriptEnabled = true
	v.TriggeringMode = TriggeringModeAuto
	v.MaxJsRedirects = 10
	v.Resolution = 96
	v.HtmlViewerWidth = 1024
	v.HtmlViewerHeight = 2048
	v.MaxHtmlViewerHeight = 32000
	v.NavigationTimeout = 120
	v.AuthenticationOptions = NewAuthenticationOptions()
	v.ProxyOptions = NewProxyOptions()
	v.HttpRequestHeaders = NewNameValuePairsCollection()
	v.HttpRequestCookies = NewNameValuePairsCollection()
	v.HttpPostFields = NewNameValuePairsCollection()
	v.EncodeHttpPostFields = true
	v.RemoveUnselectedElements = true
	v.RemoveExcludedElements = true
	return v
}

// WordToPdfConverter: Provides functionality for converting Word (.docx) documents to PDF format
// with support for customization options such as metadata, security and viewer preferences.
type WordToPdfConverter struct {
	// Gets a reference to the object controlling the conversion process and the generated PDF document
	// properties like PDF document margins, PDF page size and orientation, PDF document header and
	// footer.
	PdfDocumentOptions *WordToPdfDocumentOptions `wire:"pdfDocumentOptions"`
	// Gets a reference to the object controlling the generated PDF document information like the
	// document title, author, subject or creation date.
	PdfDocumentInfo *PdfDocumentInfo `wire:"pdfDocumentInfo"`
	// Gets a reference to the object controlling the generated PDF document security settings like
	// user and owner password, restrict printing or editing of the generated PDF document.
	PdfSecurityOptions *PdfSecurityOptions `wire:"pdfSecurityOptions"`
	// Gets a reference to the object controlling how the generated PDF is displayed by a PDF viewer.
	PdfViewerPreferences *ViewerPreferences `wire:"pdfViewerPreferences"`
	// The digital signature to apply to generated PDF document.
	DigitalSignature *PdfDigitalSignature `wire:"digitalSignature"`
	// Gets or sets a value indicating whether page break marks from Word documents should be processed
	// and rendered in the output PDF. The default value is true.
	ProcessPageBreakMarks bool `wire:"processPageBreakMarks"`
	// Gets or sets the password to open the Word document, when the document is protected with a
	// password.
	OpenPassword string `wire:"openPassword"`
	// True to render the content with the fonts stored in the Word document by its author, when it has
	// any. The default is true.
	UseEmbeddedFonts bool `wire:"useEmbeddedFonts"`
	// The TrueType or OpenType font files made available to the content, in addition to the fonts
	// installed on the machine; a font file provides the family it is named after, so it also takes
	// the place of a font of that name that is not installed.
	FontFiles []string `wire:"fontFiles,fontfiles"`
	// The TrueType or OpenType font files used for the characters that the fonts of the content do not
	// provide, such as the fonts of other scripts.
	FallbackFontFiles []string `wire:"fallbackFontFiles,fontfiles"`
	// Connection is the connection used for the requests of this converter; nil means the package default.
	Connection *ServiceConnection `wire:"-"`
	// ConversionInfo is the conversion information of the last conversion; nil before one.
	ConversionInfo *WordToPdfConversionInfo `wire:"-"`
}

// NewWordToPdfConverter creates a WordToPdfConverter with the native default values.
func NewWordToPdfConverter() *WordToPdfConverter {
	v := &WordToPdfConverter{}
	v.PdfDocumentOptions = NewWordToPdfDocumentOptions()
	v.PdfDocumentInfo = NewPdfDocumentInfo()
	v.PdfSecurityOptions = NewPdfSecurityOptions()
	v.PdfViewerPreferences = NewViewerPreferences()
	v.ProcessPageBreakMarks = true
	v.UseEmbeddedFonts = true
	return v
}

// ExcelToPdfConverter: Provides functionality for converting Excel (.xlsx) documents to PDF format
// with support for customization options such as metadata, security and viewer preferences.
type ExcelToPdfConverter struct {
	// When set to true, keeps the original Excel column widths percentage in the generated PDF
	// document. The cell content can be clipped if the column is too narrow. When set to false, the
	// column widths are adjusted to fit the PDF page width and the Excel drawings like images might
	// not align with the cells. The default value is true.
	KeepColumnWidths bool `wire:"keepColumnWidths"`
	// When set to true, keeps the original Excel row heights in the generated PDF document. When set
	// to false, the row heights are adjusted to fit the cell content height and the Excel drawings
	// like images might not align with the cells. The default value is true.
	KeepRowHeights bool `wire:"keepRowHeights"`
	// Gets or sets the password to open the Excel workbook, when the workbook is protected with a
	// password.
	OpenPassword string `wire:"openPassword"`
	// The TrueType or OpenType font files made available to the content, in addition to the fonts
	// installed on the machine; a font file provides the family it is named after, so it also takes
	// the place of a font of that name that is not installed.
	FontFiles []string `wire:"fontFiles,fontfiles"`
	// The TrueType or OpenType font files used for the characters that the fonts of the content do not
	// provide, such as the fonts of other scripts.
	FallbackFontFiles []string `wire:"fallbackFontFiles,fontfiles"`
	// Gets a reference to the object controlling the conversion process and the generated PDF document
	// properties like PDF document margins, PDF page size and orientation, PDF document header and
	// footer.
	PdfDocumentOptions *ExcelToPdfDocumentOptions `wire:"pdfDocumentOptions"`
	// Gets a reference to the object controlling the generated PDF document information like the
	// document title, author, subject or creation date.
	PdfDocumentInfo *PdfDocumentInfo `wire:"pdfDocumentInfo"`
	// Gets a reference to the object controlling the generated PDF document security settings like
	// user and owner password, restrict printing or editing of the generated PDF document.
	PdfSecurityOptions *PdfSecurityOptions `wire:"pdfSecurityOptions"`
	// Gets a reference to the object controlling how the generated PDF is displayed by a PDF viewer.
	PdfViewerPreferences *ViewerPreferences `wire:"pdfViewerPreferences"`
	// The digital signature to apply to the generated the PDF document.
	DigitalSignature *PdfDigitalSignature `wire:"digitalSignature"`
	// Connection is the connection used for the requests of this converter; nil means the package default.
	Connection *ServiceConnection `wire:"-"`
	// ConversionInfo is the conversion information of the last conversion; nil before one.
	ConversionInfo *ExcelToPdfConversionInfo `wire:"-"`
}

// NewExcelToPdfConverter creates a ExcelToPdfConverter with the native default values.
func NewExcelToPdfConverter() *ExcelToPdfConverter {
	v := &ExcelToPdfConverter{}
	v.KeepColumnWidths = true
	v.KeepRowHeights = true
	v.PdfDocumentOptions = NewExcelToPdfDocumentOptions()
	v.PdfDocumentInfo = NewPdfDocumentInfo()
	v.PdfSecurityOptions = NewPdfSecurityOptions()
	v.PdfViewerPreferences = NewViewerPreferences()
	return v
}

// RtfToPdfConverter: Provides functionality for converting RTF documents to PDF format with support
// for customization options such as metadata, security and viewer preferences.
type RtfToPdfConverter struct {
	// The TrueType or OpenType font files made available to the content, in addition to the fonts
	// installed on the machine; a font file provides the family it is named after, so it also takes
	// the place of a font of that name that is not installed.
	FontFiles []string `wire:"fontFiles,fontfiles"`
	// The TrueType or OpenType font files used for the characters that the fonts of the content do not
	// provide, such as the fonts of other scripts.
	FallbackFontFiles []string `wire:"fallbackFontFiles,fontfiles"`
	// Gets a reference to the object controlling the conversion process and the generated PDF document
	// properties like PDF document margins, PDF page size and orientation, PDF document header and
	// footer.
	PdfDocumentOptions *RtfToPdfDocumentOptions `wire:"pdfDocumentOptions"`
	// Gets a reference to the object controlling the generated PDF document information like the
	// document title, author, subject or creation date.
	PdfDocumentInfo *PdfDocumentInfo `wire:"pdfDocumentInfo"`
	// Gets a reference to the object controlling the generated PDF document security settings like
	// user and owner password, restrict printing or editing of the generated PDF document.
	PdfSecurityOptions *PdfSecurityOptions `wire:"pdfSecurityOptions"`
	// Gets a reference to the object controlling how the generated PDF is displayed by a PDF viewer.
	PdfViewerPreferences *ViewerPreferences `wire:"pdfViewerPreferences"`
	// The digital signature to apply to generated PDF document.
	DigitalSignature *PdfDigitalSignature `wire:"digitalSignature"`
	// Connection is the connection used for the requests of this converter; nil means the package default.
	Connection *ServiceConnection `wire:"-"`
	// ConversionInfo is the conversion information of the last conversion; nil before one.
	ConversionInfo *RtfToPdfConversionInfo `wire:"-"`
}

// NewRtfToPdfConverter creates a RtfToPdfConverter with the native default values.
func NewRtfToPdfConverter() *RtfToPdfConverter {
	v := &RtfToPdfConverter{}
	v.PdfDocumentOptions = NewRtfToPdfDocumentOptions()
	v.PdfDocumentInfo = NewPdfDocumentInfo()
	v.PdfSecurityOptions = NewPdfSecurityOptions()
	v.PdfViewerPreferences = NewViewerPreferences()
	return v
}

// MarkdownToPdfConverter: Provides functionality for converting Markdown documents to PDF format
// with support for customization options such as metadata, security and viewer preferences.
type MarkdownToPdfConverter struct {
	// Controls whether raw HTML embedded in Markdown is ignored. The default value is false.
	DisableRawHtml bool `wire:"disableRawHtml"`
	// The TrueType or OpenType font files made available to the content, in addition to the fonts
	// installed on the machine; a font file provides the family it is named after, so it also takes
	// the place of a font of that name that is not installed.
	FontFiles []string `wire:"fontFiles,fontfiles"`
	// The TrueType or OpenType font files used for the characters that the fonts of the content do not
	// provide, such as the fonts of other scripts.
	FallbackFontFiles []string `wire:"fallbackFontFiles,fontfiles"`
	// Gets a reference to the object controlling the conversion process and the generated PDF document
	// properties like PDF document margins, PDF page size and orientation, PDF document header and
	// footer.
	PdfDocumentOptions *MarkdownToPdfDocumentOptions `wire:"pdfDocumentOptions"`
	// Gets a reference to the object controlling the generated PDF document information like the
	// document title, author, subject or creation date.
	PdfDocumentInfo *PdfDocumentInfo `wire:"pdfDocumentInfo"`
	// Gets a reference to the object controlling the generated PDF document security settings like
	// user and owner password, restrict printing or editing of the generated PDF document.
	PdfSecurityOptions *PdfSecurityOptions `wire:"pdfSecurityOptions"`
	// Gets a reference to the object controlling how the generated PDF is displayed by a PDF viewer.
	PdfViewerPreferences *ViewerPreferences `wire:"pdfViewerPreferences"`
	// The digital signature to apply to generated PDF document.
	DigitalSignature *PdfDigitalSignature `wire:"digitalSignature"`
	// Connection is the connection used for the requests of this converter; nil means the package default.
	Connection *ServiceConnection `wire:"-"`
	// ConversionInfo is the conversion information of the last conversion; nil before one.
	ConversionInfo *MarkdownToPdfConversionInfo `wire:"-"`
}

// NewMarkdownToPdfConverter creates a MarkdownToPdfConverter with the native default values.
func NewMarkdownToPdfConverter() *MarkdownToPdfConverter {
	v := &MarkdownToPdfConverter{}
	v.PdfDocumentOptions = NewMarkdownToPdfDocumentOptions()
	v.PdfDocumentInfo = NewPdfDocumentInfo()
	v.PdfSecurityOptions = NewPdfSecurityOptions()
	v.PdfViewerPreferences = NewViewerPreferences()
	return v
}

// PdfToTextConverter: Provides PDF to text conversion functionality.
type PdfToTextConverter struct {
	// Upper limit for the number of PDF pages to process. A value of 0 means there is no upper limit.
	MaxPageCount int `wire:"maxPageCount"`
	// The maximum time allowed for this tool to run.
	RunTimeoutSec int `wire:"runTimeoutSec"`
	// Text layout of the resulting document.
	TextLayout PdfToTextLayout `wire:"textLayout"`
	// Flag indicating whether page breaks are marked by the PAGE_BREAK_MARK character in the resulting
	// text document. The default is false.
	MarkPageBreaks bool `wire:"markPageBreaks"`
	// User password to open a password-protected PDF document.
	UserPassword string `wire:"userPassword"`
	// Owner password to open a password-protected PDF document.
	OwnerPassword string `wire:"ownerPassword"`
	// Connection is the connection used for the requests of this converter; nil means the package default.
	Connection *ServiceConnection `wire:"-"`
	// ConversionInfo is the information of the last extraction; nil before one.
	ConversionInfo *PdfToTextConversionInfo `wire:"-"`
}

// NewPdfToTextConverter creates a PdfToTextConverter with the native default values.
func NewPdfToTextConverter() *PdfToTextConverter {
	v := &PdfToTextConverter{}
	v.RunTimeoutSec = 60
	v.TextLayout = PdfToTextLayoutOriginal
	return v
}

// PdfToImageConverter: Encapsulates PDF to image conversion functionality and allows converting PDF
// pages to PNG images.
type PdfToImageConverter struct {
	// Upper limit for the number of PDF pages to process. A value of 0 means there is no upper limit.
	MaxPageCount int `wire:"maxPageCount"`
	// Maximum time allowed for this tool to run.
	RunTimeoutSec int `wire:"runTimeoutSec"`
	// User password used to open a password-protected PDF document.
	UserPassword string `wire:"userPassword"`
	// Owner password used to open a password-protected PDF document.
	OwnerPassword string `wire:"ownerPassword"`
	// Color space of the resulting images. The default is RGB.
	ColorSpace PdfPageImageColorSpace `wire:"colorSpace"`
	// Resolution, in DPI, of the resulting images. The default is 150.
	Resolution int `wire:"resolution"`
	// Enables image background transparency. The default value is false.
	TransparencyEnabled bool `wire:"transparencyEnabled"`
	// Connection is the connection used for the requests of this converter; nil means the package default.
	Connection *ServiceConnection `wire:"-"`
	// ConversionInfo is the information of the last conversion; nil before one.
	ConversionInfo *PdfToImageConversionInfo `wire:"-"`
}

// NewPdfToImageConverter creates a PdfToImageConverter with the native default values.
func NewPdfToImageConverter() *PdfToImageConverter {
	v := &PdfToImageConverter{}
	v.RunTimeoutSec = 60
	v.ColorSpace = PdfPageImageColorSpaceRGB
	v.Resolution = 150
	return v
}

// PdfImagesExtractor: Encapsulates the PDF Images Extractor functionality and allows you to extract
// images from a PDF document.
type PdfImagesExtractor struct {
	// Upper limit for the number of PDF pages to process. A value of 0 means there is no upper limit.
	MaxPageCount int `wire:"maxPageCount"`
	// The maximum time allowed for this tool to run.
	RunTimeoutSec int `wire:"runTimeoutSec"`
	// User password to open a password-protected PDF document.
	UserPassword string `wire:"userPassword"`
	// Owner password to open a password-protected PDF document.
	OwnerPassword string `wire:"ownerPassword"`
	// Connection is the connection used for the requests of this extractor; nil means the package default.
	Connection *ServiceConnection `wire:"-"`
	// ExtractionInfo is the information of the last extraction; nil before one.
	ExtractionInfo *PdfImagesExtractionInfo `wire:"-"`
}

// NewPdfImagesExtractor creates a PdfImagesExtractor with the native default values.
func NewPdfImagesExtractor() *PdfImagesExtractor {
	v := &PdfImagesExtractor{}
	v.RunTimeoutSec = 60
	return v
}

// HtmlToMarkdownConverter: Converts a web page at a given URL or a HTML string to Markdown. The
// headings, paragraphs, lists, tables, links, images, quotes and code of the HTML document are
// written with the Markdown syntax. The resulting Markdown text can be returned as a string or
// written to a file. The HTML to Markdown conversion requires the same runtime as the HTML to PDF
// conversion.
type HtmlToMarkdownConverter struct {
	// A flag indicating if the links of the HTML document are written as Markdown links. When false
	// only the text of the links is written. The default value is true.
	IncludeLinks bool `wire:"includeLinks"`
	// Gets or sets how the images of the HTML document are written in Markdown. The default value is
	// Link.
	ImageMode MarkdownImageMode `wire:"imageMode"`
	// A flag indicating if the content loaded only when it becomes visible, like the lazy images, is
	// loaded before the conversion. The default value is true.
	LoadLazyImages bool `wire:"loadLazyImages"`
	// The lazy content loading mode used by the HTML to Markdown converter. This property has effect
	// only if LoadLazyImages is also true. The default mode is Browser.
	LazyImagesLoadMode LazyImagesLoadMode `wire:"lazyImagesLoadMode"`
	// Gets or sets the maximum HTML viewer height in pixels used to load the lazy content. Value 0
	// means unlimited. The default value is 32000 pixels.
	MaxHtmlViewerHeight int `wire:"maxHtmlViewerHeight"`
	// A flag indicating if JavaScript execution is enabled in HTML to Markdown converter. The default
	// is true.
	JavaScriptEnabled bool `wire:"javaScriptEnabled"`
	// Enables site isolation, which renders the frames of a page that come from different sites in
	// separate processes. The default value is false.
	EnableSiteIsolation bool `wire:"enableSiteIsolation"`
	// Disables web security features such as CORS and same-origin policy. The default value is false.
	DisableWebSecurity bool `wire:"disableWebSecurity"`
	// Allows loading insecure HTTP content in secure HTTPS pages. The default value is false.
	AllowInsecureContent bool `wire:"allowInsecureContent"`
	// Ignores certificate validation errors such as expired, self-signed or invalid certificates. The
	// default value is false.
	IgnoreCertificateErrors bool `wire:"ignoreCertificateErrors"`
	// The conversion triggering mode used by the HTML to Markdown converter. The default value is
	// Auto.
	TriggeringMode TriggeringMode `wire:"triggeringMode"`
	// An additional time in seconds to wait for asynchronous items to be completely loaded or for a
	// web page redirect to finish before starting the conversion in HTML to Markdown converter. It is
	// used when the conversion triggering mode is Auto. Default value is 0.
	ConversionDelay int `wire:"conversionDelay"`
	// A JavaScript code to execute immediately after the page was loaded. It can be used to
	// automatically click buttons or for other operations before conversion. By default this property
	// is null.
	ScriptToExecuteAfterLoad string `wire:"scriptToExecuteAfterLoad"`
	// A flag indicating if the HTML to Markdown converter should wait for the script specified by
	// ScriptToExecuteAfterLoad to finish execution before continuing conversion. By default, this flag
	// is set to false and the conversion continues immediately after the script is started.
	WaitForAfterLoadScript bool `wire:"waitForAfterLoadScript"`
	// Gets or sets the CSS selector of an element to wait for before starting the conversion. The
	// conversion starts when the HTML document contains an element matching the selector and ends with
	// a navigation timeout error if no such element appears. By default this property is null.
	WaitForSelector string `wire:"waitForSelector"`
	// Gets or sets the maximum number of JavaScript-initiated redirects to follow in the main frame
	// after the initial page load and before starting the conversion. Set this value to 0 to disable
	// following JavaScript redirects. The default value is 10.
	MaxJsRedirects int `wire:"maxJsRedirects"`
	// Gets or sets the HTML viewer width in pixels. A responsive HTML document shows the content it
	// has for this width. The default value is 1024 pixels.
	HtmlViewerWidth int `wire:"htmlViewerWidth"`
	// Gets or sets the HTML viewer height in pixels. The default value is 2048 pixels.
	HtmlViewerHeight int `wire:"htmlViewerHeight"`
	// The HTML to Markdown converter navigation timeout in seconds. Default value is 120.
	NavigationTimeout int `wire:"navigationTimeout"`
	// This property can be set with a username and password to authenticate with the web server before
	// accessing the HTML page.
	AuthenticationOptions *AuthenticationOptions `wire:"authenticationOptions"`
	// The network proxy used to load the HTML page and its resources. By default no proxy is set and
	// the network settings of the system are used.
	ProxyOptions *ProxyOptions `wire:"proxyOptions"`
	// Gets a collection of custom HTTP headers to be sent by the HTML to Markdown converter to the web
	// server when the web page is requested from a URL.
	HttpRequestHeaders *NameValuePairsCollection `wire:"httpRequestHeaders"`
	// This property can be set to true to send the custom headers defined by the HttpRequestHeaders
	// property whenever an external resource referenced by the web page is requested. The default
	// value of this property is false.
	PersistentHttpRequestHeaders bool `wire:"persistentHttpRequestHeaders"`
	// Gets a collection of custom HTTP cookies to be sent by the HTML to Markdown converter to the web
	// server when the web page to convert and the resources referenced by the web page are requested.
	HttpRequestCookies *NameValuePairsCollection `wire:"httpRequestCookies"`
	// Returns the collection of HTTP POST fields to be used when accessing a web page in HTML to
	// Markdown converter. Each entry contains a parameter name and value. By default the converter
	// form-urlencodes the names and values when building the POST body; see EncodeHttpPostFields if
	// the values are already encoded.
	HttpPostFields *NameValuePairsCollection `wire:"httpPostFields"`
	// When true (default), the converter applies application/x-www-form-urlencoded encoding to the
	// names and values in the HttpPostFields collection when building the POST request body. Set to
	// false only if the names and values are already form-urlencoded.
	EncodeHttpPostFields bool `wire:"encodeHttpPostFields"`
	// A list of hosts the converter is not allowed to access when loading the page and its resources.
	// An entry also blocks the subdomains of the host. Hosts are compared by name, so blocking an IP
	// address does not block the host names that resolve to it.
	BlockedHosts []string `wire:"blockedHosts"`
	// Gets or sets the media type of the HTML document used by the HTML to Markdown converter. By
	// default is not set to any value and the 'screen' CSS media is used.
	MediaType string `wire:"mediaType"`
	// Gets or sets the CSS selector used to identify the elements to include in the Markdown output.
	// If this is not set or matches no elements, the entire HTML document will be converted.
	ConvertedElementsSelector string `wire:"convertedElementsSelector"`
	// Gets or sets the CSS selector used to identify elements that should be excluded from the
	// Markdown output.
	ExcludedElementsSelector string `wire:"excludedElementsSelector"`
	// Connection is the connection used for the requests of this converter; nil means the package default.
	Connection *ServiceConnection `wire:"-"`
}

// NewHtmlToMarkdownConverter creates a HtmlToMarkdownConverter with the native default values.
func NewHtmlToMarkdownConverter() *HtmlToMarkdownConverter {
	v := &HtmlToMarkdownConverter{}
	v.IncludeLinks = true
	v.ImageMode = MarkdownImageModeLink
	v.LoadLazyImages = true
	v.LazyImagesLoadMode = LazyImagesLoadModeBrowser
	v.MaxHtmlViewerHeight = 32000
	v.JavaScriptEnabled = true
	v.TriggeringMode = TriggeringModeAuto
	v.MaxJsRedirects = 10
	v.HtmlViewerWidth = 1024
	v.HtmlViewerHeight = 2048
	v.NavigationTimeout = 120
	v.AuthenticationOptions = NewAuthenticationOptions()
	v.ProxyOptions = NewProxyOptions()
	v.HttpRequestHeaders = NewNameValuePairsCollection()
	v.HttpRequestCookies = NewNameValuePairsCollection()
	v.HttpPostFields = NewNameValuePairsCollection()
	v.EncodeHttpPostFields = true
	return v
}

// PdfToMarkdownConverter: Converts PDF documents to Markdown. The headings, paragraphs, lists,
// tables, code and links found in the text of the pages are written with the Markdown syntax. A
// converter instance can be used for a single conversion.
type PdfToMarkdownConverter struct {
	// A flag indicating if the links of the PDF document are written as Markdown links. The default
	// value is true.
	IncludeLinks bool `wire:"includeLinks"`
	// A flag indicating if the text that repeats at the top and at the bottom of the pages, like the
	// page headers, the page footers and the page numbers, is left out of the Markdown. The default
	// value is true.
	RemoveHeadersAndFooters bool `wire:"removeHeadersAndFooters"`
	// A flag indicating if the text arranged in rows and columns is written as Markdown tables. The
	// default value is true.
	DetectTables bool `wire:"detectTables"`
	// The way the images of the PDF document are written in Markdown. The default value is None.
	ImageMode PdfToMarkdownImageMode `wire:"imageMode"`
	// The path written before the image file names in the Markdown links when ImageMode is File. By
	// default it is the name of the images folder.
	ImagesLinkPath string `wire:"imagesLinkPath"`
	// The name of the image files saved when ImageMode is File, without number and extension. The
	// default value is "image".
	ImageFileName string `wire:"imageFileName"`
	// Upper limit for the number of PDF pages to process. A value of 0 means there is no upper limit.
	MaxPageCount int `wire:"maxPageCount"`
	// The maximum time in seconds allowed for a conversion. The default value is 60 seconds.
	RunTimeoutSec int `wire:"runTimeoutSec"`
	// User password to open a password-protected PDF document.
	UserPassword string `wire:"userPassword"`
	// Owner password to open a password-protected PDF document.
	OwnerPassword string `wire:"ownerPassword"`
	// Connection is the connection used for the requests of this converter; nil means the package default.
	Connection *ServiceConnection `wire:"-"`
	// ImagesFolder is the folder where the images are saved as files when ImageMode is File.
	ImagesFolder string `wire:"-"`
}

// NewPdfToMarkdownConverter creates a PdfToMarkdownConverter with the native default values.
func NewPdfToMarkdownConverter() *PdfToMarkdownConverter {
	v := &PdfToMarkdownConverter{}
	v.IncludeLinks = true
	v.RemoveHeadersAndFooters = true
	v.DetectTables = true
	v.ImageMode = PdfToMarkdownImageModeNone
	v.ImageFileName = "image"
	v.RunTimeoutSec = 60
	return v
}

// TaggedPdfToMarkdownConverter: Converts tagged PDF documents to Markdown. The headings,
// paragraphs, lists, tables, links, quotes and code of the document are written with the Markdown
// syntax. A document without tags is written as paragraphs of text.
type TaggedPdfToMarkdownConverter struct {
	// The way the images of the figures of the document are written in Markdown. The default value is
	// None.
	ImageMode TaggedPdfToMarkdownImageMode `wire:"imageMode"`
	// The path written before the image file names in the Markdown links when ImageMode is File. By
	// default it is the name of the images folder.
	ImagesLinkPath string `wire:"imagesLinkPath"`
	// The name of the image files saved when ImageMode is File, without number and extension. The
	// default value is "image".
	ImageFileName string `wire:"imageFileName"`
	// Upper limit for the number of PDF pages to convert. A value of 0 means there is no upper limit.
	MaxPageCount int `wire:"maxPageCount"`
	// User password to open a password-protected PDF document.
	UserPassword string `wire:"userPassword"`
	// Owner password to open a password-protected PDF document.
	OwnerPassword string `wire:"ownerPassword"`
	// Connection is the connection used for the requests of this converter; nil means the package default.
	Connection *ServiceConnection `wire:"-"`
	// ImagesFolder is the folder where the images are saved as files when ImageMode is File.
	ImagesFolder string `wire:"-"`
	// DocumentStructureUsed is true when the tags of the last converted document were used to produce the Markdown.
	DocumentStructureUsed bool `wire:"-"`
}

// NewTaggedPdfToMarkdownConverter creates a TaggedPdfToMarkdownConverter with the native default values.
func NewTaggedPdfToMarkdownConverter() *TaggedPdfToMarkdownConverter {
	v := &TaggedPdfToMarkdownConverter{}
	v.ImageMode = TaggedPdfToMarkdownImageModeNone
	v.ImageFileName = "image"
	return v
}

// WordToMarkdownConverter: Converts Word (.docx) documents to Markdown text with their headings,
// lists, tables, links, notes and pictures.
type WordToMarkdownConverter struct {
	// Gets or sets the password to open the Word document, when the document is protected with a
	// password.
	OpenPassword string `wire:"openPassword"`
	// The way the pictures of the document are written in Markdown. The default value is None.
	ImageMode WordToMarkdownImageMode `wire:"imageMode"`
	// The path written before the image file names in the Markdown links when ImageMode is File. By
	// default it is the name of the images folder.
	ImagesLinkPath string `wire:"imagesLinkPath"`
	// The name of the image files saved when ImageMode is File, without number and extension. The
	// default value is "image".
	ImageFileName string `wire:"imageFileName"`
	// Connection is the connection used for the requests of this converter; nil means the package default.
	Connection *ServiceConnection `wire:"-"`
	// ImagesFolder is the folder where the images are saved as files when ImageMode is File.
	ImagesFolder string `wire:"-"`
}

// NewWordToMarkdownConverter creates a WordToMarkdownConverter with the native default values.
func NewWordToMarkdownConverter() *WordToMarkdownConverter {
	v := &WordToMarkdownConverter{}
	v.ImageMode = WordToMarkdownImageModeNone
	v.ImageFileName = "image"
	return v
}

// ExcelToMarkdownConverter: Converts Excel (.xlsx) workbooks to Markdown text with the content of
// each worksheet written as tables.
type ExcelToMarkdownConverter struct {
	// Gets or sets the password to open the Excel workbook, when the workbook is protected with a
	// password.
	OpenPassword string `wire:"openPassword"`
	// Gets or sets a value indicating whether only the first worksheet of the workbook should be
	// converted. When false, all worksheets in the workbook are converted. The default value is false.
	ConvertOnlyFirstWorksheet bool `wire:"convertOnlyFirstWorksheet"`
	// Gets or sets a value indicating whether the worksheet title is written as a heading before the
	// content of each worksheet. The default value is true.
	DisplayWorksheetTitle bool `wire:"displayWorksheetTitle"`
	// Whether the formulas that have a value stored in the workbook are calculated again during the
	// conversion. This is normally not needed. Set it for a workbook saved with values that are out of
	// date or to have the functions that give the current date and time show the time of the
	// conversion. The default value is false.
	RecalculateFormulas bool `wire:"recalculateFormulas"`
	// The way the pictures of the workbook are written in Markdown, after the content of their
	// worksheet. The default value is None.
	ImageMode ExcelToMarkdownImageMode `wire:"imageMode"`
	// The path written before the image file names in the Markdown links when ImageMode is File. By
	// default it is the name of the images folder.
	ImagesLinkPath string `wire:"imagesLinkPath"`
	// The name of the image files saved when ImageMode is File, without number and extension. The
	// default value is "image".
	ImageFileName string `wire:"imageFileName"`
	// Connection is the connection used for the requests of this converter; nil means the package default.
	Connection *ServiceConnection `wire:"-"`
	// ImagesFolder is the folder where the images are saved as files when ImageMode is File.
	ImagesFolder string `wire:"-"`
}

// NewExcelToMarkdownConverter creates a ExcelToMarkdownConverter with the native default values.
func NewExcelToMarkdownConverter() *ExcelToMarkdownConverter {
	v := &ExcelToMarkdownConverter{}
	v.DisplayWorksheetTitle = true
	v.ImageMode = ExcelToMarkdownImageModeNone
	v.ImageFileName = "image"
	return v
}

// RtfToMarkdownConverter: Converts RTF documents to Markdown text with their headings, lists,
// tables, links, notes and pictures.
type RtfToMarkdownConverter struct {
	// The way the pictures of the document are written in Markdown. The default value is None.
	ImageMode RtfToMarkdownImageMode `wire:"imageMode"`
	// The path written before the image file names in the Markdown links when ImageMode is File. By
	// default it is the name of the images folder.
	ImagesLinkPath string `wire:"imagesLinkPath"`
	// The name of the image files saved when ImageMode is File, without number and extension. The
	// default value is "image".
	ImageFileName string `wire:"imageFileName"`
	// Connection is the connection used for the requests of this converter; nil means the package default.
	Connection *ServiceConnection `wire:"-"`
	// ImagesFolder is the folder where the images are saved as files when ImageMode is File.
	ImagesFolder string `wire:"-"`
}

// NewRtfToMarkdownConverter creates a RtfToMarkdownConverter with the native default values.
func NewRtfToMarkdownConverter() *RtfToMarkdownConverter {
	v := &RtfToMarkdownConverter{}
	v.ImageMode = RtfToMarkdownImageModeNone
	v.ImageFileName = "image"
	return v
}

// PdfTagger: Adds tags to a PDF document that has none. The headings, the paragraphs, the lists,
// the tables, the images, the links and the form fields of the pages are found and written as the
// structure of the document in reading order, while page headers, page footers and decorations are
// marked as artifacts. The pages look the same after tagging.
type PdfTagger struct {
	// The PDF standard the tagged document is written for: PdfUa1, which is the default, PdfUa2, or
	// None for a tagged PDF without a standard identification. It is set before AutoTag.
	PdfStandard PdfStandard `wire:"pdfStandard"`
	// The language of the text, as a language code such as en-US, for a document that does not declare
	// its language. By default the language is found from the text of the document, and en-US is used
	// when it cannot be found.
	Language string `wire:"language"`
	// The title for a document that has no title. By default the first heading of the document is
	// used.
	Title string `wire:"title"`
	// The alternative text given to the images. The default is "Image".
	ImageAlternativeText string `wire:"imageAlternativeText"`
	// When true, the images are marked as artifacts and are not a part of the document structure. The
	// default is false.
	ImagesAsArtifacts bool `wire:"imagesAsArtifacts"`
	// When true, the drawings made of lines and curves, such as charts and diagrams, are tagged as
	// figures, with the alternative text of the images. By default they are marked as artifacts and
	// the text inside them is tagged as text. The default is false.
	DrawingsAsFigures bool `wire:"drawingsAsFigures"`
	// When true, the cells of the first row of each table are tagged as header cells. The default is
	// true.
	FirstTableRowIsHeader bool `wire:"firstTableRowIsHeader"`
	// When true, a document without bookmarks receives a bookmark for each heading found in its pages.
	// The default is true.
	AddBookmarks bool `wire:"addBookmarks"`
	// When true, the fonts the document uses without embedding them are left as they are. By default,
	// when a PDF standard is set, the standard fonts are replaced by embedded fonts, with the text
	// kept at the same positions, and the other fonts are embedded when they are installed on the
	// system. The fonts that replace the standard fonts can be set with SetStandardFontSubstitute.
	KeepStandardFonts bool `wire:"keepStandardFonts"`
	// When true, the tags of a document that is already a tagged PDF are replaced. By default such a
	// document is left as it is.
	ReplaceExistingTags bool `wire:"replaceExistingTags"`
	// The maximum time in seconds allowed for the analysis of the document pages. The default is 120.
	RunTimeoutSec int `wire:"runTimeoutSec"`
	// Connection is the connection used for the requests of this tagger; nil means the package default.
	Connection *ServiceConnection `wire:"-"`
	// ImageAlternativeTextProvider gives the alternative text of each tagged image. When it returns an
	// empty text the image receives ImageAlternativeText.
	ImageAlternativeTextProvider func(image *PdfTaggedImage) string `wire:"-"`
	source                       []byte
	password                     string
	info                         any
	tagged                       []byte
	result                       *PdfTaggingResult
	disposed                     bool
}

func newPdfTagger() *PdfTagger {
	v := &PdfTagger{}
	v.PdfStandard = PdfStandardPdfUa1
	v.FirstTableRowIsHeader = true
	v.AddBookmarks = true
	v.RunTimeoutSec = 120
	return v
}

// AuthenticationOptions: Authentication options allow you to specify a username and password when
// accessing an HTML page.
type AuthenticationOptions struct {
	// The username used for authentication.
	Username string `wire:"username"`
	// The password used for authentication.
	Password string `wire:"password"`
}

// NewAuthenticationOptions creates a AuthenticationOptions with the native default values.
func NewAuthenticationOptions() *AuthenticationOptions {
	v := &AuthenticationOptions{}
	return v
}

// ExcelToPdfConversionInfo: Information about the result of a Excel to PDF conversion: the pages
// produced and the pages inserted before and after them.
type ExcelToPdfConversionInfo struct {
	// The number of pages inserted before the converted content: the external documents and the table
	// of contents.
	TotalPagesInsertedBefore int `wire:"totalPagesInsertedBefore"`
	// The number of pages of the external documents inserted before the converted content.
	ExternalPagesInsertedBefore int `wire:"externalPagesInsertedBefore"`
	// The number of pages of the table of contents inserted before the converted content.
	TocPagesInsertedBefore int `wire:"tocPagesInsertedBefore"`
	// The number of pages produced from the Excel workbook.
	PagesFromDocument int `wire:"pagesFromDocument"`
	// The number of pages of the external documents inserted after the converted content.
	ExternalPagesInsertedAfter int `wire:"externalPagesInsertedAfter"`
	// The total number of pages of the generated PDF document.
	TotalPages int `wire:"totalPages"`
}

// NewExcelToPdfConversionInfo creates a ExcelToPdfConversionInfo with the native default values.
func NewExcelToPdfConversionInfo() *ExcelToPdfConversionInfo {
	v := &ExcelToPdfConversionInfo{}
	return v
}

// ExcelToPdfDocumentOptions: This class encapsulates the options to control the PDF document
// rendering process. The ExcelToPdfConverter class defines a reference to an object of this type.
type ExcelToPdfDocumentOptions struct {
	// Gets or sets a value indicating whether only the first worksheet of the workbook should be
	// converted. When false, all worksheets in the workbook are converted. The default value is false.
	ConvertOnlyFirstWorksheet bool `wire:"convertOnlyFirstWorksheet"`
	// Gets or sets a value indicating whether each worksheet starts on a new PDF page. The default
	// value is true.
	PageBreakBetweenWorksheets bool `wire:"pageBreakBetweenWorksheets"`
	// Gets or sets a value indicating whether the worksheet title is displayed at the top of each
	// worksheet in the PDF document. The default value is true.
	DisplayWorksheetTitle bool `wire:"displayWorksheetTitle"`
	// Gets or sets a value indicating whether to import page setup settings (paper size, margins,
	// orientation) from the workbook and apply them to PdfDocumentOptions before rendering. The
	// default value is true.
	UsePageSettingsFromExcel bool `wire:"usePageSettingsFromExcel"`
	// Applies only when UsePageSettingsFromExcel is true. If true, page settings from the first
	// worksheet are used for all worksheets. If false, page settings from the workbook's active
	// worksheet are used for all worksheets (if an active worksheet is set). Has no effect when
	// UsePageSettingsFromExcel is false. The default value is true.
	UseFirstWorksheetPageSettings bool `wire:"useFirstWorksheetPageSettings"`
	// Whether the print settings of the worksheets are applied: the print area, the manual page breaks
	// and the rows repeated at the top of each page. The default value is true.
	UsePrintSettingsFromExcel bool `wire:"usePrintSettingsFromExcel"`
	// Whether the header and footer of the worksheet are rendered on the PDF pages, with the page
	// numbers they contain. They are not used when a header or footer is set in the converter options
	// or when the worksheets have different headers or footers. The default value is true.
	UseHeaderFooterFromExcel bool `wire:"useHeaderFooterFromExcel"`
	// Whether the formulas that have a value stored in the workbook are calculated again during the
	// conversion. This is normally not needed. Set it for a workbook saved with values that are out of
	// date or to have the functions that give the current date and time show the time of the
	// conversion. The default value is false.
	RecalculateFormulas bool `wire:"recalculateFormulas"`
	// Whether the worksheets are laid out as they are printed: with the columns at their widths in the
	// workbook, at the print scale of the worksheet or fitted to the pages the worksheet asks for. The
	// columns that do not fit on a page continue on the next pages. The default value is true.
	UsePrintLayoutFromExcel bool `wire:"usePrintLayoutFromExcel"`
	// True to scale down the content as much as needed to show entirely an element wider than the
	// page, such as a picture, which also makes the rest of the content smaller; false to keep the
	// content at its size, with the part beyond the right margin cut off. The worksheets take the
	// width of the page, so the option matters only for such elements. The default value is true.
	FitWideContentToPage bool `wire:"fitWideContentToPage"`
	// This property controls the page size of the PDF document generated by the Excel to PDF
	// converter. This property is used only when UsePageSettingsFromExcel is set to false. The default
	// page size is A4.
	PdfPageSize PdfPageSize `wire:"pdfPageSize"`
	// The PDF standard the generated document conforms to. When a PDF/UA or a PDF/A standard that
	// requires tagging is selected, the structure of the generated document follows the headings,
	// paragraphs, tables, images and links of the converted document. The default is None.
	PdfStandard PdfStandard `wire:"pdfStandard"`
	// Automatically resize PDF page height to match content height. The default value is false.
	AutoResizePdfPageHeight bool `wire:"autoResizePdfPageHeight"`
	// This property controls the orientation of the pages of the PDF document generated by the Excel
	// to PDF converter. This property is used only when UsePageSettingsFromExcel is set to false. The
	// default orientation is Portrait.
	PdfPageOrientation PdfPageOrientation `wire:"pdfPageOrientation"`
	// The rendered PDF document left margin in points. 1 point is 1/72 inch. This property is used
	// only when UsePageSettingsFromExcel is set to false. By default the left margin is 0.
	LeftMargin int `wire:"leftMargin"`
	// The rendered PDF document right margin in points. 1 point is 1/72 inch. This property is used
	// only when UsePageSettingsFromExcel is set to false. By default the right margin is 0.
	RightMargin int `wire:"rightMargin"`
	// The rendered PDF document top margin in points. 1 point is 1/72 inch. This property is used only
	// when UsePageSettingsFromExcel is set to false. By default the top margin is 0.
	TopMargin int `wire:"topMargin"`
	// The rendered PDF document bottom margin in points. 1 point is 1/72 inch. This property is used
	// only when UsePageSettingsFromExcel is set to false. By default the bottom margin is 0.
	BottomMargin int `wire:"bottomMargin"`
	// Gets or sets the zoom percentage of the Excel content, from 10 to 200, decimals allowed. The
	// default value of this property is 100.
	Zoom float64 `wire:"zoom"`
	// The generated PDF document header based on a HTML template given by Html and HtmlBaseUrl
	// properties or by the HtmlSourceUrl property.
	PdfHtmlHeader *PdfHtmlHeaderFooter `wire:"pdfHtmlHeader"`
	// The generated PDF document footer based on a HTML template given by Html and HtmlBaseUrl
	// properties or by the HtmlSourceUrl property.
	PdfHtmlFooter *PdfHtmlHeaderFooter `wire:"pdfHtmlFooter"`
	// Indicates whether the header and footer are generated from the HeaderTemplate and FooterTemplate
	// properties. This provides basic support for adding HTML with page numbering in the header and
	// footer. For more advanced options, use the PdfHtmlHeader and PdfHtmlFooter properties instead.
	// The default value is false.
	EnableHeaderFooter bool `wire:"enableHeaderFooter"`
	// The HTML template used for the PDF document header. It should be valid HTML markup and may
	// include the following CSS classes to inject dynamic values: date (formatted print date), title
	// (document title), pageNumber (current page number) and totalPages (total number of pages). For
	// example, <span class="title"></span> will render a span containing the document title. This
	// template is used only if the EnableHeaderFooter property is true. For advanced scenarios, use
	// the PdfHtmlHeader property. If null or empty, a default template will be applied.
	HeaderTemplate string `wire:"headerTemplate"`
	// The HTML template used for the PDF document footer. It should be valid HTML markup and may
	// include the following CSS classes to inject dynamic values: date (formatted print date), title
	// (document title), pageNumber (current page number) and totalPages (total number of pages). For
	// example, <span class="title"></span> will render a span containing the document title. This
	// template is used only if the EnableHeaderFooter property is true. For advanced scenarios, use
	// the PdfHtmlFooter property. If null or empty, a default template will be applied.
	FooterTemplate string `wire:"footerTemplate"`
	// The maximum number of PDF pages to generate from conversion. The default value is 0 and the
	// entire Excel document will be converted to PDF.
	PageNumberLimit int `wire:"pageNumberLimit"`
	// The bookmarks added to the outline of the generated document, after the bookmarks created from
	// the headings of the Excel workbook. The page numbers refer to the pages of the generated
	// document, including the pages of the table of contents and of the PDF documents added before the
	// converted content, and the location in a page is given from the top left corner of the page.
	Bookmarks *PdfBookmarkCollection `wire:"bookmarks"`
	// The action executed by the viewer when the generated document is opened: go to a page at a given
	// location and zoom, go to a named destination, run JavaScript, a viewer action or open a web
	// address. When null, the document has no open action. The default is null.
	OpenAction PdfFieldAction `wire:"openAction"`
	// StartPdfs holds the PDF documents inserted before the converted content (AddStartPdf).
	StartPdfs [][]byte `wire:"startPdfs"`
	// EndPdfs holds the PDF documents appended after the converted content (AddEndPdf).
	EndPdfs [][]byte `wire:"endPdfs"`
	// FileAttachments holds the files attached to the produced document (AddFileAttachment).
	FileAttachments []*PdfFileAttachment `wire:"fileAttachments"`
	// ElectronicInvoice is the electronic invoice embedded in the produced document (AddElectronicInvoice), or nil.
	ElectronicInvoice *ElectronicInvoice `wire:"electronicInvoice"`
}

// NewExcelToPdfDocumentOptions creates a ExcelToPdfDocumentOptions with the native default values.
func NewExcelToPdfDocumentOptions() *ExcelToPdfDocumentOptions {
	v := &ExcelToPdfDocumentOptions{}
	v.PageBreakBetweenWorksheets = true
	v.DisplayWorksheetTitle = true
	v.UsePageSettingsFromExcel = true
	v.UseFirstWorksheetPageSettings = true
	v.UsePrintSettingsFromExcel = true
	v.UseHeaderFooterFromExcel = true
	v.UsePrintLayoutFromExcel = true
	v.FitWideContentToPage = true
	v.PdfPageSize = PdfPageSizeA4
	v.PdfStandard = PdfStandardNone
	v.PdfPageOrientation = PdfPageOrientationPortrait
	v.Zoom = 100
	v.PdfHtmlHeader = NewPdfHtmlHeaderFooter()
	v.PdfHtmlFooter = NewPdfHtmlHeaderFooter()
	v.Bookmarks = NewPdfBookmarkCollection()
	return v
}

// ExtractedImage: Encapsulates an image extracted from a PDF page.
type ExtractedImage struct {
	// Underlying image data.
	ImageData []byte `wire:"imageData"`
	// Number of the PDF page from which this image was extracted.
	PageNumber int `wire:"pageNumber"`
}

// NewExtractedImage creates a ExtractedImage with the native default values.
func NewExtractedImage() *ExtractedImage {
	v := &ExtractedImage{}
	return v
}

// FindTextLocation: Represents the location of text on a PDF page.
type FindTextLocation struct {
	// PDF page number.
	PageNumber int `wire:"pageNumber"`
	// X coordinate of the text on the PDF page.
	X float32 `wire:"x"`
	// Y coordinate of the text on the PDF page.
	Y float32 `wire:"y"`
	// Width of the text on the PDF page.
	Width float32 `wire:"width"`
	// Height of the text on the PDF page.
	Height float32 `wire:"height"`
}

// NewFindTextLocation creates a FindTextLocation with the native default values.
func NewFindTextLocation() *FindTextLocation {
	v := &FindTextLocation{}
	return v
}

// HtmlElementInfo: Represents detailed style and content information about a single HTML element.
type HtmlElementInfo struct {
	// Gets or sets the HTML tag name of the element (e.g., "div", "span").
	TagName string `wire:"tagName"`
	// Gets or sets the ID of the HTML element.
	Id string `wire:"id"`
	// Gets or sets the CSS class attribute of the HTML element.
	CssClass string `wire:"cssClass"`
	// Gets or sets the plain text content of the element.
	Text string `wire:"text"`
	// Gets or sets the list of rendered rectangles showing where the element appears in the PDF.
	RenderedRectangles []*PdfRenderedRectangle `wire:"renderedRectangles"`
}

// NewHtmlElementInfo creates a HtmlElementInfo with the native default values.
func NewHtmlElementInfo() *HtmlElementInfo {
	v := &HtmlElementInfo{}
	return v
}

// HtmlToPdfConversionInfo: Holds information about the result of an HTML to PDF conversion. This
// object is populated after the conversion completes and is exposed by the ConversionInfo property
// of the HTML to PDF converter. It contains details about the generated pages, inserted pages and
// the total output.
type HtmlToPdfConversionInfo struct {
	// Gets the number of pages inserted before the HTML to PDF conversion result from external PDF
	// documents and from table of contents.
	TotalPagesInsertedBefore int `wire:"totalPagesInsertedBefore"`
	// Gets the number of pages inserted before the HTML to PDF conversion result from external PDF
	// documents.
	ExternalPagesInsertedBefore int `wire:"externalPagesInsertedBefore"`
	// Gets the number of pages inserted before the HTML to PDF conversion result by table of contents.
	TocPagesInsertedBefore int `wire:"tocPagesInsertedBefore"`
	// Gets the number of pages generated by the HTML to PDF conversion process.
	PagesFromHtml int `wire:"pagesFromHtml"`
	// The zoom, in percent, at which the HTML was drawn in the PDF. It is the zoom of the layout,
	// lowered when the browser window grew to the width of the content and by any scaling the browser
	// applied. It is 0 before a conversion.
	PrintZoom float64 `wire:"printZoom"`
	// Gets the number of pages inserted after the HTML to PDF conversion result. These pages may come
	// from external PDF sources.
	ExternalPagesInsertedAfter int `wire:"externalPagesInsertedAfter"`
	// Gets the total number of pages in the final PDF document, including inserted pages and pages
	// generated from HTML.
	TotalPages int `wire:"totalPages"`
}

// NewHtmlToPdfConversionInfo creates a HtmlToPdfConversionInfo with the native default values.
func NewHtmlToPdfConversionInfo() *HtmlToPdfConversionInfo {
	v := &HtmlToPdfConversionInfo{}
	return v
}

// MarkdownToPdfConversionInfo: Information about the result of a Markdown to PDF conversion: the
// pages produced and the pages inserted before and after them.
type MarkdownToPdfConversionInfo struct {
	// The number of pages inserted before the converted content: the external documents and the table
	// of contents.
	TotalPagesInsertedBefore int `wire:"totalPagesInsertedBefore"`
	// The number of pages of the external documents inserted before the converted content.
	ExternalPagesInsertedBefore int `wire:"externalPagesInsertedBefore"`
	// The number of pages of the table of contents inserted before the converted content.
	TocPagesInsertedBefore int `wire:"tocPagesInsertedBefore"`
	// The number of pages produced from the Markdown document.
	PagesFromDocument int `wire:"pagesFromDocument"`
	// The number of pages of the external documents inserted after the converted content.
	ExternalPagesInsertedAfter int `wire:"externalPagesInsertedAfter"`
	// The total number of pages of the generated PDF document.
	TotalPages int `wire:"totalPages"`
}

// NewMarkdownToPdfConversionInfo creates a MarkdownToPdfConversionInfo with the native default values.
func NewMarkdownToPdfConversionInfo() *MarkdownToPdfConversionInfo {
	v := &MarkdownToPdfConversionInfo{}
	return v
}

// MarkdownToPdfDocumentOptions: This class encapsulates the options to control the PDF document
// rendering process. The MarkdownToPdfConverter class defines a reference to an object of this
// type.
type MarkdownToPdfDocumentOptions struct {
	// Custom styling rules, using CSS syntax, applied to the Markdown content before the PDF document
	// is generated.
	StyleSheet string `wire:"styleSheet"`
	// This property controls the page size of the PDF document generated by the Markdown to PDF
	// converter. The default page size is A4.
	PdfPageSize PdfPageSize `wire:"pdfPageSize"`
	// The PDF standard the generated document conforms to. When a PDF/UA or a PDF/A standard that
	// requires tagging is selected, the structure of the generated document follows the headings,
	// paragraphs, tables, images and links of the converted document. The default is None.
	PdfStandard PdfStandard `wire:"pdfStandard"`
	// Automatically resize PDF page height to match content height. The default value is false.
	AutoResizePdfPageHeight bool `wire:"autoResizePdfPageHeight"`
	// This property controls the orientation of the pages of the PDF document generated by the
	// Markdown to PDF converter. The default orientation is Portrait.
	PdfPageOrientation PdfPageOrientation `wire:"pdfPageOrientation"`
	// The rendered PDF document left margin in points. 1 point is 1/72 inch. By default the left
	// margin is 57 points (2 cm).
	LeftMargin int `wire:"leftMargin"`
	// The rendered PDF document right margin in points. 1 point is 1/72 inch. By default the right
	// margin is 57 points (2 cm).
	RightMargin int `wire:"rightMargin"`
	// The rendered PDF document top margin in points. 1 point is 1/72 inch. By default the top margin
	// is 57 points (2 cm).
	TopMargin int `wire:"topMargin"`
	// The rendered PDF document bottom margin in points. 1 point is 1/72 inch. By default the bottom
	// margin is 57 points (2 cm).
	BottomMargin int `wire:"bottomMargin"`
	// Gets or sets the zoom percentage of the Markdown content, from 10 to 200, decimals allowed. The
	// default value of this property is 100.
	Zoom float64 `wire:"zoom"`
	// True to scale down the content as much as needed to show entirely an element wider than the
	// page, such as an HTML table or block with a fixed width, which also makes the rest of the
	// content smaller. Images are reduced to the width of the page and long words are wrapped on their
	// own, so the option is normally not needed; it matters only for documents with content wider than
	// the page. The default value is false.
	FitWideContentToPage bool `wire:"fitWideContentToPage"`
	// The generated PDF document header based on a HTML template given by Html and HtmlBaseUrl
	// properties or by the HtmlSourceUrl property.
	PdfHtmlHeader *PdfHtmlHeaderFooter `wire:"pdfHtmlHeader"`
	// The generated PDF document footer based on a HTML template given by Html and HtmlBaseUrl
	// properties or by the HtmlSourceUrl property.
	PdfHtmlFooter *PdfHtmlHeaderFooter `wire:"pdfHtmlFooter"`
	// Indicates whether the header and footer are generated from the HeaderTemplate and FooterTemplate
	// properties. This provides basic support for adding HTML with page numbering in the header and
	// footer. For more advanced options, use the PdfHtmlHeader and PdfHtmlFooter properties instead.
	// The default value is false.
	EnableHeaderFooter bool `wire:"enableHeaderFooter"`
	// The HTML template used for the PDF document header. It should be valid HTML markup and may
	// include the following CSS classes to inject dynamic values: date (formatted print date), title
	// (document title), pageNumber (current page number) and totalPages (total number of pages). For
	// example, <span class="title"></span> will render a span containing the document title. This
	// template is used only if the EnableHeaderFooter property is true. For advanced scenarios, use
	// the PdfHtmlHeader property. If null or empty, a default template will be applied.
	HeaderTemplate string `wire:"headerTemplate"`
	// The HTML template used for the PDF document footer. It should be valid HTML markup and may
	// include the following CSS classes to inject dynamic values: date (formatted print date), title
	// (document title), pageNumber (current page number) and totalPages (total number of pages). For
	// example, <span class="title"></span> will render a span containing the document title. This
	// template is used only if the EnableHeaderFooter property is true. For advanced scenarios, use
	// the PdfHtmlFooter property. If null or empty, a default template will be applied.
	FooterTemplate string `wire:"footerTemplate"`
	// The maximum number of PDF pages to generate from conversion. The default value is 0 and the
	// entire Markdown document will be converted to PDF.
	PageNumberLimit int `wire:"pageNumberLimit"`
	// A flag indicating if a table of contents is automatically generated in the PDF document from
	// headings. The default is false.
	GenerateTableOfContents bool `wire:"generateTableOfContents"`
	// The table of contents options. To enable the creation of table of contents from the headings of
	// the document set the GenerateTableOfContents property to true.
	TableOfContents *TableOfContentsOptions `wire:"tableOfContents"`
	// True to create an outline for the generated PDF document with a bookmark for each heading of the
	// Markdown document. The default is false.
	GenerateDocumentOutline bool `wire:"generateDocumentOutline"`
	// The bookmarks added to the outline of the generated document, after the bookmarks created from
	// the headings of the Markdown document. The page numbers refer to the pages of the generated
	// document, including the pages of the table of contents and of the PDF documents added before the
	// converted content, and the location in a page is given from the top left corner of the page.
	Bookmarks *PdfBookmarkCollection `wire:"bookmarks"`
	// The action executed by the viewer when the generated document is opened: go to a page at a given
	// location and zoom, go to a named destination, run JavaScript, a viewer action or open a web
	// address. When null, the document has no open action. The default is null.
	OpenAction PdfFieldAction `wire:"openAction"`
	// StartPdfs holds the PDF documents inserted before the converted content (AddStartPdf).
	StartPdfs [][]byte `wire:"startPdfs"`
	// EndPdfs holds the PDF documents appended after the converted content (AddEndPdf).
	EndPdfs [][]byte `wire:"endPdfs"`
	// FileAttachments holds the files attached to the produced document (AddFileAttachment).
	FileAttachments []*PdfFileAttachment `wire:"fileAttachments"`
	// ElectronicInvoice is the electronic invoice embedded in the produced document (AddElectronicInvoice), or nil.
	ElectronicInvoice *ElectronicInvoice `wire:"electronicInvoice"`
}

// NewMarkdownToPdfDocumentOptions creates a MarkdownToPdfDocumentOptions with the native default values.
func NewMarkdownToPdfDocumentOptions() *MarkdownToPdfDocumentOptions {
	v := &MarkdownToPdfDocumentOptions{}
	v.PdfPageSize = PdfPageSizeA4
	v.PdfStandard = PdfStandardNone
	v.PdfPageOrientation = PdfPageOrientationPortrait
	v.LeftMargin = 57
	v.RightMargin = 57
	v.TopMargin = 57
	v.BottomMargin = 57
	v.Zoom = 100
	v.PdfHtmlHeader = NewPdfHtmlHeaderFooter()
	v.PdfHtmlFooter = NewPdfHtmlHeaderFooter()
	v.TableOfContents = NewTableOfContentsOptions()
	v.Bookmarks = NewPdfBookmarkCollection()
	return v
}

// NameValuePair: Represents a name value pair.
type NameValuePair struct {
	// Gets or sets the pair name.
	Name string `wire:"name"`
	// Gets or sets the pair value.
	Value string `wire:"value"`
}

// NewNameValuePair creates a NameValuePair with the native default values.
func NewNameValuePair() *NameValuePair {
	v := &NameValuePair{}
	return v
}

// NewNameValuePairOf constructs a name value pair.
func NewNameValuePairOf(name string, value string) *NameValuePair {
	v := NewNameValuePair()
	v.Name = name
	v.Value = value
	return v
}

// PdfAccessibilityProperties: Accessibility metadata controlling how an element is inserted into
// the structure tree of a tagged PDF.
type PdfAccessibilityProperties struct {
	// PDF structure role for this element. Null means use the element-specific default.
	StructureType *PdfStructureType `wire:"structureType"`
	// Custom non-standard structure role registered in the document /RoleMap. Takes precedence over
	// StructureType when set.
	CustomRole string `wire:"customRole"`
	// Standard structure type that CustomRole maps to in /RoleMap.
	CustomRoleMappedTo PdfStructureType `wire:"customRoleMappedTo"`
	// Alternate description (PDF /Alt) read by screen readers when the content cannot be reproduced.
	// Required for Figure in PDF/UA.
	AlternateText string `wire:"alternateText"`
	// Replacement text (PDF /ActualText) used by screen readers in place of the rendered content.
	ActualText string `wire:"actualText"`
	// Short title describing the element (PDF /T).
	Title string `wire:"title"`
	// Natural language tag (PDF /Lang) overriding the document language. Values follow BCP 47, such as
	// "en-US".
	Language string `wire:"language"`
	// Expansion text for an abbreviation or acronym (PDF /E).
	Expansion string `wire:"expansion"`
}

// NewPdfAccessibilityProperties creates a PdfAccessibilityProperties with the native default values.
func NewPdfAccessibilityProperties() *PdfAccessibilityProperties {
	v := &PdfAccessibilityProperties{}
	v.CustomRoleMappedTo = PdfStructureTypeSpan
	return v
}

// PdfArcElement: Defines an elliptical arc drawn in a PDF document. The arc is a portion of the
// ellipse inscribed in the axis-aligned rectangle defined by X, Y, Width and Height. The arc starts
// at StartAngleDegrees and spans SweepAngleDegrees degrees, measured counter-clockwise from the
// positive X axis of that bounding rectangle. When Width equals Height the underlying ellipse is a
// circle and the arc is a circular arc. The coordinates are in points and relative to the top left
// corner of the content area of the page in a document, of the page in an edited document or of the
// template.
type PdfArcElement struct {
	// The X position, in points, of the top-left corner of the bounding rectangle of the ellipse the
	// arc is part of. Measured from the top-left corner of the page.
	X float32 `wire:"x"`
	// The Y position, in points, of the top-left corner of the bounding rectangle of the ellipse the
	// arc is part of. Measured from the top-left corner of the page.
	Y float32 `wire:"y"`
	// The width, in points, of the bounding rectangle of the ellipse the arc is part of. Equals the
	// length of the horizontal axis of that ellipse.
	Width float32 `wire:"width"`
	// The height, in points, of the bounding rectangle of the ellipse the arc is part of. Equals the
	// length of the vertical axis of that ellipse.
	Height float32 `wire:"height"`
	// The starting angle of the arc in degrees, measured counter-clockwise from the positive X axis of
	// the bounding rectangle of the ellipse the arc is part of.
	StartAngleDegrees float32 `wire:"startAngleDegrees"`
	// The angular extent of the arc in degrees. Positive values sweep counter-clockwise, negative
	// values sweep clockwise. A full ellipse corresponds to a sweep of 360 or -360 degrees.
	SweepAngleDegrees float32 `wire:"sweepAngleDegrees"`
	// How the arc is closed and whether it can be filled. The default value is Open which produces a
	// stroked curve without fill.
	Closure PdfArcClosureType `wire:"closure"`
	// The style of the arc border: width, dash pattern and endpoint cap style.
	Border *PdfLineStyle `wire:"border"`
	// The fill color used when Closure is Chord or Pie. When null, or when the closure is Open, the
	// arc is only stroked.
	FillColor PdfColor `wire:"fillColor"`
	// A gradient painted inside the closed arc instead of FillColor. When null the fill color is used.
	GradientFill *PdfGradientFill `wire:"gradientFill"`
	// The border color of the arc. When null the arc is only filled.
	BorderColor PdfColor `wire:"borderColor"`
	// The opacity of the arc fill in the range 0..1. The default value is 1 which produces a fully
	// opaque fill.
	FillOpacity float32 `wire:"fillOpacity"`
	// The opacity of the arc border in the range 0..1. The default value is 1 which produces a fully
	// opaque border.
	BorderOpacity float32 `wire:"borderOpacity"`
	// The rotation angle in degrees applied to the arc, in addition to the angular range defined by
	// StartAngleDegrees and SweepAngleDegrees. Positive values rotate counter-clockwise. The default
	// value is 0 which produces no extra rotation.
	RotationDegrees float32 `wire:"rotationDegrees"`
	// The pivot point used when rotating this arc. The pivot is interpreted on the bounding rectangle
	// of the arc. The default value is TopLeft.
	RotationPivot PdfRotationPivot `wire:"rotationPivot"`
	// Accessibility metadata used when the host PdfDocument is tagged. The default structure type for
	// an arc is Artifact, marking it as decorative graphic excluded from the structure tree.
	Accessibility *PdfAccessibilityProperties `wire:"accessibility"`
}

// NewPdfArcElement creates a PdfArcElement with the native default values.
func NewPdfArcElement() *PdfArcElement {
	v := &PdfArcElement{}
	v.Closure = PdfArcClosureTypeOpen
	v.Border = NewPdfLineStyle()
	v.FillColor = PdfColorNone
	v.BorderColor = PdfColorBlack
	v.FillOpacity = 1
	v.BorderOpacity = 1
	v.RotationPivot = PdfRotationPivotTopLeft
	v.Accessibility = NewPdfAccessibilityProperties()
	return v
}

// NewPdfArcElementAt initializes a new instance of the PdfArcElement class.
func NewPdfArcElementAt(x float32, y float32, width float32, height float32, startAngleDegrees float32, sweepAngleDegrees float32) *PdfArcElement {
	v := NewPdfArcElement()
	v.X = x
	v.Y = y
	v.Width = width
	v.Height = height
	v.StartAngleDegrees = startAngleDegrees
	v.SweepAngleDegrees = sweepAngleDegrees
	return v
}

// PdfCheckBoxField: A check box of an interactive form.
type PdfCheckBoxField struct {
	// A flag indicating if the check box is selected. The default value is false.
	Checked bool `wire:"checked"`
	// The state restored when the form is reset. The Checked state is used when it is not set.
	DefaultChecked *bool `wire:"defaultChecked"`
	// The value submitted when the check box is selected. The default value is "Yes".
	ExportValue string `wire:"exportValue"`
	// The symbol displayed when the check box is selected. The default value is Check.
	Style PdfCheckBoxStyle `wire:"style"`
	// The color of the symbol displayed when the check box is selected. The default value is black.
	SymbolColor PdfColor `wire:"symbolColor"`
	// The properties inherited from PdfWidgetFormField.
	PdfWidgetFormField
}

func newPdfCheckBoxField() *PdfCheckBoxField {
	v := &PdfCheckBoxField{}
	v.PdfWidgetFormField = *newPdfWidgetFormField()
	v.ExportValue = "Yes"
	v.Style = PdfCheckBoxStyleCheck
	v.SymbolColor = PdfColorBlack
	return v
}

// NewPdfCheckBoxField creates a check box.
func NewPdfCheckBoxField(name string, pageNumber int, x float32, y float32, width float32, height float32) *PdfCheckBoxField {
	v := newPdfCheckBoxField()
	v.Name = name
	v.PageNumber = pageNumber
	v.X = x
	v.Y = y
	v.Width = width
	v.Height = height
	return v
}

// NewPdfCheckBoxFieldIn creates a check box in the given rectangle of a page.
func NewPdfCheckBoxFieldIn(name string, pageNumber int, bounds PdfRectangleF) *PdfCheckBoxField {
	v := newPdfCheckBoxField()
	v.Name = name
	v.PageNumber = pageNumber
	v.X = bounds.X
	v.Y = bounds.Y
	v.Width = bounds.Width
	v.Height = bounds.Height
	return v
}

// PdfChoiceFormField: The base class of the form fields where the user selects from a list of
// options: combo boxes and list boxes.
type PdfChoiceFormField struct {
	// The options the user can select from.
	Options []*PdfChoiceOption `wire:"options"`
	// The font of the options text. A standard Helvetica font of 12 points is used when it is not set.
	Font *PdfFont `wire:"font"`
	// A flag indicating if the font size is chosen automatically to fit the text in the field,
	// ignoring the size of Font. The default value is false.
	AutoFontSize bool `wire:"autoFontSize"`
	// The horizontal alignment of the text in the field. The default value is Left.
	Alignment PdfTextAlignment `wire:"alignment"`
	// A flag indicating if the PDF viewer sorts the options alphabetically. The default value is
	// false.
	Sorted bool `wire:"sorted"`
	// A flag indicating if a new selection is committed as soon as it is made, instead of when the
	// field loses the focus. The default value is false.
	CommitOnSelectionChange bool `wire:"commitOnSelectionChange"`
	// The properties inherited from PdfWidgetFormField.
	PdfWidgetFormField
}

func newPdfChoiceFormField() *PdfChoiceFormField {
	v := &PdfChoiceFormField{}
	v.PdfWidgetFormField = *newPdfWidgetFormField()
	v.Alignment = PdfTextAlignmentLeft
	return v
}

// PdfCircleElement: Defines a circle drawn in a PDF document, specified by its center point and
// radius. The coordinates are in points and relative to the top left corner of the content area of
// the page in a document, of the page in an edited document or of the template.
type PdfCircleElement struct {
	// The X coordinate of the center in points, measured from the top-left corner of the page.
	CenterX float32 `wire:"centerX"`
	// The Y coordinate of the center in points, measured from the top-left corner of the page.
	CenterY float32 `wire:"centerY"`
	// The radius of the circle in points.
	Radius float32 `wire:"radius"`
	// The stroke style for the circle outline, including width and dash pattern.
	Border *PdfLineStyle `wire:"border"`
	// The fill color of the circle. When null the circle is only stroked.
	FillColor PdfColor `wire:"fillColor"`
	// A gradient painted inside the circle instead of FillColor. When null the fill color is used.
	GradientFill *PdfGradientFill `wire:"gradientFill"`
	// The border color of the circle. When null the circle is only filled.
	BorderColor PdfColor `wire:"borderColor"`
	// The opacity of the circle fill in the range 0..1. The default value is 1 which produces a fully
	// opaque fill.
	FillOpacity float32 `wire:"fillOpacity"`
	// The opacity of the circle border in the range 0..1. The default value is 1 which produces a
	// fully opaque border.
	BorderOpacity float32 `wire:"borderOpacity"`
	// Accessibility metadata used when the host PdfDocument is tagged. The default structure type for
	// a circle is Artifact, marking it as decorative graphic excluded from the structure tree.
	Accessibility *PdfAccessibilityProperties `wire:"accessibility"`
}

// NewPdfCircleElement creates a PdfCircleElement with the native default values.
func NewPdfCircleElement() *PdfCircleElement {
	v := &PdfCircleElement{}
	v.Border = NewPdfLineStyle()
	v.FillColor = PdfColorNone
	v.BorderColor = PdfColorBlack
	v.FillOpacity = 1
	v.BorderOpacity = 1
	v.Accessibility = NewPdfAccessibilityProperties()
	return v
}

// NewPdfCircleElementAt initializes a new instance of the PdfCircleElement class with the specified
// center and radius.
func NewPdfCircleElementAt(centerX float32, centerY float32, radius float32) *PdfCircleElement {
	v := NewPdfCircleElement()
	v.CenterX = centerX
	v.CenterY = centerY
	v.Radius = radius
	return v
}

// PdfComboBoxField: A combo box of an interactive form, a drop-down list from which the user
// selects one option.
type PdfComboBoxField struct {
	// The export value of the selected option, or the text typed by the user in an editable combo box.
	// No option is selected when it is not set.
	SelectedValue string `wire:"selectedValue"`
	// The export value of the option selected when the form is reset. The SelectedValue is used when
	// it is not set.
	DefaultValue string `wire:"defaultValue"`
	// A flag indicating if the user can type a value that is not in the list of options. The default
	// value is false.
	Editable bool `wire:"editable"`
	// A flag indicating if the PDF viewer does not spell check the text typed in an editable combo
	// box. The default value is false.
	DoNotSpellCheck bool `wire:"doNotSpellCheck"`
	// The properties inherited from PdfChoiceFormField.
	PdfChoiceFormField
}

func newPdfComboBoxField() *PdfComboBoxField {
	v := &PdfComboBoxField{}
	v.PdfChoiceFormField = *newPdfChoiceFormField()
	return v
}

// NewPdfComboBoxField creates a combo box.
func NewPdfComboBoxField(name string, pageNumber int, x float32, y float32, width float32, height float32) *PdfComboBoxField {
	v := newPdfComboBoxField()
	v.Name = name
	v.PageNumber = pageNumber
	v.X = x
	v.Y = y
	v.Width = width
	v.Height = height
	return v
}

// NewPdfComboBoxFieldIn creates a combo box in the given rectangle of a page.
func NewPdfComboBoxFieldIn(name string, pageNumber int, bounds PdfRectangleF) *PdfComboBoxField {
	v := newPdfComboBoxField()
	v.Name = name
	v.PageNumber = pageNumber
	v.X = bounds.X
	v.Y = bounds.Y
	v.Width = bounds.Width
	v.Height = bounds.Height
	return v
}

// PdfDigitalSignature: This class encapsulates the options used to control the digital signature
// applied to a PDF document.
type PdfDigitalSignature struct {
	// Gets or sets the PFX certificate data provided directly in the constructor or loaded from the
	// file specified in the constructor.
	PfxCertificateData []byte `wire:"pfxCertificateData"`
	// Gets or sets the PFX certificate password provided in the constructor. It can be null if no
	// password is required.
	PfxCertificatePassword string `wire:"pfxCertificatePassword"`
	// Gets or sets the signature field name in the PDF document. By default, it is null and a
	// predefined field name is used. When the document already contains an empty signature field with
	// this name, for example a form prepared with a field for each signer, the signature is placed in
	// that field, on its page and in its rectangle, with the text and image of Appearance. A field
	// that is already signed or that is not a signature field is refused.
	FieldName string `wire:"fieldName"`
	// Gets or sets the signing reason.
	Reason string `wire:"reason"`
	// Gets or sets the signing location.
	Location string `wire:"location"`
	// Gets or sets the signer contact information.
	ContactInfo string `wire:"contactInfo"`
	// Gets or sets the URL of the timestamp server used when signing the document. Leave empty or null
	// to skip timestamping.
	TimestampServerUrl string `wire:"timestampServerUrl"`
	// Gets or sets the optional username for the timestamp server when it requires HTTP Basic
	// authentication. Most public timestamp servers do not require it.
	TimestampServerUsername string `wire:"timestampServerUsername"`
	// Gets or sets the optional password for the timestamp server, used together with
	// TimestampServerUsername.
	TimestampServerPassword string `wire:"timestampServerPassword"`
	// Gets or sets the estimated size in bytes reserved in the signature for the timestamp token. The
	// default is 16384 bytes, which works for most timestamp servers.
	TimestampTokenSizeEstimate int `wire:"timestampTokenSizeEstimate"`
	// Gets or sets a value indicating whether the signature appearance is displayed in a PDF page
	// using the configured page number and bounding rectangle.
	AppearanceEnabled bool `wire:"appearanceEnabled"`
	// Gets the object that controls the digital signature appearance in the PDF document. You can
	// configure the page where the signature is displayed, the bounds in the PDF page, and the
	// appearance text or image.
	Appearance *PdfDigitalSignatureAppearance `wire:"appearance"`
	// Gets or sets the PAdES baseline profile of the produced signature, as defined by ETSI EN 319
	// 142-1. The default is Auto, which preserves the behavior of the previous versions: PAdES B-T
	// when TimestampServerUrl is configured, PAdES B-B otherwise. The PadesBaselineLT and
	// PadesBaselineLTA profiles additionally embed the certificate chains and their revocation
	// information into the document and, for LTA, apply a document timestamp, enabling validation long
	// after the certificates expire. Both long-term profiles require TimestampServerUrl to be set.
	Profile PdfDigitalSignatureProfile `wire:"profile"`
	// Gets or sets the digest algorithm of the signature. The default is Sha256.
	DigestAlgorithm PdfSignatureDigestAlgorithm `wire:"digestAlgorithm"`
	// Gets or sets the certification level of the signature. The default is NotCertified, an approval
	// signature. The other values produce a certification signature (DocMDP), which declares the
	// changes the document accepts after signing: none, form filling and signing, or also annotations.
	// A certification signature must be the first signature of the document.
	CertificationLevel PdfCertificationLevel `wire:"certificationLevel"`
	// Gets or sets an optional set of additional trusted certificate authority certificates, as DER
	// encoded X.509 certificates. They complete the chain of a Certificate and, when producing
	// PadesBaselineLT or PadesBaselineLTA signatures, the signer and timestamp certificate chains
	// whose issuers cannot be located through the Authority Information Access extension of the
	// certificates.
	TrustedCaCertificates [][]byte `wire:"trustedCaCertificates"`
}

// NewPdfDigitalSignature creates a PdfDigitalSignature with the native default values.
func NewPdfDigitalSignature() *PdfDigitalSignature {
	v := &PdfDigitalSignature{}
	v.TimestampTokenSizeEstimate = 16384
	v.Appearance = NewPdfDigitalSignatureAppearance()
	v.Profile = PdfDigitalSignatureProfileAuto
	v.DigestAlgorithm = PdfSignatureDigestAlgorithmSha256
	v.CertificationLevel = PdfCertificationLevelNotCertified
	return v
}

// NewPdfDigitalSignatureFromBytes creates a digital signature object using PFX certificate data.
func NewPdfDigitalSignatureFromBytes(pfxCertificateData []byte, pfxCertificatePassword string) *PdfDigitalSignature {
	v := NewPdfDigitalSignature()
	v.PfxCertificateData = pfxCertificateData
	v.PfxCertificatePassword = pfxCertificatePassword
	return v
}

// NewPdfDigitalSignatureFromFile creates a digital signature object using PFX certificate data read
// from a file.
func NewPdfDigitalSignatureFromFile(pfxCertificateFile string, pfxCertificatePassword string) (*PdfDigitalSignature, error) {
	v := NewPdfDigitalSignature()
	data, err := os.ReadFile(pfxCertificateFile)
	if err != nil {
		return nil, err
	}
	v.PfxCertificateData = data
	v.PfxCertificatePassword = pfxCertificatePassword
	return v, nil
}

// PdfDigitalSignatureAppearance: This class encapsulates the options used to control the appearance
// of the digital signature applied to a PDF document.
type PdfDigitalSignatureAppearance struct {
	// Gets or sets the page number, starting at 1, on which to display the signature appearance. By
	// default, the page number is 1. If the page number is larger than the total number of pages in
	// the PDF document, the signature appears on the last page.
	PageNumber int `wire:"pageNumber"`
	// Gets or sets a value indicating whether the appearance is displayed on the last page of the PDF
	// document instead of the specified page number. The default value is false.
	DisplayOnLastPage bool `wire:"displayOnLastPage"`
	// Gets or sets the appearance bounding rectangle in the PDF page, relative to the top-left corner
	// of the PDF page.
	BoundsRectangle PdfRectangleF `wire:"boundsRectangle"`
	// Gets or sets the text to display in the appearance. It can be null, in which case default text
	// is displayed, containing the signer common name, signing date, reason, location and signer
	// contact information, if they were set. The text is positioned at the top of the bounding
	// rectangle.
	Text string `wire:"text"`
	// Gets a value indicating whether the aspect ratio of the image is preserved, as specified in the
	// SetImage() method call.
	KeepAspect bool `wire:"keepAspect"`
	// Image is the image drawn in the appearance, set with SetImage.
	Image []byte `wire:"image"`
}

// NewPdfDigitalSignatureAppearance creates a PdfDigitalSignatureAppearance with the native default values.
func NewPdfDigitalSignatureAppearance() *PdfDigitalSignatureAppearance {
	v := &PdfDigitalSignatureAppearance{}
	v.PageNumber = 1
	v.BoundsRectangle = PdfRectangleF{Width: 200, Height: 100}
	v.KeepAspect = true
	return v
}

// PdfDocumentCreateSettings: Represents configuration settings for creating a PDF document.
type PdfDocumentCreateSettings struct {
	// Gets or sets the page size of the PDF. Defaults to A4.
	PageSize PdfPageSize `wire:"pageSize"`
	// Gets or sets the page orientation. Defaults to Portrait.
	PageOrientation PdfPageOrientation `wire:"pageOrientation"`
	// Gets or sets the page margins in points. Defaults to 0 for all margins.
	Margins PdfMargins `wire:"margins"`
	// The PDF standard the document conforms to. When the standard requires a tagged PDF, like
	// PDF/UA-1, PDF/UA-2 or PDF/A-2a, the elements added to the document are inserted into the
	// structure tree with the roles given by their Accessibility properties. The default value is
	// PdfStandard.None.
	PdfStandard PdfStandard `wire:"pdfStandard"`
	// The language of the document as a BCP 47 language tag, like "en-US". PDF/UA-1 and PDF/UA-2
	// require a document language unless every text element gives its own language with
	// Accessibility.Language.
	Language string `wire:"language"`
}

// NewPdfDocumentCreateSettings creates a PdfDocumentCreateSettings with the native default values.
func NewPdfDocumentCreateSettings() *PdfDocumentCreateSettings {
	v := &PdfDocumentCreateSettings{}
	v.PageSize = PdfPageSizeA4
	v.PageOrientation = PdfPageOrientationPortrait
	v.Margins = PdfMargins{}
	v.PdfStandard = PdfStandardNone
	return v
}

// PdfDocumentInfo: This class encapsulates the options to control the PDF document description
// (author, title, keywords, etc).
type PdfDocumentInfo struct {
	// Gets or sets the name of the author of the PDF document.
	AuthorName string `wire:"authorName"`
	// Gets or sets the date and time when the PDF document was created.
	CreatedDate *time.Time `wire:"createdDate"`
	// Gets or sets the keywords of the PDF document.
	Keywords string `wire:"keywords"`
	// Gets or sets the subject of the PDF document.
	Subject string `wire:"subject"`
	// Gets or sets the title of the PDF document.
	Title string `wire:"title"`
	// Gets or sets the language of the PDF document as a BCP 47 language tag, for example "en-US". The
	// value is written to the document catalog and, when a PDF/UA or PDF/A standard is active, to the
	// XMP metadata. A value set here replaces the language declared by the HTML document; left empty,
	// the language declared by the HTML document is used. The default is empty.
	Language string `wire:"language"`
	// Gets or sets the name of the creator application of the PDF document.
	Creator string `wire:"creator"`
}

// NewPdfDocumentInfo creates a PdfDocumentInfo with the native default values.
func NewPdfDocumentInfo() *PdfDocumentInfo {
	v := &PdfDocumentInfo{}
	return v
}

// PdfDocumentOptions: This class encapsulates the options to control the PDF document rendering
// process. The HtmlToPdfConverter class defines a reference to an object of this type.
type PdfDocumentOptions struct {
	// Gets or sets the PDF standards compliance level for the generated document. The default is None
	// which means plain PDF without tagging.
	PdfStandard PdfStandard `wire:"pdfStandard"`
	// Gets or sets a value indicating whether the text written from right to left, like Arabic, Hebrew
	// or Persian text, is stored in reading order in the documents generated with a PDF standard; a
	// document that has mostly such text is then also marked as read from right to left. Normally not
	// needed; set it when the text copied from such a document in Adobe Acrobat must be in reading
	// order. The default value is false.
	ReorderRightToLeftText bool `wire:"reorderRightToLeftText"`
	// This property controls the page size of the PDF document generated by the HTML to PDF converter.
	// When AutoResizePdfPageWidth is true (the default value is false), the converter automatically
	// resizes the PDF page width to match the HtmlViewerWidth value at the default 96 DPI resolution.
	// When AutoResizePdfPageHeight is true (the default value is false), the converter automatically
	// resizes the PDF page height to match the HTML content height at the default 96 DPI resolution.
	// The page has this exact size when both properties are false. The default size of the PDF
	// document page is A4.
	PdfPageSize PdfPageSize `wire:"pdfPageSize"`
	// When true, a @page size rule in the HTML sets the PDF page size instead of PdfPageSize. The
	// default value is false.
	PreferCssPageSize bool `wire:"preferCssPageSize"`
	// When true, the PDF page width follows the browser window width, HtmlViewerWidth times 0.75
	// points, and the HTML is drawn at HtmlViewerZoom, 100 percent unless set. The window width and
	// the zoom are then not computed by the layout methods: the values set are used, 1024 pixels and
	// 100 percent by default. Setting the property back to false restores the layout of the last
	// layout method called. When false, the page has the size given by PdfPageSize and the HTML is
	// laid out for that page. PageWidthFromBrowserWindow sets this property to true; the other layout
	// methods set it to false. To make the page follow the browser window, prefer calling
	// PageWidthFromBrowserWindow, which also sets the window width and the zoom. The default value is
	// false.
	AutoResizePdfPageWidth bool `wire:"autoResizePdfPageWidth"`
	// When true, the PDF page is as tall as the HTML content, so the whole content is on one page; the
	// page width comes from the page size or, when AutoResizePdfPageWidth is true, from the browser
	// window. The browser window height is not used: the page is as tall as the content. The default
	// value is false.
	AutoResizePdfPageHeight bool `wire:"autoResizePdfPageHeight"`
	// This property controls the orientation of the pages of the PDF document generated by the HTML to
	// PDF converter. The default orientation is Portrait.
	PdfPageOrientation PdfPageOrientation `wire:"pdfPageOrientation"`
	// The rendered PDF document left margin in points. 1 point is 1/72 inch. By default the left
	// margin is 0.
	LeftMargin int `wire:"leftMargin"`
	// The rendered PDF document right margin in points. 1 point is 1/72 inch. By default the right
	// margin is 0.
	RightMargin int `wire:"rightMargin"`
	// The rendered PDF document top margin in points. 1 point is 1/72 inch. By default the top margin
	// is 0.
	TopMargin int `wire:"topMargin"`
	// The top margin of the first page in points, when the content of the first page starts lower than
	// on the other pages, for a letterhead or a cover. A negative value, the default, gives the first
	// page the same top margin as the other pages. A header shown on the first page keeps its space.
	FirstPageTopMargin int `wire:"firstPageTopMargin"`
	// The rendered PDF document bottom margin in points. 1 point is 1/72 inch. By default the bottom
	// margin is 0.
	BottomMargin int `wire:"bottomMargin"`
	// The generated PDF document header based on a HTML template given by Html and HtmlBaseUrl
	// properties or by the HtmlSourceUrl property.
	PdfHtmlHeader *PdfHtmlHeaderFooter `wire:"pdfHtmlHeader"`
	// The generated PDF document footer based on a HTML template given by Html and HtmlBaseUrl
	// properties or by the HtmlSourceUrl property.
	PdfHtmlFooter *PdfHtmlHeaderFooter `wire:"pdfHtmlFooter"`
	// Indicates whether internal browser capabilities will be used to generate the header and footer
	// based on the HeaderTemplate and FooterTemplate properties. This provides basic support for
	// adding HTML with page numbering in the header and footer. For more advanced options, use the
	// PdfHtmlHeader and PdfHtmlFooter properties instead. The default value is false.
	EnableHeaderFooter bool `wire:"enableHeaderFooter"`
	// The HTML template used for the PDF document header. It should be valid HTML markup and may
	// include the following CSS classes to inject dynamic values: date (formatted print date), title
	// (document title), url (document location), pageNumber (current page number) and totalPages
	// (total number of pages). For example, <span class="title"></span> will render a span containing
	// the document title. This template is used only if the EnableHeaderFooter property is true. For
	// advanced scenarios, use the PdfHtmlHeader property. If null or empty, a default template will be
	// applied.
	HeaderTemplate string `wire:"headerTemplate"`
	// The HTML template used for the PDF document footer. It should be valid HTML markup and may
	// include the following CSS classes to inject dynamic values: date (formatted print date), title
	// (document title), url (document location), pageNumber (current page number) and totalPages
	// (total number of pages). For example, <span class="title"></span> will render a span containing
	// the document title. This template is used only if the EnableHeaderFooter property is true. For
	// advanced scenarios, use the PdfHtmlFooter property. If null or empty, a default template will be
	// applied.
	FooterTemplate string `wire:"footerTemplate"`
	// The maximum number of PDF pages to generate from conversion. The default value is 0 and the
	// entire HTML document will be converted to PDF.
	PageNumberLimit int `wire:"pageNumberLimit"`
	// Enables automatic repetition of HTML table header (thead) and footer (tfoot) sections on each
	// page when converting the HTML to PDF. It is useful for long tables that span multiple pages,
	// ensuring headers and footers remain visible throughout. Styling rules intended for print layout
	// will be applied when rendering the repeated sections. The default value is false.
	RepeatTableHeaderFooter bool `wire:"repeatTableHeaderFooter"`
	// A flag indicating if background graphics are printed by HTML to PDF converter. The default is
	// true.
	PrintBackgrounds bool `wire:"printBackgrounds"`
	// A flag indicating if the generated PDF document will have an outline with bookmarks created from
	// HTML heading elements (H1 to H6) or from any element marked with the data-heading attribute. Any
	// element can become a bookmark with data-heading set to a level from 1 to 6 (for example
	// data-heading="2"), the bookmark title is taken from the data-heading-text attribute when present
	// otherwise from the element text. A real heading can be excluded with data-heading="false". The
	// custom data-heading attribute is honored only in custom mode when UseBrowserOutlineMode is
	// false. The default is false.
	GenerateDocumentOutline bool `wire:"generateDocumentOutline"`
	// The CSS selectors of the elements that become bookmarks of the document outline, one selector
	// for each level: the first selector gives the level 1 bookmarks, the second one the level 2
	// bookmarks and so on, up to level 6. When this property is set the H1 to H6 headings and the
	// data-heading attribute no longer select the bookmarks, an element still being excluded with
	// data-heading="false" and its title still being taken from data-heading-text when present. The
	// selectors are honored in custom mode when UseBrowserOutlineMode is false. The default is null,
	// the bookmarks being created from the headings of the document.
	OutlineHeadingSelectors []string `wire:"outlineHeadingSelectors"`
	// A flag indicating if the document outline is created in browser mode. The custom data-heading,
	// data-heading-text and data-heading="false" attributes and the OutlineHeadingSelectors are
	// honored only in custom mode. In browser mode only the standard H1 to H6 heading elements are
	// used. The default is false.
	UseBrowserOutlineMode bool `wire:"useBrowserOutlineMode"`
	// A flag indicating if a table of contents is automatically generated in the PDF document from
	// HTML heading elements (H1 to H6) or from any element marked with the data-heading attribute. The
	// table of contents appearance and behavior are controlled by the options exposed through the
	// TableOfContents property. The default is false.
	GenerateTableOfContents bool `wire:"generateTableOfContents"`
	// The table of contents options controlling the title, style, page numbers, inline placement and
	// creation mode. To enable the creation of the table of contents from HTML heading elements or
	// data-heading elements, set the GenerateTableOfContents property to true.
	TableOfContents *TableOfContentsOptions `wire:"tableOfContents"`
	// Gets or sets a value indicating whether HTML form controls are converted into interactive PDF
	// form fields.
	GeneratePdfFormFields bool `wire:"generatePdfFormFields"`
	// Gets the options used to convert HTML form controls into interactive PDF form fields.
	PdfFormOptions *PdfFormOptions `wire:"pdfFormOptions"`
	// The bookmarks added to the outline of the generated document, after the bookmarks created from
	// the headings of the HTML document. The page numbers refer to the pages of the generated
	// document, including the pages of the table of contents and of the PDF documents added before the
	// HTML content, and the location in a page is given from the top left corner of the page.
	Bookmarks *PdfBookmarkCollection `wire:"bookmarks"`
	// The action executed by the viewer when the generated document is opened: go to a page at a given
	// location and zoom, go to a named destination, run JavaScript, a viewer action or open a web
	// address. When null, the document has no open action. The default is null.
	OpenAction PdfFieldAction `wire:"openAction"`
	// StartPdfs holds the PDF documents inserted before the converted content (AddStartPdf).
	StartPdfs [][]byte `wire:"startPdfs"`
	// EndPdfs holds the PDF documents appended after the converted content (AddEndPdf).
	EndPdfs [][]byte `wire:"endPdfs"`
	// HtmlTemplates holds the HTML templates stamped on the produced pages (AddHtmlTemplate).
	HtmlTemplates []*PdfHtmlTemplate `wire:"htmlTemplates"`
	// FileAttachments holds the files attached to the produced document (AddFileAttachment).
	FileAttachments []*PdfFileAttachment `wire:"fileAttachments"`
	// ElectronicInvoice is the electronic invoice embedded in the produced document (AddElectronicInvoice), or nil.
	ElectronicInvoice *ElectronicInvoice `wire:"electronicInvoice"`
	forced            map[string]bool
}

// NewPdfDocumentOptions creates a PdfDocumentOptions with the native default values.
func NewPdfDocumentOptions() *PdfDocumentOptions {
	v := &PdfDocumentOptions{}
	v.PdfStandard = PdfStandardNone
	v.PdfPageSize = PdfPageSizeA4
	v.PdfPageOrientation = PdfPageOrientationPortrait
	v.FirstPageTopMargin = -1
	v.PdfHtmlHeader = NewPdfHtmlHeaderFooter()
	v.PdfHtmlFooter = NewPdfHtmlHeaderFooter()
	v.PrintBackgrounds = true
	v.TableOfContents = NewTableOfContentsOptions()
	v.PdfFormOptions = NewPdfFormOptions()
	v.Bookmarks = NewPdfBookmarkCollection()
	v.forced = map[string]bool{}
	return v
}

// PdfDocumentTableOfContents: The table of contents of a document created from code. The headings
// of the HTML content added to the document (the H1 to H6 elements and the elements marked with the
// data-heading attribute) are listed with their page numbers on pages inserted at the beginning of
// the document when the document is saved, each entry linking to its heading.
type PdfDocumentTableOfContents struct {
	// A flag indicating whether the table of contents is generated when the document is saved. By
	// default this property is false.
	Enabled bool `wire:"enabled"`
	// The table of contents title.
	Title string `wire:"title"`
	// The CSS selectors of the elements of the HTML content that become entries of the table of
	// contents, one selector for each level: the first selector gives the level 1 entries, the second
	// one the level 2 entries and so on, up to level 6. When this property is set the H1 to H6
	// headings and the data-heading attribute no longer select the entries, an element still being
	// excluded with data-heading="false" and its title still being taken from data-heading-text when
	// present. The default is null, the entries being created from the headings of the HTML content.
	HeadingSelectors []string `wire:"headingSelectors"`
	// A flag indicating if the table of contents includes page numbers for entries. By default this
	// property is true.
	ShowPageNumbers bool `wire:"showPageNumbers"`
	// Controls if the table of contents pages are counted in the page numbers displayed in the table
	// of contents. The default value is true.
	CountTocPages bool `wire:"countTocPages"`
	// An offset to be applied to all the page numbers displayed in the table of contents. By default
	// this property is 0.
	PageNumbersOffset int `wire:"pageNumbersOffset"`
	// Gets or sets the default regular font used for page numbers. If not set, a default regular font
	// will be used.
	PageNumbersFont *PdfBaseFont `wire:"pageNumbersFont"`
	// Gets or sets the default bold font used for page numbers. If not set but PageNumbersFont is set,
	// that font will be used as a fallback. If PageNumbersFont is not set either, a default bold font
	// will be used.
	PageNumbersBoldFont *PdfBaseFont `wire:"pageNumbersBoldFont"`
	// Gets or sets the default italic font used for page numbers. If not set but PageNumbersFont is
	// set, that font will be used as a fallback. If PageNumbersFont is not set either, a default
	// italic font will be used.
	PageNumbersItalicFont *PdfBaseFont `wire:"pageNumbersItalicFont"`
	// Gets or sets the default bold italic font used for page numbers. If not set but PageNumbersFont
	// is set, that font will be used as a fallback. If PageNumbersFont is not set either, a default
	// bold italic font will be used.
	PageNumbersBoldItalicFont *PdfBaseFont `wire:"pageNumbersBoldItalicFont"`
	// The table of contents CSS style. The default style can be replaced with a style for the
	// html-to-pdf-toc element, its toc-title, level-N, toc-link, toc-link-level-N and page-link
	// classes.
	Style string `wire:"style"`
}

// NewPdfDocumentTableOfContents creates a PdfDocumentTableOfContents with the native default values.
func NewPdfDocumentTableOfContents() *PdfDocumentTableOfContents {
	v := &PdfDocumentTableOfContents{}
	v.Title = "Table of Contents"
	v.ShowPageNumbers = true
	v.CountTocPages = true
	v.Style = `#html-to-pdf-toc {
    font-family: Arial, sans-serif;
    margin: 0px;
    padding: 10px;
    box-sizing: border-box;
    background-color: #FFFFFF;
    width: 100%;
    position: relative;
    display : block;
    z-index: 100;
    opacity: 1;

    /* uncomment the lines below to force PDF page breaks before and after inline TOC */
    /*page-break-after : always;
    page-break-before : always;*/

    /* uncomment the line below for RTL table of contents*/
    /*direction : rtl;*/
}

/* TOC title style */
#html-to-pdf-toc .toc-title {
    font-size: 22px;
    font-weight: bold;
    margin-bottom: 15px;
    color: #444444;
    text-align: center;
}

/* Common style for all TOC entries text */
#html-to-pdf-toc li .toc-link {
    order: 1;
	text-decoration: none;
	color: inherit;
	padding: 0px;
	margin: 0px;
}

/* Level specific style for TOC entries text */

#html-to-pdf-toc li .toc-link-level-1 {
    font-weight: bold;
    font-size: 18px;
    color: #111111;
}

#html-to-pdf-toc li .toc-link-level-2 {
    font-weight: bold;
    font-size: 16px;
    color: #222222;
}

#html-to-pdf-toc li .toc-link-level-3 {
    font-weight: bold;
    font-size: 14px;
    color: #333333;
}

#html-to-pdf-toc li .toc-link-level-4 {
    font-weight: normal;
    font-size: 12px;
    color: #333333;
}

#html-to-pdf-toc li .toc-link-level-5 {
    font-weight: normal;
    font-size: 11px;
    color: #333333;
    font-style: italic;
}

#html-to-pdf-toc li .toc-link-level-6 {
    font-weight: normal;
    font-size: 10px;
    color: #333333;
    font-style: italic;
}

/* Common style for all page numbers */
#html-to-pdf-toc li .page-link {
    order: 3;
    font-family: Arial, sans-serif;
    font-size: 16px;
	font-weight: bold;
    font-style: normal;
    text-decoration: none;
	padding: 0px;
	margin: 0px;
    color: #111111;
}

/* Style for space between entry text and page number */ 
#html-to-pdf-toc li::after {
	flex-grow: 1;
	order: 2;
	content: "";
	height: 1em;
    /* comment the line below to remove the dotted line from TOC */
	border-bottom: 2px dotted lightgray;
}

#html-to-pdf-toc ul {
    list-style-type: none; 
	padding: 0px;
}

/* Common style for all TOC entries*/
#html-to-pdf-toc li {
	font-size: 14px;
    display: flex;
    align-items: center;
	padding: 0px;
	margin: 0px;
}

/* Level specific style for TOC entries */

#html-to-pdf-toc ul li.level-1 {    
    margin-bottom: 10px;
    margin-inline-start: 0px;    
}

#html-to-pdf-toc ul li.level-2 {
    margin-bottom: 8px;
    margin-inline-start: 20px;
}

#html-to-pdf-toc ul li.level-3 {
    margin-bottom: 6px;
    margin-inline-start: 40px;
}

#html-to-pdf-toc ul li.level-4 {
    margin-bottom: 4px;
    margin-inline-start: 60px;
}

#html-to-pdf-toc ul li.level-5 {
    margin-bottom: 2px;
    margin-inline-start: 80px;
}

#html-to-pdf-toc ul li.level-6 {
    margin-bottom: 2px;
    margin-inline-start: 100px;
}`
	return v
}

// PdfEllipseElement: Defines an ellipse drawn in a PDF document, inscribed within an axis-aligned
// bounding rectangle before any rotation is applied. The coordinates are in points and relative to
// the top left corner of the content area of the page in a document, of the page in an edited
// document or of the template.
type PdfEllipseElement struct {
	// The X position of the bounding rectangle from the top-left corner of the page in points.
	X float32 `wire:"x"`
	// The Y position of the bounding rectangle from the top-left corner of the page in points.
	Y float32 `wire:"y"`
	// The width of the bounding rectangle in points. The horizontal axis of the ellipse equals this
	// value.
	Width float32 `wire:"width"`
	// The height of the bounding rectangle in points. The vertical axis of the ellipse equals this
	// value.
	Height float32 `wire:"height"`
	// The stroke style for the ellipse outline, including width and dash pattern.
	Border *PdfLineStyle `wire:"border"`
	// The fill color of the ellipse. When null the ellipse is only stroked.
	FillColor PdfColor `wire:"fillColor"`
	// A gradient painted inside the ellipse instead of FillColor. When null the fill color is used.
	GradientFill *PdfGradientFill `wire:"gradientFill"`
	// The border color of the ellipse. When null the ellipse is only filled.
	BorderColor PdfColor `wire:"borderColor"`
	// The opacity of the ellipse fill in the range 0..1. The default value is 1 which produces a fully
	// opaque fill.
	FillOpacity float32 `wire:"fillOpacity"`
	// The opacity of the ellipse border in the range 0..1. The default value is 1 which produces a
	// fully opaque border.
	BorderOpacity float32 `wire:"borderOpacity"`
	// The rotation angle in degrees applied to the ellipse. Positive values rotate counter-clockwise.
	// The default value is 0 which produces no rotation.
	RotationDegrees float32 `wire:"rotationDegrees"`
	// The pivot point used when rotating this ellipse. The pivot is interpreted on the bounding
	// rectangle of the ellipse. The default value is TopLeft.
	RotationPivot PdfRotationPivot `wire:"rotationPivot"`
	// Accessibility metadata used when the host PdfDocument is tagged. The default structure type for
	// an ellipse is Artifact, marking it as decorative graphic excluded from the structure tree.
	Accessibility *PdfAccessibilityProperties `wire:"accessibility"`
}

// NewPdfEllipseElement creates a PdfEllipseElement with the native default values.
func NewPdfEllipseElement() *PdfEllipseElement {
	v := &PdfEllipseElement{}
	v.Border = NewPdfLineStyle()
	v.FillColor = PdfColorNone
	v.BorderColor = PdfColorBlack
	v.FillOpacity = 1
	v.BorderOpacity = 1
	v.RotationPivot = PdfRotationPivotTopLeft
	v.Accessibility = NewPdfAccessibilityProperties()
	return v
}

// NewPdfEllipseElementAt initializes a new instance of the PdfEllipseElement class with the
// specified bounding rectangle.
func NewPdfEllipseElementAt(x float32, y float32, width float32, height float32) *PdfEllipseElement {
	v := NewPdfEllipseElement()
	v.X = x
	v.Y = y
	v.Width = width
	v.Height = height
	return v
}

// PdfExcelElement: An Excel workbook rendered in the pages of a PDF document being created. The
// content starts at a position in the current page and flows to as many new pages as it needs, laid
// out inside the margins of the PDF document, and keeps the formatting, the images and the shapes
// of the worksheets.
type PdfExcelElement struct {
	excelData []byte `wire:"excelData"`
	// The X position where the content starts, in points and relative to the top left corner of the
	// content area of the current page, inside the margins. The content keeps this left offset on the
	// next pages.
	X float32 `wire:"x"`
	// The Y position where the content starts, in points and relative to the top left corner of the
	// content area of the current page, inside the margins. On the next pages the content starts at
	// the top margin.
	Y float32 `wire:"y"`
	// The width of the content in points, or 0 to extend it to the right margin of the page.
	Width float32 `wire:"width"`
	// True to scale down the content as much as needed to show entirely an element wider than the
	// content area, such as a picture, which also makes the rest of the content smaller; false to keep
	// the content at its size, with the part beyond the right edge of the content area cut off. The
	// worksheets take the width of the content area, so the option matters only for such elements. The
	// default is true.
	FitWideContentToPage bool `wire:"fitWideContentToPage"`
	// The zoom of the rendered content in percents, from 10 to 200. The default is 100.
	Zoom float64 `wire:"zoom"`
	// True to keep the column widths of the worksheets, when the content of a cell can be clipped by a
	// narrow column; false to adjust the columns to the width of the content, when the drawings of the
	// worksheet may not align with the cells. The default is true.
	KeepColumnWidths bool `wire:"keepColumnWidths"`
	// True to keep the row heights of the worksheets; false to adjust the rows to the height of the
	// content, when the drawings of the worksheet may not align with the cells. The default is true.
	KeepRowHeights bool `wire:"keepRowHeights"`
	// True to render only the first worksheet of the workbook. The default is false.
	ConvertOnlyFirstWorksheet bool `wire:"convertOnlyFirstWorksheet"`
	// True to start each worksheet on a new page. The default is true.
	PageBreakBetweenWorksheets bool `wire:"pageBreakBetweenWorksheets"`
	// True to render the title of each worksheet above its content. The default is true.
	DisplayWorksheetTitle bool `wire:"displayWorksheetTitle"`
	// Whether the print settings of the worksheets are applied: the print area, the manual page breaks
	// and the rows repeated at the top of each page. The default is true.
	UsePrintSettingsFromExcel bool `wire:"usePrintSettingsFromExcel"`
	// Whether the worksheets are laid out as they are printed: with the columns at their widths in the
	// workbook and at the print scale of the worksheet. The columns that do not fit on a page continue
	// on the next pages. The default is false.
	UsePrintLayoutFromExcel bool `wire:"usePrintLayoutFromExcel"`
	// Whether the formulas that have a value stored in the workbook are calculated again during the
	// conversion. This is normally not needed. Set it for a workbook saved with values that are out of
	// date or to have the functions that give the current date and time show the time of the
	// conversion. The default is false.
	RecalculateFormulas bool `wire:"recalculateFormulas"`
	// Gets or sets the password to open the Excel workbook, when the workbook is protected with a
	// password.
	OpenPassword string `wire:"openPassword"`
	// The TrueType or OpenType font files made available to the content, in addition to the fonts
	// installed on the machine; a font file provides the family it is named after, so it also takes
	// the place of a font of that name that is not installed.
	FontFiles []string `wire:"fontFiles,fontfiles"`
	// The TrueType or OpenType font files used for the characters that the fonts of the content do not
	// provide, such as the fonts of other scripts.
	FallbackFontFiles []string `wire:"fallbackFontFiles,fontfiles"`
}

func newPdfExcelElement() *PdfExcelElement {
	v := &PdfExcelElement{}
	v.FitWideContentToPage = true
	v.Zoom = 100
	v.KeepColumnWidths = true
	v.KeepRowHeights = true
	v.PageBreakBetweenWorksheets = true
	v.DisplayWorksheetTitle = true
	v.UsePrintSettingsFromExcel = true
	return v
}

// PdfFileAttachment: Represents a file attached to a PDF document. The attachment is added to the
// document's Attachments panel in PDF viewers. To also display a clickable icon on a specific page,
// use PdfFileAttachmentAnnotation instead. Use one of the static factory methods (FromBytes,
// FromFile, FromExternalPath, FromUrl) to create an instance, then pass it to AddFileAttachment on
// the document, editor, merger or HTML to PDF document options.
type PdfFileAttachment struct {
	// File name shown in the Attachments panel, including extension (for example, "invoice.xml").
	// Ignored for URL attachments.
	FileName string `wire:"fileName"`
	// Optional MIME type of the file (for example, "application/xml", "text/csv"). Helps PDF viewers
	// select the correct application when opening the attachment.
	MimeType string `wire:"mimeType"`
	// Optional description displayed next to the file name in the Attachments panel.
	Description string `wire:"description"`
	// Relationship between the attached file and the PDF document. Required for PDF/A-3 and PDF/A-4f
	// compliance, ignored for other standards. Default is Unspecified.
	Relationship PdfAttachmentRelationship `wire:"relationship"`
	// Data holds the attached bytes.
	Data []byte `wire:"dataBase64"`
}

// NewPdfFileAttachment creates a PdfFileAttachment with the native default values.
func NewPdfFileAttachment() *PdfFileAttachment {
	v := &PdfFileAttachment{}
	v.Relationship = PdfAttachmentRelationshipUnspecified
	return v
}

// PdfFileAttachmentAnnotation: Represents a file attachment displayed as a clickable icon on a
// specific page of the PDF. Clicking the icon opens or extracts the attached file. The file is also
// listed in the Attachments panel when AddToAttachmentsPanel is true. Use one of the static factory
// methods (FromBytes, FromFile, FromExternalPath, FromUrl) to create an instance, then pass it to
// AddFileAttachmentAnnotation on the document, the editor or the merger.
type PdfFileAttachmentAnnotation struct {
	// File name shown in the Attachments panel, including extension (for example, "invoice.xml").
	// Ignored for URL attachments.
	FileName string `wire:"fileName"`
	// Optional MIME type of the file (for example, "application/xml").
	MimeType string `wire:"mimeType"`
	// Optional description displayed in the Attachments panel.
	Description string `wire:"description"`
	// 1-based page number on which the attachment icon is placed.
	PageNumber int `wire:"pageNumber"`
	// The X coordinate of the annotation icon's top-left corner, in points, measured from the left
	// edge of the page content area.
	X float32 `wire:"x"`
	// The Y coordinate of the annotation icon's top-left corner, in points, measured from the top of
	// the page content area.
	Y float32 `wire:"y"`
	// Width of the icon, in points. Default is 24.
	Width float32 `wire:"width"`
	// Height of the icon, in points. Default is 24.
	Height float32 `wire:"height"`
	// Tooltip shown when the mouse hovers over the icon.
	TooltipText string `wire:"tooltipText"`
	// Icon used for the attachment annotation. Default is Paperclip.
	Icon PdfAttachmentIcon `wire:"icon"`
	// The color of the icon, or null for the default color of the viewer.
	IconColor PdfColor `wire:"iconColor"`
	// Relationship between the attached file and the PDF document. Required for PDF/A-3 and PDF/A-4f
	// compliance, ignored for other standards. Default is Unspecified.
	Relationship PdfAttachmentRelationship `wire:"relationship"`
	// When true, the file is also listed in the Attachments panel of the viewer, besides the
	// annotation in the page. Default is false.
	AddToAttachmentsPanel bool `wire:"addToAttachmentsPanel"`
	// Data holds the attached bytes.
	Data []byte `wire:"dataBase64"`
}

// NewPdfFileAttachmentAnnotation creates a PdfFileAttachmentAnnotation with the native default values.
func NewPdfFileAttachmentAnnotation() *PdfFileAttachmentAnnotation {
	v := &PdfFileAttachmentAnnotation{}
	v.PageNumber = 1
	v.Width = 24
	v.Height = 24
	v.Icon = PdfAttachmentIconPaperclip
	v.IconColor = PdfColorNone
	v.Relationship = PdfAttachmentRelationshipUnspecified
	return v
}

// PdfFormField: The base class of the interactive form fields created from code: text fields, check
// boxes, radio button groups, combo boxes, list boxes and push buttons. The field name must be
// unique in the document. A dot in the name creates a hierarchy, for example "address.city".
type PdfFormField struct {
	// The name of the field, unique in the document.
	Name string `wire:"name"`
	// The description of the field shown by PDF viewers as a tooltip and read by assistive technology.
	// The field name is used when it is not set.
	Description string `wire:"description"`
	// The name used for the field when the form data is exported. The field name is used when it is
	// not set.
	MappingName string `wire:"mappingName"`
	// A flag indicating if the user cannot change the value of the field. The default value is false.
	ReadOnly bool `wire:"readOnly"`
	// A flag indicating if the field must have a value when the form is submitted. The default value
	// is false.
	Required bool `wire:"required"`
	// A flag indicating if the value of the field is included when the form is submitted. The default
	// value is true.
	Exportable bool `wire:"exportable"`
	// The actions performed by the PDF viewer on the events of the field.
	Actions *PdfFormFieldActions `wire:"actions"`
}

func newPdfFormField() *PdfFormField {
	v := &PdfFormField{}
	v.Exportable = true
	v.Actions = NewPdfFormFieldActions()
	return v
}

// PdfFormFieldActions: The actions performed by the PDF viewer on the events of a form field. Each
// property holds the action performed on one event, or null when nothing is performed. The
// keystroke, format, validate and calculate events accept only JavaScript actions.
type PdfFormFieldActions struct {
	// The action performed when the field is activated, usually by a mouse click.
	Activate PdfFieldAction `wire:"activate"`
	// The action performed when the mouse button is pressed inside the field.
	MouseDown PdfFieldAction `wire:"mouseDown"`
	// The action performed when the mouse button is released inside the field.
	MouseUp PdfFieldAction `wire:"mouseUp"`
	// The action performed when the mouse cursor enters the field.
	MouseEnter PdfFieldAction `wire:"mouseEnter"`
	// The action performed when the mouse cursor leaves the field.
	MouseExit PdfFieldAction `wire:"mouseExit"`
	// The action performed when the field receives the input focus.
	Focus PdfFieldAction `wire:"focus"`
	// The action performed when the field loses the input focus.
	Blur PdfFieldAction `wire:"blur"`
	// The JavaScript run when the user types in a text field or changes the selection of a choice
	// field.
	Keystroke *PdfJavaScriptAction `wire:"keystroke"`
	// The JavaScript run to format the value of the field before it is displayed.
	Format *PdfJavaScriptAction `wire:"format"`
	// The JavaScript run to validate the value of the field when it changes.
	Validate *PdfJavaScriptAction `wire:"validate"`
	// The JavaScript run to recalculate the value of the field when the value of another field
	// changes.
	Calculate *PdfJavaScriptAction `wire:"calculate"`
}

// NewPdfFormFieldActions creates a PdfFormFieldActions with the native default values.
func NewPdfFormFieldActions() *PdfFormFieldActions {
	v := &PdfFormFieldActions{}
	return v
}

// PdfFormFieldInfo: The description of a form field read from an existing document: its type,
// current value, options and placements in the pages.
type PdfFormFieldInfo struct {
	// The fully qualified name of the field.
	Name string `wire:"name"`
	// The type of the field.
	Type PdfFormFieldType `wire:"type"`
	// The current value of the field: the text of a text field, the export value of the selected
	// option, check box or radio button, or "Off" for a check box or radio button group without a
	// selection. An empty text when the field has no value.
	Value string `wire:"value"`
	// The export values of all the selected options of a list box that allows several selections.
	Values []string `wire:"values"`
	// The description of the field shown by PDF viewers as a tooltip, or null when it is not set.
	Description string `wire:"description"`
	// The name used for the field when the form data is exported, or null when it is not set.
	MappingName string `wire:"mappingName"`
	// A flag indicating if the user cannot change the value of the field.
	ReadOnly bool `wire:"readOnly"`
	// A flag indicating if the field must have a value when the form is submitted.
	Required bool `wire:"required"`
	// A flag indicating if the value of the field is included when the form is submitted.
	Exportable bool `wire:"exportable"`
	// A flag indicating if a text field accepts several lines of text.
	Multiline bool `wire:"multiline"`
	// A flag indicating if a text field displays the typed characters as asterisks.
	Password bool `wire:"password"`
	// The maximum number of characters of a text field, or 0 for no limit.
	MaxLength int `wire:"maxLength"`
	// A flag indicating if a list box allows several selections or a combo box allows a typed value.
	MultiSelect bool `wire:"multiSelect"`
	// A flag indicating if the user can type a value in a combo box that is not in its options.
	Editable bool `wire:"editable"`
	// The options of a combo box or list box.
	Options []*PdfChoiceOption `wire:"options"`
	// The values a check box or radio button group can take when selected.
	ExportValues []string `wire:"exportValues"`
	// The placements of the field in the pages of the document.
	Widgets []*PdfFormFieldWidgetInfo `wire:"widgets"`
}

// NewPdfFormFieldInfo creates a PdfFormFieldInfo with the native default values.
func NewPdfFormFieldInfo() *PdfFormFieldInfo {
	v := &PdfFormFieldInfo{}
	return v
}

// PdfFormFieldWidgetInfo: The placement of a form field in a page. A field with several placements,
// such as a radio button group, has one placement for each button.
type PdfFormFieldWidgetInfo struct {
	// The 1-based number of the page where the field is placed.
	PageNumber int `wire:"pageNumber"`
	// The rectangle of the field in the page, in points from the top left corner of the page.
	Bounds PdfRectangleF `wire:"bounds"`
	// For a check box or a radio button, the value of the field when this placement is selected,
	// otherwise null.
	ExportValue string `wire:"exportValue"`
}

// NewPdfFormFieldWidgetInfo creates a PdfFormFieldWidgetInfo with the native default values.
func NewPdfFormFieldWidgetInfo() *PdfFormFieldWidgetInfo {
	v := &PdfFormFieldWidgetInfo{}
	return v
}

// PdfFormOptions: Specifies options for converting HTML form controls into interactive PDF form
// fields.
type PdfFormOptions struct {
	// Gets or sets how PDF field names are generated from HTML form controls.
	FieldNamingMode PdfFieldNamingMode `wire:"fieldNamingMode"`
	// Gets or sets a value indicating whether PDF actions are attached to generated PDF buttons.
	EnableButtonActions bool `wire:"enableButtonActions"`
	// Gets or sets a value indicating whether HTML submit buttons are mapped to PDF submit actions.
	MapHtmlSubmitButtonsToPdfActions bool `wire:"mapHtmlSubmitButtonsToPdfActions"`
	// Gets or sets a value indicating whether HTML reset buttons are mapped to PDF reset actions.
	MapHtmlResetButtonsToPdfActions bool `wire:"mapHtmlResetButtonsToPdfActions"`
	// Gets or sets a value indicating whether submit buttons include only fields that belong to the
	// same HTML form.
	SubmitOnlyFieldsFromButtonForm bool `wire:"submitOnlyFieldsFromButtonForm"`
	// Gets or sets a value indicating whether reset buttons affect only fields that belong to the same
	// HTML form.
	ResetOnlyFieldsFromButtonForm bool `wire:"resetOnlyFieldsFromButtonForm"`
	// Gets or sets a value indicating whether disabled HTML fields are excluded from submit actions.
	ExcludeDisabledFieldsFromSubmit bool `wire:"excludeDisabledFieldsFromSubmit"`
	// Gets or sets a value indicating whether read-only fields are included in submit actions.
	IncludeReadOnlyFieldsInSubmit bool `wire:"includeReadOnlyFieldsInSubmit"`
	// Gets or sets a value indicating whether HTML required fields are also marked as required in the
	// generated PDF fields.
	ApplyRequiredAsPdfRequiredFlag bool `wire:"applyRequiredAsPdfRequiredFlag"`
	// Gets or sets how submit actions are generated for HTML submit buttons.
	SubmitBehavior PdfSubmitBehavior `wire:"submitBehavior"`
	// Gets or sets the format used when generated submit buttons submit form data.
	SubmitFormat PdfSubmitFormat `wire:"submitFormat"`
	// Gets or sets how HTML validation metadata is mapped to PDF behavior.
	ValidationBehavior PdfValidationBehavior `wire:"validationBehavior"`
	// Gets or sets a value indicating whether form fields from iframes are converted to interactive
	// PDF form fields The default value is.
	IncludeIFrameFields bool `wire:"includeIFrameFields"`
	// Gets or sets the CSS selector of the HTML form controls that are not converted to PDF form
	// fields. The matching controls are rendered as they appear in the page. If or empty, all the form
	// controls are converted.
	ExcludedFieldsSelector string `wire:"excludedFieldsSelector"`
	// Gets or sets the default regular font used for interactive PDF form fields. If not set,
	// Helvetica will be used.
	FormFieldFont *PdfBaseFont `wire:"formFieldFont"`
	// Gets or sets the default bold font used for interactive PDF form fields. If not set but
	// FormFieldFont is set, that font will be used as a fallback. If FormFieldFont is not set either,
	// a default bold font will be used.
	FormFieldBoldFont *PdfBaseFont `wire:"formFieldBoldFont"`
	// Gets or sets the default italic font used for interactive PDF form fields. If not set but
	// FormFieldFont is set, that font will be used as a fallback. If FormFieldFont is not set either,
	// a default italic font will be used.
	FormFieldItalicFont *PdfBaseFont `wire:"formFieldItalicFont"`
	// Gets or sets the default bold italic font used for interactive PDF form fields. If not set but
	// FormFieldFont is set, that font will be used as a fallback. If FormFieldFont is not set either,
	// a default bold italic font will be used.
	FormFieldBoldItalicFont *PdfBaseFont `wire:"formFieldBoldItalicFont"`
}

// NewPdfFormOptions creates a PdfFormOptions with the native default values.
func NewPdfFormOptions() *PdfFormOptions {
	v := &PdfFormOptions{}
	v.FieldNamingMode = PdfFieldNamingModePreserveHtmlNamesWhenSafe
	v.EnableButtonActions = true
	v.MapHtmlSubmitButtonsToPdfActions = true
	v.MapHtmlResetButtonsToPdfActions = true
	v.SubmitOnlyFieldsFromButtonForm = true
	v.ResetOnlyFieldsFromButtonForm = true
	v.ExcludeDisabledFieldsFromSubmit = true
	v.IncludeReadOnlyFieldsInSubmit = true
	v.ApplyRequiredAsPdfRequiredFlag = true
	v.SubmitBehavior = PdfSubmitBehaviorNativePdfAction
	v.SubmitFormat = PdfSubmitFormatHtml
	v.ValidationBehavior = PdfValidationBehaviorNone
	v.IncludeIFrameFields = true
	return v
}

// PdfGoToNamedDestinationAction: An action that displays a named destination of the document.
type PdfGoToNamedDestinationAction struct {
	// The name of the destination.
	DestinationName string `wire:"destinationName"`
	// Next is the action run after this one, or nil.
	Next PdfFieldAction `wire:"next"`
}

func newPdfGoToNamedDestinationAction() *PdfGoToNamedDestinationAction {
	v := &PdfGoToNamedDestinationAction{}
	return v
}

func (v *PdfGoToNamedDestinationAction) actionNext() *PdfFieldAction { return &v.Next }

// NewPdfGoToNamedDestinationAction creates an action that displays a named destination.
func NewPdfGoToNamedDestinationAction(destinationName string) *PdfGoToNamedDestinationAction {
	v := newPdfGoToNamedDestinationAction()
	v.DestinationName = destinationName
	return v
}

// PdfGoToPageAction: An action that displays a page of the document.
type PdfGoToPageAction struct {
	// The 1-based number of the page to display.
	PageNumber int `wire:"pageNumber"`
	// The location and zoom displayed on the page.
	Location *PdfLinkPageLocation `wire:"location"`
	// Next is the action run after this one, or nil.
	Next PdfFieldAction `wire:"next"`
}

func newPdfGoToPageAction() *PdfGoToPageAction {
	v := &PdfGoToPageAction{}
	return v
}

func (v *PdfGoToPageAction) actionNext() *PdfFieldAction { return &v.Next }

// NewPdfGoToPageAction creates an action that displays a page of the document.
func NewPdfGoToPageAction(pageNumber int, location *PdfLinkPageLocation) *PdfGoToPageAction {
	v := newPdfGoToPageAction()
	v.PageNumber = pageNumber
	v.Location = location
	return v
}

// PdfGradientFill: A fill that changes smoothly from one color to another across the bounds of a
// shape. When set on a shape it replaces its fill color.
type PdfGradientFill struct {
	// The color at the start of the gradient.
	StartColor PdfColor `wire:"startColor"`
	// The color at the end of the gradient.
	EndColor PdfColor `wire:"endColor"`
	// The direction of the gradient across the shape. The default value is Vertical.
	Direction PdfGradientDirection `wire:"direction"`
}

func newPdfGradientFill() *PdfGradientFill {
	v := &PdfGradientFill{}
	v.StartColor = PdfColorNone
	v.EndColor = PdfColorNone
	return v
}

// NewPdfGradientFill creates a gradient between two colors.
func NewPdfGradientFill(startColor PdfColor, endColor PdfColor, direction PdfGradientDirection) *PdfGradientFill {
	v := newPdfGradientFill()
	v.StartColor = startColor
	v.EndColor = endColor
	v.Direction = direction
	return v
}

// PdfHideFieldsAction: An action that hides or shows form fields.
type PdfHideFieldsAction struct {
	// The names of the fields.
	FieldNames []string `wire:"fieldNames"`
	// True when the fields are hidden, false when they are shown.
	Hide bool `wire:"hide"`
	// Next is the action run after this one, or nil.
	Next PdfFieldAction `wire:"next"`
}

func newPdfHideFieldsAction() *PdfHideFieldsAction {
	v := &PdfHideFieldsAction{}
	return v
}

func (v *PdfHideFieldsAction) actionNext() *PdfFieldAction { return &v.Next }

// NewPdfHideFieldsAction creates an action that hides or shows form fields.
func NewPdfHideFieldsAction(fieldNames []string, hide bool) *PdfHideFieldsAction {
	v := newPdfHideFieldsAction()
	v.FieldNames = fieldNames
	v.Hide = hide
	return v
}

// PdfHtmlElement: HTML content rendered in the pages of a document. In a document being created the
// content starts at a position in the current page and flows to as many new pages as it needs, laid
// out inside the margins of the document. In an edited document the content starts at a position in
// a page and continues on the following pages or on pages inserted after it, between the
// continuation margins of the element. The conversion is controlled by the converter exposed by
// Converter, whose page size and margins are taken from the document.
type PdfHtmlElement struct {
	html          string `wire:"html"`
	htmlBaseUrl   string `wire:"htmlBaseUrl"`
	htmlSourceUrl string `wire:"htmlSourceUrl"`
	// The X position where the HTML content starts, in points and relative to the top left corner of
	// the content area of the current page, inside the margins, or to the top left corner of the page
	// in a PdfEditor. The content keeps this left offset on the next pages.
	X float32 `wire:"x"`
	// The Y position where the HTML content starts, in points and relative to the top left corner of
	// the content area of the current page, inside the margins, or to the top left corner of the page
	// in a PdfEditor. On the next pages the content starts at the top margin of the document, or at
	// ContinuationTopMargin in a PdfEditor.
	Y float32 `wire:"y"`
	// The width of the HTML content in points, or 0 to extend it to the right margin of the page, or
	// to the right edge of the page in a PdfEditor.
	Width float32 `wire:"width"`
	// In a PdfEditor, when true, the pages where the content continues are inserted after the page
	// where it starts, so the following pages of the document keep their content. When false, the
	// default, the content continues on the following pages of the document and new pages are added
	// only at its end. Has no effect in a PdfDocument.
	InsertContinuationPages bool `wire:"insertContinuationPages"`
	// In a PdfEditor, the distance in points from the top of the pages where the content continues to
	// the top of the continued content. Has no effect in a PdfDocument, where the top margin of the
	// document applies. The default value is 0.
	ContinuationTopMargin float32 `wire:"continuationTopMargin"`
	// In a PdfEditor, the distance in points from the bottom of the pages to the lowest point the
	// content can reach on each page, starting with the page where it starts. Has no effect in a
	// PdfDocument, where the bottom margin of the document applies. The default value is 0.
	ContinuationBottomMargin float32 `wire:"continuationBottomMargin"`
	// The converter that renders the HTML content: its browser, JavaScript, navigation, authentication
	// and layout settings apply to the rendering. The page size, the margins and the PDF standard of
	// its document options are set from the document when the element is added.
	Converter *HtmlToPdfConverter `wire:"converter,baseline"`
	// A CSS selector of the HTML elements whose positions in the document are reported in the render
	// information of the element, or null.
	HtmlElementsInfoSelector string `wire:"htmlElementsInfoSelector"`
}

func newPdfHtmlElement() *PdfHtmlElement {
	v := &PdfHtmlElement{}
	v.Converter = NewHtmlToPdfConverter()
	return v
}

// PdfHtmlHeaderFooter: A PDF Template can be used to repeat an HTML content in many PDF pages. The
// HTML can contain placeholders such as {page-number} and {total-pages} to be replaced when the PDF
// is generated. The HTML to PDF conversion features require installing the corresponding core
// runtime in addition to the core library. It is recommended to use at least the HTML to PDF
// Converter NuGet package (or a meta-package depending on it) which provides the correct
// dependencies for all the HTML conversion features in the core library.
type PdfHtmlHeaderFooter struct {
	// When true, the header is drawn inside the top margin of the document and the footer inside the
	// bottom margin; a margin smaller than its header or footer is enlarged to the height of the
	// header or footer. The default value is true.
	AutoResizePdfMargins bool `wire:"autoResizePdfMargins"`
	// If true, space is reserved on all pages regardless of header and footer visibility. This is the
	// default behavior. If false, space for the header or footer is reserved only on pages where they
	// are actually rendered; the other pages keep the margins of the document. It is ignored if
	// ShowOnlyInHtmlToPdfPages is explicitly set to false. The default value is true.
	ReserveSpaceAlways bool `wire:"reserveSpaceAlways"`
	// When set to true, the header or footer will reserve layout space on applicable pages as it would
	// be rendered, but will not render any visible content. This is useful when the actual content is
	// intended to be inserted in a later processing stage. The default value is false.
	DelayContentRendering bool `wire:"delayContentRendering"`
	// The properties inherited from PdfHtmlTemplate.
	PdfHtmlTemplate
}

// NewPdfHtmlHeaderFooter creates a PdfHtmlHeaderFooter with the native default values.
func NewPdfHtmlHeaderFooter() *PdfHtmlHeaderFooter {
	v := &PdfHtmlHeaderFooter{}
	v.PdfHtmlTemplate = *NewPdfHtmlTemplate()
	v.AutoResizePdfMargins = true
	v.ReserveSpaceAlways = true
	return v
}

// PdfHtmlImageElement: Represents HTML content rendered as an image in a PDF document. The HTML is
// converted to an image by the HTML to Image converter of the element, at the resolution given by
// the Resolution property, and the image is drawn at the size the HTML content has on screen, one
// CSS pixel being 0.75 points, scaled down when it is wider than the available width. The image
// keeps that size at any resolution, so a higher resolution gives a sharper image in the PDF
// document. An image taller than the space left on the page continues on the next pages by default.
// The element is rendered with AddHtmlImage in a document being created or with AddHtmlImage in an
// edited document.
type PdfHtmlImageElement struct {
	// The URL of the HTML document, or null when the element renders an HTML string.
	Url string `wire:"url"`
	// The HTML code to render, or null when the element renders the HTML document from a URL.
	Html string `wire:"html"`
	// The base URL of the HTML code, or null.
	BaseUrl string `wire:"baseUrl"`
	// The X position of the image, in points and relative to the top left corner of the content area
	// of the page, inside the margins of a document being created, or to the top left corner of the
	// page of an edited document. The image keeps this left offset on the next pages.
	X float32 `wire:"x"`
	// The Y position of the image, in points and relative to the top left corner of the content area
	// of the page, inside the margins of a document being created, or to the top left corner of the
	// page of an edited document. On the next pages the image continues from the top margin of the
	// document, or from ContinuationTopMargin in an edited document.
	Y float32 `wire:"y"`
	// The width of the image in points. When it is 0, the default, the image has the width of the HTML
	// content on screen, one CSS pixel being 0.75 points, and it is scaled down to the width available
	// from X to the right margin when it is wider than that.
	Width float32 `wire:"width"`
	// The maximum height of the image in points, or 0 for no limit. An image taller than this value is
	// scaled down to this height, keeping its aspect ratio.
	Height float32 `wire:"height"`
	// The horizontal alignment of the image in the content area of the page. When it is not None it
	// takes precedence over X.
	HorizontalAlign PdfElementHorizontalAlign `wire:"horizontalAlign"`
	// The opacity of the image, from 0 to 1. The default value is 1, fully opaque.
	Opacity float32 `wire:"opacity"`
	// When true, the default, an image taller than the space left on the page continues on the next
	// pages: the part that does not fit above the bottom margin is drawn on the following page from
	// the top margin, with the same horizontal position and width, and so on until the whole image is
	// drawn. When false the image is drawn on one page and the part outside the page is cut.
	ContinueOnNextPage bool `wire:"continueOnNextPage"`
	// In a PdfEditor, when true, the pages where the image continues are inserted after the page where
	// it starts, so the following pages of the document keep their content. When false, the default,
	// the image continues on the following pages of the document and new pages are added only at its
	// end. Has no effect in a PdfDocument, where the image continues on new pages.
	InsertContinuationPages bool `wire:"insertContinuationPages"`
	// In a PdfEditor, the distance in points from the top of the pages where the image continues to
	// the top of the continued image. Has no effect in a PdfDocument, where the top margin of the
	// document applies. The default value is 0.
	ContinuationTopMargin float32 `wire:"continuationTopMargin"`
	// In a PdfEditor, the distance in points from the bottom of the pages to the lowest point the
	// image can reach on each page, starting with the page where it starts. Has no effect in a
	// PdfDocument, where the bottom margin of the document applies. The default value is 0.
	ContinuationBottomMargin float32 `wire:"continuationBottomMargin"`
	// The resolution of the image in DPI, from 1 to 1200. The default value is 96, one image pixel for
	// each CSS pixel. The image has the same size in the PDF document at any resolution, so a higher
	// resolution gives a sharper image, with more pixels for the same content, at the cost of a larger
	// PDF file. The property is the Resolution property of the Converter.
	Resolution int `wire:"resolution"`
	// Accessibility metadata used when the host document is tagged. The default structure type of the
	// image is Figure and PDF/UA requires a non-empty AlternateText or ActualText. Set StructureType
	// to Artifact to mark a purely decorative image.
	Accessibility *PdfAccessibilityProperties `wire:"accessibility"`
	// The converter that renders the HTML content as an image: its viewer width, JavaScript,
	// navigation, authentication and resolution settings apply to the rendering. The converter is set
	// to capture the entire page and the image is cut at the height of the HTML content.
	Converter *HtmlToImageConverter `wire:"converter,baseline"`
}

func newPdfHtmlImageElement() *PdfHtmlImageElement {
	v := &PdfHtmlImageElement{}
	v.HorizontalAlign = PdfElementHorizontalAlignNone
	v.Opacity = 1
	v.ContinueOnNextPage = true
	v.Resolution = 96
	v.Accessibility = NewPdfAccessibilityProperties()
	v.Converter = NewHtmlToImageConverter()
	return v
}

// PdfHtmlTemplate: A PDF Template can be used to repeat HTML content on multiple PDF pages. The
// HTML content can contain placeholders such as {page_number} and {total_pages} to be replaced when
// generating the final PDF. The HTML to PDF conversion features require installing the
// corresponding core runtime in addition to the core library. It is recommended to use at least the
// HTML to PDF Converter NuGet package (or a meta-package depending on it) which provides the
// correct dependencies for all the HTML conversion features in the core library.
type PdfHtmlTemplate struct {
	// Gets or sets the X position of the template in the PDF pages relative to the top left of the
	// page. This property is ignored for header and footer templates.
	X int `wire:"x"`
	// Gets or sets the Y position of the template in the PDF pages relative to the top left of the
	// page. This property is ignored for header and footer templates.
	Y int `wire:"y"`
	// Gets or sets the width of the PDF template. This property is ignored for header and footer
	// templates because the width is determined from PDF page width.
	Width int `wire:"width"`
	// Gets or sets the height of the PDF template. It is used together with AutoSizeContentHeight
	// property to determine the destination height of the template in PDF page. When it is set with a
	// positive value, it gives the template height if AutoSizeContentHeight is false or if
	// AutoSizeContentHeight is true and FitHeight is also true. When it is set to a 0 or a negative
	// value and the AutoSizeContentHeight is true, the PDF template height is auto determined based on
	// the HTML content height. The default value is 0.
	Height int `wire:"height"`
	// Gets or sets the maximum height of the PDF template. This property is used when
	// AutoSizeContentHeight is true to limit the height of the HTML content. The default value is
	// 24000.
	MaxContentHeight int `wire:"maxContentHeight"`
	// Gets or sets the minimum height of the PDF template. This property is used when
	// AutoSizeContentHeight is true to limit the height of the HTML content. The default value is 0.
	MinContentHeight int `wire:"minContentHeight"`
	// Allows the PDF template content height to be auto resized based on the rendered HTML content
	// height. The minimum and maximum heights are controlled by the MinContentHeight and
	// MaxContentHeight properties. When this property is false, the content height is given by the
	// Height property. When this property is true, if the Height property is set with a positive value
	// and the FitHeight property is also true, the content may be scaled down to fit the specified
	// height. The default value is true.
	AutoSizeContentHeight bool `wire:"autoSizeContentHeight"`
	// If true, when AutoSizeContentHeight is also true and Height was set with a positive value, the
	// HTML content may be scaled down to fit the template height in PDF. The default value is true.
	FitHeight bool `wire:"fitHeight"`
	// Specifies the horizontal alignment of the template on the PDF page. Takes precedence over the X
	// coordinate when set to a value other than None. This property is ignored for header and footer
	// templates. The default value is None.
	HorizontalAlign PdfTemplateHorizontalAlign `wire:"horizontalAlign"`
	// Specifies the vertical alignment of the template on the PDF page. Takes precedence over the Y
	// coordinate when set to a value other than None. This property is ignored for header and footer
	// templates. The default value is None.
	VerticalAlign PdfTemplateVerticalAlign `wire:"verticalAlign"`
	// True to draw the template under the content of the pages, as a background, false to draw it over
	// the content. The default is false.
	RenderUnderContent bool `wire:"renderUnderContent"`
	// The opacity as a value between 0 and 1 to be applied to entire template. For example, setting
	// this property to 0.75 will lower the opacity to 75% . The default value is 1 and the rendered
	// PDF content will have its original opacity. If you want to control only the opacity of the HTML
	// template background, you can do this by setting the body element style to background-color:
	// rgba(255, 255, 255, 0.75), which will set the opacity to 0.75.
	Opacity float32 `wire:"opacity"`
	// Rotation angle in degrees applied to the entire HTML template. Positive values rotate
	// counter-clockwise. This property is ignored for header and footer templates. Default is 0.
	RotationDegrees float32 `wire:"rotationDegrees"`
	// Pivot used when rotating the HTML template. This property is ignored for header and footer
	// templates. Default is TopLeft.
	RotationPivot PdfRotationPivot `wire:"rotationPivot"`
	// The margins to be applied to HTML template. The default margins are 0.
	Margins PdfMargins `wire:"margins"`
	// It represents the maximum number of digits for page numbering placeholders. This value is used
	// if the PageCounterAutoSize property is false. The default value is 2.
	PageCounterSize int `wire:"pageCounterSize"`
	// A flag indicating if the converter will automatically set the page counter width.
	PageCounterAutoSize bool `wire:"pageCounterAutoSize"`
	// A zoom factor applied to the font used to display the {page_number} and {total_pages}
	// placeholders. It must be a value between 0.1 and 2.0. The default value is 1.0.
	PageCounterFontScale float32 `wire:"pageCounterFontScale"`
	// The zoom, in percent, at which the template HTML was drawn in the PDF. It is the zoom of the
	// template, lowered when the browser window grew to the width of the content and by any scaling
	// the browser applied. It is 0 before a conversion.
	PrintZoom float64 `wire:"printZoom"`
	// The zoom, in percent, at which the template HTML is laid out and drawn, from 10 to 200. For a
	// stamp or a template added to a merged document, set it to the zoom of the document, available
	// after a conversion in PrintZoom, so that a font size has the same size in the template and in
	// the page. This property is ignored for header and footer templates, which use the zoom of the
	// document. The default value is 100.
	Zoom float64 `wire:"zoom"`
	// Gets or sets the HTML content of the template. It can contain template variable like
	// {page_number} or {total_pages}.
	Html string `wire:"html"`
	// Gets or sets the base URL used to resolve external resources in the HTML.
	HtmlBaseUrl string `wire:"htmlBaseUrl"`
	// Gets or sets the URL from which the HTML content should be retrieved. The HTML content can
	// contain template variable like {page_number} or {total_pages}. The Html property takes
	// precedence if both are set.
	HtmlSourceUrl string `wire:"htmlSourceUrl"`
	// In the context of HTML to PDF conversion, specifies whether the template should be displayed
	// only on the PDF pages generated by the HTML to PDF converter, or on all PDF pages, including
	// external PDF pages and Table of Contents (TOC) pages. The default value is true.
	ShowOnlyInHtmlToPdfPages bool `wire:"showOnlyInHtmlToPdfPages"`
	// Specifies whether the template should be displayed on the first page of the PDF document. In
	// HTML to PDF conversion, the first page refers to the first page generated from HTML content if
	// ShowOnlyInHtmlToPdfPages is true or to the first page of the final PDF document if
	// ShowOnlyInHtmlToPdfPages is is false. In PDF merging or editing, it refers to the actual first
	// page of the final PDF. The default value is true.
	ShowInFirstPage bool `wire:"showInFirstPage"`
	// Specifies whether the template should be displayed on odd-numbered pages of the PDF document. In
	// HTML to PDF conversion, if ShowOnlyInHtmlToPdfPages is true, the first page generated from HTML
	// is considered odd, the second even, the third odd, and so on. If ShowOnlyInHtmlToPdfPages is
	// false, the same rule applies but based on the entire document. In PDF merging or editing, this
	// refers to odd-numbered pages in the final PDF. The default value is true.
	ShowInOddPages bool `wire:"showInOddPages"`
	// Specifies whether the template should be displayed on even-numbered pages of the PDF document.
	// In HTML to PDF conversion, if ShowOnlyInHtmlToPdfPages is true, the first page generated from
	// HTML is considered odd, the second even, and so on. If ShowOnlyInHtmlToPdfPages is false, the
	// same rule applies based on the final document. In PDF merging or editing, this refers to
	// even-numbered pages in the final PDF. The default value is true.
	ShowInEvenPages bool `wire:"showInEvenPages"`
	// In HTML to PDF conversion, determines whether the Table of Contents (TOC) pages inserted before
	// the conversion result are included in the total page count used for page numbering. This setting
	// has no effect for inline TOCs. It is ignored if ShowOnlyInHtmlToPdfPages is explicitly set to
	// false. The default value is true.
	CountTocPages bool `wire:"countTocPages"`
	// Specifies whether the external PDF pages inserted before the HTML to PDF conversion result are
	// included in the total page count used for page numbering. Is ignored if ShowOnlyInHtmlToPdfPages
	// is explicitly set to false. The default value is true.
	CountStartPages bool `wire:"countStartPages"`
	// Specifies whether the external PDF pages inserted after the HTML to PDF conversion result are
	// included in the total page count used for page numbering. Is ignored if ShowOnlyInHtmlToPdfPages
	// is explicitly set to false. The default value is true.
	CountEndPages bool `wire:"countEndPages"`
	// An optional offset (positive or negative) applied to the current page number when replacing the
	// {page_number} placeholder in the template content. The default value is 0.
	PageNumberOffset int `wire:"pageNumberOffset"`
	// An optional offset (positive or negative) applied to the total number of pages when replacing
	// the {total_pages} placeholder in the template content. The default value is 0.
	TotalPagesOffset int `wire:"totalPagesOffset"`
	// Gets or sets the default regular font used for page numbers. If not set, a default regular font
	// will be used.
	PageNumbersFont *PdfBaseFont `wire:"pageNumbersFont"`
	// Gets or sets the default bold font used for page numbers. If not set but PageNumbersFont is set,
	// that font will be used as a fallback. If PageNumbersFont is not set either, a default bold font
	// will be used.
	PageNumbersBoldFont *PdfBaseFont `wire:"pageNumbersBoldFont"`
	// Gets or sets the default italic font used for page numbers. If not set but PageNumbersFont is
	// set, that font will be used as a fallback. If PageNumbersFont is not set either, a default
	// italic font will be used.
	PageNumbersItalicFont *PdfBaseFont `wire:"pageNumbersItalicFont"`
	// Gets or sets the default bold italic font used for page numbers. If not set but PageNumbersFont
	// is set, that font will be used as a fallback. If PageNumbersFont is not set either, a default
	// bold italic font will be used.
	PageNumbersBoldItalicFont *PdfBaseFont `wire:"pageNumbersBoldItalicFont"`
	// A performance hint indicating that the template HTML does not contain any variable placeholders
	// such as {page_number} or {total_pages}. When set to true and the template is provided via URL,
	// the converter can skip downloading and inspecting the HTML content and render the HTML directly
	// from the URL. This can improve performance by avoiding unnecessary network and parsing
	// operations. The default value is false.
	SkipVariablesParsing bool `wire:"skipVariablesParsing"`
	// An additional time in seconds to wait for asynchronous items to be completely loaded or for a
	// web page redirect to finish before rendering the template HTML content. Default value is 0.
	ConversionDelay int `wire:"conversionDelay"`
	// A flag indicating if JavaScript execution is enabled in HTML to PDF converter. The default is
	// true.
	JavaScriptEnabled bool `wire:"javaScriptEnabled"`
	// Enables site isolation, which renders the frames of a page that come from different sites in
	// separate processes. The default value is false.
	EnableSiteIsolation bool `wire:"enableSiteIsolation"`
	// Disables web security features such as CORS and same-origin policy. The default value is false.
	DisableWebSecurity bool `wire:"disableWebSecurity"`
	// Allows loading insecure HTTP content in secure HTTPS pages. The default value is false.
	AllowInsecureContent bool `wire:"allowInsecureContent"`
	// Ignores certificate validation errors such as expired, self-signed or invalid certificates. The
	// default value is false.
	IgnoreCertificateErrors bool `wire:"ignoreCertificateErrors"`
	// A list of hosts the converter is not allowed to access when loading the page and its resources.
	// An entry also blocks the subdomains of the host. Hosts are compared by name, so blocking an IP
	// address does not block the host names that resolve to it.
	BlockedHosts []string `wire:"blockedHosts"`
	// DestinationSize is the area the engine reserved for the template in the last conversion, in points.
	DestinationSize *PdfSizeF `wire:"-"`
	// RenderedSize is the size of the rendered template content in the last conversion, in points.
	RenderedSize *PdfSizeF `wire:"-"`
}

// NewPdfHtmlTemplate creates a PdfHtmlTemplate with the native default values.
func NewPdfHtmlTemplate() *PdfHtmlTemplate {
	v := &PdfHtmlTemplate{}
	v.MaxContentHeight = 24000
	v.AutoSizeContentHeight = true
	v.FitHeight = true
	v.HorizontalAlign = PdfTemplateHorizontalAlignNone
	v.VerticalAlign = PdfTemplateVerticalAlignNone
	v.Opacity = 1
	v.RotationPivot = PdfRotationPivotTopLeft
	v.Margins = PdfMargins{}
	v.PageCounterSize = 2
	v.PageCounterAutoSize = true
	v.PageCounterFontScale = 1
	v.Zoom = 100
	v.ShowOnlyInHtmlToPdfPages = true
	v.ShowInFirstPage = true
	v.ShowInOddPages = true
	v.ShowInEvenPages = true
	v.CountTocPages = true
	v.CountStartPages = true
	v.CountEndPages = true
	v.JavaScriptEnabled = true
	v.DestinationSize = NewPdfSizeF()
	v.RenderedSize = NewPdfSizeF()
	return v
}

// PdfImageElement: Represents an image element that can be rendered into a PDF document. Supports
// positioning, scaling and alignment.
type PdfImageElement struct {
	// The X position of the image, in points and relative to the top left corner of the content area
	// of the page in a document, of the page in an edited document or of the template. Ignored when
	// HorizontalAlign is set.
	X float32 `wire:"x"`
	// The Y position of the image, in points and relative to the top left corner of the content area
	// of the page in a document, of the page in an edited document or of the template. Ignored when
	// VerticalAlign is set.
	Y float32 `wire:"y"`
	// The target width for the image. If zero, original width is used unless scaling rules apply.
	Width float32 `wire:"width"`
	// The target height for the image. If zero, original height is used unless scaling rules apply.
	Height float32 `wire:"height"`
	// If true, the image will be scaled down to fit the specified dimensions if needed.
	ScaleDownToFit bool `wire:"scaleDownToFit"`
	// If true, the image will be enlarged to fit the specified dimensions if needed.
	EnlargeToFit bool `wire:"enlargeToFit"`
	// If true, the default, the image keeps its aspect ratio when it is scaled to the specified
	// dimensions. If false and both Width and Height are set, the image is stretched to exactly those
	// dimensions.
	KeepAspectRatio bool `wire:"keepAspectRatio"`
	// The horizontal alignment of the image inside the content area of the page, or inside the page in
	// an edited document. When not None, it takes precedence over X.
	HorizontalAlign PdfElementHorizontalAlign `wire:"horizontalAlign"`
	// The vertical alignment of the image inside the content area of the page, or inside the page in
	// an edited document. When not None, it takes precedence over Y.
	VerticalAlign PdfElementVerticalAlign `wire:"verticalAlign"`
	// Rotation angle in degrees applied to the image. Positive values rotate counter-clockwise.
	// Default is 0 (no rotation).
	RotationDegrees float32 `wire:"rotationDegrees"`
	// Gets or sets the pivot point used when rotating this image. The pivot determines which point of
	// the image bounding box remains fixed during rotation. The default value is TopLeft.
	RotationPivot PdfRotationPivot `wire:"rotationPivot"`
	// Opacity of the rendered image (0..1). Default is 1 (fully opaque).
	Opacity float32 `wire:"opacity"`
	// When true, an image taller than the space left on the page continues on the next pages: the part
	// that does not fit above the bottom margin is drawn on the following page from the top margin,
	// with the same horizontal position and width, and so on until the whole image is drawn. In a
	// PdfDocument the next pages are new pages and the margins of the document apply. In a PdfEditor
	// the next pages are the following pages of the document, or pages inserted after the current one
	// when InsertContinuationPages is true, and the ContinuationTopMargin and ContinuationBottomMargin
	// properties give the area of the pages the image can use. A rotated image is always drawn on one
	// page. The default value is false: the image is drawn on one page and the part outside the page
	// is cut.
	ContinueOnNextPage bool `wire:"continueOnNextPage"`
	// In a PdfEditor, when true, the pages where the image continues are inserted after the page where
	// it starts, so the following pages of the document keep their content. When false, the default,
	// the image continues on the following pages of the document and new pages are added only at its
	// end. Has no effect in a PdfDocument.
	InsertContinuationPages bool `wire:"insertContinuationPages"`
	// In a PdfEditor, the distance in points from the top of the pages where the image continues to
	// the top of the continued image. Has no effect in a PdfDocument, where the top margin of the
	// document applies. The default value is 0.
	ContinuationTopMargin float32 `wire:"continuationTopMargin"`
	// In a PdfEditor, the distance in points from the bottom of the pages to the lowest point the
	// image can reach on each page, starting with the page where it starts. Has no effect in a
	// PdfDocument, where the bottom margin of the document applies. The default value is 0.
	ContinuationBottomMargin float32 `wire:"continuationBottomMargin"`
	// The image content as a byte array. Optional if ImagePath is used.
	ImageBytes []byte `wire:"imageBytes"`
	// Accessibility metadata used when the host PdfDocument is tagged. The default structure type for
	// an image is Figure; PDF/UA-1 requires a non-empty AlternateText or ActualText. Set StructureType
	// to Artifact to mark a purely decorative image.
	Accessibility *PdfAccessibilityProperties `wire:"accessibility"`
	// ImagePath is the path an image read from disk came from.
	ImagePath string `wire:"-"`
}

// NewPdfImageElement creates a PdfImageElement with the native default values.
func NewPdfImageElement() *PdfImageElement {
	v := &PdfImageElement{}
	v.ScaleDownToFit = true
	v.EnlargeToFit = true
	v.KeepAspectRatio = true
	v.HorizontalAlign = PdfElementHorizontalAlignNone
	v.VerticalAlign = PdfElementVerticalAlignNone
	v.RotationPivot = PdfRotationPivotTopLeft
	v.Opacity = 1
	v.Accessibility = NewPdfAccessibilityProperties()
	return v
}

// NewPdfImageElementFromFile creates a new image element from a file path.
func NewPdfImageElementFromFile(imagePath string) (*PdfImageElement, error) {
	v := NewPdfImageElement()
	v.ImagePath = imagePath
	data, err := os.ReadFile(imagePath)
	if err != nil {
		return nil, err
	}
	v.ImageBytes = data
	return v, nil
}

// NewPdfImageElementFromBytes creates a new image element from a byte array.
func NewPdfImageElementFromBytes(imageBytes []byte) *PdfImageElement {
	v := NewPdfImageElement()
	v.ImageBytes = imageBytes
	return v
}

// PdfImagesExtractionInfo: Holds information about the result of extracting images from a PDF. This
// object is populated after the conversion completes and is exposed via the ExtractionInfo property
// of the PDF Images Extractor.
type PdfImagesExtractionInfo struct {
	// Gets the number of PDF pages within the specified range from which images were extracted.
	PageCount int `wire:"pageCount"`
	// Gets the number of images extracted from each page within the specified range. The array order
	// corresponds to the processing order of pages.
	ImagesPerPage []int `wire:"imagesPerPage"`
}

// NewPdfImagesExtractionInfo creates a PdfImagesExtractionInfo with the native default values.
func NewPdfImagesExtractionInfo() *PdfImagesExtractionInfo {
	v := &PdfImagesExtractionInfo{}
	return v
}

// PdfImportDataAction: An action that imports form field values from a FDF file.
type PdfImportDataAction struct {
	// The path or URL of the FDF file.
	FilePath string `wire:"filePath"`
	// Next is the action run after this one, or nil.
	Next PdfFieldAction `wire:"next"`
}

func newPdfImportDataAction() *PdfImportDataAction {
	v := &PdfImportDataAction{}
	return v
}

func (v *PdfImportDataAction) actionNext() *PdfFieldAction { return &v.Next }

// NewPdfImportDataAction creates an action that imports form field values from a FDF file.
func NewPdfImportDataAction(filePath string) *PdfImportDataAction {
	v := newPdfImportDataAction()
	v.FilePath = filePath
	return v
}

// PdfJavaScriptAction: An action that runs JavaScript code in the PDF viewer.
type PdfJavaScriptAction struct {
	// The JavaScript code.
	Code string `wire:"code"`
	// Next is the action run after this one, or nil.
	Next PdfFieldAction `wire:"next"`
}

func newPdfJavaScriptAction() *PdfJavaScriptAction {
	v := &PdfJavaScriptAction{}
	return v
}

func (v *PdfJavaScriptAction) actionNext() *PdfFieldAction { return &v.Next }

// NewPdfJavaScriptAction creates an action that runs JavaScript code.
func NewPdfJavaScriptAction(code string) *PdfJavaScriptAction {
	v := newPdfJavaScriptAction()
	v.Code = code
	return v
}

// PdfLineElement: Defines a straight line segment drawn between two points in a PDF document. The
// coordinates are in points and relative to the top left corner of the content area of the page in
// a document, of the page in an edited document or of the template.
type PdfLineElement struct {
	// The X coordinate of the start point in points, measured from the top-left corner of the page.
	X1 float32 `wire:"x1"`
	// The Y coordinate of the start point in points, measured from the top-left corner of the page.
	Y1 float32 `wire:"y1"`
	// The X coordinate of the end point in points, measured from the top-left corner of the page.
	X2 float32 `wire:"x2"`
	// The Y coordinate of the end point in points, measured from the top-left corner of the page.
	Y2 float32 `wire:"y2"`
	// The stroke style for the line, including width, dash pattern and endpoint cap style.
	LineStyle *PdfLineStyle `wire:"lineStyle"`
	// The stroke color of the line. The default value is black.
	LineColor PdfColor `wire:"lineColor"`
	// The opacity of the line in the range 0..1. The default value is 1 which produces a fully opaque
	// line.
	LineOpacity float32 `wire:"lineOpacity"`
	// Accessibility metadata used when the host PdfDocument is tagged. The default structure type for
	// a line is Artifact, marking it as decorative graphic excluded from the structure tree.
	Accessibility *PdfAccessibilityProperties `wire:"accessibility"`
}

// NewPdfLineElement creates a PdfLineElement with the native default values.
func NewPdfLineElement() *PdfLineElement {
	v := &PdfLineElement{}
	v.LineStyle = NewPdfLineStyle()
	v.LineColor = PdfColorBlack
	v.LineOpacity = 1
	v.Accessibility = NewPdfAccessibilityProperties()
	return v
}

// NewPdfLineElementAt initializes a new instance of the PdfLineElement class with the specified
// endpoints.
func NewPdfLineElementAt(x1 float32, y1 float32, x2 float32, y2 float32) *PdfLineElement {
	v := NewPdfLineElement()
	v.X1 = x1
	v.Y1 = y1
	v.X2 = x2
	v.Y2 = y2
	return v
}

// PdfLineStyle: Defines the appearance of a stroked line, including width, dash pattern, endpoint
// shape and corner join style.
type PdfLineStyle struct {
	// The width of the line in points. The default value is 1.
	LineWidth float32 `wire:"lineWidth"`
	// The predefined dash pattern of the line. Ignored when CustomDashPattern is set to a non-null,
	// non-empty array.
	DashStyle PdfLineDashStyle `wire:"dashStyle"`
	// The shape used at the endpoints of stroked open paths such as lines and arcs. The default value
	// is Butt.
	LineCap PdfLineCapStyle `wire:"lineCap"`
	// The shape used at corners where two stroked segments meet, such as the corners of a rectangle or
	// the vertices of a polygon. The default value is Miter.
	LineJoin PdfLineJoinStyle `wire:"lineJoin"`
	// The maximum ratio between the miter length and the line width before a miter join is
	// automatically converted to a bevel join. The default value is 10.
	MiterLimit float32 `wire:"miterLimit"`
	// A custom dash pattern expressed as alternating on/off segment lengths in points. When non-null
	// and non-empty it takes precedence over DashStyle. A null or empty value selects the dash pattern
	// from DashStyle.
	CustomDashPattern []float32 `wire:"customDashPattern"`
	// The phase offset, in points, applied to the dash pattern. The default value is 0.
	DashPhase float32 `wire:"dashPhase"`
}

// NewPdfLineStyle creates a PdfLineStyle with the native default values.
func NewPdfLineStyle() *PdfLineStyle {
	v := &PdfLineStyle{}
	v.LineWidth = 1
	v.DashStyle = PdfLineDashStyleSolid
	v.LineCap = PdfLineCapStyleButt
	v.LineJoin = PdfLineJoinStyleMiter
	v.MiterLimit = 10
	return v
}

// PdfLinkAnnotation: A clickable hyperlink annotation placed on a PDF page. Use one of the static
// factory methods (FromUrl, ToPage, ToPageLocation) to build the link, then pass it to
// AddLinkAnnotation on the document, the editor or the merger. For PDF/UA compliance, set
// Description to a meaningful alternative description.
type PdfLinkAnnotation struct {
	// Page number on which the clickable hotspot is placed (1-based).
	PageNumber int `wire:"pageNumber"`
	// X coordinate of the hotspot's top-left corner, in points (1/72 in), measured from the left edge
	// of the page content area.
	X float32 `wire:"x"`
	// Y coordinate of the hotspot's top-left corner, in points, measured from the top edge of the page
	// content area.
	Y float32 `wire:"y"`
	// Width of the clickable hotspot in points.
	Width float32 `wire:"width"`
	// Height of the clickable hotspot in points.
	Height float32 `wire:"height"`
	// Alternative text description used by assistive technologies and written to the annotation's
	// /Contents entry. Required by PDF/UA-1 and PDF/UA-2; recommended for all documents. When omitted,
	// the URL (for URI links) or a generic phrase is used as a fallback so /Contents is never empty.
	Description string `wire:"description"`
	// Visual feedback shown when the user activates the link (mouse-down / tap). Default: Invert.
	HighlightMode PdfLinkHighlightMode `wire:"highlightMode"`
	// Border style drawn around the clickable hotspot. Default: None (no visible border, typical for
	// text hyperlinks where the link target is implied by the underlying text).
	BorderStyle PdfLinkBorderStyle `wire:"borderStyle"`
	// Border width in points when BorderStyle is not None. Default: 1.0.
	BorderWidth float32 `wire:"borderWidth"`
	// Url is the address a URL link opens; empty for a page link.
	Url string `wire:"url"`
	// TargetPage is the number of the page a page link jumps to; 0 for a URL link.
	TargetPage int `wire:"targetPage"`
	// Location is where on the target page a page link lands; nil for a whole-page destination.
	Location *PdfLinkPageLocation `wire:"linkDestination"`
}

// NewPdfLinkAnnotation creates a PdfLinkAnnotation with the native default values.
func NewPdfLinkAnnotation() *PdfLinkAnnotation {
	v := &PdfLinkAnnotation{}
	v.PageNumber = 1
	v.Width = 1
	v.Height = 1
	v.HighlightMode = PdfLinkHighlightModeInvert
	v.BorderStyle = PdfLinkBorderStyleNone
	v.BorderWidth = 1
	return v
}

// PdfListBoxField: A list box of an interactive form, a scrollable list from which the user selects
// one or more options.
type PdfListBoxField struct {
	// The export values of the selected options. Only the first value is used when MultiSelect is
	// false.
	SelectedValues []string `wire:"selectedValues"`
	// The export values of the options selected when the form is reset. The SelectedValues are used
	// when it is not set.
	DefaultValues []string `wire:"defaultValues"`
	// A flag indicating if the user can select several options. The default value is false.
	MultiSelect bool `wire:"multiSelect"`
	// The 0-based index of the first option visible in the list. The default value is 0.
	TopIndex int `wire:"topIndex"`
	// The properties inherited from PdfChoiceFormField.
	PdfChoiceFormField
}

func newPdfListBoxField() *PdfListBoxField {
	v := &PdfListBoxField{}
	v.PdfChoiceFormField = *newPdfChoiceFormField()
	return v
}

// NewPdfListBoxField creates a list box.
func NewPdfListBoxField(name string, pageNumber int, x float32, y float32, width float32, height float32) *PdfListBoxField {
	v := newPdfListBoxField()
	v.Name = name
	v.PageNumber = pageNumber
	v.X = x
	v.Y = y
	v.Width = width
	v.Height = height
	return v
}

// NewPdfListBoxFieldIn creates a list box in the given rectangle of a page.
func NewPdfListBoxFieldIn(name string, pageNumber int, bounds PdfRectangleF) *PdfListBoxField {
	v := newPdfListBoxField()
	v.Name = name
	v.PageNumber = pageNumber
	v.X = bounds.X
	v.Y = bounds.Y
	v.Width = bounds.Width
	v.Height = bounds.Height
	return v
}

// PdfLongTermValidationOptions: The options used by AddLongTermValidation to add long-term
// validation data to the signatures of a PDF document. When TimestampServerUrl is set, a document
// timestamp is added after the validation data.
type PdfLongTermValidationOptions struct {
	// Gets or sets the URL of the RFC 3161 timestamp server used for the document timestamp added over
	// the validation data. When this property is not set, only the validation data is added.
	TimestampServerUrl string `wire:"timestampServerUrl"`
	// Gets or sets the user name for the timestamp server, when the server requires authentication.
	TimestampServerUsername string `wire:"timestampServerUsername"`
	// Gets or sets the password for the timestamp server, when the server requires authentication.
	TimestampServerPassword string `wire:"timestampServerPassword"`
	// Gets or sets the estimated size in bytes reserved for the document timestamp token. The default
	// is 16384 bytes.
	TimestampTokenSizeEstimate int `wire:"timestampTokenSizeEstimate"`
	// Gets or sets an optional set of additional certificate authority certificates, as DER encoded
	// X.509 certificates, used to complete the certificate chains that cannot be completed from the
	// issuer URLs published in the certificates.
	TrustedCaCertificates [][]byte `wire:"trustedCaCertificates"`
}

// NewPdfLongTermValidationOptions creates a PdfLongTermValidationOptions with the native default values.
func NewPdfLongTermValidationOptions() *PdfLongTermValidationOptions {
	v := &PdfLongTermValidationOptions{}
	v.TimestampTokenSizeEstimate = 16384
	return v
}

// PdfMarkdownElement: A Markdown document rendered in the pages of a PDF document being created.
// The content starts at a position in the current page and flows to as many new pages as it needs,
// laid out inside the margins of the PDF document, and keeps its structure, headings, links, code
// blocks and images.
type PdfMarkdownElement struct {
	markdownContent string `wire:"markdownContent"`
	baseUrl         string `wire:"baseUrl"`
	// The X position where the content starts, in points and relative to the top left corner of the
	// content area of the current page, inside the margins. The content keeps this left offset on the
	// next pages.
	X float32 `wire:"x"`
	// The Y position where the content starts, in points and relative to the top left corner of the
	// content area of the current page, inside the margins. On the next pages the content starts at
	// the top margin.
	Y float32 `wire:"y"`
	// The width of the content in points, or 0 to extend it to the right margin of the page.
	Width float32 `wire:"width"`
	// The zoom of the rendered content in percents, from 10 to 200. The default is 100.
	Zoom float64 `wire:"zoom"`
	// True to scale down the content as much as needed to show entirely an element wider than the
	// content area, such as an HTML table or block with a fixed width, which also makes the rest of
	// the content smaller. Images are reduced to the width of the content area and long words are
	// wrapped on their own, so the option is normally not needed; it matters only for documents with
	// content wider than the content area. The default is false.
	FitWideContentToPage bool `wire:"fitWideContentToPage"`
	// True to ignore the raw markup embedded in the Markdown document. The default is false.
	DisableRawHtml bool `wire:"disableRawHtml"`
	// The CSS style sheet applied to the rendered content, or empty for the default styles.
	StyleSheet string `wire:"styleSheet"`
	// True to add a bookmark for each heading of the Markdown document to the outline of the PDF
	// document. The default is false.
	GenerateDocumentOutline bool `wire:"generateDocumentOutline"`
	// The TrueType or OpenType font files made available to the content, in addition to the fonts
	// installed on the machine; a font file provides the family it is named after, so it also takes
	// the place of a font of that name that is not installed.
	FontFiles []string `wire:"fontFiles,fontfiles"`
	// The TrueType or OpenType font files used for the characters that the fonts of the content do not
	// provide, such as the fonts of other scripts.
	FallbackFontFiles []string `wire:"fallbackFontFiles,fontfiles"`
}

func newPdfMarkdownElement() *PdfMarkdownElement {
	v := &PdfMarkdownElement{}
	v.Zoom = 100
	return v
}

// PdfNamedAction: A predefined action of the PDF viewer, such as going to the next page or opening
// the print dialog.
type PdfNamedAction struct {
	// The predefined action.
	ActionType PdfNamedActionType `wire:"actionType"`
	// Next is the action run after this one, or nil.
	Next PdfFieldAction `wire:"next"`
}

func newPdfNamedAction() *PdfNamedAction {
	v := &PdfNamedAction{}
	return v
}

func (v *PdfNamedAction) actionNext() *PdfFieldAction { return &v.Next }

// NewPdfNamedAction creates a predefined viewer action.
func NewPdfNamedAction(actionType PdfNamedActionType) *PdfNamedAction {
	v := newPdfNamedAction()
	v.ActionType = actionType
	return v
}

// PdfOpenUrlAction: An action that opens a URL in the web browser.
type PdfOpenUrlAction struct {
	// The URL to open.
	Url string `wire:"url"`
	// Next is the action run after this one, or nil.
	Next PdfFieldAction `wire:"next"`
}

func newPdfOpenUrlAction() *PdfOpenUrlAction {
	v := &PdfOpenUrlAction{}
	return v
}

func (v *PdfOpenUrlAction) actionNext() *PdfFieldAction { return &v.Next }

// NewPdfOpenUrlAction creates an action that opens a URL.
func NewPdfOpenUrlAction(url string) *PdfOpenUrlAction {
	v := newPdfOpenUrlAction()
	v.Url = url
	return v
}

// PdfPageElement: A page of an existing PDF document drawn in a page of the document being created
// or edited, at a given position and size, optionally rotated and with a given opacity. The page
// keeps its content, its resources, its links and form fields, and its structure when both
// documents are tagged.
type PdfPageElement struct {
	pdfData []byte `wire:"pdfData"`
	// The 1-based number of the drawn page in its document.
	PageNumber int `wire:"pageNumber"`
	// The password that opens the document when it is protected, or null.
	Password string `wire:"password"`
	// The X position of the top left corner of the drawn page, in points. In a document being created
	// the position is relative to the content area of the current page, inside the margins; in an
	// edited document it is relative to the top left corner of the page.
	X float32 `wire:"x"`
	// The Y position of the top left corner of the drawn page, in points. In a document being created
	// the position is relative to the content area of the current page, inside the margins; in an
	// edited document it is relative to the top left corner of the page.
	Y float32 `wire:"y"`
	// The width of the drawn page in points, or 0 to use its own width. When both the width and the
	// height are set, the page is scaled to fit inside them and keeps its proportions.
	Width float32 `wire:"width"`
	// The height of the drawn page in points, or 0 to use its own height. When both the width and the
	// height are set, the page is scaled to fit inside them and keeps its proportions.
	Height float32 `wire:"height"`
	// The rotation of the drawn page in degrees, counter-clockwise for a positive value, around
	// RotationPivot. The default is 0.
	RotationDegrees float32 `wire:"rotationDegrees"`
	// The point of the drawn page the rotation turns around. The default is the top left corner.
	RotationPivot PdfRotationPivot `wire:"rotationPivot"`
	// The opacity of the drawn page, from 0 (transparent) to 1 (opaque). The default is 1.
	Opacity float32 `wire:"opacity"`
	// True to draw the page under the existing content of the target page, false to draw it over the
	// content. The default is false.
	RenderUnderContent bool `wire:"renderUnderContent"`
	// True to add the annotations of the page, such as its links and form fields, to the target page,
	// placed with the page content. The default is true.
	IncludeAnnotations bool `wire:"includeAnnotations"`
}

func newPdfPageElement() *PdfPageElement {
	v := &PdfPageElement{}
	v.RotationPivot = PdfRotationPivotTopLeft
	v.Opacity = 1
	v.IncludeAnnotations = true
	return v
}

// PdfPageImage: Represents an image of a PDF page.
type PdfPageImage struct {
	// Underlying image data.
	ImageData []byte `wire:"imageData"`
	// Number of the PDF page this image represents.
	PageNumber int `wire:"pageNumber"`
}

// NewPdfPageImage creates a PdfPageImage with the native default values.
func NewPdfPageImage() *PdfPageImage {
	v := &PdfPageImage{}
	return v
}

// PdfPageInfo: The information of a page of a loaded document: its size, its rotation and its
// boxes. The dimensions are in points and the boxes are relative to the top left corner of the
// media box of the page.
type PdfPageInfo struct {
	// The 1-based number of the page.
	PageNumber int `wire:"pageNumber"`
	// The size of the page, before its rotation.
	PageSize PdfPageSize `wire:"pageSize"`
	// The rotation of the page: 0, 90, 180 or 270 degrees.
	Rotation int `wire:"rotation"`
	// The media box, the whole area of the page.
	MediaBox PdfRectangleF `wire:"mediaBox"`
	// The crop box, the displayed area of the page, or null when the page does not define it.
	CropBox *PdfRectangleF `wire:"cropBox"`
	// The bleed box, the area the content is clipped to when the page is printed, or null when the
	// page does not define it.
	BleedBox *PdfRectangleF `wire:"bleedBox"`
	// The trim box, the size of the finished page after trimming, or null when the page does not
	// define it.
	TrimBox *PdfRectangleF `wire:"trimBox"`
	// The art box, the area of the meaningful content, or null when the page does not define it.
	ArtBox *PdfRectangleF `wire:"artBox"`
}

// NewPdfPageInfo creates a PdfPageInfo with the native default values.
func NewPdfPageInfo() *PdfPageInfo {
	v := &PdfPageInfo{}
	return v
}

// PdfPathElement: Defines a generic path composed of move, line, cubic Bezier and close operations.
// Use this element when none of the dedicated shape elements is expressive enough to describe the
// desired geometry. The coordinates are in points and relative to the top left corner of the
// content area of the page in a document, of the page in an edited document or of the template.
type PdfPathElement struct {
	// The ordered list of operations that build up the path. Operations are evaluated in order, with
	// the current point tracked across them. The first operation must be a MoveTo; rendering throws an
	// InvalidOperationException when the first operation is anything else.
	Operations []PdfPathOperation `wire:"operations"`
	// The line style for the path, including width, dash pattern, endpoint cap style and corner join
	// style.
	Border *PdfLineStyle `wire:"border"`
	// The fill color of the path. When null the path is not filled. When non-null the path is filled
	// using the non-zero winding rule before any line stroke is applied.
	FillColor PdfColor `wire:"fillColor"`
	// A gradient painted inside the path instead of FillColor. When null the fill color is used.
	GradientFill *PdfGradientFill `wire:"gradientFill"`
	// The border color of the path. When null the path is only filled (provided FillColor is
	// non-null).
	BorderColor PdfColor `wire:"borderColor"`
	// The opacity of the path fill in the range 0..1. The default value is 1 which produces a fully
	// opaque fill.
	FillOpacity float32 `wire:"fillOpacity"`
	// The opacity of the path border in the range 0..1. The default value is 1 which produces a fully
	// opaque border.
	BorderOpacity float32 `wire:"borderOpacity"`
	// The rotation angle in degrees applied to the path. Positive values rotate counter-clockwise. The
	// pivot is interpreted on the axis-aligned bounding box of the path.
	RotationDegrees float32 `wire:"rotationDegrees"`
	// The pivot point used when rotating this path. The pivot is interpreted on the axis-aligned
	// bounding box of the path. The default value is TopLeft.
	RotationPivot PdfRotationPivot `wire:"rotationPivot"`
	// Accessibility metadata used when the host PdfDocument is tagged. The default structure type is
	// Artifact, marking the path as decorative graphic excluded from the structure tree.
	Accessibility *PdfAccessibilityProperties `wire:"accessibility"`
}

// NewPdfPathElement creates a PdfPathElement with the native default values.
func NewPdfPathElement() *PdfPathElement {
	v := &PdfPathElement{}
	v.Border = NewPdfLineStyle()
	v.FillColor = PdfColorNone
	v.BorderColor = PdfColorBlack
	v.FillOpacity = 1
	v.BorderOpacity = 1
	v.RotationPivot = PdfRotationPivotTopLeft
	v.Accessibility = NewPdfAccessibilityProperties()
	return v
}

// NewPdfPathElementWith initializes a new PdfPathElement with the specified ordered list of path
// operations. Useful for path definitions assembled statically: new PdfPathElement(
// PdfPathOperation.MoveTo(0, 0), PdfPathOperation.LineTo(100, 0), PdfPathOperation.LineTo(50, 50),
// PdfPathOperation.Close()) The first operation must be a MoveTo.
func NewPdfPathElementWith(operations ...PdfPathOperation) *PdfPathElement {
	v := NewPdfPathElement()
	v.Operations = append(v.Operations, operations...)
	return v
}

// PdfPolygonElement: Defines a closed polygon drawn through a sequence of points in a PDF document.
// The polygon can be both stroked and filled. The coordinates are in points and relative to the top
// left corner of the content area of the page in a document, of the page in an edited document or
// of the template.
type PdfPolygonElement struct {
	// The ordered list of polygon vertices, in points and relative to the top left corner of the
	// content area of the page in a document, of the page in an edited document or of the template.
	// The polygon is automatically closed by connecting the last vertex back to the first.
	Points []PdfPointF `wire:"points"`
	// The stroke style for the polygon outline, including width, dash pattern and corner join style.
	Border *PdfLineStyle `wire:"border"`
	// The fill color of the polygon. When null the polygon is only stroked.
	FillColor PdfColor `wire:"fillColor"`
	// A gradient painted inside the polygon instead of FillColor. When null the fill color is used.
	GradientFill *PdfGradientFill `wire:"gradientFill"`
	// The border color of the polygon. When null the polygon is only filled.
	BorderColor PdfColor `wire:"borderColor"`
	// The opacity of the polygon fill in the range 0..1. The default value is 1 which produces a fully
	// opaque fill.
	FillOpacity float32 `wire:"fillOpacity"`
	// The opacity of the polygon border in the range 0..1. The default value is 1 which produces a
	// fully opaque border.
	BorderOpacity float32 `wire:"borderOpacity"`
	// The rotation angle in degrees applied to the polygon. Positive values rotate counter-clockwise.
	RotationDegrees float32 `wire:"rotationDegrees"`
	// The pivot point used when rotating this polygon. The pivot is interpreted on the axis-aligned
	// bounding box of the vertices. The default value is TopLeft.
	RotationPivot PdfRotationPivot `wire:"rotationPivot"`
	// Accessibility metadata used when the host PdfDocument is tagged. The default structure type for
	// a polygon is Artifact, marking it as decorative graphic excluded from the structure tree.
	Accessibility *PdfAccessibilityProperties `wire:"accessibility"`
}

// NewPdfPolygonElement creates a PdfPolygonElement with the native default values.
func NewPdfPolygonElement() *PdfPolygonElement {
	v := &PdfPolygonElement{}
	v.Border = NewPdfLineStyle()
	v.FillColor = PdfColorNone
	v.BorderColor = PdfColorBlack
	v.FillOpacity = 1
	v.BorderOpacity = 1
	v.RotationPivot = PdfRotationPivotTopLeft
	v.Accessibility = NewPdfAccessibilityProperties()
	return v
}

// NewPdfPolygonElementWith initializes a new instance of the PdfPolygonElement class with the
// specified vertices.
func NewPdfPolygonElementWith(points ...PdfPointF) *PdfPolygonElement {
	v := NewPdfPolygonElement()
	v.Points = append(v.Points, points...)
	return v
}

// PdfPolylineElement: Defines an open polyline drawn through a sequence of points in a PDF
// document. The polyline is stroked but not filled. The coordinates are in points and relative to
// the top left corner of the content area of the page in a document, of the page in an edited
// document or of the template.
type PdfPolylineElement struct {
	// The ordered list of points the polyline passes through, in points and relative to the top left
	// corner of the content area of the page in a document, of the page in an edited document or of
	// the template. The polyline is drawn as a sequence of straight line segments connecting
	// consecutive points.
	Points []PdfPointF `wire:"points"`
	// The stroke style for the polyline, including width, dash pattern, endpoint cap style and corner
	// join style.
	LineStyle *PdfLineStyle `wire:"lineStyle"`
	// The stroke color of the polyline. The default value is black.
	LineColor PdfColor `wire:"lineColor"`
	// The opacity of the line in the range 0..1. The default value is 1 which produces a fully opaque
	// line.
	LineOpacity float32 `wire:"lineOpacity"`
	// The rotation angle in degrees applied to the polyline. Positive values rotate counter-clockwise.
	// The pivot is interpreted on the axis-aligned bounding box of the points.
	RotationDegrees float32 `wire:"rotationDegrees"`
	// The pivot point used when rotating this polyline. The pivot is interpreted on the axis-aligned
	// bounding box of the points. The default value is TopLeft.
	RotationPivot PdfRotationPivot `wire:"rotationPivot"`
	// Accessibility metadata used when the host PdfDocument is tagged. The default structure type for
	// a polyline is Artifact, marking it as decorative graphic excluded from the structure tree.
	Accessibility *PdfAccessibilityProperties `wire:"accessibility"`
}

// NewPdfPolylineElement creates a PdfPolylineElement with the native default values.
func NewPdfPolylineElement() *PdfPolylineElement {
	v := &PdfPolylineElement{}
	v.LineStyle = NewPdfLineStyle()
	v.LineColor = PdfColorBlack
	v.LineOpacity = 1
	v.RotationPivot = PdfRotationPivotTopLeft
	v.Accessibility = NewPdfAccessibilityProperties()
	return v
}

// NewPdfPolylineElementWith initializes a new instance of the PdfPolylineElement class with the
// specified points.
func NewPdfPolylineElementWith(points ...PdfPointF) *PdfPolylineElement {
	v := NewPdfPolylineElement()
	v.Points = append(v.Points, points...)
	return v
}

// PdfPushButtonField: A push button of an interactive form, which performs an action when it is
// clicked.
type PdfPushButtonField struct {
	// The text displayed on the button.
	Caption string `wire:"caption"`
	// The font of the caption. A standard Helvetica font of 12 points is used when it is not set.
	Font *PdfFont `wire:"font"`
	// A flag indicating if the font size is chosen automatically to fit the caption in the button,
	// ignoring the size of Font. The default value is false.
	AutoFontSize bool `wire:"autoFontSize"`
	// The image displayed on the button as an icon, or null for no icon. The default value is null.
	Icon []byte `wire:"icon"`
	// The arrangement of the caption and the icon. The default value is CaptionOnly, which changes to
	// CaptionBelowIcon when an icon is set.
	Layout *PdfPushButtonLayout `wire:"layout"`
	// The action performed when the button is clicked, the same as Activate of Actions.
	Action PdfFieldAction `wire:"action"`
	// The properties inherited from PdfWidgetFormField.
	PdfWidgetFormField
}

func newPdfPushButtonField() *PdfPushButtonField {
	v := &PdfPushButtonField{}
	v.PdfWidgetFormField = *newPdfWidgetFormField()
	return v
}

// NewPdfPushButtonField creates a push button.
func NewPdfPushButtonField(name string, pageNumber int, x float32, y float32, width float32, height float32, caption string) *PdfPushButtonField {
	v := newPdfPushButtonField()
	v.Name = name
	v.PageNumber = pageNumber
	v.X = x
	v.Y = y
	v.Width = width
	v.Height = height
	v.Caption = caption
	return v
}

// NewPdfPushButtonFieldIn creates a push button in the given rectangle of a page.
func NewPdfPushButtonFieldIn(name string, pageNumber int, bounds PdfRectangleF, caption string) *PdfPushButtonField {
	v := newPdfPushButtonField()
	v.Name = name
	v.PageNumber = pageNumber
	v.X = bounds.X
	v.Y = bounds.Y
	v.Width = bounds.Width
	v.Height = bounds.Height
	v.Caption = caption
	return v
}

// PdfRadioButton: A radio button of a radio button group, displayed in one rectangle of a page. The
// position is given in points from the top left corner of the content area of the page in a
// document being created, and from the top left corner of the page in an edited document.
type PdfRadioButton struct {
	// The value of the group when this button is selected, unique in the group.
	ExportValue string `wire:"exportValue"`
	// The 1-based number of the page where the button is placed.
	PageNumber int `wire:"pageNumber"`
	// The left position of the button, in points, from the left margin of a document being created or
	// from the left edge of the page of an edited document.
	X float32 `wire:"x"`
	// The top position of the button, in points, from the top margin of a document being created or
	// from the top edge of the page of an edited document.
	Y float32 `wire:"y"`
	// The width of the button, in points.
	Width float32 `wire:"width"`
	// The height of the button, in points.
	Height float32 `wire:"height"`
	// The description of the button shown by PDF viewers as a tooltip and read by assistive
	// technology. The export value is used when it is not set.
	Description string `wire:"description"`
	// The color of the button border, or null for no border. The default value is null.
	BorderColor PdfColor `wire:"borderColor"`
	// The width of the button border, in points. The default value is 1.
	BorderWidth float32 `wire:"borderWidth"`
	// The style of the button border. The default value is Solid.
	BorderStyle PdfFormFieldBorderStyle `wire:"borderStyle"`
	// The background color of the button, or null for a transparent background. The default value is
	// null.
	BackgroundColor PdfColor `wire:"backgroundColor"`
	// The visibility of the button on screen and in print. The default value is Visible.
	Visibility PdfFormFieldVisibility `wire:"visibility"`
}

func newPdfRadioButton() *PdfRadioButton {
	v := &PdfRadioButton{}
	v.BorderColor = PdfColorNone
	v.BorderWidth = 1
	v.BorderStyle = PdfFormFieldBorderStyleSolid
	v.BackgroundColor = PdfColorNone
	v.Visibility = PdfFormFieldVisibilityVisible
	return v
}

// PdfRadioGroupField: A group of radio buttons of an interactive form, from which the user selects
// one button. The buttons are added with AddButton and can be placed on different pages.
type PdfRadioGroupField struct {
	// The export value of the selected button. No button is selected when it is not set.
	SelectedValue string `wire:"selectedValue"`
	// The export value of the button selected when the form is reset. The SelectedValue is used when
	// it is not set.
	DefaultValue string `wire:"defaultValue"`
	// A flag indicating if the user can deselect the selected button by clicking it again, leaving the
	// group without a selection. The default value is false.
	AllowDeselect bool `wire:"allowDeselect"`
	// The symbol displayed in the selected button. The default value is Circle.
	Style PdfCheckBoxStyle `wire:"style"`
	// The color of the symbol displayed in the selected button. The default value is black.
	SymbolColor PdfColor `wire:"symbolColor"`
	// The properties inherited from PdfFormField.
	PdfFormField
	// Buttons holds the buttons of the group, in the order they were added (AddButton).
	Buttons []*PdfRadioButton `wire:"buttons"`
}

func newPdfRadioGroupField() *PdfRadioGroupField {
	v := &PdfRadioGroupField{}
	v.PdfFormField = *newPdfFormField()
	v.Style = PdfCheckBoxStyleCircle
	v.SymbolColor = PdfColorBlack
	return v
}

// NewPdfRadioGroupField creates a radio button group.
func NewPdfRadioGroupField(name string) *PdfRadioGroupField {
	v := newPdfRadioGroupField()
	v.Name = name
	return v
}

// PdfRectangleElement: Defines a rectangle to be drawn in the PDF document. The coordinates are in
// points and relative to the top left corner of the content area of the page in a document, of the
// page in an edited document or of the template.
type PdfRectangleElement struct {
	// The X position from the top-left corner of the page in points.
	X float32 `wire:"x"`
	// The Y position from the top-left corner of the page in points.
	Y float32 `wire:"y"`
	// The width of the rectangle in points.
	Width float32 `wire:"width"`
	// The height of the rectangle in points.
	Height float32 `wire:"height"`
	// The stroke style for the rectangle border, including width, dash pattern, line cap and corner
	// join style.
	Border *PdfLineStyle `wire:"border"`
	// The fill color of the rectangle. When null the rectangle is only stroked.
	FillColor PdfColor `wire:"fillColor"`
	// A gradient painted inside the rectangle instead of FillColor. When null the fill color is used.
	GradientFill *PdfGradientFill `wire:"gradientFill"`
	// The border color of the rectangle. When null the rectangle is only filled.
	BorderColor PdfColor `wire:"borderColor"`
	// The opacity of the rectangle fill in the range 0..1. The default value is 1 which produces a
	// fully opaque fill.
	FillOpacity float32 `wire:"fillOpacity"`
	// The opacity of the rectangle border in the range 0..1. The default value is 1 which produces a
	// fully opaque border.
	BorderOpacity float32 `wire:"borderOpacity"`
	// The rotation angle in degrees applied to the rectangle. Positive values rotate
	// counter-clockwise. The default value is 0 which produces no rotation.
	RotationDegrees float32 `wire:"rotationDegrees"`
	// The pivot point used when rotating this rectangle. The pivot determines which point of the
	// rectangle bounding box remains fixed during rotation. The default value is TopLeft.
	RotationPivot PdfRotationPivot `wire:"rotationPivot"`
	// Accessibility metadata used when the host PdfDocument is tagged. The default structure type for
	// a rectangle is Artifact, marking it as decorative graphic excluded from the structure tree. To
	// make the rectangle semantic, set Accessibility.StructureType to a real role such as Figure and
	// provide AlternateText.
	Accessibility *PdfAccessibilityProperties `wire:"accessibility"`
}

// NewPdfRectangleElement creates a PdfRectangleElement with the native default values.
func NewPdfRectangleElement() *PdfRectangleElement {
	v := &PdfRectangleElement{}
	v.Border = NewPdfLineStyle()
	v.FillColor = PdfColorNone
	v.BorderColor = PdfColorBlack
	v.FillOpacity = 1
	v.BorderOpacity = 1
	v.RotationPivot = PdfRotationPivotTopLeft
	v.Accessibility = NewPdfAccessibilityProperties()
	return v
}

// NewPdfRectangleElementAt initializes a new instance of the PdfRectangleElement class with the
// specified position and dimensions.
func NewPdfRectangleElementAt(x float32, y float32, width float32, height float32) *PdfRectangleElement {
	v := NewPdfRectangleElement()
	v.X = x
	v.Y = y
	v.Width = width
	v.Height = height
	return v
}

// NewPdfRectangleElementIn initializes a new instance of the PdfRectangleElement class from a
// floating-point rectangle.
func NewPdfRectangleElementIn(rectangle PdfRectangleF) *PdfRectangleElement {
	v := NewPdfRectangleElement()
	v.X = rectangle.X
	v.Y = rectangle.Y
	v.Width = rectangle.Width
	v.Height = rectangle.Height
	return v
}

// PdfRedactionResult: What the redaction removed from the document, available from Result after the
// document is saved.
type PdfRedactionResult struct {
	// The number of characters removed from the text of the pages.
	RemovedCharacters int `wire:"removedCharacters"`
	// The number of shapes, lines and clipping paths cut around the redacted areas.
	RedactedShapes int `wire:"redactedShapes"`
	// The number of images whose pixels inside the redacted areas were replaced.
	RedactedImages int `wire:"redactedImages"`
	// The number of images removed entirely, instead of having their pixels replaced.
	RemovedImages int `wire:"removedImages"`
	// The number of annotations removed from the redacted areas.
	RemovedAnnotations int `wire:"removedAnnotations"`
	// The number of form fields removed from the redacted areas.
	RemovedFormFields int `wire:"removedFormFields"`
	// The number of digital signatures removed, since they no longer match the redacted content.
	RemovedSignatures int `wire:"removedSignatures"`
	// The number of hidden items removed when RemoveHiddenContent is set: invisible characters, hidden
	// shapes and images and hidden annotations.
	RemovedHiddenItems int `wire:"removedHiddenItems"`
}

// NewPdfRedactionResult creates a PdfRedactionResult with the native default values.
func NewPdfRedactionResult() *PdfRedactionResult {
	v := &PdfRedactionResult{}
	return v
}

// PdfRenderedRectangle: Represents a single occurrence of an element on a PDF page. Carries the
// axis-aligned bounding rectangle, the rotated four-corner outline and the page dimensions.
type PdfRenderedRectangle struct {
	// The number of the PDF page on which the element was rendered (1-based index). For elements
	// rendered inside a template this value is 0.
	PageNumber int `wire:"pageNumber"`
	// The axis-aligned bounding rectangle of the rendered area, in points and relative to the top left
	// corner of the content area of the page in a document, of the page in an edited document or of
	// the template. For rotated elements this is the smallest axis-aligned rectangle that fully
	// contains the rendered shape.
	Bounds PdfRectangleF `wire:"bounds"`
	// The four corners of the rendered area as they appear after any rotation has been applied, in
	// points and with the same origin as Bounds. The corners follow the original orientation of the
	// element: TopLeft is the corner that was top-left before rotation, and so on. Use this property
	// to draw connecting lines or annotations that follow the rotation of the element instead of an
	// axis-aligned bounding box.
	QuadPoints *PdfQuadF `wire:"quadPoints"`
	// The intersection of Bounds with the page rectangle, in points and with the same origin as
	// Bounds. Equals Bounds when the element fits entirely inside the page and is null when the
	// element is fully outside the page area.
	VisibleBounds *PdfRectangleF `wire:"visibleBounds"`
	// The width of the page or template on which the element was rendered, in points.
	PageWidth float32 `wire:"pageWidth"`
	// The height of the page or template on which the element was rendered, in points.
	PageHeight float32 `wire:"pageHeight"`
}

// NewPdfRenderedRectangle creates a PdfRenderedRectangle with the native default values.
func NewPdfRenderedRectangle() *PdfRenderedRectangle {
	v := &PdfRenderedRectangle{}
	return v
}

// PdfResetFormAction: An action that resets form fields to their default values.
type PdfResetFormAction struct {
	// The names of the fields to reset. All the fields are reset when no names are set. When
	// ExcludeFields is true, all the fields except the named ones are reset.
	FieldNames []string `wire:"fieldNames"`
	// A flag indicating if FieldNames lists the fields to keep unchanged instead of the fields to
	// reset. The default value is false.
	ExcludeFields bool `wire:"excludeFields"`
	// Next is the action run after this one, or nil.
	Next PdfFieldAction `wire:"next"`
}

func newPdfResetFormAction() *PdfResetFormAction {
	v := &PdfResetFormAction{}
	return v
}

func (v *PdfResetFormAction) actionNext() *PdfFieldAction { return &v.Next }

// NewPdfResetFormAction creates an action that resets form fields. All the fields of the document
// are reset when no field names are given.
func NewPdfResetFormAction(fieldNames ...string) *PdfResetFormAction {
	v := newPdfResetFormAction()
	v.FieldNames = fieldNames
	return v
}

// PdfRoundedRectangleElement: Defines a rectangle with rounded corners drawn in a PDF document. The
// coordinates are in points and relative to the top left corner of the content area of the page in
// a document, of the page in an edited document or of the template.
type PdfRoundedRectangleElement struct {
	// The X position from the top-left corner of the page in points.
	X float32 `wire:"x"`
	// The Y position from the top-left corner of the page in points.
	Y float32 `wire:"y"`
	// The width of the rectangle in points.
	Width float32 `wire:"width"`
	// The height of the rectangle in points.
	Height float32 `wire:"height"`
	// The radius applied to each of the four corners in points. Values are automatically clamped to
	// half of the shorter side at render time to keep the geometry consistent.
	CornerRadius float32 `wire:"cornerRadius"`
	// The stroke style for the border, including width, dash pattern and corner join style.
	Border *PdfLineStyle `wire:"border"`
	// The fill color of the rectangle. When null the rectangle is only stroked.
	FillColor PdfColor `wire:"fillColor"`
	// A gradient painted inside the rectangle instead of FillColor. When null the fill color is used.
	GradientFill *PdfGradientFill `wire:"gradientFill"`
	// The border color of the rectangle. When null the rectangle is only filled.
	BorderColor PdfColor `wire:"borderColor"`
	// The opacity of the rectangle fill in the range 0..1. The default value is 1 which produces a
	// fully opaque fill.
	FillOpacity float32 `wire:"fillOpacity"`
	// The opacity of the rectangle border in the range 0..1. The default value is 1 which produces a
	// fully opaque border.
	BorderOpacity float32 `wire:"borderOpacity"`
	// The rotation angle in degrees applied to the rectangle. Positive values rotate
	// counter-clockwise. The default value is 0 which produces no rotation.
	RotationDegrees float32 `wire:"rotationDegrees"`
	// The pivot point used when rotating this rectangle. The default value is TopLeft.
	RotationPivot PdfRotationPivot `wire:"rotationPivot"`
	// Accessibility metadata used when the host PdfDocument is tagged. The default structure type is
	// Artifact, marking the element as decorative graphic excluded from the structure tree.
	Accessibility *PdfAccessibilityProperties `wire:"accessibility"`
}

// NewPdfRoundedRectangleElement creates a PdfRoundedRectangleElement with the native default values.
func NewPdfRoundedRectangleElement() *PdfRoundedRectangleElement {
	v := &PdfRoundedRectangleElement{}
	v.Border = NewPdfLineStyle()
	v.FillColor = PdfColorNone
	v.BorderColor = PdfColorBlack
	v.FillOpacity = 1
	v.BorderOpacity = 1
	v.RotationPivot = PdfRotationPivotTopLeft
	v.Accessibility = NewPdfAccessibilityProperties()
	return v
}

// NewPdfRoundedRectangleElementAt initializes a new instance of the PdfRoundedRectangleElement
// class with the specified position, dimensions and corner radius.
func NewPdfRoundedRectangleElementAt(x float32, y float32, width float32, height float32, cornerRadius float32) *PdfRoundedRectangleElement {
	v := NewPdfRoundedRectangleElement()
	v.X = x
	v.Y = y
	v.Width = width
	v.Height = height
	v.CornerRadius = cornerRadius
	return v
}

// PdfRtfElement: An RTF document rendered in the pages of a PDF document being created. The content
// starts at a position in the current page and flows to as many new pages as it needs, laid out
// inside the margins of the PDF document, and keeps its formatting, headings, links and images.
type PdfRtfElement struct {
	rtfData []byte `wire:"rtfData"`
	// The X position where the content starts, in points and relative to the top left corner of the
	// content area of the current page, inside the margins. The content keeps this left offset on the
	// next pages.
	X float32 `wire:"x"`
	// The Y position where the content starts, in points and relative to the top left corner of the
	// content area of the current page, inside the margins. On the next pages the content starts at
	// the top margin.
	Y float32 `wire:"y"`
	// The width of the content in points, or 0 to extend it to the right margin of the page.
	Width float32 `wire:"width"`
	// The zoom of the rendered content in percents, from 10 to 200. The default is 100.
	Zoom float64 `wire:"zoom"`
	// True to scale down the content as much as needed to show entirely an element wider than the
	// content area, such as a table whose columns hold codes or addresses that cannot be broken
	// between letters, which also makes the rest of the content smaller. Images are reduced to the
	// width of the content area and long words are wrapped on their own, so the option is normally not
	// needed; it matters only for documents with content wider than the content area. The default is
	// false.
	FitWideContentToPage bool `wire:"fitWideContentToPage"`
	// True to add a bookmark for each heading of the RTF document to the outline of the PDF document.
	// The default is false.
	GenerateDocumentOutline bool `wire:"generateDocumentOutline"`
	// The TrueType or OpenType font files made available to the content, in addition to the fonts
	// installed on the machine; a font file provides the family it is named after, so it also takes
	// the place of a font of that name that is not installed.
	FontFiles []string `wire:"fontFiles,fontfiles"`
	// The TrueType or OpenType font files used for the characters that the fonts of the content do not
	// provide, such as the fonts of other scripts.
	FallbackFontFiles []string `wire:"fallbackFontFiles,fontfiles"`
}

func newPdfRtfElement() *PdfRtfElement {
	v := &PdfRtfElement{}
	v.Zoom = 100
	return v
}

// PdfSecurityInfo: Represents security-related information extracted from a loaded PDF document.
// Includes encryption status, permission flags and encryption algorithm details.
type PdfSecurityInfo struct {
	// Indicates whether the PDF document is encrypted.
	IsEncrypted bool `wire:"isEncrypted"`
	// Indicates whether the document was opened using the owner password (full permissions).
	IsOwnerPasswordUsed bool `wire:"isOwnerPasswordUsed"`
	// Indicates whether printing is allowed.
	CanPrint bool `wire:"canPrint"`
	// Indicates whether printing at high resolution is allowed.
	CanPrintHighResolution bool `wire:"canPrintHighResolution"`
	// Indicates whether editing existing content is allowed.
	CanEditContent bool `wire:"canEditContent"`
	// Indicates whether copying content is allowed.
	CanCopyContent bool `wire:"canCopyContent"`
	// Indicates whether editing annotations is allowed.
	CanEditAnnotations bool `wire:"canEditAnnotations"`
	// Indicates whether filling in form fields is allowed.
	CanFillFormFields bool `wire:"canFillFormFields"`
	// Indicates whether assembling the document (e.g., page manipulation) is allowed.
	CanAssembleDocument bool `wire:"canAssembleDocument"`
	// Indicates whether screen readers can access the content.
	CanCopyAccessibilityContent bool `wire:"canCopyAccessibilityContent"`
	// The key size used for encrypting the document (e.g., 40-bit, 128-bit, 256-bit).
	KeySize EncryptionKeySize `wire:"keySize"`
	// The encryption algorithm used (e.g., RC4, AES).
	EncryptionAlgorithm EncryptionAlgorithm `wire:"encryptionAlgorithm"`
}

// NewPdfSecurityInfo creates a PdfSecurityInfo with the native default values.
func NewPdfSecurityInfo() *PdfSecurityInfo {
	v := &PdfSecurityInfo{}
	return v
}

// PdfSecurityOptions: This class encapsulates the options to control the PDF document security like
// permissions, encryption, password protection.
type PdfSecurityOptions struct {
	// Can assemble the PDF document generated by the HTML to PDF converter (create bookmarks,
	// thumbnail images or insert, rotate, delete pages). This property has effect when a 128 bit key
	// is used.
	CanAssembleDocument bool `wire:"canAssembleDocument"`
	// Can copy the content of the PDF document generated by the HTML to PDF converter.
	CanCopyContent bool `wire:"canCopyContent"`
	// Can extract the content of the PDF document for accessibility purposes. The content of a tagged
	// document stays available to assistive technology regardless of this value, as PDF/UA requires.
	CanCopyAccessibilityContent bool `wire:"canCopyAccessibilityContent"`
	// Can edit the annotations of the PDF document generated by the HTML to PDF converter.
	CanEditAnnotations bool `wire:"canEditAnnotations"`
	// Can edit the content of the PDF document generated by the HTML to PDF converter.
	CanEditContent bool `wire:"canEditContent"`
	// Can fill the form fields in the PDF document generated by the HTML to PDF converter. This
	// property has effect when a 128 bit key is used. To disable form filling the CanEditContent and
	// CanEditAnnotations must be set on false.
	CanFillFormFields bool `wire:"canFillFormFields"`
	// Can print the PDF document generated by the HTML to PDF converter. When this property is set to
	// false the printing of the PDF document is disabled in a PDF viewer.
	CanPrint bool `wire:"canPrint"`
	// Can print the PDF document at high resolution. When this property is set to false and printing
	// is allowed, the PDF viewer prints the document at a reduced quality. The default is true.
	CanPrintHighResolution bool `wire:"canPrintHighResolution"`
	// The dimension of the encryption key in the PDF document generated by the HTML to PDF converter.
	// When this property is not set, a 128 bit key is used for PDF 1.x documents and a 256 bit key is
	// used for PDF 2.0 documents, like the PDF/UA-2 documents.
	KeySize EncryptionKeySize `wire:"keySize"`
	// The encryption algorithm used to encrypt the PDF document generated by the HTML to PDF
	// converter. When this property is not set, the RC4 algorithm is used for PDF 1.x documents and
	// the AES algorithm is used for PDF 2.0 documents, like the PDF/UA-2 documents. PDF 2.0 documents
	// encrypted with AES and a 256 bit key use the encryption revision 6 defined in ISO 32000-2.
	EncryptionAlgorithm EncryptionAlgorithm `wire:"encryptionAlgorithm"`
	// The password required to change permissions of the PDF document generated by the HTML to PDF
	// converter, like printing or editing. If the OwnerPassword property is an empty string and the
	// UserPassword is not empty, the OwnerPassword will be automatically assigned with the value from
	// UserPassword and when the PDF document is opened in the viewer using the user password (which is
	// also the owner password) all the operations like printing, copying, etc will be allowed.
	OwnerPassword string `wire:"ownerPassword"`
	// The password required to open the PDF document generated by the HTML to PDF converter. If the
	// OwnerPassword property is an empty string and the UserPassword is not empty, the OwnerPassword
	// will be automatically assigned with the value from UserPassword and when the PDF document is
	// opened in the viewer using the user password (which is also the owner password) all the
	// operations like printing, copying, etc will be allowed.
	UserPassword string `wire:"userPassword"`
}

// NewPdfSecurityOptions creates a PdfSecurityOptions with the native default values.
func NewPdfSecurityOptions() *PdfSecurityOptions {
	v := &PdfSecurityOptions{}
	v.CanAssembleDocument = true
	v.CanCopyContent = true
	v.CanCopyAccessibilityContent = true
	v.CanEditAnnotations = true
	v.CanEditContent = true
	v.CanFillFormFields = true
	v.CanPrint = true
	v.CanPrintHighResolution = true
	v.KeySize = EncryptionKeySizeEncryptKey128Bit
	v.EncryptionAlgorithm = EncryptionAlgorithmRC4
	return v
}

// PdfSignatureField: An empty signature field placed in a page of the document, to be signed later
// by a digital signature with the same field name. A form with a field for each signer is prepared
// this way, and each signer fills in a field in turn.
type PdfSignatureField struct {
	// The field name. A digital signature with this field name is placed in the field.
	Name string `wire:"name"`
	// The 1-based number of the page where the field is placed.
	PageNumber int `wire:"pageNumber"`
	// The left position of the field in the page, in points.
	X float32 `wire:"x"`
	// The top position of the field in the page, in points.
	Y float32 `wire:"y"`
	// The width of the field, in points.
	Width float32 `wire:"width"`
	// The height of the field, in points.
	Height float32 `wire:"height"`
	// The description of the field shown by PDF viewers as a tooltip and read by assistive technology.
	// The field name is used when it is not set.
	Description string `wire:"description"`
}

// NewPdfSignatureField creates a PdfSignatureField with the native default values.
func NewPdfSignatureField() *PdfSignatureField {
	v := &PdfSignatureField{}
	return v
}

// NewPdfSignatureFieldAt creates an empty signature field.
func NewPdfSignatureFieldAt(name string, pageNumber int, x float32, y float32, width float32, height float32) *PdfSignatureField {
	v := NewPdfSignatureField()
	v.Name = name
	v.PageNumber = pageNumber
	v.X = x
	v.Y = y
	v.Width = width
	v.Height = height
	return v
}

// NewPdfSignatureFieldIn creates an empty signature field in the given rectangle of a page, for
// example the rectangle where a HTML element was rendered, as returned by the HTML to PDF
// converter.
func NewPdfSignatureFieldIn(name string, pageNumber int, bounds PdfRectangleF) *PdfSignatureField {
	v := NewPdfSignatureField()
	v.Name = name
	v.PageNumber = pageNumber
	v.X = bounds.X
	v.Y = bounds.Y
	v.Width = bounds.Width
	v.Height = bounds.Height
	return v
}

// PdfSignatureInfo: Represents digital signature information extracted from a loaded PDF document.
// Reports the presence and metadata of signatures, but does NOT validate cryptographic integrity,
// certificate trust chains, or timestamp validity. Use a dedicated validator for cryptographic
// verification.
type PdfSignatureInfo struct {
	// Indicates whether the loaded PDF contains at least one digital signature.
	IsSigned bool `wire:"isSigned"`
	// The number of digital signatures present in the loaded PDF.
	SignatureCount int `wire:"signatureCount"`
	// Indicates whether the loaded PDF is certified. Certified documents may forbid further
	// modifications; see CertificationLevel.
	IsCertified bool `wire:"isCertified"`
	// The modification permissions allowed by the certification signature, or null if the document is
	// not certified. A document certified with NoChanges does not accept a new signature; with the
	// other levels the new signature is saved as an incremental update that keeps the certification
	// valid.
	CertificationLevel *PdfCertificationLevel `wire:"certificationLevel"`
	// Indicates whether at least one signature in the document is a document timestamp signature.
	ContainsTimestamp bool `wire:"containsTimestamp"`
}

// NewPdfSignatureInfo creates a PdfSignatureInfo with the native default values.
func NewPdfSignatureInfo() *PdfSignatureInfo {
	v := &PdfSignatureInfo{}
	return v
}

// PdfSizeF: A size in points: a width and a height.
type PdfSizeF struct {
	// The width in points.
	Width float32 `wire:"width"`
	// The height in points.
	Height float32 `wire:"height"`
}

// NewPdfSizeF creates a PdfSizeF with the native default values.
func NewPdfSizeF() *PdfSizeF {
	v := &PdfSizeF{}
	return v
}

// NewPdfSizeFOf creates a size with the given width and height.
func NewPdfSizeFOf(width float32, height float32) *PdfSizeF {
	v := NewPdfSizeF()
	v.Width = width
	v.Height = height
	return v
}

// PdfSubmitFormAction: An action that submits the form field values to a URL.
type PdfSubmitFormAction struct {
	// The URL that receives the submitted values.
	Url string `wire:"url"`
	// The format of the submitted data. The default value is Html.
	Format PdfSubmitFormat `wire:"format"`
	// How the submission is performed by the PDF viewer. The default value is NativePdfAction.
	Behavior PdfSubmitBehavior `wire:"behavior"`
	// A flag indicating if the HTML submission uses the HTTP GET method instead of POST. It applies
	// only to the Html format. The default value is false.
	UseHttpGet bool `wire:"useHttpGet"`
	// The names of the fields to submit. All the fields are submitted when no names are set. When
	// ExcludeFields is true, all the fields except the named ones are submitted.
	FieldNames []string `wire:"fieldNames"`
	// A flag indicating if FieldNames lists the fields to exclude from the submission instead of the
	// fields to submit. The default value is false.
	ExcludeFields bool `wire:"excludeFields"`
	// A flag indicating if the fields without a value are submitted too. The default value is true.
	IncludeEmptyFields bool `wire:"includeEmptyFields"`
	// A flag indicating if the annotations of the document are submitted together with the field
	// values, for the Fdf and Xfdf formats. The default value is false.
	IncludeAnnotations bool `wire:"includeAnnotations"`
	// A flag indicating if the dates are submitted in a canonical format. The default value is false.
	CanonicalDateFormat bool `wire:"canonicalDateFormat"`
	// Next is the action run after this one, or nil.
	Next PdfFieldAction `wire:"next"`
}

func newPdfSubmitFormAction() *PdfSubmitFormAction {
	v := &PdfSubmitFormAction{}
	v.Format = PdfSubmitFormatHtml
	v.Behavior = PdfSubmitBehaviorNativePdfAction
	v.IncludeEmptyFields = true
	return v
}

func (v *PdfSubmitFormAction) actionNext() *PdfFieldAction { return &v.Next }

// NewPdfSubmitFormAction creates an action that submits the form field values to a URL.
func NewPdfSubmitFormAction(url string) *PdfSubmitFormAction {
	v := newPdfSubmitFormAction()
	v.Url = url
	return v
}

// PdfTaggedImage: An image or a drawing tagged as a figure.
type PdfTaggedImage struct {
	// The 1-based number of the page that shows the image.
	PageNumber int `wire:"pageNumber"`
	// The 0-based index of the image among the tagged images of its page.
	Index int `wire:"index"`
	// The bounds of the image on the page in points, measured from the top left corner of the page.
	Bounds PdfRectangleF `wire:"bounds"`
	// The alternative text of the image.
	AlternativeText string `wire:"alternativeText"`
	// True for a drawing made of lines and curves, such as a chart or a diagram, false for an image.
	IsDrawing bool `wire:"isDrawing"`
}

// NewPdfTaggedImage creates a PdfTaggedImage with the native default values.
func NewPdfTaggedImage() *PdfTaggedImage {
	v := &PdfTaggedImage{}
	return v
}

// PdfTaggingResult: What the tagging added to the document, available from Result after AutoTag.
type PdfTaggingResult struct {
	// True when the loaded document was already a tagged PDF and its tags were kept.
	AlreadyTagged bool `wire:"alreadyTagged"`
	// The language of the tagged document.
	Language string `wire:"language"`
	// The title of the tagged document.
	Title string `wire:"title"`
	// The number of headings.
	Headings int `wire:"headings"`
	// The number of paragraphs.
	Paragraphs int `wire:"paragraphs"`
	// The number of lists.
	Lists int `wire:"lists"`
	// The number of list items.
	ListItems int `wire:"listItems"`
	// The number of tables.
	Tables int `wire:"tables"`
	// The number of captions of figures and tables.
	Captions int `wire:"captions"`
	// The number of footnotes.
	Notes int `wire:"notes"`
	// The number of entries of the table of contents.
	TableOfContentsItems int `wire:"tableOfContentsItems"`
	// The number of links.
	Links int `wire:"links"`
	// The number of form fields.
	FormFields int `wire:"formFields"`
	// The number of annotations other than links and form fields.
	Annotations int `wire:"annotations"`
	// The number of bookmarks added to the document.
	Bookmarks int `wire:"bookmarks"`
	// The images tagged as figures, with the alternative text each one received.
	Images []*PdfTaggedImage `wire:"images"`
	// The 1-based numbers of the pages that show only an image, as scanned pages do. Their text can be
	// tagged after it is recognized.
	PagesWithoutText []int `wire:"pagesWithoutText"`
	// The 1-based numbers of the pages whose content could not be read. These pages were left as they
	// were.
	UntaggedPages []int `wire:"untaggedPages"`
	// The names of the fonts of the document that are not embedded. PDF/UA requires embedded fonts.
	FontsNotEmbedded []string `wire:"fontsNotEmbedded"`
	// The names of the fonts of the document that were replaced by embedded fonts.
	StandardFontsReplaced []string `wire:"standardFontsReplaced"`
	// The names of the fonts of the document whose characters have no Unicode values. PDF/UA requires
	// Unicode values for all the text.
	FontsWithoutUnicode []string `wire:"fontsWithoutUnicode"`
}

// NewPdfTaggingResult creates a PdfTaggingResult with the native default values.
func NewPdfTaggingResult() *PdfTaggingResult {
	v := &PdfTaggingResult{}
	return v
}

// PdfTemplate: Represents a reusable template object.
type PdfTemplate struct {
	// Gets or sets the X position of the template in the PDF pages relative to the top left of the
	// page. This property cannot be changed after the template was drawn on a page.
	X int `wire:"x"`
	// Gets or sets the Y position of the template in the PDF pages relative to the top left of the
	// page. This property cannot be changed after the template was drawn on a page.
	Y int `wire:"y"`
	// Gets the template width in points.
	Width int `wire:"width"`
	// Gets the template height in points.
	Height int `wire:"height"`
	// Specifies the horizontal alignment of the template on the PDF page. Takes precedence over the X
	// coordinate when set to a value other than None. The default value is None. This property cannot
	// be changed after the template was drawn on a page.
	HorizontalAlign PdfTemplateHorizontalAlign `wire:"horizontalAlign"`
	// Specifies the vertical alignment of the template on the PDF page. Takes precedence over the Y
	// coordinate when set to a value other than None. The default value is None. This property cannot
	// be changed after the template was drawn on a page.
	VerticalAlign PdfTemplateVerticalAlign `wire:"verticalAlign"`
	// True to draw the template under the content of the pages, as a background, false to draw it over
	// the content. The default is false.
	RenderUnderContent bool `wire:"renderUnderContent"`
	// The opacity as a value between 0 and 1 to be applied to entire template. For example, setting
	// this property to 0.75 will lower the opacity to 75% . The default value is 1 and the rendered
	// PDF content will have its original opacity.
	Opacity float32 `wire:"opacity"`
	// Rotation angle in degrees applied to the entire template. Positive values rotate
	// counter-clockwise. Default is 0 (no rotation). This property cannot be changed after the
	// template was drawn on a page.
	RotationDegrees float32 `wire:"rotationDegrees"`
	// Pivot used when rotating the template. The default value is TopLeft. This property cannot be
	// changed after the template was drawn on a page.
	RotationPivot PdfRotationPivot `wire:"rotationPivot"`
	// Specifies whether the template should be displayed on the first page of the PDF document The
	// default value is true.
	ShowInFirstPage bool `wire:"showInFirstPage"`
	// Specifies whether the template should be displayed on odd-numbered pages of the PDF document The
	// default value is true.
	ShowInOddPages bool `wire:"showInOddPages"`
	// Specifies whether the template should be displayed on even-numbered pages of the PDF document
	// The default value is true.
	ShowInEvenPages bool `wire:"showInEvenPages"`
	commands        []*pdfCommand
}

// NewPdfTemplate creates a PdfTemplate with the native default values.
func NewPdfTemplate() *PdfTemplate {
	v := &PdfTemplate{}
	v.HorizontalAlign = PdfTemplateHorizontalAlignNone
	v.VerticalAlign = PdfTemplateVerticalAlignNone
	v.Opacity = 1
	v.RotationPivot = PdfRotationPivotTopLeft
	v.ShowInFirstPage = true
	v.ShowInOddPages = true
	v.ShowInEvenPages = true
	return v
}

// PdfTextAnnotation: Represents a sticky-note style annotation displayed as a clickable icon on a
// specific page of the PDF. Clicking the icon opens a popup with the note text. The annotation also
// appears in the viewer's Comments panel alongside any other comments. Use Create to create an
// instance, then pass it to AddTextAnnotation on the document, editor or merger.
type PdfTextAnnotation struct {
	// 1-based page number on which the annotation icon is placed.
	PageNumber int `wire:"pageNumber"`
	// The X coordinate of the annotation icon's top-left corner, in points, measured from the left
	// edge of the page content area.
	X float32 `wire:"x"`
	// The Y coordinate of the annotation icon's top-left corner, in points, measured from the top of
	// the page content area.
	Y float32 `wire:"y"`
	// Width of the icon, in points. Default is 24.
	Width float32 `wire:"width"`
	// Height of the icon, in points. Default is 24.
	Height float32 `wire:"height"`
	// The note text shown in the popup and the Comments panel. Required for accessibility (PDF/UA) --
	// the value supplied at construction time is also used as the screen-reader text.
	Contents string `wire:"contents"`
	// Optional author name displayed in the popup title and the Comments panel (for example, "Reviewed
	// by John"). When null, no author is recorded.
	Author string `wire:"author"`
	// Icon used for the annotation marker. Default is Note.
	Icon PdfTextAnnotationIcon `wire:"icon"`
	// When true, the popup is displayed expanded as soon as the page is opened. Default is false.
	Open bool `wire:"open"`
}

// NewPdfTextAnnotation creates a PdfTextAnnotation with the native default values.
func NewPdfTextAnnotation() *PdfTextAnnotation {
	v := &PdfTextAnnotation{}
	v.PageNumber = 1
	v.Width = 24
	v.Height = 24
	v.Icon = PdfTextAnnotationIconNote
	return v
}

// PdfTextElement: Represents a block of text to be rendered in a PDF document. Supports
// positioning, styling and multi-page continuation.
type PdfTextElement struct {
	// The X position of the text block, in points and relative to the top left corner of the content
	// area of the page in a document, of the page in an edited document or of the template.
	X float32 `wire:"x"`
	// The Y position of the text block, in points and relative to the top left corner of the content
	// area of the page in a document, of the page in an edited document or of the template.
	Y float32 `wire:"y"`
	// The width of the text block. If zero or negative, the available page width is used.
	Width float32 `wire:"width"`
	// The height of the text block. If zero or negative, the available page height is used.
	Height float32 `wire:"height"`
	// The text content to be rendered. Supports placeholder variables such as {page_number} and
	// {total_pages} which are replaced with their actual values in the rendered PDF. Placeholders also
	// work when the text is added inside a PdfTemplate that is repeated across PDF pages.
	Text string `wire:"text"`
	// The font used to render the text content created by PdfFontManager.
	Font *PdfFont `wire:"font"`
	// The horizontal alignment of the text.
	Alignment PdfTextAlignment `wire:"alignment"`
	// The line spacing multiplier used when rendering text. This value is multiplied by the font size
	// to determine the space between lines. If zero, a default value of 1.2 is used.
	Leading float32 `wire:"leading"`
	// When true, text that does not fit on the page continues on the next pages. In a PdfDocument the
	// next pages are new pages and the margins of the document apply. In a PdfEditor the next pages
	// are the following pages of the document, or pages inserted after the current one when
	// InsertContinuationPages is true, and the ContinuationTopMargin and ContinuationBottomMargin
	// properties give the area of the pages the text can use. The default value is false.
	ContinueOnNextPage bool `wire:"continueOnNextPage"`
	// In a PdfEditor, when true, the pages where the text continues are inserted after the page where
	// it starts, so the following pages of the document keep their content. When false, the default,
	// the text continues on the following pages of the document and new pages are added only at its
	// end. Has no effect in a PdfDocument.
	InsertContinuationPages bool `wire:"insertContinuationPages"`
	// In a PdfEditor, the distance in points from the top of the pages where the text continues to the
	// top of the continued text. Has no effect in a PdfDocument, where the top margin of the document
	// applies. The default value is 0.
	ContinuationTopMargin float32 `wire:"continuationTopMargin"`
	// In a PdfEditor, the distance in points from the bottom of the pages to the lowest point the text
	// can reach on each page, starting with the page where it starts. Has no effect in a PdfDocument,
	// where the bottom margin of the document applies. The default value is 0.
	ContinuationBottomMargin float32 `wire:"continuationBottomMargin"`
	// The direction in which the text is rendered (LTR or RTL) Default is LeftToRight.
	Direction PdfTextDirection `wire:"direction"`
	// Rotation angle in degrees applied to the entire text block. Positive values rotate
	// counter-clockwise. Default is 0 (no rotation).
	RotationDegrees float32 `wire:"rotationDegrees"`
	// Gets or sets the pivot point used when rotating this element. The pivot determines which point
	// of the element's bounding box remains fixed during rotation. The default value is TopLeft.
	RotationPivot PdfRotationPivot `wire:"rotationPivot"`
	// Opacity of the rendered text (0..1). Default is 1 (fully opaque).
	Opacity float32 `wire:"opacity"`
	// Optional background color drawn behind the text on each page where the text is rendered. The
	// background covers the area available to the text on the page and follows the rotation of the
	// element. When null, the default, no background is drawn.
	BackgroundColor PdfColor `wire:"backgroundColor"`
	// The opacity of the background color in the range 0..1. The default value is 1 which produces a
	// fully opaque background.
	BackgroundOpacity float32 `wire:"backgroundOpacity"`
	// An optional offset (positive or negative) applied to the current page number when replacing the
	// {page_number} placeholder. The default value is 0.
	PageNumberOffset int `wire:"pageNumberOffset"`
	// An optional offset (positive or negative) applied to the total number of pages when replacing
	// the {total_pages} placeholder. The default value is 0.
	TotalPagesOffset int `wire:"totalPagesOffset"`
	// Accessibility metadata used when the host PdfDocument is tagged. The default structure type for
	// a text block is Paragraph; set StructureType to Heading1..Heading6 for headings, or to Artifact
	// for decorative fragments.
	Accessibility *PdfAccessibilityProperties `wire:"accessibility"`
	// OnBeforePageRender is called once for every page the text flows onto, just before that page's
	// fragment is written, so what the callback draws ends up under the text. Over a service the
	// drawing has already happened, so the callback runs on the measurement and the text is then
	// written fragment by fragment.
	OnBeforePageRender func(*PdfTextPageRenderInfo) `wire:"-"`
	// OnAfterPageRender is called once for every page the text flows onto, just after that page's
	// fragment is written: the place to draw a border or any decoration that follows the text
	// extent on each page.
	OnAfterPageRender func(*PdfTextPageRenderInfo) `wire:"-"`
	// OnPageRendered is called once for every page the text was rendered on, with the page number and
	// the bounds of the text on that page. The text is measured when it is added and the callback runs
	// with the measured fragments.
	OnPageRendered func(pageNumber int, bounds PdfRectangleF) `wire:"-"`
}

// NewPdfTextElement creates a PdfTextElement with the native default values.
func NewPdfTextElement() *PdfTextElement {
	v := &PdfTextElement{}
	v.Alignment = PdfTextAlignmentLeft
	v.Direction = PdfTextDirectionLeftToRight
	v.RotationPivot = PdfRotationPivotTopLeft
	v.Opacity = 1
	v.BackgroundColor = PdfColorNone
	v.BackgroundOpacity = 1
	v.Accessibility = NewPdfAccessibilityProperties()
	return v
}

// NewPdfTextElementWithFont initializes a new instance of the PdfTextElement class with the
// specified text and font. Use PdfFontManager to create the font.
func NewPdfTextElementWithFont(text string, font *PdfFont) *PdfTextElement {
	v := NewPdfTextElement()
	v.Text = text
	v.Font = font
	return v
}

// PdfTextField: A text field of an interactive form, where the user types a single line or several
// lines of text.
type PdfTextField struct {
	// The text displayed in the field. The default value is an empty text.
	Text string `wire:"text"`
	// The text restored in the field when the form is reset. The Text is used when it is not set.
	DefaultText string `wire:"defaultText"`
	// The font of the text. A standard Helvetica font of 12 points is used when it is not set.
	Font *PdfFont `wire:"font"`
	// A flag indicating if the font size is chosen automatically to fit the text in the field,
	// ignoring the size of Font. The default value is false.
	AutoFontSize bool `wire:"autoFontSize"`
	// The horizontal alignment of the text in the field. The default value is Left.
	Alignment PdfTextAlignment `wire:"alignment"`
	// A flag indicating if the field accepts several lines of text. The default value is false.
	Multiline bool `wire:"multiline"`
	// A flag indicating if the typed characters are displayed as asterisks. The default value is
	// false.
	Password bool `wire:"password"`
	// The maximum number of characters the user can type, or 0 for no limit. The default value is 0.
	MaxLength int `wire:"maxLength"`
	// A flag indicating if the field is divided into equal cells, one for each character, which
	// requires a MaxLength. The default value is false.
	Comb bool `wire:"comb"`
	// A flag indicating if the text cannot scroll beyond the field bounds, so the user cannot type
	// more than the field can display. The default value is false.
	DoNotScroll bool `wire:"doNotScroll"`
	// A flag indicating if the PDF viewer does not spell check the text. The default value is false.
	DoNotSpellCheck bool `wire:"doNotSpellCheck"`
	// A flag indicating if the text is the path of a file whose contents are submitted with the form.
	// The default value is false.
	FileSelect bool `wire:"fileSelect"`
	// The properties inherited from PdfWidgetFormField.
	PdfWidgetFormField
}

func newPdfTextField() *PdfTextField {
	v := &PdfTextField{}
	v.PdfWidgetFormField = *newPdfWidgetFormField()
	v.Alignment = PdfTextAlignmentLeft
	return v
}

// NewPdfTextField creates a text field.
func NewPdfTextField(name string, pageNumber int, x float32, y float32, width float32, height float32) *PdfTextField {
	v := newPdfTextField()
	v.Name = name
	v.PageNumber = pageNumber
	v.X = x
	v.Y = y
	v.Width = width
	v.Height = height
	return v
}

// NewPdfTextFieldIn creates a text field in the given rectangle of a page.
func NewPdfTextFieldIn(name string, pageNumber int, bounds PdfRectangleF) *PdfTextField {
	v := newPdfTextField()
	v.Name = name
	v.PageNumber = pageNumber
	v.X = bounds.X
	v.Y = bounds.Y
	v.Width = bounds.Width
	v.Height = bounds.Height
	return v
}

// PdfTextMatch: A text found in a page by FindText or FindPersonalData, with the areas it covers,
// one for each line, measured in points from the top left corner of the displayed page.
type PdfTextMatch struct {
	// The 1-based number of the page.
	PageNumber int `wire:"pageNumber"`
	// The text found.
	Text string `wire:"text"`
	// The bounds of the text on each line it occupies.
	Bounds []PdfRectangleF `wire:"bounds"`
	// The corners of the text on each line it occupies, following the direction of the text, which
	// gives the exact area of rotated text.
	Quads []PdfQuadF `wire:"quads"`
	// The kind of personal data found by FindPersonalData, or None for a text found by the other
	// searches.
	PersonalDataType PdfPersonalDataTypes `wire:"personalDataType"`
	search           wireMap
	searchIndex      int
}

// NewPdfTextMatch creates a PdfTextMatch with the native default values.
func NewPdfTextMatch() *PdfTextMatch {
	v := &PdfTextMatch{}
	return v
}

// PdfToImageConversionInfo: Holds information about the result of a PDF to Image conversion. This
// object is populated after the conversion completes and is exposed via the ConversionInfo property
// of the PDF to Image converter.
type PdfToImageConversionInfo struct {
	// Gets the number of PDF pages within the specified range that were converted to images.
	PageCount int `wire:"pageCount"`
}

// NewPdfToImageConversionInfo creates a PdfToImageConversionInfo with the native default values.
func NewPdfToImageConversionInfo() *PdfToImageConversionInfo {
	v := &PdfToImageConversionInfo{}
	return v
}

// PdfToTextConversionInfo: Holds information about the result of a PDF to Text conversion. This
// object is populated after the conversion completes and is exposed via the ConversionInfo property
// of the PDF to Text converter.
type PdfToTextConversionInfo struct {
	// Gets the number of PDF pages within the specified range that were converted to text.
	PageCount int `wire:"pageCount"`
}

// NewPdfToTextConversionInfo creates a PdfToTextConversionInfo with the native default values.
func NewPdfToTextConversionInfo() *PdfToTextConversionInfo {
	v := &PdfToTextConversionInfo{}
	return v
}

// PdfWidgetFormField: The base class of the form fields displayed in one rectangle of a page. The
// position is given in points from the top left corner of the content area of the page, inside the
// margins, in a document being created, and from the top left corner of the page in an edited
// document.
type PdfWidgetFormField struct {
	// The 1-based number of the page where the field is placed.
	PageNumber int `wire:"pageNumber"`
	// The left position of the field, in points, from the left margin of a document being created or
	// from the left edge of the page of an edited document.
	X float32 `wire:"x"`
	// The top position of the field, in points, from the top margin of a document being created or
	// from the top edge of the page of an edited document.
	Y float32 `wire:"y"`
	// The width of the field, in points.
	Width float32 `wire:"width"`
	// The height of the field, in points.
	Height float32 `wire:"height"`
	// The color of the field border, or null for no border. The default value is null.
	BorderColor PdfColor `wire:"borderColor"`
	// The width of the field border, in points. The default value is 1.
	BorderWidth float32 `wire:"borderWidth"`
	// The style of the field border. The default value is Solid.
	BorderStyle PdfFormFieldBorderStyle `wire:"borderStyle"`
	// The background color of the field, or null for a transparent background. The default value is
	// null.
	BackgroundColor PdfColor `wire:"backgroundColor"`
	// The visibility of the field on screen and in print. The default value is Visible.
	Visibility PdfFormFieldVisibility `wire:"visibility"`
	// The properties inherited from PdfFormField.
	PdfFormField
}

func newPdfWidgetFormField() *PdfWidgetFormField {
	v := &PdfWidgetFormField{}
	v.PdfFormField = *newPdfFormField()
	v.BorderColor = PdfColorNone
	v.BorderWidth = 1
	v.BorderStyle = PdfFormFieldBorderStyleSolid
	v.BackgroundColor = PdfColorNone
	v.Visibility = PdfFormFieldVisibilityVisible
	return v
}

// PdfWordElement: A Word document rendered in the pages of a PDF document being created. The
// content starts at a position in the current page and flows to as many new pages as it needs, laid
// out inside the margins of the PDF document, and keeps its structure, headings, links and images.
type PdfWordElement struct {
	wordData []byte `wire:"wordData"`
	// The X position where the content starts, in points and relative to the top left corner of the
	// content area of the current page, inside the margins. The content keeps this left offset on the
	// next pages.
	X float32 `wire:"x"`
	// The Y position where the content starts, in points and relative to the top left corner of the
	// content area of the current page, inside the margins. On the next pages the content starts at
	// the top margin.
	Y float32 `wire:"y"`
	// The width of the content in points, or 0 to extend it to the right margin of the page.
	Width float32 `wire:"width"`
	// The zoom of the rendered content in percents, from 10 to 200. The default is 100.
	Zoom float64 `wire:"zoom"`
	// True to scale down the content as much as needed to show entirely an element wider than the
	// content area, such as a table whose columns hold codes or addresses that cannot be broken
	// between letters, which also makes the rest of the content smaller. Images are reduced to the
	// width of the content area and long words are wrapped on their own, so the option is normally not
	// needed; it matters only for documents with content wider than the content area. The default is
	// false.
	FitWideContentToPage bool `wire:"fitWideContentToPage"`
	// True to keep the page breaks of the Word document. The default is true.
	ProcessPageBreakMarks bool `wire:"processPageBreakMarks"`
	// True to add a bookmark for each heading of the Word document to the outline of the PDF document.
	// The default is false.
	GenerateDocumentOutline bool `wire:"generateDocumentOutline"`
	// Gets or sets the password to open the Word document, when the document is protected with a
	// password.
	OpenPassword string `wire:"openPassword"`
	// True to render the content with the fonts stored in the Word document by its author, when it has
	// any. The default is true.
	UseEmbeddedFonts bool `wire:"useEmbeddedFonts"`
	// The TrueType or OpenType font files made available to the content, in addition to the fonts
	// installed on the machine; a font file provides the family it is named after, so it also takes
	// the place of a font of that name that is not installed.
	FontFiles []string `wire:"fontFiles,fontfiles"`
	// The TrueType or OpenType font files used for the characters that the fonts of the content do not
	// provide, such as the fonts of other scripts.
	FallbackFontFiles []string `wire:"fallbackFontFiles,fontfiles"`
}

func newPdfWordElement() *PdfWordElement {
	v := &PdfWordElement{}
	v.Zoom = 100
	v.ProcessPageBreakMarks = true
	v.UseEmbeddedFonts = true
	return v
}

// ProxyOptions: The network proxy used to load the HTML page and its resources. The proxy is used
// when Type is not None and a host name is set.
type ProxyOptions struct {
	// The type of the proxy. The default value is None.
	Type NetworkProxyType `wire:"type"`
	// The host name or the IP address of the proxy.
	HostName string `wire:"hostName"`
	// The port number of the proxy.
	PortNumber int `wire:"portNumber"`
	// The username sent when a HTTP proxy requires authentication.
	Username string `wire:"username"`
	// The password sent when a HTTP proxy requires authentication.
	Password string `wire:"password"`
	// The hosts accessed directly, without the proxy. An entry can be a host name, an IP address, a
	// domain with its subdomains ("*.example.com") or a CIDR range ("10.0.0.0/8"). The local machine
	// is always accessed directly.
	BypassedHosts []string `wire:"bypassedHosts"`
}

// NewProxyOptions creates a ProxyOptions with the native default values.
func NewProxyOptions() *ProxyOptions {
	v := &ProxyOptions{}
	v.Type = NetworkProxyTypeNone
	return v
}

// RtfToPdfConversionInfo: Information about the result of a RTF to PDF conversion: the pages
// produced and the pages inserted before and after them.
type RtfToPdfConversionInfo struct {
	// The number of pages inserted before the converted content: the external documents and the table
	// of contents.
	TotalPagesInsertedBefore int `wire:"totalPagesInsertedBefore"`
	// The number of pages of the external documents inserted before the converted content.
	ExternalPagesInsertedBefore int `wire:"externalPagesInsertedBefore"`
	// The number of pages of the table of contents inserted before the converted content.
	TocPagesInsertedBefore int `wire:"tocPagesInsertedBefore"`
	// The number of pages produced from the RTF document.
	PagesFromDocument int `wire:"pagesFromDocument"`
	// The number of pages of the external documents inserted after the converted content.
	ExternalPagesInsertedAfter int `wire:"externalPagesInsertedAfter"`
	// The total number of pages of the generated PDF document.
	TotalPages int `wire:"totalPages"`
}

// NewRtfToPdfConversionInfo creates a RtfToPdfConversionInfo with the native default values.
func NewRtfToPdfConversionInfo() *RtfToPdfConversionInfo {
	v := &RtfToPdfConversionInfo{}
	return v
}

// RtfToPdfDocumentOptions: This class encapsulates the options to control the PDF document
// rendering process. The RtfToPdfConverter class defines a reference to an object of this type.
type RtfToPdfDocumentOptions struct {
	// Whether the page size, orientation and margins of the RTF document are used for the PDF pages.
	// The default value is true.
	UsePageSettingsFromRtf bool `wire:"usePageSettingsFromRtf"`
	// Whether the running header and footer of the RTF document are rendered on the PDF pages, with
	// the page numbers they contain and without them on a title page. They are not used when a header
	// or footer is set in the converter options. The default value is true.
	UseHeaderFooterFromRtf bool `wire:"useHeaderFooterFromRtf"`
	// This property controls the page size of the PDF document generated by the RTF to PDF converter.
	// This property is used only when UsePageSettingsFromRtf is set to false. The default page size is
	// A4.
	PdfPageSize PdfPageSize `wire:"pdfPageSize"`
	// The PDF standard the generated document conforms to. When a PDF/UA or a PDF/A standard that
	// requires tagging is selected, the structure of the generated document follows the headings,
	// paragraphs, tables, images and links of the converted document. The default is None.
	PdfStandard PdfStandard `wire:"pdfStandard"`
	// Automatically resize PDF page height to match content height. The default value is false.
	AutoResizePdfPageHeight bool `wire:"autoResizePdfPageHeight"`
	// This property controls the orientation of the pages of the PDF document generated by the RTF to
	// PDF converter. This property is used only when UsePageSettingsFromRtf is set to false. The
	// default orientation is Portrait.
	PdfPageOrientation PdfPageOrientation `wire:"pdfPageOrientation"`
	// The rendered PDF document left margin in points. 1 point is 1/72 inch. This property is used
	// only when UsePageSettingsFromRtf is set to false. By default the left margin is 0.
	LeftMargin int `wire:"leftMargin"`
	// The rendered PDF document right margin in points. 1 point is 1/72 inch. This property is used
	// only when UsePageSettingsFromRtf is set to false. By default the right margin is 0.
	RightMargin int `wire:"rightMargin"`
	// The rendered PDF document top margin in points. 1 point is 1/72 inch. This property is used only
	// when UsePageSettingsFromRtf is set to false. By default the top margin is 0.
	TopMargin int `wire:"topMargin"`
	// The rendered PDF document bottom margin in points. 1 point is 1/72 inch. This property is used
	// only when UsePageSettingsFromRtf is set to false. By default the bottom margin is 0.
	BottomMargin int `wire:"bottomMargin"`
	// Gets or sets the zoom percentage of the RTF content, from 10 to 200, decimals allowed. The
	// default value of this property is 100.
	Zoom float64 `wire:"zoom"`
	// True to scale down the content as much as needed to show entirely an element wider than the
	// page, such as a table whose columns hold codes or addresses that cannot be broken between
	// letters, which also makes the rest of the content smaller. Images are reduced to the width of
	// the page and long words are wrapped on their own, so the option is normally not needed; it
	// matters only for documents with content wider than the page. The default value is false.
	FitWideContentToPage bool `wire:"fitWideContentToPage"`
	// The generated PDF document header based on a HTML template given by Html and HtmlBaseUrl
	// properties or by the HtmlSourceUrl property.
	PdfHtmlHeader *PdfHtmlHeaderFooter `wire:"pdfHtmlHeader"`
	// The generated PDF document footer based on a HTML template given by Html and HtmlBaseUrl
	// properties or by the HtmlSourceUrl property.
	PdfHtmlFooter *PdfHtmlHeaderFooter `wire:"pdfHtmlFooter"`
	// Indicates whether the header and footer are generated from the HeaderTemplate and FooterTemplate
	// properties. This provides basic support for adding HTML with page numbering in the header and
	// footer. For more advanced options, use the PdfHtmlHeader and PdfHtmlFooter properties instead.
	// The default value is false.
	EnableHeaderFooter bool `wire:"enableHeaderFooter"`
	// The HTML template used for the PDF document header. It should be valid HTML markup and may
	// include the following CSS classes to inject dynamic values: date (formatted print date), title
	// (document title), pageNumber (current page number) and totalPages (total number of pages). For
	// example, <span class="title"></span> will render a span containing the document title. This
	// template is used only if the EnableHeaderFooter property is true. For advanced scenarios, use
	// the PdfHtmlHeader property. If null or empty, a default template will be applied.
	HeaderTemplate string `wire:"headerTemplate"`
	// The HTML template used for the PDF document footer. It should be valid HTML markup and may
	// include the following CSS classes to inject dynamic values: date (formatted print date), title
	// (document title), pageNumber (current page number) and totalPages (total number of pages). For
	// example, <span class="title"></span> will render a span containing the document title. This
	// template is used only if the EnableHeaderFooter property is true. For advanced scenarios, use
	// the PdfHtmlFooter property. If null or empty, a default template will be applied.
	FooterTemplate string `wire:"footerTemplate"`
	// The maximum number of PDF pages to generate from conversion. The default value is 0 and the
	// entire RTF document will be converted to PDF.
	PageNumberLimit int `wire:"pageNumberLimit"`
	// A flag indicating if a table of contents is automatically generated in the PDF document from
	// headings. The default is false.
	GenerateTableOfContents bool `wire:"generateTableOfContents"`
	// The table of contents options. To enable the creation of table of contents from the headings of
	// the document set the GenerateTableOfContents property to true.
	TableOfContents *TableOfContentsOptions `wire:"tableOfContents"`
	// True to create an outline for the generated PDF document with a bookmark for each heading of the
	// RTF document. The default is false.
	GenerateDocumentOutline bool `wire:"generateDocumentOutline"`
	// The bookmarks added to the outline of the generated document, after the bookmarks created from
	// the headings of the RTF document. The page numbers refer to the pages of the generated document,
	// including the pages of the table of contents and of the PDF documents added before the converted
	// content, and the location in a page is given from the top left corner of the page.
	Bookmarks *PdfBookmarkCollection `wire:"bookmarks"`
	// The action executed by the viewer when the generated document is opened: go to a page at a given
	// location and zoom, go to a named destination, run JavaScript, a viewer action or open a web
	// address. When null, the document has no open action. The default is null.
	OpenAction PdfFieldAction `wire:"openAction"`
	// StartPdfs holds the PDF documents inserted before the converted content (AddStartPdf).
	StartPdfs [][]byte `wire:"startPdfs"`
	// EndPdfs holds the PDF documents appended after the converted content (AddEndPdf).
	EndPdfs [][]byte `wire:"endPdfs"`
	// FileAttachments holds the files attached to the produced document (AddFileAttachment).
	FileAttachments []*PdfFileAttachment `wire:"fileAttachments"`
	// ElectronicInvoice is the electronic invoice embedded in the produced document (AddElectronicInvoice), or nil.
	ElectronicInvoice *ElectronicInvoice `wire:"electronicInvoice"`
}

// NewRtfToPdfDocumentOptions creates a RtfToPdfDocumentOptions with the native default values.
func NewRtfToPdfDocumentOptions() *RtfToPdfDocumentOptions {
	v := &RtfToPdfDocumentOptions{}
	v.UsePageSettingsFromRtf = true
	v.UseHeaderFooterFromRtf = true
	v.PdfPageSize = PdfPageSizeA4
	v.PdfStandard = PdfStandardNone
	v.PdfPageOrientation = PdfPageOrientationPortrait
	v.Zoom = 100
	v.PdfHtmlHeader = NewPdfHtmlHeaderFooter()
	v.PdfHtmlFooter = NewPdfHtmlHeaderFooter()
	v.TableOfContents = NewTableOfContentsOptions()
	v.Bookmarks = NewPdfBookmarkCollection()
	return v
}

// TableOfContentsOptions: This class encapsulates the options to control the table of contents
// automatically generated in PDF from HTML heading elements (H1 to H6) or from any element marked
// with the data-heading attribute. Any element can become a table of contents entry with
// data-heading set to a level from 1 to 6 (for example data-heading="2"), the entry text is taken
// from the data-heading-text attribute when present otherwise from the element text, and a real
// heading can be excluded with data-heading="false". The custom data-heading attribute is honored
// only in custom mode.
type TableOfContentsOptions struct {
	// A flag indicating whether the table of contents is integrated into the document being converted.
	// In the context of the HTML to PDF Converter, its position is determined by a DIV element with
	// the ID 'html-to-pdf-toc'. If such an element is not predefined in the HTML, it will be created
	// by the converter. When creating a table of contents for other types of documents, the inline
	// table of contents is created at the beginning of the document.
	CreateInline bool `wire:"createInline"`
	// This property can be used to select between using the browser or custom mode to create the table
	// of contents. This property has effect only when CreateInline is false. By default this property
	// is false. The custom data-heading, data-heading-text and data-heading="false" attributes and the
	// HeadingSelectors are honored only in custom mode. In browser mode only the standard H1 to H6
	// heading elements are used.
	UseBrowserMode bool `wire:"useBrowserMode"`
	// The CSS selectors of the elements that become entries of the table of contents, one selector for
	// each level: the first selector gives the level 1 entries, the second one the level 2 entries and
	// so on, up to level 6. When this property is set the H1 to H6 headings and the data-heading
	// attribute no longer select the entries, an element still being excluded with
	// data-heading="false" and its title still being taken from data-heading-text when present. The
	// selectors are honored in custom mode. The default is null, the entries being created from the
	// headings of the document.
	HeadingSelectors []string `wire:"headingSelectors"`
	// The table of contents title.
	Title string `wire:"title"`
	// A flag indicating if the table of contents pages and the PDF pages inserted before the HTML
	// content are counted when calculating the page numbers displayed in table of contents. The
	// property does not apply for inline table of contents. By default this property is true.
	CountTocAndStartPages bool `wire:"countTocAndStartPages"`
	// Controls if table of contents pages are counted in page numbers. The property does not have any
	// effect for inline table of contents. The default value is true.
	CountTocPages bool `wire:"countTocPages"`
	// Controls if the external PDF pages inserted before it are counted in page numbers displayed in
	// table of contents. The property does not have any effect for inline table of contents. The
	// default value is true.
	CountStartPages bool `wire:"countStartPages"`
	// An offset to be applied to all page numbers in the table of contents. This property can be
	// useful when merging a PDF with a table of contents with other PDF documents. By default this
	// property is 0.
	PageNumbersOffset int `wire:"pageNumbersOffset"`
	// A flag indicating if the table of contents includes page numbers for entries. By default this
	// property is true.
	ShowPageNumbers bool `wire:"showPageNumbers"`
	// Gets or sets the default regular font used for page numbers. If not set, a default regular font
	// will be used.
	PageNumbersFont *PdfBaseFont `wire:"pageNumbersFont"`
	// Gets or sets the default bold font used for page numbers. If not set but PageNumbersFont is set,
	// that font will be used as a fallback. If PageNumbersFont is not set either, a default bold font
	// will be used.
	PageNumbersBoldFont *PdfBaseFont `wire:"pageNumbersBoldFont"`
	// Gets or sets the default italic font used for page numbers. If not set but PageNumbersFont is
	// set, that font will be used as a fallback. If PageNumbersFont is not set either, a default
	// italic font will be used.
	PageNumbersItalicFont *PdfBaseFont `wire:"pageNumbersItalicFont"`
	// Gets or sets the default bold italic font used for page numbers. If not set but PageNumbersFont
	// is set, that font will be used as a fallback. If PageNumbersFont is not set either, a default
	// bold italic font will be used.
	PageNumbersBoldItalicFont *PdfBaseFont `wire:"pageNumbersBoldItalicFont"`
	// The table of contents CSS style.
	Style string `wire:"style"`
}

// NewTableOfContentsOptions creates a TableOfContentsOptions with the native default values.
func NewTableOfContentsOptions() *TableOfContentsOptions {
	v := &TableOfContentsOptions{}
	v.Title = "Table of Contents"
	v.CountTocAndStartPages = true
	v.CountTocPages = true
	v.CountStartPages = true
	v.ShowPageNumbers = true
	v.Style = `#html-to-pdf-toc {
    font-family: Arial, sans-serif;
    margin: 0px;
    padding: 10px;
    box-sizing: border-box;
    background-color: #FFFFFF;
    width: 100%;
    position: relative;
    display : block;
    z-index: 100;
    opacity: 1;

    /* uncomment the lines below to force PDF page breaks before and after inline TOC */
    /*page-break-after : always;
    page-break-before : always;*/

    /* uncomment the line below for RTL table of contents*/
    /*direction : rtl;*/
}

/* TOC title style */
#html-to-pdf-toc .toc-title {
    font-size: 22px;
    font-weight: bold;
    margin-bottom: 15px;
    color: #444444;
    text-align: center;
}

/* Common style for all TOC entries text */
#html-to-pdf-toc li .toc-link {
    order: 1;
	text-decoration: none;
	color: inherit;
	padding: 0px;
	margin: 0px;
}

/* Level specific style for TOC entries text */

#html-to-pdf-toc li .toc-link-level-1 {
    font-weight: bold;
    font-size: 18px;
    color: #111111;
}

#html-to-pdf-toc li .toc-link-level-2 {
    font-weight: bold;
    font-size: 16px;
    color: #222222;
}

#html-to-pdf-toc li .toc-link-level-3 {
    font-weight: bold;
    font-size: 14px;
    color: #333333;
}

#html-to-pdf-toc li .toc-link-level-4 {
    font-weight: normal;
    font-size: 12px;
    color: #333333;
}

#html-to-pdf-toc li .toc-link-level-5 {
    font-weight: normal;
    font-size: 11px;
    color: #333333;
    font-style: italic;
}

#html-to-pdf-toc li .toc-link-level-6 {
    font-weight: normal;
    font-size: 10px;
    color: #333333;
    font-style: italic;
}

/* Common style for all page numbers */
#html-to-pdf-toc li .page-link {
    order: 3;
    font-family: Arial, sans-serif;
    font-size: 16px;
	font-weight: bold;
    font-style: normal;
    text-decoration: none;
	padding: 0px;
	margin: 0px;
    color: #111111;
}

/* Style for space between entry text and page number */ 
#html-to-pdf-toc li::after {
	flex-grow: 1;
	order: 2;
	content: "";
	height: 1em;
    /* comment the line below to remove the dotted line from TOC */
	border-bottom: 2px dotted lightgray;
}

#html-to-pdf-toc ul {
    list-style-type: none; 
	padding: 0px;
}

/* Common style for all TOC entries*/
#html-to-pdf-toc li {
	font-size: 14px;
    display: flex;
    align-items: center;
	padding: 0px;
	margin: 0px;
}

/* Level specific style for TOC entries */

#html-to-pdf-toc ul li.level-1 {    
    margin-bottom: 10px;
    margin-inline-start: 0px;    
}

#html-to-pdf-toc ul li.level-2 {
    margin-bottom: 8px;
    margin-inline-start: 20px;
}

#html-to-pdf-toc ul li.level-3 {
    margin-bottom: 6px;
    margin-inline-start: 40px;
}

#html-to-pdf-toc ul li.level-4 {
    margin-bottom: 4px;
    margin-inline-start: 60px;
}

#html-to-pdf-toc ul li.level-5 {
    margin-bottom: 2px;
    margin-inline-start: 80px;
}

#html-to-pdf-toc ul li.level-6 {
    margin-bottom: 2px;
    margin-inline-start: 100px;
}`
	return v
}

// ViewerPreferences: Represents the viewer preferences of the PDF document generated by the HTML to
// PDF converter.
type ViewerPreferences struct {
	// A flag specifying whether to hide the viewer application's tool bars when the document is active
	// when displaying the PDF document generated by the HTML to PDF converter. Default value: False.
	HideToolbar bool `wire:"hideToolbar"`
	// A flag specifying whether to hide the viewer application's menu bar when the document is active
	// when displaying the PDF document generated by the HTML to PDF converter. Default value: False.
	HideMenuBar bool `wire:"hideMenuBar"`
	// A flag specifying whether to hide user interface elements in the document's window (such as
	// scroll bars and navigation controls), leaving only the document's contents displayed when
	// displaying the PDF document generated by the HTML to PDF converter. Default value: False.
	HideWindowUI bool `wire:"hideWindowUI"`
	// A flag specifying whether to resize the document's window to fit the size of the first displayed
	// page when displaying the PDF document generated by the HTML to PDF converter. Default value:
	// False.
	FitWindow bool `wire:"fitWindow"`
	// A flag specifying whether to position the document's window in the center of the screen when
	// displaying the PDF document generated by the HTML to PDF converter. Default value: False.
	CenterWindow bool `wire:"centerWindow"`
	// A flag specifying whether the window's title bar should display the document title taken from
	// the title entry of the document information dictionary when displaying the PDF document
	// generated by the HTML to PDF converter. Default value: False.
	DisplayDocTitle bool `wire:"displayDocTitle"`
	// The document's page mode, specifying how to display the document on exiting full-screen mode
	// when displaying the PDF document generated by the HTML to PDF converter. This entry is
	// meaningful only if the value of the PageMode entry in the catalog dictionary is FullScreen; it
	// is ignored otherwise. Default value: UseNone.
	NonFullScreenPageMode ViewerFullScreenExitMode `wire:"nonFullScreenPageMode"`
	// The predominant reading order for text when displaying the PDF document generated by the HTML to
	// PDF converter. Default value: L2R.
	Direction ViewerTextOrder `wire:"direction"`
	// Specifies how the PDF document generated by the HTML to PDF converter should be displayed when
	// opened. Default value: UseNone.
	PageMode ViewerPageMode `wire:"pageMode"`
	// The page layout to be used when the PDF document generated by the HTML to PDF converter is
	// opened. Default value: OneColumn.
	PageLayout ViewerPageLayout `wire:"pageLayout"`
	// The page scaling selected by default in the print dialog of the viewer application for the PDF
	// document. With None the pages are printed at their actual size. Default value: AppDefault.
	PrintScaling ViewerPrintScaling `wire:"printScaling"`
}

// NewViewerPreferences creates a ViewerPreferences with the native default values.
func NewViewerPreferences() *ViewerPreferences {
	v := &ViewerPreferences{}
	v.NonFullScreenPageMode = ViewerFullScreenExitModeUseNone
	v.Direction = ViewerTextOrderL2R
	v.PageMode = ViewerPageModeUseNone
	v.PageLayout = ViewerPageLayoutOneColumn
	v.PrintScaling = ViewerPrintScalingAppDefault
	return v
}

// WordToPdfConversionInfo: Information about the result of a Word to PDF conversion: the pages
// produced and the pages inserted before and after them.
type WordToPdfConversionInfo struct {
	// The number of pages inserted before the converted content: the external documents and the table
	// of contents.
	TotalPagesInsertedBefore int `wire:"totalPagesInsertedBefore"`
	// The number of pages of the external documents inserted before the converted content.
	ExternalPagesInsertedBefore int `wire:"externalPagesInsertedBefore"`
	// The number of pages of the table of contents inserted before the converted content.
	TocPagesInsertedBefore int `wire:"tocPagesInsertedBefore"`
	// The number of pages produced from the Word document.
	PagesFromDocument int `wire:"pagesFromDocument"`
	// The number of pages of the external documents inserted after the converted content.
	ExternalPagesInsertedAfter int `wire:"externalPagesInsertedAfter"`
	// The total number of pages of the generated PDF document.
	TotalPages int `wire:"totalPages"`
}

// NewWordToPdfConversionInfo creates a WordToPdfConversionInfo with the native default values.
func NewWordToPdfConversionInfo() *WordToPdfConversionInfo {
	v := &WordToPdfConversionInfo{}
	return v
}

// WordToPdfDocumentOptions: This class encapsulates the options to control the PDF document
// rendering process. The WordToPdfConverter class defines a reference to an object of this type.
type WordToPdfDocumentOptions struct {
	// Whether to use page settings from the Word document. The default value is true.
	UsePageSettingsFromWord bool `wire:"usePageSettingsFromWord"`
	// Whether the running header and footer of the Word document are rendered on the PDF pages, with
	// the page numbers they contain and without them on a title page. They are not used when a header
	// or footer is set in the converter options. The default value is true.
	UseHeaderFooterFromWord bool `wire:"useHeaderFooterFromWord"`
	// This property controls the page size of the PDF document generated by the Word to PDF converter.
	// This property is used only when UsePageSettingsFromWord is set to false. The default page size
	// is A4.
	PdfPageSize PdfPageSize `wire:"pdfPageSize"`
	// The PDF standard the generated document conforms to. When a PDF/UA or a PDF/A standard that
	// requires tagging is selected, the structure of the generated document follows the headings,
	// paragraphs, tables, images and links of the converted document. The default is None.
	PdfStandard PdfStandard `wire:"pdfStandard"`
	// Automatically resize PDF page height to match content height. The default value is false.
	AutoResizePdfPageHeight bool `wire:"autoResizePdfPageHeight"`
	// This property controls the orientation of the pages of the PDF document generated by the Word to
	// PDF converter. This property is used only when UsePageSettingsFromWord is set to false. The
	// default orientation is Portrait.
	PdfPageOrientation PdfPageOrientation `wire:"pdfPageOrientation"`
	// The rendered PDF document left margin in points. 1 point is 1/72 inch. This property is used
	// only when UsePageSettingsFromWord is set to false. By default the left margin is 0.
	LeftMargin int `wire:"leftMargin"`
	// The rendered PDF document right margin in points. 1 point is 1/72 inch. This property is used
	// only when UsePageSettingsFromWord is set to false. By default the right margin is 0.
	RightMargin int `wire:"rightMargin"`
	// The rendered PDF document top margin in points. 1 point is 1/72 inch. This property is used only
	// when UsePageSettingsFromWord is set to false. By default the top margin is 0.
	TopMargin int `wire:"topMargin"`
	// The rendered PDF document bottom margin in points. 1 point is 1/72 inch. This property is used
	// only when UsePageSettingsFromWord is set to false. By default the bottom margin is 0.
	BottomMargin int `wire:"bottomMargin"`
	// Gets or sets the zoom percentage of the Word content, from 10 to 200, decimals allowed. The
	// default value of this property is 100.
	Zoom float64 `wire:"zoom"`
	// True to scale down the content as much as needed to show entirely an element wider than the
	// page, such as a table whose columns hold codes or addresses that cannot be broken between
	// letters, which also makes the rest of the content smaller. Images are reduced to the width of
	// the page and long words are wrapped on their own, so the option is normally not needed; it
	// matters only for documents with content wider than the page. The default value is false.
	FitWideContentToPage bool `wire:"fitWideContentToPage"`
	// The generated PDF document header based on a HTML template given by Html and HtmlBaseUrl
	// properties or by the HtmlSourceUrl property.
	PdfHtmlHeader *PdfHtmlHeaderFooter `wire:"pdfHtmlHeader"`
	// The generated PDF document footer based on a HTML template given by Html and HtmlBaseUrl
	// properties or by the HtmlSourceUrl property.
	PdfHtmlFooter *PdfHtmlHeaderFooter `wire:"pdfHtmlFooter"`
	// Indicates whether the header and footer are generated from the HeaderTemplate and FooterTemplate
	// properties. This provides basic support for adding HTML with page numbering in the header and
	// footer. For more advanced options, use the PdfHtmlHeader and PdfHtmlFooter properties instead.
	// The default value is false.
	EnableHeaderFooter bool `wire:"enableHeaderFooter"`
	// The HTML template used for the PDF document header. It should be valid HTML markup and may
	// include the following CSS classes to inject dynamic values: date (formatted print date), title
	// (document title), pageNumber (current page number) and totalPages (total number of pages). For
	// example, <span class="title"></span> will render a span containing the document title. This
	// template is used only if the EnableHeaderFooter property is true. For advanced scenarios, use
	// the PdfHtmlHeader property. If null or empty, a default template will be applied.
	HeaderTemplate string `wire:"headerTemplate"`
	// The HTML template used for the PDF document footer. It should be valid HTML markup and may
	// include the following CSS classes to inject dynamic values: date (formatted print date), title
	// (document title), pageNumber (current page number) and totalPages (total number of pages). For
	// example, <span class="title"></span> will render a span containing the document title. This
	// template is used only if the EnableHeaderFooter property is true. For advanced scenarios, use
	// the PdfHtmlFooter property. If null or empty, a default template will be applied.
	FooterTemplate string `wire:"footerTemplate"`
	// The maximum number of PDF pages to generate from conversion. The default value is 0 and the
	// entire Word document will be converted to PDF.
	PageNumberLimit int `wire:"pageNumberLimit"`
	// A flag indicating if a table of contents is automatically generated in the PDF document from
	// headings. The default is false.
	GenerateTableOfContents bool `wire:"generateTableOfContents"`
	// The table of contents options. To enable the creation of table of contents from the headings of
	// the document set the GenerateTableOfContents property to true.
	TableOfContents *TableOfContentsOptions `wire:"tableOfContents"`
	// True to create an outline for the generated PDF document with a bookmark for each heading of the
	// Word document. The default is false.
	GenerateDocumentOutline bool `wire:"generateDocumentOutline"`
	// The bookmarks added to the outline of the generated document, after the bookmarks created from
	// the headings of the Word document. The page numbers refer to the pages of the generated
	// document, including the pages of the table of contents and of the PDF documents added before the
	// converted content, and the location in a page is given from the top left corner of the page.
	Bookmarks *PdfBookmarkCollection `wire:"bookmarks"`
	// The action executed by the viewer when the generated document is opened: go to a page at a given
	// location and zoom, go to a named destination, run JavaScript, a viewer action or open a web
	// address. When null, the document has no open action. The default is null.
	OpenAction PdfFieldAction `wire:"openAction"`
	// StartPdfs holds the PDF documents inserted before the converted content (AddStartPdf).
	StartPdfs [][]byte `wire:"startPdfs"`
	// EndPdfs holds the PDF documents appended after the converted content (AddEndPdf).
	EndPdfs [][]byte `wire:"endPdfs"`
	// FileAttachments holds the files attached to the produced document (AddFileAttachment).
	FileAttachments []*PdfFileAttachment `wire:"fileAttachments"`
	// ElectronicInvoice is the electronic invoice embedded in the produced document (AddElectronicInvoice), or nil.
	ElectronicInvoice *ElectronicInvoice `wire:"electronicInvoice"`
}

// NewWordToPdfDocumentOptions creates a WordToPdfDocumentOptions with the native default values.
func NewWordToPdfDocumentOptions() *WordToPdfDocumentOptions {
	v := &WordToPdfDocumentOptions{}
	v.UsePageSettingsFromWord = true
	v.UseHeaderFooterFromWord = true
	v.PdfPageSize = PdfPageSizeA4
	v.PdfStandard = PdfStandardNone
	v.PdfPageOrientation = PdfPageOrientationPortrait
	v.Zoom = 100
	v.PdfHtmlHeader = NewPdfHtmlHeaderFooter()
	v.PdfHtmlFooter = NewPdfHtmlHeaderFooter()
	v.TableOfContents = NewTableOfContentsOptions()
	v.Bookmarks = NewPdfBookmarkCollection()
	return v
}

// CaptureEntirePageMode: This enumeration defines the possible options for capturing the image of
// the entire HTML page, not just the visible viewport.
type CaptureEntirePageMode string

const (
	// Browser mode.
	CaptureEntirePageModeBrowser CaptureEntirePageMode = "Browser"
	// Custom mode.
	CaptureEntirePageModeCustom CaptureEntirePageMode = "Custom"
)

// ElectronicDocumentType: The type of an electronic document, read from the document type code
// (UNTDID 1001) of the Factur-X / ZUGFeRD invoice XML or of the Order-X order XML.
type ElectronicDocumentType string

const (
	// Commercial invoice (code 380).
	ElectronicDocumentTypeInvoice ElectronicDocumentType = "Invoice"
	// Credit note (code 381).
	ElectronicDocumentTypeCreditNote ElectronicDocumentType = "CreditNote"
	// Corrected invoice (code 384).
	ElectronicDocumentTypeCorrectedInvoice ElectronicDocumentType = "CorrectedInvoice"
	// Self-billed invoice (code 389).
	ElectronicDocumentTypeSelfBilledInvoice ElectronicDocumentType = "SelfBilledInvoice"
	// Self-billed credit note (code 261).
	ElectronicDocumentTypeSelfBilledCreditNote ElectronicDocumentType = "SelfBilledCreditNote"
	// Prepayment invoice (code 386).
	ElectronicDocumentTypePrepaymentInvoice ElectronicDocumentType = "PrepaymentInvoice"
	// Partial invoice (code 326).
	ElectronicDocumentTypePartialInvoice ElectronicDocumentType = "PartialInvoice"
	// Invoice information for accounting purposes (code 751).
	ElectronicDocumentTypeInvoiceInformation ElectronicDocumentType = "InvoiceInformation"
	// Order (code 220), an Order-X document.
	ElectronicDocumentTypeOrder ElectronicDocumentType = "Order"
	// Order change (code 230), an Order-X document.
	ElectronicDocumentTypeOrderChange ElectronicDocumentType = "OrderChange"
	// Order response (code 231), an Order-X document.
	ElectronicDocumentTypeOrderResponse ElectronicDocumentType = "OrderResponse"
	// Another document type code.
	ElectronicDocumentTypeOther ElectronicDocumentType = "Other"
)

// ElectronicInvoiceProfile: The profile of a Factur-X / ZUGFeRD electronic invoice or of an Order-X
// electronic order. The profile is read from the guideline identifier of the XML and defines how
// much of the document the XML carries.
type ElectronicInvoiceProfile string

const (
	// MINIMUM profile: header data only (seller, buyer, totals). The XML does not carry the complete
	// invoice, so it is attached with the Data relationship.
	ElectronicInvoiceProfileMinimum ElectronicInvoiceProfile = "Minimum"
	// BASIC WL profile: header data without invoice lines. The XML does not carry the complete
	// invoice, so it is attached with the Data relationship.
	ElectronicInvoiceProfileBasicWL ElectronicInvoiceProfile = "BasicWL"
	// BASIC profile: invoice lines with the core elements, compliant with EN 16931.
	ElectronicInvoiceProfileBasic ElectronicInvoiceProfile = "Basic"
	// EN 16931 profile (named COMFORT in ZUGFeRD): the full European core invoice.
	ElectronicInvoiceProfileEN16931 ElectronicInvoiceProfile = "EN16931"
	// EXTENDED profile: EN 16931 with additional elements.
	ElectronicInvoiceProfileExtended ElectronicInvoiceProfile = "Extended"
	// XRECHNUNG profile: the invoice format of the German public sector, embedded as xrechnung.xml.
	ElectronicInvoiceProfileXRechnung ElectronicInvoiceProfile = "XRechnung"
	// Order-X BASIC profile: the core elements of an order, embedded as order-x.xml.
	ElectronicInvoiceProfileOrderXBasic ElectronicInvoiceProfile = "OrderXBasic"
	// Order-X COMFORT profile: the elements of an order most business processes need, embedded as
	// order-x.xml.
	ElectronicInvoiceProfileOrderXComfort ElectronicInvoiceProfile = "OrderXComfort"
	// Order-X EXTENDED profile: the complete order data model, embedded as order-x.xml.
	ElectronicInvoiceProfileOrderXExtended ElectronicInvoiceProfile = "OrderXExtended"
)

// EncryptionAlgorithm: This enumeration contains the possible values of the encryption algorithm
// used to encrypt a PDF document.
type EncryptionAlgorithm string

const (
	// RC4 encryption algorithm.
	EncryptionAlgorithmRC4 EncryptionAlgorithm = "RC4"
	// AES encryption algorithm.
	EncryptionAlgorithmAES EncryptionAlgorithm = "AES"
)

// EncryptionKeySize: This enumeration contains the possible values of the length of the encryption
// key used to encrypt a PDF document.
type EncryptionKeySize string

const (
	// A 40 bit length.
	EncryptionKeySizeEncryptKey40Bit EncryptionKeySize = "EncryptKey40Bit"
	// A 128 bit length.
	EncryptionKeySizeEncryptKey128Bit EncryptionKeySize = "EncryptKey128Bit"
	// A 256 bit length.
	EncryptionKeySizeEncryptKey256Bit EncryptionKeySize = "EncryptKey256Bit"
)

// ExcelToMarkdownImageMode: The way the pictures of an Excel workbook are written in Markdown.
type ExcelToMarkdownImageMode string

const (
	// The pictures are written with their alternative text, without the images.
	ExcelToMarkdownImageModeNone ExcelToMarkdownImageMode = "None"
	// The images are embedded in the Markdown text.
	ExcelToMarkdownImageModeEmbed ExcelToMarkdownImageMode = "Embed"
	// The images are saved as files in a folder and the Markdown text links to them.
	ExcelToMarkdownImageModeFile ExcelToMarkdownImageMode = "File"
)

// ImageType: The possible image formats.
type ImageType string

const (
	// PNG format.
	ImageTypePng ImageType = "Png"
	// JPEG format.
	ImageTypeJpeg ImageType = "Jpeg"
	// Webp format.
	ImageTypeWebp ImageType = "Webp"
)

// LazyImagesLoadMode: This enumeration defines the possible options for the lazy image loading
// mode.
type LazyImagesLoadMode string

const (
	// Browser mode.
	LazyImagesLoadModeBrowser LazyImagesLoadMode = "Browser"
	// Custom mode.
	LazyImagesLoadModeCustom LazyImagesLoadMode = "Custom"
)

// MarkdownImageMode: This enumeration defines how the images of a HTML document are written in
// Markdown.
type MarkdownImageMode string

const (
	// The images are not written in Markdown.
	MarkdownImageModeNone MarkdownImageMode = "None"
	// The images are written with their alternative text and URL. An image that has its data inside
	// the HTML document is written as its alternative text.
	MarkdownImageModeLink MarkdownImageMode = "Link"
	// The images are written with their alternative text and the source they have in the HTML
	// document, which is an URL or the data of the image.
	MarkdownImageModeKeepSource MarkdownImageMode = "KeepSource"
	// The images are written with their alternative text and data, which makes the Markdown text
	// independent of the location of the images. An image that cannot be read is written with its URL.
	MarkdownImageModeEmbed MarkdownImageMode = "Embed"
)

// NetworkProxyType: The type of the network proxy used to load the HTML page and its resources.
type NetworkProxyType string

const (
	// No proxy is set in the converter and the network settings of the system are used.
	NetworkProxyTypeNone NetworkProxyType = "None"
	// A HTTP proxy.
	NetworkProxyTypeHttp NetworkProxyType = "Http"
	// A SOCKS5 proxy.
	NetworkProxyTypeSocks5 NetworkProxyType = "Socks5"
)

// PageLayoutMethod: The layout method that sets how the HTML is laid out on the PDF page.
type PageLayoutMethod string

const (
	// The browser window width and the zoom have values set directly; they are used as they are.
	PageLayoutMethodManual PageLayoutMethod = "Manual"
	// A fixed page with the browser window scaled to the page width. The layout of a new converter.
	PageLayoutMethodFitBrowserWindowToPage PageLayoutMethod = "FitBrowserWindowToPage"
	// A fixed page with the HTML laid out at the page width, without scaling.
	PageLayoutMethodLayoutAtPageWidth PageLayoutMethod = "LayoutAtPageWidth"
	// The output of the Save as PDF command of the Chrome browser.
	PageLayoutMethodPrintLikeChrome PageLayoutMethod = "PrintLikeChrome"
	// One page of a fixed width, as tall as the content.
	PageLayoutMethodSinglePageOfWidth PageLayoutMethod = "SinglePageOfWidth"
	// A page as wide as the browser window, with the HTML drawn without scaling.
	PageLayoutMethodPageWidthFromBrowserWindow PageLayoutMethod = "PageWidthFromBrowserWindow"
)

// PdfArcClosureType: Specifies how an arc element is closed and whether it can be filled.
type PdfArcClosureType string

const (
	// The arc remains an open curve between its start and end points. Only the stroke is drawn; fill
	// color is ignored.
	PdfArcClosureTypeOpen PdfArcClosureType = "Open"
	// The start and end points of the arc are connected by a straight line. The resulting closed
	// region can be filled.
	PdfArcClosureTypeChord PdfArcClosureType = "Chord"
	// The start and end points of the arc are connected to the center of the bounding rectangle,
	// producing a pie slice that can be filled.
	PdfArcClosureTypePie PdfArcClosureType = "Pie"
)

// PdfAttachmentIcon: Icon displayed for an attachment annotation on a PDF page.
type PdfAttachmentIcon string

const (
	// Paperclip icon. Default for new attachments.
	PdfAttachmentIconPaperclip PdfAttachmentIcon = "Paperclip"
	// Push pin icon.
	PdfAttachmentIconPushPin PdfAttachmentIcon = "PushPin"
	// Graph icon.
	PdfAttachmentIconGraph PdfAttachmentIcon = "Graph"
	// Tag icon.
	PdfAttachmentIconTag PdfAttachmentIcon = "Tag"
)

// PdfAttachmentRelationship: Relationship between an attached file and the host PDF document, per
// PDF/A-3 and PDF/A-4 specifications.
type PdfAttachmentRelationship string

const (
	// The attached file is the source data the PDF was derived from (for example, an XML invoice for
	// an invoice PDF). Common for e-invoicing workflows such as ZUGFeRD and Factur-X.
	PdfAttachmentRelationshipSource PdfAttachmentRelationship = "Source"
	// The attached file is the primary content; the PDF is a visual presentation of it.
	PdfAttachmentRelationshipData PdfAttachmentRelationship = "Data"
	// The attached file is an alternative representation of the PDF (for example, an audio version).
	PdfAttachmentRelationshipAlternative PdfAttachmentRelationship = "Alternative"
	// The attached file is supplementary material (for example, additional documentation referenced
	// from the PDF).
	PdfAttachmentRelationshipSupplement PdfAttachmentRelationship = "Supplement"
	// The attached file is an externally encrypted payload, and the PDF acts as a wrapper or cover
	// sheet. Valid only for PDF/A-4f. The library does not encrypt the attachment -- the file must
	// already be encrypted by an external mechanism (PKCS#7, PGP, etc.) before being added.
	PdfAttachmentRelationshipEncryptedPayload PdfAttachmentRelationship = "EncryptedPayload"
	// Relationship is not specified. Default value, used for documents that do not target PDF/A-3 or
	// PDF/A-4f.
	PdfAttachmentRelationshipUnspecified PdfAttachmentRelationship = "Unspecified"
)

// PdfCertificationLevel: PDF certification levels.
type PdfCertificationLevel string

const (
	// An approval signature: the document is not certified and accepts further signatures and changes,
	// each signature covering the revision it signed.
	PdfCertificationLevelNotCertified PdfCertificationLevel = "NotCertified"
	// No changes to the document are permitted. Any modification invalidates the signature.
	PdfCertificationLevelNoChanges PdfCertificationLevel = "NoChanges"
	// Form filling and signing are permitted. Other modifications invalidate the signature.
	PdfCertificationLevelFormFillingAndSigning PdfCertificationLevel = "FormFillingAndSigning"
	// Form filling, signing and annotations are permitted. Modifications outside these categories
	// invalidate the signature.
	PdfCertificationLevelFormFillingSigningAndAnnotations PdfCertificationLevel = "FormFillingSigningAndAnnotations"
)

// PdfCheckBoxStyle: The symbol displayed in a selected check box or radio button.
type PdfCheckBoxStyle string

const (
	// A check mark.
	PdfCheckBoxStyleCheck PdfCheckBoxStyle = "Check"
	// A filled circle.
	PdfCheckBoxStyleCircle PdfCheckBoxStyle = "Circle"
	// A cross.
	PdfCheckBoxStyleCross PdfCheckBoxStyle = "Cross"
	// A diamond.
	PdfCheckBoxStyleDiamond PdfCheckBoxStyle = "Diamond"
	// A filled square.
	PdfCheckBoxStyleSquare PdfCheckBoxStyle = "Square"
	// A star.
	PdfCheckBoxStyleStar PdfCheckBoxStyle = "Star"
)

// PdfColorModel: Represents the color model used by a color instance.
type PdfColorModel string

const (
	// RGB color model.
	PdfColorModelRgb PdfColorModel = "Rgb"
	// CMYK color model.
	PdfColorModelCmyk PdfColorModel = "Cmyk"
)

// PdfDigitalSignatureProfile: The PAdES baseline profile applied when digitally signing a PDF
// document, as defined by ETSI EN 319 142-1. Higher profiles embed progressively more material into
// the document so the signature can be validated long after the signing certificate expires.
type PdfDigitalSignatureProfile string

const (
	// The signature level is selected automatically from the other signature settings, preserving the
	// behavior of previous versions: when TimestampServerUrl is configured the produced signature is
	// PAdES B-T, otherwise PAdES B-B.
	PdfDigitalSignatureProfileAuto PdfDigitalSignatureProfile = "Auto"
	// PAdES Baseline-B: a CAdES signature with the signing certificate attribute. The signing time is
	// declared by the signer and there is no independent proof of when the document was signed.
	PdfDigitalSignatureProfilePadesBaselineB PdfDigitalSignatureProfile = "PadesBaselineB"
	// PAdES Baseline-T: Baseline-B extended with an RFC 3161 signature timestamp obtained from the
	// configured timestamp server, providing independent proof of the signing time. Requires
	// TimestampServerUrl.
	PdfDigitalSignatureProfilePadesBaselineT PdfDigitalSignatureProfile = "PadesBaselineT"
	// PAdES Baseline-LT (long-term): Baseline-T extended with a Document Security Store embedding the
	// certificate chains and their revocation information (OCSP responses, or CRLs when no OCSP
	// responder is available), so the signature remains verifiable without any external service, even
	// years after the certificates expire. Requires TimestampServerUrl. The revocation information is
	// downloaded during signing from the URLs published in the certificates, so signing requires
	// network access. A revoked certificate refuses the signature.
	PdfDigitalSignatureProfilePadesBaselineLT PdfDigitalSignatureProfile = "PadesBaselineLT"
	// PAdES Baseline-LTA (long-term with archive timestamp): Baseline-LT extended with a document
	// timestamp that seals the whole document including the embedded validation data, enabling
	// decades-long archival. Requires TimestampServerUrl. For very long retention periods the document
	// timestamp should be periodically renewed before its certificate expires.
	PdfDigitalSignatureProfilePadesBaselineLTA PdfDigitalSignatureProfile = "PadesBaselineLTA"
)

// PdfElementHorizontalAlign: Specifies the horizontal alignment of a PDF element on a PDF page.
type PdfElementHorizontalAlign string

const (
	// No horizontal alignment is applied. X position will be used directly.
	PdfElementHorizontalAlignNone PdfElementHorizontalAlign = "None"
	// Aligns the left side of the PDF element with the left margin of the page.
	PdfElementHorizontalAlignLeft PdfElementHorizontalAlign = "Left"
	// Centers the PDF element horizontally on the page.
	PdfElementHorizontalAlignCenter PdfElementHorizontalAlign = "Center"
	// Aligns the right side of the PDF element with the right margin of the page.
	PdfElementHorizontalAlignRight PdfElementHorizontalAlign = "Right"
)

// PdfElementVerticalAlign: Specifies the vertical alignment of a PDF element on a PDF page.
type PdfElementVerticalAlign string

const (
	// No vertical alignment is applied. Y position will be used directly.
	PdfElementVerticalAlignNone PdfElementVerticalAlign = "None"
	// Aligns the top of the PDF element with the top of the page.
	PdfElementVerticalAlignTop PdfElementVerticalAlign = "Top"
	// Centers the PDF element vertically on the page.
	PdfElementVerticalAlignCenter PdfElementVerticalAlign = "Center"
	// Aligns the bottom of the PDF element with the bottom of the page.
	PdfElementVerticalAlignBottom PdfElementVerticalAlign = "Bottom"
)

// PdfFieldNamingMode: Specifies how PDF field names are generated from HTML form controls.
type PdfFieldNamingMode string

const (
	// Generates fully qualified field names that are stable and unique across multiple forms.
	PdfFieldNamingModeFullyQualified PdfFieldNamingMode = "FullyQualified"
	// Preserves original HTML field names when they are safe to use, otherwise falls back to generated
	// names.
	PdfFieldNamingModePreserveHtmlNamesWhenSafe PdfFieldNamingMode = "PreserveHtmlNamesWhenSafe"
	// Preserves original HTML field names whenever possible, even if this increases the risk of
	// collisions.
	PdfFieldNamingModePreserveHtmlNames PdfFieldNamingMode = "PreserveHtmlNames"
)

// PdfFontStyle: PdfFontStyle.
type PdfFontStyle int

const (
	// The default font style.
	PdfFontStyleNormal PdfFontStyle = 0
	// Bold text.
	PdfFontStyleBold PdfFontStyle = 1
	// Italic text.
	PdfFontStyleItalic PdfFontStyle = 2
	// Underlined text.
	PdfFontStyleUnderline PdfFontStyle = 4
	// Text with a horizontal line through the middle.
	PdfFontStyleStrikeout PdfFontStyle = 8
)

var pdfFontStyleNames = []flagName{
	{"Normal", int64(PdfFontStyleNormal)},
	{"Bold", int64(PdfFontStyleBold)},
	{"Italic", int64(PdfFontStyleItalic)},
	{"Underline", int64(PdfFontStyleUnderline)},
	{"Strikeout", int64(PdfFontStyleStrikeout)},
}

func (v PdfFontStyle) writeWire(w *jsonWriter) { w.writeFlags(int64(v), pdfFontStyleNames) }

// PdfFormFieldBorderStyle: The border style of a form field.
type PdfFormFieldBorderStyle string

const (
	// A solid line.
	PdfFormFieldBorderStyleSolid PdfFormFieldBorderStyle = "Solid"
	// A dashed line.
	PdfFormFieldBorderStyleDashed PdfFormFieldBorderStyle = "Dashed"
	// A beveled border that makes the field appear raised.
	PdfFormFieldBorderStyleBeveled PdfFormFieldBorderStyle = "Beveled"
	// An inset border that makes the field appear sunken.
	PdfFormFieldBorderStyleInset PdfFormFieldBorderStyle = "Inset"
	// A single line under the field.
	PdfFormFieldBorderStyleUnderline PdfFormFieldBorderStyle = "Underline"
)

// PdfFormFieldType: The type of a form field.
type PdfFormFieldType string

const (
	// A field of an unknown type.
	PdfFormFieldTypeUnknown PdfFormFieldType = "Unknown"
	// A text field.
	PdfFormFieldTypeText PdfFormFieldType = "Text"
	// A check box.
	PdfFormFieldTypeCheckBox PdfFormFieldType = "CheckBox"
	// A group of radio buttons.
	PdfFormFieldTypeRadioGroup PdfFormFieldType = "RadioGroup"
	// A combo box.
	PdfFormFieldTypeComboBox PdfFormFieldType = "ComboBox"
	// A list box.
	PdfFormFieldTypeListBox PdfFormFieldType = "ListBox"
	// A push button.
	PdfFormFieldTypePushButton PdfFormFieldType = "PushButton"
	// A signature field.
	PdfFormFieldTypeSignature PdfFormFieldType = "Signature"
)

// PdfFormFieldVisibility: The visibility of a form field on screen and in print.
type PdfFormFieldVisibility string

const (
	// The field is visible on screen and printed.
	PdfFormFieldVisibilityVisible PdfFormFieldVisibility = "Visible"
	// The field is hidden on screen and not printed.
	PdfFormFieldVisibilityHidden PdfFormFieldVisibility = "Hidden"
	// The field is visible on screen but not printed.
	PdfFormFieldVisibilityVisibleNotPrinted PdfFormFieldVisibility = "VisibleNotPrinted"
	// The field is hidden on screen but printed.
	PdfFormFieldVisibilityHiddenPrinted PdfFormFieldVisibility = "HiddenPrinted"
)

// PdfGradientDirection: The direction in which the colors of a gradient change inside a shape.
type PdfGradientDirection string

const (
	// From the top edge to the bottom edge of the shape.
	PdfGradientDirectionVertical PdfGradientDirection = "Vertical"
	// From the left edge to the right edge of the shape.
	PdfGradientDirectionHorizontal PdfGradientDirection = "Horizontal"
	// From the top left corner to the bottom right corner of the shape.
	PdfGradientDirectionForwardDiagonal PdfGradientDirection = "ForwardDiagonal"
	// From the bottom left corner to the top right corner of the shape.
	PdfGradientDirectionBackwardDiagonal PdfGradientDirection = "BackwardDiagonal"
)

// PdfLineCapStyle: Specifies the shape used at the endpoints of a stroked open path.
type PdfLineCapStyle string

const (
	// The stroke is squared off exactly at the endpoint, with no projection beyond it.
	PdfLineCapStyleButt PdfLineCapStyle = "Butt"
	// A semicircular arc with diameter equal to the line width is drawn around the endpoint. The
	// stroke is rounded off at the endpoint.
	PdfLineCapStyleRound PdfLineCapStyle = "Round"
	// The stroke continues beyond the endpoint by a distance equal to half the line width. The
	// endpoint is squared off.
	PdfLineCapStyleProjectingSquare PdfLineCapStyle = "ProjectingSquare"
)

// PdfLineDashStyle: Specifies the dash style for line rendering.
type PdfLineDashStyle string

const (
	// Solid continuous line.
	PdfLineDashStyleSolid PdfLineDashStyle = "Solid"
	// Dashed line style.
	PdfLineDashStyleDashed PdfLineDashStyle = "Dashed"
	// Dotted line style.
	PdfLineDashStyleDotted PdfLineDashStyle = "Dotted"
)

// PdfLineJoinStyle: Specifies the shape used at corners where two stroked path segments meet.
type PdfLineJoinStyle string

const (
	// The outer edges of the strokes extend until they meet at a sharp corner. When the corner is too
	// acute, the join falls back to Bevel based on the miter limit.
	PdfLineJoinStyleMiter PdfLineJoinStyle = "Miter"
	// An arc with diameter equal to the line width is drawn around the corner, producing a smooth
	// rounded join.
	PdfLineJoinStyleRound PdfLineJoinStyle = "Round"
	// The corner is filled with a flat triangle, producing a chamfered effect.
	PdfLineJoinStyleBevel PdfLineJoinStyle = "Bevel"
)

// PdfLinkBorderStyle: Border style drawn around a PdfLinkAnnotation hotspot. Default is None --
// typical for text hyperlinks where the clickable area is implied by the underlying text content.
type PdfLinkBorderStyle string

const (
	// No visible border. The annotation is still clickable, but the hotspot has no outline.
	// Recommended for text hyperlinks.
	PdfLinkBorderStyleNone PdfLinkBorderStyle = "None"
	// Solid rectangular border. Width is controlled by BorderWidth.
	PdfLinkBorderStyleSolid PdfLinkBorderStyle = "Solid"
	// Dashed rectangular border. Width is controlled by BorderWidth.
	PdfLinkBorderStyleDashed PdfLinkBorderStyle = "Dashed"
)

// PdfLinkHighlightMode: Visual feedback shown when the user activates a PdfLinkAnnotation hotspot.
type PdfLinkHighlightMode string

const (
	// No visual feedback when the link is activated.
	PdfLinkHighlightModeNone PdfLinkHighlightMode = "None"
	// Invert the colors of the hotspot rectangle (the default and most universally supported feedback
	// mode).
	PdfLinkHighlightModeInvert PdfLinkHighlightMode = "Invert"
	// Invert the annotation's border (only effective when the link has a visible PdfLinkBorderStyle).
	PdfLinkHighlightModeOutline PdfLinkHighlightMode = "Outline"
	// Display the annotation as if it were being pushed below the surface of the page (button-like
	// effect).
	PdfLinkHighlightModePush PdfLinkHighlightMode = "Push"
)

// PdfLinkPageFit: Page-fit type used by PdfLinkPageLocation to describe how the target page is
// displayed when the link is followed.
type PdfLinkPageFit string

const (
	// Display the entire page in the viewport (PDF /Fit destination).
	PdfLinkPageFitFitPage PdfLinkPageFit = "FitPage"
	// Fit the page width in the viewport, scrolled to the specified Top position (PDF /FitH
	// destination).
	PdfLinkPageFitFitWidth PdfLinkPageFit = "FitWidth"
	// Fit the page height in the viewport, scrolled to the specified Left position (PDF /FitV
	// destination).
	PdfLinkPageFitFitHeight PdfLinkPageFit = "FitHeight"
	// Position the page so that (Left, Top) is at the top-left of the viewport, optionally applying an
	// explicit Zoom factor (PDF /XYZ destination).
	PdfLinkPageFitAtCoordinates PdfLinkPageFit = "AtCoordinates"
)

// PdfNamedActionType: The predefined actions of a PDF viewer.
type PdfNamedActionType string

const (
	// Displays the first page of the document.
	PdfNamedActionTypeFirstPage PdfNamedActionType = "FirstPage"
	// Displays the previous page of the document.
	PdfNamedActionTypePreviousPage PdfNamedActionType = "PreviousPage"
	// Displays the next page of the document.
	PdfNamedActionTypeNextPage PdfNamedActionType = "NextPage"
	// Displays the last page of the document.
	PdfNamedActionTypeLastPage PdfNamedActionType = "LastPage"
	// Opens the print dialog.
	PdfNamedActionTypePrint PdfNamedActionType = "Print"
)

// PdfPageImageColorSpace: Specifies the color space of a PDF page image.
type PdfPageImageColorSpace string

const (
	// RGB color space.
	PdfPageImageColorSpaceRGB PdfPageImageColorSpace = "RGB"
	// Black and white color space.
	PdfPageImageColorSpaceMono PdfPageImageColorSpace = "Mono"
	// Grayscale color space.
	PdfPageImageColorSpaceGray PdfPageImageColorSpace = "Gray"
)

// PdfPageOrientation: This enumeration represents the possible orientations of the PDF pages of a
// PDF document.
type PdfPageOrientation string

const (
	// Portrait.
	PdfPageOrientationPortrait PdfPageOrientation = "Portrait"
	// Landscape.
	PdfPageOrientationLandscape PdfPageOrientation = "Landscape"
)

// PdfPathOperationType: Identifies the type of operation stored in a PdfPathOperation.
type PdfPathOperationType string

const (
	// Begins a new subpath by moving the current point to the operation point, without producing any
	// line segment.
	PdfPathOperationTypeMoveTo PdfPathOperationType = "MoveTo"
	// Appends a straight line segment from the current point to the operation point.
	PdfPathOperationTypeLineTo PdfPathOperationType = "LineTo"
	// Appends a cubic Bezier curve segment from the current point using two control points and an end
	// point.
	PdfPathOperationTypeCurveTo PdfPathOperationType = "CurveTo"
	// Closes the current subpath by appending a straight line segment back to the starting point of
	// the subpath.
	PdfPathOperationTypeClose PdfPathOperationType = "Close"
)

// PdfPersonalDataTypes: PdfPersonalDataTypes.
type PdfPersonalDataTypes int

const (
	// No personal data.
	PdfPersonalDataTypesNone PdfPersonalDataTypes = 0
	// Email addresses.
	PdfPersonalDataTypesEmailAddress PdfPersonalDataTypes = 1
	// Phone numbers in national or international format.
	PdfPersonalDataTypesPhoneNumber PdfPersonalDataTypes = 2
	// International bank account numbers with valid check digits.
	PdfPersonalDataTypesIban PdfPersonalDataTypes = 4
	// Payment card numbers with a valid check digit.
	PdfPersonalDataTypesPaymentCardNumber PdfPersonalDataTypes = 8
	// IPv4 and IPv6 addresses.
	PdfPersonalDataTypesIpAddress PdfPersonalDataTypes = 16
	// US social security numbers written as 3, 2 and 4 digits separated by hyphens.
	PdfPersonalDataTypesUsSocialSecurityNumber PdfPersonalDataTypes = 32
	// Romanian personal numeric codes (CNP) with a valid check digit.
	PdfPersonalDataTypesRomanianPersonalNumericCode PdfPersonalDataTypes = 64
	// All the kinds of personal data.
	PdfPersonalDataTypesAll PdfPersonalDataTypes = 127
)

var pdfPersonalDataTypesNames = []flagName{
	{"None", int64(PdfPersonalDataTypesNone)},
	{"EmailAddress", int64(PdfPersonalDataTypesEmailAddress)},
	{"PhoneNumber", int64(PdfPersonalDataTypesPhoneNumber)},
	{"Iban", int64(PdfPersonalDataTypesIban)},
	{"PaymentCardNumber", int64(PdfPersonalDataTypesPaymentCardNumber)},
	{"IpAddress", int64(PdfPersonalDataTypesIpAddress)},
	{"UsSocialSecurityNumber", int64(PdfPersonalDataTypesUsSocialSecurityNumber)},
	{"RomanianPersonalNumericCode", int64(PdfPersonalDataTypesRomanianPersonalNumericCode)},
	{"All", int64(PdfPersonalDataTypesAll)},
}

func (v PdfPersonalDataTypes) writeWire(w *jsonWriter) {
	w.writeFlags(int64(v), pdfPersonalDataTypesNames)
}

// PdfProcessorImageType: The possible image formats for PDF processor operations.
type PdfProcessorImageType string

const (
	// PNG format.
	PdfProcessorImageTypePng PdfProcessorImageType = "Png"
	// JPEG format.
	PdfProcessorImageTypeJpeg PdfProcessorImageType = "Jpeg"
	// Webp format.
	PdfProcessorImageTypeWebp PdfProcessorImageType = "Webp"
)

// PdfPushButtonLayout: The arrangement of the caption and the icon of a push button.
type PdfPushButtonLayout string

const (
	// Only the caption is displayed.
	PdfPushButtonLayoutCaptionOnly PdfPushButtonLayout = "CaptionOnly"
	// Only the icon is displayed.
	PdfPushButtonLayoutIconOnly PdfPushButtonLayout = "IconOnly"
	// The caption is displayed below the icon.
	PdfPushButtonLayoutCaptionBelowIcon PdfPushButtonLayout = "CaptionBelowIcon"
	// The caption is displayed above the icon.
	PdfPushButtonLayoutCaptionAboveIcon PdfPushButtonLayout = "CaptionAboveIcon"
	// The caption is displayed to the right of the icon.
	PdfPushButtonLayoutCaptionRightOfIcon PdfPushButtonLayout = "CaptionRightOfIcon"
	// The caption is displayed to the left of the icon.
	PdfPushButtonLayoutCaptionLeftOfIcon PdfPushButtonLayout = "CaptionLeftOfIcon"
	// The caption is displayed over the icon.
	PdfPushButtonLayoutCaptionOverIcon PdfPushButtonLayout = "CaptionOverIcon"
)

// PdfRotationPivot: Defines the pivot point used when rotating a PDF element. The pivot represents
// the fixed point around which the element is rotated.
type PdfRotationPivot string

const (
	// Rotates the element around its top-left corner.
	PdfRotationPivotTopLeft PdfRotationPivot = "TopLeft"
	// Rotates the element around the midpoint of its top edge.
	PdfRotationPivotTopCenter PdfRotationPivot = "TopCenter"
	// Rotates the element around its top-right corner.
	PdfRotationPivotTopRight PdfRotationPivot = "TopRight"
	// Rotates the element around the midpoint of its left edge.
	PdfRotationPivotLeftCenter PdfRotationPivot = "LeftCenter"
	// Rotates the element around the center of its bounding box.
	PdfRotationPivotCenter PdfRotationPivot = "Center"
	// Rotates the element around the midpoint of its right edge.
	PdfRotationPivotRightCenter PdfRotationPivot = "RightCenter"
	// Rotates the element around its bottom-left corner.
	PdfRotationPivotBottomLeft PdfRotationPivot = "BottomLeft"
	// Rotates the element around the midpoint of its bottom edge.
	PdfRotationPivotBottomCenter PdfRotationPivot = "BottomCenter"
	// Rotates the element around its bottom-right corner.
	PdfRotationPivotBottomRight PdfRotationPivot = "BottomRight"
)

// PdfSignatureDigestAlgorithm: The digest algorithm of a digital signature.
type PdfSignatureDigestAlgorithm string

const (
	// SHA-256, the default.
	PdfSignatureDigestAlgorithmSha256 PdfSignatureDigestAlgorithm = "Sha256"
	// SHA-384.
	PdfSignatureDigestAlgorithmSha384 PdfSignatureDigestAlgorithm = "Sha384"
	// SHA-512.
	PdfSignatureDigestAlgorithmSha512 PdfSignatureDigestAlgorithm = "Sha512"
)

// PdfStandard: Specifies the PDF standards compliance level for the generated PDF document.
type PdfStandard string

const (
	// Plain PDF output without an accessibility structure tree or archival metadata.
	PdfStandardNone PdfStandard = "None"
	// PDF/UA-1 (ISO 14289-1) Universal Accessibility standard. Recommended for documents that must be
	// accessible to screen readers and other assistive technologies.
	PdfStandardPdfUa1 PdfStandard = "PdfUa1"
	// PDF/A-2b (ISO 19005-2, conformance level B) basic long-term archival. Does not require a tagged
	// PDF structure tree. Choose PdfUa1PdfA2b when both archival and accessibility are required.
	PdfStandardPdfA2b PdfStandard = "PdfA2b"
	// PDF/A-2a (ISO 19005-2, conformance level A) accessible long-term archival. Requires a tagged PDF
	// structure tree, Unicode character mappings and natural-language metadata.
	PdfStandardPdfA2a PdfStandard = "PdfA2a"
	// PDF/UA-1 (ISO 14289-1) combined with PDF/A-2b (ISO 19005-2 level B). Satisfies both
	// universal-accessibility and basic long-term archival requirements.
	PdfStandardPdfUa1PdfA2b PdfStandard = "PdfUa1PdfA2b"
	// PDF/UA-1 (ISO 14289-1) combined with PDF/A-2a (ISO 19005-2 level A). The highest combined
	// PDF/UA-1 + PDF/A-2 compliance level.
	PdfStandardPdfUa1PdfA2a PdfStandard = "PdfUa1PdfA2a"
	// PDF/UA-2 (ISO 14289-2) second-generation Universal Accessibility standard, based on PDF 2.0.
	PdfStandardPdfUa2 PdfStandard = "PdfUa2"
	// PDF/UA-2 (ISO 14289-2) combined with PDF/A-2b (ISO 19005-2 level B). Second-generation
	// accessibility combined with basic long-term archival.
	PdfStandardPdfUa2PdfA2b PdfStandard = "PdfUa2PdfA2b"
	// PDF/UA-2 (ISO 14289-2) combined with PDF/A-2a (ISO 19005-2 level A).
	PdfStandardPdfUa2PdfA2a PdfStandard = "PdfUa2PdfA2a"
	// PDF/A-4 (ISO 19005-4) base conformance, based on PDF 2.0. Does not require a tagged structure
	// tree. Use PdfUa2PdfA4 when both archival and accessibility are required.
	PdfStandardPdfA4 PdfStandard = "PdfA4"
	// PDF/UA-2 (ISO 14289-2) combined with PDF/A-4 (ISO 19005-4). The recommended combination for PDF
	// 2.0: second-generation accessibility with base long-term archival conformance.
	PdfStandardPdfUa2PdfA4 PdfStandard = "PdfUa2PdfA4"
	// PDF/A-3b (ISO 19005-3, conformance level B) basic long-term archival with support for embedded
	// files of arbitrary type. Commonly used for e-invoicing standards such as ZUGFeRD and Factur-X.
	PdfStandardPdfA3b PdfStandard = "PdfA3b"
	// PDF/A-3u (ISO 19005-3, conformance level U) long-term archival with guaranteed Unicode character
	// mappings and support for embedded files of arbitrary type.
	PdfStandardPdfA3u PdfStandard = "PdfA3u"
	// PDF/A-3a (ISO 19005-3, conformance level A) accessible long-term archival with support for
	// embedded files of arbitrary type.
	PdfStandardPdfA3a PdfStandard = "PdfA3a"
	// PDF/UA-1 (ISO 14289-1) combined with PDF/A-3a (ISO 19005-3 level A). Universal accessibility
	// plus long-term archival plus support for embedded files of arbitrary type.
	PdfStandardPdfUa1PdfA3a PdfStandard = "PdfUa1PdfA3a"
	// PDF/A-4f (ISO 19005-4, Files subset) long-term archival based on PDF 2.0 with explicit support
	// for embedded files of arbitrary type. Modern equivalent of PDF/A-3. The document must contain at
	// least one embedded file.
	PdfStandardPdfA4f PdfStandard = "PdfA4f"
	// PDF/UA-2 (ISO 14289-2) combined with PDF/A-4f (ISO 19005-4 Files). Recommended modern
	// combination for accessibility, long-term archival, and support for embedded files of arbitrary
	// type. The document must contain at least one embedded file.
	PdfStandardPdfUa2PdfA4f PdfStandard = "PdfUa2PdfA4f"
	// Well-Tagged PDF 1.0 (WTPDF, PDF Association) conformance levels for accessibility and for reuse,
	// declared with PDF Declarations in the XMP metadata. The document is also identified as PDF/UA-2
	// (ISO 14289-2), whose technical requirements are shared with the WTPDF conformance level for
	// accessibility, and is written as PDF 2.0.
	PdfStandardWtpdf1 PdfStandard = "Wtpdf1"
	// Well-Tagged PDF 1.0 conformance levels for accessibility and for reuse combined with PDF/UA-2
	// (ISO 14289-2) and PDF/A-4 (ISO 19005-4) base long-term archival conformance.
	PdfStandardWtpdf1PdfA4 PdfStandard = "Wtpdf1PdfA4"
	// Well-Tagged PDF 1.0 conformance levels for accessibility and for reuse combined with PDF/UA-2
	// (ISO 14289-2) and PDF/A-4f (ISO 19005-4 Files) long-term archival with support for embedded
	// files of arbitrary type. The document must contain at least one embedded file.
	PdfStandardWtpdf1PdfA4f PdfStandard = "Wtpdf1PdfA4f"
)

// PdfStandardFont: Represents standard built-in PDF fonts that are always available in PDF readers.
// These fonts do not require embedding and are useful for small file sizes.
type PdfStandardFont string

const (
	// Standard Helvetica font.
	PdfStandardFontHelvetica PdfStandardFont = "Helvetica"
	// Bold variant of Helvetica.
	PdfStandardFontHelveticaBold PdfStandardFont = "HelveticaBold"
	// Oblique (italic) variant of Helvetica.
	PdfStandardFontHelveticaOblique PdfStandardFont = "HelveticaOblique"
	// Bold and oblique variant of Helvetica.
	PdfStandardFontHelveticaBoldOblique PdfStandardFont = "HelveticaBoldOblique"
	// Standard Times Roman font.
	PdfStandardFontTimesRoman PdfStandardFont = "TimesRoman"
	// Bold variant of Times Roman.
	PdfStandardFontTimesBold PdfStandardFont = "TimesBold"
	// Italic variant of Times Roman.
	PdfStandardFontTimesItalic PdfStandardFont = "TimesItalic"
	// Bold and italic variant of Times Roman.
	PdfStandardFontTimesBoldItalic PdfStandardFont = "TimesBoldItalic"
	// Standard Courier font.
	PdfStandardFontCourier PdfStandardFont = "Courier"
	// Bold variant of Courier.
	PdfStandardFontCourierBold PdfStandardFont = "CourierBold"
	// Oblique (italic) variant of Courier.
	PdfStandardFontCourierOblique PdfStandardFont = "CourierOblique"
	// Bold and oblique variant of Courier.
	PdfStandardFontCourierBoldOblique PdfStandardFont = "CourierBoldOblique"
	// Symbol font (includes Greek and special characters).
	PdfStandardFontSymbol PdfStandardFont = "Symbol"
	// ZapfDingbats font (includes symbols and icons).
	PdfStandardFontZapfDingbats PdfStandardFont = "ZapfDingbats"
)

// PdfStructureType: Identifies the PDF logical structure role attached to a content element when
// the document is tagged.
type PdfStructureType string

const (
	// Decorative content excluded from the structure tree.
	PdfStructureTypeArtifact PdfStructureType = "Artifact"
	// Generic article such as a self-contained body of text.
	PdfStructureTypeArticle PdfStructureType = "Article"
	// Generic section grouping related elements.
	PdfStructureTypeSection PdfStructureType = "Section"
	// Generic block-level grouping with no specific role.
	PdfStructureTypeDivision PdfStructureType = "Division"
	// Block-level quotation.
	PdfStructureTypeBlockQuote PdfStructureType = "BlockQuote"
	// Caption accompanying a Figure, Formula or Table.
	PdfStructureTypeCaption PdfStructureType = "Caption"
	// Paragraph. Default for PdfTextElement.
	PdfStructureTypeParagraph PdfStructureType = "Paragraph"
	// First-level heading.
	PdfStructureTypeHeading1 PdfStructureType = "Heading1"
	// Second-level heading.
	PdfStructureTypeHeading2 PdfStructureType = "Heading2"
	// Third-level heading.
	PdfStructureTypeHeading3 PdfStructureType = "Heading3"
	// Fourth-level heading.
	PdfStructureTypeHeading4 PdfStructureType = "Heading4"
	// Fifth-level heading.
	PdfStructureTypeHeading5 PdfStructureType = "Heading5"
	// Sixth-level heading.
	PdfStructureTypeHeading6 PdfStructureType = "Heading6"
	// Generic inline portion of text.
	PdfStructureTypeSpan PdfStructureType = "Span"
	// Inline portion attributed to someone other than the author.
	PdfStructureTypeQuote PdfStructureType = "Quote"
	// A footnote or endnote.
	PdfStructureTypeNote PdfStructureType = "Note"
	// Reference to other content, such as a footnote callout.
	PdfStructureTypeReference PdfStructureType = "Reference"
	// Fragment of computer program text.
	PdfStructureTypeCode PdfStructureType = "Code"
	// Illustrative item such as a graphic or photograph. Default for PdfImageElement.
	PdfStructureTypeFigure PdfStructureType = "Figure"
	// Mathematical formula.
	PdfStructureTypeFormula PdfStructureType = "Formula"
	// Non-structural grouping element whose descendants are treated by assistive technology as if
	// attached to its parent.
	PdfStructureTypeNonStructural PdfStructureType = "NonStructural"
)

// PdfSubmitBehavior: Specifies how submit actions are generated for PDF buttons.
type PdfSubmitBehavior string

const (
	// Generates a native PDF submit action.
	PdfSubmitBehaviorNativePdfAction PdfSubmitBehavior = "NativePdfAction"
	// Generates an Acrobat JavaScript submit action intended to behave more like an HTML form
	// submission.
	PdfSubmitBehaviorAcrobatJavaScriptHtmlSubmit PdfSubmitBehavior = "AcrobatJavaScriptHtmlSubmit"
)

// PdfSubmitFormat: Specifies the format used when a PDF form is submitted.
type PdfSubmitFormat string

const (
	// Submits the form data in an HTML-compatible format.
	PdfSubmitFormatHtml PdfSubmitFormat = "Html"
	// Submits the form data as FDF.
	PdfSubmitFormatFdf PdfSubmitFormat = "Fdf"
	// Submits the form data as XFDF.
	PdfSubmitFormatXfdf PdfSubmitFormat = "Xfdf"
	// Submits the entire PDF document or a PDF-based payload.
	PdfSubmitFormatPdf PdfSubmitFormat = "Pdf"
)

// PdfTemplateHorizontalAlign: Specifies the horizontal alignment of a PDF template on a PDF page.
type PdfTemplateHorizontalAlign string

const (
	// No horizontal alignment is applied. X position will be used directly.
	PdfTemplateHorizontalAlignNone PdfTemplateHorizontalAlign = "None"
	// Aligns the left side of the PDF template with the left margin of the page.
	PdfTemplateHorizontalAlignLeft PdfTemplateHorizontalAlign = "Left"
	// Centers the PDF template horizontally on the page.
	PdfTemplateHorizontalAlignCenter PdfTemplateHorizontalAlign = "Center"
	// Aligns the right side of the PDF template with the right margin of the page.
	PdfTemplateHorizontalAlignRight PdfTemplateHorizontalAlign = "Right"
)

// PdfTemplateVerticalAlign: Specifies the vertical alignment of a PDF template on a PDF page.
type PdfTemplateVerticalAlign string

const (
	// No vertical alignment is applied. Y position will be used directly.
	PdfTemplateVerticalAlignNone PdfTemplateVerticalAlign = "None"
	// Aligns the top of the PDF template with the top of the page.
	PdfTemplateVerticalAlignTop PdfTemplateVerticalAlign = "Top"
	// Centers the PDF template vertically on the page.
	PdfTemplateVerticalAlignCenter PdfTemplateVerticalAlign = "Center"
	// Aligns the bottom of the PDF template with the bottom of the page.
	PdfTemplateVerticalAlignBottom PdfTemplateVerticalAlign = "Bottom"
)

// PdfTextAlignment: Specifies the horizontal alignment of text when rendering in a PDF document.
type PdfTextAlignment string

const (
	// Aligns the text to the left edge of the bounding area.
	PdfTextAlignmentLeft PdfTextAlignment = "Left"
	// Centers the text horizontally within the bounding area.
	PdfTextAlignmentCenter PdfTextAlignment = "Center"
	// Aligns the text to the right edge of the bounding area.
	PdfTextAlignmentRight PdfTextAlignment = "Right"
	// Justifies the text so that it spans the entire width of the bounding area.
	PdfTextAlignmentJustified PdfTextAlignment = "Justified"
)

// PdfTextAnnotationIcon: Icon displayed on the page surface for a sticky-note text annotation.
type PdfTextAnnotationIcon string

const (
	// Folded-corner note paper. Default icon used by Adobe Acrobat.
	PdfTextAnnotationIconNote PdfTextAnnotationIcon = "Note"
	// Speech bubble. Suggests a comment or discussion.
	PdfTextAnnotationIconComment PdfTextAnnotationIcon = "Comment"
	// Question mark in a circle. Suggests a query or clarification needed.
	PdfTextAnnotationIconHelp PdfTextAnnotationIcon = "Help"
	// Caret pointing up. Suggests an editorial insertion at this position.
	PdfTextAnnotationIconInsert PdfTextAnnotationIcon = "Insert"
	// Pilcrow sign. Marks a paragraph.
	PdfTextAnnotationIconParagraph PdfTextAnnotationIcon = "Paragraph"
	// Pilcrow sign with an insertion mark. Suggests that a new paragraph starts here.
	PdfTextAnnotationIconNewParagraph PdfTextAnnotationIcon = "NewParagraph"
	// Key. Suggests a point of importance or a secured item.
	PdfTextAnnotationIconKey PdfTextAnnotationIcon = "Key"
)

// PdfTextDirection: Specifies the direction in which the text flows in the PDF.
type PdfTextDirection string

const (
	// Text flows from left to right.
	PdfTextDirectionLeftToRight PdfTextDirection = "LeftToRight"
	// Text flows from right to left.
	PdfTextDirectionRightToLeft PdfTextDirection = "RightToLeft"
)

// PdfToMarkdownImageMode: The way the images of a PDF document are written in Markdown.
type PdfToMarkdownImageMode string

const (
	// The images are left out.
	PdfToMarkdownImageModeNone PdfToMarkdownImageMode = "None"
	// The images are embedded in the Markdown text.
	PdfToMarkdownImageModeEmbed PdfToMarkdownImageMode = "Embed"
	// The images are saved as PNG files in a folder and the Markdown text links to them.
	PdfToMarkdownImageModeFile PdfToMarkdownImageMode = "File"
)

// PdfToTextLayout: The resulted text layout.
type PdfToTextLayout string

const (
	// The resulting text preserves the visual layout of the text in the PDF document.
	PdfToTextLayoutOriginal PdfToTextLayout = "Original"
	// The resulting text preserves the reading order of the text in the PDF document.
	PdfToTextLayoutReading PdfToTextLayout = "Reading"
)

// PdfValidationBehavior: Specifies how HTML validation metadata is mapped to PDF form behavior.
type PdfValidationBehavior string

const (
	// Does not generate any additional validation logic.
	PdfValidationBehaviorNone PdfValidationBehavior = "None"
	// Generates basic Acrobat JavaScript validation for supported constraints.
	PdfValidationBehaviorAcrobatJavaScriptBasic PdfValidationBehavior = "AcrobatJavaScriptBasic"
)

// RtfToMarkdownImageMode: The way the pictures of an RTF document are written in Markdown.
type RtfToMarkdownImageMode string

const (
	// The pictures are not written.
	RtfToMarkdownImageModeNone RtfToMarkdownImageMode = "None"
	// The images are embedded in the Markdown text.
	RtfToMarkdownImageModeEmbed RtfToMarkdownImageMode = "Embed"
	// The images are saved as files in a folder and the Markdown text links to them.
	RtfToMarkdownImageModeFile RtfToMarkdownImageMode = "File"
)

// TaggedPdfToMarkdownImageMode: The way the images of the figures of a tagged PDF document are
// written in Markdown.
type TaggedPdfToMarkdownImageMode string

const (
	// The figures are written with their alternative text, without the images.
	TaggedPdfToMarkdownImageModeNone TaggedPdfToMarkdownImageMode = "None"
	// The images are embedded in the Markdown text.
	TaggedPdfToMarkdownImageModeEmbed TaggedPdfToMarkdownImageMode = "Embed"
	// The images are saved as PNG or JPEG files in a folder and the Markdown text links to them.
	TaggedPdfToMarkdownImageModeFile TaggedPdfToMarkdownImageMode = "File"
)

// TriggeringMode: This enumeration represents the possible modes to trigger the conversion of a
// HTML document.
type TriggeringMode string

const (
	// The conversion is starts automatically after the page was loaded in converter. Optionally a
	// conversion delay can be specified. This is the default option.
	TriggeringModeAuto TriggeringMode = "Auto"
	// The conversion will be triggered manually by a call from JavaScript to
	// winnovativeConverter_startConversion() method available in a HTML document loaded in converter.
	TriggeringModeManual TriggeringMode = "Manual"
)

// ViewerFullScreenExitMode: Used in ViewerPreferences to specify how to display the document on
// exiting full-screen mode.
type ViewerFullScreenExitMode string

const (
	// Neither document outline nor thumbnail images visible.
	ViewerFullScreenExitModeUseNone ViewerFullScreenExitMode = "UseNone"
	// Document outline visible.
	ViewerFullScreenExitModeUseOutlines ViewerFullScreenExitMode = "UseOutlines"
	// Thumbnail images visible.
	ViewerFullScreenExitModeUseThumbs ViewerFullScreenExitMode = "UseThumbs"
	// Optional content group panel visible.
	ViewerFullScreenExitModeUseOC ViewerFullScreenExitMode = "UseOC"
)

// ViewerPageLayout: A name object specifying the page layout to be used when the document is
// opened.
type ViewerPageLayout string

const (
	// Display one page at a time.
	ViewerPageLayoutSinglePage ViewerPageLayout = "SinglePage"
	// Display the pages in one column.
	ViewerPageLayoutOneColumn ViewerPageLayout = "OneColumn"
	// Display the pages in two columns, with odd numbered pages on the left.
	ViewerPageLayoutTwoColumnLeft ViewerPageLayout = "TwoColumnLeft"
	// Display the pages in two columns, with odd numbered pages on the right.
	ViewerPageLayoutTwoColumnRight ViewerPageLayout = "TwoColumnRight"
)

// ViewerPageMode: A name object specifying how the document should be displayed when opened.
type ViewerPageMode string

const (
	// Neither document outline nor thumbnail images visible.
	ViewerPageModeUseNone ViewerPageMode = "UseNone"
	// Document outline (bookmarks) visible.
	ViewerPageModeUseOutlines ViewerPageMode = "UseOutlines"
	// Thumbnail images visible.
	ViewerPageModeUseThumbs ViewerPageMode = "UseThumbs"
	// Full-screen mode, with no menu bar, window controls, or any other window visible.
	ViewerPageModeFullScreen ViewerPageMode = "FullScreen"
	// Optional content group panel visible.
	ViewerPageModeUseOC ViewerPageMode = "UseOC"
	// Document attachments visible.
	ViewerPageModeUseAttachments ViewerPageMode = "UseAttachments"
)

// ViewerPrintScaling: Used in ViewerPreferences to specify the page scaling selected by default in
// the print dialog of the viewer application.
type ViewerPrintScaling string

const (
	// The default print scaling of the viewer application.
	ViewerPrintScalingAppDefault ViewerPrintScaling = "AppDefault"
	// No page scaling. The pages are printed at their actual size.
	ViewerPrintScalingNone ViewerPrintScaling = "None"
)

// ViewerTextOrder: Used in ViewerPreferences to specify the predominant reading order for text.
type ViewerTextOrder string

const (
	// Left to right.
	ViewerTextOrderL2R ViewerTextOrder = "L2R"
	// Right to left ( including vertical writing systems such as Chinese, Japanese, and Korean ).
	ViewerTextOrderR2L ViewerTextOrder = "R2L"
)

// WordToMarkdownImageMode: The way the pictures of a Word document are written in Markdown.
type WordToMarkdownImageMode string

const (
	// The pictures are written with their alternative text, without the images.
	WordToMarkdownImageModeNone WordToMarkdownImageMode = "None"
	// The images are embedded in the Markdown text.
	WordToMarkdownImageModeEmbed WordToMarkdownImageMode = "Embed"
	// The images are saved as files in a folder and the Markdown text links to them.
	WordToMarkdownImageModeFile WordToMarkdownImageMode = "File"
)

// The named colors of the engine, as PdfColorRed, PdfColorLightYellow and the rest.
var (
	PdfColorBlack                = PdfColor{R: 0, G: 0, B: 0, Name: "Black"}
	PdfColorWhite                = PdfColor{R: 255, G: 255, B: 255, Name: "White"}
	PdfColorRed                  = PdfColor{R: 255, G: 0, B: 0, Name: "Red"}
	PdfColorGreen                = PdfColor{R: 0, G: 255, B: 0, Name: "Green"}
	PdfColorBlue                 = PdfColor{R: 0, G: 0, B: 255, Name: "Blue"}
	PdfColorCyan                 = PdfColor{R: 0, G: 255, B: 255, Name: "Cyan"}
	PdfColorMagenta              = PdfColor{R: 255, G: 0, B: 255, Name: "Magenta"}
	PdfColorYellow               = PdfColor{R: 255, G: 255, B: 0, Name: "Yellow"}
	PdfColorGray                 = PdfColor{R: 128, G: 128, B: 128, Name: "Gray"}
	PdfColorLightGray            = PdfColor{R: 192, G: 192, B: 192, Name: "LightGray"}
	PdfColorDarkGray             = PdfColor{R: 64, G: 64, B: 64, Name: "DarkGray"}
	PdfColorOrange               = PdfColor{R: 255, G: 200, B: 0, Name: "Orange"}
	PdfColorPink                 = PdfColor{R: 255, G: 175, B: 175, Name: "Pink"}
	PdfColorAliceBlue            = PdfColor{R: 240, G: 248, B: 255, Name: "AliceBlue"}
	PdfColorAntiqueWhite         = PdfColor{R: 250, G: 235, B: 215, Name: "AntiqueWhite"}
	PdfColorAqua                 = PdfColor{R: 0, G: 255, B: 255, Name: "Aqua"}
	PdfColorAquamarine           = PdfColor{R: 127, G: 255, B: 212, Name: "Aquamarine"}
	PdfColorAzure                = PdfColor{R: 240, G: 255, B: 255, Name: "Azure"}
	PdfColorBeige                = PdfColor{R: 245, G: 245, B: 220, Name: "Beige"}
	PdfColorBisque               = PdfColor{R: 255, G: 228, B: 196, Name: "Bisque"}
	PdfColorBlanchedAlmond       = PdfColor{R: 255, G: 235, B: 205, Name: "BlanchedAlmond"}
	PdfColorBlueViolet           = PdfColor{R: 138, G: 43, B: 226, Name: "BlueViolet"}
	PdfColorBrown                = PdfColor{R: 165, G: 42, B: 42, Name: "Brown"}
	PdfColorBurlyWood            = PdfColor{R: 222, G: 184, B: 135, Name: "BurlyWood"}
	PdfColorCadetBlue            = PdfColor{R: 95, G: 158, B: 160, Name: "CadetBlue"}
	PdfColorChartreuse           = PdfColor{R: 127, G: 255, B: 0, Name: "Chartreuse"}
	PdfColorChocolate            = PdfColor{R: 210, G: 105, B: 30, Name: "Chocolate"}
	PdfColorCoral                = PdfColor{R: 255, G: 127, B: 80, Name: "Coral"}
	PdfColorCornflowerBlue       = PdfColor{R: 100, G: 149, B: 237, Name: "CornflowerBlue"}
	PdfColorCornsilk             = PdfColor{R: 255, G: 248, B: 220, Name: "Cornsilk"}
	PdfColorCrimson              = PdfColor{R: 220, G: 20, B: 60, Name: "Crimson"}
	PdfColorDarkBlue             = PdfColor{R: 0, G: 0, B: 139, Name: "DarkBlue"}
	PdfColorDarkCyan             = PdfColor{R: 0, G: 139, B: 139, Name: "DarkCyan"}
	PdfColorDarkGoldenRod        = PdfColor{R: 184, G: 134, B: 11, Name: "DarkGoldenRod"}
	PdfColorDarkGreen            = PdfColor{R: 0, G: 100, B: 0, Name: "DarkGreen"}
	PdfColorDarkKhaki            = PdfColor{R: 189, G: 183, B: 107, Name: "DarkKhaki"}
	PdfColorDarkMagenta          = PdfColor{R: 139, G: 0, B: 139, Name: "DarkMagenta"}
	PdfColorDarkOliveGreen       = PdfColor{R: 85, G: 107, B: 47, Name: "DarkOliveGreen"}
	PdfColorDarkOrange           = PdfColor{R: 255, G: 140, B: 0, Name: "DarkOrange"}
	PdfColorDarkOrchid           = PdfColor{R: 153, G: 50, B: 204, Name: "DarkOrchid"}
	PdfColorDarkRed              = PdfColor{R: 139, G: 0, B: 0, Name: "DarkRed"}
	PdfColorDarkSalmon           = PdfColor{R: 233, G: 150, B: 122, Name: "DarkSalmon"}
	PdfColorDarkSeaGreen         = PdfColor{R: 143, G: 188, B: 143, Name: "DarkSeaGreen"}
	PdfColorDarkSlateBlue        = PdfColor{R: 72, G: 61, B: 139, Name: "DarkSlateBlue"}
	PdfColorDarkSlateGray        = PdfColor{R: 47, G: 79, B: 79, Name: "DarkSlateGray"}
	PdfColorDarkSlateGrey        = PdfColor{R: 47, G: 79, B: 79, Name: "DarkSlateGrey"}
	PdfColorDarkTurquoise        = PdfColor{R: 0, G: 206, B: 209, Name: "DarkTurquoise"}
	PdfColorDarkViolet           = PdfColor{R: 148, G: 0, B: 211, Name: "DarkViolet"}
	PdfColorDeepPink             = PdfColor{R: 255, G: 20, B: 147, Name: "DeepPink"}
	PdfColorDeepSkyBlue          = PdfColor{R: 0, G: 191, B: 255, Name: "DeepSkyBlue"}
	PdfColorDimGray              = PdfColor{R: 105, G: 105, B: 105, Name: "DimGray"}
	PdfColorDimGrey              = PdfColor{R: 105, G: 105, B: 105, Name: "DimGrey"}
	PdfColorDodgerBlue           = PdfColor{R: 30, G: 144, B: 255, Name: "DodgerBlue"}
	PdfColorFireBrick            = PdfColor{R: 178, G: 34, B: 34, Name: "FireBrick"}
	PdfColorFloralWhite          = PdfColor{R: 255, G: 250, B: 240, Name: "FloralWhite"}
	PdfColorForestGreen          = PdfColor{R: 34, G: 139, B: 34, Name: "ForestGreen"}
	PdfColorFuchsia              = PdfColor{R: 255, G: 0, B: 255, Name: "Fuchsia"}
	PdfColorGainsboro            = PdfColor{R: 220, G: 220, B: 220, Name: "Gainsboro"}
	PdfColorGhostWhite           = PdfColor{R: 248, G: 248, B: 255, Name: "GhostWhite"}
	PdfColorGold                 = PdfColor{R: 255, G: 215, B: 0, Name: "Gold"}
	PdfColorGoldenRod            = PdfColor{R: 218, G: 165, B: 32, Name: "GoldenRod"}
	PdfColorGrey                 = PdfColor{R: 128, G: 128, B: 128, Name: "Grey"}
	PdfColorGreenYellow          = PdfColor{R: 173, G: 255, B: 47, Name: "GreenYellow"}
	PdfColorHoneyDew             = PdfColor{R: 240, G: 255, B: 240, Name: "HoneyDew"}
	PdfColorHotPink              = PdfColor{R: 255, G: 105, B: 180, Name: "HotPink"}
	PdfColorIndianRed            = PdfColor{R: 205, G: 92, B: 92, Name: "IndianRed"}
	PdfColorIndigo               = PdfColor{R: 75, G: 0, B: 130, Name: "Indigo"}
	PdfColorIvory                = PdfColor{R: 255, G: 255, B: 240, Name: "Ivory"}
	PdfColorKhaki                = PdfColor{R: 240, G: 230, B: 140, Name: "Khaki"}
	PdfColorLavender             = PdfColor{R: 230, G: 230, B: 250, Name: "Lavender"}
	PdfColorLavenderBlush        = PdfColor{R: 255, G: 240, B: 245, Name: "LavenderBlush"}
	PdfColorLawnGreen            = PdfColor{R: 124, G: 252, B: 0, Name: "LawnGreen"}
	PdfColorLemonChiffon         = PdfColor{R: 255, G: 250, B: 205, Name: "LemonChiffon"}
	PdfColorLightBlue            = PdfColor{R: 173, G: 216, B: 230, Name: "LightBlue"}
	PdfColorLightCoral           = PdfColor{R: 240, G: 128, B: 128, Name: "LightCoral"}
	PdfColorLightCyan            = PdfColor{R: 224, G: 255, B: 255, Name: "LightCyan"}
	PdfColorLightGoldenRodYellow = PdfColor{R: 250, G: 250, B: 210, Name: "LightGoldenRodYellow"}
	PdfColorLightGreen           = PdfColor{R: 144, G: 238, B: 144, Name: "LightGreen"}
	PdfColorLightGrey            = PdfColor{R: 211, G: 211, B: 211, Name: "LightGrey"}
	PdfColorLightPink            = PdfColor{R: 255, G: 182, B: 193, Name: "LightPink"}
	PdfColorLightSalmon          = PdfColor{R: 255, G: 160, B: 122, Name: "LightSalmon"}
	PdfColorLightSeaGreen        = PdfColor{R: 32, G: 178, B: 170, Name: "LightSeaGreen"}
	PdfColorLightSkyBlue         = PdfColor{R: 135, G: 206, B: 250, Name: "LightSkyBlue"}
	PdfColorLightSlateGray       = PdfColor{R: 119, G: 136, B: 153, Name: "LightSlateGray"}
	PdfColorLightSlateGrey       = PdfColor{R: 119, G: 136, B: 153, Name: "LightSlateGrey"}
	PdfColorLightSteelBlue       = PdfColor{R: 176, G: 196, B: 222, Name: "LightSteelBlue"}
	PdfColorLightYellow          = PdfColor{R: 255, G: 255, B: 224, Name: "LightYellow"}
	PdfColorLime                 = PdfColor{R: 0, G: 255, B: 0, Name: "Lime"}
	PdfColorLimeGreen            = PdfColor{R: 50, G: 205, B: 50, Name: "LimeGreen"}
	PdfColorLinen                = PdfColor{R: 250, G: 240, B: 230, Name: "Linen"}
	PdfColorMaroon               = PdfColor{R: 128, G: 0, B: 0, Name: "Maroon"}
	PdfColorMediumAquaMarine     = PdfColor{R: 102, G: 205, B: 170, Name: "MediumAquaMarine"}
	PdfColorMediumBlue           = PdfColor{R: 0, G: 0, B: 205, Name: "MediumBlue"}
	PdfColorMediumOrchid         = PdfColor{R: 186, G: 85, B: 211, Name: "MediumOrchid"}
	PdfColorMediumPurple         = PdfColor{R: 147, G: 112, B: 219, Name: "MediumPurple"}
	PdfColorMediumSeaGreen       = PdfColor{R: 60, G: 179, B: 113, Name: "MediumSeaGreen"}
	PdfColorMediumSlateBlue      = PdfColor{R: 123, G: 104, B: 238, Name: "MediumSlateBlue"}
	PdfColorMediumSpringGreen    = PdfColor{R: 0, G: 250, B: 154, Name: "MediumSpringGreen"}
	PdfColorMediumTurquoise      = PdfColor{R: 72, G: 209, B: 204, Name: "MediumTurquoise"}
	PdfColorMediumVioletRed      = PdfColor{R: 199, G: 21, B: 133, Name: "MediumVioletRed"}
	PdfColorMidnightBlue         = PdfColor{R: 25, G: 25, B: 112, Name: "MidnightBlue"}
	PdfColorMintCream            = PdfColor{R: 245, G: 255, B: 250, Name: "MintCream"}
	PdfColorMistyRose            = PdfColor{R: 255, G: 228, B: 225, Name: "MistyRose"}
	PdfColorMoccasin             = PdfColor{R: 255, G: 228, B: 181, Name: "Moccasin"}
	PdfColorNavajoWhite          = PdfColor{R: 255, G: 222, B: 173, Name: "NavajoWhite"}
	PdfColorNavy                 = PdfColor{R: 0, G: 0, B: 128, Name: "Navy"}
	PdfColorOldLace              = PdfColor{R: 253, G: 245, B: 230, Name: "OldLace"}
	PdfColorOlive                = PdfColor{R: 128, G: 128, B: 0, Name: "Olive"}
	PdfColorOliveDrab            = PdfColor{R: 107, G: 142, B: 35, Name: "OliveDrab"}
	PdfColorOrangeRed            = PdfColor{R: 255, G: 69, B: 0, Name: "OrangeRed"}
	PdfColorOrchid               = PdfColor{R: 218, G: 112, B: 214, Name: "Orchid"}
	PdfColorPaleGoldenRod        = PdfColor{R: 238, G: 232, B: 170, Name: "PaleGoldenRod"}
	PdfColorPaleGreen            = PdfColor{R: 152, G: 251, B: 152, Name: "PaleGreen"}
	PdfColorPaleTurquoise        = PdfColor{R: 175, G: 238, B: 238, Name: "PaleTurquoise"}
	PdfColorPaleVioletRed        = PdfColor{R: 219, G: 112, B: 147, Name: "PaleVioletRed"}
	PdfColorPapayaWhip           = PdfColor{R: 255, G: 239, B: 213, Name: "PapayaWhip"}
	PdfColorPeachPuff            = PdfColor{R: 255, G: 218, B: 185, Name: "PeachPuff"}
	PdfColorPeru                 = PdfColor{R: 205, G: 133, B: 63, Name: "Peru"}
	PdfColorPlum                 = PdfColor{R: 221, G: 160, B: 221, Name: "Plum"}
	PdfColorPowderBlue           = PdfColor{R: 176, G: 224, B: 230, Name: "PowderBlue"}
	PdfColorPurple               = PdfColor{R: 128, G: 0, B: 128, Name: "Purple"}
	PdfColorRebeccaPurple        = PdfColor{R: 102, G: 51, B: 153, Name: "RebeccaPurple"}
	PdfColorRosyBrown            = PdfColor{R: 188, G: 143, B: 143, Name: "RosyBrown"}
	PdfColorRoyalBlue            = PdfColor{R: 65, G: 105, B: 225, Name: "RoyalBlue"}
	PdfColorSaddleBrown          = PdfColor{R: 139, G: 69, B: 19, Name: "SaddleBrown"}
	PdfColorSalmon               = PdfColor{R: 250, G: 128, B: 114, Name: "Salmon"}
	PdfColorSandyBrown           = PdfColor{R: 244, G: 164, B: 96, Name: "SandyBrown"}
	PdfColorSeaGreen             = PdfColor{R: 46, G: 139, B: 87, Name: "SeaGreen"}
	PdfColorSeaShell             = PdfColor{R: 255, G: 245, B: 238, Name: "SeaShell"}
	PdfColorSienna               = PdfColor{R: 160, G: 82, B: 45, Name: "Sienna"}
	PdfColorSilver               = PdfColor{R: 192, G: 192, B: 192, Name: "Silver"}
	PdfColorSkyBlue              = PdfColor{R: 135, G: 206, B: 235, Name: "SkyBlue"}
	PdfColorSlateBlue            = PdfColor{R: 106, G: 90, B: 205, Name: "SlateBlue"}
	PdfColorSlateGray            = PdfColor{R: 112, G: 128, B: 144, Name: "SlateGray"}
	PdfColorSlateGrey            = PdfColor{R: 112, G: 128, B: 144, Name: "SlateGrey"}
	PdfColorSnow                 = PdfColor{R: 255, G: 250, B: 250, Name: "Snow"}
	PdfColorSpringGreen          = PdfColor{R: 0, G: 255, B: 127, Name: "SpringGreen"}
	PdfColorSteelBlue            = PdfColor{R: 70, G: 130, B: 180, Name: "SteelBlue"}
	PdfColorTan                  = PdfColor{R: 210, G: 180, B: 140, Name: "Tan"}
	PdfColorTeal                 = PdfColor{R: 0, G: 128, B: 128, Name: "Teal"}
	PdfColorThistle              = PdfColor{R: 216, G: 191, B: 216, Name: "Thistle"}
	PdfColorTomato               = PdfColor{R: 255, G: 99, B: 71, Name: "Tomato"}
	PdfColorTurquoise            = PdfColor{R: 64, G: 224, B: 208, Name: "Turquoise"}
	PdfColorViolet               = PdfColor{R: 238, G: 130, B: 238, Name: "Violet"}
	PdfColorWheat                = PdfColor{R: 245, G: 222, B: 179, Name: "Wheat"}
	PdfColorWhiteSmoke           = PdfColor{R: 245, G: 245, B: 245, Name: "WhiteSmoke"}
	PdfColorYellowGreen          = PdfColor{R: 154, G: 205, B: 50, Name: "YellowGreen"}
)

var namedColors = map[string]PdfColor{
	"black":                PdfColorBlack,
	"white":                PdfColorWhite,
	"red":                  PdfColorRed,
	"green":                PdfColorGreen,
	"blue":                 PdfColorBlue,
	"cyan":                 PdfColorCyan,
	"magenta":              PdfColorMagenta,
	"yellow":               PdfColorYellow,
	"gray":                 PdfColorGray,
	"lightgray":            PdfColorLightGray,
	"darkgray":             PdfColorDarkGray,
	"orange":               PdfColorOrange,
	"pink":                 PdfColorPink,
	"aliceblue":            PdfColorAliceBlue,
	"antiquewhite":         PdfColorAntiqueWhite,
	"aqua":                 PdfColorAqua,
	"aquamarine":           PdfColorAquamarine,
	"azure":                PdfColorAzure,
	"beige":                PdfColorBeige,
	"bisque":               PdfColorBisque,
	"blanchedalmond":       PdfColorBlanchedAlmond,
	"blueviolet":           PdfColorBlueViolet,
	"brown":                PdfColorBrown,
	"burlywood":            PdfColorBurlyWood,
	"cadetblue":            PdfColorCadetBlue,
	"chartreuse":           PdfColorChartreuse,
	"chocolate":            PdfColorChocolate,
	"coral":                PdfColorCoral,
	"cornflowerblue":       PdfColorCornflowerBlue,
	"cornsilk":             PdfColorCornsilk,
	"crimson":              PdfColorCrimson,
	"darkblue":             PdfColorDarkBlue,
	"darkcyan":             PdfColorDarkCyan,
	"darkgoldenrod":        PdfColorDarkGoldenRod,
	"darkgreen":            PdfColorDarkGreen,
	"darkkhaki":            PdfColorDarkKhaki,
	"darkmagenta":          PdfColorDarkMagenta,
	"darkolivegreen":       PdfColorDarkOliveGreen,
	"darkorange":           PdfColorDarkOrange,
	"darkorchid":           PdfColorDarkOrchid,
	"darkred":              PdfColorDarkRed,
	"darksalmon":           PdfColorDarkSalmon,
	"darkseagreen":         PdfColorDarkSeaGreen,
	"darkslateblue":        PdfColorDarkSlateBlue,
	"darkslategray":        PdfColorDarkSlateGray,
	"darkslategrey":        PdfColorDarkSlateGrey,
	"darkturquoise":        PdfColorDarkTurquoise,
	"darkviolet":           PdfColorDarkViolet,
	"deeppink":             PdfColorDeepPink,
	"deepskyblue":          PdfColorDeepSkyBlue,
	"dimgray":              PdfColorDimGray,
	"dimgrey":              PdfColorDimGrey,
	"dodgerblue":           PdfColorDodgerBlue,
	"firebrick":            PdfColorFireBrick,
	"floralwhite":          PdfColorFloralWhite,
	"forestgreen":          PdfColorForestGreen,
	"fuchsia":              PdfColorFuchsia,
	"gainsboro":            PdfColorGainsboro,
	"ghostwhite":           PdfColorGhostWhite,
	"gold":                 PdfColorGold,
	"goldenrod":            PdfColorGoldenRod,
	"grey":                 PdfColorGrey,
	"greenyellow":          PdfColorGreenYellow,
	"honeydew":             PdfColorHoneyDew,
	"hotpink":              PdfColorHotPink,
	"indianred":            PdfColorIndianRed,
	"indigo":               PdfColorIndigo,
	"ivory":                PdfColorIvory,
	"khaki":                PdfColorKhaki,
	"lavender":             PdfColorLavender,
	"lavenderblush":        PdfColorLavenderBlush,
	"lawngreen":            PdfColorLawnGreen,
	"lemonchiffon":         PdfColorLemonChiffon,
	"lightblue":            PdfColorLightBlue,
	"lightcoral":           PdfColorLightCoral,
	"lightcyan":            PdfColorLightCyan,
	"lightgoldenrodyellow": PdfColorLightGoldenRodYellow,
	"lightgreen":           PdfColorLightGreen,
	"lightgrey":            PdfColorLightGrey,
	"lightpink":            PdfColorLightPink,
	"lightsalmon":          PdfColorLightSalmon,
	"lightseagreen":        PdfColorLightSeaGreen,
	"lightskyblue":         PdfColorLightSkyBlue,
	"lightslategray":       PdfColorLightSlateGray,
	"lightslategrey":       PdfColorLightSlateGrey,
	"lightsteelblue":       PdfColorLightSteelBlue,
	"lightyellow":          PdfColorLightYellow,
	"lime":                 PdfColorLime,
	"limegreen":            PdfColorLimeGreen,
	"linen":                PdfColorLinen,
	"maroon":               PdfColorMaroon,
	"mediumaquamarine":     PdfColorMediumAquaMarine,
	"mediumblue":           PdfColorMediumBlue,
	"mediumorchid":         PdfColorMediumOrchid,
	"mediumpurple":         PdfColorMediumPurple,
	"mediumseagreen":       PdfColorMediumSeaGreen,
	"mediumslateblue":      PdfColorMediumSlateBlue,
	"mediumspringgreen":    PdfColorMediumSpringGreen,
	"mediumturquoise":      PdfColorMediumTurquoise,
	"mediumvioletred":      PdfColorMediumVioletRed,
	"midnightblue":         PdfColorMidnightBlue,
	"mintcream":            PdfColorMintCream,
	"mistyrose":            PdfColorMistyRose,
	"moccasin":             PdfColorMoccasin,
	"navajowhite":          PdfColorNavajoWhite,
	"navy":                 PdfColorNavy,
	"oldlace":              PdfColorOldLace,
	"olive":                PdfColorOlive,
	"olivedrab":            PdfColorOliveDrab,
	"orangered":            PdfColorOrangeRed,
	"orchid":               PdfColorOrchid,
	"palegoldenrod":        PdfColorPaleGoldenRod,
	"palegreen":            PdfColorPaleGreen,
	"paleturquoise":        PdfColorPaleTurquoise,
	"palevioletred":        PdfColorPaleVioletRed,
	"papayawhip":           PdfColorPapayaWhip,
	"peachpuff":            PdfColorPeachPuff,
	"peru":                 PdfColorPeru,
	"plum":                 PdfColorPlum,
	"powderblue":           PdfColorPowderBlue,
	"purple":               PdfColorPurple,
	"rebeccapurple":        PdfColorRebeccaPurple,
	"rosybrown":            PdfColorRosyBrown,
	"royalblue":            PdfColorRoyalBlue,
	"saddlebrown":          PdfColorSaddleBrown,
	"salmon":               PdfColorSalmon,
	"sandybrown":           PdfColorSandyBrown,
	"seagreen":             PdfColorSeaGreen,
	"seashell":             PdfColorSeaShell,
	"sienna":               PdfColorSienna,
	"silver":               PdfColorSilver,
	"skyblue":              PdfColorSkyBlue,
	"slateblue":            PdfColorSlateBlue,
	"slategray":            PdfColorSlateGray,
	"slategrey":            PdfColorSlateGrey,
	"snow":                 PdfColorSnow,
	"springgreen":          PdfColorSpringGreen,
	"steelblue":            PdfColorSteelBlue,
	"tan":                  PdfColorTan,
	"teal":                 PdfColorTeal,
	"thistle":              PdfColorThistle,
	"tomato":               PdfColorTomato,
	"turquoise":            PdfColorTurquoise,
	"violet":               PdfColorViolet,
	"wheat":                PdfColorWheat,
	"whitesmoke":           PdfColorWhiteSmoke,
	"yellowgreen":          PdfColorYellowGreen,
}

// The named page sizes of the engine, as PdfPageSizeA4, PdfPageSizeLetter and the rest.
var (
	PdfPageSizeLetter      = PdfPageSize{Width: 612, Height: 792, Name: "Letter"}
	PdfPageSizeNote        = PdfPageSize{Width: 612, Height: 792, Name: "Note"}
	PdfPageSizeLegal       = PdfPageSize{Width: 612, Height: 1008, Name: "Legal"}
	PdfPageSizeA0          = PdfPageSize{Width: 2384, Height: 3370, Name: "A0"}
	PdfPageSizeA1          = PdfPageSize{Width: 1684, Height: 2384, Name: "A1"}
	PdfPageSizeA2          = PdfPageSize{Width: 1191, Height: 1684, Name: "A2"}
	PdfPageSizeA3          = PdfPageSize{Width: 842, Height: 1191, Name: "A3"}
	PdfPageSizeA4          = PdfPageSize{Width: 595, Height: 842, Name: "A4"}
	PdfPageSizeA5          = PdfPageSize{Width: 420, Height: 595, Name: "A5"}
	PdfPageSizeA6          = PdfPageSize{Width: 297, Height: 420, Name: "A6"}
	PdfPageSizeA7          = PdfPageSize{Width: 210, Height: 297, Name: "A7"}
	PdfPageSizeA8          = PdfPageSize{Width: 148, Height: 210, Name: "A8"}
	PdfPageSizeA9          = PdfPageSize{Width: 105, Height: 148, Name: "A9"}
	PdfPageSizeA10         = PdfPageSize{Width: 73, Height: 105, Name: "A10"}
	PdfPageSizeB0          = PdfPageSize{Width: 2920, Height: 4127, Name: "B0"}
	PdfPageSizeB1          = PdfPageSize{Width: 2064, Height: 2920, Name: "B1"}
	PdfPageSizeB2          = PdfPageSize{Width: 1460, Height: 2064, Name: "B2"}
	PdfPageSizeB3          = PdfPageSize{Width: 1032, Height: 1460, Name: "B3"}
	PdfPageSizeB4          = PdfPageSize{Width: 729, Height: 1032, Name: "B4"}
	PdfPageSizeB5          = PdfPageSize{Width: 516, Height: 729, Name: "B5"}
	PdfPageSizeArchE       = PdfPageSize{Width: 2592, Height: 3456, Name: "ArchE"}
	PdfPageSizeArchD       = PdfPageSize{Width: 1728, Height: 2592, Name: "ArchD"}
	PdfPageSizeArchC       = PdfPageSize{Width: 1296, Height: 1728, Name: "ArchC"}
	PdfPageSizeArchB       = PdfPageSize{Width: 864, Height: 1296, Name: "ArchB"}
	PdfPageSizeArchA       = PdfPageSize{Width: 648, Height: 864, Name: "ArchA"}
	PdfPageSizeFlsa        = PdfPageSize{Width: 612, Height: 936, Name: "Flsa"}
	PdfPageSizeHalfLetter  = PdfPageSize{Width: 396, Height: 612, Name: "HalfLetter"}
	PdfPageSizeLetter11x17 = PdfPageSize{Width: 792, Height: 1224, Name: "Letter11x17"}
	PdfPageSizeLedger      = PdfPageSize{Width: 1224, Height: 792, Name: "Ledger"}
	PdfPageSizeExecutive   = PdfPageSize{Width: 522, Height: 756, Name: "Executive"}
)

func init() {
	registerDefaults(func() any { return NewHtmlToPdfConverter() })
	registerDefaults(func() any { return NewHtmlToImageConverter() })
	registerDefaults(func() any { return NewWordToPdfConverter() })
	registerDefaults(func() any { return NewExcelToPdfConverter() })
	registerDefaults(func() any { return NewRtfToPdfConverter() })
	registerDefaults(func() any { return NewMarkdownToPdfConverter() })
	registerDefaults(func() any { return NewPdfToTextConverter() })
	registerDefaults(func() any { return NewPdfToImageConverter() })
	registerDefaults(func() any { return NewPdfImagesExtractor() })
	registerDefaults(func() any { return NewHtmlToMarkdownConverter() })
	registerDefaults(func() any { return NewPdfToMarkdownConverter() })
	registerDefaults(func() any { return NewTaggedPdfToMarkdownConverter() })
	registerDefaults(func() any { return NewWordToMarkdownConverter() })
	registerDefaults(func() any { return NewExcelToMarkdownConverter() })
	registerDefaults(func() any { return NewRtfToMarkdownConverter() })
	registerDefaults(func() any { return newPdfTagger() })
	registerDefaults(func() any { return NewAuthenticationOptions() })
	registerDefaults(func() any { return NewExcelToPdfConversionInfo() })
	registerDefaults(func() any { return NewExcelToPdfDocumentOptions() })
	registerDefaults(func() any { return NewExtractedImage() })
	registerDefaults(func() any { return NewFindTextLocation() })
	registerDefaults(func() any { return NewHtmlElementInfo() })
	registerDefaults(func() any { return NewHtmlToPdfConversionInfo() })
	registerDefaults(func() any { return NewMarkdownToPdfConversionInfo() })
	registerDefaults(func() any { return NewMarkdownToPdfDocumentOptions() })
	registerDefaults(func() any { return NewNameValuePair() })
	registerDefaults(func() any { return NewPdfAccessibilityProperties() })
	registerDefaults(func() any { return NewPdfArcElement() })
	registerDefaults(func() any { return newPdfCheckBoxField() })
	registerDefaults(func() any { return newPdfChoiceFormField() })
	registerDefaults(func() any { return NewPdfCircleElement() })
	registerDefaults(func() any { return newPdfComboBoxField() })
	registerDefaults(func() any { return NewPdfDigitalSignature() })
	registerDefaults(func() any { return NewPdfDigitalSignatureAppearance() })
	registerDefaults(func() any { return NewPdfDocumentCreateSettings() })
	registerDefaults(func() any { return NewPdfDocumentInfo() })
	registerDefaults(func() any { return NewPdfDocumentOptions() })
	registerDefaults(func() any { return NewPdfDocumentTableOfContents() })
	registerDefaults(func() any { return NewPdfEllipseElement() })
	registerDefaults(func() any { return newPdfExcelElement() })
	registerDefaults(func() any { return NewPdfFileAttachment() })
	registerDefaults(func() any { return NewPdfFileAttachmentAnnotation() })
	registerDefaults(func() any { return newPdfFormField() })
	registerDefaults(func() any { return NewPdfFormFieldActions() })
	registerDefaults(func() any { return NewPdfFormFieldInfo() })
	registerDefaults(func() any { return NewPdfFormFieldWidgetInfo() })
	registerDefaults(func() any { return NewPdfFormOptions() })
	registerDefaults(func() any { return newPdfGoToNamedDestinationAction() })
	registerDefaults(func() any { return newPdfGoToPageAction() })
	registerDefaults(func() any { return newPdfGradientFill() })
	registerDefaults(func() any { return newPdfHideFieldsAction() })
	registerDefaults(func() any { return newPdfHtmlElement() })
	registerDefaults(func() any { return NewPdfHtmlHeaderFooter() })
	registerDefaults(func() any { return newPdfHtmlImageElement() })
	registerDefaults(func() any { return NewPdfHtmlTemplate() })
	registerDefaults(func() any { return NewPdfImageElement() })
	registerDefaults(func() any { return NewPdfImagesExtractionInfo() })
	registerDefaults(func() any { return newPdfImportDataAction() })
	registerDefaults(func() any { return newPdfJavaScriptAction() })
	registerDefaults(func() any { return NewPdfLineElement() })
	registerDefaults(func() any { return NewPdfLineStyle() })
	registerDefaults(func() any { return NewPdfLinkAnnotation() })
	registerDefaults(func() any { return newPdfListBoxField() })
	registerDefaults(func() any { return NewPdfLongTermValidationOptions() })
	registerDefaults(func() any { return newPdfMarkdownElement() })
	registerDefaults(func() any { return newPdfNamedAction() })
	registerDefaults(func() any { return newPdfOpenUrlAction() })
	registerDefaults(func() any { return newPdfPageElement() })
	registerDefaults(func() any { return NewPdfPageImage() })
	registerDefaults(func() any { return NewPdfPageInfo() })
	registerDefaults(func() any { return NewPdfPathElement() })
	registerDefaults(func() any { return NewPdfPolygonElement() })
	registerDefaults(func() any { return NewPdfPolylineElement() })
	registerDefaults(func() any { return newPdfPushButtonField() })
	registerDefaults(func() any { return newPdfRadioButton() })
	registerDefaults(func() any { return newPdfRadioGroupField() })
	registerDefaults(func() any { return NewPdfRectangleElement() })
	registerDefaults(func() any { return NewPdfRedactionResult() })
	registerDefaults(func() any { return NewPdfRenderedRectangle() })
	registerDefaults(func() any { return newPdfResetFormAction() })
	registerDefaults(func() any { return NewPdfRoundedRectangleElement() })
	registerDefaults(func() any { return newPdfRtfElement() })
	registerDefaults(func() any { return NewPdfSecurityInfo() })
	registerDefaults(func() any { return NewPdfSecurityOptions() })
	registerDefaults(func() any { return NewPdfSignatureField() })
	registerDefaults(func() any { return NewPdfSignatureInfo() })
	registerDefaults(func() any { return NewPdfSizeF() })
	registerDefaults(func() any { return newPdfSubmitFormAction() })
	registerDefaults(func() any { return NewPdfTaggedImage() })
	registerDefaults(func() any { return NewPdfTaggingResult() })
	registerDefaults(func() any { return NewPdfTemplate() })
	registerDefaults(func() any { return NewPdfTextAnnotation() })
	registerDefaults(func() any { return NewPdfTextElement() })
	registerDefaults(func() any { return newPdfTextField() })
	registerDefaults(func() any { return NewPdfTextMatch() })
	registerDefaults(func() any { return NewPdfToImageConversionInfo() })
	registerDefaults(func() any { return NewPdfToTextConversionInfo() })
	registerDefaults(func() any { return newPdfWidgetFormField() })
	registerDefaults(func() any { return newPdfWordElement() })
	registerDefaults(func() any { return NewProxyOptions() })
	registerDefaults(func() any { return NewRtfToPdfConversionInfo() })
	registerDefaults(func() any { return NewRtfToPdfDocumentOptions() })
	registerDefaults(func() any { return NewTableOfContentsOptions() })
	registerDefaults(func() any { return NewViewerPreferences() })
	registerDefaults(func() any { return NewWordToPdfConversionInfo() })
	registerDefaults(func() any { return NewWordToPdfDocumentOptions() })
	registerWireType("PdfCheckBoxField", func() any { return newPdfCheckBoxField() })
	registerWireType("PdfComboBoxField", func() any { return newPdfComboBoxField() })
	registerWireType("PdfGoToNamedDestinationAction", func() any { return newPdfGoToNamedDestinationAction() })
	registerWireType("PdfGoToPageAction", func() any { return newPdfGoToPageAction() })
	registerWireType("PdfHideFieldsAction", func() any { return newPdfHideFieldsAction() })
	registerWireType("PdfImportDataAction", func() any { return newPdfImportDataAction() })
	registerWireType("PdfJavaScriptAction", func() any { return newPdfJavaScriptAction() })
	registerWireType("PdfListBoxField", func() any { return newPdfListBoxField() })
	registerWireType("PdfNamedAction", func() any { return newPdfNamedAction() })
	registerWireType("PdfOpenUrlAction", func() any { return newPdfOpenUrlAction() })
	registerWireType("PdfPushButtonField", func() any { return newPdfPushButtonField() })
	registerWireType("PdfRadioGroupField", func() any { return newPdfRadioGroupField() })
	registerWireType("PdfResetFormAction", func() any { return newPdfResetFormAction() })
	registerWireType("PdfSubmitFormAction", func() any { return newPdfSubmitFormAction() })
	registerWireType("PdfTextField", func() any { return newPdfTextField() })
	registerWireAlways(func() any { return newPdfCheckBoxField() }, "pageNumber", "x", "y", "width", "height", "name")
	registerWireAlways(func() any { return newPdfComboBoxField() }, "pageNumber", "x", "y", "width", "height", "name")
	registerWireAlways(func() any { return newPdfExcelElement() }, "excelData")
	registerWireAlways(func() any { return newPdfGoToNamedDestinationAction() }, "destinationName")
	registerWireAlways(func() any { return newPdfGoToPageAction() }, "pageNumber", "location")
	registerWireAlways(func() any { return newPdfGradientFill() }, "startColor", "endColor", "direction")
	registerWireAlways(func() any { return newPdfHideFieldsAction() }, "fieldNames", "hide")
	registerWireAlways(func() any { return newPdfHtmlElement() }, "html", "htmlBaseUrl", "htmlSourceUrl")
	registerWireAlways(func() any { return newPdfHtmlImageElement() }, "url", "html", "baseUrl")
	registerWireAlways(func() any { return newPdfImportDataAction() }, "filePath")
	registerWireAlways(func() any { return newPdfJavaScriptAction() }, "code")
	registerWireAlways(func() any { return newPdfListBoxField() }, "pageNumber", "x", "y", "width", "height", "name")
	registerWireAlways(func() any { return newPdfMarkdownElement() }, "markdownContent", "baseUrl")
	registerWireAlways(func() any { return newPdfNamedAction() }, "actionType")
	registerWireAlways(func() any { return newPdfOpenUrlAction() }, "url")
	registerWireAlways(func() any { return newPdfPageElement() }, "pdfData", "pageNumber")
	registerWireAlways(func() any { return newPdfPushButtonField() }, "caption", "pageNumber", "x", "y", "width", "height", "name")
	registerWireAlways(func() any { return newPdfRadioButton() }, "exportValue", "pageNumber", "x", "y", "width", "height")
	registerWireAlways(func() any { return newPdfRadioGroupField() }, "name")
	registerWireAlways(func() any { return newPdfResetFormAction() }, "fieldNames")
	registerWireAlways(func() any { return newPdfRtfElement() }, "rtfData")
	registerWireAlways(func() any { return newPdfSubmitFormAction() }, "url")
	registerWireAlways(func() any { return newPdfTextField() }, "pageNumber", "x", "y", "width", "height", "name")
	registerWireAlways(func() any { return newPdfWordElement() }, "wordData")
}
