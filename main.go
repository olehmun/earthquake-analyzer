package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/earthquakes"
	"github.com/olehmun/earthquake-analyzer/analyzer"
)

const (
	appName    = "earthquake-analyzer"
	version    = "1.0.0"
	maxSubject = 100

	exitOK    = 0
	exitData  = 1
	exitUsage = 2
)

const helpText = appName + ` - варіант №7 "Землетруси"

Команди:
  analyze --count N --subject НАЗВА [--seed S]   аналіз магнітуд
  help                                           довідка
  version                                        версія програми
`

const analyzeHelp = appName + ` - варіант №7 "Землетруси"

Використання: analyze --count N --subject НАЗВА [--seed S]
  --count    кількість значень, від 5 до 100 (обов'язковий)
  --subject  назва регіону, до 100 символів (обов'язковий)
  --seed     число для відтворюваної генерації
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

	printReport(region, values, series)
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

// fail виводить помилку в stderr і повертає код.
func fail(code int, format string, a ...any) int {
	fmt.Fprintf(os.Stderr, "Помилка: "+format+"\n", a...)
	return code
}
