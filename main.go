package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/earthquakes"
)

func main() {

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("Введіть кількість землетрусів: ")
	scanner.Scan()
	count, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil || count < 5 || count > 100 {
		fmt.Println("Помилка: потрібне число від 5 до 100")
		return
	}

	fmt.Print("Введіть назву міста: ")
	scanner.Scan()
	city := strings.TrimSpace(scanner.Text())
	if city == "" {
		fmt.Println("Помилка: немає назви")
		return
	}

	values, err := earthquakes.Generate(count, city)
	if err != nil {
		fmt.Println("Помилка генерації:", err)
		return
	}
	if len(values) != count {
		fmt.Println("Помилка: неправильна кількість")
		return
	}

	for _, v := range values {
		if v < 1.0 || v > 9.5 {
			fmt.Println("Помилка: значення поза ренжою:", v)
			return
		}
	}
	fmt.Println("Варіант №7 Землетруси")

	fmt.Println(city)

	fmt.Println(count, "Землетрусів")

	fmt.Println(values, "Магнітуди")

	sum := 0.0
	min := values[0]
	max := values[0]

	for _, g := range values {
		sum += g
		if g < min {
			min = g
		}
		if g > max {
			max = g
		}
	}

	average := sum / float64(len(values))

	fmt.Printf("Сума: %.2f\n", sum)
	fmt.Printf("Мінімум: %.1f\n", min)
	fmt.Printf("Максимум: %.1f\n", max)
	fmt.Printf("Середнє: %.2f\n", average)

	categories := map[string]int{}

	for _, v := range values {
		switch {
		case v < 4.0:
			categories["слабкий"]++
		case v < 6.0:
			categories["середній"]++
		case v < 8.0:
			categories["сильний"]++
		default:
			categories["дуже сильний"]++
		}
	}

	fmt.Println("Категорії:")
	for _, name := range []string{"слабкий", "середній", "сильний", "дуже сильний"} {
		fmt.Println(name, "-", categories[name])

	}
	fmt.Println("Повтори (цикли):")
	found := false
	for i := 0; i < len(values); i++ {
		seen := false
		for k := 0; k < i; k++ {
			if values[k] == values[i] {
				seen = true
				break
			}
		}
		if seen {
			continue
		}

		n := 0
		for j := i; j < len(values); j++ {
			if values[j] == values[i] {
				n++
			}
		}
		if n > 1 {
			fmt.Println(values[i], "-", n)
			found = true
		}
	}
	if !found {
		fmt.Println("Повторів немає")
	}

	fmt.Println("Повтори (map):")
	freq := map[float64]int{}
	for _, v := range values {
		freq[v]++
	}
	found2 := false
	for _, v := range values {
		if freq[v] > 1 {
			fmt.Println(v, "-", freq[v])
			freq[v] = 0
			found2 = true
		}
	}
	if !found2 {
		fmt.Println("Повторів немає")
	}

}
