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
extern char* inky_to_plain_text(const char* input);
extern char* inky_build(const char* input, const char* base_path, const char* options_json);
extern char* inky_version();
extern void inky_free(char* ptr);
*/
import "C"
import (
	"encoding/json"
	"unsafe"
)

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
func TransformWithData(html, dataJSON string) string {
	cInput := C.CString(html)
	defer C.free(unsafe.Pointer(cInput))
	cData := C.CString(dataJSON)
	defer C.free(unsafe.Pointer(cData))

	cResult := C.inky_transform_with_data(cInput, cData)
	defer C.inky_free(cResult)

	return C.GoString(cResult)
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
type MigrationResult struct {
	HTML    string   `json:"html"`
	Changes []string `json:"changes"`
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

// Diagnostic represents a single validation finding.
type Diagnostic struct {
	Severity string `json:"severity"`
	Rule     string `json:"rule"`
	Message  string `json:"message"`
}

// Validate checks an Inky template and returns diagnostics.
func Validate(html string) ([]Diagnostic, error) {
	cInput := C.CString(html)
	defer C.free(unsafe.Pointer(cInput))

	cResult := C.inky_validate(cInput)
	defer C.inky_free(cResult)

	var diags []Diagnostic
	if err := json.Unmarshal([]byte(C.GoString(cResult)), &diags); err != nil {
		return nil, err
	}
	return diags, nil
}

// Version returns the Inky engine version string.
func Version() string {
	cResult := C.inky_version()
	defer C.inky_free(cResult)

	return C.GoString(cResult)
}

// BuildOptions controls the behavior of Build. Pointer-bool fields
// (InlineCSS, FrameworkCSS) are tri-state: nil means "use the engine
// default" (true); a pointer to false disables the feature.
type BuildOptions struct {
	InlineCSS          *bool  `json:"inline_css,omitempty"`
	FrameworkCSS       *bool  `json:"framework_css,omitempty"`
	ComponentsDir      string `json:"components_dir,omitempty"`
	Columns            uint32 `json:"columns,omitempty"`
	Hybrid             bool   `json:"hybrid,omitempty"`
	BulletproofButtons bool   `json:"bulletproof_buttons,omitempty"`
	PlainText          bool   `json:"plain_text,omitempty"`
	Data               any    `json:"data,omitempty"`
}

// BuildResult is the successful output of Build.
type BuildResult struct {
	HTML     string
	Text     string
	Warnings []string
}

// BuildError is a pipeline build failure; Warnings holds the non-fatal
// notes collected before the failure.
type BuildError struct {
	Message  string
	Warnings []string
}

func (e *BuildError) Error() string { return e.Message }

type buildEnvelope struct {
	OK       bool     `json:"ok"`
	HTML     string   `json:"html"`
	Text     string   `json:"text"`
	Error    string   `json:"error"`
	Warnings []string `json:"warnings"`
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
	return BuildResult{HTML: env.HTML, Text: env.Text, Warnings: env.Warnings}, nil
}
