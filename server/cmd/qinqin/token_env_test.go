package main

import (
	"fmt"
	"strings"
	"testing"

	"qinqin/internal/auth"
)

func TestTokenPolicyFromEnv(t *testing.T) {
	for _, c := range []struct {
		days, max string
		want      auth.TokenPolicy
		logs      int
	}{
		{"", "", auth.TokenPolicy{DefaultDays: 90, MaxDays: 365}, 0},
		{"30", "", auth.TokenPolicy{DefaultDays: 30, MaxDays: 365}, 0},
		{"", "60", auth.TokenPolicy{DefaultDays: 60, MaxDays: 60}, 1},
		{"7", "30", auth.TokenPolicy{DefaultDays: 7, MaxDays: 30}, 0},
		{"0", "400", auth.TokenPolicy{DefaultDays: 90, MaxDays: 365}, 2},
		{"x", " 180 ", auth.TokenPolicy{DefaultDays: 90, MaxDays: 180}, 1},
	} {
		var lines []string
		got := tokenPolicyFromEnv(envOf(map[string]string{"QINQIN_TOKEN_DAYS": c.days, "QINQIN_TOKEN_MAX_DAYS": c.max}),
			func(f string, a ...any) { lines = append(lines, fmt.Sprintf(f, a...)) })
		if got != c.want || len(lines) != c.logs {
			t.Errorf("%q/%q: %+v %q, want %+v with %d log lines", c.days, c.max, got, lines, c.want, c.logs)
		}
		if got.Valid() != nil {
			t.Errorf("%q/%q: invalid policy %+v", c.days, c.max, got)
		}
		for _, l := range lines {
			if !strings.HasPrefix(l, "access tokens: ") {
				t.Errorf("log line %q", l)
			}
		}
	}
}
