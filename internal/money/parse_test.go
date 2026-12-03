package money

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name     string
		amount   string
		currency string
		want     int64
		wantErr  error // sentinel to match with errors.Is; nil means success
		anyErr   bool  // true when any non-nil error is acceptable
	}{
		// happy path
		{name: "USD two decimals", amount: "12.34", currency: "USD", want: 1234},
		{name: "USD one decimal padded", amount: "0.3", currency: "USD", want: 30},
		{name: "USD trailing zero", amount: "0.30", currency: "USD", want: 30},
		{name: "USD integer only", amount: "100", currency: "USD", want: 10000},
		{name: "USD zero", amount: "0", currency: "USD", want: 0},
		{name: "USD leading zeros", amount: "007.50", currency: "USD", want: 750},
		{name: "USD negative", amount: "-12.34", currency: "USD", want: -1234},
		{name: "TWD two decimals", amount: "1.05", currency: "TWD", want: 105},
		{name: "HKD two decimals", amount: "99.99", currency: "HKD", want: 9999},
		{name: "JPY integer", amount: "100", currency: "JPY", want: 100},
		{name: "USD max int64", amount: "92233720368547758.07", currency: "USD", want: 9223372036854775807},

		// decimal places
		{name: "USD too many decimals", amount: "1.234", currency: "USD", wantErr: ErrTooManyDecimals},
		{name: "JPY any decimal rejected", amount: "1.5", currency: "JPY", wantErr: ErrTooManyDecimals},

		// currency
		{name: "unknown currency", amount: "1.00", currency: "EUR", wantErr: ErrUnknownCurrency},
		{name: "lowercase currency", amount: "1.00", currency: "usd", wantErr: ErrUnknownCurrency},

		// malformed input
		{name: "letters", amount: "12a.34", currency: "USD", wantErr: ErrNoneDigit},
		{name: "letters in decimal", amount: "12.3x", currency: "USD", wantErr: ErrNoneDigit},
		{name: "plus sign", amount: "+12.34", currency: "USD", wantErr: ErrNoneDigit},
		{name: "double minus", amount: "--1", currency: "USD", wantErr: ErrNoneDigit},
		{name: "whitespace", amount: " 1.00", currency: "USD", wantErr: ErrNoneDigit},
		{name: "comma separator", amount: "1,000.00", currency: "USD", wantErr: ErrNoneDigit},
		{name: "two dots", amount: "1.2.3", currency: "USD", anyErr: true},
		{name: "empty string", amount: "", currency: "USD", anyErr: true},
		{name: "only dot", amount: ".", currency: "USD", anyErr: true},
		{name: "only minus", amount: "-", currency: "USD", anyErr: true},

		// overflow
		{name: "USD overflow", amount: "92233720368547758.08", currency: "USD", anyErr: true},
		{name: "JPY overflow", amount: "99999999999999999999", currency: "JPY", anyErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.amount, tt.currency)

			expectErr := tt.wantErr != nil || tt.anyErr
			if expectErr {
				if err == nil {
					t.Fatalf("Parse(%q, %q) = %+v, want error", tt.amount, tt.currency, got)
				}
				if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
					t.Fatalf("Parse(%q, %q) error = %v, want %v", tt.amount, tt.currency, err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("Parse(%q, %q) unexpected error: %v", tt.amount, tt.currency, err)
			}
			want := Money{Amount: tt.want, Currency: tt.currency}
			if got != want {
				t.Fatalf("Parse(%q, %q) = %+v, want %+v", tt.amount, tt.currency, got, want)
			}
		})
	}
}

// PR-1 verify item: Parse("0.1") + Parse("0.2") == Parse("0.30").
// Add is not implemented yet, so the minor-unit amounts are summed directly.
func TestParseNoFloatingPointError(t *testing.T) {
	a := mustParse(t, "0.1", "USD")
	b := mustParse(t, "0.2", "USD")
	want := mustParse(t, "0.30", "USD")

	if a.Amount+b.Amount != want.Amount {
		t.Fatalf("0.1 + 0.2 = %d, want %d", a.Amount+b.Amount, want.Amount)
	}
}

// The error message must quote the original input, including the leading
// minus sign, so a bad CSV cell can be found from the error alone.
func TestParseErrorMessageKeepsMinusSign(t *testing.T) {
	tests := []struct {
		name   string
		amount string
	}{
		{name: "only minus", amount: "-"},
		{name: "minus then dot", amount: "-.5"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.amount, "USD")
			if err == nil {
				t.Fatalf("Parse(%q, %q) error = nil, want error", tt.amount, "USD")
			}
			if !errors.Is(err, ErrNoneDigit) {
				t.Fatalf("Parse(%q, %q) error = %v, want errors.Is ErrNoneDigit", tt.amount, "USD", err)
			}
			wantInMsg := strconv.Quote(tt.amount)
			if !strings.Contains(err.Error(), wantInMsg) {
				t.Fatalf("Parse(%q, %q) error = %q, want it to contain %s", tt.amount, "USD", err.Error(), wantInMsg)
			}
		})
	}
}

func mustParse(t *testing.T, amount, currency string) Money {
	t.Helper()
	m, err := Parse(amount, currency)
	if err != nil {
		t.Fatalf("Parse(%q, %q) unexpected error: %v", amount, currency, err)
	}
	return m
}
