package main

// The hanja command (Korean plan K9): two packs from the Unicode Unihan
// database (Unicode License v3), so a Korean workspace has Hanja character
// pages and a Hanja deck:
//
//   - ko-hanja-chars: a language-only dictionary pack (format json) with a
//     Korean character entry for every Hanja Unihan gives a Hangul reading
//     (kHangul): its readings (type pron, the education list's reading
//     first), its English definition (kDefinition) as the one sense, and as
//     attrs its stroke count (kTotalStrokes) and education "1" for the
//     1,800 Hanja of the Korean education list (kKoreanEducationHanja);
//
//   - ko-hanja: a levels pack (unit character) of those 1,800 Hanja, fewest
//     strokes first. Unihan does not say which 900 are taught in middle
//     school and which in high school (every value is the list's year,
//     2007), so the list is one level.
//
// Neither pack holds a Korean meaning (훈): Unihan has none.

import (
	"cmp"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"qinqin/internal/dict"
	"qinqin/tools/internal/packkit"
)

// unicodeLicence is the Unicode License v3, the LICENSE of the Unihan
// packs, verbatim as plugins/data/unihan/LICENSE has it.
//
//go:embed templates/Unicode-License-v3.txt
var unicodeLicence string

const (
	idHanjaChars = "ko-hanja-chars"
	idHanja      = "ko-hanja"
	unicodeName  = "Unicode License v3"
	unihanURL    = "https://www.unicode.org/reports/tr38/"
	// educationLevel is the name of ko-hanja's one level.
	educationLevel = "Education Hanja (1,800)"
	// educationCount is how many Hanja the education list holds.
	educationCount = 1800
)

const hanjaUsage = `usage (from server/):
  go run ./tools/koreanpacks hanja --unihan <Unihan.zip> --version <Unihan version> --out <dir>`

type hanjaConfig struct {
	unihan, version, out string
}

func runHanja(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("hanja", flag.ContinueOnError)
	fs.SetOutput(out)
	var c hanjaConfig
	fs.StringVar(&c.unihan, "unihan", "", "the Unicode Unihan.zip (plugins/data/unihan/Unihan.zip)")
	fs.StringVar(&c.version, "version", "", "the Unihan version (the unihan pack's version, 2026-11-11)")
	fs.StringVar(&c.out, "out", "", "the directory to write ko-hanja-chars and ko-hanja into")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 || c.unihan == "" || c.version == "" || c.out == "" {
		return errors.New("hanja needs --unihan, --version and --out\n" + hanjaUsage)
	}
	data, err := dict.ReadUnihanZip(c.unihan)
	if err != nil {
		return fmt.Errorf("%s: %w", c.unihan, err)
	}
	chars, deck, err := hanjaPacks(data)
	if err != nil {
		return err
	}
	if err := writeHanja(c, chars, deck); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%s: %d characters\n%s: %d education Hanja\n", idHanjaChars, len(chars), idHanja, len(deck))
	return err
}

// hanjaEntry is one line of ko-hanja-chars' dictionary.json.
type hanjaEntry struct {
	Written  string            `json:"written"`
	Kind     string            `json:"kind"`
	Readings []jsonReading     `json:"readings"`
	Glosses  []string          `json:"glosses,omitempty"`
	Attrs    map[string]string `json:"attrs,omitempty"`
}

type jsonReading struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// hanjaPacks builds the entries of ko-hanja-chars (in codepoint order) and
// the education Hanja of ko-hanja (fewest strokes first, then by
// codepoint). A kHangul value that did not parse, an education Hanja
// without a Hangul reading, or a list of another size than 1,800 is an
// error: the database changed shape.
func hanjaPacks(data dict.UnihanData) ([]hanjaEntry, []string, error) {
	if len(data.HangulErrors) > 0 {
		return nil, nil, fmt.Errorf("unihan: %d kHangul values do not parse, the first: %s", len(data.HangulErrors), data.HangulErrors[0])
	}
	var (
		entries []hanjaEntry
		deck    []string
	)
	for _, ch := range slices.Sorted(mapKeys(data.Hangul)) {
		readings := slices.Clone(data.Hangul[ch])
		// The education list's reading first (樂: 락, then 낙 악 요).
		slices.SortStableFunc(readings, func(a, b dict.HangulReading) int {
			return boolOrder(b.Education(), a.Education())
		})
		e := hanjaEntry{Written: ch, Kind: "character", Attrs: map[string]string{}}
		seen := map[string]bool{}
		for _, r := range readings {
			if !seen[r.Hangul] {
				seen[r.Hangul] = true
				e.Readings = append(e.Readings, jsonReading{Type: "pron", Value: r.Hangul})
			}
		}
		if def, ok := data.Definitions[ch]; ok {
			e.Glosses = []string{def}
		}
		if s := data.Attrs[ch]["strokes"]; s != "" {
			e.Attrs["strokes"] = s
		}
		if _, ok := data.KoreanEducation[ch]; ok {
			e.Attrs["education"] = "1"
			deck = append(deck, ch)
		}
		if len(e.Attrs) == 0 {
			e.Attrs = nil
		}
		entries = append(entries, e)
	}
	for ch := range data.KoreanEducation {
		if _, ok := data.Hangul[ch]; !ok {
			return nil, nil, fmt.Errorf("education Hanja %s (U+%04X) has no kHangul reading", ch, []rune(ch)[0])
		}
	}
	if len(deck) != educationCount {
		return nil, nil, fmt.Errorf("the education list holds %d Hanja, want %d", len(deck), educationCount)
	}
	strokes := func(ch string) int {
		n, _ := strconv.Atoi(data.Attrs[ch]["strokes"])
		return n
	}
	slices.SortStableFunc(deck, func(a, b string) int {
		return cmp.Or(cmp.Compare(strokes(a), strokes(b)), strings.Compare(a, b))
	})
	return entries, deck, nil
}

func boolOrder(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}

func mapKeys[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

func hanjaCredit(version string) string {
	return "Unicode Consortium, Unihan database " + version + " (" + unihanURL + "): kHangul, kDefinition, kTotalStrokes and kKoreanEducationHanja"
}

func hanjaCharsManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: idHanjaChars, Name: "Korean Hanja readings (Unihan)", Version: "unihan@" + version, Type: "dictionary",
		Language: "ko", License: unicodeName, Format: "json", Attribution: hanjaCredit(version),
		Notice: "The Hanja (Chinese characters) used in Korean as Korean character entries, from the Unicode Consortium's " +
			"[Unihan database](" + unihanURL + ") (" + version + ", Unicode License v3): each character's Hangul readings (음), " +
			"the reading of the Korean education list first, its English definition and its stroke count, and whether it is one " +
			"of the 1,800 Hanja of the Korean education list (2007). Unihan gives no Korean meaning (훈), so none is shown. " +
			"qinqin converted the database automatically.",
	}
}

func hanjaLevelsManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: idHanja, Name: "Korean education Hanja (1,800)", Version: "unihan@" + version, Type: "levels",
		Language: "ko", License: unicodeName, Format: "json", Attribution: hanjaCredit(version),
		Notice: "The 1,800 basic Hanja for education (교육용 기초 한자, as revised in 2007) as a ready-made deck, fewest strokes " +
			"first, from the Unicode Consortium's [Unihan database](" + unihanURL + ") (" + version + ", field " +
			"kKoreanEducationHanja, Unicode License v3). Unihan does not say which 900 are taught in middle school and which in " +
			"high school, so the list is one level. The characters come from ko-hanja-chars (install it first).",
	}
}

func unicodeLicenceText(applies string) string {
	return "Applies to: " + applies + "\n\nThe Unihan database's licence, verbatim:\n\n" + unicodeLicence
}

// writeHanja writes the two packs into c.out.
func writeHanja(c hanjaConfig, chars []hanjaEntry, deck []string) error {
	dictJSON, err := packkit.EntriesFile(chars)
	if err != nil {
		return err
	}
	cm := hanjaCharsManifest(c.version)
	if err := packkit.WritePack(filepath.Join(c.out, idHanjaChars), cm, map[string][]byte{
		"dictionary.json": dictJSON,
		"LICENSE":         []byte(unicodeLicenceText(idHanjaChars)),
		"ATTRIBUTION.md":  []byte(hanjaAttribution(cm)),
	}); err != nil {
		return err
	}
	levelsJSON, err := hanjaLevelsFile(deck)
	if err != nil {
		return err
	}
	lm := hanjaLevelsManifest(c.version)
	return packkit.WritePack(filepath.Join(c.out, idHanja), lm, map[string][]byte{
		"levels.json":    levelsJSON,
		"LICENSE":        []byte(unicodeLicenceText(idHanja)),
		"ATTRIBUTION.md": []byte(hanjaAttribution(lm)),
	})
}

// hanjaLevelsFile is ko-hanja's levels.json: one character per line.
func hanjaLevelsFile(deck []string) ([]byte, error) {
	var b strings.Builder
	b.WriteString("{\n  \"unit\": \"character\",\n  \"levels\": [\n    {\n      \"name\": ")
	name, err := packkit.Marshal(educationLevel, "")
	if err != nil {
		return nil, err
	}
	b.WriteString(strings.TrimSpace(string(name)) + ",\n      \"entries\": [\n")
	for i, ch := range deck {
		b.WriteString("        \"" + ch + "\"")
		if i < len(deck)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("      ]\n    }\n  ]\n}\n")
	return []byte(b.String()), nil
}

func hanjaAttribution(m packkit.Manifest) string {
	var b strings.Builder
	b.WriteString("# " + m.Name + "\n\n")
	b.WriteString(m.Notice + "\n\n")
	b.WriteString("- Licence: " + m.License + " (see LICENSE)\n")
	b.WriteString("- Credit: " + m.Attribution + "\n")
	b.WriteString("- Built by `go run ./tools/koreanpacks hanja` from server/ (docs/wiki/Data-and-licences.md).\n")
	return b.String()
}
