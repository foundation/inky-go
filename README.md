# inky-go

Go bindings for the [Inky](https://github.com/foundation/inky) email templating engine.

Powered by the Rust `inky-core` engine via cgo.

## Prerequisites

You need the `libinky` shared library installed. Build it from the main inky repo:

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
func TransformWithData(html, dataJSON string) string

// Transform using hybrid output mode (div + MSO ghost tables).
func TransformHybrid(html string) string

// Migrate v1 syntax to v2.
func Migrate(html string) string

// Migrate with detailed change list.
func MigrateWithDetails(html string) (*MigrationResult, error)

// Validate a template and return diagnostics.
func Validate(html string) ([]Diagnostic, error)

// Convert HTML to plain text for multipart email.
func ToPlainText(html string) string

// Run the full build pipeline (layouts, includes, data merge, framework
// SCSS, transform, CSS inlining) — identical to `inky build`.
func Build(html, basePath string, options *BuildOptions) (BuildResult, error)

// Get the engine version.
func Version() string
```

## Testing

```bash
# Make sure libinky is built and installed first
go test -v
```
