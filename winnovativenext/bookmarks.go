package winnovativenext

import (
	"errors"
	"reflect"
)

// PdfBookmark is an entry of the document outline (bookmarks panel of the viewer): a title that
// opens a page location or a URL, with an optional style and child entries.
type PdfBookmark struct {
	title      string
	url        string
	pageNumber int
	location   *PdfLinkPageLocation
	bold       bool
	italic     bool
	color      PdfColor
	open       bool
	children   *PdfBookmarkCollection
	parent     *PdfBookmark
	id         string
	changed    map[string]bool
	container  *PdfBookmarkCollection
}

func newBookmark(title string) *PdfBookmark {
	b := &PdfBookmark{title: title, open: true, color: PdfColorNone, changed: map[string]bool{}}
	b.children = &PdfBookmarkCollection{owner: b}
	return b
}

// NewPdfBookmark creates a bookmark that opens a page of the document; a nil location shows the
// whole page.
func NewPdfBookmark(title string, pageNumber int, location *PdfLinkPageLocation) (*PdfBookmark, error) {
	if pageNumber < 1 {
		return nil, errors.New("the page number must be 1 or greater")
	}
	b := newBookmark(title)
	b.pageNumber, b.location = pageNumber, location
	return b, nil
}

// NewPdfBookmarkToUrl creates a bookmark that opens a URL.
func NewPdfBookmarkToUrl(title string, url string) (*PdfBookmark, error) {
	if url == "" {
		return nil, errors.New("the bookmark URL cannot be empty")
	}
	b := newBookmark(title)
	b.url = url
	return b, nil
}

// Title returns the text shown in the outline.
func (b *PdfBookmark) Title() string { return b.title }

// SetTitle sets the text shown in the outline.
func (b *PdfBookmark) SetTitle(title string) { b.title = title; b.touch("title") }

// PageNumber returns the 1-based number of the page the bookmark opens; 0 for a bookmark that opens a URL.
func (b *PdfBookmark) PageNumber() int { return b.pageNumber }

// SetPageNumber sets the 1-based number of the page the bookmark opens.
func (b *PdfBookmark) SetPageNumber(pageNumber int) { b.pageNumber = pageNumber; b.touch("pageNumber") }

// Location returns the position and zoom on the target page, or nil to show the whole page.
func (b *PdfBookmark) Location() *PdfLinkPageLocation { return b.location }

// SetLocation sets the position and zoom on the target page; nil shows the whole page.
func (b *PdfBookmark) SetLocation(location *PdfLinkPageLocation) {
	b.location = location
	b.touch("location")
}

// Url returns the URL the bookmark opens, or an empty string for a bookmark that opens a page.
func (b *PdfBookmark) Url() string { return b.url }

// SetUrl sets the URL the bookmark opens.
func (b *PdfBookmark) SetUrl(url string) { b.url = url; b.touch("url") }

// Bold reports whether the title is shown in bold.
func (b *PdfBookmark) Bold() bool { return b.bold }

// SetBold shows the title in bold.
func (b *PdfBookmark) SetBold(bold bool) { b.bold = bold; b.touch("bold") }

// Italic reports whether the title is shown in italic.
func (b *PdfBookmark) Italic() bool { return b.italic }

// SetItalic shows the title in italic.
func (b *PdfBookmark) SetItalic(italic bool) { b.italic = italic; b.touch("italic") }

// Color returns the color of the title, or PdfColorNone for the viewer's default color.
func (b *PdfBookmark) Color() PdfColor { return b.color }

// SetColor sets the color of the title; PdfColorNone means the viewer's default color.
func (b *PdfBookmark) SetColor(color PdfColor) { b.color = color; b.touch("color") }

// Open reports whether the child entries are shown expanded when the document is opened. The
// default value is true.
func (b *PdfBookmark) Open() bool { return b.open }

// SetOpen shows the child entries expanded when the document is opened.
func (b *PdfBookmark) SetOpen(open bool) { b.open = open; b.touch("open") }

// Children returns the child entries of this bookmark.
func (b *PdfBookmark) Children() *PdfBookmarkCollection { return b.children }

// Parent returns the bookmark this entry is a child of, or nil for a top-level entry.
func (b *PdfBookmark) Parent() *PdfBookmark { return b.parent }

func (b *PdfBookmark) touch(member string) {
	if b.id != "" {
		b.changed[member] = true
	}
	if b.container != nil {
		b.container.notifyChanged()
	}
}

func (b *PdfBookmark) writeWire(w *jsonWriter) {
	w.buf.WriteByte('{')
	first := true
	field := func(name string, value any) {
		if !first {
			w.buf.WriteByte(',')
		}
		first = false
		w.writeString(name)
		w.buf.WriteByte(':')
		w.write(reflect.ValueOf(value))
	}
	colorValue := func() any {
		if b.color.IsNone() {
			return "none"
		}
		return b.color
	}
	if b.id != "" {
		field("id", b.id)
		if b.changed["title"] {
			field("title", b.title)
		}
		if b.changed["pageNumber"] {
			field("pageNumber", b.pageNumber)
		}
		if b.changed["location"] {
			if b.location == nil {
				field("location", "none")
			} else {
				field("location", b.location)
			}
		}
		if b.changed["url"] {
			field("url", b.url)
		}
		if b.changed["bold"] {
			field("bold", b.bold)
		}
		if b.changed["italic"] {
			field("italic", b.italic)
		}
		if b.changed["color"] {
			field("color", colorValue())
		}
		if b.changed["open"] {
			field("open", b.open)
		}
		if b.children.modified {
			field("children", b.children)
		}
	} else {
		field("title", b.title)
		if b.url != "" {
			field("url", b.url)
		} else {
			field("pageNumber", b.pageNumber)
			if b.location != nil {
				field("location", b.location)
			}
		}
		if b.bold {
			field("bold", true)
		}
		if b.italic {
			field("italic", true)
		}
		if !b.color.IsNone() {
			field("color", b.color)
		}
		if !b.open {
			field("open", false)
		}
		if b.children.Count() > 0 {
			field("children", b.children)
		}
	}
	w.buf.WriteByte('}')
}

func readBookmark(node any) *PdfBookmark {
	b := newBookmark(jsonText(node, "title", ""))
	b.id = jsonText(node, "id", "")
	b.pageNumber = jsonInt(node, "pageNumber", 0)
	b.location = readLocation(jsonNode(node, "location"))
	b.url = jsonText(node, "url", "")
	b.bold = jsonBool(node, "bold", false)
	b.italic = jsonBool(node, "italic", false)
	b.open = jsonBool(node, "open", true)
	if color := jsonNode(node, "color"); color != nil {
		b.color = NewPdfColor(jsonInt(color, "r", 0), jsonInt(color, "g", 0), jsonInt(color, "b", 0))
	}
	for _, child := range jsonItems(jsonNode(node, "children")) {
		b.children.load(readBookmark(child))
	}
	return b
}

// PdfBookmarkCollection is an ordered collection of bookmarks: the top-level entries of a document
// outline or the child entries of a bookmark.
type PdfBookmarkCollection struct {
	items    []*PdfBookmark
	owner    *PdfBookmark
	modified bool
}

// NewPdfBookmarkCollection creates an empty collection.
func NewPdfBookmarkCollection() *PdfBookmarkCollection {
	return &PdfBookmarkCollection{}
}

// Count returns the number of bookmarks in the collection.
func (c *PdfBookmarkCollection) Count() int { return len(c.items) }

// Item returns the bookmark at the given 0-based position.
func (c *PdfBookmarkCollection) Item(index int) *PdfBookmark { return c.items[index] }

// Items returns the bookmarks of the collection in order.
func (c *PdfBookmarkCollection) Items() []*PdfBookmark {
	return append([]*PdfBookmark(nil), c.items...)
}

// Add creates a bookmark that opens a page and adds it at the end of the collection; a nil
// location shows the whole page.
func (c *PdfBookmarkCollection) Add(title string, pageNumber int, location *PdfLinkPageLocation) (*PdfBookmark, error) {
	b, err := NewPdfBookmark(title, pageNumber, location)
	if err != nil {
		return nil, err
	}
	return b, c.AddBookmark(b)
}

// AddUrl creates a bookmark that opens a URL and adds it at the end of the collection.
func (c *PdfBookmarkCollection) AddUrl(title string, url string) (*PdfBookmark, error) {
	b, err := NewPdfBookmarkToUrl(title, url)
	if err != nil {
		return nil, err
	}
	return b, c.AddBookmark(b)
}

// AddBookmark adds a bookmark at the end of the collection.
func (c *PdfBookmarkCollection) AddBookmark(bookmark *PdfBookmark) error {
	return c.Insert(len(c.items), bookmark)
}

// Insert inserts a bookmark at the given 0-based position.
func (c *PdfBookmarkCollection) Insert(index int, bookmark *PdfBookmark) error {
	if bookmark == nil {
		return errors.New("a bookmark is required")
	}
	if bookmark.container == c {
		old := c.IndexOf(bookmark)
		c.items = append(c.items[:old], c.items[old+1:]...)
		if old < index {
			index--
		}
	} else if bookmark.container != nil {
		bookmark.container.detach(bookmark)
	}
	if index < 0 || index > len(c.items) {
		return errors.New("the position is outside the collection")
	}
	c.items = append(c.items, nil)
	copy(c.items[index+1:], c.items[index:])
	c.items[index] = bookmark
	bookmark.container = c
	bookmark.parent = c.owner
	c.notifyChanged()
	return nil
}

// Remove removes a bookmark and its children from the collection and reports whether it was there.
func (c *PdfBookmarkCollection) Remove(bookmark *PdfBookmark) bool {
	if bookmark == nil || c.IndexOf(bookmark) < 0 {
		return false
	}
	c.detach(bookmark)
	return true
}

// RemoveAt removes the bookmark at the given 0-based position.
func (c *PdfBookmarkCollection) RemoveAt(index int) {
	c.detach(c.items[index])
}

// Clear removes every bookmark.
func (c *PdfBookmarkCollection) Clear() {
	for _, b := range c.items {
		b.container, b.parent = nil, nil
	}
	c.items = nil
	c.notifyChanged()
}

// IndexOf returns the 0-based position of a bookmark in the collection, or -1.
func (c *PdfBookmarkCollection) IndexOf(bookmark *PdfBookmark) int {
	for i, b := range c.items {
		if b == bookmark {
			return i
		}
	}
	return -1
}

// Find returns the first bookmark with the given title, searching the child entries too when
// recursive is true, or nil.
func (c *PdfBookmarkCollection) Find(title string, recursive bool) *PdfBookmark {
	list := c.items
	if recursive {
		list = c.GetAllBookmarks()
	}
	for _, b := range list {
		if b.title == title {
			return b
		}
	}
	return nil
}

// GetAllBookmarks returns every bookmark of the collection and of their children, depth first.
func (c *PdfBookmarkCollection) GetAllBookmarks() []*PdfBookmark {
	var all []*PdfBookmark
	for _, b := range c.items {
		all = append(all, b)
		all = append(all, b.children.GetAllBookmarks()...)
	}
	return all
}

func (c *PdfBookmarkCollection) detach(bookmark *PdfBookmark) {
	if index := c.IndexOf(bookmark); index >= 0 {
		c.items = append(c.items[:index], c.items[index+1:]...)
	}
	bookmark.container, bookmark.parent = nil, nil
	c.notifyChanged()
}

func (c *PdfBookmarkCollection) notifyChanged() {
	c.modified = true
	if c.owner != nil && c.owner.container != nil {
		c.owner.container.notifyChanged()
	}
}

func (c *PdfBookmarkCollection) load(bookmark *PdfBookmark) {
	c.items = append(c.items, bookmark)
	bookmark.container = c
	bookmark.parent = c.owner
}

func (c *PdfBookmarkCollection) isEmptyWire() bool { return len(c.items) == 0 }

func (c *PdfBookmarkCollection) writeWire(w *jsonWriter) {
	w.buf.WriteByte('[')
	for i, b := range c.items {
		if i > 0 {
			w.buf.WriteByte(',')
		}
		b.writeWire(w)
	}
	w.buf.WriteByte(']')
}
