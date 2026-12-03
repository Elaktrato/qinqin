package secheaders

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestReportLine(t *testing.T) {
	for _, c := range []struct{ name, body, want string }{
		{"csp-report, inline", `{"csp-report":{"document-uri":"https://q.example/entry/12345?token=abc#frag","effective-directive":"script-src-elem","blocked-uri":"inline","disposition":"enforce","script-sample":"alert(secret)"}}`,
			"script-src-elem refused inline on /entry (enforce)"},
		{"csp-report, url with secrets", `{"csp-report":{"document-uri":"https://q.example/study","violated-directive":"img-src 'self' blob:","blocked-uri":"https://user:pw@evil.example:8443/a/b?c=d#e"}}`,
			"img-src refused https://evil.example:8443 on /study"},
		{"reporting api", `[{"type":"csp-violation","body":{"documentURL":"https://q.example/","effectiveDirective":"require-trusted-types-for","blockedURL":"trusted-types-sink","disposition":"enforce","sample":"Element innerHTML|<b>"}}]`,
			"require-trusted-types-for refused trusted-types-sink on / (enforce)"},
		{"data and blob", `{"csp-report":{"document-uri":"https://q.example/journal/x","effective-directive":"img-src","blocked-uri":"data:image/png;base64,AAAA"}}`,
			"img-src refused data on /journal"},
		{"hostile fields", `{"csp-report":{"document-uri":"javascript:alert(1)","effective-directive":"script-src\n2024 fake log line","blocked-uri":"\u001b[31mred","disposition":"x y"}}`,
			"unknown refused other on ?"},
	} {
		got, ok := ReportLine([]byte(c.body))
		if !ok || got != c.want {
			t.Errorf("%s: ReportLine = %q, %v; want %q", c.name, got, ok, c.want)
		}
	}
	for _, bad := range []string{"", "nope", "{}", `{"csp-report":"x"}`, `[]`, `[{"type":"deprecation","body":{}}]`} {
		if got, ok := ReportLine([]byte(bad)); ok {
			t.Errorf("ReportLine(%q) = %q, want nothing", bad, got)
		}
	}
}

func TestReportsAreRateLimited(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	var lines []string
	r := &Reports{Now: func() time.Time { return now }, Logf: func(f string, a ...any) { lines = append(lines, fmt.Sprintf(f, a...)) }}
	body := []byte(`{"csp-report":{"document-uri":"https://q.example/","effective-directive":"style-src-elem","blocked-uri":"inline"}}`)
	for i := 0; i < ReportLinesPerMinute+25; i++ {
		r.Record(body)
	}
	r.Record([]byte("garbage"))
	if len(lines) != ReportLinesPerMinute {
		t.Fatalf("%d lines in a minute, want %d", len(lines), ReportLinesPerMinute)
	}
	if lines[0] != "csp: style-src-elem refused inline on /" {
		t.Errorf("line = %q", lines[0])
	}
	now = now.Add(61 * time.Second)
	r.Record(body)
	if len(lines) != ReportLinesPerMinute+2 || !strings.Contains(lines[ReportLinesPerMinute], "25 more reports") {
		t.Errorf("after the minute: %q", lines[ReportLinesPerMinute:])
	}
}
