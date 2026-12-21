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

// How a Russian sentence's words are filed (#720): each word is looked up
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

// ruWord is one ru-words entry a sentence can be filed under.
type ruWord struct {
	key, written, stressed, pos string
}

// ruWords is the words packs' entries by written form and part of speech.
type ruWords struct {
	byLemma map[string][]ruWord // written + "\t" + pos
	packs   []string            // "<id> <version>" of each words pack
}

// loadRuWords reads the dictionary.json of each words pack (ru-words, and
// ru-words-wiktionary when built).
func loadRuWords(dirs []string) (*ruWords, error) {
	w := &ruWords{byLemma: map[string][]ruWord{}}
	for _, dir := range dirs {
		var m struct {
			ID, Version, Language, Type string
		}
		if err := readJSON(filepath.Join(dir, "manifest.json"), &m); err != nil {
			return nil, err
		}
		if m.Language != "ru" || m.Type != "dictionary" {
			return nil, fmt.Errorf("%s: not a Russian dictionary pack", dir)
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
			rw := ruWord{key: e.Key, written: e.Written, stressed: e.Written, pos: e.POS[0]}
			for _, r := range e.Readings {
				if r.Type == "stress" && r.Value != "" {
					rw.stressed = r.Value
					break
				}
			}
			k := rw.written + "\t" + rw.pos
			if !slices.ContainsFunc(w.byLemma[k], func(o ruWord) bool { return o.key == rw.key }) {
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

// ruForms is the part of the form index the sentences need: the rows of
// every folded form that occurs in them.
type ruForms struct {
	byKey map[string][]formRow
	packs []string // "<id> <version>"
	rows  int      // rows read
}

// loadRuForms scans each form index pack (forms.tsv.gz or forms.tsv) and
// keeps the rows whose folded form is in need (the whole index has
// millions of rows; the sentences use a small part).
func loadRuForms(dirs []string, need map[string]bool) (*ruForms, error) {
	f := &ruForms{byKey: map[string][]formRow{}}
	for _, dir := range dirs {
		var m struct{ ID, Version, Language, Type string }
		if err := readJSON(filepath.Join(dir, "manifest.json"), &m); err != nil {
			return nil, err
		}
		if m.Language != "ru" || m.Type != lemmaforms.Type {
			return nil, fmt.Errorf("%s: not a Russian %s pack", dir, lemmaforms.Type)
		}
		r, err := openForms(dir)
		if err != nil {
			return nil, err
		}
		_, err = lemmaforms.Scan("ru", r, func(row lemmaforms.Row) error {
			f.rows++
			k := lemmaforms.Key("ru", row.Form)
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

// ruToken is one word of a sentence.
type ruToken struct {
	text    string // as written
	key     string // lemmaforms.Key
	initial bool   // the sentence's first word
	capital bool   // written with a capital
	letters bool   // Cyrillic letters (and inner hyphens, stress marks) only
}

// ruTokens splits a sentence into its words: runs of letters and
// combining marks, with a hyphen between two letters kept inside
// (по-русски, кто-нибудь).
func ruTokens(text string) []ruToken {
	rs := []rune(text)
	isWord := func(c rune) bool { return unicode.IsLetter(c) || unicode.Is(unicode.Mn, c) }
	var out []ruToken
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
		t := ruToken{text: w, key: lemmaforms.Key("ru", w), initial: len(out) == 0, capital: unicode.IsUpper(rs[i]), letters: true}
		for _, c := range w {
			if unicode.IsLetter(c) && !unicode.Is(unicode.Cyrillic, c) {
				t.letters = false
			}
		}
		out = append(out, t)
		i = j
	}
	return out
}

// ruNames counts, for each folded word, how often it is written with a
// capital inside a sentence (never the first word), to tell names (Том,
// Мэри) from common words.
type ruNames struct {
	capital, all map[string]int
}

func newRuNames() *ruNames { return &ruNames{capital: map[string]int{}, all: map[string]int{}} }

func (n *ruNames) add(tokens []ruToken) {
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
func (n *ruNames) isName(t ruToken, share float64, minCount int) bool {
	if !t.initial {
		return t.capital
	}
	all := n.all[t.key]
	return all >= minCount && float64(n.capital[t.key]) >= share*float64(all)
}

// ruLink is what the filing found for one word of a sentence.
type ruLink int

const (
	linkFiled     ruLink = iota // one entry
	linkName                    // a name: known, not filed
	linkUnknown                 // not in the index
	linkAmbiguous               // several lemmas
	linkNoWord                  // the lemma has no ru-words entry
	linkHomograph               // the lemma has several ru-words entries of its part of speech
	linkSkipWord                // the lemma is one of the rules' skipWords
)

// ruLinker files words: the form index, the words and the names.
type ruLinker struct {
	forms *ruForms
	words *ruWords
	names *ruNames
	rules *RussianRules
	skip  map[string]bool
}

// link files one word: the entry it is filed under (when linkFiled) and
// what was found; for an ambiguous word, its lemmas.
func (l *ruLinker) link(t ruToken) (ruWord, ruLink, []string) {
	rows := l.forms.byKey[t.key]
	if !t.letters {
		return ruWord{}, linkUnknown, nil
	}
	proper := func(r formRow) bool { return unicode.IsUpper([]rune(r.lemma)[0]) }
	if l.names.isName(t, l.rules.NameShare, l.rules.NameMinCount) {
		// A name is filed only under a proper noun of the dictionary
		// (Москве under Москва), never under the common word it spells.
		if rows = slices.DeleteFunc(slices.Clone(rows), func(r formRow) bool { return !proper(r) }); len(rows) == 0 {
			return ruWord{}, linkName, nil
		}
	} else if common := slices.DeleteFunc(slices.Clone(rows), proper); !t.capital && len(common) > 0 {
		rows = common // вера written small is the word, not the name Вера
	}
	if len(rows) == 0 {
		return ruWord{}, linkUnknown, nil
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
		return ruWord{}, linkAmbiguous, lemmas
	}
	p := pairs[0]
	if l.skip[p.lemma] {
		return ruWord{}, linkSkipWord, nil
	}
	switch ws := l.words.byLemma[p.lemma+"\t"+p.pos]; len(ws) {
	case 0:
		return ruWord{}, linkNoWord, []string{p.lemma + " (" + p.pos + ")"}
	case 1:
		return ws[0], linkFiled, nil
	default:
		var keys []string
		for _, w := range ws {
			keys = append(keys, w.key)
		}
		return ruWord{}, linkHomograph, keys
	}
}
