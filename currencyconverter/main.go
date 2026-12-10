package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"charm.land/huh/v2"
)

type rateResponse struct {
	Base  string
	Quote string
	Rate  float64
}

func convert(amount float64, from, to string) (float64, error) {
	if from == to {
		return amount, nil
	}

	url := fmt.Sprintf("https://api.frankfurter.dev/v2/rate/%s/%s", from, to)

	client := &http.Client{Timeout: 10 * time.Second}

	res, err := client.Get(url)
	if err != nil {
		return 0, err
	}
	// close response body to prevent memory leaks
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("api error: %s", res.Status)
	}

	var data rateResponse
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return 0, err
	}

	if data.Rate == 0 {
		return 0, fmt.Errorf("no rate returned for %s/%s", from, to)
	}

	return data.Rate * amount, nil
}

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

func validateCurrencyCode(s string) error {
	s = strings.TrimSpace(s)
	if len(s) != 3 {
		return fmt.Errorf("use a 3-letter code")
	}
	return nil
}

func main() {
	var fromCurrency, toCurrency, customFrom, customTo, amount string
	currencies := []string{"USD", "EUR", "NOK", "JPY"}

	currencyOptions := append(huh.NewOptions(currencies...), huh.
		NewOption("Other...", "__other__"))

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Choose base currency").
				Options(currencyOptions...).
				Value(&fromCurrency),

			huh.NewSelect[string]().
				Title("Choose currency to convert into").
				Options(currencyOptions...).
				Value(&toCurrency),
		),

		huh.NewGroup(
			huh.NewInput().
				Title("Enter base currency code").
				Placeholder("GBP").
				Value(&customFrom).
				Validate(validateCurrencyCode),
		).WithHideFunc(func() bool { return fromCurrency != "__other__" }),

		huh.NewGroup(
			huh.NewInput().
				Title("Enter target currency code").
				Placeholder("SEK").
				Value(&customTo).
				Validate(validateCurrencyCode),
		).WithHideFunc(func() bool { return toCurrency != "__other__" }),

		huh.NewGroup(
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

	from := fromCurrency
	if from == "__other__" {
		from = strings.ToUpper(strings.TrimSpace(customFrom))
	}

	to := toCurrency
	if to == "__other__" {
		to = strings.ToUpper(strings.TrimSpace(customTo))
	}

	n, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		log.Fatal(err)
	}

	result, err := convert(n, from, to)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%.2f %s = %.2f %s\n", n, from, result, to)
}
