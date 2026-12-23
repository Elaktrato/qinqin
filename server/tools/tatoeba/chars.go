package main

// The single-character pack (zh-sentences-tatoeba-chars): example sentences
// for the Chinese words written with one character (是, 我, 好). CC-CEDICT
// files those as character entries, and the zh-sentences-tatoeba pack files
// sentences under word entries only, so a character had no sentence: no
// word salad and no cloze card in Study all. This command picks, out of the
// sentences zh-sentences-tatoeba already bundles, up to perChar sentences
// for each character the segmenter reads as a word of its own there (是 in
// 那是谁？, never the 是 inside 是不是 or 但是), and files them under the
// character with "kind": "character". It needs no Tatoeba download: every
// sentence, reading and credit is copied from the bundled pack.

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const charsUsage = `  go run ./tools/tatoeba chars [--source DIR] [--out DIR] [--per-char N]`

const (
	charsPackID   = "zh-sentences-tatoeba-chars"
	charsSourceID = "zh-sentences-tatoeba"
	// defaultPerChar matches the rules' maxPerWord.
	defaultPerChar = 5
	// charsTries caps the candidates segmented for one character: the
	// best-ranked ones come first, so a character that is not its own word
	// in the first ones rarely is in the rest.
	charsTries = 60
	// The sentence length a beginner reads well: shorter ones are mostly
	// exclamations (是巫術！), longer ones bury the character.
	charsMinRunes, charsMaxRunes, charsIdealRunes = 5, 20, 9
	// unknownLevel ranks a word outside the HSK lists after HSK 1 to 7-9.
	unknownLevel = 10
)

// charsSentence is a sentence of the source pack, every field kept.
type charsSentence = outSentence

type charsGroup struct {
	Word      string          `json:"word"`
	Kind      string          `json:"kind,omitempty"`
	Sentences []charsSentence `json:"sentences"`
}

func runChars(args []string, log io.Writer) error {
	fs := flag.NewFlagSet("chars", flag.ContinueOnError)
	fs.SetOutput(log)
	root := fs.String("root", "..", "repository root")
	source := fs.String("source", "", "the zh-sentences-tatoeba pack (default <root>/plugins/data/zh-sentences-tatoeba)")
	out := fs.String("out", "", "the pack folder to write (default <root>/plugins/data/zh-sentences-tatoeba-chars)")
	perChar := fs.Int("per-char", defaultPerChar, "sentences per character")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *source == "" {
		*source = filepath.Join(*root, "plugins", "data", charsSourceID)
	}
	if *out == "" {
		*out = filepath.Join(*root, "plugins", "data", charsPackID)
	}
	return buildChars(context.Background(), *root, *source, *out, *perChar, log)
}

// charsCandidate is one distinct sentence of the source pack and its rank.
type charsCandidate struct {
	s     charsSentence
	runes int
	// level is the highest HSK level of the sentence's characters (lower
	// first): a sentence for 是 should not need 巫術.
	level int
}

func buildChars(ctx context.Context, root, source, out string, perChar int, log io.Writer) error {
	var m manifest
	if err := readJSON(filepath.Join(source, "manifest.json"), &m); err != nil {
		return fmt.Errorf("%s: %w", charsSourceID, err)
	}
	if m.ID != charsSourceID || m.Language != "zh" || m.Type != "sentences" {
		return fmt.Errorf("%s: not the %s pack", source, charsSourceID)
	}
	var src struct {
		Entries []charsGroup `json:"entries"`
	}
	if err := readJSON(filepath.Join(source, "sentences.json"), &src); err != nil {
		return fmt.Errorf("%s: %w", charsSourceID, err)
	}
	charLevel, err := hskCharLevels(filepath.Join(root, "plugins", "data", "hsk-chars", "levels.json"))
	if err != nil {
		return err
	}

	tmp, err := os.MkdirTemp("", "tatoeba-chars-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	a, err := newAnalyzer(ctx, filepath.Join(tmp, "zh.db"), "zh", LangRules{Dictionary: filepath.Join("plugins", "data", "cedict")}, root)
	if err != nil {
		return err
	}
	defer a.close()
	chars := map[string]int64{} // the character entries, by their simplified form
	rows, err := a.db.QueryContext(ctx, `SELECT id, ext_key FROM entries WHERE language = 'zh' AND kind = 'character' AND deleted_at IS NULL`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id int64
		var key string
		if err := rows.Scan(&id, &key); err != nil {
			rows.Close()
			return err
		}
		chars[key] = id
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	// The distinct sentences, simplified only: every Han character is a
	// character entry's own (simplified) form. The source mixes in
	// traditional sentences (騙人), which would teach 是 beside 騙.
	seen := map[int64]bool{}
	var cands []charsCandidate
	for _, g := range src.Entries {
		for _, s := range g.Sentences {
			if seen[s.ID] {
				continue
			}
			seen[s.ID] = true
			n := utf8.RuneCountInString(s.Hanzi)
			// A beginner's sentence: all in Chinese (no Marie, no 3D), no stray space.
			if n < charsMinRunes || n > charsMaxRunes ||
				strings.IndexFunc(s.Hanzi, func(r rune) bool {
					return r < 0x80 && (unicode.IsLetter(r) || unicode.IsDigit(r)) || unicode.IsSpace(r)
				}) >= 0 {
				continue
			}
			level, ok := 0, true
			for _, r := range s.Hanzi {
				if !unicode.Is(unicode.Han, r) {
					continue
				}
				if _, simplified := chars[string(r)]; !simplified {
					ok = false
					break
				}
				l, listed := charLevel[r]
				if !listed {
					l = unknownLevel
				}
				level = max(level, l)
			}
			if ok {
				cands = append(cands, charsCandidate{s: s, runes: n, level: level})
			}
		}
	}
	slices.SortStableFunc(cands, func(x, y charsCandidate) int {
		// One with its pinyin first: the source leaves it out where a word has several readings.
		if px, py := x.s.Pinyin != "", y.s.Pinyin != ""; px != py {
			if px {
				return -1
			}
			return 1
		}
		if x.level != y.level {
			return x.level - y.level
		}
		if dx, dy := abs(x.runes-charsIdealRunes), abs(y.runes-charsIdealRunes); dx != dy {
			return dx - dy
		}
		return int(x.s.ID - y.s.ID)
	})

	// Each character's candidates in rank order.
	byChar := map[string][]int{}
	for i, c := range cands {
		done := map[rune]bool{}
		for _, r := range c.s.Hanzi {
			if unicode.Is(unicode.Han, r) && !done[r] {
				done[r] = true
				byChar[string(r)] = append(byChar[string(r)], i)
			}
		}
	}
	keys := make([]string, 0, len(byChar))
	for k := range byChar {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	// own[i] holds the characters sentence i has as a word of their own: a
	// match of exactly that character whose best entry is the character.
	own := map[int]map[string]bool{}
	ownOf := func(i int) (map[string]bool, error) {
		if o, ok := own[i]; ok {
			return o, nil
		}
		matches, err := a.seg.Segment(ctx, "zh", cands[i].s.Hanzi)
		if err != nil {
			return nil, err
		}
		o := map[string]bool{}
		for _, mt := range matches {
			if len(mt.Entries) > 0 && mt.Entries[0].Kind == "character" && mt.Entries[0].ID == chars[mt.Surface] {
				o[mt.Surface] = true
			}
		}
		own[i] = o
		return o, nil
	}
	var groups []charsGroup
	for _, k := range keys {
		g := charsGroup{Word: k, Kind: "character"}
		for n, i := range byChar[k] {
			if len(g.Sentences) == perChar || n == charsTries {
				break
			}
			o, err := ownOf(i)
			if err != nil {
				return err
			}
			if o[k] {
				g.Sentences = append(g.Sentences, cands[i].s)
			}
		}
		if len(g.Sentences) > 0 {
			groups = append(groups, g)
		}
	}
	fmt.Fprintf(log, "chars: %d simplified sentences of %s ranked, %d segmented, %d characters filed\n", len(cands), charsSourceID, len(own), len(groups))
	return writeChars(m, source, out, groups, perChar)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// hskCharLevels reads the hsk-chars levels pack: character → level (1 for
// HSK 1, 7 for HSK 7-9).
func hskCharLevels(file string) (map[rune]int, error) {
	var p struct {
		Levels []struct {
			Entries []string `json:"entries"`
		} `json:"levels"`
	}
	if err := readJSON(file, &p); err != nil {
		return nil, fmt.Errorf("hsk-chars: %w", err)
	}
	out := map[rune]int{}
	for i, l := range p.Levels {
		for _, e := range l.Entries {
			if r, size := utf8.DecodeRuneInString(e); size == len(e) {
				if _, ok := out[r]; !ok {
					out[r] = i + 1
				}
			}
		}
	}
	return out, nil
}

// writeChars writes the pack: manifest, sentences.json (one character per
// line), the credits of its sentences copied from the source's credits.tsv,
// ATTRIBUTION.md and LICENSE.
func writeChars(src manifest, source, out string, groups []charsGroup, perChar int) error {
	m := manifest{
		ID: charsPackID, Name: "Tatoeba example sentences for single characters (Mandarin)", Version: src.Version,
		Type: "sentences", Language: "zh", Format: "json", License: src.License,
		Attribution: strings.ReplaceAll(src.Attribution, creditsURL(charsSourceID), creditsURL(charsPackID)),
		Notice: strings.ReplaceAll(src.Notice, creditsURL(charsSourceID), creditsURL(charsPackID)) +
			"\n\nThis pack files sentences of " + charsSourceID + " under the Chinese words written with one character (是, 我), where the segmenter reads the character as a word of its own.",
	}
	files := map[string][]byte{}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		return err
	}
	files["manifest.json"] = append([]byte(nil), buf.Bytes()...)

	buf.Reset()
	buf.WriteString("{\"entries\":[\n")
	line := json.NewEncoder(&buf)
	line.SetEscapeHTML(false)
	used := map[string]bool{}
	for i, g := range groups {
		for _, s := range g.Sentences {
			used[fmt.Sprint(s.ID)] = true
		}
		if err := line.Encode(g); err != nil {
			return err
		}
		if i < len(groups)-1 {
			buf.Truncate(buf.Len() - 1)
			buf.WriteString(",\n")
		}
	}
	buf.WriteString("]}\n")
	files["sentences.json"] = append([]byte(nil), buf.Bytes()...)

	credits, err := os.Open(filepath.Join(source, "credits.tsv"))
	if err != nil {
		return err
	}
	defer credits.Close()
	var cb strings.Builder
	sc := bufio.NewScanner(credits)
	for first := true; sc.Scan(); first = false {
		id, _, _ := strings.Cut(sc.Text(), "\t")
		if first || used[id] {
			cb.WriteString(sc.Text())
			cb.WriteByte('\n')
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	files["credits.tsv"] = []byte(cb.String())
	files["LICENSE"] = []byte(licenceText("zh"))
	files["ATTRIBUTION.md"] = []byte(charsAttribution(src, len(groups), len(used), perChar))

	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(out, name), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func charsAttribution(src manifest, chars, sentences, perChar int) string {
	return `# Tatoeba example sentences for single characters (Mandarin)

Example sentences with English translations from Tatoeba
(https://tatoeba.org), filed under the Chinese words written with one
character (是, 我, 好), which CC-CEDICT lists as character entries.

- Contents: ` + fmt.Sprint(sentences) + ` sentences under ` + fmt.Sprint(chars) + ` characters, all of them
  copied from the ` + charsSourceID + ` pack (version ` + src.Version + `), with their readings and credits.
  Its ATTRIBUTION.md names the Tatoeba export and the selection rules.
- Licence: sentence text CC BY 2.0 FR
  (https://creativecommons.org/licenses/by/2.0/fr/); sentences Tatoeba also
  releases under CC0 1.0 are marked "CC0 1.0" in credits.tsv. See LICENSE.
- Owners: every sentence of sentences.json carries its Tatoeba id and owner
  ("id", "by") and those of its translation ("tid", "tby"); the app shows
  them with the sentence. credits.tsv lists them all.
  Published copy: ` + creditsURL(charsPackID) + `
- Readings and filing: generated from CC-CEDICT (https://cc-cedict.org), by
  MDBG and the CC-CEDICT community, CC BY-SA 4.0
  (https://creativecommons.org/licenses/by-sa/4.0/).
- Changes: qinqin's tool server/tools/tatoeba (` + "`go run ./tools/tatoeba chars`" + `) kept the
  ` + charsSourceID + ` sentences of ` + fmt.Sprint(charsMinRunes) + ` to ` + fmt.Sprint(charsMaxRunes) + ` characters written in simplified characters
  only (no Latin letters, digits or spaces), those with pinyin first, ranked them by the highest HSK level of their characters (hsk-chars),
  then by how close they are to ` + fmt.Sprint(charsIdealRunes) + ` characters, and filed up to ` + fmt.Sprint(perChar) + ` under each
  character the server's segmenter reads as a word of its own there.
  The selection was made automatically and may contain errors.
`
}
