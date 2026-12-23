package main

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"qinqin/tools/internal/packkit"
)

// kEntry is the part of one wiktextract entry the tool reads, from either edition's extract: English Wiktionary's
// (src/wiktextract/extractor/en/type_utils.py, WordData) or German Wiktionary's (extractor/de/models.py, WordEntry);
// the fields read are named alike in both. Other fields are ignored.
type kEntry struct {
	Word            string     `json:"word"`
	LangCode        string     `json:"lang_code"`
	Pos             string     `json:"pos"`
	EtymologyNumber etymNumber `json:"etymology_number"`
	Tags            []string   `json:"tags"`
	RawTags         []string   `json:"raw_tags"`
	Senses          []kSense   `json:"senses"`
	Sounds          []kSound   `json:"sounds"`
	Forms           []kForm    `json:"forms"`
	HeadTemplates   []kHead    `json:"head_templates"`
}

// kHead is a head template of English Wiktionary's extract: its name (es-noun) and its arguments. An argument that is
// no string is ignored.
type kHead struct {
	Name string         `json:"name"`
	Args map[string]any `json:"args"`
}

type kSense struct {
	Glosses    []string `json:"glosses"`
	RawGlosses []string `json:"raw_glosses"`
	Tags       []string `json:"tags"`
	RawTags    []string `json:"raw_tags"`
	FormOf     []kLink  `json:"form_of"`
	AltOf      []kLink  `json:"alt_of"`
}

// kLink is a form_of or alt_of target: the word, and the sense it names when the source gives one ("extra").
type kLink struct {
	Word  string `json:"word"`
	Extra string `json:"extra"`
}

type kSound struct {
	IPA     string   `json:"ipa"`
	Tags    []string `json:"tags"`
	RawTags []string `json:"raw_tags"`
}

type kForm struct {
	Form    string   `json:"form"`
	Tags    []string `json:"tags"`
	RawTags []string `json:"raw_tags"`
}

// etymNumber is an entry's etymology number, written as a number or (since December 2026) as a string; a string that
// is no number reads as 0 (the field only orders homographs).
type etymNumber int

func (n *etymNumber) UnmarshalJSON(b []byte) error {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	switch x := v.(type) {
	case float64:
		*n = etymNumber(x)
	case string:
		i, _ := strconv.Atoi(strings.TrimSpace(x))
		*n = etymNumber(i)
	case nil:
		*n = 0
	default:
		return fmt.Errorf("etymology_number: want a number or a string, got %s", b)
	}
	return nil
}

// readStats counts the lines of one extract, and keeps the first lines that do not decode for REPORT.md.
type readStats struct {
	lines, bad, otherLang, skippedPos, entries int
	badLines                                   []string
}

// maxWordBytes is the longest dictionary word read.
const maxWordBytes = 200

// readExtract calls fn for every Spanish entry (lang_code es) of a JSONL extract whose part of speech is a word's;
// lines that do not decode, other languages and letters, affixes and symbols are counted.
func readExtract(r io.Reader, fn func(kEntry), st *readStats) error {
	lines, err := packkit.EachLine(r, func(b []byte, n int) error {
		var e kEntry
		if err := json.Unmarshal(b, &e); err != nil {
			st.bad++
			packkit.KeepBadLine(&st.badLines, b, n, err)
			return nil
		}
		if e.LangCode != "es" {
			st.otherLang++
			return nil
		}
		e.Word = packkit.CleanText(e.Word)
		if e.Word == "" || len(e.Word) > maxWordBytes || slices.Contains(packkit.SkippedPos, e.Pos) {
			st.skippedPos++
			return nil
		}
		st.entries++
		dropPreferenceLabels(&e)
		fn(e)
		return nil
	})
	st.lines = lines
	return err
}

// The values of the entry and sense attr variety (Spanish plan §1, owner 2026-12-23: the Spanish of Spain is taught):
// a word or sense of Spain only, or of the Americas only. No value: common to both.
const (
	varietyES    = "ES"
	varietyLatAm = "LatAm"
)

// Region tags of English Wiktionary's Spanish senses (and German Wiktionary's raw labels): Spain and its regions, and
// the Americas. A sense labelled with both kinds is common. The Canary Islands, whose Spanish is closer to the
// Americas' (jugo: "Canary Islands, Latin America"), count as neither: a sense of the Canaries and Latin America is
// Latin American, one of the Canaries alone common.
var (
	spainTags = []string{"Spain", "Southern-Spain", "Northern-Spain", "Andalusia", "Castile", "Aragon",
		"Asturias", "Navarre", "Murcia", "Extremadura", "Galicia", "Leon", "Cantabria", "Valencia", "Catalonia", "Balearic-Islands"}
	americasTags = []string{"Latin-America", "Latin-American", "Hispanic-America", "Americas", "Central-America", "South-America",
		"North-America", "Caribbean", "Mexico", "Mexican", "Rioplatense", "Argentina", "Uruguay", "Paraguay", "Chile", "Peru", "Bolivia",
		"Ecuador", "Colombia", "Venezuela", "Cuba", "Puerto-Rico", "Dominican-Republic", "Costa-Rica", "Panama", "Nicaragua",
		"Honduras", "El-Salvador", "Guatemala", "Belize", "US", "United-States", "New-Mexico", "Andes", "Andean", "Northwestern-Argentina",
		"Lunfardo", "Chilean", "Cuban", "Peruvian", "Colombian", "Venezuelan", "Argentinian"}
	// The words of a German raw label or an English gloss label that name a region.
	spainWords    = []string{"spanien", "spain", "peninsular", "europäisches spanisch", "castil", "andalu"}
	americasWords = []string{"lateinamerika", "latin america", "amerika", "america", "mexi", "argentin", "chile", "peru", "kolumbien",
		"colombia", "venezuela", "kuba", "cuba", "rioplat", "uruguay", "paraguay", "bolivi", "ecuador", "karibik", "caribbean",
		"mittelamerika", "südamerika", "puerto", "dominikan", "dominican", "costa rica", "panama", "nicaragua", "honduras",
		"salvador", "guatemala"}
)

// tagVariety is ES for tags naming Spain or one of its regions only, LatAm for tags naming the Americas only, else "".
func tagVariety(tags, raw []string) string {
	es, am := false, false
	for _, t := range tags {
		es = es || slices.Contains(spainTags, t)
		am = am || slices.Contains(americasTags, t)
	}
	for _, t := range raw {
		lt := strings.ToLower(t)
		es = es || slices.ContainsFunc(spainWords, func(w string) bool { return strings.Contains(lt, w) })
		am = am || slices.ContainsFunc(americasWords, func(w string) bool { return strings.Contains(lt, w) })
	}
	switch {
	case es && !am:
		return varietyES
	case am && !es:
		return varietyLatAm
	}
	return ""
}

// leadLabel is a gloss's leading label in brackets ("(Mexico, colloquial) truck").
var leadLabel = regexp.MustCompile(`^\(([^()]*)\)`)

// englishVariety is an English sense's variety from its tags; named reports whether its gloss's leading label names
// a region already, so that the line does not say it twice. kaikki.org's raw tags are not read in the English extract
// (they are the rest of a phrase). A misspelling has none.
func englishVariety(s kSense, gloss string) (variety string, named bool) {
	if slices.Contains(s.Tags, "misspelling") {
		return "", false
	}
	return tagVariety(s.Tags, nil), regionNamed(gloss)
}

// regionNamed reports whether a gloss's leading label names a region of Spain or the Americas (or the Canaries).
func regionNamed(gloss string) bool {
	m := leadLabel.FindStringSubmatch(gloss)
	if m == nil {
		return false
	}
	l := strings.ToLower(m[1])
	return slices.ContainsFunc(slices.Concat(spainWords, americasWords, []string{"canar"}), func(w string) bool { return strings.Contains(l, w) })
}

// preferenceRe is a head label's word that makes a region a preference, not a limit: "colloquially chiefly Latam",
// "Latin America or formal", "in colloquial usage more common in Latin America" (herir, arrojar, cabello).
var preferenceRe = regexp.MustCompile(`(?i)\b(chiefly|more common|mainly|especially)\b|^or$`)

// dropPreferenceLabels takes the Americas tags off the senses of an entry whose head label ({{tlb}}) names the
// Americas only as a preference: wiktextract copies the head label's region onto every sense, which would make
// herir and arrojar Latin American words.
func dropPreferenceLabels(e *kEntry) {
	pref := false
	for _, h := range e.HeadTemplates {
		if h.Name != "tlb" {
			continue
		}
		for _, v := range h.Args {
			if s, ok := v.(string); ok && preferenceRe.MatchString(strings.TrimSpace(s)) {
				pref = true
			}
		}
	}
	if !pref {
		return
	}
	for i := range e.Senses {
		e.Senses[i].Tags = slices.DeleteFunc(slices.Clone(e.Senses[i].Tags), func(t string) bool { return slices.Contains(americasTags, t) })
	}
}
