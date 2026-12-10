package parser

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func parseConditionalAttribute(t *testing.T, src string) *ConditionalAttribute {
	t.Helper()
	tf, err := ParseString("package main\n\ntempl test() {\n" + src + "\n}\n")
	if err != nil {
		t.Fatalf("failed to parse: %v", err)
	}
	if len(tf.Nodes) != 1 {
		t.Fatalf("expected 1 top level node, got %d", len(tf.Nodes))
	}
	tmpl, ok := tf.Nodes[0].(*HTMLTemplate)
	if !ok {
		t.Fatalf("expected HTMLTemplate node, got %T", tf.Nodes[0])
	}
	var el *Element
	for _, child := range tmpl.Children {
		if candidate, isElement := child.(*Element); isElement {
			el = candidate
			break
		}
	}
	if el == nil {
		t.Fatalf("expected element node in children, got %#v", tmpl.Children)
	}
	for _, attr := range el.Attributes {
		if ca, ok := attr.(*ConditionalAttribute); ok {
			return ca
		}
	}
	t.Fatalf("no conditional attribute found in %#v", el.Attributes)
	return nil
}

func TestConditionalAttributeElseIf(t *testing.T) {
	src := `	<button
		if level == 1 {
			class="one"
		} else if level == 2 {
			class="two"
		} else if level == 3 {
			disabled
		} else {
			class="other"
		}
	>go</button>`

	ca := parseConditionalAttribute(t, src)

	if ca.Expression.Value != "level == 1" {
		t.Errorf("if expression: got %q", ca.Expression.Value)
	}
	if len(ca.ElseIfs) != 2 {
		t.Fatalf("expected 2 else-if branches, got %d", len(ca.ElseIfs))
	}
	if ca.ElseIfs[0].Expression.Value != "level == 2" {
		t.Errorf("else-if[0] expression: got %q", ca.ElseIfs[0].Expression.Value)
	}
	if ca.ElseIfs[1].Expression.Value != "level == 3" {
		t.Errorf("else-if[1] expression: got %q", ca.ElseIfs[1].Expression.Value)
	}
	if len(ca.ElseIfs[0].Then) != 1 || len(ca.ElseIfs[1].Then) != 1 {
		t.Errorf("expected 1 attribute per else-if branch, got %d and %d", len(ca.ElseIfs[0].Then), len(ca.ElseIfs[1].Then))
	}
	if len(ca.Else) != 1 {
		t.Fatalf("expected 1 else attribute, got %d", len(ca.Else))
	}
}

func TestConditionalAttributeElseIfWithoutElse(t *testing.T) {
	src := `	<a
		if v {
			class="a"
		} else if !v {
			class="b"
		}
	>x</a>`

	ca := parseConditionalAttribute(t, src)
	if len(ca.ElseIfs) != 1 {
		t.Fatalf("expected 1 else-if branch, got %d", len(ca.ElseIfs))
	}
	if len(ca.Else) != 0 {
		t.Errorf("expected no else branch, got %d attributes", len(ca.Else))
	}
}

func TestConditionalAttributeElseIfRoundTrip(t *testing.T) {
	src := "package main\n\ntempl test(level int) {\n\t<button\n\t\tif level == 1 {\n\t\t\tclass=\"one\"\n\t\t} else if level == 2 {\n\t\t\tclass=\"two\"\n\t\t} else {\n\t\t\tclass=\"other\"\n\t\t}\n\t>go</button>\n}\n"

	tf, err := ParseString(src)
	if err != nil {
		t.Fatalf("failed to parse: %v", err)
	}
	var sb strings.Builder
	if err := tf.Write(&sb); err != nil {
		t.Fatalf("failed to write: %v", err)
	}
	// Re-parsing the formatted output must produce an identical template.
	tf2, err := ParseString(sb.String())
	if err != nil {
		t.Fatalf("failed to re-parse formatted output: %v", err)
	}
	var sb2 strings.Builder
	if err := tf2.Write(&sb2); err != nil {
		t.Fatalf("failed to write reparsed output: %v", err)
	}
	if diff := cmp.Diff(sb.String(), sb2.String()); diff != "" {
		t.Errorf("round trip mismatch (-before +after):\n%s", diff)
	}
	if !strings.Contains(sb.String(), "} else if level == 2 {") {
		t.Errorf("formatted output missing else-if branch:\n%s", sb.String())
	}
}

func TestConditionalAttributeElseIfCopy(t *testing.T) {
	src := `	<button
		if v {
			class="a"
		} else if !v {
			class="b"
		}
	>go</button>`

	ca := parseConditionalAttribute(t, src)
	copyAttr := ca.Copy().(*ConditionalAttribute)
	if len(copyAttr.ElseIfs) != 1 {
		t.Fatalf("expected copied else-if branch, got %d", len(copyAttr.ElseIfs))
	}
	if diff := cmp.Diff(ca.ElseIfs, copyAttr.ElseIfs); diff != "" {
		t.Errorf("copy mismatch (-original +copy):\n%s", diff)
	}
	// Mutating the copy must not affect the original.
	copyAttr.ElseIfs[0].Then[0] = &BoolConstantAttribute{}
	if _, ok := ca.ElseIfs[0].Then[0].(*ConstantAttribute); !ok {
		t.Errorf("copy aliased else-if attributes: original was mutated")
	}
}

func TestConditionalAttributeElseIfRejectsEmptyBlock(t *testing.T) {
	src := "package main\n\ntempl test() {\n\t<button if v {\n\t\tclass=\"a\"\n\t} else if !v {\n\t} >go</button>\n}\n"
	if _, err := ParseString(src); err == nil {
		t.Fatal("expected an error for an empty else-if block, got nil")
	}
}
