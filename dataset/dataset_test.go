package dataset

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const valid = `{"ver":1,"var":7,"region":"Вінниця","src":"generator",` +
	`"time":"2026-12-27T12:00:00+02:00","seed":0,"values":[2,4,4,6,8]}`

func TestDecode(t *testing.T) {
	change := func(old, new string) string { return strings.Replace(valid, old, new, 1) }
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"коректний", valid, false},
		{"порожній файл", "", true},
		{"зламаний JSON", "{", true},
		{"зайве поле", change(`"ver":1`, `"ver":1,"x":1`), true},
		{"другий документ", valid + "{}", true},
		{"чужа версія", change(`"ver":1`, `"ver":2`), true},
		{"чужий варіант", change(`"var":7`, `"var":1`), true},
		{"поганий час", change("2026-12-27T12:00:00+02:00", "вчора"), true},
		{"поза діапазоном", change("8]", "15]"), true},
		{"замало значень", change("[2,4,4,6,8]", "[2,4]"), true},
		{"понад 1 MiB", valid + strings.Repeat(" ", MaxBytes), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Decode(strings.NewReader(tt.input))
			if (err != nil) != tt.wantErr {
				t.Errorf("очікувалась помилка: %v, отримано: %v", tt.wantErr, err)
			}
		})
	}
}

func TestSaveAndLoad(t *testing.T) {
	seed := int64(42)
	want := Dataset{
		Ver: Version, Var: Variant, Region: "Вінниця", Src: SourceGenerator,
		Time: time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC),
		Seed: &seed, Values: []float64{4.7, 2.6, 4.7, 6.3, 8.1},
	}
	data, err := Encode(want)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "set.json")
	if err := WriteNew(path, data); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.Values, want.Values) || !got.Time.Equal(want.Time) || *got.Seed != seed {
		t.Errorf("очікувалось %+v, отримано %+v", want, got)
	}

	if err := WriteNew(path, []byte("інше")); err == nil {
		t.Error("наявний файл перезаписано")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, data) {
		t.Error("вміст файла змінився")
	}
}
