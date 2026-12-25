package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Rules is rules.json, the one tunable file of the filter: everything a
// reviewer may want to change after looking at a sample lives here.
type Rules struct {
	Notes []string `json:"notes,omitempty"`
	// TranslationLanguage is the Tatoeba code of the translations kept.
	TranslationLanguage string `json:"translationLanguage"`
	MaxTranslationRunes int    `json:"maxTranslationRunes"`
	// DropOrphans drops sentences (and translations) without an owner.
	DropOrphans bool `json:"dropOrphans"`
	// DropNegativeReviews drops a sentence any user reviewed with -1.
	DropNegativeReviews bool `json:"dropNegativeReviews"`
	// NativeOnly keeps only sentences whose owner declares NativeSkill in
	// the sentence's language; otherwise native owners rank first.
	NativeOnly  bool   `json:"nativeOnly"`
	NativeSkill string `json:"nativeSkill"`
	// DropTags are reliability tags, DenyTags unsuitable topics; matched
	// case-insensitively against the whole tag.
	DropTags []string `json:"dropTags"`
	DenyTags []string `json:"denyTags"`
	// MaxPerWord caps the sentences of one word group.
	MaxPerWord int `json:"maxPerWord"`
	// SampleSize is the number of lines of the review sample.
	SampleSize int                  `json:"sampleSize"`
	Languages  map[string]LangRules `json:"languages"`
	// Russian are the rules of the Russian packs (#720), built by the
	// russian command from per-language files the russian-packs workflow
	// downloads; the shared fields above (tags, reviews, orphans, the cap)
	// apply to them too.
	Russian *FiledRules `json:"russian,omitempty"`
	// Portuguese are the rules of the European Portuguese packs (#744),
	// built by the portuguese command the same way, with a variety filter.
	Portuguese *FiledRules `json:"portuguese,omitempty"`
	// Spanish are the rules of the Spanish packs (#207), built by the
	// spanish command the same way, with a variety filter that drops the
	// Latin American sentences (the Spanish of Spain taught).
	Spanish *FiledRules `json:"spanish,omitempty"`
	// Malay are the rules of the Malay pack (#210), built by the malay
	// command the same way, from Tatoeba's Standard Malay (zsm) only.
	Malay *FiledRules `json:"malay,omitempty"`
	// English are the rules of the English packs (English plan), built by
	// the english command as the Lithuanian ones, with German and Croatian
	// translations.
	English *FiledRules `json:"english,omitempty"`
	// Lithuanian are the rules of the Lithuanian packs (#206), built by the
	// lithuanian command as the Russian ones.
	Lithuanian *FiledRules `json:"lithuanian,omitempty"`
	// Korean are the rules of the Korean packs (#209), built by the korean
	// command the same way, its words led by the ko-lemma rules.
	Korean *FiledRules `json:"korean,omitempty"`
	// Italian are the rules of the Italian packs, built by the italian
	// command as the Lithuanian ones, with elided words kept whole (dell',
	// l'). Another Romance language of server/tools/romancepacks adds its
	// own section and command the same way (italian.go: romanceLicence and the other shared texts).
	Italian *FiledRules `json:"italian,omitempty"`
	// French are the rules of the French packs, built by the french command
	// (french.go) the same way as the Italian ones.
	French *FiledRules `json:"french,omitempty"`

	sum string // SHA-256 of the file, recorded in ATTRIBUTION.md
}

// LangRules are the rules of one pack.
type LangRules struct {
	Notes   []string `json:"notes,omitempty"`
	Tatoeba string   `json:"tatoeba"` // Tatoeba's ISO 639-3 code
	PackID  string   `json:"packId"`
	Name    string   `json:"name"`
	// Dictionary is the pack the sentences are segmented and linked with,
	// relative to the repository root.
	Dictionary  string `json:"dictionary"`
	ReadingType string `json:"readingType"` // pinyin | kana
	MinRunes    int    `json:"minRunes"`
	MaxRunes    int    `json:"maxRunes"`
	// MinCoverage is the share of the sentence's Han and kana code points
	// that must lie inside dictionary matches.
	MinCoverage float64 `json:"minCoverage"`
	// DenyWords drops a sentence containing any of them.
	DenyWords []string `json:"denyWords"`
	// SkipWords are matched (they count for coverage) but get no group.
	SkipWords []string `json:"skipWords"`
	// PreferCommonReadings: when some candidate reading carries a JMdict
	// priority mark, the unmarked ones (rare variants) do not count.
	PreferCommonReadings bool `json:"preferCommonReadings"`
	// DefaultReadings settles a word with several readings: written form
	// (or dictionary form) → the reading to use, when it is one of them.
	DefaultReadings map[string]string `json:"defaultReadings"`
}

// FiledRules are the rules of the filed packs of one language (Russian
// #720, European Portuguese #744): one Tatoeba language (rus, por),
// lemmatised through the language's form index and filed under its words
// pack entries, one pack per translation language (the one-pair rule).
type FiledRules struct {
	Notes    []string `json:"notes,omitempty"`
	Tatoeba  string   `json:"tatoeba"`
	MinRunes int      `json:"minRunes"`
	// MaxRunes bounds a sentence (and maxTranslationRunes its
	// translation); at most 200 (plans R6, P6).
	MaxRunes int `json:"maxRunes"`
	// MinCoverage is the share of a sentence's words the form index must
	// know (a name counts as known).
	MinCoverage float64 `json:"minCoverage"`
	// NameShare: a word written with a capital in at least this share of
	// its occurrences inside a sentence (not first) is a name, never filed
	// under the common word it spells (Том is Tom, not том "volume").
	NameShare float64 `json:"nameShare"`
	// NameMinCount is the fewest occurrences inside sentences before
	// NameShare decides.
	NameMinCount int      `json:"nameMinCount"`
	DenyWords    []string `json:"denyWords"`
	// DropTags are added to the shared dropTags for this language's packs
	// only (Portuguese: the check tags of the real export, rules round 3;
	// the Russian packs keep the shared list).
	DropTags []string `json:"dropTags,omitempty"`
	// SkipWords are lemmas (as written) that get no group.
	SkipWords []string `json:"skipWords"`
	// PreferLemmas breaks a tie the other way: a word written so (lower
	// case, no stress) that is a form of several lemmas goes to the named
	// one, not to the lemma spelled like it (том: the case of тот, not том
	// "volume"; настоящее: the adjective настоящий, not the noun "the
	// present"; #842). A word with one reading is filed as before.
	PreferLemmas map[string]string `json:"preferLemmas,omitempty"`
	// StandardFirst: a form of several words is never filed under a regional
	// word or another spelling of a word (attr variety or spelling) when a
	// standard word has it too (French: a is avoir's, not the regional
	// pronoun a; connais is connaître's, not connaitre's).
	StandardFirst bool `json:"standardFirst,omitempty"`
	// RareLemmas maps a rare lemma to the common one whose forms it shares:
	// a form of both is the common one's (French saurer → savoir: saura,
	// saurais; verrer → voir).
	RareLemmas map[string]string `json:"rareLemmas,omitempty"`
	// VerbHeadwordFirst: a form that is a verb's own headword (an infinitive:
	// dire, voir) is the verb's, not a noun or adverb written alike, unless
	// preferReadings names another part of speech for it.
	VerbHeadwordFirst bool `json:"verbHeadwordFirst,omitempty"`
	// CommonShare: a word that starts a sentence and is written with a
	// capital in at most this share of its sightings inside sentences (seen
	// nameMinCount times) is the common word, not a name written alike
	// (French Cette, the determiner, not the town); 0 leaves such a word to
	// the name rows.
	CommonShare float64 `json:"commonShare,omitempty"`
	// PreferReadings: a word written so (lower case) that still has several
	// readings is filed under the one of the part of speech named, when it
	// has one (Spanish más: the adverb, not the conjunction of mathematics;
	// son, when the word before it tells nothing: ser, not the noun; from
	// the teacher review of the sentences, REVIEW-es.md). It also decides
	// a word the context rule leaves open.
	PreferReadings map[string]string `json:"preferReadings,omitempty"`
	// PreferPOS breaks a tie that is left after the lemma spelled like the
	// word wins: the reading whose part of speech comes first here, when it
	// is the only one of that part of speech (Spanish de: the preposition,
	// not the letter's name; es: ser, not the letter e). Empty: no tie is
	// broken so (Russian, Portuguese).
	PreferPOS []string `json:"preferPos,omitempty"`
	// FirstHomograph: a lemma with several entries of its part of speech
	// (gato|noun, gato|noun|2) is filed under the first, the one whose key
	// has no number (Spanish: the etymologies after the first are rarer
	// words). False: such a word is not filed.
	FirstHomograph bool `json:"firstHomograph,omitempty"`
	// ReviewWords is how many of the most frequent words the teacher
	// review sample covers (review-<lang>.tsv).
	ReviewWords int         `json:"reviewWords"`
	Packs       []FiledPack `json:"packs"`
	// Context (Portuguese, #744) tells a verb form from another word spelled
	// the same by the word before it (context.go); nil (Russian): a lemma
	// spelled like the word wins, as for the other ties.
	Context *ContextRules `json:"context,omitempty"`
	// HeldWords are lemmas whose sentences are held out of the packs until
	// the teacher review has read them all (words with a Brazilian meaning:
	// fato, propina); the review sample always lists them.
	HeldWords []string `json:"heldWords,omitempty"`
	// Variety is the European Portuguese variety filter (#744); the
	// portuguese section must have it, the russian one has none.
	Variety *VarietyRules `json:"variety,omitempty"`
}

// FiledPack is one filed pack: its translations' Tatoeba code and its
// glossLanguage ("" for English, the default).
type FiledPack struct {
	PackID        string `json:"packId"`
	Name          string `json:"name"`
	Translation   string `json:"translation"`
	GlossLanguage string `json:"glossLanguage,omitempty"`
}

// gloss is the pack's meaning language as the skip list and the review
// name it: its glossLanguage, else en.
func (p FiledPack) gloss() string {
	if p.GlossLanguage == "" {
		return "en"
	}
	return p.GlossLanguage
}

// maxFiledRunes is the plans' bound on a filed sentence (R6, P6).
const maxFiledRunes = 200

func (r *FiledRules) check(name string) error {
	switch {
	case r.Tatoeba == "":
		return fmt.Errorf("%s: tatoeba is required", name)
	case r.MinRunes < 1 || r.MaxRunes < r.MinRunes || r.MaxRunes > maxFiledRunes:
		return fmt.Errorf("%s: need 1 <= minRunes <= maxRunes <= %d", name, maxFiledRunes)
	case r.MinCoverage < 0 || r.MinCoverage > 1:
		return fmt.Errorf("%s: minCoverage must be between 0 and 1", name)
	case r.NameShare <= 0 || r.NameShare > 1 || r.NameMinCount < 1:
		return fmt.Errorf("%s: need 0 < nameShare <= 1 and nameMinCount >= 1", name)
	case r.ReviewWords < 1:
		return fmt.Errorf("%s: reviewWords must be at least 1", name)
	case len(r.Packs) == 0:
		return fmt.Errorf("%s: no packs", name)
	}
	if r.CommonShare < 0 || r.CommonShare >= r.NameShare {
		return fmt.Errorf("%s: commonShare must be at least 0 and below nameShare", name)
	}
	for rare, common := range r.RareLemmas {
		if rare == "" || common == "" || rare == common {
			return fmt.Errorf("%s: rareLemmas %q: %q: need two different lemmas", name, rare, common)
		}
	}
	for w, lemma := range r.PreferLemmas {
		if w == "" || lemma == "" || w != strings.ToLower(w) || w == lemma {
			return fmt.Errorf("%s: preferLemmas %q: %q: need a lower-case written form and another lemma", name, w, lemma)
		}
	}
	for w, pos := range r.PreferReadings {
		if w == "" || pos == "" || w != strings.ToLower(w) {
			return fmt.Errorf("%s: preferReadings %q: %q: need a lower-case written form and a part of speech", name, w, pos)
		}
	}
	ids, glosses := map[string]bool{}, map[string]bool{}
	for i, p := range r.Packs {
		switch {
		case p.PackID == "" || p.Name == "" || p.Translation == "":
			return fmt.Errorf("%s: pack %d: packId, name and translation are required", name, i)
		case ids[p.PackID] || glosses[p.gloss()]:
			return fmt.Errorf("%s: pack %s: one pack per id and per translation language", name, p.PackID)
		case p.GlossLanguage == "en":
			return fmt.Errorf("%s: pack %s: English is the default; leave glossLanguage out", name, p.PackID)
		case p.GlossLanguage != "" && !glossCode.MatchString(p.GlossLanguage):
			return fmt.Errorf("%s: pack %s: glossLanguage %q is not a code like de", name, p.PackID, p.GlossLanguage)
		}
		ids[p.PackID], glosses[p.gloss()] = true, true
	}
	return nil
}

// VarietyRules drop the Portuguese sentences that show Brazilian Portuguese
// or a spelling from before 1990 (plan P6, ruling 8.11; variety.go). The
// values were decided by the teacher review of the rules (REVIEW-pt.md).
type VarietyRules struct {
	Notes []string `json:"notes,omitempty"`
	// KeepTags: a sentence with one of these tags is European Portuguese
	// and kept whatever the markers say, except a spelling from before
	// 1990; BrazilTags: a sentence with one is dropped. A sentence with
	// both kinds goes through the markers. Tags are compared without case,
	// accents and brackets, with hyphen, underscore and space equal.
	KeepTags   []string `json:"keepTags"`
	BrazilTags []string `json:"brazilTags"`
	// Proclisis are the object pronouns that, first in a sentence and
	// before a verb form, are Brazilian (Me diga; European Diga-me).
	Proclisis []string `json:"proclisis"`
	// SubjectProclisis: a subject pronoun, one of Objects and a verb form
	// at the start of a sentence (Eu te amo; European Eu amo-te). Nos
	// counts too when the word after it is a verb form only and ends in
	// -mos or in no -s (Nós nos vemos, Ele nos ajudou; not Eu nos sábados).
	SubjectProclisis SubjectProclisis `json:"subjectProclisis"`
	Progressive      ProgressiveRules `json:"progressive"`
	// Phrases are Brazilian phrases the teachers listed: RE2 expressions,
	// matched case-insensitively against each sentence of the text as
	// whole words (no \b: the build adds Unicode word bounds), ^ being the
	// start of a sentence; each with the reason.
	Phrases []VarietyPhrase `json:"phrases"`
	// BrazilianWords are markers whatever the dictionary says (a form
	// counts when every lemma it leads to is one); NeverMarkers are never
	// markers, by the dictionary rule or a one-word phrase match (sector,
	// estômago; "trem de aterragem" protects the trem in it).
	BrazilianWords []string `json:"brazilianWords"`
	NeverMarkers   []string `json:"neverMarkers"`
	// Pre1990Words are spellings from before 1990 whatever the dictionary
	// says (the silent consonants Portugal dropped in 1990 and Brazil kept:
	// recepção, aspecto; rules round 4), as BrazilianWords are Brazilian. A
	// form counts when every lemma it leads to is one, or Brazilian.
	Pre1990Words []string `json:"pre1990Words,omitempty"`
	// NounSubjectProclisis is the pronoun before the verb after a noun
	// subject at the start of a sentence (As coisas se acalmaram; rules
	// round 4); nil: none.
	NounSubjectProclisis *NounSubjectProclisis `json:"nounSubjectProclisis,omitempty"`
	// RankLower are phrases that make a sentence less European without
	// dropping it (você, em um, tão … quanto; rules round 4): under each
	// word, a sentence with fewer of them comes first. As Phrases, without
	// Masked.
	RankLower []VarietyPhrase `json:"rankLower,omitempty"`
}

// NounSubjectProclisis: an article first in a sentence, a noun phrase of
// at most MaxWords words (nouns, adjectives, names and Links, none of them
// an Attractor), Pronoun and a verb form all of whose readings are in one
// of Tenses and none a subjunctive (As coisas se acalmaram; European As
// coisas acalmaram-se). Pronoun before one of NotBefore is no marker (se
// calhar); a subjunctive is left out because se may mean "if" (A casa se
// fosse minha).
type NounSubjectProclisis struct {
	Articles   []string `json:"articles"`
	Pronoun    string   `json:"pronoun"`
	MaxWords   int      `json:"maxWords"`
	Links      []string `json:"links"`
	Attractors []string `json:"attractors"`
	Tenses     []string `json:"tenses"`
	NotBefore  []string `json:"notBefore"`
}

// SubjectProclisis is the subject + pronoun + verb marker.
type SubjectProclisis struct {
	Subjects []string `json:"subjects"`
	Objects  []string `json:"objects"`
	Nos      bool     `json:"nos"`
}

// ProgressiveRules find a progressive with a gerund (estou falando,
// continua chovendo; European estou a falar).
type ProgressiveRules struct {
	// Window: the gerund at most this many words after the verb form.
	Window int               `json:"window"`
	Verbs  []ProgressiveVerb `json:"verbs"`
	// ExtraForms are spoken forms of a verb the form index lacks (tá, tava).
	ExtraForms map[string][]string `json:"extraForms"`
	// NotForms are words that are no form of the verbs here (estados, tão);
	// AfterOnly are forms that count only directly after a form of one of
	// the lemmas named (estado after ter or haver).
	NotForms  []string            `json:"notForms"`
	AfterOnly map[string][]string `json:"afterOnly"`
	// Exempt: a verb (any form) with this gerund is European (ficar
	// sabendo), written "lemma gerund".
	Exempt []string `json:"exempt"`
	// StopWords and the forms of StopLemmas (ir, vir) end the search; a
	// gerund written with a capital or right after one of GerundNotAfter
	// (articles, possessives, prepositions) is none (Orlando, o formando).
	StopWords      []string `json:"stopWords"`
	StopLemmas     []string `json:"stopLemmas"`
	GerundNotAfter []string `json:"gerundNotAfter"`
}

// ProgressiveVerb is one verb of the progressive: with Next, the gerund must
// be the very next word.
type ProgressiveVerb struct {
	Lemma string `json:"lemma"`
	Next  bool   `json:"next"`
}

// VarietyPhrase is one phrase of the teachers' list.
type VarietyPhrase struct {
	Pattern string `json:"pattern"`
	Why     string `json:"why"`
	// Masked: matched against the text with its one-word neverMarkers
	// hidden (the ê/ô phrase, which estômago must not match); the other
	// phrases see the text as written (suco de abacaxi).
	Masked bool `json:"masked,omitempty"`
}

// ContextRules tell a verb form from another word spelled the same (como:
// comer and the adverb; gosto: gostar and the noun) by the word before it
// (context.go; the values from the teacher review of the rules).
type ContextRules struct {
	Notes []string `json:"notes,omitempty"`
	// NounAfter: after one of these the word is the noun (or adjective),
	// which must agree with the gender and number given: "ms", "fp", "s"
	// (singular, any gender), "p", "" (no agreement).
	NounAfter map[string]string `json:"nounAfter"`
	// VerbAfter: after one of these it is the verb, whose form must have the
	// person and number given ("1s" … "3p"; "" any).
	VerbAfter map[string]string `json:"verbAfter"`
	// Subjects are the subject pronouns (já counts only after one).
	Subjects []string `json:"subjects"`
	// NeverFiled are never told by the word before them (como, para, era):
	// not filed when their spelling is also another word's.
	NeverFiled []string `json:"neverFiled"`
	// InfinitiveNotAfter: an infinitive is never the noun after these (a
	// jantar, para jantar); nor after one of ArticlesBeforeInfinitive with
	// one of Prepositions before it (sem o saber, para o jantar).
	InfinitiveNotAfter       []string `json:"infinitiveNotAfter"`
	ArticlesBeforeInfinitive []string `json:"articlesBeforeInfinitive"`
	Prepositions             []string `json:"prepositions"`
	// NotAfter: a signal (the key) does not count right after one of these
	// words (o, a, os, as, nos after não or a subject: a pronoun; um after
	// cada; ele, ela … after a preposition).
	NotAfter map[string][]string `json:"notAfter"`
	// OnlyAfterSubject: signals (já) that count only first in a sentence or
	// right after a subject.
	OnlyAfterSubject []string `json:"onlyAfterSubject"`
	// VerbFrames: a word first in a sentence and followed by one of the
	// phrases is the verb (Gosto de, Gosto muito de).
	VerbFrames []VerbFrame `json:"verbFrames"`
	// ArticleOrPronoun (Spanish: lo, la, los, las) are told by the word
	// after them: the object pronoun before a word that can only be a verb
	// (la veo), the article before a word that cannot be one (la casa); not
	// filed when the next word can be both (la casa: casar), unless
	// preferReadings names one.
	ArticleOrPronoun []string `json:"articleOrPronoun,omitempty"`
}

// VerbFrame is a word that is the verb at the start of a sentence before
// one of Next.
type VerbFrame struct {
	Word string   `json:"word"`
	Next []string `json:"next"`
}

// checkPortuguese checks the portuguese section: the filed packs' checks,
// a variety filter whose phrases compile, and the context rules.
func (r *FiledRules) checkPortuguese() error {
	if err := r.check("portuguese"); err != nil {
		return err
	}
	v := r.Variety
	switch {
	case v == nil:
		return fmt.Errorf("portuguese: the variety filter is required (plan P6)")
	case len(v.Progressive.Verbs) == 0 || v.Progressive.Window < 1:
		return fmt.Errorf("portuguese: variety: progressive needs verbs and a window of at least 1")
	case r.Context == nil:
		return fmt.Errorf("portuguese: the context rules are required (a verb form spelled like another word)")
	}
	for i, ph := range v.Phrases {
		switch {
		case strings.TrimSpace(ph.Why) == "":
			return fmt.Errorf("portuguese: variety: phrase %d (%s) has no reason", i, ph.Pattern)
		case strings.Contains(ph.Pattern, `\b`):
			return fmt.Errorf("portuguese: variety: phrase %d (%s): no \\b (ASCII only in RE2); the build bounds every phrase by letters", i, ph.Pattern)
		}
		if _, err := compilePhrase(ph.Pattern); err != nil {
			return fmt.Errorf("portuguese: variety: phrase %d: %w", i, err)
		}
	}
	for i, ph := range v.RankLower {
		switch {
		case strings.TrimSpace(ph.Why) == "" || ph.Masked:
			return fmt.Errorf("portuguese: variety: rankLower %d (%s) needs a reason and no masked", i, ph.Pattern)
		case strings.Contains(ph.Pattern, `\b`):
			return fmt.Errorf("portuguese: variety: rankLower %d (%s): no \\b; the build bounds every phrase by letters", i, ph.Pattern)
		}
		if _, err := compilePhrase(ph.Pattern); err != nil {
			return fmt.Errorf("portuguese: variety: rankLower %d: %w", i, err)
		}
	}
	if n := v.NounSubjectProclisis; n != nil && (len(n.Articles) == 0 || n.Pronoun == "" || n.MaxWords < 1 || len(n.Tenses) == 0) {
		return fmt.Errorf("portuguese: variety: nounSubjectProclisis needs articles, a pronoun, maxWords of at least 1 and tenses")
	}
	return r.Context.check("portuguese")
}

// check checks the context rules' agreement and person values.
func (c *ContextRules) check(name string) error {
	for w, agr := range c.NounAfter {
		if !agreementRe.MatchString(agr) {
			return fmt.Errorf("%s: context: nounAfter %s: %q is not m/f and s/p (ms, fp, s, p or empty)", name, w, agr)
		}
	}
	for w, per := range c.VerbAfter {
		if !personRe.MatchString(per) {
			return fmt.Errorf("%s: context: verbAfter %s: %q is not a person and number (1s … 3p or empty)", name, w, per)
		}
	}
	return nil
}

// checkSpanish checks the spanish section: the filed packs' checks, a
// variety filter of tags, words and phrases only (no progressive or pronoun
// markers: those are Portuguese) and the context rules (son: ser or the
// noun; la: the article or the pronoun).
func (r *FiledRules) checkSpanish() error {
	if err := r.check("spanish"); err != nil {
		return err
	}
	v := r.Variety
	switch {
	case v == nil:
		return fmt.Errorf("spanish: the variety filter is required (the Spanish of Spain taught)")
	case r.Context == nil:
		return fmt.Errorf("spanish: the context rules are required (a verb form spelled like another word)")
	case len(v.Progressive.Verbs) > 0 || len(v.Proclisis) > 0 || len(v.SubjectProclisis.Subjects) > 0 || v.NounSubjectProclisis != nil || len(v.Pre1990Words) > 0:
		return fmt.Errorf("spanish: variety: the progressive, pronoun and pre1990Words markers are Portuguese only")
	}
	for i, ph := range append(slices.Clone(v.Phrases), v.RankLower...) {
		switch {
		case strings.TrimSpace(ph.Why) == "" || ph.Masked:
			return fmt.Errorf("spanish: variety: phrase %d (%s) needs a reason and no masked", i, ph.Pattern)
		case strings.Contains(ph.Pattern, `\b`):
			return fmt.Errorf("spanish: variety: phrase %d (%s): no \\b; the build bounds every phrase by letters", i, ph.Pattern)
		}
		if _, err := compilePhrase(ph.Pattern); err != nil {
			return fmt.Errorf("spanish: variety: phrase %d: %w", i, err)
		}
	}
	return r.Context.check("spanish")
}

var (
	agreementRe = regexp.MustCompile(`^[mf]?[sp]?$`)
	personRe    = regexp.MustCompile(`^([123][sp])?$`)
)

var glossCode = regexp.MustCompile(`^[a-z]{2,3}(-[a-z0-9]{2,8})*$`)

// languageCodes are the packs the tool can build.
var languageCodes = []string{"ja", "zh"}

func loadRules(file string) (Rules, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return Rules{}, fmt.Errorf("rules: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var r Rules
	if err := dec.Decode(&r); err != nil {
		return Rules{}, fmt.Errorf("rules %s: %w", file, err)
	}
	sum := sha256.Sum256(data)
	r.sum = hex.EncodeToString(sum[:])
	if err := r.check(); err != nil {
		return Rules{}, fmt.Errorf("rules %s: %w", file, err)
	}
	return r, nil
}

func (r Rules) check() error {
	switch {
	case r.TranslationLanguage == "":
		return fmt.Errorf("translationLanguage is required")
	case r.MaxTranslationRunes < 1:
		return fmt.Errorf("maxTranslationRunes must be at least 1")
	case !r.DropOrphans:
		return fmt.Errorf("dropOrphans must be true: an orphaned CC BY sentence has no owner to credit")
	case r.MaxPerWord < 1:
		return fmt.Errorf("maxPerWord must be at least 1")
	case r.SampleSize < 0:
		return fmt.Errorf("sampleSize must not be negative")
	case len(r.Languages) == 0:
		return fmt.Errorf("no languages")
	}
	if r.Russian != nil {
		if err := r.Russian.check("russian"); err != nil {
			return err
		}
		if r.Russian.Variety != nil || r.Russian.Context != nil || len(r.Russian.HeldWords) > 0 {
			return fmt.Errorf("russian: the variety filter, the context rules and heldWords are Portuguese only")
		}
	}
	if r.Portuguese != nil {
		if err := r.Portuguese.checkPortuguese(); err != nil {
			return err
		}
	}
	if r.Spanish != nil {
		if err := r.Spanish.checkSpanish(); err != nil {
			return err
		}
	}
	if r.English != nil {
		if err := r.English.check("english"); err != nil {
			return err
		}
		if r.English.Tatoeba != "eng" {
			return fmt.Errorf("english: tatoeba must be eng")
		}
		if r.English.Variety != nil || r.English.Context != nil || len(r.English.HeldWords) > 0 {
			return fmt.Errorf("english: the variety filter, the context rules and heldWords are Portuguese only")
		}
	}
	if r.Malay != nil {
		if err := r.Malay.check("malay"); err != nil {
			return err
		}
		if r.Malay.Tatoeba != "zsm" {
			return fmt.Errorf("malay: tatoeba must be zsm, Standard Malay (ind is Indonesian, another language)")
		}
		if r.Malay.Variety != nil || r.Malay.Context != nil || len(r.Malay.HeldWords) > 0 {
			return fmt.Errorf("malay: the variety filter, the context rules and heldWords are Portuguese only")
		}
	}
	if r.Lithuanian != nil {
		if err := r.Lithuanian.check("lithuanian"); err != nil {
			return err
		}
		if r.Lithuanian.Variety != nil || r.Lithuanian.Context != nil || len(r.Lithuanian.HeldWords) > 0 {
			return fmt.Errorf("lithuanian: the variety filter, the context rules and heldWords are Portuguese only")
		}
	}
	if r.Korean != nil {
		if err := r.Korean.check("korean"); err != nil {
			return err
		}
		if r.Korean.Tatoeba != "kor" {
			return fmt.Errorf("korean: tatoeba must be kor")
		}
		if r.Korean.Variety != nil || r.Korean.Context != nil || len(r.Korean.HeldWords) > 0 {
			return fmt.Errorf("korean: the variety filter, the context rules and heldWords are Portuguese only")
		}
	}
	if r.Italian != nil {
		if err := r.Italian.check("italian"); err != nil {
			return err
		}
		if r.Italian.Tatoeba != "ita" {
			return fmt.Errorf("italian: tatoeba must be ita")
		}
		if r.Italian.Variety != nil || r.Italian.Context != nil || len(r.Italian.HeldWords) > 0 {
			return fmt.Errorf("italian: the variety filter, the context rules and heldWords are Portuguese and Spanish only")
		}
	}
	if r.French != nil {
		if err := r.French.check("french"); err != nil {
			return err
		}
		if r.French.Tatoeba != "fra" {
			return fmt.Errorf("french: tatoeba must be fra")
		}
		if r.French.Variety != nil || r.French.Context != nil || len(r.French.HeldWords) > 0 {
			return fmt.Errorf("french: the variety filter, the context rules and heldWords are Portuguese and Spanish only")
		}
	}
	for _, code := range sortedKeys(r.Languages) {
		l := r.Languages[code]
		known := false
		for _, c := range languageCodes {
			known = known || c == code
		}
		switch {
		case !known:
			return fmt.Errorf("language %q: the tool builds only %v", code, languageCodes)
		case l.Tatoeba == "" || l.PackID == "" || l.Name == "" || l.Dictionary == "":
			return fmt.Errorf("language %s: tatoeba, packId, name and dictionary are required", code)
		case l.ReadingType != "pinyin" && l.ReadingType != "kana":
			return fmt.Errorf("language %s: readingType must be pinyin or kana", code)
		case l.MinRunes < 1 || l.MaxRunes < l.MinRunes:
			return fmt.Errorf("language %s: need 1 <= minRunes <= maxRunes", code)
		case l.MinCoverage < 0 || l.MinCoverage > 1:
			return fmt.Errorf("language %s: minCoverage must be between 0 and 1", code)
		}
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
