package graded_test

import (
	"bufio"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"

	"qinqin/internal/dict"
	"qinqin/internal/lang"
	"qinqin/internal/lemma"
	"qinqin/internal/lemmaforms"
	"qinqin/internal/pack"
)

// wordPacks are the shipped packs the level check reads a word language's texts with: its dictionary (the one the
// language's level list belongs to) and, where the language has one, its form index.
var wordPacks = map[string][]string{
	"de": {"enwiktionary-de-en"},
	"ru": {"ru-words", "ru-forms"},
	"pt": {"pt-words", "pt-forms"},
	"ms": {"enwiktionary-ms-en", "ms-en-ai", "ms-forms"},
	"es": {"es-words", "es-forms"},
	"lt": {"lt-words", "lt-words-ai", "lt-forms", "lt-forms-ai"},
	"ko": {"ko-words"},
	"fr": {"fr-words", "fr-forms"},
	"it": {"it-words", "it-forms"},
	"en": {"en-words", "en-forms"},
}

// elidedPieces are the pieces of a word with an apostrophe as a language with elision writes them in its dictionary:
// the apostrophe kept with the piece before it (French l' and qu' of l'école, qu'il; Italian dell' of dell'acqua), and
// English clitics with the apostrophe they start with ('s, 're, 'll) and n't with the verb before it (do of don't).
func elidedPieces(w string) []string {
	var out []string
	runes := []rune(w)
	from := 0
	for i, r := range runes {
		if r != '\'' && r != '’' {
			continue
		}
		out = append(out, string(runes[from:i+1]))
		rest := runes[i:]
		if end := slices.IndexFunc(rest[1:], func(r rune) bool { return r == '\'' || r == '’' || r == '-' }); end >= 0 {
			rest = rest[:end+1]
		}
		out = append(out, string(rest))
		if i-1 > from && (runes[i-1] == 'n' || runes[i-1] == 'N') {
			out = append(out, string(runes[from:i-1]), string(runes[i-1:]))
		}
		from = i + 1
	}
	return out
}

// nopCloser is a writer whose Close does nothing (the file is closed on its own).
type nopCloser struct{ io.Writer }

func (nopCloser) Close() error { return nil }

// dataDir is plugins/data of the repository.
func dataDir(parts ...string) string {
	return filepath.Join(append([]string{"..", "..", "..", "..", "..", "plugins", "data"}, parts...)...)
}

// textWords are the lower-case words of texts (runs of letters and combining marks), each hyphenated or apostrophe
// word also in its parts.
func textWords(language string, texts []string) map[string]bool {
	out := map[string]bool{}
	for _, t := range texts {
		for _, w := range strings.FieldsFunc(t, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.Is(unicode.Mn, r) && r != '-' && r != '\'' && r != '’'
		}) {
			w = strings.Trim(w, "-'’")
			if w == "" {
				continue
			}
			out[lemmaforms.Key(language, w)] = true
			out[strings.ToLower(w)] = true
			// The dictionaries write a word with the typewriter apostrophe (aujourd'hui, d'accord); a text may use ’.
			out[strings.ToLower(strings.ReplaceAll(w, "’", "'"))] = true
			for _, part := range strings.FieldsFunc(w, func(r rune) bool { return r == '-' || r == '\'' || r == '’' }) {
				out[lemmaforms.Key(language, part)] = true
				out[strings.ToLower(part)] = true
			}
			for _, piece := range elidedPieces(w) {
				out[strings.ToLower(piece)] = true
				out[strings.ToLower(strings.ReplaceAll(piece, "’", "'"))] = true
			}
		}
	}
	return out
}

// importWords imports the language's wordPacks into sqlDB, cut down to what reading texts can reach: the form
// index rows of the texts' words, and the dictionary entries written as a word, a lemma the form index or the
// lemma rules lead a word to, a separable verb of a word and a particle, or (in a language with compounds) a part
// of a word. Without a form index pack or dictionary on disk (make data) the test fails.
func importWords(t *testing.T, sqlDB *sql.DB, language string, texts []string) {
	t.Helper()
	ctx := context.Background()
	words := textWords(language, texts)
	keep := map[string]bool{}
	for w := range words {
		keep[w] = true
	}
	profile := lang.ProfileOf(language)
	registerRules(t, language)
	if tb := lemma.For(language); tb != nil {
		for w := range words {
			for _, c := range tb.Deinflect(w) {
				keep[strings.ToLower(c.Form)] = true
			}
		}
	}
	for w := range words {
		for _, p := range profile.SeparableParticles {
			keep[p+w] = true
		}
	}
	packs := wordPacks[language]
	if len(packs) == 0 {
		t.Fatalf("no word packs listed for %s (wordPacks)", language)
	}
	// Form index packs first: their lemmas widen the dictionary cut.
	ordered := slices.Clone(packs)
	slices.SortStableFunc(ordered, func(a, b string) int { return boolInt(!isForms(a)) - boolInt(!isForms(b)) })
	for _, id := range ordered {
		src := dataDir(id)
		dir := t.TempDir()
		raw, err := os.ReadFile(filepath.Join(src, "manifest.json"))
		if err != nil {
			t.Fatalf("%s: %v (run make data)", id, err)
		}
		if err := os.WriteFile(filepath.Join(dir, "manifest.json"), raw, 0o644); err != nil {
			t.Fatal(err)
		}
		if isForms(id) {
			name := lemmaforms.File + ".gz"
			if _, err := os.Stat(filepath.Join(src, name)); err != nil {
				name = lemmaforms.File
			}
			cutForms(t, language, filepath.Join(src, name), filepath.Join(dir, name), words, keep)
			p, err := pack.LoadPack(dir)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := lemmaforms.Import(ctx, sqlDB, p); err != nil {
				t.Fatalf("%s: %v", id, err)
			}
			continue
		}
		cutDictionary(t, filepath.Join(src, "dictionary.json"), filepath.Join(dir, "dictionary.json"), words, keep, profile.Compounds)
		p, err := pack.LoadPack(dir)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := dict.ImportLexicon(ctx, sqlDB, &p); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
	}
}

func isForms(id string) bool {
	return strings.HasSuffix(id, "-forms") || strings.Contains(id, "-forms-")
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// cutForms copies the rows of a forms-tsv file (gzipped when its name ends in .gz) whose form is one of words, and
// adds their lemmas to keep.
func cutForms(t *testing.T, language, from, to string, words, keep map[string]bool) {
	t.Helper()
	in, err := os.Open(from)
	if err != nil {
		t.Fatalf("%v (run make data)", err)
	}
	defer in.Close()
	var r io.Reader = in
	gz := strings.HasSuffix(from, ".gz")
	if gz {
		zr, err := gzip.NewReader(in)
		if err != nil {
			t.Fatal(err)
		}
		r = zr
	}
	out, err := os.Create(to)
	if err != nil {
		t.Fatal(err)
	}
	var zw io.WriteCloser = nopCloser{out}
	if gz {
		zw = gzip.NewWriter(out)
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		cols := strings.Split(line, "\t")
		if len(cols) < 2 || strings.HasPrefix(line, "#") {
			continue
		}
		if words[lemmaforms.Key(language, cols[0])] || words[strings.ToLower(cols[0])] {
			if _, err := zw.Write([]byte(line + "\n")); err != nil {
				t.Fatal(err)
			}
			keep[strings.ToLower(cols[1])] = true
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
}

// cutDictionary copies the entries of a dictionary.json whose written form (lower case) is in keep, or, with
// compounds, is a part of at least three letters of one of words.
func cutDictionary(t *testing.T, from, to string, words, keep map[string]bool, compounds bool) {
	t.Helper()
	raw, err := os.ReadFile(from)
	if err != nil {
		t.Fatalf("%v (run make data)", err)
	}
	var file map[string]json.RawMessage
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	var entries []json.RawMessage
	if err := json.Unmarshal(file["entries"], &entries); err != nil {
		t.Fatal(err)
	}
	var list []string
	for w := range words {
		list = append(list, w)
	}
	var kept []json.RawMessage
	for _, e := range entries {
		var head struct {
			Written string `json:"written"`
		}
		if err := json.Unmarshal(e, &head); err != nil {
			t.Fatal(err)
		}
		w := strings.ToLower(head.Written)
		ok := keep[w]
		if !ok && compounds && len([]rune(w)) >= 3 {
			ok = slices.ContainsFunc(list, func(x string) bool { return strings.Contains(x, w) })
		}
		if ok {
			kept = append(kept, e)
		}
	}
	body, err := json.Marshal(kept)
	if err != nil {
		t.Fatal(err)
	}
	file["entries"] = body
	out, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(to, out, 0o644); err != nil {
		t.Fatal(err)
	}
}

// registerRules registers the language's shipped lemma rules pack (plugins/data/<language>-lemma), as a server
// that installed it has them.
func registerRules(t *testing.T, language string) {
	t.Helper()
	raw, err := os.ReadFile(dataDir(language+"-lemma", "rules.json"))
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	tb, err := lemma.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	lemma.Register(tb)
}

// elidedForms are the elided and cut-short words and the clitics of French, Italian and English (lowercase,
// typewriter apostrophe) with the full word they are cut from: the dictionaries keep l', dell', bel and 's as entries
// of their own that no level list names, so the level check counts each at its full word's level (l' at le, dell' at
// di, bel at bello, don't at do). en-words has no n't, 're or 'd: the lookup reads those as not, are and would
// (lookup.cliticWords), so they need no entry here.
var elidedForms = map[string]map[string]string{
	"fr": {"l'": "le", "j'": "je", "m'": "me", "t'": "te", "s'": "se", "n'": "ne", "qu'": "que", "c'": "ce",
		"d'": "de", "jusqu'": "jusque", "lorsqu'": "lorsque", "puisqu'": "puisque", "quelqu'": "quelque",
		// Not elided: the determiners and pronouns the fr-forms index has no row for (it has ma, nos, leurs, ces).
		"sa": "son", "ses": "son", "mes": "mon", "ta": "ton", "tes": "ton", "vos": "votre", "tous": "tout",
		"toutes": "tout"},
	"it": {"l'": "lo", "un'": "una", "dell'": "di", "all'": "a", "nell'": "in", "dall'": "da",
		"sull'": "su", "coll'": "con", "quest'": "questo", "quell'": "quello", "c'": "ci", "m'": "mi", "t'": "ti",
		"s'": "si", "v'": "vi", "d'": "di", "n'": "ne", "po'": "poco", "com'": "come", "dov'": "dove", "anch'": "anche",
		"cos'": "cosa", "bell'": "bello", "sant'": "santo", "tutt'": "tutto", "mezz'": "mezzo", "nient'": "niente",
		"quand'": "quando", "senz'": "senza", "qualcos'": "qualcosa", "nessun'": "nessuno", "buon'": "buono",
		"grand'": "grande", "ciascun'": "ciascuno", "alcun'": "alcuno", "qual'": "quale",
		"bel": "bello", "quel": "quello", "buon": "buono", "gran": "grande", "san": "santo", "nessun": "nessuno",
		// Cut short before a name or a consonant, or a d added before a vowel (signor Rossi, mal di testa, ed era).
		"signor": "signore", "mal": "male", "ed": "e", "ad": "a", "od": "o",
		// Elided expressions the it-words dictionary keeps as entries of their own: at the level of their full word.
		"com'è": "come", "dov'è": "dove", "quest'anno": "questo", "all'improvviso": "improvviso", "all'ultimo": "ultimo"},
	"en": {"'s": "be", "'re": "be", "'m": "be", "'ll": "will", "'ve": "have", "'d": "would", "n't": "not",
		"don't": "do", "doesn't": "do", "didn't": "do", "can't": "can", "won't": "will", "isn't": "be",
		"aren't": "be", "wasn't": "be", "weren't": "be", "haven't": "have", "hasn't": "have", "hadn't": "have",
		"couldn't": "could", "wouldn't": "would", "shouldn't": "should", "mustn't": "must", "shan't": "shall",
		"let's": "let"},
}

// contractionTails are the words after the apostrophe of a French contraction the dictionary keeps whole (n'est,
// s'il, qu'elle, l'a, jusqu'au).
var contractionTails = set("il ils elle elles on un une est était a ai as avait y en au aux")

// formOfGloss finds the lemmas a short form entry's gloss names ("first-person singular present of sein – to be",
// "dative masculine/neuter singular of der: the", "contraction of zu + der", "past participle of gehen").
var formOfGloss = regexp.MustCompile(`(?:\bof|\+) (\p{L}+)`)

// formsOf maps each lower-case word of words that a dictionary of the language's wordPacks has a form entry for
// (German: the irregular forms and the inflected articles and pronouns, which the lemma rules do not reach) to the
// lemmas its glosses name, and a reduplicated word (x-x) to x. The level check counts such a word at its lemma's level: bin at sein's, dem at der's.
func formsOf(t *testing.T, language string, words map[string]bool) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	for w := range words {
		// A reduplicated word (Malay sama-sama, kadang-kadang) counts at its base word's level.
		if a, b, ok := strings.Cut(w, "-"); ok && a == b && a != "" {
			out[w] = append(out[w], a)
		}
	}
	for form, full := range elidedForms[language] {
		for _, f := range []string{form, strings.ReplaceAll(form, "'", "’")} {
			if words[f] {
				out[f] = append(out[f], full)
			}
		}
	}
	// A contraction the dictionary keeps whole (French n'est, s'il, qu'elle, j'ai, l'a, jusqu'au) counts at the level
	// of the full word of its elided head (ne, se, que, je, le, jusque) when what follows the apostrophe is a pronoun,
	// an article or a form of avoir or être; d'abord and aujourd'hui keep their own level.
	for w := range words {
		i := strings.IndexAny(w, "'’")
		if language != "fr" || i <= 0 {
			continue
		}
		_, tail, _ := strings.Cut(strings.ReplaceAll(w, "’", "'"), "'")
		if !contractionTails[tail] {
			continue
		}
		if full, ok := elidedForms[language][w[:i]+"'"]; ok && !slices.Contains(out[w], full) {
			out[w] = append(out[w], full)
		}
	}
	for _, id := range wordPacks[language] {
		if isForms(id) {
			continue
		}
		raw, err := os.ReadFile(dataDir(id, "dictionary.json"))
		if err != nil {
			t.Fatal(err)
		}
		var file struct {
			Entries []struct {
				Written string   `json:"written"`
				Glosses []string `json:"glosses"`
			} `json:"entries"`
		}
		if err := json.Unmarshal(raw, &file); err != nil {
			t.Fatal(err)
		}
		for _, e := range file.Entries {
			w := strings.ToLower(e.Written)
			if !words[w] {
				continue
			}
			for _, g := range e.Glosses {
				if !strings.Contains(g, " of ") {
					continue
				}
				for _, m := range formOfGloss.FindAllStringSubmatch(g, -1) {
					if !slices.Contains(out[w], m[1]) {
						out[w] = append(out[w], m[1])
					}
				}
			}
		}
	}
	return out
}
