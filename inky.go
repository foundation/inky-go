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
extern char* inky_migrate(const char* input);
extern char* inky_migrate_with_details(const char* input);
extern char* inky_validate(const char* input);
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
