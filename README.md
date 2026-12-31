# inky-go

Go bindings for the [Inky](https://github.com/foundation/inky) email templating engine.

Powered by the Rust `inky-core` engine via cgo.

## Prerequisites

You need the `libinky` shared library installed, from the same Inky release as this package: the validate options, `Components` and `Rules` need the library from 2.0.0-beta.12 or newer. Build it from the main inky repo:

```bash
cd /path/to/inky
cargo build -p inky-ffi --release

# macOS
cp target/release/libinky.dylib /usr/local/lib/

# Linux
sudo cp target/release/libinky.so /usr/local/lib/
sudo ldconfig
```

## Install

```bash
go get github.com/foundation/inky-go
```

## Usage

```go
package main

import (
    "fmt"
    inky "github.com/foundation/inky-go"
)

func main() {
    html := inky.Transform(`<button href="https://example.com">Click</button>`)
    fmt.Println(html)
}
```

## API

```go
// Transform Inky HTML into email-safe table markup.
func Transform(html string) string

// Transform with a custom column count.
func TransformWithColumns(html string, columns uint32) string

// Transform and inline CSS from <style> blocks.
func TransformInline(html string) string

// Transform with MiniJinja data merge, then inline CSS.
func TransformWithData(html, dataJSON string) (string, error)

// Transform using hybrid output mode (div + MSO ghost tables).
func TransformHybrid(html string) string

// Migrate v1 syntax to v2.
func Migrate(html string) string

// Migrate with detailed change list.
func MigrateWithDetails(html string) (*MigrationResult, error)

// Validate a template and return diagnostics. Each one has a rule, a
// severity and a message, and where they are known the line, the column,
// the element and a fix.
func Validate(html string) ([]Diagnostic, error)

// Validate with rules turned off, as a part of an email, or for another grid.
func ValidateWithOptions(html string, options *ValidateOptions) ([]Diagnostic, error)

// Every component with its attributes and an example. An attribute has its
// Default, the Values it takes when it takes one of a few words, and
// Value "color" when it takes a CSS color.
func Components() ([]ComponentInfo, error)

// Every validation rule with its summary and its fix.
func Rules() ([]RuleInfo, error)

// The variables of the stylesheet that BuildOptions.Variables can set.
func Variables() ([]VariableInfo, error)

// Convert HTML to plain text for multipart email.
func ToPlainText(html string) string

// Run the full build pipeline (layouts, includes, data merge, framework
// SCSS, transform, CSS inlining) — identical to `inky build`.
func Build(html, basePath string, options *BuildOptions) (BuildResult, error)

// Get the engine version.
func Version() string
```

### A part of an email

To build a block that your own layout wraps, ask for a fragment with the
component styles only, and pass your theme as plain values:

```go
result, err := inky.Build(html, "", &inky.BuildOptions{
    Fragment:         true,                        // no <html>, <head> or <body>
    FrameworkCSSMode: inky.FrameworkCSSComponents, // grid and components, no page or typography rules
    Variables:        map[string]string{"primary-color": "#F97318"},
})
// result.HTML, result.Components
```

Check it the same way:

```go
diagnostics, err := inky.ValidateWithOptions(html, &inky.ValidateOptions{Fragment: true})
```

### Merge data is escaped

With `Data` in `BuildOptions` (or `TransformWithData`), `{{ name }}` is escaped
for HTML. For a value that is HTML you made yourself, write `{{ body | safe }}`.

## Testing

```bash
# Make sure libinky is built and installed first
go test -v
```
