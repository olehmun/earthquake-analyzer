// Package report формує самодостатній HTML-звіт.
package report

import (
	"bytes"
	_ "embed"
	"html/template"
	"time"

	"github.com/olehmun/earthquake-analyzer/analyzer"
	"github.com/olehmun/earthquake-analyzer/dataset"
)

//go:embed report.tmpl.html
var source string

var tmpl = template.Must(template.New("report").Parse(source))

// Row - значення та його позиція в наборі.
type Row struct {
	Pos   int
	Value float64
}

type view struct {
	Region, Source, Mode, Obtained, Created string
	Values                                  []Row
	Categories                              []analyzer.Category
	Repeats                                 []analyzer.Repeat
	Stats                                   analyzer.Statistics
}

// Render перевіряє набір, аналізує його та повертає HTML.
func Render(set dataset.Dataset, mode string, created time.Time) ([]byte, error) {
	series, err := set.Series()
	if err != nil {
		return nil, err
	}
	v := view{
		Region: set.Region, Source: set.Src, Mode: mode,
		Obtained: set.Time.Format(time.RFC3339), Created: created.Format(time.RFC3339),
		Categories: series.Categories(), Repeats: series.Repeats(), Stats: series.Statistics(),
	}
	for i, value := range set.Values {
		v.Values = append(v.Values, Row{Pos: i + 1, Value: value})
	}
	var out bytes.Buffer
	if err := tmpl.Execute(&out, v); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
