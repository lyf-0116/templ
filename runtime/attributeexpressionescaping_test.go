package runtime

import (
	"context"
	"strings"
	"testing"

	xhtml "golang.org/x/net/html"
)

// TestAttributeExpressionEscapesSpecialCharacters ensures quotes and angle
// brackets inside an attribute value are escaped (not deleted) so that a
// browser cannot split the single attribute into two separate attributes.
func TestAttributeExpressionEscapesSpecialCharacters(t *testing.T) {
	input := `say "hi" <a> & b 'c'`

	got, err := NewAttributeExpression(input).Resolve(context.Background())
	if err != nil {
		t.Fatalf("Resolve returned an error: %v", err)
	}

	// Quotes must be escaped, not removed.
	if strings.Contains(got, `"`) {
		t.Errorf("unescaped double quote present in %q", got)
	}
	for _, want := range []string{`&#34;`, `&lt;`, `&gt;`, `&amp;`, `&#39;`} {
		if !strings.Contains(got, want) {
			t.Errorf("expected escaped output %q to contain %s", got, want)
		}
	}

	// Render a complete element and parse it with a real HTML parser to prove
	// the value is treated as one attribute, preserving its semantic value.
	rendered := `<a title="` + got + `">link</a>`
	doc, err := xhtml.Parse(strings.NewReader(rendered))
	if err != nil {
		t.Fatalf("failed to parse rendered HTML: %v", err)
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
		t.Fatalf("anchor not found in %q", rendered)
	}
	if len(anchor.Attr) != 1 {
		t.Fatalf("expected exactly 1 attribute, got %d: %#v", len(anchor.Attr), anchor.Attr)
	}
	if anchor.Attr[0].Key != "title" {
		t.Errorf("expected title attribute, got %q", anchor.Attr[0].Key)
	}
	if anchor.Attr[0].Val != input {
		t.Errorf("attribute semantic value changed:\n got %q\nwant %q", anchor.Attr[0].Val, input)
	}
}
