package main

// The wiktionary command (Korean plan K4): the Wiktionary fill-ins. From
// kaikki.org's extract of English Wiktionary's Korean entries (wiktextract
// JSONL, kaikki.org/dictionary/Korean/), the words the Basic Korean
// Dictionary lacks:
//
//   - ko-words-wiktionary: a language-only word pack (no meanings): the
//     word, its part of speech, its pronunciation in Hangul (reading pron)
//     and its Hanja (attr origin) where Wiktionary gives them;
//   - enwiktionary-ko-en: their English meanings (glosses-json, one sense
//     per Wiktionary sense, its last gloss as written).
//
// Words ko-words already has (any entry written so) are not repeated;
// proper nouns, affixes, roots, single syllables and Hanja characters,
// romanisations and entries whose every sense only points at another word
// (hanja form of, alternative form of) are left out.

import (
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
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

const (
	idWordsWikt   = "ko-words-wiktionary"
	idMeaningWikt = "enwiktionary-ko-en"
	kaikkiURL     = "https://kaikki.org/dictionary/Korean/"
	wiktCredit    = "English Wiktionary contributors (https://en.wiktionary.org), extracted by kaikki.org (https://kaikki.org/dictionary/Korean/, wiktextract)"
	// keyPrefixWikt makes a ko-words-wiktionary key: the word and its part of speech.
	keyPrefixWikt = "enwikt:"
	// maxExtractLine bounds one extract line (a few entries run to megabytes).
	maxExtractLine = 64 << 20
)

// kEntry is one extract line: only the fields read here.
type kEntry struct {
	Word     string   `json:"word"`
	LangCode string   `json:"lang_code"`
	Pos      string   `json:"pos"`
	Forms    []kForm  `json:"forms"`
	Senses   []kSense `json:"senses"`
	Sounds   []kSound `json:"sounds"`
}

type kForm struct {
	Form string   `json:"form"`
	Tags []string `json:"tags"`
}

type kSense struct {
	Glosses    []string `json:"glosses"`
	RawGlosses []string `json:"raw_glosses"`
	Tags       []string `json:"tags"`
	FormOf     []kLink  `json:"form_of"`
	AltOf      []kLink  `json:"alt_of"`
}

type kLink struct {
	Word string `json:"word"`
}

type kSound struct {
	Hangeul string `json:"hangeul"`
}

// wiktPOS maps wiktextract's parts of speech onto ko-words' names; others
// (name, character, syllable, root, suffix, prefix, romanization, phrase,
// proverb, punct, symbol) are left out.
var wiktPOS = map[string]string{
	"noun": "noun", "verb": "verb", "adj": "adjective", "adv": "adverb", "intj": "interjection", "num": "numeral",
	"pron": "pronoun", "det": "determiner", "particle": "particle", "counter": "bound noun", "contraction": "other",
}

// coarseTags are the sense tags that put a sense after the others and label it in front (vulgar, offensive,
// derogatory and slur senses; slang only labelled), as the Russian and Portuguese Wiktionary packs do (#799).
var coarseTags = []string{"vulgar", "offensive", "derogatory", "slur", "pejorative", "slang"}

// pointerPrefixes start a gloss that only points at another word.
var pointerPrefixes = []string{"hanja form of", "alternative form of", "alternative spelling of", "romanization of", "obsolete form of",
	"obsolete spelling of", "archaic form of", "misspelling of", "nonstandard form of", "nonstandard spelling of", "eye dialect"}

type wiktWord struct {
	word, pos, pron, hanja string
	senses                 [][]string
	coarse                 []bool
}

type wiktStats struct {
	lines, bad, otherLang, otherPos, notHangul, known, pointers, words, senses, coarse int
	byPos                                                                              map[string]int
}

type wiktConfig struct {
	words, extract, version, out string
}

const wiktUsage = `usage (from server/):
  go run ./tools/koreanpacks wiktionary --words <ko-words dir> --extract <kaikki.org Korean JSONL, gzipped or not> --version <version> --out <dir>`

func runWiktionary(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("wiktionary", flag.ContinueOnError)
	fs.SetOutput(out)
	var c wiktConfig
	fs.StringVar(&c.words, "words", "", "ko-words as build writes it (the words not to repeat)")
	fs.StringVar(&c.extract, "extract", "", "kaikki.org's extract of English Wiktionary's Korean entries")
	fs.StringVar(&c.version, "version", "", "the packs' version")
	fs.StringVar(&c.out, "out", "", "the directory to write the two packs and REPORT-wiktionary.md into")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 || c.words == "" || c.extract == "" || c.version == "" || c.out == "" {
		return errors.New("wiktionary needs --words, --extract, --version and --out\n" + wiktUsage)
	}
	return buildWiktionary(c, out)
}

// allHangul: a word of Hangul syllables only.
func allHangul(s string) bool {
	return s != "" && strings.IndexFunc(s, func(r rune) bool { return r < 0xAC00 || r > 0xD7A3 }) < 0
}

// allHan: every rune a Han character.
func allHan(s string) bool {
	return s != "" && strings.IndexFunc(s, func(r rune) bool { return !unicode.Is(unicode.Han, r) }) < 0
}

// pointer reports whether a sense only points at another word.
func pointer(s kSense, gloss string) bool {
	if len(s.FormOf) > 0 || len(s.AltOf) > 0 {
		return true
	}
	g := strings.ToLower(gloss)
	return slices.ContainsFunc(pointerPrefixes, func(p string) bool { return strings.HasPrefix(g, p) })
}

// label is the coarse label in front of a gloss: Wiktionary's own leading
// bracket when the raw gloss has one, else the tags named; and whether the
// sense is coarse (goes last).
func label(s kSense) (string, bool) {
	var tags []string
	rough := false
	for _, t := range coarseTags {
		if slices.Contains(s.Tags, t) {
			tags = append(tags, t)
			rough = rough || t != "slang"
		}
	}
	if len(tags) == 0 {
		return "", false
	}
	if n := len(s.RawGlosses); n > 0 {
		raw := strings.Join(strings.Fields(s.RawGlosses[n-1]), " ")
		if strings.HasPrefix(raw, "(") {
			if i := strings.Index(raw, ")"); i > 1 {
				return raw[1:i], rough
			}
		}
	}
	return strings.Join(tags, ", "), rough
}

// readExtract reads the extract and returns its sha256 and size.
func readExtract(path string, known map[string]bool, st *wiktStats) ([]*wiktWord, string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	br := bufio.NewReaderSize(io.TeeReader(f, h), 1<<20)
	var r io.Reader = br
	if head, _ := br.Peek(2); len(head) == 2 && head[0] == 0x1f && head[1] == 0x8b {
		gz, err := gzip.NewReader(br)
		if err != nil {
			return nil, "", 0, fmt.Errorf("%s: %w", path, err)
		}
		defer gz.Close()
		r = gz
	}
	words, err := readEntriesWikt(r, known, st)
	if err != nil {
		return nil, "", 0, fmt.Errorf("%s: %w", path, err)
	}
	if _, err := io.Copy(io.Discard, br); err != nil {
		return nil, "", 0, err
	}
	info, err := f.Stat()
	if err != nil {
		return nil, "", 0, err
	}
	return words, hex.EncodeToString(h.Sum(nil)), info.Size(), nil
}

// readEntriesWikt reads extract lines into words, one per word and part of
// speech (entries of several etymologies merged, their senses in order).
func readEntriesWikt(r io.Reader, known map[string]bool, st *wiktStats) ([]*wiktWord, error) {
	if st.byPos == nil {
		st.byPos = map[string]int{}
	}
	var out []*wiktWord
	byKey := map[string]*wiktWord{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<20), maxExtractLine)
	for sc.Scan() {
		st.lines++
		b := sc.Bytes()
		if len(b) == 0 {
			continue
		}
		var e kEntry
		if json.Unmarshal(b, &e) != nil {
			st.bad++
			continue
		}
		if e.LangCode != "ko" {
			st.otherLang++
			continue
		}
		pos, ok := wiktPOS[e.Pos]
		if !ok {
			st.otherPos++
			continue
		}
		w := strings.TrimSpace(e.Word)
		if !allHangul(w) || utf8.RuneCountInString(w) < 2 && pos != "particle" && pos != "bound noun" {
			st.notHangul++
			continue
		}
		if utf8.RuneCountInString(w) > maxWordRunes {
			st.notHangul++
			continue
		}
		if known[w] {
			st.known++
			continue
		}
		var senses [][]string
		var coarse []bool
		for _, s := range e.Senses {
			if len(s.Glosses) == 0 {
				continue
			}
			g := strings.Join(strings.Fields(s.Glosses[len(s.Glosses)-1]), " ")
			if g == "" || pointer(s, g) || strings.ContainsFunc(g, unicode.IsControl) {
				continue
			}
			if utf8.RuneCountInString(g) > maxGlossRunes {
				continue
			}
			if l, rough := label(s); l != "" {
				g = "(" + l + ") " + g
				coarse = append(coarse, rough)
			} else {
				coarse = append(coarse, false)
			}
			senses = append(senses, []string{g})
		}
		if len(senses) == 0 {
			st.pointers++
			continue
		}
		k := w + "|" + pos
		ww := byKey[k]
		if ww == nil {
			ww = &wiktWord{word: w, pos: pos}
			byKey[k] = ww
			out = append(out, ww)
			st.byPos[pos]++
		}
		for _, s := range e.Sounds {
			if ww.pron == "" && allHangul(s.Hangeul) {
				ww.pron = s.Hangeul
			}
		}
		for _, f := range e.Forms {
			if ww.hanja == "" && slices.Contains(f.Tags, "hanja") && allHan(f.Form) && utf8.RuneCountInString(f.Form) == utf8.RuneCountInString(w) {
				ww.hanja = f.Form
			}
		}
		for i, s := range senses {
			if len(ww.senses) < maxSenses && !slices.ContainsFunc(ww.senses, func(x []string) bool { return x[0] == s[0] }) {
				ww.senses = append(ww.senses, s)
				ww.coarse = append(ww.coarse, coarse[i])
			}
		}
	}
	if err := sc.Err(); err != nil {
		if errors.Is(err, bufio.ErrTooLong) {
			return nil, fmt.Errorf("line %d is longer than %d bytes", st.lines+1, maxExtractLine)
		}
		return nil, err
	}
	for _, w := range out {
		var plain, rough [][]string
		for i, s := range w.senses {
			if w.coarse[i] {
				rough = append(rough, s)
				st.coarse++
			} else {
				plain = append(plain, s)
			}
		}
		w.senses = append(plain, rough...)
		st.words++
		st.senses += len(w.senses)
	}
	return out, nil
}

func wiktLines(words []*wiktWord) ([]dictLine, []glossLine) {
	var dl []dictLine
	var gl []glossLine
	for _, w := range words {
		key := keyPrefixWikt + w.word + "|" + w.pos
		l := dictLine{Written: w.word, Key: key, Kind: "word", POS: []string{w.pos}}
		if w.pron != "" {
			l.Readings = []dictReading{{readingPron, w.pron}}
		}
		if w.hanja != "" {
			l.Attrs = map[string]string{"origin": w.hanja, "originKind": "hanja"}
		}
		dl = append(dl, l)
		gl = append(gl, glossLine{Word: w.word, Reading: w.pron, Key: key, Senses: w.senses})
	}
	return dl, gl
}

func wordsWiktManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: idWordsWikt, Name: "Korean words (Wiktionary)", Version: version, Type: "dictionary",
		Language: "ko", License: "CC BY-SA 4.0", Format: "json", Attribution: wiktCredit,
		Notice: "Korean words that the Basic Korean Dictionary (ko-words) lacks, with their part of speech, their pronunciation in " +
			"Hangul and their Hanja where given, from [English Wiktionary](https://en.wiktionary.org) (via [kaikki.org](" + kaikkiURL + ")), " +
			"shared under [CC BY-SA 4.0](" + bySA4URI + "). This pack holds no meanings: enwiktionary-ko-en adds the English ones. " +
			"Proper nouns, affixes and entries that only point at another spelling are left out. Converted automatically; the " +
			"conversion may contain errors.",
	}
}

func wiktMeaningManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: idMeaningWikt, Name: "Wiktionary Korean–English", Version: version, Type: "dictionary",
		Language: "ko", RudeLabels: true, License: "CC BY-SA 4.0", Format: "glosses-json", Attribution: wiktCredit,
		Notice: "The English meanings [English Wiktionary](https://en.wiktionary.org) gives Korean words that the Basic Korean " +
			"Dictionary lacks, via [kaikki.org](" + kaikkiURL + "), shared under [CC BY-SA 4.0](" + bySA4URI + "). They attach to the " +
			"words of ko-words-wiktionary (install it first). Each sense is Wiktionary's gloss as written; nothing was rewritten. " +
			"Vulgar, offensive and derogatory senses come after the others; they and slang senses are labelled in front.",
	}
}

func buildWiktionary(c wiktConfig, out io.Writer) error {
	lines, err := readWordPack(c.words)
	if err != nil {
		return err
	}
	known := map[string]bool{}
	for _, l := range lines {
		known[l.Written] = true
	}
	var st wiktStats
	words, sum, size, err := readExtract(c.extract, known, &st)
	if err != nil {
		return err
	}
	if len(words) == 0 {
		return errors.New(c.extract + ": no Korean word to add: not kaikki.org's Korean extract?")
	}
	dl, gl := wiktLines(words)
	inputs := fmt.Sprintf("Input: %s (%s, %d bytes, SHA-256 %s), and ko-words for the words not to repeat", kaikkiURL, filepath.Base(c.extract), size, sum)
	wm := wordsWiktManifest(c.version)
	data, err := packkit.EntriesFile(dl)
	if err != nil {
		return err
	}
	if err := packkit.WritePack(filepath.Join(c.out, idWordsWikt), wm, map[string][]byte{
		"dictionary.json": data,
		"LICENSE":         []byte(bySA4Licence("the Korean words, pronunciations and Hanja in this directory (dictionary.json), from English Wiktionary via kaikki.org.")),
		"ATTRIBUTION.md":  []byte(attribution(wm, inputs, fmt.Sprintf("%d words", st.words))),
	}); err != nil {
		return err
	}
	mm := wiktMeaningManifest(c.version)
	data, err = packkit.EntriesFile(gl)
	if err != nil {
		return err
	}
	if err := packkit.WritePack(filepath.Join(c.out, idMeaningWikt), mm, map[string][]byte{
		"glosses.json":   data,
		"LICENSE":        []byte(bySA4Licence("the English meanings of Korean words in this directory (glosses.json), from English Wiktionary via kaikki.org.")),
		"ATTRIBUTION.md": []byte(attribution(mm, inputs, fmt.Sprintf("%d words with %d senses", st.words, st.senses))),
	}); err != nil {
		return err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# ko-words-wiktionary and enwiktionary-ko-en %s\n\n", c.version)
	fmt.Fprintf(&b, "%s\n\n", inputs)
	fmt.Fprintf(&b, "- extract lines: %d (malformed: %d, other languages: %d)\n", st.lines, st.bad, st.otherLang)
	fmt.Fprintf(&b, "- left out: part of speech not kept %d, not a Hangul word (or one syllable) %d, already in ko-words %d, only pointers to another word %d\n",
		st.otherPos, st.notHangul, st.known, st.pointers)
	fmt.Fprintf(&b, "- words added: %d, senses: %d (coarse, put last: %d)\n", st.words, st.senses, st.coarse)
	fmt.Fprintf(&b, "- by part of speech: %s\n", counts(st.byPos))
	pron, hanja := 0, 0
	for _, w := range words {
		if w.pron != "" {
			pron++
		}
		if w.hanja != "" {
			hanja++
		}
	}
	fmt.Fprintf(&b, "- with a pronunciation: %d, with Hanja: %d\n", pron, hanja)
	fmt.Fprint(out, b.String())
	return os.WriteFile(filepath.Join(c.out, "REPORT-wiktionary.md"), []byte(b.String()), 0o644)
}
