package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Rates map[string]float32
type Data struct {
	Base  string    `json:"base"`
	Date  time.Time `json:"date"`
	Rates Rates     `json:"rates"`
}

func throwError(message string, args ...string) {
	fmt.Println(message, args)
	os.Exit(1)
}

func main() {
	args := os.Args[1:]

	if len(args) > 2 {
		throwError("Invalid arguments number. Try: ./convert {amount} {currency}")
	}

	var rawAmount string = args[0]
	var givenCurrency string = args[1]

	amount, err := strconv.ParseFloat(rawAmount, 32)
	if err != nil {
		throwError("Invalid amount: ", "it looks your parameter isn't a valid number.")
	}

	if givenCurrency == "" {
		throwError("Invalid currency: provide one of the available currencies.")
	}
	givenCurrency = strings.ToUpper(givenCurrency)

	file, err := os.ReadFile("rates.json")
	if err != nil {
		throwError("Could not read rates file.")
	}

	var ratesData Data
	if err = json.Unmarshal(file, &ratesData); err != nil {
		throwError("Something went wrong while parsing rates file.")
	}

	rate, ok := ratesData.Rates[givenCurrency]
	if !ok {
		availableCurrencies := slices.Collect(maps.Keys(ratesData.Rates))
		throwError("Currency not available, try one of these: ", strings.Join(availableCurrencies, ", "))
	}

	convertedAmount := float32(amount) * rate

	fmt.Printf("%.2f BRL is equal to %.2f %s.", amount, convertedAmount, givenCurrency)
	fmt.Println()
	os.Exit(0)
}
