package idem

import "errors"

// Key identifies one logical operation: the same user retrying the same transaction.
type Key struct {
	UserID string
	TxnID  string
}

// Response is the result stored once an operation finishes and replayed on repeats.
type Response struct {
	StatusCode int
	Body       []byte
}

// Record is the stored state of one idempotent operation.
type Record struct {
	Key       Key
	Completed bool     // false while the first caller is still processing
	Response  Response // set only when Completed
}

var (
	// ErrInvalidKey means UserID or TxnID is empty.
	ErrInvalidKey = errors.New("invalid idempotency key")
	// ErrInProgress means the operation for this key has started but not completed.
	ErrInProgress = errors.New("request with this idempotency key is in progress")
	// ErrNotFound means no record exists for the key.
	ErrNotFound = errors.New("idempotency key not found")
	// ErrAlreadyCompleted means Complete was called on a completed record; the stored response never changes.
	ErrAlreadyCompleted = errors.New("idempotency key already completed")
)
