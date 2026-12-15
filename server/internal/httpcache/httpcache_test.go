package httpcache_test

import (
	"testing"

	"qinqin/internal/httpcache"
)

func TestETagMatches(t *testing.T) {
	cases := []struct {
		header, etag string
		want         bool
	}{
		{`"a"`, `"a"`, true},
		{`"b", "a"`, `"a"`, true},
		{`*`, `"a"`, true},
		{`W/"a"`, `"a"`, true},
		{`"a"`, `W/"a"`, true},
		{`"b"`, `"a"`, false},
		{``, `"a"`, false},
		{` , `, `"a"`, false},
		{`"a-br"`, `"a"`, false},
	}
	for _, c := range cases {
		if got := httpcache.ETagMatches(c.header, c.etag); got != c.want {
			t.Errorf("ETagMatches(%q, %q) = %v, want %v", c.header, c.etag, got, c.want)
		}
	}
}

func TestQuality(t *testing.T) {
	cases := []struct {
		header, coding string
		want           float64
	}{
		{"gzip, deflate, br, zstd", "br", 1},
		{"gzip, deflate, br, zstd", "gzip", 1},
		{"gzip, deflate", "br", 0},
		{"", "gzip", 0},
		{"GZIP", "gzip", 1},
		{"br;q=0.5, gzip", "br", 0.5},
		{"br;q=0", "br", 0},
		{"*", "br", 1},
		{"*;q=0.3", "gzip", 0.3},
		{"*, br;q=0", "br", 0},
		{"gzip;q=0, *", "gzip", 0},
		{"br;q=bad", "br", 0},
		{"identity", "gzip", 0},
	}
	for _, c := range cases {
		if got := httpcache.Quality(c.header, c.coding); got != c.want {
			t.Errorf("Quality(%q, %q) = %v, want %v", c.header, c.coding, got, c.want)
		}
		if got := httpcache.Accepts(c.header, c.coding); got != (c.want > 0) {
			t.Errorf("Accepts(%q, %q) = %v, want %v", c.header, c.coding, got, c.want > 0)
		}
	}
}
