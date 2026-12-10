package testconditionalattributeelseif

import (
	"context"
	_ "embed"
	"os"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/a-h/templ/generator/htmldiff"
	xhtml "golang.org/x/net/html"
)

//go:embed expected.html
var expected string

func TestPermissionButtonBranches(t *testing.T) {
	component := templ.Join(
		permissionButton(1, "Admin"),
		permissionButton(2, "Editor"),
		permissionButton(3, "Guest"),
	)

	actual, diff, err := htmldiff.Diff(component, expected)
	if err != nil {
		t.Fatal(err)
	}
	if diff != "" {
		if err := os.WriteFile("actual.html", []byte(actual), 0o644); err != nil {
			t.Errorf("failed to write actual.html: %v", err)
		}
		t.Error(diff)
	}
}

// TestSpecialCharacterAttributesAreNotSplit parses the rendered output with a
// real HTML parser and asserts that quotes/angle brackets never split a single
// attribute into multiple attributes.
func TestSpecialCharacterAttributesAreNotSplit(t *testing.T) {
	var sb strings.Builder
	if err := trickyAttributes().Render(context.Background(), &sb); err != nil {
		t.Fatal(err)
	}
	doc, err := xhtml.Parse(strings.NewReader(sb.String()))
	if err != nil {
		t.Fatal(err)
	}
	var anchor *xhtml.Node
	var walk func(*xhtml.Node)
	walk = func(n *xhtml.Node) {
		if n.Type == xhtml.ElementNode && n.Data == "a" {
			anchor = n
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	if anchor == nil {
		t.Fatalf("no anchor found in %q", sb.String())
	}
	attrs := map[string]string{}
	for _, a := range anchor.Attr {
		attrs[a.Key] = a.Val
	}
	if len(anchor.Attr) != 2 {
		t.Fatalf("expected exactly 2 attributes (title, href), got %d: %#v", len(anchor.Attr), anchor.Attr)
	}
	wantTitle := `say "hi" <a> & b`
	if attrs["title"] != wantTitle {
		t.Errorf("title mismatch: got %q want %q", attrs["title"], wantTitle)
	}
	if attrs["href"] != "?a=1&b=2" {
		t.Errorf("href mismatch: got %q", attrs["href"])
	}
}
