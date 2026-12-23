package main

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/profiles"
	"qinqin/internal/safety"
)

// The committed file is what the route table makes today (also run by
// `go run ./tools/apitypes --check` in make docs-check and CI).
func TestGeneratedFileUpToDate(t *testing.T) {
	if testing.Short() {
		t.Skip("loads and type-checks the api package")
	}
	want, _, _, err := generate("../..", apiPkg, true)
	if err != nil {
		t.Fatal(err)
	}
	have, err := os.ReadFile("../../" + outPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(have) != want {
		t.Fatalf("%s is stale: regenerate from server/ with `go run ./tools/apitypes`", outPath)
	}
}

// fixture renders the small route table in testdata/fix.
func fixture(t *testing.T) string {
	t.Helper()
	src, _, _, err := generate("testdata/fix", "fix/api", false)
	if err != nil {
		t.Fatal(err)
	}
	return src
}

// entry is the text of one ApiAnswers or ApiBodies member, or one interface.
func entry(t *testing.T, src, start string) string {
	t.Helper()
	i := strings.Index(src, start)
	if i < 0 {
		t.Fatalf("no %q in\n%s", start, src)
	}
	rest := src[i:]
	// A member ends at the first line that ends with ";" at its own indent;
	// an interface at its closing brace.
	if strings.HasPrefix(start, "export interface") {
		return rest[:strings.Index(rest, "\n}\n")+3]
	}
	depth := 0
	for j := 0; j < len(rest); j++ {
		switch rest[j] {
		case '{':
			depth++
		case '}':
			depth--
		case ';':
			if depth == 0 {
				return rest[:j+1]
			}
		}
	}
	t.Fatalf("unterminated %q", start)
	return ""
}

func flat(s string) string { return strings.Join(strings.Fields(s), " ") }

func TestFixtureAnswers(t *testing.T) {
	src := fixture(t)
	for _, c := range []struct{ start, want string }{
		{"'GET /struct'", "'GET /struct': Thing;"},
		// Error answers (writeError, a 4xx) are left out; nested literals become objects.
		{"'GET /literal'", "'GET /literal': { a: number; b: { c: string; }; things: Thing[]; };"},
		// A key set after the literal is optional.
		{"'GET /built'", "'GET /built': { a: boolean; b?: string; };"},
		// A helper's parameter map spread in: the caller's members.
		{"'GET /spread'", "'GET /spread': { base: string; extra: number; };"},
		// A helper writing its parameters: the caller's status and value.
		{"'GET /helper'", "'GET /helper': Extra;"},
		{"'DELETE /thing'", "'DELETE /thing': void;"},
		// Bytes json.Marshal made, written later.
		{"'GET /raw'", "'GET /raw': Extra;"},
		// An interface variable: the values set on it, null when it has none.
		{"'GET /iface'", "'GET /iface': { next: number | null; };"},
		// A same-package call that answers a map: its return, the error return left out.
		{"'GET /call'", "'GET /call': { built: number; };"},
		// A handler made by a call: the function literal it returns.
		{"'PUT /wrapped'", "'PUT /wrapped': { kind: string; };"},
		{"'POST /body'", "'POST /body': void;"},
		// A status in a variable counts.
		{"'GET /status'", "'GET /status': Extra;"},
		// Keys a helper sets on the caller's map (one from a call's second result) are optional members.
		{"'POST /signin'", "'POST /signin': { status: string; token?: string; session?: number; };"},
		// A wrapper calling its handler through a variable: the handler's answer.
		{"'DELETE /wrapped'", "'DELETE /wrapped': void;"},
		// A map variable given a second literal: either one.
		{"'GET /either'", "'GET /either': { ok: boolean; } | { ok: boolean; reason: string; };"},
		// Assignments the walk can't read leave the Go type.
		{"'GET /mixed'", "'GET /mixed': Record<string, unknown>;"},
		{"'GET /pair'", "'GET /pair': { v: unknown; };"},
		{"'GET /commaok'", "'GET /commaok': { v: unknown; };"},
	} {
		if got := flat(entry(t, src, "\t"+c.start)); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.start, got, c.want)
		}
	}
	other := entry(t, src, "export type ApiOtherRoutes")
	if !strings.Contains(other, "'GET /file'") || strings.Count(other, "|") != 1 {
		t.Errorf("other routes: %s", other)
	}
	bodies := entry(t, src, "export interface ApiBodies")
	if !strings.Contains(bodies, "'POST /body': BodyIn;") {
		t.Errorf("bodies: %s", bodies)
	}
}

func TestFixtureMembers(t *testing.T) {
	src := fixture(t)
	got := flat(entry(t, src, "export interface Thing {"))
	want := flat(`export interface Thing {
		kind: string;
		more?: number;
		id: number;
		name?: string;
		parent: Thing | null;
		note?: string;
		data: string;
		at: string;
		raw: unknown;
		tags: Record<string, number[]>;
		count: string;
		Untagged: boolean;
		opt: (number | null)[];
		big: string | null;
		span: [number, number];
	}`)
	if got != want {
		t.Errorf("Thing:\n got %s\nwant %s", got, want)
	}
}

func TestHeaderMarksGenerated(t *testing.T) {
	// The file-size guard (apps/web/tests/repo/fileSize.test.ts) and the
	// linters skip a file whose first lines say it is generated.
	if !regexp.MustCompile(`(?m)^// Code generated .* DO NOT EDIT\.$`).MatchString(header) {
		t.Fatal("header does not mark the file as generated")
	}
}

// members lists the top-level member names of an object type written in an override.
func members(ts string) (required, optional []string) {
	ts = regexp.MustCompile(`\{\{[^}]*\}\}`).ReplaceAllString(ts, "T")
	depth := 0
	start := 0
	for i := 0; i < len(ts); i++ {
		switch ts[i] {
		case '{':
			depth++
			if depth == 1 {
				start = i + 1
			}
		case '}':
			depth--
		case ';':
			if depth != 1 {
				continue
			}
			fallthrough
		default:
			if depth == 1 && (ts[i] == ';' || i+1 < len(ts) && ts[i+1] == '}') {
				m := strings.TrimSpace(ts[start : i+1])
				m = strings.TrimSuffix(m, ";")
				if name, _, ok := strings.Cut(m, ":"); ok {
					name = strings.TrimSpace(name)
					if n, ok := strings.CutSuffix(name, "?"); ok {
						optional = append(optional, n)
					} else {
						required = append(required, name)
					}
				}
				start = i + 1
			}
		}
	}
	return required, optional
}

// The hand-written overrides name the members their marshallers write.
func TestOverridesMatchMarshal(t *testing.T) {
	raw, err := json.Marshal(safety.Report{})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	required, optional := members(overrides["qinqin/internal/safety.Report"])
	for _, k := range required {
		if _, ok := got[k]; !ok {
			t.Errorf("safety.Report override names %q, which its MarshalJSON does not write", k)
		}
	}
	for k := range got {
		if !slices.Contains(required, k) && !slices.Contains(optional, k) {
			t.Errorf("safety.Report writes %q, which its override does not name", k)
		}
	}
	if !slices.Contains(optional, "reporter") {
		t.Error("safety.Report override: reporter is optional (only the server's view has it)")
	}
	a, err := json.Marshal(profiles.Audience(0))
	if err != nil || a[0] != '"' || overrides["qinqin/internal/profiles.Audience"] != "string" {
		t.Errorf("profiles.Audience writes %s; its override says %s", a, overrides["qinqin/internal/profiles.Audience"])
	}
}
