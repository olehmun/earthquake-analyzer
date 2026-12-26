// Package dataset зберігає та читає набір магнітуд у форматі JSON.
package dataset

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/olehmun/earthquake-analyzer/analyzer"
)

const (
	Version         = 1
	Variant         = 7
	SourceGenerator = "generator"
	MaxBytes        = 1 << 20
	MaxRegion       = 100
)

// Dataset - набір первинних даних, який записується у файл.
type Dataset struct {
	Ver    int       `json:"ver"`
	Var    int       `json:"var"`
	Region string    `json:"region"`
	Src    string    `json:"src"`
	Time   time.Time `json:"time"`
	Seed   *int64    `json:"seed,omitempty"`
	Values []float64 `json:"values"`
}

// Series перевіряє набір і створює предметний тип для аналізу.
func (d Dataset) Series() (analyzer.Series, error) {
	var none analyzer.Series
	switch {
	case d.Ver != Version:
		return none, fmt.Errorf("непідтримувана версія схеми %d", d.Ver)
	case d.Var != Variant:
		return none, fmt.Errorf("чужий варіант %d", d.Var)
	case strings.TrimSpace(d.Region) == "":
		return none, errors.New("порожній регіон")
	case utf8.RuneCountInString(d.Region) > MaxRegion:
		return none, errors.New("задовга назва регіону")
	case d.Src != SourceGenerator:
		return none, fmt.Errorf("невідоме джерело %q", d.Src)
	case d.Time.IsZero():
		return none, errors.New("не вказано час отримання")
	}
	return analyzer.NewSeries(d.Region, d.Values)
}

// Encode перетворює набір на JSON.
func Encode(d Dataset) ([]byte, error) {
	if _, err := d.Series(); err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// Decode читає рівно один JSON-документ обсягом до 1 MiB.
func Decode(r io.Reader) (Dataset, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return Dataset{}, err
	}
	if len(data) > MaxBytes {
		return Dataset{}, errors.New("файл більший за 1 MiB")
	}

	var d Dataset
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return Dataset{}, fmt.Errorf("некоректний JSON: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return Dataset{}, errors.New("після JSON є зайві дані")
	}
	if _, err := d.Series(); err != nil {
		return Dataset{}, err
	}
	return d, nil
}

// Load читає набір із файла.
func Load(path string) (Dataset, error) {
	f, err := os.Open(path)
	if err != nil {
		return Dataset{}, err
	}
	defer f.Close()
	return Decode(f)
}

// WriteNew створює новий файл і не замінює наявний.
func WriteNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(data)
	closeErr := f.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}
