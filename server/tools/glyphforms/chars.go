package main

import (
	"archive/zip"
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"qinqin/internal/lexicon"
)

// levelSources are the character level lists whose characters the pack
// covers, in the order their characters are taken.
var levelSources = []string{"hsk-chars", "jlpt-kanji", "joyo-grades"}

// coverageLists are the lists REPORT.md measures: pack folder and level
// names.
var coverageLists = []struct {
	Name, Pack string
	Levels     []string
}{
	{"HSK 1-4", "hsk-chars", []string{"HSK 1", "HSK 2", "HSK 3", "HSK 4"}},
	{"JLPT N5-N3", "jlpt-kanji", []string{"N5", "N4", "N3"}},
	{"All HSK", "hsk-chars", nil},
	{"All JLPT", "jlpt-kanji", nil},
	{"Jōyō", "joyo-grades", nil},
}

// list is a named set of characters, for the coverage report.
type list struct {
	Name  string
	Chars []string
}

type levelsFile struct {
	Unit   string `json:"unit"`
	Levels []struct {
		Name    string   `json:"name"`
		Entries []string `json:"entries"`
	} `json:"levels"`
}

func readLevels(path string) (levelsFile, error) {
	var lf levelsFile
	b, err := os.ReadFile(path)
	if err != nil {
		return lf, err
	}
	if err := json.Unmarshal(b, &lf); err != nil {
		return lf, fmt.Errorf("%s: %w", path, err)
	}
	if lf.Unit != "character" {
		return lf, fmt.Errorf("%s: unit %q, want character", path, lf.Unit)
	}
	return lf, nil
}

// loadCharacters reads the level lists under packs: every Han character
// they name, once, in list order, and the coverage lists.
func loadCharacters(packs string) ([]string, []list, error) {
	files := map[string]levelsFile{}
	var chars []string
	seen := map[string]bool{}
	for _, id := range levelSources {
		lf, err := readLevels(filepath.Join(packs, id, "levels.json"))
		if err != nil {
			return nil, nil, err
		}
		files[id] = lf
		for _, l := range lf.Levels {
			for _, c := range l.Entries {
				if lexicon.IsHan(c) && !seen[c] {
					seen[c] = true
					chars = append(chars, c)
				}
			}
		}
	}
	var lists []list
	for _, cl := range coverageLists {
		l := list{Name: cl.Name}
		for _, lv := range files[cl.Pack].Levels {
			if cl.Levels == nil || slices.Contains(cl.Levels, lv.Name) {
				l.Chars = append(l.Chars, lv.Entries...)
			}
		}
		if len(l.Chars) == 0 {
			return nil, nil, fmt.Errorf("coverage list %s is empty: are its level names still %v?", cl.Name, cl.Levels)
		}
		lists = append(lists, l)
	}
	return chars, lists, nil
}

// variantFields are the Unihan fields whose variants stand in for a
// character Commons has no file of: the traditional form (马 -> 馬), the
// Japanese old form (気 -> 氣) and a Z variant (the same character, another
// glyph shape).
var variantFields = map[string]bool{"kTraditionalVariant": true, "kJapaneseOldVariant": true, "kZVariant": true}

// loadVariants reads Unihan_Variants.txt from the Unihan zip: character ->
// its variants of variantFields, in file order.
func loadVariants(zipPath string) (map[string][]string, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("unihan: %w (run make data first)", err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name != "Unihan_Variants.txt" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		return parseVariants(rc)
	}
	return nil, fmt.Errorf("unihan: %s has no Unihan_Variants.txt", zipPath)
}

func parseVariants(r io.Reader) (map[string][]string, error) {
	out := map[string][]string{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 3 || !variantFields[f[1]] {
			continue
		}
		ch, ok := codePoint(f[0])
		if !ok {
			return nil, fmt.Errorf("unihan variants: bad code point in %q", line)
		}
		for _, v := range strings.Fields(f[2]) {
			v, _, _ = strings.Cut(v, "<") // U+XXXX<kSource
			if vc, ok := codePoint(v); ok && vc != ch && !slices.Contains(out[ch], vc) {
				out[ch] = append(out[ch], vc)
			}
		}
	}
	return out, sc.Err()
}

func codePoint(s string) (string, bool) {
	hex, ok := strings.CutPrefix(s, "U+")
	if !ok {
		return "", false
	}
	n, err := strconv.ParseUint(hex, 16, 32)
	if err != nil || n > 0x10FFFF {
		return "", false
	}
	return string(rune(n)), true
}

// maxCandidates bounds the forms tried per character: itself and its first
// variants.
const maxCandidates = 4

// candidates are the characters whose Commons files may stand for c: c
// itself first.
func candidates(c string, variants map[string][]string) []string {
	out := []string{c}
	for _, v := range variants[c] {
		if len(out) == maxCandidates {
			break
		}
		if lexicon.IsHan(v) && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}
