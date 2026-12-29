package main

import (
	"encoding/json"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"qinqin/internal/collocations"
	"qinqin/tools/internal/packkit"
)

// Collocations of the word languages (es, pt, fr, it, ru, en, lt) come from the short usage examples of English
// Wiktionary's entries of the language (kaikki.org's extract): Wiktionary writes a word's typical partners as short
// examples ({{co}}, {{ux}}: llamar la atención under llamar, банковский счёт under банковский). A collocation is an
// example (not a quotation) of a sense that is no inflected form, that:
//   - is 2 to wiktMaxWords words of letters (hyphens and apostrophes inside a word), without other punctuation or
//     digits, not starting with a capital (a sentence or a name),
//   - holds the head word once: a word that is the head or one of its forms (the entry's forms, the inflected-form
//     entries), or, failing that, the word Wiktionary set in bold,
//   - and besides it exactly one word that is no function word (articles, prepositions, pronouns, placeholders such
//     as alguien, кого-либо, someone): the partner, of at least wiktMinPartner letters.
// The head word itself is no function word and, when the build reads a frequency pack, one of its words (which leaves
// out the rare and technical entries whose examples say little to a learner); senses Wiktionary marks vulgar,
// offensive or derogatory are skipped. Russian and Lithuanian examples carry
// stress marks: the phrase drops them and the reading keeps them. The meaning is the example's English translation.
// Each phrase is also listed under its partner when the partner is (a form of) one word of the extract.

const (
	wiktMaxWords   = 4
	wiktMinPartner = 3
)

// wiktLang is what the reader needs to know of a language.
type wiktLang struct {
	code          string
	functionWords map[string]bool
	stress        bool // examples carry stress marks (Russian, Lithuanian)
	elision       bool // an apostrophe ends a word (French, Italian: l'eau, dell'acqua)
}

func newWiktLang(code string, stress, elision bool, words string) wiktLang {
	m := map[string]bool{}
	for _, w := range strings.Fields(words) {
		m[w] = true
	}
	return wiktLang{code: code, functionWords: m, stress: stress, elision: elision}
}

var wiktLangs = map[string]wiktLang{
	"es": newWiktLang("es", false, false, `el la los las un una unos unas lo al del de a en con por para sin sobre entre
		hasta desde hacia contra según y o e u ni que se me te nos os le les su sus mi mis tu tus muy más menos no ya este
		esta estos estas ese esa esos esas aquel aquella como cuando donde si yo tú él ella ellos ellas usted ustedes
		nosotros vosotros alguien algo alguno alguna todo toda todos todas otro otra tan así cual algún`),
	"pt": newWiktLang("pt", false, false, `o a os as um uma uns umas ao aos à às do da dos das de em no na nos nas num
		numa com por pelo pela pelos pelas para sem sobre entre até e ou nem que se me te lhe lhes seu sua seus suas meu
		minha teu tua muito mais menos não já este esta isto esse essa isso aquele aquela como quando onde eu tu ele ela
		eles elas você vocês alguém algo tudo todo toda todos todas outro outra tão algum alguma`),
	"fr": newWiktLang("fr", false, true, `le la les l' un une des du de d' au aux à en dans avec par pour sans sur sous
		entre chez vers et ou ni que qu' se s' me m' te t' nous vous lui leur leurs son sa ses mon ma mes ton ta tes notre
		votre très plus moins ne n' pas y ce c' cet cette ces comme quand où si je j' tu il elle ils elles on quelqu'un
		quelque chose tout toute tous toutes autre aussi bien jusqu' lorsqu' puisqu'`),
	"it": newWiktLang("it", false, true, `il lo la i gli le l' un uno una un' al allo alla all' ai agli alle del dello
		della dell' dei degli delle di d' a ad in nel nello nella nell' nei negli nelle con col per su sul sullo sulla
		sull' sui da dal dallo dalla dall' dai tra fra e ed o né che ch' si mi ti ci vi ne suo sua suoi sue mio mia tuo
		tua molto più meno non già questo questa quest' quello quella quell' come quando dove se io tu lui lei noi voi
		loro qualcuno qualcosa tutto tutta tutti tutte altro altra così`),
	"ru": newWiktLang("ru", true, false, `и а но или в во на с со к ко о об обо от ото по за из у до для без при под над
		про через между не ни же ли бы то это этот эта это эти тот та те как так что чтобы кто себя себе собой я ты он
		она оно мы вы они его её их мой моя моё мои твой свой своя своё свои весь вся всё все очень уже ещё сам кого чем
		чего кому кого-либо кого-нибудь что-либо что-нибудь кто-либо кто-нибудь чему-либо чем-либо кем-либо ком-либо
		чём-либо кому-либо чего-либо`),
	"en": newWiktLang("en", false, false, `the a an of to in on at by for with from into onto over under about as and or
		nor but not no that this these those it its one one's oneself someone someone's something somebody somebody's sb
		sth he she they we you i me him her them us his their our your my very more most so up out off`),
	"lt": newWiktLang("lt", true, false, `ir o bet ar arba į iš su be per prie už ant po nuo iki apie dėl tarp pas virš
		prieš ne nei kad kaip tai tas ta tie tos šis ši jis ji jie jos aš tu mes jūs savo mano tavo labai jau dar kas
		kur kai save sau savęs kažką kažkam kažko`),
}

// wiktSkipPos are the parts of speech whose entries give no collocations.
var wiktSkipPos = []string{"name", "soft-redirect", "phrase", "proverb", "prefix", "suffix", "infix", "interfix", "affix",
	"character", "symbol", "abbrev", "punct", "contraction", "prep_phrase", "romanization"}

// wiktRudeTags mark a sense whose phrases a learner's word list should not show.
var wiktRudeTags = []string{"vulgar", "offensive", "derogatory", "slur", "ethnic", "pejorative"}

// wiktRudeMeaningRe finds a vulgar word in an example's English translation (Wiktionary does not always tag the sense).
var wiktRudeMeaningRe = regexp.MustCompile(`(?i)\b(shit\w*|fuck\w*|cunt\w*|dick|cock|pussy|arse\w*|asshole\w*|bitch\w*|whore\w*|` +
	`slut\w*|fag\w*|nigg\w*|wank\w*|piss\w*|bastard\w*|bollock\w*|twat\w*)\b`)

var (
	wiktWordRe  = regexp.MustCompile(`^\p{Ll}[\p{L}\p{M}'’-]*$`)
	wiktTextRe  = regexp.MustCompile(`^[\p{L}\p{M}'’ -]+$`)
	wiktTokenRe = regexp.MustCompile(`[\p{L}\p{M}]+(?:[-'’][\p{L}\p{M}]+)*['’]?`)
)

type wiktEntry struct {
	Word     string `json:"word"`
	Pos      string `json:"pos"`
	LangCode string `json:"lang_code"`
	Forms    []struct {
		Form string `json:"form"`
	} `json:"forms"`
	Senses []struct {
		Tags   []string `json:"tags"`
		FormOf []struct {
			Word string `json:"word"`
		} `json:"form_of"`
		AltOf []struct {
			Word string `json:"word"`
		} `json:"alt_of"`
		Examples []struct {
			Text        string   `json:"text"`
			Type        string   `json:"type"`
			English     string   `json:"english"`
			Translation string   `json:"translation"`
			Tags        []string `json:"tags"`
			Bold        [][2]int `json:"bold_text_offsets"`
		} `json:"examples"`
	} `json:"senses"`
}

// wiktExample is an example found under a head word.
type wiktExample struct {
	head, text, bold, meaning string
	tagged                    bool // Wiktionary marks it a collocation ({{co}})
}

// readWikt is the reader of a word language's kaikki.org extract.
func readWikt(code string) func(buildInput) (*extraction, error) {
	lang := wiktLangs[code]
	return func(in buildInput) (*extraction, error) {
		ranks := in.ranks
		ex := newExtraction()
		heads := map[string]bool{}
		lemmas := map[string]map[string]bool{} // a form (folded) -> its head words
		addForm := func(form, head string) {
			form = lang.fold(form)
			if form == "" || strings.ContainsRune(form, ' ') {
				return
			}
			if lemmas[form] == nil {
				lemmas[form] = map[string]bool{}
			}
			lemmas[form][head] = true
		}
		var found []wiktExample
		err := in.each(func(r io.Reader) error {
			lines, err := packkit.EachLine(r, func(b []byte, n int) error {
				var e wiktEntry
				if err := json.Unmarshal(b, &e); err != nil {
					packkit.KeepBadLine(&ex.badLines, b, n, err)
					return nil
				}
				if e.LangCode != code || slices.Contains(wiktSkipPos, e.Pos) {
					return nil
				}
				word := lang.strip(e.Word)
				if !wiktWordRe.MatchString(word) {
					return nil
				}
				ex.entries++
				lemma := false
				for _, s := range e.Senses {
					if len(s.FormOf) > 0 || len(s.AltOf) > 0 {
						for _, f := range append(s.FormOf, s.AltOf...) {
							addForm(word, lang.strip(f.Word))
						}
						continue
					}
					lemma = true
					if slices.ContainsFunc(s.Tags, func(t string) bool { return slices.Contains(wiktRudeTags, t) }) {
						ex.drop("a vulgar or offensive sense")
						continue
					}
					for _, x := range s.Examples {
						if x.Type != "example" {
							continue
						}
						ex.seen++
						bold := ""
						if len(x.Bold) > 0 { // offsets in characters
							if a, z, rs := x.Bold[0][0], x.Bold[0][1], []rune(x.Text); 0 <= a && a < z && z <= len(rs) {
								bold = string(rs[a:z])
							}
						}
						found = append(found, wiktExample{head: word, text: x.Text, bold: bold,
							meaning: firstNonEmpty(x.English, x.Translation), tagged: slices.Contains(x.Tags, "collocation")})
					}
				}
				if lemma {
					heads[word] = true
					addForm(word, word)
					for _, f := range e.Forms {
						addForm(lang.strip(f.Form), word)
					}
				}
				return nil
			})
			ex.lines += lines
			return err
		})
		if err != nil {
			return nil, err
		}
		type kept struct {
			row     collocations.Row
			partner string // the partner's head word, "" when it is none or not one
		}
		var rows []kept
		for _, x := range found {
			if !heads[x.head] {
				continue
			}
			row, why := lang.row(x, heads, lemmas, ranks)
			if why != "" {
				ex.drop(why)
				continue
			}
			via := "example"
			if x.tagged {
				via = "collocation example"
			}
			ex.add(row, via)
			var partner string
			for h := range lemmas[lang.fold(row.Partner)] {
				if partner != "" {
					partner = "" // two head words: which is meant is unknown
					break
				}
				partner = h
			}
			if partner != "" && partner != row.Word && !lang.functionWords[partner] && (ranks == nil || ranks[partner] > 0) {
				rows = append(rows, kept{row, partner})
			}
		}
		for _, k := range rows {
			headSurface := lang.headSurface(k.row)
			if headSurface == "" {
				continue
			}
			ex.add(collocations.Row{Word: k.partner, Phrase: k.row.Phrase, Partner: headSurface, Reading: k.row.Reading,
				Meaning: k.row.Meaning}, underPartner)
		}
		return ex, nil
	}
}

// row is the collocation of x, or why it is none.
func (lang wiktLang) row(x wiktExample, heads map[string]bool, lemmas map[string]map[string]bool, ranks map[string]int) (collocations.Row, string) {
	raw := strings.Join(strings.Fields(x.text), " ")
	text := lang.strip(raw)
	toks := lang.tokens(text)
	switch {
	case lang.functionWords[x.head]:
		return collocations.Row{}, "the head word a function word"
	case wiktRudeMeaningRe.MatchString(x.meaning):
		return collocations.Row{}, "a vulgar or offensive sense"
	case ranks != nil && ranks[x.head] == 0:
		return collocations.Row{}, "the head word not in the frequency list"
	case !wiktTextRe.MatchString(text) || strings.HasPrefix(text, "-") || strings.HasSuffix(text, "-"):
		return collocations.Row{}, "punctuation or digits (a sentence)"
	case len(toks) < 2:
		return collocations.Row{}, "one word"
	case len(toks) > wiktMaxWords:
		return collocations.Row{}, "more than " + strconv.Itoa(wiktMaxWords) + " words"
	case unicode.IsUpper([]rune(text)[0]):
		return collocations.Row{}, "a capital (a sentence or a name)"
	}
	var at []int
	for i, t := range toks {
		if lemmas[lang.fold(t)][x.head] {
			at = append(at, i)
		}
	}
	if len(at) == 0 && x.bold != "" {
		bold := lang.strip(x.bold)
		for i, t := range toks {
			if t == bold {
				at = append(at, i)
			}
		}
	}
	if len(at) != 1 {
		return collocations.Row{}, "the head word not once in it"
	}
	var partners []string
	for i, t := range toks {
		if i != at[0] && !lang.functionWords[lang.fold(t)] {
			partners = append(partners, t)
		}
	}
	switch {
	case len(partners) == 0:
		return collocations.Row{}, "no partner besides function words"
	case len(partners) > 1:
		return collocations.Row{}, "more than one partner"
	case utf8.RuneCountInString(partners[0]) < wiktMinPartner:
		return collocations.Row{}, "a partner shorter than " + strconv.Itoa(wiktMinPartner) + " letters"
	case lang.fold(partners[0]) == x.head:
		return collocations.Row{}, "the partner is the head word"
	}
	reading := ""
	if raw != text {
		reading = raw
	}
	return collocations.Row{Word: x.head, Phrase: text, Partner: partners[0], Reading: reading, Meaning: cleanMeaning(x.meaning)}, ""
}

// headSurface is the head word of row as its phrase writes it: the phrase's one word besides the partner that is no
// function word ("" when there is not exactly one).
func (lang wiktLang) headSurface(row collocations.Row) string {
	var out string
	for _, t := range lang.tokens(row.Phrase) {
		if t == row.Partner || lang.functionWords[lang.fold(t)] {
			continue
		}
		if out != "" {
			return ""
		}
		out = t
	}
	return out
}

// tokens are the words of text; with elision an apostrophe ends a word (l'eau: l' and eau).
func (lang wiktLang) tokens(text string) []string {
	var out []string
	for _, t := range wiktTokenRe.FindAllString(text, -1) {
		for lang.elision {
			i := strings.IndexAny(t, "'’")
			if i < 0 {
				break
			}
			_, size := utf8.DecodeRuneInString(t[i:])
			if i+size == len(t) {
				break // a trailing apostrophe stays with its word
			}
			out = append(out, t[:i+size])
			t = t[i+size:]
		}
		out = append(out, t)
	}
	return out
}

// strip drops the stress marks of a language that writes them in examples (Russian, Lithuanian: the combining acute,
// grave and tilde; ё, й and the Lithuanian letters keep their marks).
func (lang wiktLang) strip(s string) string {
	s = strings.TrimSpace(s)
	if !lang.stress {
		return s
	}
	d := norm.NFD.String(s)
	d = strings.Map(func(r rune) rune {
		if r == '\u0301' || r == '\u0300' || (lang.code == "lt" && r == '\u0303') {
			return -1
		}
		return r
	}, d)
	return norm.NFC.String(d)
}

// fold is a word as lookups compare it: lower case, the typographic apostrophe as the plain one.
func (lang wiktLang) fold(s string) string {
	return strings.ReplaceAll(strings.ToLower(s), "’", "'")
}
