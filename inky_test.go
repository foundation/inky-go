package inky

import (
	"errors"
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
	out := TransformWithData("<p>Hi {{ name }}</p>", `{"name": "Joe"}`)
	if !strings.Contains(out, "Hi Joe") {
		t.Fatalf("data merge failed: %s", out)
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
