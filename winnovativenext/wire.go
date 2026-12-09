package winnovativenext

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type resourceBag struct {
	entries map[string]string
}

func newResourceBag() *resourceBag {
	return &resourceBag{entries: map[string]string{}}
}

func (b *resourceBag) Add(data []byte) string {
	sum := sha256.Sum256(data)
	id := hex.EncodeToString(sum[:])
	if _, exists := b.entries[id]; !exists {
		b.entries[id] = base64.StdEncoding.EncodeToString(data)
	}
	return id
}

func (b *resourceBag) Entries() map[string]string {
	return b.entries
}

func (b *resourceBag) Len() int {
	return len(b.entries)
}

type wireField struct {
	Name  string
	Value any
}

type wireMap []wireField

func (m wireMap) get(name string) any {
	for _, field := range m {
		if field.Name == name {
			return field.Value
		}
	}
	return nil
}

type wireWriter interface {
	writeWire(w *jsonWriter)
}

type forcedProvider interface {
	isForced(field string) bool
}

type emptyWire interface {
	isEmptyWire() bool
}

type flagName struct {
	name  string
	value int64
}

var (
	defaultsMutex    sync.Mutex
	defaultsRegistry = map[reflect.Type]func() any{}
	defaultsCache    = map[reflect.Type]reflect.Value{}
	wireTypes        = map[reflect.Type]string{}
	wireAlways       = map[reflect.Type]map[string]bool{}
)

func structType(constructor func() any) reflect.Type {
	t := reflect.TypeOf(constructor())
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	return t
}

func registerWireType(name string, constructor func() any) {
	t := structType(constructor)
	defaultsMutex.Lock()
	wireTypes[t] = name
	defaultsMutex.Unlock()
}

func registerWireAlways(constructor func() any, names ...string) {
	t := structType(constructor)
	set := map[string]bool{}
	for _, name := range names {
		set[name] = true
	}
	defaultsMutex.Lock()
	wireAlways[t] = set
	defaultsMutex.Unlock()
}

func wireTypeOf(t reflect.Type) (string, map[string]bool) {
	defaultsMutex.Lock()
	defer defaultsMutex.Unlock()
	return wireTypes[t], wireAlways[t]
}

func registerDefaults(constructor func() any) {
	instance := reflect.ValueOf(constructor())
	for instance.Kind() == reflect.Ptr {
		instance = instance.Elem()
	}
	defaultsMutex.Lock()
	defaultsRegistry[instance.Type()] = constructor
	defaultsMutex.Unlock()
}

func defaultsOf(t reflect.Type) reflect.Value {
	defaultsMutex.Lock()
	defer defaultsMutex.Unlock()
	if cached, ok := defaultsCache[t]; ok {
		return cached
	}
	constructor, ok := defaultsRegistry[t]
	if !ok {
		return reflect.Value{}
	}
	instance := reflect.ValueOf(constructor())
	for instance.Kind() == reflect.Ptr {
		instance = instance.Elem()
	}
	defaultsCache[t] = instance
	return instance
}

func encode(value any, resources *resourceBag) (string, error) {
	var failure error
	w := &jsonWriter{resources: resources, failure: &failure}
	w.write(reflect.ValueOf(value))
	if failure != nil {
		return "", failure
	}
	return w.buf.String(), nil
}

func serialize(value any, resources *resourceBag) string {
	text, _ := encode(value, resources)
	return text
}

type jsonWriter struct {
	buf       bytes.Buffer
	resources *resourceBag
	failure   *error
}

func (w *jsonWriter) number(f float64, bits int) string {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		if w.failure != nil && *w.failure == nil {
			*w.failure = fmt.Errorf("%w: a numeric option is %v; only finite numbers can be sent to the service", ErrInvalidOptions, f)
		}
		return "null"
	}
	return formatFloat(f, bits)
}

var (
	timeType      = reflect.TypeOf(time.Time{})
	colorType     = reflect.TypeOf(PdfColor{})
	pageSizeType  = reflect.TypeOf(PdfPageSize{})
	bytesType     = reflect.TypeOf([]byte(nil))
	wireWriterT   = reflect.TypeOf((*wireWriter)(nil)).Elem()
	wireMapType   = reflect.TypeOf(wireMap(nil))
	resourcesType = reflect.TypeOf(map[string]string(nil))
	fontType      = reflect.TypeOf(PdfFont{})
	baseFontType  = reflect.TypeOf(PdfBaseFont{})
	locationType  = reflect.TypeOf(PdfLinkPageLocation{})
	pairsType     = reflect.TypeOf(NameValuePairsCollection{})
)

func (w *jsonWriter) write(v reflect.Value) {
	if !v.IsValid() {
		w.buf.WriteString("null")
		return
	}
	if v.Kind() == reflect.Interface {
		if v.IsNil() {
			w.buf.WriteString("null")
			return
		}
		w.write(v.Elem())
		return
	}
	if v.Type() == wireMapType {
		w.writeMap(v.Interface().(wireMap))
		return
	}
	if v.Type() == resourcesType {
		w.writeResources(v.Interface().(map[string]string))
		return
	}
	if v.Kind() == reflect.Ptr || v.Kind() == reflect.Slice || v.Kind() == reflect.Map {
		if v.IsNil() {
			w.buf.WriteString("null")
			return
		}
	}
	if v.CanInterface() && v.Type().Implements(wireWriterT) {
		v.Interface().(wireWriter).writeWire(w)
		return
	}
	if v.Kind() == reflect.Ptr {
		w.write(v.Elem())
		return
	}
	if v.Kind() == reflect.Struct && !v.CanAddr() {
		copied := reflect.New(v.Type()).Elem()
		copied.Set(v)
		v = copied
	}
	switch v.Type() {
	case timeType:
		w.writeString(v.Interface().(time.Time).UTC().Format("2006-01-02T15:04:05.0000000Z07:00"))
		return
	case colorType:
		w.writeColor(v.Interface().(PdfColor))
		return
	case pageSizeType:
		w.writePageSize(v.Interface().(PdfPageSize))
		return
	case fontType:
		w.writeFont(v.Addr().Interface().(*PdfFont))
		return
	case baseFontType:
		w.buf.WriteString(`{"baseFont":`)
		w.writeBaseFont(v.Addr().Interface().(*PdfBaseFont))
		w.buf.WriteByte('}')
		return
	case locationType:
		w.writeLocation(v.Addr().Interface().(*PdfLinkPageLocation))
		return
	case pairsType:
		w.writePairs(v.Addr().Interface().(*NameValuePairsCollection))
		return
	case bytesType:
		w.writeBytes(v.Bytes())
		return
	}
	switch v.Kind() {
	case reflect.String:
		w.writeString(v.String())
	case reflect.Bool:
		if v.Bool() {
			w.buf.WriteString("true")
		} else {
			w.buf.WriteString("false")
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		w.buf.WriteString(strconv.FormatInt(v.Int(), 10))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		w.buf.WriteString(strconv.FormatUint(v.Uint(), 10))
	case reflect.Float32:
		w.buf.WriteString(w.number(v.Float(), 32))
	case reflect.Float64:
		w.buf.WriteString(w.number(v.Float(), 64))
	case reflect.Slice, reflect.Array:
		w.buf.WriteByte('[')
		for i := 0; i < v.Len(); i++ {
			if i > 0 {
				w.buf.WriteByte(',')
			}
			w.write(v.Index(i))
		}
		w.buf.WriteByte(']')
	case reflect.Map:
		keys := v.MapKeys()
		sort.Slice(keys, func(i, j int) bool { return keys[i].String() < keys[j].String() })
		w.buf.WriteByte('{')
		for i, key := range keys {
			if i > 0 {
				w.buf.WriteByte(',')
			}
			w.writeString(key.String())
			w.buf.WriteByte(':')
			w.write(v.MapIndex(key))
		}
		w.buf.WriteByte('}')
	case reflect.Struct:
		w.writeObject(v, false)
	default:
		w.buf.WriteString("null")
	}
}

func (w *jsonWriter) writeMap(m wireMap) {
	w.buf.WriteByte('{')
	first := true
	for _, field := range m {
		if field.Value == nil {
			continue
		}
		value := reflect.ValueOf(field.Value)
		if (value.Kind() == reflect.Ptr || value.Kind() == reflect.Slice || value.Kind() == reflect.Map ||
			value.Kind() == reflect.Interface) && value.IsNil() {
			continue
		}
		if !first {
			w.buf.WriteByte(',')
		}
		first = false
		w.writeString(field.Name)
		w.buf.WriteByte(':')
		w.write(value)
	}
	w.buf.WriteByte('}')
}

func (w *jsonWriter) writeResources(entries map[string]string) {
	keys := make([]string, 0, len(entries))
	for key := range entries {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	w.buf.WriteByte('{')
	for i, key := range keys {
		if i > 0 {
			w.buf.WriteByte(',')
		}
		w.writeString(key)
		w.buf.WriteByte(':')
		w.writeString(entries[key])
	}
	w.buf.WriteByte('}')
}

func (w *jsonWriter) writeBytes(data []byte) {
	if w.resources != nil {
		w.buf.WriteString(`{"$res":`)
		w.writeString(w.resources.Add(data))
		w.buf.WriteByte('}')
		return
	}
	w.writeString(base64.StdEncoding.EncodeToString(data))
}

func (w *jsonWriter) writeColor(c PdfColor) {
	if c.IsCmyk() {
		w.buf.WriteString(`{"cyanComponent":` + w.number(float64(c.CyanComponent), 32) +
			`,"magentaComponent":` + w.number(float64(c.MagentaComponent), 32) +
			`,"yellowComponent":` + w.number(float64(c.YellowComponent), 32) +
			`,"blackComponent":` + w.number(float64(c.BlackComponent), 32) + `,"colorModel":"Cmyk"}`)
		return
	}
	w.buf.WriteString(`{"r":` + strconv.Itoa(c.R) + `,"g":` + strconv.Itoa(c.G) + `,"b":` + strconv.Itoa(c.B) + `}`)
}

func (w *jsonWriter) writePageSize(s PdfPageSize) {
	if s.Name != "" {
		w.writeString(s.Name)
		return
	}
	w.buf.WriteString(`{"width":` + strconv.Itoa(s.Width) + `,"height":` + strconv.Itoa(s.Height) + `}`)
}

func (w *jsonWriter) writeFont(font *PdfFont) {
	w.buf.WriteString(`{"baseFont":`)
	w.writeBaseFont(font.BaseFont)
	w.buf.WriteString(`,"size":` + w.number(float64(font.Size), 32))
	var styles []string
	for _, flag := range []PdfFontStyle{PdfFontStyleBold, PdfFontStyleItalic, PdfFontStyleUnderline, PdfFontStyleStrikeout} {
		if font.Style&flag == flag {
			styles = append(styles, fontStyleName(flag))
		}
	}
	if len(styles) > 0 {
		w.buf.WriteString(`,"styles":`)
		w.write(reflect.ValueOf(styles))
	}
	color := font.Color
	if color.IsNone() {
		color = PdfColorBlack
	}
	w.buf.WriteString(`,"color":`)
	w.writeColor(color)
	w.buf.WriteByte('}')
}

func fontStyleName(flag PdfFontStyle) string {
	switch flag {
	case PdfFontStyleBold:
		return "Bold"
	case PdfFontStyleItalic:
		return "Italic"
	case PdfFontStyleUnderline:
		return "Underline"
	case PdfFontStyleStrikeout:
		return "Strikeout"
	}
	return "Normal"
}

func (w *jsonWriter) writeBaseFont(font *PdfBaseFont) {
	w.buf.WriteByte('{')
	first := true
	field := func(name string, write func()) {
		if !first {
			w.buf.WriteByte(',')
		}
		first = false
		w.writeString(name)
		w.buf.WriteByte(':')
		write()
	}
	if font == nil {
		w.buf.WriteByte('}')
		return
	}
	if font.Standard != "" {
		field("standard", func() { w.writeString(font.Standard) })
	}
	if font.Registered != "" {
		field("registered", func() { w.writeString(font.Registered) })
	}
	if font.Cjk != nil {
		field("cjk", func() { w.write(reflect.ValueOf(font.Cjk)) })
	}
	if font.FileBytes != nil {
		field("fileBase64", func() { w.writeBytes(font.FileBytes) })
	}
	if font.CollectionIndex != 0 {
		field("collectionIndex", func() { w.buf.WriteString(strconv.Itoa(font.CollectionIndex)) })
	}
	if !font.Subset {
		field("embed", func() { w.buf.WriteString("false") })
	}
	if font.UnicodeRanges != nil {
		field("ranges", func() { w.write(reflect.ValueOf(font.UnicodeRanges)) })
	}
	w.buf.WriteByte('}')
}

func (w *jsonWriter) writeLocation(location *PdfLinkPageLocation) {
	mode := "Coordinates"
	switch location.Fit {
	case PdfLinkPageFitFitPage:
		mode = "FitPage"
	case PdfLinkPageFitFitWidth:
		mode = "FitWidth"
	case PdfLinkPageFitFitHeight:
		mode = "FitHeight"
	}
	w.buf.WriteString(`{"mode":`)
	w.writeString(mode)
	if location.Left != nil {
		w.buf.WriteString(`,"left":` + w.number(float64(*location.Left), 32))
	}
	if location.Top != nil {
		w.buf.WriteString(`,"top":` + w.number(float64(*location.Top), 32))
	}
	if location.Zoom != nil {
		w.buf.WriteString(`,"zoom":` + w.number(float64(*location.Zoom), 32))
	}
	w.buf.WriteByte('}')
}

func (w *jsonWriter) writePairs(pairs *NameValuePairsCollection) {
	w.buf.WriteByte('[')
	for i, pair := range pairs.items {
		if i > 0 {
			w.buf.WriteByte(',')
		}
		w.writeObject(reflect.ValueOf(pair).Elem(), false)
	}
	w.buf.WriteByte(']')
}

func (w *jsonWriter) writeObject(v reflect.Value, forceAll bool) {
	w.writeObjectAgainst(v, forceAll, reflect.Value{})
}

func (w *jsonWriter) writeObjectAgainst(v reflect.Value, forceAll bool, baseline reflect.Value) {
	defaults := defaultsOf(v.Type())
	if baseline.IsValid() && baseline.Type() == v.Type() {
		defaults = baseline
	}
	if forceAll {
		defaults = reflect.Value{}
	}
	var forced forcedProvider
	if v.CanAddr() && v.Addr().CanInterface() {
		forced, _ = v.Addr().Interface().(forcedProvider)
	}
	typeName, always := wireTypeOf(v.Type())
	w.buf.WriteByte('{')
	first := true
	if typeName != "" {
		w.buf.WriteString(`"$type":`)
		w.writeString(typeName)
		first = false
	}
	w.writeFields(v, defaults, forced, always, &first)
	w.buf.WriteByte('}')
}

func (w *jsonWriter) writeFields(v reflect.Value, defaults reflect.Value, forced forcedProvider, always map[string]bool, first *bool) {
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		item := v.Field(i)
		if field.Anonymous && field.Type.Kind() == reflect.Struct {
			var baseDefaults reflect.Value
			if defaults.IsValid() {
				baseDefaults = defaults.Field(i)
			}
			w.writeFields(item, baseDefaults, forced, always, first)
			continue
		}
		name, options, skip := wireName(field)
		if skip {
			continue
		}
		isForced := forced != nil && forced.isForced(strings.ToUpper(field.Name[:1])+field.Name[1:])
		isAlways := always[name]
		if isAlways && ((item.Kind() == reflect.String && item.Len() == 0) || (item.Kind() == reflect.Slice && item.Len() == 0)) {
			continue
		}
		var def reflect.Value
		if defaults.IsValid() && !isForced && !isAlways {
			def = defaults.Field(i)
		}
		var text string
		var ok bool
		switch {
		case options.fontFiles:
			text, ok = w.fontFilesText(item)
		case options.baseline && defaults.IsValid():
			text, ok = w.baselineText(item, defaults.Field(i))
		default:
			text, ok = w.fieldText(item, def, options.keepEmpty, isForced || isAlways)
		}
		if !ok {
			continue
		}
		if !*first {
			w.buf.WriteByte(',')
		}
		*first = false
		w.writeString(name)
		w.buf.WriteByte(':')
		w.buf.WriteString(text)
	}
}

type wireOptions struct {
	keepEmpty bool
	fontFiles bool
	baseline  bool
}

func wireName(field reflect.StructField) (name string, options wireOptions, skip bool) {
	tag, tagged := field.Tag.Lookup("wire")
	if !tagged {
		if field.PkgPath != "" {
			return "", options, true
		}
		return camelCase(field.Name), options, false
	}
	parts := strings.Split(tag, ",")
	if parts[0] == "-" || parts[0] == "" {
		return "", options, true
	}
	for _, option := range parts[1:] {
		switch option {
		case "keepempty":
			options.keepEmpty = true
		case "fontfiles":
			options.fontFiles = true
		case "baseline":
			options.baseline = true
		}
	}
	return parts[0], options, false
}

func (w *jsonWriter) fontFilesText(item reflect.Value) (string, bool) {
	paths, _ := item.Interface().([]string)
	if len(paths) == 0 {
		return "", false
	}
	var files []wireMap
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			if w.failure != nil && *w.failure == nil {
				*w.failure = err
			}
			return "", false
		}
		files = append(files, wireMap{{"fileName", filepath.Base(path)}, {"data", data}})
	}
	return w.text(reflect.ValueOf(files)), true
}

func (w *jsonWriter) baselineText(item reflect.Value, baseline reflect.Value) (string, bool) {
	if item.Kind() != reflect.Ptr || item.IsNil() {
		return "", false
	}
	var against reflect.Value
	if baseline.IsValid() && baseline.Kind() == reflect.Ptr && !baseline.IsNil() {
		against = baseline.Elem()
	}
	nested := &jsonWriter{resources: w.resources, failure: w.failure}
	nested.writeObjectAgainst(item.Elem(), false, against)
	if nested.buf.Len() <= 2 {
		return "", false
	}
	return nested.buf.String(), true
}

func (w *jsonWriter) writeFlags(value int64, names []flagName) {
	var parts []string
	for _, member := range names {
		if member.value == value {
			parts = []string{member.name}
			break
		}
	}
	if parts == nil {
		for _, member := range names {
			if member.value != 0 && member.value&(member.value-1) == 0 && value&member.value == member.value {
				parts = append(parts, member.name)
			}
		}
	}
	if parts == nil {
		parts = []string{}
	}
	w.write(reflect.ValueOf(parts))
}

func readFlags(node any, names []flagName) int64 {
	var value int64
	add := func(name string) {
		for _, member := range names {
			if member.name == name {
				value |= member.value
			}
		}
	}
	switch item := node.(type) {
	case string:
		add(item)
	case []any:
		for _, entry := range item {
			if name, ok := entry.(string); ok {
				add(name)
			}
		}
	}
	return value
}

func (w *jsonWriter) fieldText(item reflect.Value, def reflect.Value, keepEmpty bool, forced bool) (string, bool) {
	kind := item.Kind()
	isNil := (kind == reflect.Ptr || kind == reflect.Slice || kind == reflect.Map || kind == reflect.Interface ||
		kind == reflect.Func) && item.IsNil()
	if kind == reflect.Interface && !isNil && item.Elem().Kind() == reflect.Ptr && item.Elem().IsNil() {
		isNil = true
	}
	t := item.Type()

	if t == colorType {
		color := item.Interface().(PdfColor)
		if color.IsNone() {
			if def.IsValid() && !def.Interface().(PdfColor).IsNone() {
				return `"none"`, true
			}
			return "", false
		}
		if def.IsValid() && color.Equals(def.Interface().(PdfColor)) {
			return "", false
		}
		return w.text(item), true
	}
	if isNil || kind == reflect.Func {
		return "", false
	}
	if t == pageSizeType {
		size := item.Interface().(PdfPageSize)
		if def.IsValid() && size.Equals(def.Interface().(PdfPageSize)) {
			return "", false
		}
		if size.Width == 0 && size.Height == 0 && size.Name == "" {
			return "", false
		}
		return w.text(item), true
	}
	if t == bytesType {
		if item.Len() == 0 {
			return "", false
		}
		return w.text(item), true
	}
	switch kind {
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64, reflect.String:
		if def.IsValid() && scalarEqual(item, def) {
			return "", false
		}
		return w.text(item), true
	case reflect.Slice, reflect.Array:
		if item.Len() == 0 && !keepEmpty {
			return "", false
		}
		return w.text(item), true
	}
	if item.CanInterface() {
		switch value := item.Interface().(type) {
		case *NameValuePairsCollection:
			if value.Count() == 0 {
				return "", false
			}
			return w.text(item), true
		case emptyWire:
			if value.isEmptyWire() {
				return "", false
			}
			return w.text(item), true
		case *PdfFont, *PdfBaseFont, *PdfLinkPageLocation, *time.Time, wireWriter:
			return w.text(item), true
		}
	}
	target := item
	if kind == reflect.Ptr {
		target = item.Elem()
	}
	if target.Kind() == reflect.Struct {
		nested := &jsonWriter{resources: w.resources, failure: w.failure}
		nested.writeObject(target, forced)
		if nested.buf.Len() <= 2 {
			return "", false
		}
		return nested.buf.String(), true
	}
	return w.text(item), true
}

func (w *jsonWriter) text(v reflect.Value) string {
	nested := &jsonWriter{resources: w.resources, failure: w.failure}
	nested.write(v)
	return nested.buf.String()
}

func scalarEqual(a, b reflect.Value) bool {
	switch a.Kind() {
	case reflect.Bool:
		return a.Bool() == b.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return a.Int() == b.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return a.Uint() == b.Uint()
	case reflect.Float32, reflect.Float64:
		return a.Float() == b.Float()
	case reflect.String:
		return a.String() == b.String()
	}
	return false
}

func formatFloat(f float64, bits int) string {
	if f == float64(int64(f)) && f > -1e15 && f < 1e15 {
		return strconv.FormatInt(int64(f), 10)
	}
	return strconv.FormatFloat(f, 'f', -1, bits)
}

func (w *jsonWriter) writeString(s string) {
	w.buf.WriteByte('"')
	for _, c := range s {
		switch c {
		case '"':
			w.buf.WriteString(`\"`)
		case '\\':
			w.buf.WriteString(`\\`)
		case '\n':
			w.buf.WriteString(`\n`)
		case '\r':
			w.buf.WriteString(`\r`)
		case '\t':
			w.buf.WriteString(`\t`)
		default:
			if c < ' ' {
				w.buf.WriteString(`\u`)
				w.buf.WriteString(strconv.FormatInt(int64(c)+0x10000, 16)[1:])
			} else {
				w.buf.WriteRune(c)
			}
		}
	}
	w.buf.WriteByte('"')
}

func camelCase(name string) string {
	if name == "" {
		return name
	}
	return strings.ToLower(name[:1]) + name[1:]
}

func parseJSON(data []byte) (any, error) {
	var tree any
	if err := json.Unmarshal(data, &tree); err != nil {
		return nil, err
	}
	return tree, nil
}

func jsonNode(tree any, key string) any {
	if object, ok := tree.(map[string]any); ok {
		return object[key]
	}
	return nil
}

func jsonItems(tree any) []any {
	if list, ok := tree.([]any); ok {
		return list
	}
	return nil
}

func jsonText(tree any, key string, fallback string) string {
	switch value := jsonNode(tree, key).(type) {
	case nil:
		return fallback
	case string:
		return value
	case float64:
		return formatFloat(value, 64)
	case bool:
		return strconv.FormatBool(value)
	}
	return fallback
}

func jsonInt(tree any, key string, fallback int) int {
	switch value := jsonNode(tree, key).(type) {
	case float64:
		return int(value)
	case string:
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return fallback
}

func jsonFloat(tree any, key string, fallback float64) float64 {
	switch value := jsonNode(tree, key).(type) {
	case float64:
		return value
	case string:
		if parsed, err := strconv.ParseFloat(value, 64); err == nil {
			return parsed
		}
	}
	return fallback
}

func jsonBool(tree any, key string, fallback bool) bool {
	switch value := jsonNode(tree, key).(type) {
	case bool:
		return value
	case string:
		if parsed, err := strconv.ParseBool(value); err == nil {
			return parsed
		}
	}
	return fallback
}

func jsonBytes(tree any, key string) []byte {
	text, ok := jsonNode(tree, key).(string)
	if !ok {
		return nil
	}
	data, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		return nil
	}
	return data
}
