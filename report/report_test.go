package report

import (
	"strings"
	"testing"
	"time"

	"github.com/olehmun/earthquake-analyzer/dataset"
)

func TestRender(t *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	set := dataset.Dataset{
		Ver: dataset.Version, Var: dataset.Variant, Src: dataset.SourceGenerator, Time: now,
		Region: "<script>alert(1)</script>", Values: []float64{1, 2, 3, 4, 5},
	}
	out, err := Render(set, "offline", now)
	if err != nil {
		t.Fatal(err)
	}
	html := string(out)
	if strings.Contains(html, "<script>") {
		t.Error("текст користувача не екрановано")
	}
	for _, want := range []string{"&lt;script&gt;", "Повторів немає", "дуже сильний</td><td>0", "3.00"} {
		if !strings.Contains(html, want) {
			t.Errorf("у звіті немає %q", want)
		}
	}
}
