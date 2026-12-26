package main

// The levels command (R5b, #718): ru-levels, a levels pack of OpenRussian's
// A1–C2 word levels ("OpenRussian levels (not official ТРКИ levels)"),
// from the owner's export of OpenRussian's database (openrussian-levels/,
// pinned in levels-pin.json), keyed to the words of ru-words by their
// written and stressed forms. A Russian workspace then has level decks under
// Ready-made decks (the server's level import, unchanged), and the course
// (R16) can fill from the scheme. The teacher review's placements are read
// from levels-overrides.tsv; OpenRussian's data is never edited.

import (
	"bufio"
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"qinqin/tools/internal/packkit"
)

const (
	idLevels   = "ru-levels"
	levelsName = "OpenRussian levels (not official ТРКИ levels)"
	// levelsCSVKey and levelsLicenceKey name the export and its licence in
	// levels-pin.json's files, relative to the pin's directory.
	levelsCSVKey     = "openrussian-levels/words-levels.csv"
	levelsLicenceKey = "openrussian-levels/LICENSE"
	// levelsHeader is the export's header row (openrussian-levels/README.md).
	levelsHeader = "id,bare,accented,rank,level"
	// maxLevelsRows and maxLevelsField bound the export a build reads.
	maxLevelsRows  = 1_000_000
	maxLevelsField = 200
	// removeLevel in levels-overrides.tsv takes a word out of every level.
	removeLevel = "-"
)

// levelNames are the levels in order, easiest first.
var levelNames = []string{"A1", "A2", "B1", "B2", "C1", "C2"}

func levelIndex(name string) int { return slices.Index(levelNames, name) }

type levelsConfig struct {
	words                                wordPacks
	export, pin, overrides, version, out string
}

const levelsUsage = `usage (from server/):
  go run ./tools/russianpacks levels --words <ru-words dir> [--words <ru-words-wiktionary dir>] --openrussian-words <words-levels.csv> --version <version> --out <dir> [--levels-pin <json>] [--overrides <tsv>]`

func runLevels(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("levels", flag.ContinueOnError)
	fs.SetOutput(out)
	var c levelsConfig
	fs.Var(&c.words, "words", "a word pack (a directory with dictionary.json) as build writes it: ru-words, and again for ru-words-wiktionary")
	fs.StringVar(&c.export, "openrussian-words", "", "OpenRussian's levels and rank export (words-levels.csv, the asset levels-pin.json pins)")
	fs.StringVar(&c.pin, "levels-pin", "tools/russianpacks/levels-pin.json", "the pin of the export (its size and SHA-256, and its LICENSE's)")
	fs.StringVar(&c.overrides, "overrides", "tools/russianpacks/levels-overrides.tsv", "the teacher review's level placements (REVIEW.md)")
	fs.StringVar(&c.version, "version", "", "the pack's version")
	fs.StringVar(&c.out, "out", "", "the directory to write ru-levels and REPORT-levels.md into")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("levels takes no arguments, only flags\n%s", levelsUsage)
	}
	if len(c.words) == 0 || c.export == "" || c.pin == "" || c.version == "" || c.out == "" {
		return fmt.Errorf("levels needs --words, --openrussian-words, --levels-pin, --version and --out\n%s", levelsUsage)
	}
	return buildLevels(c, out)
}

// levelsPinFile is one file of levels-pin.json.
type levelsPinFile struct {
	Bytes   int64  `json:"bytes"`
	SHA256  string `json:"sha256"`
	URL     string `json:"url,omitempty"`
	Release string `json:"release,omitempty"`
}

// levelsPin is levels-pin.json: where the export comes from, its licence as
// read, its row count, and the size and SHA-256 of the CSV and its LICENSE.
type levelsPin struct {
	Source           string                   `json:"source"`
	LicenceStatement string                   `json:"licenceStatement"`
	ExportDate       string                   `json:"exportDate"`
	Licence          string                   `json:"licence"`
	Rows             int                      `json:"rows"`
	Files            map[string]levelsPinFile `json:"files"`
}

// fileMatches reports the size and SHA-256 of path against f.
func fileMatches(path string, f levelsPinFile) error {
	r, err := os.Open(path)
	if err != nil {
		return err
	}
	defer r.Close()
	h := sha256.New()
	n, err := io.Copy(h, r)
	if err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); n != f.Bytes || got != f.SHA256 {
		return fmt.Errorf("%s: %d bytes, sha256 %s; the pin says %d bytes, sha256 %s", path, n, got, f.Bytes, f.SHA256)
	}
	return nil
}

// checkLevelsPin reads the pin and checks the export against it, and the
// LICENSE beside the pin (openrussian-levels/LICENSE) against its line.
func checkLevelsPin(path, export string) (levelsPin, error) {
	var p levelsPin
	b, err := os.ReadFile(path)
	if err != nil {
		return p, err
	}
	if err := json.Unmarshal(b, &p); err != nil {
		return p, fmt.Errorf("%s: %w", path, err)
	}
	csvPin, okCSV := p.Files[levelsCSVKey]
	licPin, okLic := p.Files[levelsLicenceKey]
	if p.Source == "" || p.ExportDate == "" || p.Rows <= 0 || p.Licence != "CC BY-SA 4.0" || !okCSV || !okLic ||
		csvPin.Bytes <= 0 || csvPin.SHA256 == "" || licPin.Bytes <= 0 || licPin.SHA256 == "" {
		return p, fmt.Errorf("%s: needs the source, the export date, the row count, the licence CC BY-SA 4.0 and the size and SHA-256 of %s and %s",
			path, levelsCSVKey, levelsLicenceKey)
	}
	if err := fileMatches(export, csvPin); err != nil {
		where := "the pinned file"
		if csvPin.URL != "" {
			where = csvPin.URL
		}
		return p, fmt.Errorf("%w: download %s", err, where)
	}
	if err := fileMatches(filepath.Join(filepath.Dir(path), levelsLicenceKey), licPin); err != nil {
		return p, err
	}
	return p, nil
}

// levelsRow is one row of the export that has a level.
type levelsRow struct {
	id, rank       int // rank 0: none
	bare, accented string
	level          int
}

// readLevelsExport reads the export (openrussian-levels/README.md: a header,
// five columns, an empty field a NULL) and returns the rows with a level.
// Every row is checked: an id, a rank that is empty or a positive number, a
// level that is empty or one of A1–C2, and no field over maxLevelsField
// bytes; rows counts all of them.
func readLevelsExport(r io.Reader) (out []levelsRow, rows int, err error) {
	cr := csv.NewReader(bufio.NewReader(r))
	cr.FieldsPerRecord = 5
	cr.ReuseRecord = true
	head, err := cr.Read()
	if err != nil {
		return nil, 0, fmt.Errorf("the header: %w", err)
	}
	if strings.Join(head, ",") != levelsHeader {
		return nil, 0, fmt.Errorf("the header is %q, want %q", strings.Join(head, ","), levelsHeader)
	}
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, rows, err
		}
		rows++
		line, _ := cr.FieldPos(0)
		if rows > maxLevelsRows {
			return nil, rows, fmt.Errorf("more than %d rows", maxLevelsRows)
		}
		for _, f := range rec {
			if len(f) > maxLevelsField || !utf8.ValidString(f) {
				return nil, rows, fmt.Errorf("line %d: a field over %d bytes or not UTF-8", line, maxLevelsField)
			}
		}
		id, err := strconv.Atoi(rec[0])
		if err != nil || id <= 0 {
			return nil, rows, fmt.Errorf("line %d: id %q", line, rec[0])
		}
		rank := 0
		if rec[3] != "" {
			if rank, err = strconv.Atoi(rec[3]); err != nil || rank <= 0 {
				return nil, rows, fmt.Errorf("line %d: rank %q", line, rec[3])
			}
		}
		if rec[4] == "" {
			continue
		}
		lv := levelIndex(rec[4])
		if lv < 0 {
			return nil, rows, fmt.Errorf("line %d: level %q, want one of %s or nothing", line, rec[4], strings.Join(levelNames, ", "))
		}
		if strings.TrimSpace(rec[1]) == "" || strings.TrimSpace(rec[2]) == "" {
			return nil, rows, fmt.Errorf("line %d: a level without a word", line)
		}
		out = append(out, levelsRow{id: id, rank: rank, bare: strings.TrimSpace(rec[1]), accented: strings.TrimSpace(rec[2]), level: lv})
	}
	return out, rows, nil
}

// levelWord is a ru-words word as a level lists it: its written and stressed
// forms, which a levels pack entry names ({"form", "reading"}).
type levelWord struct{ written, stress string }

// wordIndex finds ru-words words by stressed and by written form, in the
// packs' order (the order the server resolves a written form in).
type wordIndex struct {
	keys      map[levelWord][]string // a word's ru-words keys (стать|verb, стать|noun)
	byStress  map[string][]levelWord
	byWritten map[string][]levelWord
	entries   int
}

func newWordIndex() *wordIndex {
	return &wordIndex{keys: map[levelWord][]string{}, byStress: map[string][]levelWord{}, byWritten: map[string][]levelWord{}}
}

func (ix *wordIndex) addWords(dir string) error {
	path := filepath.Join(dir, "dictionary.json")
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var f struct{ Entries []dictLine }
	if err := json.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	for _, l := range f.Entries {
		if l.Key == "" || len(l.Readings) == 0 || l.Readings[0].Type != readingStress {
			return fmt.Errorf("%s: %q has no key or stressed form: not a ru-words pack", path, l.Written)
		}
		w := levelWord{l.Written, l.Readings[0].Value}
		if _, ok := ix.keys[w]; !ok {
			ix.byStress[w.stress] = append(ix.byStress[w.stress], w)
			ix.byWritten[w.written] = append(ix.byWritten[w.written], w)
		}
		if !slices.Contains(ix.keys[w], l.Key) {
			ix.keys[w] = append(ix.keys[w], l.Key)
			ix.entries++
		}
	}
	if len(f.Entries) == 0 {
		return fmt.Errorf("%s: no words", path)
	}
	return nil
}

// levelOverride is a line of levels-overrides.tsv: a word by its stressed
// form as ru-words writes it, its level (or removeLevel) and the reason.
type levelOverride struct {
	stress, level, reason string
	line                  int
}

// readLevelOverrides reads levels-overrides.tsv: tab-separated stressed
// form, level (A1–C2, or - for none) and reason; # starts a comment.
func readLevelOverrides(path string) ([]levelOverride, error) {
	if path == "" {
		return nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []levelOverride
	seen := map[string]int{}
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 3 || strings.TrimSpace(cols[0]) == "" || strings.TrimSpace(cols[2]) == "" {
			return nil, fmt.Errorf("%s:%d: want the stressed form, the level (A1–C2 or -) and the reason, tab-separated", path, n)
		}
		o := levelOverride{stress: strings.TrimSpace(cols[0]), level: strings.TrimSpace(cols[1]), reason: strings.TrimSpace(cols[2]), line: n}
		if o.level != removeLevel && levelIndex(o.level) < 0 {
			return nil, fmt.Errorf("%s:%d: level %q, want one of %s or %s", path, n, o.level, strings.Join(levelNames, ", "), removeLevel)
		}
		if strings.ContainsRune(o.stress, sourceMark) {
			return nil, fmt.Errorf("%s:%d: %s: write the stress as ru-words does (U+0301), not with an apostrophe", path, n, o.stress)
		}
		if prev, dup := seen[o.stress]; dup {
			return nil, fmt.Errorf("%s:%d: %s is on line %d too", path, n, o.stress, prev)
		}
		seen[o.stress] = n
		out = append(out, o)
	}
	return out, sc.Err()
}

// placed is a word's level and its best (lowest) OpenRussian rank.
type placed struct {
	level, rank int
}

type levelsStats struct {
	rows, withLevel      int
	byLevel              [6]int // the export's words per level
	byStress, byWritten  int
	unmatched, ambiguous []string
	overrides            []string // "word: B1 → A1" per applied line
	unchanged            []string // lines that set the level the word had
	removed, added       int
	homographs           []string // written forms with words at different levels
	final                [6]int
}

// placeLevels gives each word of ru-words the lowest level of the export's
// rows that name it: by its stressed form as build converts the accented
// column, or else by the written form when all the words of that form share
// one stressed form (the review corrected a stress, or the export's own ё);
// rows naming no word, or several, are reported.
func placeLevels(rows []levelsRow, ix *wordIndex, st *levelsStats) map[levelWord]placed {
	out := map[levelWord]placed{}
	put := func(w levelWord, r levelsRow) {
		rank := r.rank
		if rank == 0 {
			rank = math.MaxInt32
		}
		p, ok := out[w]
		if !ok {
			out[w] = placed{r.level, rank}
			return
		}
		out[w] = placed{min(p.level, r.level), min(p.rank, rank)}
	}
	for _, r := range rows {
		st.byLevel[r.level]++
		var sst stressStats
		written, stress := headword(r.bare, r.accented, &sst)
		if ws := ix.byStress[stress]; len(ws) > 0 {
			st.byStress++
			for _, w := range ws {
				put(w, r)
			}
			continue
		}
		ws := ix.byWritten[written]
		stresses := map[string]bool{}
		for _, w := range ws {
			stresses[w.stress] = true
		}
		switch {
		case len(ws) == 0:
			st.unmatched = append(st.unmatched, fmt.Sprintf("%s %s", r.accented, levelNames[r.level]))
		case len(stresses) > 1:
			st.ambiguous = append(st.ambiguous, fmt.Sprintf("%s %s", r.accented, levelNames[r.level]))
		default:
			st.byWritten++
			for _, w := range ws {
				put(w, r)
			}
		}
	}
	return out
}

// applyLevelOverrides moves, adds or removes the words the lines name. A
// line naming no word of ru-words is an error: the review placed a word the
// packs do not have.
func applyLevelOverrides(placedWords map[levelWord]placed, ov []levelOverride, ix *wordIndex, st *levelsStats) error {
	for _, o := range ov {
		ws := ix.byStress[o.stress]
		if len(ws) == 0 {
			return fmt.Errorf("levels-overrides.tsv:%d: %s is no stressed form of ru-words", o.line, o.stress)
		}
		for _, w := range ws {
			p, had := placedWords[w]
			from := removeLevel
			if had {
				from = levelNames[p.level]
			}
			switch {
			case from == o.level:
				st.unchanged = append(st.unchanged, w.stress+" "+o.level)
				continue
			case o.level == removeLevel:
				delete(placedWords, w)
				st.removed++
			default:
				if !had {
					p.rank = math.MaxInt32
					st.added++
				}
				p.level = levelIndex(o.level)
				placedWords[w] = p
			}
			st.overrides = append(st.overrides, fmt.Sprintf("%s: %s → %s", w.stress, from, o.level))
		}
	}
	return nil
}

// levelsEntry is an entry of levels.json.
type levelsEntry struct {
	Form    string `json:"form"`
	Reading string `json:"reading"`
}

// levelsJSON writes levels.json: the six levels in order, each with its
// words by OpenRussian's rank (words without one last), then written and
// stressed form; one entry per line, as the other levels packs.
func levelsJSON(placedWords map[levelWord]placed, st *levelsStats) ([]byte, error) {
	byLevel := make([][]levelWord, len(levelNames))
	for w, p := range placedWords {
		byLevel[p.level] = append(byLevel[p.level], w)
	}
	var b bytes.Buffer
	b.WriteString("{\n\t\"unit\": \"word\",\n\t\"levels\": [\n")
	for i, name := range levelNames {
		ws := byLevel[i]
		slices.SortFunc(ws, func(a, c levelWord) int {
			return cmp.Or(cmp.Compare(placedWords[a].rank, placedWords[c].rank), cmp.Compare(a.written, c.written), cmp.Compare(a.stress, c.stress))
		})
		st.final[i] = len(ws)
		fmt.Fprintf(&b, "\t\t{\n\t\t\t\"name\": %q,\n\t\t\t\"entries\": [\n", name)
		for j, w := range ws {
			e, err := packkit.Marshal(levelsEntry{w.written, w.stress}, "")
			if err != nil {
				return nil, err
			}
			b.WriteString("\t\t\t\t")
			b.Write(bytes.TrimSuffix(e, []byte("\n")))
			if j < len(ws)-1 {
				b.WriteByte(',')
			}
			b.WriteByte('\n')
		}
		b.WriteString("\t\t\t]\n\t\t}")
		if i < len(levelNames)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("\t]\n}\n")
	return b.Bytes(), nil
}

// homographLevels lists the written forms whose words sit at different
// levels: the server resolves a level entry by its written form to the first
// word of that form (the reading compares without its marks, R5a.4), so the
// form takes the lowest of their levels and the first word alone.
func homographLevels(placedWords map[levelWord]placed) []string {
	byWritten := map[string][]levelWord{}
	for w := range placedWords {
		byWritten[w.written] = append(byWritten[w.written], w)
	}
	var out []string
	for _, written := range slices.Sorted(maps.Keys(byWritten)) {
		ws := byWritten[written]
		if len(ws) < 2 {
			continue
		}
		slices.SortFunc(ws, func(a, b levelWord) int { return cmp.Compare(a.stress, b.stress) })
		var parts []string
		differ := false
		for _, w := range ws {
			parts = append(parts, w.stress+" "+levelNames[placedWords[w].level])
			differ = differ || placedWords[w].level != placedWords[ws[0]].level
		}
		if differ {
			out = append(out, strings.Join(parts, ", "))
		}
	}
	return out
}

func levelsManifest(version string, pin levelsPin, words, moved int) packkit.Manifest {
	return packkit.Manifest{
		ID: idLevels, Name: levelsName, Version: version, Type: "levels",
		Language: "ru", License: "CC BY-SA 4.0", Format: "json",
		Attribution: "OpenRussian.org (" + openRussianLevelsURL + ") and its contributors: the word levels of its database (" + pin.Source +
			", exported " + pin.ExportDate + "); the words and their stress from OpenRussian's export (" + exportURL + ", the ru-words pack)",
		Notice: "OpenRussian's A1–C2 word levels, not the official ТРКИ (TORFL) levels: [OpenRussian](" + openRussianLevelsURL + ")'s own " +
			"placement of words in its database (exported " + pin.ExportDate + "), shared under [CC BY-SA 4.0](" + bySA4URI + "). " +
			"qinqin matched them to the words of ru-words by their stressed form; the pack holds " + strconv.Itoa(words) + " words. " +
			"A reviewed list of placements changes the level of " + strconv.Itoa(moved) + " of them, mostly basic words OpenRussian puts " +
			"at a higher level; the other levels are OpenRussian's. The placements were reviewed by agents acting as native-speaker " +
			"teachers of Russian, not yet by a person.",
	}
}

// openRussianLevelsURL is the site whose database the levels come from.
const openRussianLevelsURL = "https://openrussian.org"

func buildLevels(c levelsConfig, out io.Writer) error {
	pin, err := checkLevelsPin(c.pin, c.export)
	if err != nil {
		return err
	}
	ix := newWordIndex()
	for _, w := range c.words {
		if err := ix.addWords(w); err != nil {
			return err
		}
	}
	ov, err := readLevelOverrides(c.overrides)
	if err != nil {
		return err
	}
	f, err := os.Open(c.export)
	if err != nil {
		return err
	}
	defer f.Close()
	rows, all, err := readLevelsExport(f)
	if err != nil {
		return fmt.Errorf("%s: %w", c.export, err)
	}
	if all != pin.Rows {
		return fmt.Errorf("%s: %d rows; the pin says %d", c.export, all, pin.Rows)
	}
	st := levelsStats{rows: all, withLevel: len(rows)}
	placedWords := placeLevels(rows, ix, &st)
	if err := applyLevelOverrides(placedWords, ov, ix, &st); err != nil {
		return err
	}
	if len(placedWords) == 0 {
		return fmt.Errorf("%s: no level word matched a word of ru-words", c.export)
	}
	st.homographs = homographLevels(placedWords)
	data, err := levelsJSON(placedWords, &st)
	if err != nil {
		return err
	}
	report := levelsReport(c, pin, ix, st)
	fmt.Fprint(out, report)
	m := levelsManifest(c.version, pin, len(placedWords), len(st.overrides))
	csvPin := pin.Files[levelsCSVKey]
	inputs := fmt.Sprintf("Input: OpenRussian's levels and rank export (%s, exported %s; %s, %d bytes, SHA-256 %s; server/tools/russianpacks/levels-pin.json), and ru-words",
		pin.Source, pin.ExportDate, cmp.Or(csvPin.URL, levelsCSVKey), csvPin.Bytes, csvPin.SHA256)
	if err := os.MkdirAll(c.out, 0o755); err != nil {
		return err
	}
	if err := packkit.WritePack(filepath.Join(c.out, idLevels), m, map[string][]byte{
		"levels.json": data,
		"LICENSE": []byte(bySALicence("the word levels in this directory (levels.json), from OpenRussian's database (" + pin.Source +
			"), with the words and stress of OpenRussian's export (" + exportURL + ").")),
		"ATTRIBUTION.md": []byte(attribution(m, inputs, fmt.Sprintf("Licence statement: %s (read %s)", pin.LicenceStatement, pin.ExportDate),
			fmt.Sprintf("%d words in six levels; placements from server/tools/russianpacks/levels-overrides.tsv: %d", len(placedWords), len(st.overrides)))),
	}); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(c.out, "REPORT-levels.md"), []byte(report), 0o644)
}

func levelsReport(c levelsConfig, pin levelsPin, ix *wordIndex, st levelsStats) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# ru-levels %s\n\n", c.version)
	fmt.Fprintf(&b, "OpenRussian's levels and rank export (%s, exported %s): %d rows, %d with a level; %d ru-words entries.\n\n",
		pin.Source, pin.ExportDate, st.rows, st.withLevel, ix.entries)
	b.WriteString("## The export's levels\n\n")
	for i, name := range levelNames {
		fmt.Fprintf(&b, "- %s: %d\n", name, st.byLevel[i])
	}
	b.WriteString("\n## Matching the words of ru-words\n\n")
	fmt.Fprintf(&b, "- by the stressed form: %d\n", st.byStress)
	fmt.Fprintf(&b, "- by the written form (one stressed form of it in ru-words): %d\n", st.byWritten)
	fmt.Fprintf(&b, "- written forms of several stressed forms, none the export's (left out): %d %s\n", len(st.ambiguous), strings.Join(st.ambiguous, ", "))
	fmt.Fprintf(&b, "- no word of ru-words (left out): %d %s\n", len(st.unmatched), strings.Join(st.unmatched, ", "))
	b.WriteString("\n## Placements (levels-overrides.tsv)\n\n")
	fmt.Fprintf(&b, "- applied: %d (added %d, removed %d)\n", len(st.overrides), st.added, st.removed)
	fmt.Fprintf(&b, "- lines that set the level the word had: %d %s\n", len(st.unchanged), strings.Join(st.unchanged, ", "))
	if len(st.overrides) > 0 {
		b.WriteString("\n" + strings.Join(st.overrides, "\n") + "\n")
	}
	b.WriteString("\n## ru-levels\n\n")
	for i, name := range levelNames {
		fmt.Fprintf(&b, "- %s: %d\n", name, st.final[i])
	}
	fmt.Fprintf(&b, "\nWritten forms whose words sit at different levels (the server places the first word of the form, at the lowest): %d\n\n", len(st.homographs))
	for _, h := range st.homographs {
		b.WriteString("- " + h + "\n")
	}
	return b.String()
}
