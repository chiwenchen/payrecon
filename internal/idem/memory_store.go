package idem

import (
	"context"
	"sync"
)

// MemoryStore is an in-memory Store guarded by a mutex, for tests and local runs.
type MemoryStore struct {
	mu      sync.Mutex
	records map[Key]Record
}

// compile-time check that MemoryStore implements Store.
var _ Store = (*MemoryStore)(nil)

// NewMemoryStore returns an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{records: map[Key]Record{}}
}

// Acquire implements Store.Acquire. Checking for a record and creating it
// must happen under the same lock, so concurrent callers cannot both win.
func (s *MemoryStore) Acquire(ctx context.Context, key Key, requestHash string) (Record, error) {
	if !validateKey(key) {
		return Record{}, ErrInvalidKey
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// check if key exists in records
	record, ok := s.records[key]
	if !ok {
		// create a new record with completed=false and store it in records
		newRecord := Record{Key: key, Completed: false, RequestHash: requestHash}
		s.records[key] = newRecord
		return newRecord, nil
	}

	// check hashrequest
	if record.RequestHash != requestHash {
		return Record{}, ErrKeyReused
	}

	if !record.Completed {
		return Record{}, ErrInProgress
	}

	return record, nil
}

// Complete implements Store.Complete.
func (s *MemoryStore) Complete(ctx context.Context, key Key, resp Response) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !validateKey(key) {
		return ErrInvalidKey
	}

	// check if key exists in records
	record, ok := s.records[key]
	if !ok {
		return ErrNotFound
	}

	// check if record is already completed
	if record.Completed {
		return ErrAlreadyCompleted
	}

	// update the record to completed=true and set the response
	record.Completed = true
	record.Response = resp
	s.records[key] = record

	return nil
}

func validateKey(k Key) bool {
	return k.TxnID != "" && k.UserID != ""
}
