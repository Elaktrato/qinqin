package main

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"qinqin/internal/lang"
	"qinqin/internal/lemmaforms"
)

// How a sentence's words are filed (Russian #720, European Portuguese #744;
// the examples are Russian): each word is looked up
// in the ru-forms index by its folded form (lemmaforms.Key: lower case,
// stress marks stripped, ё as е) and filed under the ru-words entry of its
// lemma, by the entry key. Only a word that leads to one entry is filed:
//
//   - rows whose form keeps the word's ё (or е) as written win over the
//     folded ones (всё is the neuter of весь and the word всё, все only the
//     plural of весь);
//   - of several lemmas, the one written as the word itself wins (мой is the
//     pronoun, not the imperative of мыть; три the number); several still
//     (стали: сталь and стать) is ambiguous and not filed;
//   - a lemma with no ru-words entry of its part of speech (an OpenCorpora
//     lemma) is not filed, nor one with several (за́мок and замо́к, which
//     unstressed text cannot tell apart);
//   - a name (Том) is not filed under the common word it spells (том).
//
// A wrong example teaches a wrong word; a missing one costs nothing (the
// plan's ruling 8.5 for stress marks, applied to filing).

// entryWord is one words pack entry a sentence can be filed under.
type entryWord struct {
	key, written, stressed, pos string
}

// wordIndex is the words packs' entries by written form and part of speech.
type wordIndex struct {
	byLemma map[string][]entryWord // written + "\t" + pos
	packs   []string               // "<id> <version>" of each words pack
}

// loadWords reads the dictionary.json of each words pack (ru-words, and
// ru-words-wiktionary when built; pt-words).
func loadWords(dirs []string, language string) (*wordIndex, error) {
	w := &wordIndex{byLemma: map[string][]entryWord{}}
	for _, dir := range dirs {
		var m struct {
			ID, Version, Language, Type string
		}
		if err := readJSON(filepath.Join(dir, "manifest.json"), &m); err != nil {
			return nil, err
		}
		if m.Language != language || m.Type != "dictionary" {
			return nil, fmt.Errorf("%s: not a dictionary pack of language %s", dir, language)
		}
		var f struct {
			Entries []struct {
				Written  string   `json:"written"`
				Key      string   `json:"key"`
				Kind     string   `json:"kind"`
				POS      []string `json:"pos"`
				Readings []struct {
					Type  string `json:"type"`
					Value string `json:"value"`
				} `json:"readings"`
			} `json:"entries"`
		}
		if err := readJSON(filepath.Join(dir, "dictionary.json"), &f); err != nil {
			return nil, err
		}
		for _, e := range f.Entries {
			if e.Kind != "word" || e.Key == "" || e.Written == "" || len(e.POS) == 0 {
				continue
			}
			rw := entryWord{key: e.Key, written: e.Written, stressed: e.Written, pos: e.POS[0]}
			for _, r := range e.Readings {
				if r.Type == "stress" && r.Value != "" {
					rw.stressed = r.Value
					break
				}
			}
			k := rw.written + "\t" + rw.pos
			if !slices.ContainsFunc(w.byLemma[k], func(o entryWord) bool { return o.key == rw.key }) {
				w.byLemma[k] = append(w.byLemma[k], rw)
			}
		}
		w.packs = append(w.packs, m.ID+" "+m.Version)
	}
	return w, nil
}

func readJSON(file string, v any) error {
	b, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	return nil
}

// formRow is what the filing needs of a forms.tsv line.
type formRow struct{ form, lemma, pos string }

// formIndex is the part of the form index the sentences need: the rows of
// every folded form that occurs in them.
type formIndex struct {
	byKey map[string][]formRow
	packs []string // "<id> <version>"
	rows  int      // rows read
}

// loadForms scans each form index pack (forms.tsv.gz or forms.tsv) and
// keeps the rows whose folded form is in need (the whole index has
// millions of rows; the sentences use a small part).
func loadForms(dirs []string, language string, need map[string]bool) (*formIndex, error) {
	f := &formIndex{byKey: map[string][]formRow{}}
	for _, dir := range dirs {
		var m struct{ ID, Version, Language, Type string }
		if err := readJSON(filepath.Join(dir, "manifest.json"), &m); err != nil {
			return nil, err
		}
		if m.Language != language || m.Type != lemmaforms.Type {
			return nil, fmt.Errorf("%s: not a %s pack of language %s", dir, lemmaforms.Type, language)
		}
		r, err := openForms(dir)
		if err != nil {
			return nil, err
		}
		_, err = lemmaforms.Scan(language, r, func(row lemmaforms.Row) error {
			f.rows++
			k := lemmaforms.Key(language, row.Form)
			if need[k] {
				fr := formRow{form: row.Form, lemma: row.Lemma, pos: row.POS}
				if !slices.Contains(f.byKey[k], fr) {
					f.byKey[k] = append(f.byKey[k], fr)
				}
			}
			return nil
		})
		r.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", dir, err)
		}
		f.packs = append(f.packs, m.ID+" "+m.Version)
	}
	return f, nil
}

func openForms(dir string) (io.ReadCloser, error) {
	if fh, err := os.Open(filepath.Join(dir, lemmaforms.FileGz)); err == nil {
		gz, err := gzip.NewReader(fh)
		if err != nil {
			fh.Close()
			return nil, fmt.Errorf("%s/%s: %w", dir, lemmaforms.FileGz, err)
		}
		return multiCloser{gz, func() { fh.Close() }}, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return os.Open(filepath.Join(dir, lemmaforms.File))
}

// wordToken is one word of a sentence.
type wordToken struct {
	text    string // as written
	key     string // lemmaforms.Key
	initial bool   // the sentence's first word
	capital bool   // written with a capital
	letters bool   // letters of the language's script (and inner hyphens, stress marks) only
}

// splitWords splits a sentence into its words: runs of letters and
// combining marks, with a hyphen between two letters kept inside
// (по-русски, кто-нибудь).
func splitWords(text string, l *filedLang) []wordToken {
	rs := []rune(text)
	isWord := func(c rune) bool { return unicode.IsLetter(c) || unicode.Is(unicode.Mn, c) }
	var out []wordToken
	for i := 0; i < len(rs); {
		if !isWord(rs[i]) {
			i++
			continue
		}
		j := i
		for j < len(rs) && (isWord(rs[j]) || (rs[j] == '-' || rs[j] == '\u2011') && j+1 < len(rs) && isWord(rs[j+1]) && j > i) {
			j++
		}
		w := string(rs[i:j])
		t := wordToken{text: w, key: lemmaforms.Key(l.code, w), initial: len(out) == 0, capital: unicode.IsUpper(rs[i]), letters: true}
		for _, c := range w {
			if unicode.IsLetter(c) && !l.letter(c) {
				t.letters = false
			}
		}
		out = append(out, t)
		i = j
	}
	return out
}

// nameCounts counts, for each folded word, how often it is written with a
// capital inside a sentence (never the first word), to tell names (Том,
// Мэри) from common words.
type nameCounts struct {
	capital, all map[string]int
}

func newNameCounts() *nameCounts {
	return &nameCounts{capital: map[string]int{}, all: map[string]int{}}
}

func (n *nameCounts) add(tokens []wordToken) {
	for _, t := range tokens {
		if t.initial {
			continue
		}
		n.all[t.key]++
		if t.capital {
			n.capital[t.key]++
		}
	}
}

// isName reports a word that is a name. Inside a sentence a capital says
// it (Russian writes only names with one there); the first word of a
// sentence is a name when, inside sentences, its form is written with a
// capital at least share of the time, seen there at least minCount times
// (Том читает: Том is Tom wherever else it occurs).
func (n *nameCounts) isName(t wordToken, share float64, minCount int) bool {
	if !t.initial {
		return t.capital
	}
	all := n.all[t.key]
	return all >= minCount && float64(n.capital[t.key]) >= share*float64(all)
}

// linkKind is what the filing found for one word of a sentence.
type linkKind int

const (
	linkFiled     linkKind = iota // one entry
	linkName                      // a name: known, not filed
	linkUnknown                   // not in the index
	linkAmbiguous                 // several lemmas
	linkNoWord                    // the lemma has no ru-words entry
	linkHomograph                 // the lemma has several ru-words entries of its part of speech
	linkSkipWord                  // the lemma is one of the rules' skipWords
)

// wordLinker files words: the form index, the words and the names.
type wordLinker struct {
	forms *formIndex
	words *wordIndex
	names *nameCounts
	rules *FiledRules
	skip  map[string]bool
}

// link files one word: the entry it is filed under (when linkFiled) and
// what was found; for an ambiguous word, its lemmas.
func (l *wordLinker) link(t wordToken) (entryWord, linkKind, []string) {
	rows := l.forms.byKey[t.key]
	if !t.letters {
		return entryWord{}, linkUnknown, nil
	}
	proper := func(r formRow) bool { return unicode.IsUpper([]rune(r.lemma)[0]) }
	if l.names.isName(t, l.rules.NameShare, l.rules.NameMinCount) {
		// A name is filed only under a proper noun of the dictionary
		// (Москве under Москва), never under the common word it spells.
		if rows = slices.DeleteFunc(slices.Clone(rows), func(r formRow) bool { return !proper(r) }); len(rows) == 0 {
			return entryWord{}, linkName, nil
		}
	} else if common := slices.DeleteFunc(slices.Clone(rows), proper); !t.capital && len(common) > 0 {
		rows = common // вера written small is the word, not the name Вера
	}
	if len(rows) == 0 {
		return entryWord{}, linkUnknown, nil
	}
	written := strings.ToLower(lang.StripStress(t.text))
	if exact := slices.DeleteFunc(slices.Clone(rows), func(r formRow) bool { return strings.ToLower(r.form) != written }); len(exact) > 0 {
		rows = exact
	}
	type pair struct{ lemma, pos string }
	var pairs []pair
	for _, r := range rows {
		if p := (pair{r.lemma, r.pos}); !slices.Contains(pairs, p) {
			pairs = append(pairs, p)
		}
	}
	if len(pairs) > 1 {
		if same := slices.DeleteFunc(slices.Clone(pairs), func(p pair) bool { return strings.ToLower(p.lemma) != written }); len(same) > 0 {
			pairs = same
		}
	}
	if len(pairs) > 1 {
		var lemmas []string
		for _, p := range pairs {
			lemmas = append(lemmas, p.lemma+" ("+p.pos+")")
		}
		return entryWord{}, linkAmbiguous, lemmas
	}
	p := pairs[0]
	if l.skip[p.lemma] {
		return entryWord{}, linkSkipWord, nil
	}
	switch ws := l.words.byLemma[p.lemma+"\t"+p.pos]; len(ws) {
	case 0:
		return entryWord{}, linkNoWord, []string{p.lemma + " (" + p.pos + ")"}
	case 1:
		return ws[0], linkFiled, nil
	default:
		var keys []string
		for _, w := range ws {
			keys = append(keys, w.key)
		}
		return entryWord{}, linkHomograph, keys
	}
}
