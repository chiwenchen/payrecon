package idem

import "context"

// Store persists idempotency records. MemoryStore implements it here; a
// Postgres implementation follows in PR-4 and must pass the same tests.
type Store interface {
	// Acquire starts an operation. On first use it creates an in-progress
	// record and returns it (Completed == false): the caller should process
	// the request. If the record is completed it returns it (Completed ==
	// true): the caller should replay rec.Response. If the record is still in
	// progress it returns ErrInProgress. Empty UserID or TxnID → ErrInvalidKey.
	Acquire(ctx context.Context, key Key) (Record, error)

	// Complete stores the final response and marks the record completed.
	// Unknown key → ErrNotFound; already completed → ErrAlreadyCompleted
	// (the stored response is kept); empty UserID or TxnID → ErrInvalidKey.
	Complete(ctx context.Context, key Key, resp Response) error
}
