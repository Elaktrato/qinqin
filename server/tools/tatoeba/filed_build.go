package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Further filter steps of the filed packs, after filterLanguage's.
const (
	stepFiledCoverage = "words the form index does not know"
	stepFiledNoWord   = "no word that files"
	stepFiledSkip     = "skip list (teacher review)"
)

// filedSentence is a sentence that passed the text filters of at
// least one pack, with what the filing found.
type filedSentence struct {
	tokens   []wordToken
	words    []entryWord // the entries it is filed under, in sentence order
	coverage float64
}

// filedPack is one pack's result.
type filedPack struct {
	rules    FiledPack
	read     int
	drops    *counter
	filtered int
	groups   []filedGroup
	bundled  []*candidate // every sentence in some group, by id
}

type filedGroup struct {
	word      entryWord
	sentences []*candidate
}

// filedRun is the whole run: both packs and the filing statistics.
type filedRun struct {
	cfg       filedConfig
	words     *wordIndex
	forms     *formIndex
	packs     []*filedPack
	links     map[linkKind]int     // words by what the filing found
	ambiguous map[string]int       // "word: lemma, lemma" → count
	homograph map[string]int       // keys → count
	noWord    map[string]int       // lemma → count
	unknown   map[string]int       // word → count
	frequency map[string]int       // entry key → sentences filed under it (before the cap and the skip list)
	byKey     map[string]entryWord // every entry filed under
	skips     []skipLine           // the skip list
	skipUsed  map[int]bool         // skip lines that matched a sentence
	sentences map[int64]*filedSentence
}

// buildFiled reads the files, filters, files and writes the language's
// packs and the reports.
func buildFiled(c filedConfig) error {
	if err := c.checkLicencePage(); err != nil {
		return err
	}
	rr := c.lang.section(c.Rules)
	if rr == nil {
		return fmt.Errorf("the rules have no %s section", c.lang.code)
	}
	skips, err := readSkipList(c.Skip, rr)
	if err != nil {
		return err
	}
	var trans []string
	for _, p := range rr.Packs {
		trans = append(trans, p.Translation)
	}
	fmt.Fprintf(c.Log, "reading the Tatoeba files\n")
	ex, err := readExport(c.opener(), []string{rr.Tatoeba}, trans)
	if err != nil {
		return err
	}
	run := &filedRun{
		cfg: c, links: map[linkKind]int{}, ambiguous: map[string]int{}, homograph: map[string]int{}, noWord: map[string]int{},
		unknown: map[string]int{}, frequency: map[string]int{}, byKey: map[string]entryWord{}, skips: skips, skipUsed: map[int]bool{},
		sentences: map[int64]*filedSentence{},
	}
	if run.words, err = loadWords(c.Words, c.lang.code); err != nil {
		return err
	}

	// The text filters of each pack (its translation language).
	lr := LangRules{Tatoeba: rr.Tatoeba, MinRunes: rr.MinRunes, MaxRunes: rr.MaxRunes, DenyWords: rr.DenyWords}
	kept := map[string][]*candidate{}
	for _, p := range rr.Packs {
		rules := c.Rules
		rules.TranslationLanguage = p.Translation
		list, read, drops := filterLanguage(ex, rules, lr)
		kept[p.PackID] = list
		run.packs = append(run.packs, &filedPack{rules: p, read: read, drops: drops, filtered: len(list)})
		for _, cand := range list {
			if run.sentences[cand.s.ID] == nil {
				run.sentences[cand.s.ID] = &filedSentence{tokens: splitWords(cand.s.Text, c.lang)}
			}
		}
	}

	// Names are told from common words by every sentence of the language read, the
	// filtered-out ones too (more evidence, nothing shown).
	names := newNameCounts()
	need := map[string]bool{}
	for _, s := range ex.sentences {
		if s.Lang != rr.Tatoeba {
			continue
		}
		toks := splitWords(s.Text, c.lang)
		names.add(toks)
		if run.sentences[s.ID] != nil {
			for _, t := range toks {
				need[t.key] = true
			}
		}
	}
	fmt.Fprintf(c.Log, "reading the form index for %d distinct words\n", len(need))
	if run.forms, err = loadForms(c.Forms, c.lang.code, need); err != nil {
		return err
	}
	skipWords := map[string]bool{}
	for _, w := range rr.SkipWords {
		skipWords[w] = true
	}
	linker := &wordLinker{forms: run.forms, words: run.words, names: names, rules: rr, skip: skipWords}
	for _, id := range sortedIDs(run.sentences) {
		s := run.sentences[id]
		known := 0
		for _, t := range s.tokens {
			w, how, detail := linker.link(t)
			run.links[how]++
			switch how {
			case linkFiled:
				known++
				if !slices.ContainsFunc(s.words, func(o entryWord) bool { return o.key == w.key }) {
					s.words = append(s.words, w)
				}
				run.byKey[w.key] = w
			case linkName, linkSkipWord:
				known++
			case linkAmbiguous:
				known++
				run.ambiguous[t.key+": "+strings.Join(detail, ", ")]++
			case linkNoWord:
				known++
				run.noWord[detail[0]]++
			case linkHomograph:
				known++
				run.homograph[strings.Join(detail, " ")]++
			case linkUnknown:
				run.unknown[t.key]++
			}
		}
		if len(s.tokens) > 0 {
			s.coverage = float64(known) / float64(len(s.tokens))
		}
		// How often a word is met: the sentences filed under it, before
		// the cap and the skip list (ranks the review sample).
		if s.coverage >= rr.MinCoverage {
			for _, w := range s.words {
				run.frequency[w.key]++
			}
		}
	}

	// File each pack's sentences under their words, shortest first.
	for _, p := range run.packs {
		run.file(p, kept[p.rules.PackID])
	}
	if err := run.writePacks(); err != nil {
		return err
	}
	return run.writeReports()
}

// file groups a pack's sentences under their words: the coverage rule, the
// skip list, then at most maxPerWord a word, shortest first (then a native
// owner, then the lower id).
func (r *filedRun) file(p *filedPack, list []*candidate) {
	rr := r.cfg.lang.section(r.cfg.Rules)
	for _, step := range []string{stepFiledCoverage, stepFiledNoWord, stepFiledSkip} {
		p.drops.add(step, 0)
	}
	byKey := map[string][]*candidate{}
	for _, c := range list {
		s := r.sentences[c.s.ID]
		if s.coverage < rr.MinCoverage || len(s.tokens) == 0 {
			p.drops.add(stepFiledCoverage, 1)
			continue
		}
		filed := false
		for _, w := range s.words {
			if r.skipped(c.s.ID, w.key, p.rules.gloss()) {
				continue
			}
			byKey[w.key] = append(byKey[w.key], c)
			filed = true
		}
		if !filed {
			if len(s.words) > 0 {
				p.drops.add(stepFiledSkip, 1)
			} else {
				p.drops.add(stepFiledNoWord, 1)
			}
		}
	}
	inPack := map[int64]*candidate{}
	for _, key := range sortedKeys(byKey) {
		cs := byKey[key]
		slices.SortStableFunc(cs, func(a, b *candidate) int {
			switch {
			case a.runes != b.runes:
				return a.runes - b.runes
			case a.native != b.native:
				if a.native {
					return -1
				}
				return 1
			case a.s.ID < b.s.ID:
				return -1
			case a.s.ID > b.s.ID:
				return 1
			}
			return 0
		})
		if len(cs) > r.cfg.Rules.MaxPerWord {
			cs = cs[:r.cfg.Rules.MaxPerWord]
		}
		p.groups = append(p.groups, filedGroup{word: r.byKey[key], sentences: cs})
		for _, c := range cs {
			inPack[c.s.ID] = c
		}
	}
	for _, c := range inPack {
		p.bundled = append(p.bundled, c)
	}
	slices.SortFunc(p.bundled, func(a, b *candidate) int { return compareID(a.s.ID, b.s.ID) })
}

func compareID(a, b int64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func sortedIDs[V any](m map[int64]V) []int64 {
	ids := make([]int64, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// skipLine is one line of the skip list: a Tatoeba sentence left out
// under one word (its entry key) or every word ("*"), in one pack ("en",
// "de") or both ("*"), with the reason.
type skipLine struct {
	line             int
	id               int64
	key, pack, cause string
}

// skipped reports whether the skip list leaves the sentence out under the
// word in the pack, and records the lines that matched.
func (r *filedRun) skipped(id int64, key, pack string) bool {
	hit := false
	for _, s := range r.skips {
		if s.id == id && (s.key == "*" || s.key == key) && (s.pack == "*" || s.pack == pack) {
			r.skipUsed[s.line] = true
			hit = true
		}
	}
	return hit
}

// readSkipList reads the skip list: "#" lines are comments; every other
// line is id, entry key or "*", pack ("en", "de" … or "*") and the reason,
// tab separated. A missing file is an empty list.
func readSkipList(file string, rr *FiledRules) ([]skipLine, error) {
	f, err := os.Open(file)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	packs := map[string]bool{"*": true}
	for _, p := range rr.Packs {
		packs[p.gloss()] = true
	}
	var out []skipLine
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 4 {
			return nil, fmt.Errorf("%s line %d: %d columns, want 4 (id, entry key or *, pack or *, reason)", file, n, len(cols))
		}
		id, err := strconv.ParseInt(cols[0], 10, 64)
		switch {
		case err != nil || id <= 0:
			return nil, fmt.Errorf("%s line %d: %q is not a Tatoeba sentence id", file, n, cols[0])
		case strings.TrimSpace(cols[1]) == "":
			return nil, fmt.Errorf("%s line %d: no entry key (write * for every word)", file, n)
		case !packs[cols[2]]:
			return nil, fmt.Errorf("%s line %d: pack %q is not one of the rules' (en, de …) or *", file, n, cols[2])
		case strings.TrimSpace(cols[3]) == "" || utf8.RuneCountInString(cols[3]) > 500:
			return nil, fmt.Errorf("%s line %d: a reason of 1 to 500 characters is required", file, n)
		}
		out = append(out, skipLine{line: n, id: id, key: cols[1], pack: cols[2], cause: cols[3]})
	}
	return out, sc.Err()
}
