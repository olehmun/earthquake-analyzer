// Package analyzer аналізує магнітуди землетрусів.
package analyzer

import "fmt"

// Magnitude - магнітуда одного землетрусу.
type Magnitude float64

const (
	MinCount = 5
	MaxCount = 100

	MinMagnitude Magnitude = 1.0
	MaxMagnitude Magnitude = 9.5
)

// Series - перевірений набір магнітуд для одного регіону.
type Series struct {
	region string
	values []Magnitude
}

// Statistics - зведені числові показники.
type Statistics struct {
	Count         int
	Sum, Min, Max float64
	Average       float64
}

// Category - кількість значень в одній категорії.
type Category struct {
	Name  string
	Count int
}

// Repeat - значення, що трапляється більше одного разу.
type Repeat struct {
	Value Magnitude
	Count int
}

// NewSeries перевіряє дані та створює набір.
func NewSeries(region string, raw []float64) (Series, error) {
	if region == "" {
		return Series{}, fmt.Errorf("порожня назва регіону")
	}
	if len(raw) < MinCount || len(raw) > MaxCount {
		return Series{}, fmt.Errorf("кількість значень %d поза межами %d-%d", len(raw), MinCount, MaxCount)
	}
	values := make([]Magnitude, len(raw))
	for i, v := range raw {
		m := Magnitude(v)
		if !(m >= MinMagnitude && m <= MaxMagnitude) {
			return Series{}, fmt.Errorf("магнітуда %v поза діапазоном", v)
		}
		values[i] = m
	}
	return Series{region: region, values: values}, nil
}

// Statistics рахує суму, мінімум, максимум і середнє.
func (s Series) Statistics() Statistics {
	if len(s.values) == 0 {
		return Statistics{}
	}
	first := float64(s.values[0])
	st := Statistics{Count: len(s.values), Min: first, Max: first}
	for _, m := range s.values {
		v := float64(m)
		st.Sum += v
		st.Min = min(st.Min, v)
		st.Max = max(st.Max, v)
	}
	st.Average = st.Sum / float64(st.Count)
	return st
}

// Categories повертає категорії у сталому порядку.
func (s Series) Categories() []Category {
	result := []Category{{Name: "слабкий"}, {Name: "середній"}, {Name: "сильний"}, {Name: "дуже сильний"}}
	for _, m := range s.values {
		switch {
		case m < 4.0:
			result[0].Count++
		case m < 6.0:
			result[1].Count++
		case m < 8.0:
			result[2].Count++
		default:
			result[3].Count++
		}
	}
	return result
}

// Repeats повертає повтори в порядку першої появи.
func (s Series) Repeats() []Repeat {
	freq := make(map[Magnitude]int)
	for _, m := range s.values {
		freq[m]++
	}
	var result []Repeat
	for _, m := range s.values {
		if freq[m] > 1 {
			result = append(result, Repeat{Value: m, Count: freq[m]})
			freq[m] = 0
		}
	}
	return result
}
