// Package money provides an integer minor-unit Money type with a currency. Hand-written (PR-1).
package money

import (
	"errors"
	"strconv"
	"strings"
)

var (
	ErrUnknownCurrency = errors.New("Currency not found")
	ErrTooManyDecimals = errors.New("Too many decimals")
	ErrNoneDigit       = errors.New("Invalid amount")
)

type Money struct {
	Amount   int64
	Currency string
}

var CurrencyDecimalPlaces = map[string]int{
	"USD": 2,
	"TWD": 2,
	"JPY": 0,
	"HKD": 2,
}

func Parse(amount, currency string) (Money, error) {
	decimalPlaces, ok := CurrencyDecimalPlaces[currency]
	if !ok {
		return Money{}, ErrUnknownCurrency
	}

	amount, negative := strings.CutPrefix(amount, "-")

	// get integer and decimal part
	integer, decimal, _ := strings.Cut(amount, ".")

	// check decimal length
	if len(decimal) > decimalPlaces {
		return Money{}, ErrTooManyDecimals
	}

	// check integer and deciaml are all in 0-9
	for _, c := range integer {
		if !isDigit(c) {
			return Money{}, ErrNoneDigit
		}
	}
	for _, c := range decimal {
		if !isDigit(c) {
			return Money{}, ErrNoneDigit
		}
	}

	fullAmount := integer + decimal + strings.Repeat("0", decimalPlaces-len(decimal))

	// use parseint to convert string to int64
	amountInt, err := strconv.ParseInt(fullAmount, 10, 64)
	if err != nil {
		return Money{}, err
	}

	if negative {
		amountInt = -amountInt
	}

	return Money{
		Amount:   amountInt,
		Currency: currency,
	}, nil
}

func isDigit(c rune) bool {
	return c >= '0' && c <= '9'
}
