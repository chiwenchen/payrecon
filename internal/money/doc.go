// Package money provides an integer minor-unit Money type with a currency. Hand-written (PR-1).
package money

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

var (
	ErrUnknownCurrency  = errors.New("currency not found")
	ErrCurrencyMismatch = errors.New("currency mismatch")
	ErrTooManyDecimals  = errors.New("too many decimals")
	ErrNoneDigit        = errors.New("invalid amount")
	ErrOverflow         = errors.New("calculation overflow")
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

	absAmount, negative := strings.CutPrefix(amount, "-")

	// get integer and decimal part
	integer, decimal, _ := strings.Cut(absAmount, ".")

	// check decimal length
	if len(decimal) > decimalPlaces {
		return Money{}, ErrTooManyDecimals
	}

	if integer == "" {
		return Money{}, fmt.Errorf("parse %q %s: %w", amount, currency, ErrNoneDigit)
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

func Add(m1, m2 Money) (Money, error) {
	if m1.Currency != m2.Currency {
		return Money{}, fmt.Errorf("add %v and %v: %w", m1, m2, ErrCurrencyMismatch)
	}

	if m2.Amount > 0 && m1.Amount > math.MaxInt64-m2.Amount {
		return Money{}, fmt.Errorf("add %v and %v: %w", m1, m2, ErrOverflow)
	}

	if m2.Amount < 0 && m1.Amount < math.MinInt64-m2.Amount {
		return Money{}, fmt.Errorf("add %v and %v: %w", m1, m2, ErrOverflow)
	}

	return Money{
		Amount:   m1.Amount + m2.Amount,
		Currency: m1.Currency,
	}, nil
}

func Sub(m1, m2 Money) (Money, error) {
	if m1.Currency != m2.Currency {
		return Money{}, fmt.Errorf("sub %v and %v: %w", m1, m2, ErrCurrencyMismatch)
	}

	// m1 - m2 < MinInt64
	if m2.Amount > 0 && m1.Amount < math.MinInt64+m2.Amount {
		return Money{}, fmt.Errorf("sub %v and %v: %w", m1, m2, ErrOverflow)
	}

	// m1 - m2 > MaxInt64
	if m2.Amount < 0 && m1.Amount > math.MaxInt64+m2.Amount {
		return Money{}, fmt.Errorf("sub %v and %v: %w", m1, m2, ErrOverflow)
	}

	return Money{
		Amount:   m1.Amount - m2.Amount,
		Currency: m1.Currency,
	}, nil
}

func Neg(m Money) Money {
	return Money{
		Amount:   -m.Amount,
		Currency: m.Currency,
	}
}

func IsZero(m Money) bool {
	return m.Amount == 0
}

func (m Money) String() string {
	decimalPlaces := CurrencyDecimalPlaces[m.Currency]

	digits, negative := strings.CutPrefix(strconv.FormatInt(m.Amount, 10), "-")

	if decimalPlaces > 0 {
		if len(digits) <= decimalPlaces {
			digits = strings.Repeat("0", decimalPlaces-len(digits)+1) + digits
		}
		cut := len(digits) - decimalPlaces
		digits = digits[:cut] + "." + digits[cut:]
	}

	if negative {
		digits = "-" + digits
	}

	return digits + " " + m.Currency
}

func isDigit(c rune) bool {
	return c >= '0' && c <= '9'
}
