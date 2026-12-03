package payment

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/chiwenchen/payrecon/internal/money"
)

var (
	createdAt = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	now       = time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)
)

func newPayment(s State) Payment {
	return Payment{
		ID:        "pay_1",
		Amount:    money.Money{Amount: 100000, Currency: "TWD"},
		State:     s,
		Version:   7,
		CreatedAt: createdAt,
		UpdatedAt: createdAt,
	}
}

func TestTransition_Legal(t *testing.T) {
	for _, from := range allStates {
		for _, to := range legal[from] {
			t.Run(string(from)+"->"+string(to), func(t *testing.T) {
				p := newPayment(from)
				orig := p

				got, err := Transition(p, to, now)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}

				want := orig
				want.State = to
				want.Version = orig.Version + 1
				want.UpdatedAt = now
				if got != want {
					t.Errorf("got %+v\nwant %+v", got, want)
				}
				if p != orig {
					t.Errorf("input was modified: %+v", p)
				}
			})
		}
	}
}

func TestTransition_Illegal(t *testing.T) {
	for _, from := range allStates {
		for _, to := range allStates {
			if from == to || isLegal(from, to) {
				continue
			}
			t.Run(string(from)+"->"+string(to), func(t *testing.T) {
				p := newPayment(from)
				orig := p

				got, err := Transition(p, to, now)
				if !errors.Is(err, ErrInvalidStateTransition) {
					t.Fatalf("err = %v, want ErrInvalidStateTransition", err)
				}
				if errors.Is(err, ErrAlreadyInState) {
					t.Errorf("err should not be ErrAlreadyInState: %v", err)
				}
				msg := err.Error()
				if !strings.Contains(msg, string(from)) || !strings.Contains(msg, string(to)) {
					t.Errorf("error %q should mention %s and %s", msg, from, to)
				}
				if got != (Payment{}) {
					t.Errorf("got %+v, want zero Payment", got)
				}
				if p != orig {
					t.Errorf("input was modified: %+v", p)
				}
			})
		}
	}
}

// Same-state transitions (e.g. a duplicate webhook) report ErrAlreadyInState,
// including terminal states such as failed -> failed.
func TestTransition_SameState(t *testing.T) {
	for _, s := range allStates {
		t.Run(string(s), func(t *testing.T) {
			got, err := Transition(newPayment(s), s, now)
			if !errors.Is(err, ErrAlreadyInState) {
				t.Fatalf("err = %v, want ErrAlreadyInState", err)
			}
			if errors.Is(err, ErrInvalidStateTransition) {
				t.Errorf("err should not be ErrInvalidStateTransition: %v", err)
			}
			if got != (Payment{}) {
				t.Errorf("got %+v, want zero Payment", got)
			}
		})
	}
}

func TestTransition_Paths(t *testing.T) {
	tests := []struct {
		name string
		path []State
	}{
		{"happy path with refund", []State{Created, Authorizing, Authorized, Capturing, Captured, Refunding, Refunded}},
		{"authorize outcome unknown then confirmed", []State{Created, Authorizing, AuthorizeUnknown, Authorized}},
		{"capture outcome unknown then failed", []State{Created, Authorizing, Authorized, Capturing, CaptureUnknown, Failed}},
		{"refund outcome unknown then confirmed", []State{Captured, Refunding, RefundUnknown, Refunded}},
		{"refund rejected keeps money captured", []State{Captured, Refunding, Captured}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newPayment(tt.path[0])
			for _, to := range tt.path[1:] {
				var err error
				if p, err = Transition(p, to, now); err != nil {
					t.Fatalf("-> %s: %v", to, err)
				}
			}
			wantVersion := int64(7 + len(tt.path) - 1)
			if p.Version != wantVersion {
				t.Errorf("Version = %d, want %d", p.Version, wantVersion)
			}
		})
	}
}
