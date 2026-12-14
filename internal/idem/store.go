package idem

import "context"

// Store persists idempotency records. MemoryStore implements it here; a
// Postgres implementation follows in PR-4 and must pass the same tests.
type Store interface {
	// Acquire starts or resumes an operation. Checks, in order:
	//   - empty UserID or TxnID → ErrInvalidKey
	//   - no record → create it locked, holding requestHash, and return it:
	//     the caller should process the request
	//   - different requestHash → ErrKeyReused (never replay another request)
	//   - completed → return it unchanged: the caller should replay rec.Response
	//   - locked → ErrInProgress: someone else is processing
	//   - unlocked and not completed (an earlier attempt failed) → lock it and
	//     return it: the caller should process the request again
	// The caller must defer Unlock after a successful Acquire.
	Acquire(ctx context.Context, key Key, requestHash string) (Record, error)

	// Complete stores the final response, marks the record completed and unlocks it.
	// Unknown key → ErrNotFound; already completed → ErrAlreadyCompleted
	// (the stored response is kept); empty UserID or TxnID → ErrInvalidKey.
	Complete(ctx context.Context, key Key, resp Response) error

	// Unlock releases the lock after a failed attempt, keeping the record so a
	// retry with the same key can Acquire it again. It never deletes anything.
	// Unlocking a completed or already unlocked record is a no-op (nil), so it
	// is safe to defer. Unknown key → ErrNotFound; empty UserID or TxnID →
	// ErrInvalidKey.
	Unlock(ctx context.Context, key Key) error
}
