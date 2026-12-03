// Package payment defines the state machine for payment processing, including valid state transitions and the Payment struct that represents a payment's current state and related information.
package payment

import (
	"errors"
	"fmt"
	"time"

	"github.com/chiwenchen/payrecon/internal/money"
)

type State string

const (
	Created          State = "created"
	Authorizing      State = "authorizing"
	Authorized       State = "authorized"
	Capturing        State = "capturing"
	Captured         State = "captured"
	Failed           State = "failed"
	Refunding        State = "refunding"
	Refunded         State = "refunded"
	AuthorizeUnknown State = "authorize_unknown"
	CaptureUnknown   State = "capture_unknown"
	RefundUnknown    State = "refund_unknown"
)

var (
	ErrInvalidStateTransition = errors.New("invalid state transition")
	ErrAlreadyInState         = errors.New("already in state")
)

var transitions = map[State][]State{
	Created:          {Authorizing, Failed},
	Authorizing:      {Authorized, Failed, AuthorizeUnknown},
	Authorized:       {Capturing, Failed},
	Capturing:        {Captured, Failed, CaptureUnknown},
	Captured:         {Refunding},
	Refunding:        {Refunded, Captured, RefundUnknown},
	AuthorizeUnknown: {Authorized, Failed},
	CaptureUnknown:   {Captured, Failed},
	RefundUnknown:    {Refunded, Captured},
}

type Payment struct {
	ID        string
	Amount    money.Money
	State     State
	Version   int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

func CanTransition(from, to State) bool {
	if from == to {
		return false
	}

	for _, s := range transitions[from] {
		if s == to {
			return true
		}
	}
	return false
}

func Transition(p Payment, to State, now time.Time) (Payment, error) {
	if p.State == to {
		return Payment{}, ErrAlreadyInState
	}

	if !CanTransition(p.State, to) {
		return Payment{}, fmt.Errorf("transition %s -> %s: %w", p.State, to, ErrInvalidStateTransition)
	}

	updatedPayment := p
	updatedPayment.State = to
	updatedPayment.Version++
	updatedPayment.UpdatedAt = now

	return updatedPayment, nil
}
