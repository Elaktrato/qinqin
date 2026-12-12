package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/origins"
	"qinqin/internal/pack"
)

var update = flag.Bool("update", false, "rewrite testdata/golden")

// goldenHost is the test server's address, written as https://kaikki.test
// in the golden files (the port changes from run to run).
var goldenHost string

// server serves the test extracts with a Last-Modified date.
func server(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := os.ReadFile(filepath.Join("testdata", filepath.Base(r.URL.Path)))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Last-Modified", "Sun, 29 Nov 2026 06:00:00 GMT")
		w.Write(data)
	}))
	t.Cleanup(srv.Close)
	httpClient = srv.Client()
	goldenHost = srv.URL
	t.Cleanup(func() { httpClient = http.DefaultClient })
	return srv
}

// testRoot is a repository root with a pin.json naming the test server.
func testRoot(t *testing.T, srvURL, statement string) string {
	t.Helper()
	root := t.TempDir()
	p := Pin{
		Source:  srvURL + "/",
		Licence: Licence{Statement: statement},
		Extracts: []Extract{
			{Name: "Chinese", Language: "zh", URL: srvURL + "/kaikki-Chinese.jsonl", Packs: []string{originsPackID}},
			{Name: "Spanish", Language: "es", URL: srvURL + "/kaikki-Spanish.jsonl"},
		},
	}
	dir := filepath.Join(root, "server", "tools", "wiktionary")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := p.save(filepath.Join(dir, "pin.json")); err != nil {
		t.Fatal(err)
	}
	return root
}

func runCmd(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var log bytes.Buffer
	err := run(context.Background(), args, &log)
	return log.String(), err
}

func TestShippedPinIsUnpinnedWithAPlaceholder(t *testing.T) {
	p, err := loadPin("pin.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := statementProblem(p.Licence.Statement); err == nil {
		t.Error("the shipped statement is not the placeholder; a pin records what the owner read")
	}
	e, ok := p.extract(originsExtract)
	if !ok || e.Language != "zh" || len(e.Packs) != 1 || e.Packs[0] != originsPackID {
		t.Fatalf("the origins extract %+v", e)
	}
	if !strings.HasPrefix(e.URL, "https://kaikki.org/dictionary/Chinese/") {
		t.Errorf("url %s", e.URL)
	}
	// The Japanese extract feeds the pitch pack scripts/fetch-wiktionary-pitch.sh builds (#451).
	ja, ok := p.extract("Japanese")
	if !ok || ja.Language != "ja" || len(ja.Packs) != 1 || ja.Packs[0] != "wiktionary-pitch" ||
		ja.URL != "https://kaikki.org/dictionary/Japanese/kaikki.org-dictionary-Japanese.jsonl" {
		t.Fatalf("the Japanese extract %+v", ja)
	}
	if ja.SHA256 != "" || ja.ExtractDate != "" {
		t.Errorf("the shipped Japanese extract is pinned (%s, %s) but no pack was built", ja.SHA256, ja.ExtractDate)
	}
}

func TestPinThenOrigins(t *testing.T) {
	srv := server(t)
	root := testRoot(t, srv.URL, "To fill: what kaikki.org states")

	// The placeholder statement stops every command.
	for _, args := range [][]string{
		{"pin", "--root", root, "--licence-checked", "2026-12-01"},
		{"origins", "--root", root},
		{"dictionary", "--root", root, "--extract", "Spanish", "--id", "es-wiktionary", "--name", "x"},
	} {
		if _, err := runCmd(t, args...); err == nil || !strings.Contains(err.Error(), "statement") {
			t.Errorf("%s with the placeholder: %v", args[0], err)
		}
	}

	root = testRoot(t, srv.URL, "kaikki.org: the data is under the same licences as Wiktionary (test statement)")
	if _, err := runCmd(t, "origins", "--root", root); err == nil || !strings.Contains(err.Error(), "not pinned") {
		t.Fatalf("origins before pin: %v", err)
	}
	if _, err := runCmd(t, "pin", "--root", root); err == nil {
		t.Fatal("pin without --licence-checked")
	}
	if _, err := runCmd(t, "pin", "--root", root, "--licence-checked", "2026-12-01", "--extract", "Chinese"); err != nil {
		t.Fatal(err)
	}
	p, err := loadPin(filepath.Join(root, "server/tools/wiktionary/pin.json"))
	if err != nil {
		t.Fatal(err)
	}
	zh, _ := p.extract("Chinese")
	es, _ := p.extract("Spanish")
	data, _ := os.ReadFile("testdata/kaikki-Chinese.jsonl")
	sum := sha256.Sum256(data)
	if zh.SHA256 != hex.EncodeToString(sum[:]) || zh.ExtractDate != "2026-11-29" || p.Licence.Checked != "2026-12-01" {
		t.Errorf("pinned %+v, licence %+v", zh, p.Licence)
	}
	if es.SHA256 != "" {
		t.Errorf("--extract Chinese pinned Spanish too: %+v", es)
	}
	if _, err := os.Stat(filepath.Join(root, "plugins/upstream/wiktionary/kaikki-Chinese.jsonl")); err != nil {
		t.Errorf("the extract is not kept: %v", err)
	}

	log, err := runCmd(t, "origins", "--root", root)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "plugins/data", originsPackID)
	compareGolden(t, dir, originsPackID, "manifest.json", "origins.jsonl", "ATTRIBUTION.md")
	report, err := os.ReadFile(filepath.Join(root, "plugins/upstream/wiktionary", originsPackID+".report.md"))
	if err != nil {
		t.Fatal(err)
	}
	compareBytes(t, filepath.Join("testdata/golden", originsPackID+".report.md"), report)
	if !strings.Contains(log, "11 records") {
		t.Errorf("log %q", log)
	}

	// The pack reads back through the contract's reader.
	f, err := os.Open(filepath.Join(dir, origins.File))
	if err != nil {
		t.Fatal(err)
	}
	recs, err := origins.Parse(f)
	f.Close()
	if err != nil || len(recs) != 11 {
		t.Fatalf("Parse: %d records, %v", len(recs), err)
	}
	// The manifest's notice follows the server's rules; LICENSE is the legal code.
	var m manifest
	raw, _ := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	if err := pack.ValidateNotice(m.Notice); err != nil {
		t.Error(err)
	}
	for _, want := range []string{"[Wiktionary](https://en.wiktionary.org)", "CC BY-SA 4.0", "kaikki.org", "2026-11-29", "may contain errors", "same licence"} {
		if !strings.Contains(m.Notice, want) {
			t.Errorf("notice lacks %q", want)
		}
	}
	licence, _ := os.ReadFile(filepath.Join(dir, "LICENSE"))
	jmdict, err := os.ReadFile("../../../plugins/data/jmdict/LICENSE")
	if err != nil || !bytes.Equal(licence, jmdict) {
		t.Error("LICENSE is not the CC BY-SA 4.0 legal code the other packs ship")
	}
	// No staging directory is left behind.
	if left, _ := filepath.Glob(filepath.Join(root, "plugins/upstream/wiktionary/.stage-*")); len(left) != 0 {
		t.Errorf("staging left: %v", left)
	}

	// The same extract gives the same bytes.
	before, _ := os.ReadFile(filepath.Join(dir, origins.File))
	if _, err := runCmd(t, "origins", "--root", root); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(filepath.Join(dir, origins.File))
	if !bytes.Equal(before, after) {
		t.Error("a second run wrote different bytes")
	}

	// A changed local extract is refused.
	local := filepath.Join(root, "plugins/upstream/wiktionary/kaikki-Chinese.jsonl")
	if err := os.WriteFile(local, append(data, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runCmd(t, "origins", "--root", root); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Errorf("a changed extract: %v", err)
	}
	// Re-pinning a changed upstream file needs --repin.
	os.Remove(local)
	pinFile := filepath.Join(root, "server/tools/wiktionary/pin.json")
	p, _ = loadPin(pinFile)
	for i := range p.Extracts {
		if p.Extracts[i].Name == "Chinese" {
			p.Extracts[i].SHA256 = strings.Repeat("0", 64)
		}
	}
	p.save(pinFile)
	if _, err := runCmd(t, "pin", "--root", root, "--licence-checked", "2026-12-01", "--extract", "Chinese"); err == nil || !strings.Contains(err.Error(), "--repin") {
		t.Errorf("a changed upstream: %v", err)
	}
	// The build of a missing local copy downloads it and checks the hash.
	if _, err := runCmd(t, "origins", "--root", root); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Errorf("a download that is not the pinned file: %v", err)
	}
}

func TestDictionary(t *testing.T) {
	srv := server(t)
	root := testRoot(t, srv.URL, "kaikki.org: test statement")
	if _, err := runCmd(t, "dictionary", "--root", root, "--extract", "Spanish", "--id", "es-wiktionary", "--name", "Spanish Wiktionary"); err == nil {
		t.Fatal("dictionary of an unpinned extract")
	}
	if _, err := runCmd(t, "pin", "--root", root, "--licence-checked", "2026-12-01", "--extract", "Spanish"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]string{{"--id", "Es Wiktionary", "--name", "x"}, {"--id", "es-wiktionary"}, {"--id", "es-wiktionary", "--name", "x", "--extract", "Klingon"}} {
		args := append([]string{"dictionary", "--root", root, "--extract", "Spanish"}, bad...)
		if _, err := runCmd(t, args...); err == nil {
			t.Errorf("accepted %v", bad)
		}
	}
	log, err := runCmd(t, "dictionary", "--root", root, "--extract", "Spanish", "--id", "es-wiktionary", "--name", "Spanish Wiktionary")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "plugins/upstream/wiktionary/packs/es-wiktionary")
	compareGolden(t, dir, "es-wiktionary", "manifest.json", "dictionary.json", "ATTRIBUTION.md")
	if !strings.Contains(log, "6 senses") {
		t.Errorf("log %q", log)
	}
	if _, err := os.Stat(filepath.Join(root, "plugins/data/es-wiktionary")); err == nil {
		t.Error("the dictionary was written to plugins/data")
	}
	// The pack loads as a dictionary pack.
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if p.Type != pack.TypeDictionary || p.Format != pack.FormatJSON || p.Language != "es" || p.Version != "2026-11-29" {
		t.Errorf("manifest %+v", p.Manifest)
	}
	// And imports: one sense per line, the lines of a word merged.
	res, err := dict.ImportLexicon(context.Background(), dbtest.Open(t), &p)
	if err != nil {
		t.Fatal(err)
	}
	if res.Senses != 6 {
		t.Errorf("imported %+v, want 6 senses", res)
	}
}

func compareGolden(t *testing.T, dir, name string, files ...string) {
	t.Helper()
	for _, f := range files {
		got, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			t.Fatal(err)
		}
		compareBytes(t, filepath.Join("testdata/golden", name, f), got)
	}
}

func compareBytes(t *testing.T, golden string, got []byte) {
	t.Helper()
	if goldenHost != "" {
		got = bytes.ReplaceAll(got, []byte(goldenHost), []byte("https://kaikki.test"))
	}
	if *update {
		os.MkdirAll(filepath.Dir(golden), 0o755)
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v (run with -update)", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s differs:\n%s", golden, got)
	}
}
