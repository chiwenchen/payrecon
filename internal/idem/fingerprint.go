package idem

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// HashRequest returns the fingerprint of a request: the lowercase hex
// SHA-256 of method, path and the canonical form of body, joined with a
// separator so different splits can't collide (e.g. "POS"+"T/a" vs "POST"+"/a").
// JSON bodies that differ only in key order or whitespace get the same hash.
// An empty or whitespace-only body is valid. A body that is not exactly one
// valid JSON value returns an error wrapping ErrInvalidRequestBody.
func HashRequest(method, path string, body []byte) (string, error) {
	canonical, err := canonicalJSON(body)
	if err != nil {
		return "", err
	}

	h := sha256.New()
	// Length-prefix each part ("4:POST|7:/topups|...") so the boundaries are
	// unambiguous: "POS"+"T/a" becomes "3:POS|4:T/a|", not "POST/a".
	fmt.Fprintf(h, "%d:%s|%d:%s|", len(method), method, len(path), path)
	h.Write(canonical)
	return hex.EncodeToString(h.Sum(nil)), nil
}

// canonicalJSON re-encodes one JSON value with object keys sorted and no
// extra whitespace, keeping numbers exactly as written (json.Decoder.UseNumber).
// Empty or whitespace-only input returns an empty result. Trailing data after
// the value (e.g. `{"a":1} {}`) is an error wrapping ErrInvalidRequestBody.
func canonicalJSON(body []byte) ([]byte, error) {
	if len(bytes.TrimSpace(body)) == 0 {
		return []byte{}, nil
	}

	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber() // keep 9007199254740993 and 1.50 as written, not float64

	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidRequestBody, err)
	}
	// Exactly one value is allowed: the next read must hit the end.
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%w: unexpected data after the JSON value", ErrInvalidRequestBody)
	}

	// json.Marshal writes map keys in sorted order and adds no whitespace.
	out, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidRequestBody, err)
	}
	return out, nil
}
