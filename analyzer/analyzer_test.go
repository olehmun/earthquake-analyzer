package analyzer

import (
	"math"
	"slices"
	"testing"
)

func TestSeries(t *testing.T) {
	tests := []struct {
		name       string
		values     []float64
		sum        float64
		min, max   float64
		average    float64
		categories []int
		repeats    []Repeat
		wantErr    bool
	}{
		{
			name:   "набір з повтором",
			values: []float64{2.0, 4.0, 4.0, 6.0, 8.0},
			sum:    24, min: 2, max: 8, average: 4.8,
			categories: []int{1, 2, 1, 1},
			repeats:    []Repeat{{Value: 4.0, Count: 2}},
		},
		{
			name:   "межі категорій без повторів",
			values: []float64{1.0, 3.9, 4.0, 5.9, 6.0, 7.9, 8.0, 9.5},
			sum:    46.2, min: 1, max: 9.5, average: 5.775,
			categories: []int{2, 2, 2, 2},
		},
		{
			name:   "кілька повторів",
			values: []float64{7.0, 3.0, 7.0, 3.0, 7.0},
			sum:    27, min: 3, max: 7, average: 5.4,
			categories: []int{2, 0, 3, 0},
			repeats:    []Repeat{{Value: 7.0, Count: 3}, {Value: 3.0, Count: 2}},
		},
		{name: "порожній набір", values: nil, wantErr: true},
		{name: "замало значень", values: []float64{2, 3, 4, 5}, wantErr: true},
		{name: "значення нижче діапазону", values: []float64{0.9, 2, 3, 4, 5}, wantErr: true},
		{name: "значення вище діапазону", values: []float64{2, 3, 4, 5, 9.6}, wantErr: true},
	}

	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			series, err := NewSeries("Вінниця", tt.values)
			if (err != nil) != tt.wantErr {
				t.Fatalf("помилка: очікувалась %v, отримано %v", tt.wantErr, err)
			}
			if tt.wantErr {
				return
			}

			st := series.Statistics()
			if st.Count != len(tt.values) || !near(st.Sum, tt.sum) || !near(st.Min, tt.min) ||
				!near(st.Max, tt.max) || !near(st.Average, tt.average) {
				t.Errorf("статистика: очікувалось sum=%v min=%v max=%v avg=%v, отримано %+v",
					tt.sum, tt.min, tt.max, tt.average, st)
			}

			var counts []int
			for _, c := range series.Categories() {
				counts = append(counts, c.Count)
			}
			if !slices.Equal(counts, tt.categories) {
				t.Errorf("категорії: очікувалось %v, отримано %v", tt.categories, counts)
			}

			if got := series.Repeats(); !slices.Equal(got, tt.repeats) {
				t.Errorf("повтори: очікувалось %v, отримано %v", tt.repeats, got)
			}
		})
	}
}
