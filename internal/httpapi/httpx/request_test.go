package httpx

import (
	"net/http/httptest"
	"testing"
)

func TestParseID(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  int32
		valid bool
	}{
		{"1", 1, true}, {"2147483647", 2147483647, true},
		{"", 0, false}, {"0", 0, false}, {"-1", 0, false},
		{"2147483648", 0, false}, {"abc", 0, false}, {"1.5", 0, false},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := ParseID(tc.input)
			if got != tc.want || (err == nil) != tc.valid {
				t.Fatalf("ParseID(%q) = %d, %v", tc.input, got, err)
			}
		})
	}
}

func TestPagination(t *testing.T) {
	for _, tc := range []struct {
		query         string
		limit, offset int
		valid         bool
	}{
		{"", 20, 0, true}, {"?page=3&limit=10", 10, 20, true},
		{"?limit=1", 1, 0, true}, {"?limit=100", 100, 0, true},
		{"?limit=0", 0, 0, false}, {"?limit=101", 0, 0, false},
		{"?limit=abc", 0, 0, false}, {"?page=0", 0, 0, false},
		{"?page=-1", 0, 0, false}, {"?page=abc", 0, 0, false},
	} {
		t.Run(tc.query, func(t *testing.T) {
			limit, offset, err := Pagination(httptest.NewRequest("GET", "/"+tc.query, nil))
			if limit != tc.limit || offset != tc.offset || (err == nil) != tc.valid {
				t.Fatalf("page = %d, %d, %v", limit, offset, err)
			}
		})
	}
}
