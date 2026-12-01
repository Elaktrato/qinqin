package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Pin is pin.json: which kaikki.org extracts the tool reads. Only the pin
// command writes the hashes and dates; origins and dictionary refuse an
// extract until its hash, its date and the licence check are recorded.
type Pin struct {
	Source   string    `json:"source"`
	Licence  Licence   `json:"licence"`
	Extracts []Extract `json:"extracts"`
}

// Licence records the owner's licence check: the date kaikki.org's pages
// and Wiktionary's licensing page were read, and what they stated.
type Licence struct {
	Checked   string `json:"checked"`
	Statement string `json:"statement"`
}

// Extract is one kaikki.org per-language extract (JSONL, one wiktextract
// entry per line): its name (kaikki.org's language name), the Wiktionary
// language code of its entries, its URL, the date kaikki.org extracted it,
// the SHA-256 of the downloaded file, and the committed packs built from
// it (each must exist exactly when the extract is pinned, with manifest
// version = ExtractDate).
type Extract struct {
	Name        string   `json:"name"`
	Language    string   `json:"language"`
	URL         string   `json:"url"`
	ExtractDate string   `json:"extractDate"`
	SHA256      string   `json:"sha256"`
	Packs       []string `json:"packs,omitempty"`
}

var (
	isoDate  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	hexSum   = regexp.MustCompile(`^[0-9a-f]{64}$`)
	langCode = regexp.MustCompile(`^[a-z]{2,3}(-[a-z0-9]{2,8})*$`)
)

func validDate(s string) bool {
	if !isoDate.MatchString(s) {
		return false
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

// loadPin reads and checks pin.json strictly.
func loadPin(file string) (Pin, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return Pin{}, fmt.Errorf("pin: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var p Pin
	if err := dec.Decode(&p); err != nil {
		return Pin{}, fmt.Errorf("pin %s: %w", file, err)
	}
	if len(p.Extracts) == 0 {
		return Pin{}, fmt.Errorf("pin %s: no extracts", file)
	}
	seen := map[string]bool{}
	files := map[string]bool{}
	for i, e := range p.Extracts {
		switch {
		case e.Name == "":
			return Pin{}, fmt.Errorf("pin %s: extract %d has no name", file, i)
		case seen[e.Name]:
			return Pin{}, fmt.Errorf("pin %s: extract %s listed twice", file, e.Name)
		case !langCode.MatchString(e.Language):
			return Pin{}, fmt.Errorf("pin %s: extract %s: language %q is not a lowercase language code", file, e.Name, e.Language)
		case !strings.HasPrefix(e.URL, "https://"):
			return Pin{}, fmt.Errorf("pin %s: extract %s needs an https url", file, e.Name)
		case files[e.file()]:
			return Pin{}, fmt.Errorf("pin %s: extract %s: another extract has the file name %s", file, e.Name, e.file())
		}
		seen[e.Name], files[e.file()] = true, true
	}
	return p, nil
}

// save writes the pin as indented JSON with a final newline.
func (p Pin) save(file string) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(p); err != nil {
		return err
	}
	return os.WriteFile(file, buf.Bytes(), 0o644)
}

func (p Pin) extract(name string) (Extract, bool) {
	for _, e := range p.Extracts {
		if e.Name == name {
			return e, true
		}
	}
	return Extract{}, false
}

func (p Pin) names() []string {
	var out []string
	for _, e := range p.Extracts {
		out = append(out, e.Name)
	}
	return out
}

// statementProblem reports a licence statement that does not record what
// the owner read: empty, or still the shipped "To fill …" placeholder.
func statementProblem(s string) error {
	s = strings.TrimSpace(s)
	if s == "" || strings.HasPrefix(strings.ToLower(s), "to fill") {
		return fmt.Errorf("licence.statement in pin.json is a placeholder: replace it with what kaikki.org's pages (https://kaikki.org/dictionary/, https://kaikki.org/dictionary/rawdata.html) and Wiktionary's licensing page (https://en.wiktionary.org/wiki/Wiktionary:Copyrights) state about the data's licence and attribution")
	}
	return nil
}

// errUnpinned tells the owner to run the pin step.
var errUnpinned = errors.New("the extract is not pinned: run `go run ./tools/wiktionary pin --licence-checked YYYY-MM-DD --extract <name>` first, after reading kaikki.org's and Wiktionary's licence pages")

// requirePinned refuses an extract without its hash and date, or a pin
// without the licence check.
func (p Pin) requirePinned(e Extract) error {
	if err := statementProblem(p.Licence.Statement); err != nil {
		return err
	}
	switch {
	case !validDate(p.Licence.Checked):
		return fmt.Errorf("%w (licence.checked is %q)", errUnpinned, p.Licence.Checked)
	case !validDate(e.ExtractDate):
		return fmt.Errorf("%w (%s: extractDate is %q)", errUnpinned, e.Name, e.ExtractDate)
	case !hexSum.MatchString(e.SHA256):
		return fmt.Errorf("%w (%s has no SHA-256)", errUnpinned, e.Name)
	}
	return nil
}

// record stores what the pin command measured for one extract. A recorded
// hash that differs is a new extract: it is replaced only with repin.
func (p *Pin) record(name, sum, extractDate, licenceChecked string, repin bool) error {
	if !validDate(licenceChecked) {
		return fmt.Errorf("pin: --licence-checked %q is not a YYYY-MM-DD date", licenceChecked)
	}
	if !validDate(extractDate) {
		return fmt.Errorf("pin: extract date %q is not a YYYY-MM-DD date", extractDate)
	}
	if !hexSum.MatchString(sum) {
		return fmt.Errorf("pin: no SHA-256 measured for %s", name)
	}
	for i, e := range p.Extracts {
		if e.Name != name {
			continue
		}
		if e.SHA256 != "" && e.SHA256 != sum && !repin {
			return fmt.Errorf("pin: %s changed upstream (pinned %s, downloaded %s); this is a new extract: pass --repin to pin it", name, e.SHA256, sum)
		}
		p.Extracts[i].SHA256, p.Extracts[i].ExtractDate = sum, extractDate
		p.Licence.Checked = licenceChecked
		return nil
	}
	return fmt.Errorf("pin: no extract %s", name)
}

// file is the extract's local file name: the last element of its URL.
func (e Extract) file() string { return path.Base(e.URL) }

// sumFile returns the SHA-256 of a file as lowercase hex.
func sumFile(file string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// verify checks the extract's local copy in dir against its pinned hash.
func (e Extract) verify(dir string) error {
	file := filepath.Join(dir, e.file())
	sum, err := sumFile(file)
	if err != nil {
		return fmt.Errorf("verify %s: %w", e.Name, err)
	}
	if sum != e.SHA256 {
		return fmt.Errorf("verify %s: SHA-256 of %s is %s, pinned %s; the file is not the pinned extract (delete it to download again, or re-pin a new extract)", e.Name, file, sum, e.SHA256)
	}
	return nil
}
