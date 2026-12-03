package payment

import "testing"

// allStates lists every state the package defines.
var allStates = []State{
	Created, Authorizing, Authorized, Capturing, Captured, Failed,
	Refunding, Refunded, AuthorizeUnknown, CaptureUnknown, RefundUnknown,
}

// legal is the spec: every allowed transition. Every pair not listed here
// must be rejected.
var legal = map[State][]State{
	Created:          {Authorizing, Failed},
	Authorizing:      {Authorized, Failed, AuthorizeUnknown},
	Authorized:       {Capturing, Failed}, // uncaptured money is voided, not refunded
	Capturing:        {Captured, Failed, CaptureUnknown},
	Captured:         {Refunding},
	Refunding:        {Refunded, Captured, RefundUnknown}, // a failed refund leaves the money captured
	AuthorizeUnknown: {Authorized, Failed},
	CaptureUnknown:   {Captured, Failed},
	RefundUnknown:    {Refunded, Captured},
}

func isLegal(from, to State) bool {
	for _, s := range legal[from] {
		if s == to {
			return true
		}
	}
	return false
}

func TestCanTransition(t *testing.T) {
	for _, from := range allStates {
		for _, to := range allStates {
			want := isLegal(from, to)
			t.Run(string(from)+"->"+string(to), func(t *testing.T) {
				if got := CanTransition(from, to); got != want {
					t.Errorf("CanTransition(%s, %s) = %v, want %v", from, to, got, want)
				}
			})
		}
	}
}

func TestCanTransition_TerminalStates(t *testing.T) {
	for _, from := range []State{Failed, Refunded} {
		for _, to := range allStates {
			if CanTransition(from, to) {
				t.Errorf("terminal state %s can transition to %s", from, to)
			}
		}
	}
}

func TestCanTransition_UnrecognizedStates(t *testing.T) {
	tests := []struct {
		name     string
		from, to State
	}{
		{"typo in from", "capturd", Captured},
		{"typo in to", Capturing, "capturd"},
		{"empty from", "", Created},
		{"empty to", Created, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if CanTransition(tt.from, tt.to) {
				t.Errorf("CanTransition(%q, %q) = true, want false", tt.from, tt.to)
			}
		})
	}
}

// TestTransitionsTable guards the table itself against typos and mistakes.
func TestTransitionsTable(t *testing.T) {
	known := make(map[State]bool, len(allStates))
	for _, s := range allStates {
		known[s] = true
	}
	for from, tos := range transitions {
		if !known[from] {
			t.Errorf("unknown source state %q in table", from)
		}
		seen := map[State]bool{}
		for _, to := range tos {
			if !known[to] {
				t.Errorf("%s: unknown target state %q", from, to)
			}
			if to == from {
				t.Errorf("%s: self-transition in table", from)
			}
			if seen[to] {
				t.Errorf("%s: duplicate target %s", from, to)
			}
			seen[to] = true
		}
	}
}
