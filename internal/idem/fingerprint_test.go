package idem

import (
	"errors"
	"regexp"
	"testing"
)

type request struct {
	method, path, body string
}

func mustHash(t *testing.T, r request) string {
	t.Helper()
	h, err := HashRequest(r.method, r.path, []byte(r.body))
	if err != nil {
		t.Fatalf("HashRequest(%q, %q, %q): %v", r.method, r.path, r.body, err)
	}
	return h
}

func TestHashRequest_Format(t *testing.T) {
	h := mustHash(t, request{"POST", "/topups", `{"amount":1000}`})
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(h) {
		t.Errorf("hash %q is not 64 lowercase hex characters", h)
	}
	if again := mustHash(t, request{"POST", "/topups", `{"amount":1000}`}); again != h {
		t.Errorf("same input gave %q then %q", h, again)
	}
}

func TestHashRequest_SameForEquivalentRequests(t *testing.T) {
	tests := []struct {
		name string
		a, b request
	}{
		{"field order",
			request{"POST", "/topups", `{"amount":1000,"currency":"TWD"}`},
			request{"POST", "/topups", `{"currency":"TWD","amount":1000}`}},
		{"whitespace and newlines",
			request{"POST", "/topups", `{"amount":1000,"currency":"TWD"}`},
			request{"POST", "/topups", "{\n  \"amount\" : 1000,\n\t\"currency\": \"TWD\"\n}\n"}},
		{"nested field order",
			request{"POST", "/topups", `{"card":{"last4":"4242","brand":"visa"},"amount":1000}`},
			request{"POST", "/topups", `{"amount":1000,"card":{"brand":"visa","last4":"4242"}}`}},
		{"objects inside arrays",
			request{"POST", "/batch", `[{"a":1,"b":2},{"c":3,"d":4}]`},
			request{"POST", "/batch", `[{"b":2,"a":1},{"d":4,"c":3}]`}},
		{"empty, nil-like and whitespace-only bodies",
			request{"POST", "/topups", ``},
			request{"POST", "/topups", " \n\t "}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if ha, hb := mustHash(t, tt.a), mustHash(t, tt.b); ha != hb {
				t.Errorf("hashes differ:\n%+v -> %s\n%+v -> %s", tt.a, ha, tt.b, hb)
			}
		})
	}
}

func TestHashRequest_DifferentForDifferentRequests(t *testing.T) {
	tests := []struct {
		name string
		a, b request
	}{
		{"different amount",
			request{"POST", "/topups", `{"amount":1000}`},
			request{"POST", "/topups", `{"amount":500}`}},
		{"array order matters",
			request{"POST", "/batch", `[1,2,3]`},
			request{"POST", "/batch", `[3,2,1]`}},
		{"different path, same body",
			request{"POST", "/topups", `{"amount":1000}`},
			request{"POST", "/refunds", `{"amount":1000}`}},
		{"different method, same body",
			request{"POST", "/topups", `{"amount":1000}`},
			request{"PUT", "/topups", `{"amount":1000}`}},
		{"method and path split differently",
			request{"POS", "T/topups", `{"amount":1000}`},
			request{"POST", "/topups", `{"amount":1000}`}},
		{"path and body split differently",
			request{"POST", "/a", ``},
			request{"POST", "/", `"a"`}},
		{"large integers differing by one (no float64 rounding)",
			request{"POST", "/topups", `{"amount":9007199254740993}`},
			request{"POST", "/topups", `{"amount":9007199254740992}`}},
		{"1 and 1.0 are different (numbers kept as written)",
			request{"POST", "/topups", `{"amount":1}`},
			request{"POST", "/topups", `{"amount":1.0}`}},
		{"number vs string",
			request{"POST", "/topups", `{"amount":1000}`},
			request{"POST", "/topups", `{"amount":"1000"}`}},
		{"empty body vs empty object",
			request{"POST", "/topups", ``},
			request{"POST", "/topups", `{}`}},
		{"null vs missing field",
			request{"POST", "/topups", `{"amount":1000,"note":null}`},
			request{"POST", "/topups", `{"amount":1000}`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if ha, hb := mustHash(t, tt.a), mustHash(t, tt.b); ha == hb {
				t.Errorf("hashes are equal for different requests:\n%+v\n%+v", tt.a, tt.b)
			}
		})
	}
}

func TestHashRequest_InvalidBody(t *testing.T) {
	bodies := []struct{ name, body string }{
		{"truncated object", `{"amount":`},
		{"not json", `amount=1000`},
		{"trailing data", `{"amount":1000} {}`},
		{"two values", `1 2`},
		{"trailing comma", `{"amount":1000,}`},
	}
	for _, tt := range bodies {
		t.Run(tt.name, func(t *testing.T) {
			h, err := HashRequest("POST", "/topups", []byte(tt.body))
			if !errors.Is(err, ErrInvalidRequestBody) {
				t.Errorf("err = %v, want ErrInvalidRequestBody", err)
			}
			if h != "" {
				t.Errorf("hash = %q, want empty on error", h)
			}
		})
	}
}

func TestCanonicalJSON(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"sorts keys", `{"b":1,"a":2}`, `{"a":2,"b":1}`},
		{"removes whitespace", "{ \"a\" : [ 1 , 2 ] }", `{"a":[1,2]}`},
		{"sorts nested keys", `{"z":{"y":1,"x":2}}`, `{"z":{"x":2,"y":1}}`},
		{"keeps numbers as written", `{"a":1.50,"b":9007199254740993}`, `{"a":1.50,"b":9007199254740993}`},
		{"scalar value", `"hello"`, `"hello"`},
		{"empty input", ``, ``},
		{"whitespace only", "  \n", ``},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := canonicalJSON([]byte(tt.in))
			if err != nil {
				t.Fatalf("canonicalJSON(%q): %v", tt.in, err)
			}
			if string(got) != tt.want {
				t.Errorf("canonicalJSON(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
