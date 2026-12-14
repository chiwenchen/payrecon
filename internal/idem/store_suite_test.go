package idem

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
)

// runStoreSuite runs the Store contract against any implementation, so the
// Postgres store (PR-4) can reuse the same tests.
func runStoreSuite(t *testing.T, newStore func() Store) {
	t.Run("first acquire creates an in-progress record", func(t *testing.T) { testAcquireFirstTime(t, newStore()) })
	t.Run("second acquire while in progress", func(t *testing.T) { testAcquireInProgress(t, newStore()) })
	t.Run("acquire after complete replays the response", func(t *testing.T) { testAcquireReplays(t, newStore()) })
	t.Run("complete unknown key", func(t *testing.T) { testCompleteUnknownKey(t, newStore()) })
	t.Run("complete twice keeps the first response", func(t *testing.T) { testCompleteTwice(t, newStore()) })
	t.Run("keys are independent", func(t *testing.T) { testKeysIndependent(t, newStore()) })
	t.Run("invalid keys", func(t *testing.T) { testInvalidKeys(t, newStore()) })
	t.Run("concurrent acquire has exactly one winner", func(t *testing.T) { testConcurrentAcquire(t, newStore()) })
	t.Run("handler runs once per key", func(t *testing.T) { testHandlerRunsOnce(t, newStore()) })
	t.Run("key reused while in progress", func(t *testing.T) { testKeyReusedInProgress(t, newStore()) })
	t.Run("key reused after completion", func(t *testing.T) { testKeyReusedCompleted(t, newStore()) })
	t.Run("concurrent acquire with mixed requests", func(t *testing.T) { testConcurrentMixedHashes(t, newStore()) })
}

var (
	keyA = Key{UserID: "user_1", TxnID: "txn_1"}
	keyB = Key{UserID: "user_2", TxnID: "txn_1"} // same TxnID, different user
	resp = Response{StatusCode: 201, Body: []byte(`{"payment_id":"pay_1"}`)}
	// Stores treat fingerprints as opaque strings; real ones come from HashRequest.
	hashA = "hash_topup_1000"
	hashB = "hash_topup_500"
)

func testAcquireFirstTime(t *testing.T, s Store) {
	rec, err := s.Acquire(context.Background(), keyA, hashA)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	want := Record{Key: keyA, RequestHash: hashA}
	if !reflect.DeepEqual(rec, want) {
		t.Errorf("got %+v, want %+v", rec, want)
	}
}

func testAcquireInProgress(t *testing.T, s Store) {
	ctx := context.Background()
	if _, err := s.Acquire(ctx, keyA, hashA); err != nil {
		t.Fatalf("first Acquire: %v", err)
	}
	if _, err := s.Acquire(ctx, keyA, hashA); !errors.Is(err, ErrInProgress) {
		t.Errorf("second Acquire err = %v, want ErrInProgress", err)
	}
}

func testAcquireReplays(t *testing.T, s Store) {
	ctx := context.Background()
	if _, err := s.Acquire(ctx, keyA, hashA); err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	if err := s.Complete(ctx, keyA, resp); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	for i := 0; i < 2; i++ { // replay works more than once
		rec, err := s.Acquire(ctx, keyA, hashA)
		if err != nil {
			t.Fatalf("replay %d: %v", i, err)
		}
		want := Record{Key: keyA, RequestHash: hashA, Completed: true, Response: resp}
		if !reflect.DeepEqual(rec, want) {
			t.Errorf("replay %d: got %+v, want %+v", i, rec, want)
		}
	}
}

func testCompleteUnknownKey(t *testing.T, s Store) {
	if err := s.Complete(context.Background(), keyA, resp); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func testCompleteTwice(t *testing.T, s Store) {
	ctx := context.Background()
	if _, err := s.Acquire(ctx, keyA, hashA); err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	if err := s.Complete(ctx, keyA, resp); err != nil {
		t.Fatalf("first Complete: %v", err)
	}
	other := Response{StatusCode: 500, Body: []byte("boom")}
	if err := s.Complete(ctx, keyA, other); !errors.Is(err, ErrAlreadyCompleted) {
		t.Errorf("second Complete err = %v, want ErrAlreadyCompleted", err)
	}
	rec, err := s.Acquire(ctx, keyA, hashA)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	if !reflect.DeepEqual(rec.Response, resp) {
		t.Errorf("stored response changed to %+v, want %+v", rec.Response, resp)
	}
}

func testKeysIndependent(t *testing.T, s Store) {
	ctx := context.Background()
	if _, err := s.Acquire(ctx, keyA, hashA); err != nil {
		t.Fatalf("Acquire keyA: %v", err)
	}
	rec, err := s.Acquire(ctx, keyB, hashB)
	if err != nil {
		t.Fatalf("Acquire keyB: %v (different user, same TxnID must not collide)", err)
	}
	if rec.Completed {
		t.Errorf("keyB should be a new record")
	}
}

func testInvalidKeys(t *testing.T, s Store) {
	ctx := context.Background()
	tests := []struct {
		name string
		key  Key
	}{
		{"empty user", Key{TxnID: "txn_1"}},
		{"empty txn", Key{UserID: "user_1"}},
		{"both empty", Key{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.Acquire(ctx, tt.key, hashA); !errors.Is(err, ErrInvalidKey) {
				t.Errorf("Acquire err = %v, want ErrInvalidKey", err)
			}
			if err := s.Complete(ctx, tt.key, resp); !errors.Is(err, ErrInvalidKey) {
				t.Errorf("Complete err = %v, want ErrInvalidKey", err)
			}
		})
	}
}

func testConcurrentAcquire(t *testing.T, s Store) {
	const n = 100
	var (
		wg         sync.WaitGroup
		mu         sync.Mutex
		winners    int
		inProgress int
		others     []error
	)
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start // release all goroutines at once
			_, err := s.Acquire(context.Background(), keyA, hashA)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				winners++
			case errors.Is(err, ErrInProgress):
				inProgress++
			default:
				others = append(others, err)
			}
		}()
	}
	close(start)
	wg.Wait()
	if winners != 1 || inProgress != n-1 || len(others) != 0 {
		t.Errorf("winners=%d inProgress=%d others=%v, want 1, %d, none", winners, inProgress, others, n-1)
	}
}

// testHandlerRunsOnce shows how a caller uses the store: sending the same
// request twice runs the handler once and returns the same response.
func testHandlerRunsOnce(t *testing.T, s Store) {
	ctx := context.Background()
	calls := 0
	handle := func() (Response, error) {
		rec, err := s.Acquire(ctx, keyA, hashA)
		if err != nil {
			return Response{}, err
		}
		if rec.Completed {
			return rec.Response, nil
		}
		calls++ // the real work, e.g. charging the card
		if err := s.Complete(ctx, keyA, resp); err != nil {
			return Response{}, err
		}
		return resp, nil
	}

	first, err := handle()
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := handle()
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	if calls != 1 {
		t.Errorf("handler ran %d times, want 1", calls)
	}
	if !reflect.DeepEqual(first, second) {
		t.Errorf("responses differ: %+v vs %+v", first, second)
	}
}

func testKeyReusedInProgress(t *testing.T, s Store) {
	ctx := context.Background()
	if _, err := s.Acquire(ctx, keyA, hashA); err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	if _, err := s.Acquire(ctx, keyA, hashB); !errors.Is(err, ErrKeyReused) {
		t.Errorf("err = %v, want ErrKeyReused (not ErrInProgress)", err)
	}
	// the original request is unaffected and can still finish
	if err := s.Complete(ctx, keyA, resp); err != nil {
		t.Errorf("Complete after a reuse attempt: %v", err)
	}
}

func testKeyReusedCompleted(t *testing.T, s Store) {
	ctx := context.Background()
	if _, err := s.Acquire(ctx, keyA, hashA); err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	if err := s.Complete(ctx, keyA, resp); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	rec, err := s.Acquire(ctx, keyA, hashB)
	if !errors.Is(err, ErrKeyReused) {
		t.Errorf("err = %v, want ErrKeyReused: a misused key must not replay another request's response", err)
	}
	if !reflect.DeepEqual(rec, Record{}) {
		t.Errorf("got %+v, want zero Record on error", rec)
	}
	// the original request still replays
	rec, err = s.Acquire(ctx, keyA, hashA)
	if err != nil || !rec.Completed || !reflect.DeepEqual(rec.Response, resp) {
		t.Errorf("original replay: rec=%+v err=%v", rec, err)
	}
}

// Half the callers send request A and half request B with the same key:
// exactly one wins, callers with the winner's request get ErrInProgress and
// the others get ErrKeyReused.
func testConcurrentMixedHashes(t *testing.T, s Store) {
	const n = 100
	var (
		wg               sync.WaitGroup
		mu               sync.Mutex
		winnerHash       string
		winners          int
		inProgressHashes []string
		reusedHashes     []string
		others           []error
	)
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		hash := hashA
		if i%2 == 1 {
			hash = hashB
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := s.Acquire(context.Background(), keyA, hash)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				winners++
				winnerHash = hash
			case errors.Is(err, ErrInProgress):
				inProgressHashes = append(inProgressHashes, hash)
			case errors.Is(err, ErrKeyReused):
				reusedHashes = append(reusedHashes, hash)
			default:
				others = append(others, err)
			}
		}()
	}
	close(start)
	wg.Wait()
	if winners != 1 || len(others) != 0 {
		t.Fatalf("winners=%d others=%v, want 1 winner and no other errors", winners, others)
	}
	if len(inProgressHashes) != n/2-1 || len(reusedHashes) != n/2 {
		t.Errorf("inProgress=%d reused=%d, want %d and %d", len(inProgressHashes), len(reusedHashes), n/2-1, n/2)
	}
	for _, h := range inProgressHashes {
		if h != winnerHash {
			t.Errorf("a different request got ErrInProgress instead of ErrKeyReused")
			break
		}
	}
	for _, h := range reusedHashes {
		if h == winnerHash {
			t.Errorf("the same request got ErrKeyReused instead of ErrInProgress")
			break
		}
	}
}
