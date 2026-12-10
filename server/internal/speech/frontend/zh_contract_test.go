package frontend

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
)

type zhFixture struct {
	Rule   string `json:"rule"`
	Source struct {
		Repository string `json:"repository"`
		File       string `json:"file"`
		Commit     string `json:"commit"`
	} `json:"source"`
	ZhMap       map[string]string `json:"zhMap"`
	Punctuation map[string]string `json:"punctuation"`
	Cases       []struct {
		Name     string `json:"name"`
		Hanzi    string `json:"hanzi"`
		Pinyin   string `json:"pinyin"`
		Numbered string `json:"numbered"`
		Citation []int  `json:"citation"`
		Spoken   []int  `json:"spoken"`
		Tokens   string `json:"tokens"`
	} `json:"cases"`
}

func readZh(t *testing.T) zhFixture {
	var fx zhFixture
	readJSON(t, "speech/zh-g2p.json", &fx)
	if fx.Rule != "speech/zh-g2p" || len(fx.Cases) == 0 {
		t.Fatalf("rule %q, %d cases", fx.Rule, len(fx.Cases))
	}
	return fx
}

// The map and the punctuation are the contract's, and the contract names
// the misaki commit they were copied from.
func TestZhMapIsTheContracts(t *testing.T) {
	fx := readZh(t)
	if !regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(fx.Source.Commit) || fx.Source.Commit != MisakiCommit {
		t.Errorf("source.commit %q, Go port %q", fx.Source.Commit, MisakiCommit)
	}
	if fx.Source.Repository != "https://github.com/hexgrad/misaki" || fx.Source.File != "misaki/zh_frontend.py" {
		t.Errorf("source %+v", fx.Source)
	}
	if !maps.Equal(fx.ZhMap, zhMap) {
		t.Errorf("zhMap differs from the contract")
	}
	punct := map[string]string{}
	for r, v := range zhPunctuation {
		punct[string(r)] = v
	}
	if !maps.Equal(fx.Punctuation, punct) {
		t.Errorf("punctuation %v, contract %v", punct, fx.Punctuation)
	}
}

// docs/contracts/speech/zh-g2p.json: every case's syllables, citation and
// spoken tones and tokens.
func TestZhContract(t *testing.T) {
	fx := readZh(t)
	for _, c := range fx.Cases {
		t.Run(c.Name, func(t *testing.T) {
			a, err := analyseZh(c.Hanzi, c.Pinyin)
			if err != nil {
				t.Fatalf("analyse: %v", err)
			}
			if got := a.numbered(); got != c.Numbered {
				t.Errorf("numbered %q, want %q", got, c.Numbered)
			}
			if got := a.citation(); !reflect.DeepEqual(got, c.Citation) {
				t.Errorf("citation %v, want %v", got, c.Citation)
			}
			if !reflect.DeepEqual(a.spoken, c.Spoken) {
				t.Errorf("spoken %v, want %v", a.spoken, c.Spoken)
			}
			got, err := ZhPhonemes(c.Hanzi, c.Pinyin)
			if err != nil || got != c.Tokens {
				t.Errorf("ZhPhonemes = %q, %v; want %q", got, err, c.Tokens)
			}
		})
	}
}

type sandhiFixture struct {
	Rule      string   `json:"rule"`
	Numerals  []string `json:"numerals"`
	Ordinal   []string `json:"ordinalBefore"`
	SandhiRow []struct {
		Name     string `json:"name"`
		Written  string `json:"written"`
		Numbered string `json:"numbered"`
		Citation []int  `json:"citation"`
		Words    []int  `json:"words"`
		Spoken   []int  `json:"spoken"`
	} `json:"cases"`
}

// sandhiSyllablesOf builds the rule's input as the web's tone card does:
// characters only when the written form is one Han character per syllable.
func sandhiSyllablesOf(written, numbered string) []SandhiSyllable {
	parts := strings.Fields(numbered)
	chars := []rune(strings.TrimSpace(written))
	han := len(chars) == len(parts) && len(chars) > 0
	for _, r := range chars {
		han = han && unicode.Is(unicode.Han, r)
	}
	out := make([]SandhiSyllable, len(parts))
	for i, p := range parts {
		out[i] = SandhiSyllable{Plain: strings.ReplaceAll(p[:len(p)-1], "v", "ü"), Tone: int(p[len(p)-1] - '0')}
		if han {
			out[i].Char = string(chars[i])
		}
	}
	return out
}

// docs/contracts/tones/sandhi.json: SpokenTones gives every case's spoken
// tones exactly, as the web's spokenTones does (one rule for both).
func TestSandhiContract(t *testing.T) {
	var fx sandhiFixture
	readJSON(t, "tones/sandhi.json", &fx)
	if fx.Rule != "tones/sandhi" || len(fx.SandhiRow) == 0 {
		t.Fatalf("rule %q, %d cases", fx.Rule, len(fx.SandhiRow))
	}
	numerals := slices.Sorted(maps.Keys(sandhiNumerals))
	if want := slices.Sorted(slices.Values(fx.Numerals)); !slices.Equal(numerals, want) {
		t.Errorf("numerals %v, contract %v", numerals, want)
	}
	ordinal := slices.Sorted(maps.Keys(sandhiOrdinalBefore))
	if want := slices.Sorted(slices.Values(fx.Ordinal)); !slices.Equal(ordinal, want) {
		t.Errorf("ordinalBefore %v, contract %v", ordinal, want)
	}
	for _, c := range fx.SandhiRow {
		s := sandhiSyllablesOf(c.Written, c.Numbered)
		tones := make([]int, len(s))
		for i, x := range s {
			tones[i] = x.Tone
		}
		if !reflect.DeepEqual(tones, c.Citation) {
			t.Errorf("%s: citation %v, want %v", c.Name, tones, c.Citation)
		}
		if got := SpokenTones(s, c.Words); !reflect.DeepEqual(got, c.Spoken) {
			t.Errorf("%s: spoken %v, want %v", c.Name, got, c.Spoken)
		}
	}
}

// The front end agrees with tones/sandhi.json on every case both files
// have (the same written form and syllables, one word).
func TestZhAgreesWithSandhi(t *testing.T) {
	zh := readZh(t)
	var sx sandhiFixture
	readJSON(t, "tones/sandhi.json", &sx)
	shared := 0
	for _, c := range zh.Cases {
		for _, s := range sx.SandhiRow {
			if s.Written != c.Hanzi || s.Numbered != c.Numbered || s.Words != nil {
				continue
			}
			shared++
			a, err := analyseZh(c.Hanzi, c.Pinyin)
			if err != nil || !reflect.DeepEqual(a.spoken, s.Spoken) {
				t.Errorf("%s: spoken %v, %v; sandhi.json %v", c.Hanzi, a.spoken, err, s.Spoken)
			}
		}
	}
	if shared < 8 {
		t.Errorf("%d shared cases, want at least 8", shared)
	}
}

func TestZhNoReading(t *testing.T) {
	for _, c := range []struct{ name, hanzi, reading string }{
		{"no reading", "你好", ""},
		{"a syllable short", "你好", "nǐ"},
		{"a syllable more", "你", "nǐ hǎo"},
		{"not pinyin", "你好", "xyz"},
		{"an unknown symbol in the text", "你；好", "nǐ hǎo"},
		{"Latin in the text", "A你", "nǐ"},
		{"a special without a token", "欸", "ê"},
		{"only punctuation", "。", "."},
	} {
		if _, err := ZhPhonemes(c.hanzi, c.reading); !errors.Is(err, ErrNoReading) {
			t.Errorf("%s: err %v, want ErrNoReading", c.name, err)
		}
	}
}

func TestZhErhua(t *testing.T) {
	for _, c := range []struct{ name, hanzi, reading, numbered, tokens string }{
		{"r written apart (CC-CEDICT r5)", "画儿", "huà r", "huar4", "ㄏ穵R4"},
		{"儿 not written", "画", "huàr", "huar4", "ㄏ穵R4"},
		{"a full 儿 syllable stays", "女儿", "nǚ'ér", "nv3 er2", "ㄋㄩ3ㄦ2"},
		{"e with erhua is er", "歌儿", "gēr", "ger1", "ㄍㄦ1"},
		{"儿 alone", "儿", "ér", "er2", "ㄦ2"},
		{"no erhua across punctuation", "好，儿", "hǎo, er", "hao3 er5", "ㄏㄠ3,ㄦ5"},
	} {
		a, err := analyseZh(c.hanzi, c.reading)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		got, err := a.tokens()
		if a.numbered() != c.numbered || got != c.tokens || err != nil {
			t.Errorf("%s: %q %q %v; want %q %q", c.name, a.numbered(), got, err, c.numbered, c.tokens)
		}
	}
}

func TestZhReading(t *testing.T) {
	dict := map[string]string{"银行": "yín háng", "银": "yín", "行": "xíng", "你好": "nǐ hǎo", "我": "wǒ"}
	var asked []string
	lookup := func(forms []string) (map[string]string, error) {
		asked = forms
		out := map[string]string{}
		for _, f := range forms {
			if v, ok := dict[f]; ok {
				out[f] = v
			}
		}
		return out, nil
	}
	got, err := ZhReading("我，银行你好。", lookup)
	if err != nil || got != "wǒ yín háng nǐ hǎo" {
		t.Errorf("ZhReading = %q, %v", got, err)
	}
	if slices.Contains(asked, "我，") || len(asked) == 0 {
		t.Errorf("asked %v: forms are Han runs only", asked)
	}
	if p, err := ZhPhonemes("我，银行你好。", got); err != nil || p != "我3,阴2ㄏㄤ2ㄋㄧ2ㄏㄠ3." {
		t.Errorf("ZhPhonemes of the dictionary reading = %q, %v", p, err)
	}
	if _, err := ZhReading("银猫", lookup); !errors.Is(err, ErrNoReading) {
		t.Errorf("an unread character: %v", err)
	}
	if _, err := ZhReading("。", lookup); !errors.Is(err, ErrNoReading) {
		t.Errorf("no Han character: %v", err)
	}
	boom := errors.New("db")
	if _, err := ZhReading("我", func([]string) (map[string]string, error) { return nil, boom }); !errors.Is(err, boom) {
		t.Errorf("a lookup error: %v", err)
	}
}

// Every syllable pinyin knows maps to tokens of the map (or fails cleanly).
func TestEveryFinalHasATokenOrNoReading(t *testing.T) {
	for _, s := range []string{"zhi", "chi", "shi", "ri", "zi", "ci", "si", "ju", "que", "xuan", "jun", "lve", "nve", "lv", "nv",
		"yi", "ya", "ye", "yao", "you", "yan", "yin", "yang", "ying", "yong", "yu", "yue", "yuan", "yun",
		"wu", "wa", "wo", "wai", "wei", "wan", "wen", "wang", "weng", "er", "a", "o", "e", "ai", "ei", "ao", "ou", "an", "en", "ang", "eng",
		"diu", "dui", "dun", "zhong", "jiong", "n", "m"} {
		tok, err := syllableTokens(zhSyllable{spelled: s, tone: 1})
		if err != nil || tok == "" {
			t.Errorf("%s: %q, %v", s, tok, err)
		}
	}
}

// Maintainer-only: QQ_MISAKI_ZH_FRONTEND names a local copy of misaki's
// zh_frontend.py at MisakiCommit; its ZH_MAP must be the Go map.
func TestZhMapIsMisakis(t *testing.T) {
	p := os.Getenv("QQ_MISAKI_ZH_FRONTEND")
	if p == "" {
		t.Skip("QQ_MISAKI_ZH_FRONTEND not set")
	}
	src, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^ZH_MAP = (\{.*\})$`).FindSubmatch(src)
	if m == nil {
		t.Fatal("no ZH_MAP line")
	}
	var upstream map[string]string
	if err := json.Unmarshal(m[1], &upstream); err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(upstream, zhMap) {
		t.Errorf("ZH_MAP differs from misaki's")
	}
}
