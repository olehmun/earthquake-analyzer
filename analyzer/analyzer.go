package analyzer

import "fmt"

type Magnitude float64

type MagnitudeCategory int

const (
	CategoryWeak MagnitudeCategory = iota + 1
	CategoryModerate
	CategoryStrong
	CategoryVeryStrong
)

func (c MagnitudeCategory) String() string {
	switch c {
	case CategoryWeak:
		return "слабкий"
	case CategoryModerate:
		return "помірний"
	case CategoryStrong:
		return "сильний"
	case CategoryVeryStrong:
		return "дуже сильний"
	default:
		return "невідома категорія"
	}
}

func (m Magnitude) Category() MagnitudeCategory {
	switch {
	case m < 4.0:
		return CategoryWeak
	case m < 6.0:
		return CategoryModerate
	case m < 8.0:
		return CategoryStrong
	default:
		return CategoryVeryStrong
	}
}

const (
	MinCount = 5
	MaxCount = 100

	MinMagnitude Magnitude = 1.0
	MaxMagnitude Magnitude = 9.5
)

type Series struct {
	region string
	values []Magnitude
}

type Statistics struct {
	Count         int
	Sum, Min, Max float64
	Average       float64
}

type Category struct {
	Category MagnitudeCategory
	Count    int
}

type Repeat struct {
	Value Magnitude
	Count int
}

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

func (s Series) Categories() []Category {
	result := []Category{
		{Category: CategoryWeak},
		{Category: CategoryModerate},
		{Category: CategoryStrong},
		{Category: CategoryVeryStrong},
	}
	for _, m := range s.values {
		switch m.Category() {
		case CategoryWeak:
			result[0].Count++
		case CategoryModerate:
			result[1].Count++
		case CategoryStrong:
			result[2].Count++
		case CategoryVeryStrong:
			result[3].Count++
		}
	}
	return result
}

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
