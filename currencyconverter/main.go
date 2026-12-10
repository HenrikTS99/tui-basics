package main

import (
	"fmt"
	"log"
	"strconv"

	"charm.land/huh/v2"
)

var (
	fromCurrency string
	toCurrency   string
	amount       string
)

func validateAmount(s string) error {
	if s == "" {
		return fmt.Errorf("please enter a number")
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return fmt.Errorf("enter a valid number")
	}
	if n <= 0 {
		return fmt.Errorf("amount must be greater than 0")
	}
	return nil
}

func main() {
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().Title("Choose base currency").Options(
				huh.NewOption("USD", "USD"),
				huh.NewOption("EUR", "EUR"),
				huh.NewOption("NOK", "NOK"),
			).Value(&fromCurrency),

			huh.NewSelect[string]().Title("Choose currency to convert into").Options(
				huh.NewOption("USD", "USD"),
				huh.NewOption("EUR", "EUR"),
				huh.NewOption("NOK", "NOK"),
			).Value(&toCurrency),

			huh.NewInput().
				Title("How much to convert?").
				Prompt("Amount: ").
				Value(&amount).
				Validate(validateAmount),
		),
	)
	if err := form.Run(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("You chose:", amount, fromCurrency, "->", toCurrency)
}
