package winnovativenext

import (
	"context"
	"encoding/base64"
	"errors"
	"reflect"
	"strings"
)

type methodArgs []wireField

func (a methodArgs) writeWire(w *jsonWriter) {
	w.buf.WriteByte('{')
	for i, field := range a {
		if i > 0 {
			w.buf.WriteByte(',')
		}
		w.writeString(field.Name)
		w.buf.WriteByte(':')
		w.write(reflect.ValueOf(field.Value))
	}
	w.buf.WriteByte('}')
}

// PdfForm is the interactive form of a PDF document opened in a PdfEditor: its fields are read,
// filled, changed, renamed, removed and flattened. Changes are applied when the editor saves the
// document; reading a field returns its state after the changes made so far.
type PdfForm struct {
	editor              *PdfEditor
	generateAppearances bool
	state               any
	stateVersion        int
}

func (f *PdfForm) queue(op string, element any) {
	f.editor.queue(op, element, nil)
}

// GenerateAppearances reports whether the appearance of the fields whose values are set is
// generated, so that every viewer shows the new values. The default value is true.
func (f *PdfForm) GenerateAppearances() bool {
	return f.generateAppearances
}

// SetGenerateAppearances sets whether the appearance of the fields whose values are set is generated.
func (f *PdfForm) SetGenerateAppearances(value bool) {
	if value == f.generateAppearances {
		return
	}
	f.generateAppearances = value
	f.queue("form.generateAppearances", methodArgs{{"value", value}})
}

// FieldNames returns the names of the fields of the form.
func (f *PdfForm) FieldNames() ([]string, error) {
	state, err := f.read()
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, item := range jsonItems(jsonNode(state, "fieldNames")) {
		if name, ok := item.(string); ok {
			names = append(names, name)
		}
	}
	return names, nil
}

// Fields returns the fields of the form with their type, value, options, flags and widgets.
func (f *PdfForm) Fields() ([]*PdfFormFieldInfo, error) {
	state, err := f.read()
	if err != nil {
		return nil, err
	}
	fields := []*PdfFormFieldInfo{}
	for _, item := range jsonItems(jsonNode(state, "fields")) {
		fields = append(fields, readFormField(item))
	}
	return fields, nil
}

// GetField returns a field of the form by name, or nil when the form has no field with the name.
func (f *PdfForm) GetField(fieldName string) (*PdfFormFieldInfo, error) {
	state, err := f.read()
	if err != nil {
		return nil, err
	}
	for _, item := range jsonItems(jsonNode(state, "fields")) {
		if jsonText(item, "name", "") == fieldName {
			return readFormField(item), nil
		}
	}
	return nil, nil
}

// GetValue returns the value of a field, or an empty string when the form has no field with the name.
func (f *PdfForm) GetValue(fieldName string) (string, error) {
	field, err := f.GetField(fieldName)
	if err != nil || field == nil {
		return "", err
	}
	return field.Value, nil
}

// GetValues returns the values of a field: the selected values of a list box, or the value of any
// other field; nil when the form has no field with the name.
func (f *PdfForm) GetValues(fieldName string) ([]string, error) {
	field, err := f.GetField(fieldName)
	if err != nil || field == nil {
		return nil, err
	}
	return field.Values, nil
}

// ContainsField reports whether the form has a field with the given name.
func (f *PdfForm) ContainsField(fieldName string) (bool, error) {
	names, err := f.FieldNames()
	if err != nil {
		return false, err
	}
	for _, name := range names {
		if name == fieldName {
			return true, nil
		}
	}
	return false, nil
}

// RemoveField removes a field and its widgets from the form and reports whether the field existed.
func (f *PdfForm) RemoveField(fieldName string) (bool, error) {
	exists, err := f.ContainsField(fieldName)
	if err != nil {
		return false, err
	}
	f.queue("form.removeField", methodArgs{{"fieldName", fieldName}})
	return exists, nil
}

// RenameField renames a field and reports whether the field existed.
func (f *PdfForm) RenameField(fieldName, newName string) (bool, error) {
	exists, err := f.ContainsField(fieldName)
	if err != nil {
		return false, err
	}
	f.queue("form.renameField", methodArgs{{"fieldName", fieldName}, {"newName", newName}})
	return exists, nil
}

// SetValue sets the value of a field.
func (f *PdfForm) SetValue(fieldName, value string) {
	f.queue("form.setValue", methodArgs{{"fieldName", fieldName}, {"value", value}})
}

// SetValues sets the selected values of a list box field.
func (f *PdfForm) SetValues(fieldName string, values []string) {
	if values == nil {
		values = []string{}
	}
	f.queue("form.setValues", methodArgs{{"fieldName", fieldName}, {"values", values}})
}

// SetChecked checks or clears a check box field.
func (f *PdfForm) SetChecked(fieldName string, isChecked bool) {
	f.queue("form.setChecked", methodArgs{{"fieldName", fieldName}, {"isChecked", isChecked}})
}

// SetOptions replaces the options of a combo box or list box field.
func (f *PdfForm) SetOptions(fieldName string, options []*PdfChoiceOption) {
	if options == nil {
		options = []*PdfChoiceOption{}
	}
	f.queue("form.setOptions", methodArgs{{"fieldName", fieldName}, {"options", options}})
}

// SetReadOnly makes a field read-only or editable.
func (f *PdfForm) SetReadOnly(fieldName string, readOnly bool) {
	f.queue("form.setReadOnly", methodArgs{{"fieldName", fieldName}, {"readOnly", readOnly}})
}

// SetRequired makes a field required or optional.
func (f *PdfForm) SetRequired(fieldName string, required bool) {
	f.queue("form.setRequired", methodArgs{{"fieldName", fieldName}, {"required", required}})
}

// SetVisibility sets the visibility of the widgets of a field.
func (f *PdfForm) SetVisibility(fieldName string, visibility PdfFormFieldVisibility) {
	f.queue("form.setVisibility", methodArgs{{"fieldName", fieldName}, {"visibility", visibility}})
}

func colorArg(color PdfColor) any {
	if color.IsNone() {
		return "none"
	}
	return color
}

// SetBackgroundColor sets the background color of the widgets of a field; PdfColorNone removes
// the background.
func (f *PdfForm) SetBackgroundColor(fieldName string, color PdfColor) {
	f.queue("form.setBackgroundColor", methodArgs{{"fieldName", fieldName}, {"color", colorArg(color)}})
}

// SetBorderColor sets the border color of the widgets of a field; PdfColorNone removes the border.
func (f *PdfForm) SetBorderColor(fieldName string, color PdfColor) {
	f.queue("form.setBorderColor", methodArgs{{"fieldName", fieldName}, {"color", colorArg(color)}})
}

// SetTextColor sets the text color of a field.
func (f *PdfForm) SetTextColor(fieldName string, color PdfColor) {
	f.queue("form.setTextColor", methodArgs{{"fieldName", fieldName}, {"color", colorArg(color)}})
}

// SetFont sets the font of a field.
func (f *PdfForm) SetFont(fieldName string, font *PdfFont) error {
	if font == nil {
		err := errors.New("a font is required")
		f.editor.fail(err)
		return err
	}
	f.queue("form.setFont", methodArgs{{"fieldName", fieldName}, {"font", font}})
	return nil
}

// SetFontSize sets the font size of a field in points; 0 sizes the text automatically.
func (f *PdfForm) SetFontSize(fieldName string, fontSize float32) {
	f.queue("form.setFontSize", methodArgs{{"fieldName", fieldName}, {"fontSize", fontSize}})
}

// FlattenField replaces a field with its appearance; the field is no longer interactive.
func (f *PdfForm) FlattenField(fieldName string) {
	f.queue("form.flattenField", methodArgs{{"fieldName", fieldName}})
}

// FlattenAllFields replaces every field with its appearance.
func (f *PdfForm) FlattenAllFields() {
	f.queue("form.flattenAllFields", nil)
}

// ImportData fills the form with the data of an FDF or XFDF document.
func (f *PdfForm) ImportData(data []byte) error {
	if len(data) == 0 {
		err := errors.New("the form data cannot be empty")
		f.editor.fail(err)
		return err
	}
	f.queue("form.importData", methodArgs{{"data", data}})
	return nil
}

// ImportDataFromFile fills the form with the data of an FDF or XFDF file.
func (f *PdfForm) ImportDataFromFile(filePath string) error {
	data, err := readFile(filePath)
	if err != nil {
		return err
	}
	return f.ImportData(data)
}

// AddSubstitutionFont adds a font used for the characters the fonts of the fields do not have.
func (f *PdfForm) AddSubstitutionFont(baseFont *PdfBaseFont) error {
	if baseFont == nil {
		err := errors.New("a font is required")
		f.editor.fail(err)
		return err
	}
	f.queue("form.addSubstitutionFont", baseFont)
	return nil
}

// ExportFdf exports the form data as an FDF document, with the changes made so far.
func (f *PdfForm) ExportFdf() ([]byte, error) {
	return f.ExportFdfContext(context.Background())
}

// ExportFdfContext is ExportFdf with a context.
func (f *PdfForm) ExportFdfContext(ctx context.Context) ([]byte, error) {
	tree, err := f.post(ctx, true)
	if err != nil {
		return nil, err
	}
	text := jsonText(tree, "fdf", "")
	if text == "" {
		return []byte{}, nil
	}
	return base64.StdEncoding.DecodeString(text)
}

func (f *PdfForm) read() (any, error) {
	if f.stateVersion != f.editor.version {
		state, err := f.post(context.Background(), false)
		if err != nil {
			return nil, err
		}
		f.state, f.stateVersion = state, f.editor.version
	}
	return f.state, nil
}

func (f *PdfForm) post(ctx context.Context, exportFdf bool) (any, error) {
	if f.editor.failure != nil {
		return nil, f.editor.failure
	}
	resources := newResourceBag()
	var commands []wireMap
	for index, command := range f.editor.commands {
		if command.op == "addFormField" || pageOps[command.op] || strings.HasPrefix(command.op, "form.") {
			commands = append(commands, commandEntry(index, command, false))
		}
	}
	body := wireMap{{"source", f.editor.source}}
	if f.editor.password != "" {
		body = append(body, wireField{"sourcePassword", f.editor.password})
	}
	if len(commands) > 0 {
		body = append(body, wireField{"commands", commands})
	}
	if exportFdf {
		body = append(body, wireField{"exportFdf", true})
	}
	body = append(body, wireField{"resources", resources.Entries()})
	return f.editor.connection().postJSON(ctx, "pdf/form", body, resources)
}

func readFormField(node any) *PdfFormFieldInfo {
	texts := func(key string) []string {
		list := []string{}
		for _, item := range jsonItems(jsonNode(node, key)) {
			if text, ok := item.(string); ok {
				list = append(list, text)
			}
		}
		return list
	}
	info := NewPdfFormFieldInfo()
	info.Name = jsonText(node, "name", "")
	info.Value = jsonText(node, "value", "")
	info.Values = texts("values")
	info.ExportValues = texts("exportValues")
	info.ReadOnly = jsonBool(node, "readOnly", false)
	info.Required = jsonBool(node, "required", false)
	info.Exportable = jsonBool(node, "exportable", false)
	info.Multiline = jsonBool(node, "multiline", false)
	info.Password = jsonBool(node, "password", false)
	info.MultiSelect = jsonBool(node, "multiSelect", false)
	info.Editable = jsonBool(node, "editable", false)
	info.Description = jsonText(node, "description", "")
	info.MappingName = jsonText(node, "mappingName", "")
	info.MaxLength = jsonInt(node, "maxLength", 0)
	if value := jsonText(node, "type", ""); value != "" {
		info.Type = PdfFormFieldType(value)
	}
	info.Options = []*PdfChoiceOption{}
	for _, item := range jsonItems(jsonNode(node, "options")) {
		info.Options = append(info.Options, readChoiceOption(item))
	}
	info.Widgets = []*PdfFormFieldWidgetInfo{}
	for _, item := range jsonItems(jsonNode(node, "widgets")) {
		widget := NewPdfFormFieldWidgetInfo()
		widget.PageNumber = jsonInt(item, "pageNumber", 0)
		widget.Bounds = readRectValue(jsonNode(item, "bounds"))
		widget.ExportValue = jsonText(item, "exportValue", "")
		info.Widgets = append(info.Widgets, widget)
	}
	return info
}
