package idem

import "testing"

func TestMemoryStore(t *testing.T) {
	runStoreSuite(t, func() Store { return NewMemoryStore() })
}
