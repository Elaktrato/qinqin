package lexicon

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// The sense display rule (contract: docs/contracts/senses/display.json;
// the web's lib/entry/senseDisplay.ts implements the same rule). It orders
// an entry's senses for display without changing what is stored: picture
// mappings and JMdict cross-references count stored senses.

// Unit classes. A short unit sorts with the everyday ones (#503).
const (
	ClassShort     = "short"
	ClassEveryday  = "everyday"
	ClassMinor     = "minor"
	ClassSensitive = "sensitive"
)

// TagReading prefixes a sense tag naming a reading the sense belongs to
// (a CC-CEDICT line's pinyin, a JMdict <stagr>): "reading:hē". A sense
// without one applies to every reading.
const TagReading = "reading:"

// TagAntonym prefixes a sense tag naming an opposite of the sense (a JMdict
// <ant>, a cross-reference like "暑い" or "上・うえ・1"): "ant:暑い" (#276,
// the word map). A client shows it nowhere as a chip.
const TagAntonym = "ant:"

// TagShort marks a short sense (#373): one line of short meanings, most
// important first, from a glosses-json dictionary. It keeps its place in the
// dictionary order (#503) and is the one gloss of a list (DisplayGloss); a
// client shows it nowhere as a chip.
const TagShort = "short"

// Marks. A rude mark (slur, vulg, derog; strongest first) makes a gloss
// sensitive: folded and last (#789). The slang mark is a label only: a
// JMdict sense tagged slang keeps its place, unfolded, and its unit carries
// the mark (owner, 2026-12-21: common slang is a normal meaning); a gloss
// noted "(slang)" in its text is an ordinary gloss.
const (
	MarkSlur       = "slur"
	MarkVulgar     = "vulg"
	MarkDerogatory = "derog"
	MarkSlang      = "sl"
)

// SenseUnit is one display unit of an entry's senses: glosses of the
// stored sense Sense (an index into the senses given) that share a class.
type SenseUnit struct {
	Sense   int
	Class   string
	Mark    string // a sensitive unit's rude mark; "sl" on a slang sense's unit; else ""
	Folded  bool
	Glosses []string
}

// ExplicitList is the explicit-word list of one gloss language: Always marks
// a gloss of any dictionary, Topic (words naming a topic, not a register:
// penis, prostitute) only one of a dictionary that does not label its rude
// senses itself (#799: pénis, prostituta and prepúcio are neutral words in
// the Wiktionary packs).
type ExplicitList struct {
	Always, Topic []string
}

// ExplicitWords are the whole words (any case) that mark a gloss vulgar
// where the dictionary left it unmarked (黄色 "vulgar; lewd; pornographic"),
// by the language of the gloss (a sense's GlossLanguage, "" reading as en):
// a gloss in any other language has none, and an English list never reads a
// German gloss (#799: German "dick" is "thick").
var ExplicitWords = map[string]ExplicitList{
	"en": {
		Always: []string{"fuck", "fucking", "fucked", "fucker", "cunt", "dick", "whore", "whores", "slut", "sluts"},
		Topic: []string{"penis", "vagina", "testicles", "prostitute", "prostitutes", "prostitution",
			"porn", "porno", "pornographic", "pornography", "lewd", "masturbate", "masturbation"},
	},
	"de": {
		Always: []string{"ficken", "fickt", "fickte", "gefickt", "Fotze", "Fotzen", "Möse", "Wichser", "Nutte", "Nutten",
			"Schlampe", "Schlampen", "Hurensohn", "Schwuchtel"},
		Topic: []string{"Prostituierte", "Prostituierter", "Hure", "Huren", "Porno", "Pornos",
			"pornografisch", "pornographisch", "Pornografie", "Pornographie"},
	},
}

// TagLabelled marks a sense of a dictionary that labels its rude senses
// itself (a pack whose manifest says rudeLabels: the Wiktionary meaning
// packs): only the Always explicit words read its glosses (#799). A client
// shows it nowhere as a chip.
const TagLabelled = "labelled"

// VulgarCharacters mark a gloss vulgar wherever they appear: CC-CEDICT
// points at them from lines it leaves unmarked (草 cào "variant of 肏").
var VulgarCharacters = []string{"肏", "屄", "屌"}

// MinorPrefixes start (ignoring case) the first gloss of a CC-CEDICT line
// that is not an everyday meaning: a surname, abbreviation, variant,
// cross-reference or archaic line (书 "abbr. for 書經", 水 "surname Shui").
var MinorPrefixes = []string{
	"surname ", "japanese surname", "abbr. for", "abbr. of", "short for", "short name for",
	"variant of", "old variant of", "(old) variant of", "archaic variant of", "(archaic) variant of",
	"(old) contracted variant of", "euphemistic variant of", "erhua variant of",
	"see ", "also written", "used in", "(archaic)", "(old)", "(classical)", "old name for",
}

// MinorTags are the JMdict sense tags of a minor sense (abbr is not one:
// 電話's "telephone (device)").
var MinorTags = []string{"arch", "obs", "rare", "dated", "surname"}

// MinorGloss reports whether g starts with one of MinorPrefixes, ignoring
// case.
func MinorGloss(g string) bool {
	for _, p := range MinorPrefixes {
		if len(g) >= len(p) && strings.EqualFold(g[:len(p)], p) {
			return true
		}
	}
	return false
}

// MinorSense reports whether s is a minor sense of the sense display rule
// (a minor tag, or a first gloss with a minor prefix).
func MinorSense(s Sense) bool { return minorSense(s) }

// minorSense reports whether s is a minor sense: a minor tag, or a first
// gloss with a minor prefix.
func minorSense(s Sense) bool {
	for _, t := range s.Tags {
		if slices.Contains(MinorTags, t) {
			return true
		}
	}
	return len(s.Glosses) > 0 && MinorGloss(s.Glosses[0])
}

// readingKey is the form a pinned reading and a sense's reading tag
// compare in: lower case, without white space and apostrophes.
func readingKey(r string) string {
	return strings.Map(func(c rune) rune {
		if unicode.IsSpace(c) || c == '\'' || c == '’' {
			return -1
		}
		return unicode.ToLower(c)
	}, r)
}

// ofReading reports whether s belongs to the reading whose key is key: it
// has no reading tag, or one of its reading tags has that key.
func ofReading(s Sense, key string) bool {
	tagged := false
	for _, t := range s.Tags {
		if r, ok := strings.CutPrefix(t, TagReading); ok {
			tagged = true
			if readingKey(r) == key {
				return true
			}
		}
	}
	return !tagged
}

// SenseReadings returns the readings s is tagged with (TagReading), nil
// for a sense of every reading.
func SenseReadings(s Sense) []string {
	var out []string
	for _, t := range s.Tags {
		if r, ok := strings.CutPrefix(t, TagReading); ok {
			out = append(out, r)
		}
	}
	return out
}

// explicitWord matches the explicit words of a gloss language: always, and
// with the topic words.
var explicitWord = func() map[string][2]*regexp.Regexp {
	re := func(words []string) *regexp.Regexp {
		return regexp.MustCompile(`(?i)\b(?:` + strings.Join(words, "|") + `)\b`)
	}
	out := map[string][2]*regexp.Regexp{}
	for lang, l := range ExplicitWords {
		out[lang] = [2]*regexp.Regexp{re(l.Always), re(slices.Concat(l.Always, l.Topic))}
	}
	return out
}()

// explicit reports whether gloss g of a sense with tags, in gloss language
// lang ("" for en), has an explicit word of its list.
func explicit(g, lang string, tags []string) bool {
	if lang == "" {
		lang = "en"
	}
	res, ok := explicitWord[lang]
	if !ok {
		return false
	}
	if slices.Contains(tags, TagLabelled) {
		return res[0].MatchString(g)
	}
	return res[1].MatchString(g)
}

// tagMarks are the JMdict sense tags that mark every gloss of a sense
// rude; slangTags those that label a sense slang (MarkSlang, in place);
// euphTags those that keep the explicit words off (a euphemism).
var (
	tagMarks  = map[string]string{"vulg": MarkVulgar, "derog": MarkDerogatory}
	slangTags = []string{"sl", "net-sl", "m-sl"}
	euphTags  = []string{"euph"}
)

// RudeMark reports whether m is a rude mark (slur, vulg, derog): a
// sensitive unit's.
func RudeMark(m string) bool { return markRank(m) > 0 }

// markRank orders rude marks, the strongest highest; "" is no mark.
func markRank(m string) int {
	switch m {
	case MarkSlur:
		return 3
	case MarkVulgar:
		return 2
	case MarkDerogatory:
		return 1
	}
	return 0
}

func stronger(a, b string) string {
	if markRank(b) > markRank(a) {
		return b
	}
	return a
}

// glossMark is the rude mark of gloss g of a sense with tags, "" for none:
// the strongest of its tags' marks and its labels' (noteLabels); only when
// neither gives one and nothing calls it a euphemism, vulg for an explicit
// word or a vulgar character (#789: a label decides over the explicit words,
// so "(Brazil, derogatory) prostitute" is derogatory).
func glossMark(g string, s Sense) string {
	tags := s.Tags
	m := ""
	for _, t := range tags {
		m = stronger(m, tagMarks[t])
	}
	labelled, euph := noteLabels(g)
	m = stronger(m, labelled.mark)
	if m != "" || labelled.named || euph || slices.ContainsFunc(tags, func(t string) bool { return slices.Contains(euphTags, t) }) {
		return m
	}
	if explicit(g, s.GlossLanguage, tags) || slices.ContainsFunc(VulgarCharacters, func(c string) bool { return strings.Contains(g, c) }) {
		return MarkVulgar
	}
	return ""
}

// GlossRudeMark is the rude mark of gloss g of sense s under the sense
// display rule (its sense's tags, its notes, its explicit words and
// characters), "" for a gloss that is not rude. Search ranks a meaning
// found only in rude glosses below the others (#789).
func GlossRudeMark(s Sense, g string) string { return glossMark(g, s) }

// DisplaySenses returns the display units of senses (stored order, or the
// person's dictionary order a caller put them in). With a pinned reading,
// only the senses of that reading count (and those of every reading); a pin
// no sense with glosses has is ignored. Each sense's unmarked glosses are an
// everyday unit (a short one for a sense tagged TagShort, #373; a minor one
// for a minor sense), then its marked glosses a sensitive unit with their
// strongest mark. Units go dictionary by dictionary, in the order each
// dictionary's first sense comes (#503): its everyday and short units in sense
// order, then its minor units; every sensitive unit after all of them, in the
// same dictionary order. Sensitive units are folded unless they are all
// there is; nothing else folds (a short unit no longer outranks the order).
// Never nil.
func DisplaySenses(senses []Sense, pinned string) []SenseUnit {
	keep := func(Sense) bool { return true }
	if key := readingKey(pinned); key != "" && slices.ContainsFunc(senses, func(s Sense) bool {
		return len(s.Glosses) > 0 && ofReading(s, key)
	}) {
		keep = func(s Sense) bool { return ofReading(s, key) }
	}
	// One bucket per dictionary, in the order of its first sense.
	type bucket struct{ plain, minor, sensitive []SenseUnit }
	var order []int64
	buckets := map[int64]*bucket{}
	for i, s := range senses {
		if !keep(s) {
			continue
		}
		b := buckets[s.DictionaryID]
		if b == nil {
			b = &bucket{}
			buckets[s.DictionaryID] = b
			order = append(order, s.DictionaryID)
		}
		class := ClassEveryday
		switch {
		case slices.Contains(s.Tags, TagShort):
			class = ClassShort
		case minorSense(s):
			class = ClassMinor
		}
		plain := SenseUnit{Sense: i, Class: class}
		if slices.ContainsFunc(s.Tags, func(t string) bool { return slices.Contains(slangTags, t) }) {
			plain.Mark = MarkSlang
		}
		marked := SenseUnit{Sense: i, Class: ClassSensitive}
		for _, g := range s.Glosses {
			if m := glossMark(g, s); m != "" {
				marked.Mark = stronger(marked.Mark, m)
				marked.Glosses = append(marked.Glosses, g)
			} else {
				plain.Glosses = append(plain.Glosses, g)
			}
		}
		switch {
		case len(plain.Glosses) == 0:
		case class == ClassMinor:
			b.minor = append(b.minor, plain)
		default:
			b.plain = append(b.plain, plain)
		}
		if len(marked.Glosses) > 0 {
			b.sensitive = append(b.sensitive, marked)
		}
	}
	out, sensitive := []SenseUnit{}, []SenseUnit{}
	for _, id := range order {
		b := buckets[id]
		out = append(append(out, b.plain...), b.minor...)
		sensitive = append(sensitive, b.sensitive...)
	}
	if len(out) > 0 {
		for i := range sensitive {
			sensitive[i].Folded = true
		}
	}
	return append(out, sensitive...)
}

// PreferGlossLanguage returns senses with the senses of dictionaries glossed
// in preferred first, then those glossed in English, then the rest (a
// sense's GlossLanguage, "" read as en; primary subtags compared, so
// "zh-Hans" matches "zh"), each part in its given order. A server list that
// shows one gloss (DisplayGloss) or one per dictionary reads its senses so:
// a list has no person's dictionary order, and the lowest dictionary id
// would give an English reader the Spanish JMdict installed first. The
// slice given is not changed.
func PreferGlossLanguage(senses []Sense, preferred string) []Sense {
	want := primaryLanguage(preferred)
	out := slices.Clone(senses)
	slices.SortStableFunc(out, func(a, b Sense) int { return senseGlossTier(a, want) - senseGlossTier(b, want) })
	return out
}

// senseGlossTier is s's tier for the preferred primary subtag want: 0 glossed in
// want, 1 in English ("" read as en), 2 the rest.
func senseGlossTier(s Sense, want string) int {
	l := cmp.Or(primaryLanguage(s.GlossLanguage), "en")
	switch {
	case l == want:
		return 0
	case l == "en":
		return 1
	}
	return 2
}

// GlossTiers splits senses into those glossed in preferred, those glossed
// in English and the rest (as PreferGlossLanguage), each in its given
// order; an empty tier is left out.
func GlossTiers(senses []Sense, preferred string) [][]Sense {
	want := primaryLanguage(preferred)
	var tiers [3][]Sense
	for _, s := range senses {
		t := senseGlossTier(s, want)
		tiers[t] = append(tiers[t], s)
	}
	out := make([][]Sense, 0, len(tiers))
	for _, t := range tiers {
		if len(t) > 0 {
			out = append(out, t)
		}
	}
	return out
}

// PreferredDisplayGloss is the one gloss a server list shows for senses in
// the gloss language preferred (pinned as in DisplaySenses): UnmarkedGloss
// within the first tier of GlossTiers that has an unmarked unit; only when
// no tier has one, DisplayGloss over PreferGlossLanguage (a marked gloss).
// DisplayGloss over PreferGlossLanguage alone would not do: it picks a
// short unit across every sense first, so an English short sense
// (ja-glosses-openjlpt) would beat a Spanish reader's everyday Spanish
// sense; and DisplayGloss within a tier would not either: a tier of only
// vulgar or derogatory glosses would beat a clean English gloss. The reading
// pin narrows every tier alike, before the split.
func PreferredDisplayGloss(senses []Sense, preferred, pinned string) string {
	if key := readingKey(pinned); key != "" && slices.ContainsFunc(senses, func(s Sense) bool {
		return len(s.Glosses) > 0 && ofReading(s, key)
	}) {
		senses = slices.DeleteFunc(slices.Clone(senses), func(s Sense) bool { return !ofReading(s, key) })
	}
	for _, tier := range GlossTiers(senses, preferred) {
		if g := UnmarkedGloss(tier, ""); g != "" {
			return g
		}
	}
	return DisplayGloss(PreferGlossLanguage(senses, preferred), "")
}

// primaryLanguage is the primary subtag of a language code, lower case
// ("zh-Hans" -> "zh").
func primaryLanguage(code string) string {
	code = strings.ToLower(strings.TrimSpace(code))
	if i := strings.IndexAny(code, "-_"); i >= 0 {
		code = code[:i]
	}
	return code
}

// DisplayGloss is the one gloss a list shows for senses (pinned as in
// DisplaySenses): the first gloss of the first short unit (#373: a list
// wants the one-line meaning, and a server list has no person's order),
// else of the first everyday unit, else of the first minor unit, else of the
// first unit; "" without one.
func DisplayGloss(senses []Sense, pinned string) string {
	units := DisplaySenses(senses, pinned)
	if g := unmarkedGlossOf(units); g != "" {
		return g
	}
	if len(units) > 0 {
		return units[0].Glosses[0]
	}
	return ""
}

// UnmarkedGloss is DisplayGloss without its last resort: the first gloss
// of the first short, else everyday, else minor unit of senses (pinned as
// in DisplaySenses); "" when every unit is sensitive (marked) or there is
// none.
func UnmarkedGloss(senses []Sense, pinned string) string {
	return unmarkedGlossOf(DisplaySenses(senses, pinned))
}

// unmarkedGlossOf is UnmarkedGloss over display units.
func unmarkedGlossOf(units []SenseUnit) string {
	for _, class := range []string{ClassShort, ClassEveryday, ClassMinor} {
		for _, u := range units {
			if u.Class == class {
				return u.Glosses[0]
			}
		}
	}
	return ""
}
