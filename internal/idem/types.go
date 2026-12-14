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
	Key         Key
	RequestHash string   // fingerprint of the request that created the record (see HashRequest)
	Locked      bool     // true while a caller is processing; false after Unlock or Complete
	Completed   bool     // true once Response is final
	Response    Response // set only when Completed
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
	// ErrKeyReused means the key was used before with a different request (HTTP 422).
	ErrKeyReused = errors.New("idempotency key reused with a different request")
	// ErrInvalidRequestBody means the request body is not valid JSON (HTTP 400).
	ErrInvalidRequestBody = errors.New("invalid request body")
)

// errNotImplemented is a placeholder; delete it once every function is implemented.
var errNotImplemented = errors.New("not implemented")
