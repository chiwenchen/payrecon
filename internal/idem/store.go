package idem

import "context"

// Store persists idempotency records. MemoryStore implements it here; a
// Postgres implementation follows in PR-4 and must pass the same tests.
type Store interface {
	// Acquire starts an operation. On first use it creates an in-progress
	// record holding requestHash and returns it (Completed == false): the
	// caller should process the request. If the record exists with a
	// different requestHash it returns ErrKeyReused, whether in progress or
	// completed: a misused key never replays another request's response.
	// Otherwise, if the record is completed it returns it (Completed == true):
	// the caller should replay rec.Response; if it is still in progress it
	// returns ErrInProgress. Empty UserID or TxnID → ErrInvalidKey.
	Acquire(ctx context.Context, key Key, requestHash string) (Record, error)

	// Complete stores the final response and marks the record completed.
	// Unknown key → ErrNotFound; already completed → ErrAlreadyCompleted
	// (the stored response is kept); empty UserID or TxnID → ErrInvalidKey.
	Complete(ctx context.Context, key Key, resp Response) error
}
