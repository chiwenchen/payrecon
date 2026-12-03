package money

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestString(t *testing.T) {
	tests := []struct {
		name string
		in   Money
		want string
	}{
		{name: "USD two decimals", in: Money{1234, "USD"}, want: "12.34 USD"},
		{name: "USD pad one digit", in: Money{5, "USD"}, want: "0.05 USD"},
		{name: "USD pad two digits", in: Money{50, "USD"}, want: "0.50 USD"},
		{name: "USD exactly one unit", in: Money{100, "USD"}, want: "1.00 USD"},
		{name: "USD zero", in: Money{0, "USD"}, want: "0.00 USD"},
		{name: "USD negative", in: Money{-1234, "USD"}, want: "-12.34 USD"},
		{name: "USD negative pad", in: Money{-5, "USD"}, want: "-0.05 USD"},
		{name: "USD negative pad two", in: Money{-50, "USD"}, want: "-0.50 USD"},
		{name: "TWD", in: Money{105, "TWD"}, want: "1.05 TWD"},
		{name: "HKD", in: Money{9999, "HKD"}, want: "99.99 HKD"},
		{name: "JPY no decimal point", in: Money{100, "JPY"}, want: "100 JPY"},
		{name: "JPY zero", in: Money{0, "JPY"}, want: "0 JPY"},
		{name: "JPY negative", in: Money{-7, "JPY"}, want: "-7 JPY"},
		{name: "USD max int64", in: Money{math.MaxInt64, "USD"}, want: "92233720368547758.07 USD"},
		{name: "USD min int64", in: Money{math.MinInt64, "USD"}, want: "-92233720368547758.08 USD"},
		{name: "unknown currency prints minor units", in: Money{5, "EUR"}, want: "5 EUR"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.in.String(); got != tt.want {
				t.Fatalf("Money{%d, %q}.String() = %q, want %q", tt.in.Amount, tt.in.Currency, got, tt.want)
			}
		})
	}
}

// Money must satisfy fmt.Stringer so fmt verbs use String().
func TestStringUsedByFmt(t *testing.T) {
	var _ fmt.Stringer = Money{}

	m := Money{-5, "USD"}
	for _, verb := range []string{"%v", "%s"} {
		if got := fmt.Sprintf(verb, m); got != "-0.05 USD" {
			t.Fatalf("Sprintf(%q, m) = %q, want %q", verb, got, "-0.05 USD")
		}
	}
	if got := fmt.Sprint(m); got != "-0.05 USD" {
		t.Fatalf("Sprint(m) = %q, want %q", got, "-0.05 USD")
	}
}

// The number part of String() must parse back to the same Money.
func TestStringRoundTripsThroughParse(t *testing.T) {
	inputs := []Money{
		{1234, "USD"}, {5, "USD"}, {0, "USD"}, {-1234, "USD"}, {-5, "USD"},
		{105, "TWD"}, {9999, "HKD"}, {100, "JPY"}, {-7, "JPY"},
		{math.MaxInt64, "USD"}, {math.MaxInt64, "JPY"},
	}

	for _, in := range inputs {
		t.Run(in.String(), func(t *testing.T) {
			number, currency, ok := strings.Cut(in.String(), " ")
			if !ok {
				t.Fatalf("String() = %q, want \"<number> <currency>\"", in.String())
			}
			got, err := Parse(number, currency)
			if err != nil {
				t.Fatalf("Parse(%q, %q) unexpected error: %v", number, currency, err)
			}
			if got != in {
				t.Fatalf("Parse(String()) = %+v, want %+v", got, in)
			}
		})
	}
}
