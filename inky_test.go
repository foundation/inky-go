package inky

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTransformButton(t *testing.T) {
	input := `<button href="http://example.com">Click</button>`
	result := Transform(input)

	if !strings.Contains(result, `class="button"`) {
		t.Errorf("expected button class, got: %s", result)
	}
	if !strings.Contains(result, "http://example.com") {
		t.Errorf("expected href, got: %s", result)
	}
	if !strings.Contains(result, "Click") {
		t.Errorf("expected button text, got: %s", result)
	}
}

func TestTransformContainer(t *testing.T) {
	input := `<container>Content</container>`
	result := Transform(input)

	if !strings.Contains(result, `class="container"`) {
		t.Errorf("expected container class, got: %s", result)
	}
	if !strings.Contains(result, `role="presentation"`) {
		t.Errorf("expected role=presentation, got: %s", result)
	}
}

func TestTransformWithColumns(t *testing.T) {
	input := `<button href="#">Click</button>`
	result := TransformWithColumns(input, 16)

	if !strings.Contains(result, `class="button"`) {
		t.Errorf("expected button class, got: %s", result)
	}
}

func TestTransformInline(t *testing.T) {
	input := `<style>.red { color: red; }</style><button href="#">Click</button>`
	result := TransformInline(input)

	if !strings.Contains(result, `class="button"`) {
		t.Errorf("expected button class, got: %s", result)
	}
}

func TestMigrate(t *testing.T) {
	input := `<columns>Content</columns>`
	result := Migrate(input)

	if !strings.Contains(result, "<column>") {
		t.Errorf("expected <column>, got: %s", result)
	}
	if strings.Contains(result, "<columns>") {
		t.Errorf("expected no <columns>, got: %s", result)
	}
}

func TestMigrateWithDetails(t *testing.T) {
	input := `<columns>Content</columns>`
	result, err := MigrateWithDetails(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result.HTML, "<column>") {
		t.Errorf("expected <column> in HTML, got: %s", result.HTML)
	}
	if len(result.Changes) == 0 {
		t.Error("expected at least one change")
	}
}

func TestValidate(t *testing.T) {
	input := `<button>No href</button>`
	diags, err := Validate(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	found := false
	for _, d := range diags {
		if d.Rule == "button-no-href" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected button-no-href diagnostic")
	}
}

func TestValidateClean(t *testing.T) {
	input := `<container><button href="#">Click</button></container>`
	diags, err := Validate(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, d := range diags {
		if d.Severity == "error" {
			t.Errorf("unexpected error diagnostic: %s - %s", d.Rule, d.Message)
		}
	}
}

func TestVersion(t *testing.T) {
	v := Version()
	if v == "" {
		t.Error("expected non-empty version")
	}
	if !strings.Contains(v, ".") {
		t.Errorf("expected semver format, got: %s", v)
	}
}

func TestTransformDivider(t *testing.T) {
	result := Transform(`<divider></divider>`)
	if !strings.Contains(result, `class="divider"`) {
		t.Errorf("expected divider class, got: %s", result)
	}
}

func TestTransformSpacer(t *testing.T) {
	result := Transform(`<spacer height="20"></spacer>`)
	if !strings.Contains(result, `height="20"`) {
		t.Errorf("expected height=20, got: %s", result)
	}
}

func TestTransformCallout(t *testing.T) {
	result := Transform(`<callout color="primary">Important</callout>`)
	if !strings.Contains(result, "callout-inner primary") {
		t.Errorf("expected callout-inner primary, got: %s", result)
	}
}

func TestTransformPreview(t *testing.T) {
	result := Transform(`<preview>Preheader text</preview>`)
	if !strings.Contains(result, "display: none") {
		t.Errorf("expected hidden div, got: %s", result)
	}
	if !strings.Contains(result, "Preheader text") {
		t.Errorf("expected preheader text, got: %s", result)
	}
}

func TestTransformHero(t *testing.T) {
	result := Transform(`<hero background="bg.jpg" width="600" height="400"><p>Hello</p></hero>`)
	if !strings.Contains(result, `class="hero"`) {
		t.Errorf("expected hero class, got: %s", result)
	}
	if !strings.Contains(result, "bg.jpg") {
		t.Errorf("expected background image, got: %s", result)
	}
	if !strings.Contains(result, "v:rect") {
		t.Errorf("expected VML for Outlook, got: %s", result)
	}
}

func TestTransformAlert(t *testing.T) {
	result := Transform(`<alert type="success">Done!</alert>`)
	if !strings.Contains(result, "alert-success") {
		t.Errorf("expected alert-success class, got: %s", result)
	}
}

func TestTransformBadge(t *testing.T) {
	result := Transform(`<badge color="#e74c3c">New</badge>`)
	if !strings.Contains(result, `class="badge"`) {
		t.Errorf("expected badge class, got: %s", result)
	}
	if !strings.Contains(result, "#e74c3c") {
		t.Errorf("expected badge color, got: %s", result)
	}
}

func TestTransformCard(t *testing.T) {
	result := Transform(`<card title="Test">Body</card>`)
	if !strings.Contains(result, "card-title") {
		t.Errorf("expected card-title, got: %s", result)
	}
	if !strings.Contains(result, "card-body") {
		t.Errorf("expected card-body, got: %s", result)
	}
}

func TestTransformBlockquote(t *testing.T) {
	result := Transform(`<blockquote cite="Author">Quote</blockquote>`)
	if !strings.Contains(result, `class="blockquote"`) {
		t.Errorf("expected blockquote class, got: %s", result)
	}
	if !strings.Contains(result, "Author") {
		t.Errorf("expected citation, got: %s", result)
	}
}

func TestTransformAccordion(t *testing.T) {
	result := Transform(`<accordion><accordion-item title="FAQ">Answer</accordion-item></accordion>`)
	if !strings.Contains(result, `class="accordion"`) {
		t.Errorf("expected accordion class, got: %s", result)
	}
	if !strings.Contains(result, "accordion-title") {
		t.Errorf("expected accordion-title, got: %s", result)
	}
}

func TestTransformVideo(t *testing.T) {
	result := Transform(`<video src="movie.mp4" poster="poster.jpg" width="600"></video>`)
	if !strings.Contains(result, "movie.mp4") {
		t.Errorf("expected video src, got: %s", result)
	}
	if !strings.Contains(result, "poster.jpg") {
		t.Errorf("expected poster, got: %s", result)
	}
}

func TestTransformSocial(t *testing.T) {
	result := Transform(`<social align="center"><social-link platform="facebook" href="#">FB</social-link></social>`)
	if !strings.Contains(result, `class="social"`) {
		t.Errorf("expected social class, got: %s", result)
	}
	if !strings.Contains(result, "social-link facebook") {
		t.Errorf("expected social-link facebook, got: %s", result)
	}
}

func TestTransformWithData(t *testing.T) {
	out, err := TransformWithData("<p>Hi {{ name }}</p>", `{"name": "Joe"}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, "Hi Joe") {
		t.Fatalf("data merge failed: %s", out)
	}
}

// An email with its blanks not filled in must not come back as if it were
// finished: a failed merge is an error, and the error says why.
func TestTransformWithDataErrors(t *testing.T) {
	cases := []struct{ name, html, data, reason string }{
		{"data that is not JSON", "<p>Hi {{ name }}</p>", "{not json", "Invalid data JSON:"},
		{"a template that does not parse", "<p>{% if %}</p>", "{}", "Template parse error:"},
	}
	for _, c := range cases {
		out, err := TransformWithData(c.html, c.data)
		if err == nil {
			t.Fatalf("%s: expected an error, got %q", c.name, out)
		}
		if out != "" {
			t.Fatalf("%s: expected no result, got %q", c.name, out)
		}
		if !strings.HasPrefix(err.Error(), c.reason) {
			t.Fatalf("%s: wrong reason: %v", c.name, err)
		}
	}
}

// The reason is kept for each thread, so many goroutines that fail at once
// must each get their own.
func TestTransformWithDataErrorsInParallel(t *testing.T) {
	done := make(chan error, 64)
	for i := 0; i < 64; i++ {
		go func(i int) {
			if i%2 == 0 {
				_, err := TransformWithData("<p>x</p>", "{not json")
				if err == nil || !strings.HasPrefix(err.Error(), "Invalid data JSON:") {
					done <- fmt.Errorf("goroutine %d: wrong error: %v", i, err)
					return
				}
			} else {
				out, err := TransformWithData("<p>Hi {{ n }}</p>", `{"n": "Ada"}`)
				if err != nil || !strings.Contains(out, "Hi Ada") {
					done <- fmt.Errorf("goroutine %d: %q, %v", i, out, err)
					return
				}
			}
			done <- nil
		}(i)
	}
	for i := 0; i < 64; i++ {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
}

func TestToPlainText(t *testing.T) {
	out := ToPlainText("<p>Hello world</p>")
	if !strings.Contains(out, "Hello world") {
		t.Fatalf("plain text failed: %s", out)
	}
}

func TestBuildBasic(t *testing.T) {
	f := false
	res, err := Build(`<button href="https://x.dev">Go</button>`, "", &BuildOptions{
		FrameworkCSS: &f, InlineCSS: &f,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.HTML, `class="button"`) {
		t.Fatalf("missing button class: %s", res.HTML)
	}
	if len(res.Warnings) != 0 || res.Text != "" {
		t.Fatalf("unexpected warnings/text: %+v", res)
	}
}

func TestBuildLayoutAndError(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "layout.html"), []byte("<html><body><yield /></body></html>"), 0o644)
	f := false
	res, err := Build(`<layout src="layout.html"><p>inner</p></layout>`, dir, &BuildOptions{
		FrameworkCSS: &f, InlineCSS: &f,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.HTML, "<p>inner</p>") {
		t.Fatalf("layout not applied: %s", res.HTML)
	}

	_, err = Build(`<layout src="nope.html"><p>x</p></layout>`, dir, &BuildOptions{FrameworkCSS: &f})
	if err == nil {
		t.Fatal("expected error for missing layout")
	}
	var be *BuildError
	if !errors.As(err, &be) {
		t.Fatalf("expected BuildError, got %T: %v", err, err)
	}
	if !strings.HasPrefix(be.Error(), "Failed to load layout 'nope.html'") {
		t.Fatalf("wrong message: %v", be)
	}
}

// --- Diagnostics, validate options, reference lists ---

func TestDiagnosticHasPositionAndFix(t *testing.T) {
	diags, err := ValidateWithOptions("<container>\n  <calout>Hi</calout>\n</container>", &ValidateOptions{Fragment: true})
	if err != nil {
		t.Fatal(err)
	}
	var found *Diagnostic
	for i := range diags {
		if diags[i].Rule == "unknown-tag" {
			found = &diags[i]
		}
	}
	if found == nil {
		t.Fatalf("expected unknown-tag, got %+v", diags)
	}
	if found.Line != 2 || found.Column != 3 {
		t.Errorf("expected 2:3, got %d:%d", found.Line, found.Column)
	}
	if found.Element != "<calout>" {
		t.Errorf("element: %q", found.Element)
	}
	if !strings.Contains(found.Fix, "<callout>") {
		t.Errorf("fix: %q", found.Fix)
	}
}

func TestValidateStillReturnsPositions(t *testing.T) {
	diags, err := Validate(`<button>No href</button>`)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range diags {
		if d.Rule == "button-no-href" && d.Line != 1 {
			t.Errorf("expected line 1, got %d", d.Line)
		}
	}
}

func TestValidateWithOptions(t *testing.T) {
	html := `<callout>Your order has shipped.</callout>`
	whole, err := ValidateWithOptions(html, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !hasRule(whole, "missing-container") {
		t.Errorf("expected missing-container for a whole email: %+v", whole)
	}

	part, err := ValidateWithOptions(html, &ValidateOptions{Fragment: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(part) != 0 {
		t.Errorf("a fragment has no whole-email findings: %+v", part)
	}

	off, err := ValidateWithOptions(html, &ValidateOptions{Disable: []string{"missing-container"}})
	if err != nil {
		t.Fatal(err)
	}
	if hasRule(off, "missing-container") {
		t.Errorf("disabled rule was reported: %+v", off)
	}

	wide, err := ValidateWithOptions(`<row><column lg="14">x</column></row>`, &ValidateOptions{Fragment: true, Columns: 16})
	if err != nil {
		t.Fatal(err)
	}
	if hasRule(wide, "column-size") {
		t.Errorf("14 fits a 16-column grid: %+v", wide)
	}
}

func TestValidateWithOptionsUnknownRule(t *testing.T) {
	_, err := ValidateWithOptions("<p>x</p>", &ValidateOptions{Disable: []string{"nope"}})
	if err == nil || !strings.Contains(err.Error(), "nope") {
		t.Fatalf("expected an error that names the rule, got %v", err)
	}
}

func hasRule(diags []Diagnostic, rule string) bool {
	for _, d := range diags {
		if d.Rule == rule {
			return true
		}
	}
	return false
}

func TestComponents(t *testing.T) {
	list, err := Components()
	if err != nil {
		t.Fatal(err)
	}
	var button, preheader *ComponentInfo
	for i := range list {
		switch list[i].Tag {
		case "button":
			button = &list[i]
		case "preheader":
			preheader = &list[i]
		}
	}
	if button == nil || preheader == nil {
		t.Fatalf("button or preheader missing from %d components", len(list))
	}
	if !button.HTMLElement || button.Since != "v1" || button.Example == "" || button.Summary == "" {
		t.Errorf("button: %+v", button)
	}
	if len(button.Attributes) == 0 || button.Attributes[0].Name != "href" || button.Attributes[0].Description == "" {
		t.Errorf("button attributes: %+v", button.Attributes)
	}
	if len(preheader.Aliases) != 1 || preheader.Aliases[0] != "preview" {
		t.Errorf("preheader aliases: %+v", preheader.Aliases)
	}
}

// An attribute says what it takes: its default, the words it takes when it
// takes one of a few, and that it takes a color.
func TestComponentAttributeValues(t *testing.T) {
	list, err := Components()
	if err != nil {
		t.Fatal(err)
	}
	attributes := map[string]ComponentAttribute{}
	for _, c := range list {
		if c.Tag == "button" {
			for _, a := range c.Attributes {
				attributes[a.Name] = a
			}
		}
	}
	size := attributes["size"]
	if size.Default != "md" || strings.Join(size.Values, " ") != "xs sm md lg" || size.Value != "" {
		t.Errorf("size: %+v", size)
	}
	href := attributes["href"]
	if href.Default != "" || len(href.Values) != 0 || href.Value != "" {
		t.Errorf("href takes any text: %+v", href)
	}
	if bg := attributes["bg-color"]; bg.Value != "color" || bg.Default == "" {
		t.Errorf("bg-color: %+v", bg)
	}
}

// A word that an attribute does not take is a warning that names the word
// it is closest to.
func TestValidateUnknownValue(t *testing.T) {
	diags, err := Validate(`<button href="https://example.com" size="huge">Go</button>`)
	if err != nil {
		t.Fatal(err)
	}
	if !hasRule(diags, "unknown-value") {
		t.Errorf("expected unknown-value, got %+v", diags)
	}
}

func TestVariables(t *testing.T) {
	list, err := Variables()
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]VariableInfo{}
	for _, v := range list {
		byName[v.Name] = v
	}
	primary := byName["primary-color"]
	if primary.Default != "#006bbb" || primary.Group != "Global" {
		t.Errorf("primary-color: %+v", primary)
	}
	if got := byName["dark-font-color"].Description; got != "The color of text." {
		t.Errorf("dark-font-color description: %q", got)
	}
}

func TestBuildSeparateAndTrimmedCSS(t *testing.T) {
	badge := `<p>Hello <badge color="#136933">ok</badge></p>`
	together, err := Build(badge, "", &BuildOptions{Fragment: true, FrameworkCSSMode: FrameworkCSSComponents})
	if err != nil {
		t.Fatal(err)
	}
	if together.CSS != "" || !strings.Contains(together.HTML, "<style") {
		t.Errorf("a build keeps its style block unless asked: css %q", together.CSS)
	}
	apart, err := Build(badge, "", &BuildOptions{
		Fragment: true, FrameworkCSSMode: FrameworkCSSComponents, SeparateCSS: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(apart.HTML, "<style") || !strings.Contains(apart.CSS, "@media") {
		t.Errorf("separate css: html %q css %q", apart.HTML, apart.CSS)
	}
	trimmed, err := Build(badge, "", &BuildOptions{
		Fragment: true, FrameworkCSSMode: FrameworkCSSComponents, SeparateCSS: true, TrimCSS: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	// A badge has no rule that cannot be inlined.
	if trimmed.CSS != "" || trimmed.HTML != apart.HTML {
		t.Errorf("trimmed css: %q", trimmed.CSS)
	}
	if len(trimmed.Warnings) != 0 {
		t.Errorf("warnings: %v", trimmed.Warnings)
	}
}

func TestBuildLeavesTheAuthorsOwnTableAlone(t *testing.T) {
	html := `<callout>Note</callout><table class="details"><tr><td>Total</td></tr></table>`
	result, err := Build(html, "", &BuildOptions{Fragment: true, FrameworkCSSMode: FrameworkCSSComponents})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.HTML, `<table class="details">`) {
		t.Errorf("the author's table was styled: %s", result.HTML)
	}
}

func TestRules(t *testing.T) {
	list, err := Rules()
	if err != nil {
		t.Fatal(err)
	}
	var unsubscribe *RuleInfo
	for i := range list {
		if list[i].ID == "spam-missing-unsubscribe" {
			unsubscribe = &list[i]
		}
	}
	if unsubscribe == nil {
		t.Fatalf("spam-missing-unsubscribe missing from %d rules", len(list))
	}
	if !unsubscribe.WholeEmail || unsubscribe.Severity != "warning" || unsubscribe.Summary == "" || unsubscribe.Stage == "" {
		t.Errorf("rule: %+v", unsubscribe)
	}
}

func TestMigrateWithDetailsNotes(t *testing.T) {
	result, err := MigrateWithDetails(`<columns large="6"><blockquote>Q</blockquote></columns>`)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Notes) != 1 || !strings.Contains(result.Notes[0], "<blockquote>") {
		t.Errorf("notes: %+v", result.Notes)
	}
}

// --- Build: fragment, component styles, theme variables ---

func TestBuildFragmentWithComponentStylesAndVariables(t *testing.T) {
	res, err := Build(`<button href="https://x.dev">Go</button><callout>Hi</callout><callout>Again</callout>`, "", &BuildOptions{
		Fragment:         true,
		FrameworkCSSMode: FrameworkCSSComponents,
		Variables:        map[string]string{"primary-color": "#F97318"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(res.HTML, "<body") || strings.Contains(res.HTML, "<html") {
		t.Errorf("a fragment has no page: %s", res.HTML)
	}
	if !strings.Contains(strings.ToLower(res.HTML), "#f97318") {
		t.Errorf("theme color missing: %s", res.HTML)
	}
	if len(res.Components) != 2 || res.Components[0].Tag != "button" || !res.Components[0].HTMLElement ||
		res.Components[1].Tag != "callout" || res.Components[1].Count != 2 {
		t.Errorf("components: %+v", res.Components)
	}
}

func TestBuildFrameworkCSSModeNone(t *testing.T) {
	res, err := Build(`<button href="https://x.dev">Go</button>`, "", &BuildOptions{
		Fragment:         true,
		FrameworkCSSMode: FrameworkCSSNone,
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(res.HTML, "style=") {
		t.Errorf("no stylesheet, so nothing to inline: %s", res.HTML)
	}
}

func TestBuildRefusesAVariableThatIsNotPlain(t *testing.T) {
	_, err := Build(`<p>x</p>`, "", &BuildOptions{
		Variables: map[string]string{"primary-color": "red; @import 'x'"},
	})
	var be *BuildError
	if !errors.As(err, &be) || !strings.Contains(be.Error(), "primary-color") {
		t.Fatalf("expected a BuildError that names the variable, got %v", err)
	}
}

func TestBuildEscapesMergeData(t *testing.T) {
	f := false
	res, err := Build(`<p>{{ name }}</p><div>{{ body | safe }}</div>`, "", &BuildOptions{
		Fragment: true, FrameworkCSS: &f, InlineCSS: &f,
		Data: map[string]any{"name": "Ada <b>L</b>", "body": "<i>ok</i>"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.HTML, "Ada &lt;b&gt;L&lt;/b&gt;") || !strings.Contains(res.HTML, "<i>ok</i>") {
		t.Errorf("escaping: %s", res.HTML)
	}
}
