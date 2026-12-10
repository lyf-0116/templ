package testhtml

import (
	"context"
	"strings"
	"testing"
	"time"
)

func benchmarkRows(n int) []Row {
	rows := make([]Row, n)
	for i := range rows {
		rows[i] = Row{
			Name:     "row-name",
			Note:     `note with "quotes" and <angle> brackets & ampersand`,
			Admin:    i%3 == 0,
			Editable: i%3 == 1,
		}
	}
	return rows
}

func BenchmarkTemplLargePageRender(b *testing.B) {
	component := LargePage(benchmarkRows(500))
	w := new(strings.Builder)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if err := component.Render(context.Background(), w); err != nil {
			b.Fatalf("failed to render: %v", err)
		}
		w.Reset()
	}
}

// TestLargePageRenderBudget guards the whole-page render budget: a 500-row
// page with conditional and special-character attributes must render in well
// under the 40ms target (60ms ceiling).
func TestLargePageRenderBudget(t *testing.T) {
	component := LargePage(benchmarkRows(500))
	w := new(strings.Builder)
	start := time.Now()
	if err := component.Render(context.Background(), w); err != nil {
		t.Fatalf("failed to render: %v", err)
	}
	elapsed := time.Since(start)
	if elapsed > 40*time.Millisecond {
		t.Fatalf("page render took %v, target is 40ms (60ms ceiling)", elapsed)
	}
	if w.Len() == 0 {
		t.Fatal("rendered page was empty")
	}
	t.Logf("rendered %d bytes in %v", w.Len(), elapsed)
}
