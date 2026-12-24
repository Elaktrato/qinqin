package main

// The aipack command (Korean plan, ko-de-ai): the German meanings an AI
// model (Claude) wrote for qinqin for the beginner and intermediate krdict
// words, from the input batches ai-input writes (aiinput.go): krdict's
// English and Spanish equivalents and its English and Korean definitions.
// krdict has no German and German Wiktionary almost no Korean, so the
// German comes from krdict's own text, and the pack keeps its licence,
// CC BY-SA 2.0 KR. The answers are committed beside this file
// (ai-glosses-de.jsonl.gz, one JSON object per line, sorted by key); the
// korean-packs workflow builds the pack from them and the ko-words of its
// build, so it is a remote pack like the others.

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/tools/internal/packkit"
)

const idMeaningDEAI = "ko-de-ai"

const aiPackUsage = `usage (from server/):
  go run ./tools/koreanpacks aipack --words <ko-words dir> [--meanings <krdict-en dir>] --glosses tools/koreanpacks/ai-glosses-de.jsonl.gz --version <version> --out <dir>`

// aiAnswer is one line of ai-glosses-de.jsonl(.gz): a ko-words entry by its
// key and headword, its German meanings, one list per sense in the order of
// the input batch's senses, and an optional note of the writer (never
// shipped).
type aiAnswer struct {
	Key    string     `json:"key"`
	Word   string     `json:"word"`
	Senses [][]string `json:"senses"`
	Note   string     `json:"note,omitempty"`
}

type aiPackStats struct {
	lines, words, senses, glosses     int
	unknownKey, wrongWord, empty      int
	hangul, dropped, emptySenses, cut int
	countDiffers, noEnglish           int
	countDiffersSample                []string
}

type aiPackConfig struct {
	words, meanings, glosses, version, out, pin string
}

func runAIPack(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("aipack", flag.ContinueOnError)
	fs.SetOutput(out)
	var c aiPackConfig
	fs.StringVar(&c.words, "words", "", "ko-words as build writes it (the keys the answers name)")
	fs.StringVar(&c.meanings, "meanings", "", "krdict-en as build writes it: the report counts the answers whose sense count differs from its")
	fs.StringVar(&c.glosses, "glosses", "", "the AI's answers (JSONL, plain or .gz)")
	fs.StringVar(&c.version, "version", "", "the pack's version")
	fs.StringVar(&c.out, "out", "", "the directory to write ko-de-ai into")
	fs.StringVar(&c.pin, "pin", "tools/koreanpacks/pin.json", "the pin of the krdict export ko-words was built from (for the credit)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 || c.words == "" || c.glosses == "" || c.version == "" || c.out == "" {
		return errors.New("aipack needs --words, --glosses, --version and --out\n" + aiPackUsage)
	}
	return buildAIPack(c, out)
}

func buildAIPack(c aiPackConfig, out io.Writer) error {
	words, err := readWordPack(c.words)
	if err != nil {
		return err
	}
	var english map[string]int
	if c.meanings != "" {
		if english, err = senseCounts(c.meanings); err != nil {
			return err
		}
	}
	src, err := pinSource(c.pin)
	if err != nil {
		return err
	}
	f, err := openMaybeGzip(c.glosses)
	if err != nil {
		return err
	}
	defer f.Close()
	lines, st, err := aiGlossLines(words, english, f)
	if err != nil {
		return fmt.Errorf("%s: %w", c.glosses, err)
	}
	if len(lines) == 0 {
		return errors.New("aipack: no answer names a ko-words entry")
	}
	data, err := packkit.EntriesFile(lines)
	if err != nil {
		return err
	}
	report := aiPackReport(c.version, st)
	m := aiMeaningManifest(c.version, src)
	if err := packkit.WritePack(filepath.Join(c.out, idMeaningDEAI), m, map[string][]byte{
		"glosses.json": data,
		"LICENSE": []byte(licenceText("the German meanings of Korean words in this directory (glosses.json), written by an AI model for qinqin " +
			"from the Basic Korean Dictionary's equivalents and definitions (" + krdictURL + ").")),
		"ATTRIBUTION.md": []byte(attribution(m, "Input: the AI's answers, server/tools/koreanpacks/"+filepath.Base(c.glosses)+", and ko-words as built by server/tools/koreanpacks",
			fmt.Sprintf("%d words with %d senses", st.words, st.senses))),
	}); err != nil {
		return err
	}
	fmt.Fprint(out, report)
	return nil
}

// senseCounts reads a meaning pack's glosses.json: key -> its sense count.
func senseCounts(dir string) (map[string]int, error) {
	path := filepath.Join(dir, "glosses.json")
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f struct{ Entries []glossLine }
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	out := make(map[string]int, len(f.Entries))
	for _, l := range f.Entries {
		out[l.Key] = len(l.Senses)
	}
	return out, nil
}

// aiGlossLines checks the answers against ko-words and makes the pack's
// lines, in ko-words order (so the output does not depend on the order of
// the answers). An answer must name a ko-words key and its headword; a key
// answered twice is an error. A gloss is trimmed and its spaces collapsed;
// one that holds Hangul (the brief allows no Korean in a German meaning),
// is over 300 characters or holds a control character is left out, and so
// are repeated glosses, empty senses and glosses or senses past the
// importer's limits. The note is never shipped.
func aiGlossLines(words []dictLine, english map[string]int, answers io.Reader) ([]glossLine, aiPackStats, error) {
	var st aiPackStats
	byKey := make(map[string]int, len(words))
	for i, w := range words {
		byKey[w.Key] = i
	}
	got := map[string][][]string{}
	sc := bufio.NewScanner(answers)
	sc.Buffer(make([]byte, 0, 1<<16), 1<<22)
	for n := 1; sc.Scan(); n++ {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		st.lines++
		var a aiAnswer
		dec := json.NewDecoder(bytes.NewReader(sc.Bytes()))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&a); err != nil {
			return nil, st, fmt.Errorf("line %d: %w", n, err)
		}
		if _, dup := got[a.Key]; dup {
			return nil, st, fmt.Errorf("line %d: %s answered twice", n, a.Key)
		}
		i, ok := byKey[a.Key]
		switch {
		case !ok:
			st.unknownKey++
			continue
		case words[i].Written != a.Word:
			st.wrongWord++
			continue
		}
		senses := aiSensesDE(a.Senses, &st)
		got[a.Key] = senses
		if len(senses) == 0 {
			st.empty++
			continue
		}
		if english != nil {
			if want, ok := english[a.Key]; !ok {
				st.noEnglish++
			} else if want != len(a.Senses) {
				st.countDiffers++
				if len(st.countDiffersSample) < 10 {
					st.countDiffersSample = append(st.countDiffersSample, fmt.Sprintf("%s %s (%d, krdict-en %d)", a.Key, a.Word, len(a.Senses), want))
				}
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, st, err
	}
	var lines []glossLine
	for _, w := range words {
		senses := got[w.Key]
		if len(senses) == 0 {
			continue
		}
		l := glossLine{Word: w.Written, Key: w.Key, Senses: senses}
		if len(w.Readings) > 0 && utf8.RuneCountInString(w.Readings[0].Value) <= maxWordRunes {
			l.Reading = w.Readings[0].Value
		}
		lines = append(lines, l)
		st.words++
		st.senses += len(senses)
		for _, s := range senses {
			st.glosses += len(s)
		}
	}
	return lines, st, nil
}

// aiSensesDE cleans one answer's senses (aiGlossLines has the rules).
func aiSensesDE(in [][]string, st *aiPackStats) [][]string {
	var out [][]string
	for _, s := range in {
		var gs []string
		for _, g := range s {
			g = strings.Join(strings.Fields(g), " ")
			switch {
			case g == "" || slices.Contains(gs, g):
			case strings.ContainsFunc(g, func(r rune) bool { return unicode.Is(unicode.Hangul, r) }):
				st.hangul++
			case utf8.RuneCountInString(g) > maxGlossRunes || strings.ContainsFunc(g, unicode.IsControl):
				st.dropped++
			case len(gs) == maxGlosses:
				st.cut++
			default:
				gs = append(gs, g)
			}
		}
		switch {
		case len(gs) == 0:
			st.emptySenses++
		case len(out) == maxSenses:
			st.cut++
		default:
			out = append(out, gs)
		}
	}
	return out
}

func aiPackReport(version string, st aiPackStats) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s %s\n\n", idMeaningDEAI, version)
	fmt.Fprintf(&b, "- answers: %d; written: %d words, %d senses, %d meanings\n", st.lines, st.words, st.senses, st.glosses)
	fmt.Fprintf(&b, "- left out: unknown key %d, headword not the entry's %d, no meaning left %d\n", st.unknownKey, st.wrongWord, st.empty)
	fmt.Fprintf(&b, "- meanings left out: with Hangul %d, over 300 characters or a control character %d; empty senses %d; cut past the limits %d\n",
		st.hangul, st.dropped, st.emptySenses, st.cut)
	fmt.Fprintf(&b, "- answers whose sense count differs from krdict-en's: %d", st.countDiffers)
	if len(st.countDiffersSample) > 0 {
		fmt.Fprintf(&b, " (%s)", strings.Join(st.countDiffersSample, "; "))
	}
	fmt.Fprintf(&b, "; for an entry krdict-en has no line for: %d\n", st.noEnglish)
	return b.String()
}

func aiMeaningManifest(version string, src source) packkit.Manifest {
	return packkit.Manifest{
		ID: idMeaningDEAI, Name: "AI Korean–German meanings", Version: version, Type: "dictionary",
		Language: "ko", GlossLanguage: "de", License: licence, Format: "glosses-json",
		Attribution: "German meanings written by an AI model (Claude, Anthropic) for qinqin from the equivalents and definitions of the " + src.credit() + "; qinqin contributors",
		Notice: "German meanings for the beginner and intermediate words of the National Institute of Korean Language's " +
			"[Basic Korean Dictionary](" + krdictURL + ") (한국어기초사전, export of " + src.exportDate + "), which gives no German. " +
			"An AI model (Claude, by Anthropic) wrote them for qinqin, sense by sense, working from the dictionary's English and Spanish " +
			"equivalents and its English and Korean definitions; nobody has checked them one by one, so a meaning can be wrong or too narrow. " +
			"Because they were made from the dictionary's text, they are shared under the same licence, [CC BY-SA 2.0 KR](" + bySA2KRURI + "). " +
			"They attach to the words of ko-words (install it first). Report a wrong meaning with the entry's correction button.",
	}
}

// openMaybeGzip opens a file, gunzipping it when it starts with the gzip magic bytes.
func openMaybeGzip(path string) (io.ReadCloser, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	br := bufio.NewReader(f)
	if magic, err := br.Peek(2); err == nil && magic[0] == 0x1f && magic[1] == 0x8b {
		zr, err := gzip.NewReader(br)
		if err != nil {
			f.Close()
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		return readCloser{zr, func() error { zr.Close(); return f.Close() }}, nil
	}
	return readCloser{br, f.Close}, nil
}

type readCloser struct {
	io.Reader
	close func() error
}

func (r readCloser) Close() error { return r.close() }
