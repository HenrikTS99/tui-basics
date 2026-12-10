package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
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

func main() {
	var fromCurrency, toCurrency, amount string
	currencies := []string{"USD", "EUR", "NOK", "JPY"}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Choose base currency").
				Options(huh.NewOptions(currencies...)...).
				Value(&fromCurrency),

			huh.NewSelect[string]().
				Title("Choose currency to convert into").
				Options(huh.NewOptions(currencies...)...).
				Value(&toCurrency),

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

	n, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		log.Fatal(err)
	}

	result, err := convert(n, fromCurrency, toCurrency)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%.2f %s = %.2f %s\n", n, fromCurrency, result, toCurrency)
}
