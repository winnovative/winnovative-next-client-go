package winnovativenext

import (
	"errors"
	"reflect"
)

// PdfFieldAction is an action run by the PDF viewer when the document is opened or on an event of
// a form field: one of PdfGoToPageAction, PdfGoToNamedDestinationAction, PdfJavaScriptAction,
// PdfNamedAction, PdfOpenUrlAction, PdfSubmitFormAction, PdfResetFormAction, PdfHideFieldsAction
// and PdfImportDataAction. Create one with the PdfFieldAction... factories or with the constructor
// of a concrete action; actions are chained with their Next field.
type PdfFieldAction interface {
	actionNext() *PdfFieldAction
}

// PdfFieldActionGoToNamedDestination creates an action that opens a named destination of the document.
func PdfFieldActionGoToNamedDestination(destinationName string) (*PdfGoToNamedDestinationAction, error) {
	if destinationName == "" {
		return nil, errors.New("the destination name cannot be empty")
	}
	return NewPdfGoToNamedDestinationAction(destinationName), nil
}

// PdfFieldActionGoToPage creates an action that opens a page of the document; a nil location
// shows the whole page.
func PdfFieldActionGoToPage(pageNumber int, location *PdfLinkPageLocation) (*PdfGoToPageAction, error) {
	if pageNumber < 1 {
		return nil, errors.New("the page number must be 1 or greater")
	}
	return NewPdfGoToPageAction(pageNumber, location), nil
}

// PdfFieldActionHideFields creates an action that hides form fields.
func PdfFieldActionHideFields(fieldNames []string) (*PdfHideFieldsAction, error) {
	if len(fieldNames) == 0 {
		return nil, errors.New("at least one field name is required")
	}
	return NewPdfHideFieldsAction(fieldNames, true), nil
}

// PdfFieldActionShowFields creates an action that shows form fields.
func PdfFieldActionShowFields(fieldNames []string) (*PdfHideFieldsAction, error) {
	if len(fieldNames) == 0 {
		return nil, errors.New("at least one field name is required")
	}
	return NewPdfHideFieldsAction(fieldNames, false), nil
}

// PdfFieldActionImportData creates an action that imports form data from an FDF or XFDF file; the
// path or URL is stored in the document for the viewer.
func PdfFieldActionImportData(filePath string) (*PdfImportDataAction, error) {
	if filePath == "" {
		return nil, errors.New("the file path cannot be empty")
	}
	return NewPdfImportDataAction(filePath), nil
}

// PdfFieldActionJavaScript creates an action that runs JavaScript code.
func PdfFieldActionJavaScript(code string) (*PdfJavaScriptAction, error) {
	if code == "" {
		return nil, errors.New("the JavaScript code cannot be empty")
	}
	return NewPdfJavaScriptAction(code), nil
}

// PdfFieldActionNamed creates an action that runs a predefined viewer command.
func PdfFieldActionNamed(actionType PdfNamedActionType) *PdfNamedAction {
	return NewPdfNamedAction(actionType)
}

// PdfFieldActionOpenUrl creates an action that opens a URL.
func PdfFieldActionOpenUrl(url string) (*PdfOpenUrlAction, error) {
	if url == "" {
		return nil, errors.New("the URL cannot be empty")
	}
	return NewPdfOpenUrlAction(url), nil
}

// PdfFieldActionResetForm creates an action that resets form fields to their default values; no
// field names means every field.
func PdfFieldActionResetForm(fieldNames []string) *PdfResetFormAction {
	return NewPdfResetFormAction(fieldNames...)
}

// PdfFieldActionSubmitForm creates an action that submits the form data to a URL in the given format.
func PdfFieldActionSubmitForm(url string, format PdfSubmitFormat) (*PdfSubmitFormAction, error) {
	if url == "" {
		return nil, errors.New("the submit URL cannot be empty")
	}
	action := NewPdfSubmitFormAction(url)
	action.Format = format
	return action, nil
}

func readFieldAction(node any) PdfFieldAction {
	if _, ok := node.(map[string]any); !ok {
		return nil
	}
	names := func(key string) []string {
		var list []string
		for _, item := range jsonItems(jsonNode(node, key)) {
			if name, ok := item.(string); ok {
				list = append(list, name)
			}
		}
		return list
	}
	var action PdfFieldAction
	switch jsonText(node, "$type", "") {
	case "PdfGoToPageAction":
		action = NewPdfGoToPageAction(jsonInt(node, "pageNumber", 0), readLocation(jsonNode(node, "location")))
	case "PdfGoToNamedDestinationAction":
		action = NewPdfGoToNamedDestinationAction(jsonText(node, "destinationName", ""))
	case "PdfJavaScriptAction":
		action = NewPdfJavaScriptAction(jsonText(node, "code", ""))
	case "PdfNamedAction":
		actionType := PdfNamedActionType(jsonText(node, "actionType", string(PdfNamedActionTypeFirstPage)))
		action = NewPdfNamedAction(actionType)
	case "PdfOpenUrlAction":
		action = NewPdfOpenUrlAction(jsonText(node, "url", ""))
	case "PdfImportDataAction":
		action = NewPdfImportDataAction(jsonText(node, "filePath", ""))
	case "PdfHideFieldsAction":
		action = NewPdfHideFieldsAction(names("fieldNames"), jsonBool(node, "hide", true))
	case "PdfResetFormAction":
		reset := NewPdfResetFormAction(names("fieldNames")...)
		reset.ExcludeFields = jsonBool(node, "excludeFields", false)
		action = reset
	case "PdfSubmitFormAction":
		submit := NewPdfSubmitFormAction(jsonText(node, "url", ""))
		submit.UseHttpGet = jsonBool(node, "useHttpGet", false)
		submit.ExcludeFields = jsonBool(node, "excludeFields", false)
		submit.IncludeEmptyFields = jsonBool(node, "includeEmptyFields", true)
		submit.IncludeAnnotations = jsonBool(node, "includeAnnotations", false)
		submit.CanonicalDateFormat = jsonBool(node, "canonicalDateFormat", false)
		submit.FieldNames = names("fieldNames")
		if value := jsonText(node, "format", ""); value != "" {
			submit.Format = PdfSubmitFormat(value)
		}
		if value := jsonText(node, "behavior", ""); value != "" {
			submit.Behavior = PdfSubmitBehavior(value)
		}
		action = submit
	default:
		return nil
	}
	*action.actionNext() = readFieldAction(jsonNode(node, "next"))
	return action
}

func isNilAction(action PdfFieldAction) bool {
	if action == nil {
		return true
	}
	value := reflect.ValueOf(action)
	return value.Kind() == reflect.Ptr && value.IsNil()
}

// PdfFormFieldElement is an interactive form field added to a document or to an edited PDF: one of
// PdfTextField, PdfCheckBoxField, PdfComboBoxField, PdfListBoxField, PdfPushButtonField and
// PdfRadioGroupField.
type PdfFormFieldElement interface {
	formField() *PdfFormField
}

func (f *PdfFormField) formField() *PdfFormField { return f }

// PdfChoiceOption is an option of a combo box or list box field: the text shown and the value exported.
type PdfChoiceOption struct {
	// Text is the text shown in the field.
	Text string
	// ExportValue is the value exported when the option is selected.
	ExportValue string
}

// NewPdfChoiceOption creates an option whose exported value is its text.
func NewPdfChoiceOption(text string) *PdfChoiceOption {
	return &PdfChoiceOption{Text: text, ExportValue: text}
}

// NewPdfChoiceOptionWithValue creates an option with a text and an exported value; an empty
// exported value is the text.
func NewPdfChoiceOptionWithValue(text, exportValue string) *PdfChoiceOption {
	if exportValue == "" {
		exportValue = text
	}
	return &PdfChoiceOption{Text: text, ExportValue: exportValue}
}

func (o *PdfChoiceOption) writeWire(w *jsonWriter) {
	w.buf.WriteString(`{"text":`)
	w.writeString(o.Text)
	if o.ExportValue != "" && o.ExportValue != o.Text {
		w.buf.WriteString(`,"exportValue":`)
		w.writeString(o.ExportValue)
	}
	w.buf.WriteByte('}')
}

func readChoiceOption(node any) *PdfChoiceOption {
	return NewPdfChoiceOptionWithValue(jsonText(node, "text", ""), jsonText(node, "exportValue", ""))
}

// AddOption adds an option whose exported value is its text and returns it.
func (f *PdfChoiceFormField) AddOption(text string) *PdfChoiceOption {
	option := NewPdfChoiceOption(text)
	f.Options = append(f.Options, option)
	return option
}

// AddOptionWithValue adds an option with a text and an exported value and returns it.
func (f *PdfChoiceFormField) AddOptionWithValue(text, exportValue string) *PdfChoiceOption {
	option := NewPdfChoiceOptionWithValue(text, exportValue)
	f.Options = append(f.Options, option)
	return option
}

// AddButton adds a button to the group and returns it: the value the group takes when the button
// is selected, the 1-based number of the page it is placed on, its position and its size.
func (f *PdfRadioGroupField) AddButton(exportValue string, pageNumber int, x, y, width, height float32) (*PdfRadioButton, error) {
	if exportValue == "" {
		return nil, errors.New("the export value cannot be empty")
	}
	button := newPdfRadioButton()
	button.ExportValue, button.PageNumber = exportValue, pageNumber
	button.X, button.Y, button.Width, button.Height = x, y, width, height
	f.Buttons = append(f.Buttons, button)
	return button, nil
}

// AddButtonIn adds a button to the group in the given rectangle and returns it.
func (f *PdfRadioGroupField) AddButtonIn(exportValue string, pageNumber int, bounds PdfRectangleF) (*PdfRadioButton, error) {
	return f.AddButton(exportValue, pageNumber, bounds.X, bounds.Y, bounds.Width, bounds.Height)
}

// SetIcon sets the image shown on the button, from image data (JPEG, PNG or WebP).
func (f *PdfPushButtonField) SetIcon(imageData []byte) error {
	if len(imageData) == 0 {
		return errors.New("the image data cannot be empty")
	}
	f.Icon = imageData
	return nil
}

// SetIconFromFile sets the image shown on the button, from an image file (JPEG, PNG or WebP).
func (f *PdfPushButtonField) SetIconFromFile(imagePath string) error {
	data, err := readFile(imagePath)
	if err != nil {
		return err
	}
	return f.SetIcon(data)
}
