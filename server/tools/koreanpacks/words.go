package main

import (
	"html"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/tools/internal/packkit"
)

// dictLine is one line of ko-words' dictionary.json (format json,
// server/internal/dict/import.go): the headword as krdict writes it, the
// entry key krdict:<id> (homonyms stay apart: 배 pear, ship, belly), the
// part of speech, the standard pronunciation as readings of type pron,
// and the rest as attrs. The pack gives no meanings (krdict-en, krdict-es
// add them).
type dictLine struct {
	Written  string            `json:"written"`
	Key      string            `json:"key"`
	Kind     string            `json:"kind"`
	POS      []string          `json:"pos"`
	Readings []dictReading     `json:"readings,omitempty"`
	Attrs    map[string]string `json:"attrs,omitempty"`
}

type dictReading struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// readingPron is the reading type of the standard pronunciation in Hangul
// (발음, the ko profile's reading, K1).
const readingPron = "pron"

// keyPrefix makes an entry key from krdict's entry id.
const keyPrefix = "krdict:"

// posNames maps krdict's parts of speech onto the app's names.
var posNames = map[string]string{
	"명사": "noun", "의존 명사": "bound noun", "대명사": "pronoun", "수사": "numeral",
	"동사": "verb", "보조 동사": "auxiliary verb", "형용사": "adjective", "보조 형용사": "auxiliary adjective",
	"관형사": "determiner", "부사": "adverb", "감탄사": "interjection", "조사": "particle",
	"어미": "ending", "접사": "affix",
}

// units maps krdict's lexical units onto the attr unit (none for a word)
// and the part of speech of an entry krdict gives none (품사 없음).
var units = map[string]string{"단어": "", "구": "phrase", "관용구": "idiom", "속담": "proverb", "문법‧표현": "grammar"}

// levels maps krdict's vocabularyLevel (its own learner levels, not TOPIK).
var levels = map[string]string{"초급": "beginner", "중급": "intermediate", "고급": "advanced"}

// relationTypes maps krdict's relation types onto the attr related's.
var relationTypes = map[string]string{
	"파생어": "derivative", "비슷한말": "synonym", "반대말": "antonym", "높임말": "honorific", "낮춤말": "humble",
	"준말": "short", "본말": "full", "참고어": "see", "☞(가 보라)": "see", "유의어": "synonym", "큰말": "large", "작은말": "small", "센말": "strong", "여린말": "soft",
}

// Limits of what one entry keeps.
const (
	maxForms   = 40
	maxRelated = 40
)

// wordStats counts the words.
type wordStats struct {
	entries, kept, noWritten, duplicateKeys, readings, forms, related, origins int
	byUnit, byLevel, byPOS                                                     map[string]int
	originKinds                                                                map[string]int
	unknownPOS, unknownRelation                                                map[string]int
}

func newWordStats() wordStats {
	return wordStats{byUnit: map[string]int{}, byLevel: map[string]int{}, byPOS: map[string]int{}, originKinds: map[string]int{},
		unknownPOS: map[string]int{}, unknownRelation: map[string]int{}}
}

// cleanPron is a krdict pronunciation as a reading: the vowel length marks
// (ː and the ASCII : some entries use) dropped, since length is no longer
// taught as a distinction of standard speech and the reading is compared
// with the spelling to show it only where it differs (K7).
func cleanPron(p string) string {
	p = strings.NewReplacer("ː", "", ":", "").Replace(p)
	return strings.Join(strings.Fields(p), " ")
}

// cleanWritten trims a headword and folds its runs of spaces.
func cleanWritten(w string) string { return strings.Join(strings.Fields(w), " ") }

// originKind says what krdict's 원어 holds: Hanja only, Hanja with Hangul
// (加減하다, 가나다順), or a loanword's source form (television, gossip거리).
func originKind(o string) string {
	han, hangul, other := false, false, false
	for _, r := range o {
		switch {
		case unicode.Is(unicode.Han, r):
			han = true
		case unicode.Is(unicode.Hangul, r):
			hangul = true
		case unicode.IsSpace(r) || r == '·' || r == '-':
		default:
			other = true
		}
	}
	switch {
	case han && !hangul && !other:
		return "hanja"
	case han && !other:
		return "hanja-mixed"
	default:
		return "loan"
	}
}

type relation struct {
	Type string `json:"type"`
	Key  string `json:"key,omitempty"`
	Word string `json:"word"`
}

type form struct {
	W string `json:"w"`
	P string `json:"p,omitempty"`
}

func encodeJSON(v any) string {
	b, err := packkit.Marshal(v, "")
	if err != nil {
		panic(err) // plain structs of strings
	}
	return strings.TrimSuffix(string(b), "\n")
}

func validID(id string) bool {
	n, err := strconv.Atoi(id)
	return err == nil && n > 0
}

// built is one ko-words line and the export entry it came from.
type built struct {
	line dictLine
	src  *xEntry
}

// entryKey is a line's key. A word or grammar expression is krdict:<id>.
// Phrases, idioms and proverbs are listed in the export under their head
// word's id (가는 날이 장날 under 가다), so they take krdict:<id>/<written>,
// or krdict:<id>/<n> (the n-th such entry of the id) when that would pass
// the importers' 100-character key limit.
func entryKey(id, unit, written string, n int) string {
	if unit == "" || unit == "grammar" {
		return keyPrefix + id
	}
	k := keyPrefix + id + "/" + written
	if utf8.RuneCountInString(k) > maxWordRunes {
		k = keyPrefix + id + "/" + strconv.Itoa(n)
	}
	return k
}

// dictionary makes ko-words' lines from the export's entries.
func dictionary(entries []xEntry, st *wordStats) []built {
	var out []built
	subs := map[string]int{}
	seenKey := map[string]bool{}
	for i := range entries {
		e := &entries[i]
		st.entries++
		var written string
		if len(e.Lemmas) > 0 {
			written = cleanWritten(e.Lemmas[0].Feats.get("writtenForm"))
		}
		if written == "" || !validID(e.ID) || utf8.RuneCountInString(written) > maxEntryWritten {
			st.noWritten++
			continue
		}
		unit, ok := units[e.Feats.get("lexicalUnit")]
		if !ok {
			unit = "other"
		}
		pos := posNames[e.Feats.get("partOfSpeech")]
		if pos == "" {
			if p := e.Feats.get("partOfSpeech"); p != "" && p != "품사 없음" {
				st.unknownPOS[p]++
			}
			pos = unit
			if pos == "" {
				pos = "other"
			}
		}
		if unit != "" && unit != "grammar" {
			subs[e.ID]++
		}
		key := entryKey(e.ID, unit, written, subs[e.ID])
		if seenKey[key] {
			st.duplicateKeys++
			continue
		}
		seenKey[key] = true
		attrs := map[string]string{}
		if unit != "" {
			attrs["unit"] = unit
		}
		st.byUnit[unitName(unit)]++
		st.byPOS[pos]++
		if h := e.Feats.get("homonym_number"); h != "" && h != "0" {
			attrs["homonym"] = h
		}
		if l := levels[e.Feats.get("vocabularyLevel")]; l != "" {
			attrs["level"] = l
			st.byLevel[l]++
		}
		if c := e.Feats.get("semanticCategory"); c != "" {
			attrs["category"] = c
		}
		// krdict spells this attribute subjectCategiory.
		if c := e.Feats.get("subjectCategiory"); c != "" {
			attrs["topic"] = c
		}
		if a := e.Feats.get("annotation"); a != "" {
			attrs["usage"] = a
		}
		if o := e.Feats.get("origin"); o != "" {
			attrs["origin"] = o
			k := originKind(o)
			attrs["originKind"] = k
			st.origins++
			st.originKinds[k]++
		}
		var readings []dictReading
		seen := map[string]bool{}
		var forms []form
		seenForm := map[string]bool{}
		addForm := func(fs feats) {
			w := cleanWritten(fs.get("writtenForm"))
			if w == "" || seenForm[w] || len(forms) >= maxForms {
				return
			}
			seenForm[w] = true
			f := form{W: w}
			if p := cleanPron(fs.get("pronunciation")); p != "" && p != w {
				f.P = p
			}
			forms = append(forms, f)
		}
		for _, wf := range e.WordForms {
			switch wf.Feats.get("type") {
			case "발음":
				for _, p := range wf.Feats.all("pronunciation") {
					if p = cleanPron(p); p != "" && !seen[p] {
						seen[p] = true
						readings = append(readings, dictReading{readingPron, p})
					}
				}
			case "활용":
				addForm(wf.Feats)
				for _, r := range wf.Reps {
					addForm(r.Feats)
				}
			}
		}
		st.readings += len(readings)
		if len(forms) > 0 {
			attrs["forms"] = encodeJSON(forms)
			st.forms += len(forms)
		}
		var rel []relation
		seenRel := map[string]bool{}
		addRel := func(fs feats, wordAtt string) {
			t, ok := relationTypes[fs.get("type")]
			if !ok {
				st.unknownRelation[fs.get("type")]++
				return
			}
			r := relation{Type: t, Word: cleanWritten(fs.get(wordAtt))}
			if id := fs.get("id"); validID(id) {
				r.Key = keyPrefix + id
			}
			if r.Word == "" || len(rel) >= maxRelated {
				return
			}
			k := r.Type + "|" + r.Key + "|" + r.Word
			if !seenRel[k] {
				seenRel[k] = true
				rel = append(rel, r)
			}
		}
		for _, r := range e.Related {
			addRel(r.Feats, "writtenForm")
		}
		for _, s := range e.Senses {
			for _, r := range s.Relations {
				addRel(r.Feats, "lemma")
			}
		}
		if len(rel) > 0 {
			attrs["related"] = encodeJSON(rel)
			st.related += len(rel)
		}
		if len(attrs) == 0 {
			attrs = nil
		}
		st.kept++
		out = append(out, built{dictLine{Written: written, Key: key, Kind: "word", POS: []string{pos}, Readings: readings, Attrs: attrs}, e})
	}
	basicFirst(out)
	return out
}

// levelRank orders krdict's levels: beginner first, a word without a level last.
func levelRank(level string) int {
	switch level {
	case "beginner":
		return 0
	case "intermediate":
		return 1
	case "advanced":
		return 2
	}
	return 3
}

// firstRank orders the entries of one headword: a particle without a
// pronunciation first, then by level (levelRank).
func firstRank(l dictLine) int {
	if len(l.Readings) == 0 && len(l.POS) > 0 && l.POS[0] == "particle" {
		return -1
	}
	return levelRank(l.Attrs["level"])
}

// basicFirst reorders the entries that share a headword so a particle comes
// first and then the most basic level (krdict's own order otherwise), each
// group keeping the places its entries had. A list that names a word by its
// written form and pronunciation (ko-levels, ko-frequency, the Top decks)
// resolves to the first entry so written that has the pronunciation
// (lexicon.Store.BestWordReadingID: the lowest id among words of no
// priority), so 가다 (go, beginner) wins over a rarer homonym; a row with no
// pronunciation (ko-frequency's particles, which krdict gives none) resolves
// to the first entry so written, the particle: the frequency row 가 is the
// subject particle, the level entry 가 [가] the noun.
func basicFirst(out []built) {
	slots := map[string][]int{}
	for i, b := range out {
		slots[b.line.Written] = append(slots[b.line.Written], i)
	}
	for _, idx := range slots {
		if len(idx) < 2 {
			continue
		}
		group := make([]built, len(idx))
		for j, i := range idx {
			group[j] = out[i]
		}
		slices.SortStableFunc(group, func(a, b built) int {
			return firstRank(a.line) - firstRank(b.line)
		})
		for j, i := range idx {
			out[i] = group[j]
		}
	}
}

func unitName(u string) string {
	if u == "" {
		return "word"
	}
	return u
}

// glossLine is one line of a meaning pack's glosses.json (format
// glosses-json): the headword, its first pronunciation, its ko-words key,
// and its senses in one language.
type glossLine struct {
	Word    string     `json:"word"`
	Reading string     `json:"reading,omitempty"`
	Key     string     `json:"key"`
	Senses  [][]string `json:"senses"`
	// loan marks a loanword (its English may be its romanization: 라디오
	// radio), whose senses are never romanizations (pruneSenses).
	loan bool
	// origin is, per sense, the index of the krdict sense it came from (the
	// AI input batches pair a sense with its definitions by it); overrides
	// and pruneSenses keep it in step with Senses.
	origin []int
}

// Limits of a meaning line, as the glosses-json importer's.
const (
	maxSenses     = 32
	maxGlosses    = 20
	maxGlossRunes = 300
	maxWordRunes  = 100
)

// meaningStats counts one meaning pack.
type meaningStats struct {
	words, senses, glosses, none, fromDefinition, longLemma, dropped, cut, longWord int
	// romanized, noEquivalent, repeated and covered are the senses pruneSenses left out.
	romanized, noEquivalent, repeated, covered int
}

// meanings makes a meaning pack's lines: per sense, the equivalent in
// language (krdict's Korean name for it: 영어, 스페인어). The short meaning
// rule: the equivalent's lemma, split into glosses on commas and
// semicolons outside brackets; a sense whose lemma is empty takes the
// first clause of the translated definition instead. A lemma of more than
// six words is kept (krdict often translates a word with no one-word
// equivalent by a phrase) and counted as long in REPORT.md, so the teacher
// review can find candidates for overrides.tsv. The export writes some
// characters as HTML entities inside its XML ("one&apos;s"); they are
// decoded before a lemma or definition is split, so "&apos;" never splits
// a meaning at its semicolon. The translated definitions themselves are not
// shipped: glosses-json has no field for a long definition yet. The build
// then applies overrides.tsv and pruneSenses, and tally counts what is left.
func meanings(lines []built, language string, st *meaningStats) []glossLine {
	var out []glossLine
	for _, b := range lines {
		l, e := b.line, b.src
		var senses [][]string
		var origin []int
		for si, s := range e.Senses {
			var eq feats
			for _, q := range s.Equivalents {
				if q.Feats.get("language") == language {
					eq = q.Feats
					break
				}
			}
			if eq == nil {
				continue
			}
			lemma := html.UnescapeString(eq.get("lemma"))
			if lemma == "" {
				def := html.UnescapeString(eq.get("definition"))
				if def == "" {
					continue
				}
				lemma = firstClause(def)
				st.fromDefinition++
			} else if len(strings.Fields(lemma)) > 6 {
				st.longLemma++
			}
			gs := splitGlosses(lemma, st)
			if len(gs) > 0 {
				senses = append(senses, gs)
				origin = append(origin, si)
			}
		}
		if len(senses) == 0 {
			st.none++
			continue
		}
		if len(senses) > maxSenses {
			st.cut += len(senses) - maxSenses
			senses, origin = senses[:maxSenses], origin[:maxSenses]
		}
		if utf8.RuneCountInString(l.Written) > maxWordRunes {
			st.longWord++
			continue
		}
		g := glossLine{Word: l.Written, Key: l.Key, Senses: senses, loan: l.Attrs["originKind"] == "loan", origin: origin}
		if len(l.Readings) > 0 && utf8.RuneCountInString(l.Readings[0].Value) <= maxWordRunes {
			g.Reading = l.Readings[0].Value
		}
		out = append(out, g)
	}
	return out
}

// tally counts a meaning pack's words, senses and meanings as written.
func tally(lines []glossLine, st *meaningStats) {
	for _, l := range lines {
		st.words++
		st.senses += len(l.Senses)
		for _, s := range l.Senses {
			st.glosses += len(s)
		}
	}
}

// firstClause is a definition up to its first full stop or semicolon.
func firstClause(def string) string {
	if i := strings.IndexAny(def, ";"); i > 0 {
		def = def[:i]
	}
	if i := strings.Index(def, ". "); i > 0 {
		def = def[:i]
	}
	return strings.TrimSuffix(strings.TrimSpace(def), ".")
}

// splitGlosses splits a lemma on "," and ";" outside brackets and double
// quotes ("pil, pil" is one meaning; with an odd number of double quotes,
// as if there were none); glosses trimmed, empty and repeated ones dropped,
// at most 20, none over 300 characters or with a control character.
func splitGlosses(s string, st *meaningStats) []string {
	var out []string
	seen := map[string]bool{}
	depth := 0
	quoted := false
	// An unpaired quote would join the rest of the line: quotes count only
	// when they pair up.
	quotes := strings.Count(s, `"`)%2 == 0
	start := 0
	add := func(g string) {
		g = strings.Join(strings.Fields(g), " ")
		if g == "" || seen[g] {
			return
		}
		if utf8.RuneCountInString(g) > maxGlossRunes || strings.ContainsFunc(g, unicode.IsControl) {
			st.dropped++
			return
		}
		if len(out) >= maxGlosses {
			st.cut++
			return
		}
		seen[g] = true
		out = append(out, g)
	}
	for i, r := range s {
		switch r {
		case '(', '[':
			depth++
		case ')', ']':
			if depth > 0 {
				depth--
			}
		case '"':
			quoted = quotes && !quoted
		case ',', ';':
			if depth == 0 && !quoted {
				add(s[start:i])
				start = i + 1
			}
		}
	}
	add(s[start:])
	return out
}
