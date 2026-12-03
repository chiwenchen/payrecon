package money

import (
	"errors"
	"math"
	"testing"
)

func usd(a int64) Money { return Money{Amount: a, Currency: "USD"} }
func twd(a int64) Money { return Money{Amount: a, Currency: "TWD"} }

type binaryOpCase struct {
	name    string
	a, b    Money
	want    Money
	wantErr error // sentinel matched with errors.Is; nil means success
	anyErr  bool  // true when any non-nil error is acceptable
}

func runBinaryOp(t *testing.T, opName string, op func(Money, Money) (Money, error), tests []binaryOpCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := op(tt.a, tt.b)

			if tt.wantErr != nil || tt.anyErr {
				if err == nil {
					t.Fatalf("%s(%+v, %+v) = %+v, want error", opName, tt.a, tt.b, got)
				}
				if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
					t.Fatalf("%s(%+v, %+v) error = %v, want %v", opName, tt.a, tt.b, err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("%s(%+v, %+v) unexpected error: %v", opName, tt.a, tt.b, err)
			}
			if got != tt.want {
				t.Fatalf("%s(%+v, %+v) = %+v, want %+v", opName, tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestAdd(t *testing.T) {
	runBinaryOp(t, "Add", Add, []binaryOpCase{
		{name: "positive", a: usd(1234), b: usd(66), want: usd(1300)},
		{name: "with negative", a: usd(100), b: usd(-250), want: usd(-150)},
		{name: "both negative", a: usd(-100), b: usd(-50), want: usd(-150)},
		{name: "zero", a: usd(0), b: usd(0), want: usd(0)},
		{name: "JPY", a: Money{100, "JPY"}, b: Money{5, "JPY"}, want: Money{105, "JPY"}},
		{name: "up to max int64", a: usd(math.MaxInt64 - 1), b: usd(1), want: usd(math.MaxInt64)},
		{name: "down to min int64", a: usd(math.MinInt64 + 1), b: usd(-1), want: usd(math.MinInt64)},

		{name: "USD + TWD", a: usd(100), b: twd(100), wantErr: ErrCurrencyMismatch},
		{name: "TWD + USD", a: twd(100), b: usd(100), wantErr: ErrCurrencyMismatch},
		{name: "empty currency", a: usd(100), b: Money{Amount: 100}, wantErr: ErrCurrencyMismatch},

		{name: "overflow past max int64", a: usd(math.MaxInt64), b: usd(1), wantErr: ErrOverflow},
		{name: "overflow big + big", a: usd(math.MaxInt64/2 + 1), b: usd(math.MaxInt64/2 + 1), wantErr: ErrOverflow},
		{name: "overflow past min int64", a: usd(math.MinInt64), b: usd(-1), wantErr: ErrOverflow},
	})
}

func TestSub(t *testing.T) {
	runBinaryOp(t, "Sub", Sub, []binaryOpCase{
		{name: "positive", a: usd(1300), b: usd(66), want: usd(1234)},
		{name: "result negative", a: usd(100), b: usd(250), want: usd(-150)},
		{name: "minus negative", a: usd(100), b: usd(-50), want: usd(150)},
		{name: "same value is zero", a: usd(999), b: usd(999), want: usd(0)},
		{name: "down to min int64", a: usd(math.MinInt64 + 1), b: usd(1), want: usd(math.MinInt64)},

		{name: "USD - TWD", a: usd(100), b: twd(100), wantErr: ErrCurrencyMismatch},

		{name: "overflow below min int64", a: usd(math.MinInt64), b: usd(1), wantErr: ErrOverflow},
		{name: "overflow above max int64", a: usd(math.MaxInt64), b: usd(-1), wantErr: ErrOverflow},
		{name: "overflow 0 - min int64", a: usd(0), b: usd(math.MinInt64), wantErr: ErrOverflow},
	})
}

func TestNeg(t *testing.T) {
	tests := []struct {
		name string
		in   Money
		want Money
	}{
		{name: "positive", in: usd(1234), want: usd(-1234)},
		{name: "negative", in: usd(-1234), want: usd(1234)},
		{name: "zero", in: usd(0), want: usd(0)},
		{name: "keeps currency", in: Money{50, "JPY"}, want: Money{-50, "JPY"}},
		{name: "max int64", in: usd(math.MaxInt64), want: usd(-math.MaxInt64)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := tt.in
			if got := Neg(tt.in); got != tt.want {
				t.Fatalf("Neg(%+v) = %+v, want %+v", tt.in, got, tt.want)
			}
			if tt.in != in {
				t.Fatalf("Neg modified its input: %+v", tt.in)
			}
		})
	}
}

func TestIsZero(t *testing.T) {
	tests := []struct {
		name string
		in   Money
		want bool
	}{
		{name: "zero", in: usd(0), want: true},
		{name: "zero value Money", in: Money{}, want: true},
		{name: "positive", in: usd(1), want: false},
		{name: "negative", in: usd(-1), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsZero(tt.in); got != tt.want {
				t.Fatalf("IsZero(%+v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

// PR-1 verify item: Parse("0.1") + Parse("0.2") == Parse("0.30"), using Add.
func TestAddParsedNoFloatingPointError(t *testing.T) {
	sum, err := Add(mustParse(t, "0.1", "USD"), mustParse(t, "0.2", "USD"))
	if err != nil {
		t.Fatalf("Add unexpected error: %v", err)
	}
	if want := mustParse(t, "0.30", "USD"); sum != want {
		t.Fatalf("0.1 + 0.2 = %+v, want %+v", sum, want)
	}
}
