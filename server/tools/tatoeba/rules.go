package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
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
	// SkipWords are lemmas (as written) that get no group.
	SkipWords []string `json:"skipWords"`
	// ReviewWords is how many of the most frequent words the teacher
	// review sample covers (review-<lang>.tsv).
	ReviewWords int         `json:"reviewWords"`
	Packs       []FiledPack `json:"packs"`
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
