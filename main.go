package main

import (
	"errors"

	"flag"

	"fmt"

	"encoding/json"

	"io"

	"os"

	"path/filepath"

	"strings"

	"time"

	"unicode/utf8"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/earthquakes"

	"github.com/olehmun/earthquake-analyzer/analyzer"

	"github.com/olehmun/earthquake-analyzer/dataset"

	"github.com/olehmun/earthquake-analyzer/report"
)

const (
	appName = "earthquake-analyzer"

	version = "1.0.0"

	maxSubject = 100

	exitOK = 0

	exitData = 1

	exitUsage = 2
)

const helpText = appName + ` - варіант №7 "Землетруси"



Команди:

analyze [прапорці] аналіз магнітуд (див. analyze -h)
export-events [прапорці]  експорт подій у JSON (див. export-events -h)
help довідка

version версія програми

`

const analyzeHelp = appName + ` - варіант №7 "Землетруси"



Режим online (типовий):

analyze --count N --subject НАЗВА [--seed S] [--save ФАЙЛ] [--report ФАЙЛ]

Режим offline:

analyze --mode offline [--input ФАЙЛ] [--report ФАЙЛ]



--mode online або offline

--count кількість значень, від 5 до 100

--subject назва регіону, до 100 символів

--seed число для відтворюваної генерації

--save новий JSON-файл (наявний не перезаписується)

--input вхідний JSON-файл, типово dataset.json

--report новий HTML-звіт (наявний не перезаписується)

`

func main() {

	os.Exit(run(os.Args[1:]))

}

// run вибирає підкоманду та повертає код завершення.
func run(args []string) int {

	if len(args) > 0 && args[0] == "--" {

		args = args[1:]

	}

	if len(args) == 0 {

		return fail(exitUsage, "не вказано команду, використайте help")

	}

	switch args[0] {

	case "analyze":

		return runAnalyze(args[1:])
	case "export-events":
		return runExportEvents(args[1:])

	case "help", "version":

		if len(args) > 1 {

			return fail(exitUsage, "команда %s не приймає параметрів", args[0])

		}

		if args[0] == "help" {

			fmt.Print(helpText)

		} else {

			fmt.Println(appName, version)

		}

		return exitOK

	default:

		return fail(exitUsage, "невідома команда %q", args[0])

	}

}

// runAnalyze перевіряє прапорці, генерує та аналізує дані.

func runAnalyze(args []string) int {

	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)

	fs.SetOutput(io.Discard)

	count := fs.Int("count", 0, "")

	subject := fs.String("subject", "", "")

	seed := fs.Int64("seed", 0, "")

	mode := fs.String("mode", "online", "")

	save := fs.String("save", "", "")

	input := fs.String("input", "dataset.json", "")

	html := fs.String("report", "", "")

	if err := fs.Parse(args); err != nil {

		if errors.Is(err, flag.ErrHelp) {

			fmt.Print(analyzeHelp)

			return exitOK

		}

		return fail(exitUsage, "%v", err)

	}

	if fs.NArg() > 0 {

		return fail(exitUsage, "зайві аргументи: %q", fs.Args())

	}

	passed := map[string]bool{}

	fs.Visit(func(f *flag.Flag) { passed[f.Name] = true })

	if passed["report"] && *html == "" {

		return fail(exitUsage, "--report порожній")

	}

	switch *mode {

	case "offline":

		for _, name := range []string{"count", "subject", "seed", "save"} {

			if passed[name] {

				return fail(exitUsage, "--%s заборонений у режимі offline", name)

			}

		}

		if *input == "" {

			return fail(exitUsage, "--input порожній")

		}

		return runOffline(*input, *html)

	case "online":

		if passed["input"] {

			return fail(exitUsage, "--input заборонений у режимі online")

		}

		if passed["save"] && *save == "" {

			return fail(exitUsage, "--save порожній")

		}

		if passed["save"] && passed["report"] && samePath(*save, *html) {

			return fail(exitUsage, "--save і --report не можуть вказувати на один файл")

		}

	default:

		return fail(exitUsage, "невідомий режим %q", *mode)

	}

	if !passed["count"] || !passed["subject"] {

		return fail(exitUsage, "потрібні прапорці --count і --subject")

	}

	if *count < analyzer.MinCount || *count > analyzer.MaxCount {

		return fail(exitUsage, "--count має бути від %d до %d", analyzer.MinCount, analyzer.MaxCount)

	}

	region := strings.TrimSpace(*subject)

	if region == "" {

		return fail(exitUsage, "--subject порожній")

	}

	if utf8.RuneCountInString(region) > maxSubject {

		return fail(exitUsage, "--subject довший за %d символів", maxSubject)

	}

	var values []float64

	var err error

	if passed["seed"] {

		values, err = earthquakes.GenerateWithSeed(*count, region, *seed)

	} else {

		values, err = earthquakes.Generate(*count, region)

	}

	if err != nil {

		return fail(exitData, "генерація: %v", err)

	}

	if len(values) != *count {

		return fail(exitData, "отримано %d значень замість %d", len(values), *count)

	}

	series, err := analyzer.NewSeries(region, values)

	if err != nil {

		return fail(exitData, "аналіз: %v", err)

	}

	set := dataset.Dataset{

		Ver: dataset.Version, Var: dataset.Variant, Region: region,

		Src: dataset.SourceGenerator, Time: time.Now().Truncate(time.Second),

		Values: values,
	}

	if passed["seed"] {

		set.Seed = seed

	}

	// Обидва файли готуються повністю ще до запису.

	var data, page []byte

	if passed["save"] {

		if data, err = dataset.Encode(set); err != nil {

			return fail(exitData, "JSON: %v", err)

		}

	}

	if passed["report"] {

		if page, err = report.Render(set, "online", time.Now()); err != nil {

			return fail(exitData, "звіт: %v", err)

		}

	}

	printReport(region, values, series)

	if passed["save"] {

		if err := dataset.WriteNew(*save, data); err != nil {

			return fail(exitData, "запис: %v", err)

		}

		fmt.Println("Набір збережено:", *save)

	}

	if passed["report"] {

		if err := dataset.WriteNew(*html, page); err != nil {

			if passed["save"] {

				return fail(exitData, "запис звіту: %v (JSON уже створено: %s)", err, *save)

			}

			return fail(exitData, "запис звіту: %v", err)

		}

		fmt.Println("Звіт збережено:", *html)

	}

	return exitOK

}

// samePath перевіряє, чи два шляхи вказують на один файл.

func samePath(a, b string) bool {

	x, errX := filepath.Abs(a)

	y, errY := filepath.Abs(b)

	return errX == nil && errY == nil && strings.EqualFold(x, y)

}

// runOffline аналізує збережений набір без виклику генератора.

func runOffline(input, html string) int {

	set, err := dataset.Load(input)

	if err != nil {

		return fail(exitData, "читання %s: %v", input, err)

	}

	series, err := set.Series()

	if err != nil {

		return fail(exitData, "аналіз: %v", err)

	}

	var page []byte

	if html != "" {

		if page, err = report.Render(set, "offline", time.Now()); err != nil {

			return fail(exitData, "звіт: %v", err)

		}

	}

	fmt.Println("Режим: offline, джерело:", set.Src, "отримано:", set.Time.Format(time.RFC3339))

	printReport(set.Region, set.Values, series)

	if html != "" {

		if err := dataset.WriteNew(html, page); err != nil {

			return fail(exitData, "запис звіту: %v", err)

		}

		fmt.Println("Звіт збережено:", html)

	}

	return exitOK

}

// printReport виводить результат аналізу в stdout.

func printReport(region string, values []float64, series analyzer.Series) {

	st := series.Statistics()

	fmt.Println("Варіант №7 Землетруси")

	fmt.Println("Регіон:", region)

	fmt.Println("Магнітуди:", values)

	fmt.Printf("Кількість: %d\nСума: %.2f\nМінімум: %.1f\nМаксимум: %.1f\nСереднє: %.2f\n",

		st.Count, st.Sum, st.Min, st.Max, st.Average)

	fmt.Println("Категорії:")

	for _, c := range series.Categories() {

		fmt.Printf("%s - %d\n", c.Category, c.Count)

	}

	fmt.Println("Повтори:")

	repeats := series.Repeats()

	if len(repeats) == 0 {

		fmt.Println("Повторів немає")

	}

	for _, r := range repeats {

		fmt.Printf("%.1f - %d\n", r.Value, r.Count)

	}

}

func fail(code int, format string, a ...any) int {

	fmt.Fprintf(os.Stderr, "Помилка: "+format+"\n", a...)

	return code
}

const exportHelp = appName + ` - експорт подій у JSON

Використання:
  export-events --input ФАЙЛ --output ФАЙЛ
  export-events ВХІДНИЙ_ФАЙЛ ВИХІДНИЙ_ФАЙЛ

  --input   вхідний JSON-файл набору
  --output  новий вихідний JSON-файл (наявний не перезаписується)
`

type exportedEvent struct {
	Number    int     `json:"number"`
	Magnitude float64 `json:"magnitude"`
	Category  string  `json:"category"`
}

func runExportEvents(args []string) int {
	fs := flag.NewFlagSet("export-events", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	input := fs.String("input", "", "")
	output := fs.String("output", "", "")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Print(exportHelp)
			return exitOK
		}
		return fail(exitUsage, "%v", err)
	}

	passed := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { passed[f.Name] = true })

	var inPath, outPath string
	if passed["input"] || passed["output"] {
		if fs.NArg() > 0 {
			return fail(exitUsage, "зайві аргументи: %q", fs.Args())
		}
		if !passed["input"] || !passed["output"] {
			return fail(exitUsage, "потрібні прапорці --input і --output")
		}
		inPath = *input
		outPath = *output
	} else {
		if fs.NArg() != 2 {
			return fail(exitUsage, "потрібні шляхи до вхідного й вихідного JSON-файлів")
		}
		inPath = fs.Arg(0)
		outPath = fs.Arg(1)
	}

	if strings.TrimSpace(inPath) == "" {
		return fail(exitUsage, "шлях до вхідного файлу порожній")
	}
	if strings.TrimSpace(outPath) == "" {
		return fail(exitUsage, "шлях до вихідного файлу порожній")
	}
	if samePath(inPath, outPath) {
		return fail(exitUsage, "вхідний і вихідний файли не можуть збігатися")
	}

	set, err := dataset.Load(inPath)
	if err != nil {
		return fail(exitData, "читання %s: %v", inPath, err)
	}
	if _, err := set.Series(); err != nil {
		return fail(exitData, "аналіз: %v", err)
	}

	events := make([]exportedEvent, 0, len(set.Values))
	for i, v := range set.Values {
		m := analyzer.Magnitude(v)
		events = append(events, exportedEvent{
			Number:    i + 1,
			Magnitude: v,
			Category:  m.Category().String(),
		})
	}

	data, err := json.MarshalIndent(events, "", "  ")
	if err != nil {
		return fail(exitData, "JSON: %v", err)
	}
	data = append(data, '\n')

	if err := dataset.WriteNew(outPath, data); err != nil {
		return fail(exitData, "запис: %v", err)
	}

	fmt.Println("Події збережено:", outPath)
	return exitOK
}
