package generatecmd

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
)

const incrementalTemplateCount = 200

// writeManyTemplates creates a large project containing many .templ files so
// that any whole-project reparse on a single edit would be noticeable.
func writeManyTemplates(t *testing.T, dir string) (changedFile string) {
	t.Helper()
	pagesDir := filepath.Join(dir, "pages")
	if err := os.MkdirAll(pagesDir, 0o755); err != nil {
		t.Fatalf("failed to create pages dir: %v", err)
	}
	for i := 0; i < incrementalTemplateCount; i++ {
		id := strconv.Itoa(i)
		name := filepath.Join(pagesDir, "page_"+id+".templ")
		contents := "package pages\n\ntempl Page" + id + "(title string) {\n" +
			"\t<div\n\t\tclass=\"page\"\n" +
			"\t\tif title == \"\" {\n\t\t\tdisabled\n\t\t} else {\n\t\t\tdata-title={ title }\n\t\t}\n" +
			">\n\t\t<h1>{ title }</h1>\n\t</div>\n}\n"
		if err := os.WriteFile(name, []byte(contents), 0o644); err != nil {
			t.Fatalf("failed to write %s: %v", name, err)
		}
	}
	return filepath.Join(pagesDir, "page_0.templ")
}

// TestIncrementalGenerationOnlyReparsesChangedFile proves that editing one
// template in a 200-template project only regenerates that template and stays
// well within the 3s incremental budget.
func TestIncrementalGenerationOnlyReparsesChangedFile(t *testing.T) {
	dir := t.TempDir()
	changedFile := writeManyTemplates(t, dir)

	// Track which files the writer is asked to update.
	var written []string
	writer := func(name string, contents []byte) error {
		written = append(written, name)
		return os.WriteFile(name, contents, 0o644)
	}

	h := NewFSEventHandler(slog.New(slog.DiscardHandler), dir, false, nil, false, false, writer, false)

	// First, process every template (the initial full generation).
	ctx := context.Background()
	for i := 0; i < incrementalTemplateCount; i++ {
		name := filepath.Join(dir, "pages", "page_"+strconv.Itoa(i)+".templ")
		if _, err := h.HandleEvent(ctx, fsnotify.Event{Name: name, Op: fsnotify.Create}); err != nil {
			t.Fatalf("initial generation failed for %s: %v", name, err)
		}
	}

	// Reset, then change a single template.
	written = written[:0]
	updated := "package pages\n\ntempl Page0(title string) {\n" +
		"\t<div\n\t\tclass=\"page edited\"\n" +
		"\t\tif title == \"\" {\n\t\t\tdisabled\n\t\t} else {\n\t\t\tdata-title={ title }\n\t\t}\n" +
		">\n\t\t<h1>{ title }</h1>\n\t</div>\n}\n"
	if err := os.WriteFile(changedFile, []byte(updated), 0o644); err != nil {
		t.Fatalf("failed to update changed template: %v", err)
	}
	// Bump the mod time into the future so the event handler treats it as new.
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(changedFile, future, future); err != nil {
		t.Fatalf("failed to bump mod time: %v", err)
	}

	start := time.Now()
	result, err := h.HandleEvent(ctx, fsnotify.Event{Name: changedFile, Op: fsnotify.Write})
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("incremental generation failed: %v", err)
	}
	if !result.GoFileWritten {
		t.Fatal("expected the changed template's Go file to be rewritten")
	}
	if len(written) != 1 {
		t.Fatalf("expected exactly 1 file to be regenerated, got %d: %v", len(written), written)
	}
	if filepath.Base(written[0]) != "page_0_templ.go" {
		t.Fatalf("expected page_0_templ.go to be regenerated, got %s", written[0])
	}
	if elapsed > 3*time.Second {
		t.Fatalf("incremental generation took %v, budget is 3s", elapsed)
	}
	t.Logf("incremental generation of 1 of %d templates took %v", incrementalTemplateCount, elapsed)
}

// TestUnchangedTemplateIsNotRegenerated ensures an edit to one file never
// triggers work on an unrelated, unchanged template.
func TestUnchangedTemplateIsNotRegenerated(t *testing.T) {
	dir := t.TempDir()
	changedFile := writeManyTemplates(t, dir)

	var written []string
	writer := func(name string, contents []byte) error {
		written = append(written, name)
		return os.WriteFile(name, contents, 0o644)
	}
	h := NewFSEventHandler(slog.New(slog.DiscardHandler), dir, false, nil, false, false, writer, false)
	ctx := context.Background()

	// Generate everything once.
	for i := 0; i < incrementalTemplateCount; i++ {
		name := filepath.Join(dir, "pages", "page_"+strconv.Itoa(i)+".templ")
		if _, err := h.HandleEvent(ctx, fsnotify.Event{Name: name, Op: fsnotify.Create}); err != nil {
			t.Fatalf("initial generation failed: %v", err)
		}
	}

	// Re-dispatch an event for an unchanged file (same mod time): it must be a no-op.
	written = written[:0]
	result, err := h.HandleEvent(ctx, fsnotify.Event{Name: changedFile, Op: fsnotify.Write})
	if err != nil {
		t.Fatalf("unchanged event handling failed: %v", err)
	}
	if result.GoFileWritten || len(written) != 0 {
		t.Fatalf("unchanged template was regenerated: %v", written)
	}
}
