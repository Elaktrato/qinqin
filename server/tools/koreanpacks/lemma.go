package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"

	lemmarules "qinqin/internal/lemma"
)

// The Korean lemmatizer rules (#209, Korean plan K3, ruling 8.3): the rule table of the ko-lemma pack
// (plugins/data/ko-lemma/rules.json, docs/contracts/lemma/README.md "Korean table"). It is a jamo table (format
// 3): the engine takes every Hangul syllable apart into its conjoining jamo before the rules run, so a rule can take
// the final consonant ᆻ of 갔어요 off with the ending. It leads
//
//   - a noun or pronoun with its particles back to the noun (학교에서는 → 학교: topic, location), the particle
//     chosen by the noun's last sound (이/가, 을/를, 은/는, 과/와, 으로/로 ...), the copula 이다 included
//     (학생이에요 → 학생) and the contracted pronouns (난, 내가, 제가, 그건);
//   - a verb or adjective with its endings back to its dictionary form in -다: the 아/어 form and its
//     contractions (가, 와, 줘, 마셔, 돼, 해), the irregular classes (ㄷ 들어 → 듣다, ㅂ 추워 → 춥다, ㅅ 지어 →
//     짓다, ㅎ 그래 → 그렇다, 르 몰라 → 모르다, 러 이르러 → 이르다, 우 퍼 → 푸다, ㅡ 써 → 쓰다, the ㄹ that drops
//     before ㄴ ㅂ ㅅ: 사는 → 살다), the endings after the stem (-고, -지만, -습니다, -는, -(으)면, -(으)ㄴ ...) and
//     the pre-final endings (-았/었- past, -겠-, -(으)시- honorific), which chain: 가셨어요 → 가셨다 → 가시다 → 가다.
//
// Every candidate is checked against the dictionary's part of speech (class v: verbs and adjectives, n: nouns,
// pronouns and numerals); a form the rules read two ways lists both (가요: 가다 and the noun 가요). lemma-rules
// writes the table; TestLemmaRulesCommitted keeps the committed file equal to it.

// lemmaVersion is the table's version: change it with the rules.
const lemmaVersion = "2026-12-23"

// The table's classes: v is a dictionary form in -다 (also a verb form still holding a pre-final ending such as
// 먹었다), n a noun, e a form whose polite 요 came off (먹지요 → 먹지) and inf an 아/어 form (먹어, 가).
const (
	classV   = "v"
	classN   = "n"
	classE   = "e"
	classInf = "inf"
)

// jamoT and jamoV map the compatibility jamo (ㅆ, ㅓ) onto the conjoining trailing consonants and vowels the
// engine's decomposed text holds.
var (
	compatFinals = []rune("ㄱㄲㄳㄴㄵㄶㄷㄹㄺㄻㄼㄽㄾㄿㅀㅁㅂㅄㅅㅆㅇㅈㅊㅋㅌㅍㅎ")
	compatVowels = []rune("ㅏㅐㅑㅒㅓㅔㅕㅖㅗㅘㅙㅚㅛㅜㅝㅞㅟㅠㅡㅢㅣ")
)

// T is the trailing (final) consonant c (ㅆ → ᆻ).
func T(c string) string {
	i := slices.Index(compatFinals, []rune(c)[0])
	if i < 0 {
		panic("koreanpacks: no final " + c)
	}
	return string(rune(0x11A8 + i))
}

// V is the vowel v (ㅓ → ᅥ).
func V(v string) string {
	i := slices.Index(compatVowels, []rune(v)[0])
	if i < 0 {
		panic("koreanpacks: no vowel " + v)
	}
	return string(rune(0x1161 + i))
}

// The stem predicates on the last sound of the decomposed stem: afterVowel (no final consonant: 가 of 가는),
// afterConsonant (a final consonant: 먹 of 먹은), afterVowelOrL (로, 랑 also follow ㄹ: 서울로), notAfterL (으 never
// follows ㄹ: 살면, not 살으면).
var (
	afterVowel     = &lemmarules.Pred{LastIn: "jamo-vowel"}
	afterConsonant = &lemmarules.Pred{LastIn: "jamo-final"}
	afterVowelOrL  = &lemmarules.Pred{AnyOf: []lemmarules.Pred{{LastIn: "jamo-vowel"},
		{LastIn: "jamo-final", NotSuffix: slices.DeleteFunc(allFinals(), func(s string) bool { return s == T("ㄹ") })}}}
	afterConsNotL = &lemmarules.Pred{LastIn: "jamo-final", NotSuffix: []string{T("ㄹ")}}
)

func allFinals() []string {
	out := make([]string, len(compatFinals))
	for i := range compatFinals {
		out[i] = string(rune(0x11A8 + i))
	}
	return out
}

// particle is a particle after a noun: alone (any noun), or as the pair the noun's last sound chooses (consonant
// first: 이/가).
type particle struct {
	afterC, afterV, reason string
}

// particles are the case and other particles (조사) after a noun; they stack (학교에서는, 친구에게도, 여기까지만),
// so each also follows a noun another particle came off. The forms come from the Basic Korean Dictionary's 조사.
var particles = []particle{
	{"이", "가", "subject"},
	{"을", "를", "object"},
	{"은", "는", "topic"},
	{"과", "와", "and, with"},
	{"이랑", "랑", "and, with"},
	{"으로", "로", "to, by means of"},
	{"으로서", "로서", "as"},
	{"으로써", "로써", "with, by"},
	{"으로부터", "로부터", "from"},
	{"이나", "나", "or"},
	{"이라도", "라도", "even, at least"},
	{"이든지", "든지", "any, whether"},
	{"이야", "야", "emphasis, only then"},
	{"아", "야", "vocative"},
	{"이며", "며", "and"},
	{"이란", "란", "as for"},
	{"이라고", "라고", "quoting"},
	{"", "에", "at, to"},
	{"", "에서", "at, from"},
	{"", "에게", "to"},
	{"", "에게서", "from"},
	{"", "한테", "to"},
	{"", "한테서", "from"},
	{"", "께", "to (honorific)"},
	{"", "께서", "subject (honorific)"},
	{"", "의", "possessive"},
	{"", "도", "also"},
	{"", "만", "only"},
	{"", "부터", "from"},
	{"", "까지", "until"},
	{"", "보다", "than"},
	{"", "처럼", "like"},
	{"", "같이", "like"},
	{"", "마다", "every"},
	{"", "하고", "and, with"},
	{"", "밖에", "only"},
	{"", "조차", "even"},
	{"", "마저", "even"},
	{"", "뿐", "only"},
	{"", "대로", "as, according to"},
	{"", "만큼", "as much as"},
	{"", "끼리", "among (own group)"},
	{"", "씩", "each"},
	{"", "쯤", "about"},
	{"", "들", "plural"},
	{"", "에다", "onto"},
	{"", "에다가", "onto"},
	{"", "요", "polite"},
}

// copula is the copula 이다 after a noun (학생이에요, 의사예요, 학생입니다): its forms after a consonant and after
// a vowel; an empty afterV means the full form also follows a vowel (의사입니다, 친구인데).
var copula = []particle{
	{"이에요", "예요", "is (polite)"},
	{"이었어요", "였어요", "was (polite)"},
	{"이었습니다", "였습니다", "was (formal)"},
	{"이었다", "였다", "was"},
	{"이야", "야", "is (informal)"},
	{"이었어", "였어", "was (informal)"},
	{"이라서", "라서", "because it is"},
	{"이라고", "라고", "quoting"},
	{"이라는", "라는", "called, that is"},
	{"이지만", "지만", "is, but"},
	{"이고", "고", "is, and"},
	{"이죠", "죠", "is, right?"},
	{"이니까", "니까", "because it is"},
	{"이면", "면", "if it is"},
	{"이네요", "네요", "is (exclamation)"},
	{"이다", "다", "is"},
	{"입니다", "", "is (formal)"},
	{"입니까", "", "is? (formal)"},
	{"이세요", "", "is (honorific)"},
	{"인데", "", "is, and/but (-인데)"},
	{"인데요", "", "is, and/but (polite, -인데요)"},
	{"인", "", "who is, being"},
	{"일", "", "who will be, being"},
	{"이지요", "", "is, right?"},
}

// pronouns are the contracted pronouns, read whole: 난 (나는), 내가, 제가, 그건 (그것은).
var pronouns = []struct{ from, to, reason string }{
	{"난", "나", "topic"}, {"넌", "너", "topic"}, {"전", "저", "topic"},
	{"날", "나", "object"}, {"널", "너", "object"}, {"절", "저", "object"},
	{"내가", "나", "subject"}, {"네가", "너", "subject"}, {"제가", "저", "subject"},
	{"내", "나", "possessive"}, {"네", "너", "possessive"}, {"제", "저", "possessive"},
	{"누가", "누구", "subject"}, {"뭘", "뭐", "object"}, {"누굴", "누구", "object"},
	{"이건", "이것", "topic"}, {"그건", "그것", "topic"}, {"저건", "저것", "topic"},
	{"이걸", "이것", "object"}, {"그걸", "그것", "object"}, {"저걸", "저것", "object"},
	{"이게", "이것", "subject"}, {"그게", "그것", "subject"}, {"저게", "저것", "subject"},
	{"이게", "이거", "subject"}, {"그게", "그거", "subject"}, {"저게", "저거", "subject"},
	{"내게", "나", "to"}, {"네게", "너", "to"}, {"제게", "저", "to"},
}

// infForm is one way an 아/어 form is made from a stem (먹 + 어 → 먹어, 가 + 아 → 가, 오 + 아 → 와): the 아/어 form's
// ending and the dictionary form's ending that replaces it, and a stem predicate.
type infForm struct {
	inf, dict string
	stem      *lemmarules.Pred
	whole     bool
}

// infForms are the 아/어 forms: plain (먹어, 잡아, 하여), contracted (가, 서, 보내, 와, 줘, 마셔, 돼, 해) and of the
// irregular classes.
var infForms = []infForm{
	{"어", "다", nil, false},                      // 먹어, 되어, 주어
	{"아", "다", nil, false},                      // 잡아, 보아
	{"하여", "하다", nil, true},                     // 하여
	{V("ㅏ"), V("ㅏ") + "다", nil, false},          // 가 (가다)
	{V("ㅓ"), V("ㅓ") + "다", nil, false},          // 서, 건너
	{V("ㅐ"), V("ㅐ") + "다", nil, false},          // 보내, 내
	{V("ㅔ"), V("ㅔ") + "다", nil, false},          // 세
	{V("ㅕ"), V("ㅕ") + "다", nil, false},          // 펴, 켜
	{V("ㅘ"), V("ㅗ") + "다", nil, false},          // 와, 봐
	{V("ㅝ"), V("ㅜ") + "다", nil, false},          // 줘, 배워
	{V("ㅕ"), V("ㅣ") + "다", nil, false},          // 마셔, 기다려
	{V("ㅙ"), V("ㅚ") + "다", nil, false},          // 돼
	{"해", "하다", nil, true},                      // 해, 공부해
	{V("ㅓ"), V("ㅡ") + "다", nil, false},          // ㅡ drops: 써, 커
	{V("ㅏ"), V("ㅡ") + "다", nil, false},          // ㅡ drops: 바빠, 아파
	{T("ㄹ") + "라", "르다", nil, false},            // 르 irregular: 몰라
	{T("ㄹ") + "러", "르다", nil, false},            // 르 irregular: 불러
	{"르러", "르다", nil, false},                    // 러 irregular: 이르러
	{"퍼", "푸다", nil, true},                      // 우 irregular: 퍼
	{T("ㄹ") + "어", T("ㄷ") + "다", nil, false},    // ㄷ irregular: 들어
	{T("ㄹ") + "아", T("ㄷ") + "다", nil, false},    // ㄷ irregular: 깨달아
	{"워", T("ㅂ") + "다", nil, false},             // ㅂ irregular: 추워
	{"와", T("ㅂ") + "다", nil, false},             // ㅂ irregular: 도와
	{"어", T("ㅅ") + "다", afterVowel, false},      // ㅅ irregular: 지어
	{"아", T("ㅅ") + "다", afterVowel, false},      // ㅅ irregular: 나아
	{V("ㅐ"), V("ㅓ") + T("ㅎ") + "다", nil, false}, // ㅎ irregular: 그래, 어때
	{V("ㅐ"), V("ㅏ") + T("ㅎ") + "다", nil, false}, // ㅎ irregular: 빨개
	{V("ㅒ"), V("ㅑ") + T("ㅎ") + "다", nil, false}, // ㅎ irregular: 하얘
	{V("ㅔ"), V("ㅓ") + T("ㅎ") + "다", nil, false}, // ㅎ irregular: 누레, 퍼레
	{V("ㅖ"), V("ㅕ") + T("ㅎ") + "다", nil, false}, // ㅎ irregular: 허예
	{V("ㅘ"), V("ㅗ") + T("ㅎ") + "다", nil, false}, // 놓다: 놔
	{V("ㅐ"), V("ㅓ") + "다", nil, false},          // 그러다, 어쩌다: 그래, 어째
}

// infContexts are what follows an 아/어 form: the polite 요, the past ᆻ, the connecting endings. Each comes off
// first and leaves the 아/어 form (class inf), which infForms lead to the dictionary form (먹었어요 → 먹었다 → 먹어 →
// 먹다). A context ending in 다 follows a form another rule made, so it takes class v.
var infContexts = []struct {
	after, reason string
	in            []string
}{
	{"요", "polite", nil},
	{T("ㅆ") + "다", "past", []string{classV}},
	{T("ㅆ") + "어요", "polite past", nil},
	{T("ㅆ") + "어", "informal past", nil},
	{T("ㅆ") + "습니다", "formal past", nil},
	{"서", "and so (-아서/-어서)", nil},
	{"도", "even if (-아도/-어도)", nil},
	{"야", "must, only if (-아야/-어야)", nil},
	{"라", "command (-아라/-어라)", nil},
	{"지다", "become (-아지다/-어지다)", []string{classV}},
}

// ending is an ending after a verb or adjective stem. eu: the ending takes 으 after a consonant (-(으)면): the
// rules read the form after a vowel, after a consonant with 으 and after each irregular stem. dropL: a stem's final
// ㄹ drops before it (사는, 사니까, 산). polite: it also takes the polite 요 (먹지요, 먹네요).
type ending struct {
	form, reason      string
	eu, dropL, polite bool
}

// endings are the endings after the stem (어미), from the Basic Korean Dictionary's 어미 and grammar expressions.
var endings = []ending{
	{form: "고", reason: "and (-고)", polite: true},
	{form: "지", reason: "right? (-지)", polite: true},
	{form: "죠", reason: "right? (-죠)"},
	{form: "지만", reason: "but (-지만)"},
	{form: "게", reason: "so that, -ly (-게)"},
	{form: "기", reason: "noun form (-기)"},
	{form: "네", reason: "exclamation (-네)", polite: true, dropL: true},
	{form: "군", reason: "exclamation (-군)", polite: true},
	{form: "거든", reason: "you see (-거든)", polite: true},
	{form: "거나", reason: "or (-거나)"},
	{form: "든지", reason: "whether (-든지)"},
	{form: "도록", reason: "so that (-도록)"},
	{form: "다가", reason: "while, and then (-다가)"},
	{form: "자", reason: "let's (-자)"},
	{form: "거라", reason: "command (-거라)"},
	{form: "너라", reason: "command (-너라)"},
	{form: "냐", reason: "question (-냐)"},
	{form: "나", reason: "question (-나)", polite: true, dropL: true},
	{form: "더라", reason: "I saw (-더라)"},
	{form: "던", reason: "used to (-던)"},
	{form: "습니다", reason: "formal polite (-습니다)"},
	{form: "습니까", reason: "formal question (-습니까)"},
	{form: T("ㅂ") + "니다", reason: "formal polite (-습니다)", dropL: true},
	{form: T("ㅂ") + "니까", reason: "formal question (-습니까)", dropL: true},
	{form: "는다", reason: "plain present (-는다)"},
	{form: T("ㄴ") + "다", reason: "plain present (-는다)", dropL: true},
	{form: "는", reason: "present (-는)", dropL: true},
	{form: "는데", reason: "and, but (-는데)", polite: true, dropL: true},
	{form: "는군", reason: "exclamation (-는군)", polite: true, dropL: true},
	{form: "니", reason: "question (-니)", dropL: true},
	{form: "니", reason: "since (-(으)니)", eu: true, dropL: true},
	{form: "면", reason: "if (-(으)면)", eu: true},
	{form: "면서", reason: "while (-(으)면서)", eu: true},
	{form: "니까", reason: "because (-(으)니까)", eu: true, dropL: true},
	{form: "러", reason: "in order to (-(으)러)", eu: true},
	{form: "려고", reason: "intending to (-(으)려고)", eu: true, polite: true},
	{form: "려면", reason: "if you want to (-(으)려면)", eu: true},
	{form: T("ㄴ"), reason: "past, state (-(으)ㄴ)", eu: true, dropL: true},
	{form: T("ㄹ"), reason: "future (-(으)ㄹ)", eu: true, dropL: true},
	{form: T("ㄴ") + "데", reason: "and, but (-(으)ㄴ데)", eu: true, dropL: true, polite: true},
	{form: T("ㄹ") + "게", reason: "I will (-(으)ㄹ게)", eu: true, dropL: true, polite: true},
	{form: T("ㄹ") + "까", reason: "shall we? (-(으)ㄹ까)", eu: true, dropL: true, polite: true},
	{form: T("ㄹ") + "래", reason: "want to (-(으)ㄹ래)", eu: true, dropL: true, polite: true},
	{form: T("ㄹ") + "지", reason: "whether (-(으)ㄹ지)", eu: true, dropL: true},
	{form: T("ㅂ") + "시다", reason: "let's (-(으)ㅂ시다)", eu: true, dropL: true},
	{form: T("ㅁ"), reason: "noun form (-(으)ㅁ)", eu: true},
	{form: "십시오", reason: "please (-(으)십시오)", eu: true, dropL: true},
}

// stemVariants are the ways an 으-ending (-(으)면) follows a stem: its form after a vowel or ㄹ is the ending's own
// (가면, 살면); after a consonant it takes 으 (먹으면, never after ㄹ); the irregular stems take it as ㄷ 들으면 →
// 듣다, ㅂ 추우면 → 춥다, ㅅ 지으면 → 짓다, ㅎ 그러면 → 그렇다 (also 빨가면, 하야면).
var stemVariants = []struct {
	before, dict string
	stem         *lemmarules.Pred
}{
	{"", "다", nil},
	{"으", "다", afterConsNotL},
	{T("ㄹ") + "으", T("ㄷ") + "다", nil},
	{"우", T("ㅂ") + "다", nil},
	{"으", T("ㅅ") + "다", afterVowel},
	{V("ㅓ"), V("ㅓ") + T("ㅎ") + "다", nil},
	{V("ㅏ"), V("ㅏ") + T("ㅎ") + "다", nil},
	{V("ㅑ"), V("ㅑ") + T("ㅎ") + "다", nil},
	{V("ㅕ"), V("ㅕ") + T("ㅎ") + "다", nil},
}

// lemmaTable builds the table.
func lemmaTable() lemmarules.Table {
	var rules []lemmarules.Rule
	add := func(r lemmarules.Rule) { rules = append(rules, r) }
	nouns := []string{classN}
	// Nouns: particles and the copula.
	for _, list := range [][]particle{particles, copula} {
		for _, p := range list {
			switch {
			case p.afterC == "":
				add(lemmarules.Rule{From: p.afterV, To: "", Reason: p.reason, In: nouns, Out: classN})
			case p.afterV == "":
				add(lemmarules.Rule{From: p.afterC, To: "", Reason: p.reason, In: nouns, Out: classN})
			default:
				add(lemmarules.Rule{From: p.afterC, To: "", Reason: p.reason, In: nouns, Out: classN, Stem: afterConsonant})
				v := afterVowel
				if strings.HasPrefix(p.afterV, "로") {
					v = afterVowelOrL // 서울로
				}
				add(lemmarules.Rule{From: p.afterV, To: "", Reason: p.reason, In: nouns, Out: classN, Stem: v})
			}
		}
	}
	for _, p := range pronouns {
		add(lemmarules.Rule{From: p.from, To: p.to, Reason: p.reason, Out: classN, Match: lemmarules.MatchWhole})
	}
	// The polite 요 after an ending (먹지요, 먹네요, 갈게요).
	add(lemmarules.Rule{From: "요", To: "", Reason: "polite", Out: classE})
	// The 아/어 forms: the contexts come off, then the form leads to the dictionary form; on the surface the bare
	// form is 반말 (먹어, 가).
	for _, c := range infContexts {
		add(lemmarules.Rule{From: c.after, To: "", Reason: c.reason, In: c.in, Out: classInf})
	}
	for _, f := range infForms {
		r := lemmarules.Rule{From: f.inf, To: f.dict, Reason: "-아/-어 form", In: []string{classInf}, Out: classV, Stem: f.stem}
		if f.whole {
			r.Match = lemmarules.MatchSuffixOrWhole // 해, 퍼: the whole word
		}
		add(r)
	}
	// The endings after the stem.
	for _, e := range endings {
		// An ending is the last thing on a form: it comes off the surface, or off a form whose polite 요 came off.
		var in []string
		if e.polite {
			in = []string{classE}
		}
		// An ending that starts with a final consonant (-ㅂ니다, -(으)ㄴ) joins a stem that ends in a vowel.
		var own *lemmarules.Pred
		if r := []rune(e.form)[0]; r >= 0x11A8 && r <= 0x11C2 {
			own = afterVowel
		}
		if !e.eu {
			add(lemmarules.Rule{From: e.form, To: "다", Reason: e.reason, In: in, Out: classV, Stem: own})
		} else {
			for i, s := range stemVariants {
				stem := s.stem
				if i == 0 {
					stem = own
				}
				add(lemmarules.Rule{From: s.before + e.form, To: s.dict, Reason: e.reason, In: in, Out: classV, Stem: stem})
			}
		}
		if e.dropL {
			add(lemmarules.Rule{From: e.form, To: T("ㄹ") + "다", Reason: e.reason, In: in, Out: classV, Stem: afterVowel})
		}
	}
	// The pre-final endings, on a form another rule made or on the surface: -(으)시- honorific (with its
	// contraction 세요), -겠-. The past -았/었- is the context ᆻ다 of the 아/어 forms above.
	add(lemmarules.Rule{From: "세요", To: "시다", Reason: "polite", Out: classV})
	for _, s := range stemVariants[:5] {
		add(lemmarules.Rule{From: s.before + "시다", To: s.dict, Reason: "honorific", In: []string{classV}, Out: classV, Stem: s.stem})
	}
	add(lemmarules.Rule{From: "시다", To: T("ㄹ") + "다", Reason: "honorific", In: []string{classV}, Out: classV, Stem: afterVowel})
	add(lemmarules.Rule{From: "겠다", To: "다", Reason: "future, guess (-겠-)", In: []string{classV}, Out: classV})
	return lemmarules.Table{
		Format: 3, Language: "ko", Version: lemmaVersion, MaxDepth: 6, Jamo: true,
		Classes: map[string]lemmarules.Class{
			classV:   {Tags: []string{"verb", "adjective", "auxiliary verb", "auxiliary adjective"}},
			classN:   {Tags: []string{"noun", "bound noun", "pronoun", "numeral"}},
			classE:   {},
			classInf: {},
		},
		Rules: rules,
	}
}

// lemmaRulesJSON is the table as rules.json: indented, keys in the struct's order, no HTML escaping; it parses with
// the engine's strict reader.
func lemmaRulesJSON() ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(lemmaTable()); err != nil {
		return nil, err
	}
	if _, err := lemmarules.Parse(b.Bytes()); err != nil {
		return nil, fmt.Errorf("the Korean table does not parse: %w", err)
	}
	return b.Bytes(), nil
}

// writeLemmaRules writes the table to path.
func writeLemmaRules(path string) error {
	b, err := lemmaRulesJSON()
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
