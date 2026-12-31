// Package inky transforms email templates into email-safe HTML.
//
// Powered by the Rust inky-core engine via cgo FFI.
package inky

/*
#cgo LDFLAGS: -linky
#cgo darwin LDFLAGS: -L/usr/local/lib
#cgo linux LDFLAGS: -L/usr/local/lib

#include <stdlib.h>

extern char* inky_transform(const char* input);
extern char* inky_transform_with_columns(const char* input, unsigned int columns);
extern char* inky_transform_inline(const char* input);
extern char* inky_transform_with_data(const char* input, const char* data_json);
extern char* inky_transform_hybrid(const char* input);
extern char* inky_migrate(const char* input);
extern char* inky_migrate_with_details(const char* input);
extern char* inky_validate(const char* input);
extern char* inky_validate_with_options(const char* input, const char* options_json);
extern char* inky_components();
extern char* inky_rules();
extern char* inky_variables();
extern char* inky_to_plain_text(const char* input);
extern char* inky_build(const char* input, const char* base_path, const char* options_json);
extern char* inky_version();
extern char* inky_last_error();
extern void inky_free(char* ptr);
*/
import "C"
import (
	"encoding/json"
	"errors"
	"runtime"
	"unsafe"
)

// lastError is the reason the library gives for the call that just returned
// no result. The library keeps the reason for each OS thread, so the caller
// must hold runtime.LockOSThread from before its call until this returns.
func lastError() error {
	cReason := C.inky_last_error()
	if cReason == nil {
		return errors.New("inky: the native call gave no result")
	}
	defer C.inky_free(cReason)
	return errors.New(C.GoString(cReason))
}

// Transform converts Inky HTML into email-safe table markup.
func Transform(html string) string {
	cInput := C.CString(html)
	defer C.free(unsafe.Pointer(cInput))

	cResult := C.inky_transform(cInput)
	defer C.inky_free(cResult)

	return C.GoString(cResult)
}

// TransformWithColumns converts Inky HTML using a custom column count.
func TransformWithColumns(html string, columns uint32) string {
	cInput := C.CString(html)
	defer C.free(unsafe.Pointer(cInput))

	cResult := C.inky_transform_with_columns(cInput, C.uint(columns))
	defer C.inky_free(cResult)

	return C.GoString(cResult)
}

// TransformInline converts Inky HTML and inlines CSS from <style> blocks.
func TransformInline(html string) string {
	cInput := C.CString(html)
	defer C.free(unsafe.Pointer(cInput))

	cResult := C.inky_transform_inline(cInput)
	defer C.inky_free(cResult)

	return C.GoString(cResult)
}

// TransformWithData merges JSON data into the template before converting
// Inky HTML into email-safe table markup.
//
// It returns an error, and no HTML, when dataJSON is not valid JSON or the
// template cannot be parsed or rendered. The error says why. An email with
// its blanks not filled in is never returned as the result.
func TransformWithData(html, dataJSON string) (string, error) {
	cInput := C.CString(html)
	defer C.free(unsafe.Pointer(cInput))
	cData := C.CString(dataJSON)
	defer C.free(unsafe.Pointer(cData))

	// The reason of a failure is kept for the OS thread of the call. Stay
	// on that thread until the reason has been read.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	cResult := C.inky_transform_with_data(cInput, cData)
	if cResult == nil {
		return "", lastError()
	}
	defer C.inky_free(cResult)

	return C.GoString(cResult), nil
}

// TransformHybrid converts Inky HTML using hybrid output mode (div + MSO
// ghost tables).
func TransformHybrid(html string) string {
	cInput := C.CString(html)
	defer C.free(unsafe.Pointer(cInput))

	cResult := C.inky_transform_hybrid(cInput)
	defer C.inky_free(cResult)

	return C.GoString(cResult)
}

// ToPlainText converts HTML to plain text for multipart email.
func ToPlainText(html string) string {
	cInput := C.CString(html)
	defer C.free(unsafe.Pointer(cInput))

	cResult := C.inky_to_plain_text(cInput)
	defer C.inky_free(cResult)

	return C.GoString(cResult)
}

// Migrate converts v1 Inky syntax to v2.
func Migrate(html string) string {
	cInput := C.CString(html)
	defer C.free(unsafe.Pointer(cInput))

	cResult := C.inky_migrate(cInput)
	defer C.inky_free(cResult)

	return C.GoString(cResult)
}

// MigrationResult contains the migrated HTML and a list of changes made.
// Notes are things to check by hand, such as a plain <blockquote> that v2
// now treats as a component.
type MigrationResult struct {
	HTML    string   `json:"html"`
	Changes []string `json:"changes"`
	Notes   []string `json:"notes"`
}

// MigrateWithDetails converts v1 syntax and returns detailed results.
func MigrateWithDetails(html string) (*MigrationResult, error) {
	cInput := C.CString(html)
	defer C.free(unsafe.Pointer(cInput))

	cResult := C.inky_migrate_with_details(cInput)
	defer C.inky_free(cResult)

	var result MigrationResult
	if err := json.Unmarshal([]byte(C.GoString(cResult)), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Diagnostic represents a single validation finding. Line and Column are
// counted from 1 and say where the element starts in the template; they are
// 0 for a finding about the whole email. Element is the opening tag as
// written, and Fix says how to correct the finding. Both can be empty.
type Diagnostic struct {
	Severity string `json:"severity"`
	Rule     string `json:"rule"`
	Message  string `json:"message"`
	Line     int    `json:"line,omitempty"`
	Column   int    `json:"column,omitempty"`
	Element  string `json:"element,omitempty"`
	Fix      string `json:"fix,omitempty"`
}

// Validate checks an Inky template and returns diagnostics.
func Validate(html string) ([]Diagnostic, error) {
	cInput := C.CString(html)
	defer C.free(unsafe.Pointer(cInput))

	cResult := C.inky_validate(cInput)
	if cResult == nil {
		return nil, errors.New("inky native call failed (null result)")
	}
	defer C.inky_free(cResult)

	var diags []Diagnostic
	if err := json.Unmarshal([]byte(C.GoString(cResult)), &diags); err != nil {
		return nil, err
	}
	return diags, nil
}

// ValidateOptions controls ValidateWithOptions.
type ValidateOptions struct {
	// Disable lists rule ids to turn off. See Rules for the ids.
	Disable []string `json:"disable,omitempty"`
	// Fragment says the template is a part of an email: the rules for a
	// whole email (a container, a preheader, an unsubscribe link) are skipped.
	Fragment bool `json:"fragment,omitempty"`
	// Columns is the number of grid columns. 0 means 12.
	Columns uint32 `json:"columns,omitempty"`
}

// ValidateWithOptions checks an Inky template with rules turned off, as a
// part of an email, or for another grid. A nil options value is the same
// as Validate. An option that is not valid, such as an unknown rule id, is
// an error: a misspelled id must not leave a rule on.
func ValidateWithOptions(html string, options *ValidateOptions) ([]Diagnostic, error) {
	optsJSON := []byte("{}")
	if options != nil {
		var err error
		if optsJSON, err = json.Marshal(options); err != nil {
			return nil, err
		}
	}

	cInput := C.CString(html)
	defer C.free(unsafe.Pointer(cInput))
	cOpts := C.CString(string(optsJSON))
	defer C.free(unsafe.Pointer(cOpts))

	cResult := C.inky_validate_with_options(cInput, cOpts)
	if cResult == nil {
		return nil, errors.New("inky native call failed (null result)")
	}
	defer C.inky_free(cResult)

	var env struct {
		OK          bool         `json:"ok"`
		Error       string       `json:"error"`
		Diagnostics []Diagnostic `json:"diagnostics"`
	}
	if err := json.Unmarshal([]byte(C.GoString(cResult)), &env); err != nil {
		return nil, err
	}
	if !env.OK {
		return nil, errors.New(env.Error)
	}
	return env.Diagnostics, nil
}

// ComponentAttribute is one attribute a component reads.
//
// Default is the value used when the attribute is left out, or "" when
// there is none. Values has the words the attribute takes when it takes one
// of a few, such as "xs", "sm", "md" and "lg"; it is empty for an attribute
// that takes any text. Value is "color" for an attribute that takes a CSS
// color, and "" otherwise. The library has Default and Value from
// 2.0.0-beta.13 and Values from 2.0.0-beta.15.
type ComponentAttribute struct {
	Name        string   `json:"name"`
	Default     string   `json:"default"`
	Description string   `json:"description"`
	Value       string   `json:"value"`
	Values      []string `json:"values"`
}

// ComponentInfo describes one Inky component. Since is "v1" or "v2".
// HTMLElement is true when the tag is also a standard HTML element, such as
// <button> or <blockquote>: wrap it in <raw> to keep it as plain HTML.
type ComponentInfo struct {
	Tag         string               `json:"tag"`
	Summary     string               `json:"summary"`
	Since       string               `json:"since"`
	Aliases     []string             `json:"aliases"`
	HTMLElement bool                 `json:"html_element"`
	Attributes  []ComponentAttribute `json:"attributes"`
	Example     string               `json:"example"`
}

// Components returns every Inky component with its attributes and an example.
func Components() ([]ComponentInfo, error) {
	cResult := C.inky_components()
	if cResult == nil {
		return nil, errors.New("inky native call failed (null result)")
	}
	defer C.inky_free(cResult)

	var list []ComponentInfo
	if err := json.Unmarshal([]byte(C.GoString(cResult)), &list); err != nil {
		return nil, err
	}
	return list, nil
}

// RuleInfo describes one validation rule. Stage is "source" or "output".
// WholeEmail is true for a rule that is skipped for a fragment.
type RuleInfo struct {
	ID         string `json:"id"`
	Severity   string `json:"severity"`
	Stage      string `json:"stage"`
	Summary    string `json:"summary"`
	Fix        string `json:"fix"`
	WholeEmail bool   `json:"whole_email"`
}

// VariableInfo is one variable of the stylesheet. Default is a value, or an
// expression that names other variables. Group is the part of the
// stylesheet, such as "Global", "Button" or "Dark mode".
type VariableInfo struct {
	Name        string `json:"name"`
	Default     string `json:"default"`
	Group       string `json:"group"`
	Description string `json:"description"`
}

// Variables returns the variables of the stylesheet that
// BuildOptions.Variables can set, in the order of the stylesheet.
func Variables() ([]VariableInfo, error) {
	cResult := C.inky_variables()
	if cResult == nil {
		return nil, errors.New("inky native call failed (null result)")
	}
	defer C.inky_free(cResult)

	var list []VariableInfo
	if err := json.Unmarshal([]byte(C.GoString(cResult)), &list); err != nil {
		return nil, err
	}
	return list, nil
}

// Rules returns every validation rule with its summary and its fix.
func Rules() ([]RuleInfo, error) {
	cResult := C.inky_rules()
	if cResult == nil {
		return nil, errors.New("inky native call failed (null result)")
	}
	defer C.inky_free(cResult)

	var list []RuleInfo
	if err := json.Unmarshal([]byte(C.GoString(cResult)), &list); err != nil {
		return nil, err
	}
	return list, nil
}

// Version returns the Inky engine version string.
func Version() string {
	cResult := C.inky_version()
	defer C.inky_free(cResult)

	return C.GoString(cResult)
}

// Which part of the framework stylesheet a build adds.
const (
	// FrameworkCSSFull is the whole stylesheet (the default).
	FrameworkCSSFull = "full"
	// FrameworkCSSComponents is the grid and the components, without the
	// page and typography rules. Use it for a part of an email that
	// another layout wraps.
	FrameworkCSSComponents = "components"
	// FrameworkCSSNone adds no stylesheet.
	FrameworkCSSNone = "none"
)

// BuildOptions controls the behavior of Build. Pointer-bool fields
// (InlineCSS, FrameworkCSS) are tri-state: nil means "use the engine
// default" (true); a pointer to false disables the feature.
type BuildOptions struct {
	InlineCSS    *bool `json:"inline_css,omitempty"`
	FrameworkCSS *bool `json:"framework_css,omitempty"`
	// FrameworkCSSMode is FrameworkCSSFull, FrameworkCSSComponents or
	// FrameworkCSSNone. When it is set, FrameworkCSS is not used.
	FrameworkCSSMode string `json:"-"`
	// Variables are theme values for the stylesheet, by name without the $,
	// such as "primary-color": "#F97318". A value must be one plain CSS value.
	Variables map[string]string `json:"variables,omitempty"`
	// Fragment gives output with no <html>, <head> or <body>.
	Fragment           bool   `json:"fragment,omitempty"`
	ComponentsDir      string `json:"components_dir,omitempty"`
	Columns            uint32 `json:"columns,omitempty"`
	Hybrid             bool   `json:"hybrid,omitempty"`
	BulletproofButtons bool   `json:"bulletproof_buttons,omitempty"`
	PlainText          bool   `json:"plain_text,omitempty"`
	// SeparateCSS takes the <style> blocks out of the HTML and gives their
	// CSS in BuildResult.CSS.
	SeparateCSS bool `json:"separate_css,omitempty"`
	// TrimCSS leaves out the stylesheet rules for classes the email does
	// not use.
	TrimCSS bool `json:"trim_css,omitempty"`
	// Data is merged into the template. A value is escaped for HTML; a
	// template marks HTML it trusts with the safe filter.
	Data any `json:"data,omitempty"`
}

// MarshalJSON writes the options as the engine reads them: framework_css is
// a mode name when FrameworkCSSMode is set, and true or false otherwise.
func (o BuildOptions) MarshalJSON() ([]byte, error) {
	type plain BuildOptions
	if o.FrameworkCSSMode == "" {
		return json.Marshal(plain(o))
	}
	return json.Marshal(struct {
		plain
		Mode string `json:"framework_css"`
	}{plain(o), o.FrameworkCSSMode})
}

// ComponentUse is one component a template uses, with how many times.
type ComponentUse struct {
	Tag         string `json:"tag"`
	Count       int    `json:"count"`
	HTMLElement bool   `json:"html_element"`
}

// BuildResult is the successful output of Build. Components lists the
// Inky components the template uses, in the order they first appear. CSS is
// the CSS that inlining left over, when BuildOptions.SeparateCSS is on.
type BuildResult struct {
	HTML       string
	Text       string
	CSS        string
	Warnings   []string
	Components []ComponentUse
}

// BuildError is a pipeline build failure; Warnings holds the non-fatal
// notes collected before the failure.
type BuildError struct {
	Message  string
	Warnings []string
}

func (e *BuildError) Error() string { return e.Message }

type buildEnvelope struct {
	OK         bool           `json:"ok"`
	HTML       string         `json:"html"`
	Text       string         `json:"text"`
	CSS        string         `json:"css"`
	Error      string         `json:"error"`
	Warnings   []string       `json:"warnings"`
	Components []ComponentUse `json:"components"`
}

// Build runs the full build pipeline (layouts, includes, data merge,
// framework SCSS, transform, CSS inlining) — identical to `inky build`.
// An empty basePath disables filesystem resolution.
func Build(html, basePath string, options *BuildOptions) (BuildResult, error) {
	optsJSON := []byte("{}")
	if options != nil {
		var err error
		if optsJSON, err = json.Marshal(options); err != nil {
			return BuildResult{}, err
		}
	}

	cHTML := C.CString(html)
	defer C.free(unsafe.Pointer(cHTML))
	var cBase *C.char
	if basePath != "" {
		cBase = C.CString(basePath)
		defer C.free(unsafe.Pointer(cBase))
	}
	cOpts := C.CString(string(optsJSON))
	defer C.free(unsafe.Pointer(cOpts))

	ptr := C.inky_build(cHTML, cBase, cOpts)
	if ptr == nil {
		return BuildResult{}, &BuildError{Message: "inky native call failed (null result)"}
	}
	defer C.inky_free(ptr)

	var env buildEnvelope
	if err := json.Unmarshal([]byte(C.GoString(ptr)), &env); err != nil {
		return BuildResult{}, err
	}
	if !env.OK {
		return BuildResult{}, &BuildError{Message: env.Error, Warnings: env.Warnings}
	}
	return BuildResult{HTML: env.HTML, Text: env.Text, CSS: env.CSS, Warnings: env.Warnings, Components: env.Components}, nil
}
