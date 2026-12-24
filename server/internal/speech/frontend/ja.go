// Package frontend turns Japanese and Chinese text into the phoneme strings
// Kokoro-82M reads (docs/contracts/speech/ja-g2p.json and zh-g2p.json).
//
// This folder is a port of parts of misaki (https://github.com/hexgrad/misaki,
// Copyright hexgrad, Apache-2.0; LICENSE-misaki and NOTICE here). It is not
// under qinqin's AGPL licence: LICENSING.md lists it as an Apache-2.0
// exception.
//
// ja.go ports misaki's default Japanese path ("cutlet": misaki/ja.py and
// misaki/cutlet.py; cutlet.py is adapted from https://github.com/polm/cutlet,
// MIT, Copyright (c) Paul O'Leary McCann). misaki reads words with
// MeCab/UniDic; here the words are the NJD lines of jpreprocess 0.17.0
// (BSD-3-Clause) with the naist-jdic dictionary (BSD-3-Clause style, NAIST),
// which the sidecar's njd message answers. misaki's ja_words.txt grouping is
// left out on purpose (its provenance is not stated): every NJD line is one
// word. Changed from misaki: the input is NJD lines, and the devoicing marks
// jpreprocess writes into pron are dropped.
//
// Nothing here logs, and no error carries the text.
package frontend

import (
	"errors"
	"strings"
	"unicode/utf8"

	"qinqin/internal/lang"
)

// ErrNoReading is speech_no_reading: the text gives no phonemes (ja) or a
// syllable or symbol cannot be read (zh).
var ErrNoReading = errors.New("speech_no_reading")

// njdFields is the number of comma-separated fields of an NJD line
// (ja-g2p.json fields).
const njdFields = 13

// hira is misaki's cutlet table, kana (hiragana) and symbols to phonemes.
var hira = map[string]string{
	"あ": "a", "ぁ": "a", "い": "i", "ぃ": "i", "う": "ɯ", "ぅ": "ɯ", "え": "e", "ぇ": "e", "お": "o", "ぉ": "o",
	"か": "ka", "が": "ɡa", "き": "kʲi", "ぎ": "ɡʲi", "く": "kɯ", "ぐ": "ɡɯ", "け": "ke", "げ": "ɡe", "こ": "ko", "ご": "ɡo",
	"さ": "sa", "ざ": "ʣa", "し": "ɕi", "じ": "ʥi", "す": "sɨ", "ず": "zɨ", "せ": "se", "ぜ": "ʣe", "そ": "so", "ぞ": "ʣo",
	"た": "ta", "だ": "da", "ち": "ʨi", "ぢ": "ʥi", "つ": "ʦɨ", "づ": "zɨ", "て": "te", "で": "de", "と": "to", "ど": "do",
	"な": "na", "に": "ɲi", "ぬ": "nɯ", "ね": "ne", "の": "no",
	"は": "ha", "ば": "ba", "ぱ": "pa", "ひ": "çi", "び": "bʲi", "ぴ": "pʲi", "ふ": "ɸɯ", "ぶ": "bɯ", "ぷ": "pɯ",
	"へ": "he", "べ": "be", "ぺ": "pe", "ほ": "ho", "ぼ": "bo", "ぽ": "po",
	"ま": "ma", "み": "mʲi", "む": "mɯ", "め": "me", "も": "mo", "ゃ": "ja", "や": "ja", "ゅ": "jɯ", "ゆ": "jɯ", "ょ": "jo", "よ": "jo",
	"ら": "ɾa", "り": "ɾʲi", "る": "ɾɯ", "れ": "ɾe", "ろ": "ɾo", "ゎ": "βa", "わ": "βa", "ゐ": "i", "ゑ": "e", "を": "o",
	"ゔ": "vɯ", "ゕ": "ka", "ゖ": "ke", "ヷ": "va", "ヸ": "vʲi", "ヹ": "ve", "ヺ": "vo",
	"いぇ": "je", "うぃ": "βi", "うぇ": "βe", "うぉ": "βo", "きぇ": "kʲe", "きゃ": "kʲa", "きゅ": "kʲɨ", "きょ": "kʲo",
	"ぎゃ": "ɡʲa", "ぎゅ": "ɡʲɨ", "ぎょ": "ɡʲo", "くぁ": "kᵝa", "くぃ": "kᵝi", "くぇ": "kᵝe", "くぉ": "kᵝo",
	"ぐぁ": "ɡᵝa", "ぐぃ": "ɡᵝi", "ぐぇ": "ɡᵝe", "ぐぉ": "ɡᵝo", "しぇ": "ɕe", "しゃ": "ɕa", "しゅ": "ɕɨ", "しょ": "ɕo",
	"じぇ": "ʥe", "じゃ": "ʥa", "じゅ": "ʥɨ", "じょ": "ʥo", "ちぇ": "ʨe", "ちゃ": "ʨa", "ちゅ": "ʨɨ", "ちょ": "ʨo",
	"ぢゃ": "ʥa", "ぢゅ": "ʥɨ", "ぢょ": "ʥo", "つぁ": "ʦa", "つぃ": "ʦʲi", "つぇ": "ʦe", "つぉ": "ʦo",
	"てぃ": "tʲi", "てゅ": "tʲɨ", "でぃ": "dʲi", "でゅ": "dʲɨ", "とぅ": "tɯ", "どぅ": "dɯ",
	"にぇ": "ɲe", "にゃ": "ɲa", "にゅ": "ɲɨ", "にょ": "ɲo", "ひぇ": "çe", "ひゃ": "ça", "ひゅ": "çɨ", "ひょ": "ço",
	"びゃ": "bʲa", "びゅ": "bʲɨ", "びょ": "bʲo", "ぴゃ": "pʲa", "ぴゅ": "pʲɨ", "ぴょ": "pʲo",
	"ふぁ": "ɸa", "ふぃ": "ɸʲi", "ふぇ": "ɸe", "ふぉ": "ɸo", "ふゅ": "ɸʲɨ", "ふょ": "ɸʲo",
	"みゃ": "mʲa", "みゅ": "mʲɨ", "みょ": "mʲo", "りゃ": "ɾʲa", "りゅ": "ɾʲɨ", "りょ": "ɾʲo",
	"ゔぁ": "va", "ゔぃ": "vʲi", "ゔぇ": "ve", "ゔぉ": "vo", "ゔゅ": "bʲɨ", "ゔょ": "bʲo",
	"。": ".", "、": ",", "？": "?", "！": "!", "「": "“", "」": "”", "『": "“", "』": "”",
	"：": ":", "；": ";", "（": "(", "）": ")", "《": "(", "》": ")", "【": "[", "】": "]", "・": " ", "，": ",",
	"～": "—", "〜": "—", "—": "—", "«": "“", "»": "”", "゚": "", "゙": "",
}

// sutegana are the small kana that join the mora before them.
const sutegana = "ゃゅょぁぃぅぇぉ"

// single is cutlet's reading of one kana kk between pk and nk ("" at the
// edges of the word).
func single(pk, kk, nk string) string {
	if pk != "" {
		if v, ok := hira[pk+kk]; ok {
			return v
		}
	}
	if nk != "" {
		if _, ok := hira[kk+nk]; ok {
			return ""
		}
		if strings.Contains(sutegana, nk) {
			if kk == "っ" {
				return ""
			}
			v := hira[kk]
			if _, size := utf8.DecodeLastRuneInString(v); size > 0 {
				v = v[:len(v)-size]
			}
			return v + hira[nk]
		}
	}
	if strings.Contains(sutegana, kk) {
		return ""
	}
	switch kk {
	case "ー":
		return "ː"
	case "っ":
		return "ʔ"
	case "ん":
		return moraicNasal(nk)
	}
	return hira[kk]
}

// moraicNasal is ん before nk: assimilated to the next sound, ɴ at the end.
func moraicNasal(nk string) string {
	next := hira[nk]
	if next == "" {
		return "ɴ"
	}
	first, _ := utf8.DecodeRuneInString(next)
	switch {
	case strings.ContainsRune("mpb", first):
		return "m"
	case strings.ContainsRune("kɡ", first):
		return "ŋ"
	case strings.ContainsRune("ɲʨʥ", first):
		return "ɲ"
	case strings.ContainsRune("ntdɾz", first):
		return "n"
	}
	return "ɴ"
}

// jaWord is one NJD line as the cutlet path reads it.
type jaWord struct {
	surface string
	symbol  bool   // pos 記号
	kana    string // the pron field in hiragana, devoicing marks dropped; the surface for a symbol
}

// parseNJD reads one NJD line. A surface or base form may itself contain
// a comma: the extra fields are split evenly between the two (a symbol's
// base is its surface). A line it cannot read is skipped.
func parseNJD(line string) (jaWord, bool) {
	f := strings.Split(line, ",")
	extra := len(f) - njdFields
	if extra < 0 || extra%2 != 0 {
		return jaWord{}, false
	}
	surface := strings.Join(f[:1+extra/2], ",")
	pos := f[1+extra/2]
	read := len(f) - 5
	pron := strings.NewReplacer("’", "", "'", "").Replace(f[read+1])
	w := jaWord{surface: surface, symbol: pos == "記号"}
	if w.symbol {
		w.kana = surface
	} else {
		w.kana = lang.ToHiragana(pron)
	}
	return w, true
}

// njdRead is the text's reading: the read fields joined, in hiragana.
func njdRead(lines []string) string {
	var b strings.Builder
	for _, line := range lines {
		f := strings.Split(line, ",")
		if len(f) >= njdFields {
			b.WriteString(f[len(f)-5])
		}
	}
	return lang.ToHiragana(b.String())
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// romaji is cutlet's spelling of one word.
func romaji(w jaWord) string {
	if isASCII(w.surface) {
		return w.surface
	}
	if w.symbol {
		var b strings.Builder
		for _, r := range w.surface {
			if v, ok := hira[string(r)]; ok {
				b.WriteString(v)
			} else {
				b.WriteRune(r)
			}
		}
		return b.String()
	}
	kana := []rune(w.kana)
	at := func(i int) string {
		if i < 0 || i >= len(kana) {
			return ""
		}
		return string(kana[i])
	}
	var b strings.Builder
	for i := range kana {
		b.WriteString(single(at(i-1), at(i), at(i+1)))
	}
	return b.String()
}

// NJDToPhonemes turns jpreprocess NJD lines into Kokoro phonemes: one word
// per line, spaced as misaki spaces them (no space inside quotes and before
// closing punctuation, none around ʔ), ( and ) written « and ».
func NJDToPhonemes(lines []string) string {
	type tok struct {
		s     string
		space bool
	}
	var out []tok
	for _, line := range lines {
		w, ok := parseNJD(line)
		if !ok {
			continue
		}
		roma := romaji(w)
		t := tok{s: roma}
		// strings.Contains mirrors JavaScript's includes, so an empty
		// spelling takes the first branch as misaki's does.
		switch {
		case strings.Contains("「『«", w.surface) || strings.Contains("([", roma):
			if len(out) > 0 {
				out[len(out)-1].space = true
			}
		case strings.Contains("」』»", w.surface) || strings.Contains("]).,?!:", roma):
			if len(out) > 0 {
				out[len(out)-1].space = false
			}
			t.space = true
		case roma == " ":
			t.space = false
		default:
			t.space = true
		}
		out = append(out, t)
	}
	var b strings.Builder
	for _, t := range out {
		b.WriteString(strings.ReplaceAll(t.s, "っ", ""))
		if t.space {
			b.WriteByte(' ')
		}
	}
	s := strings.Join(strings.Fields(b.String()), " ")
	s = strings.NewReplacer("(", "«", ")", "»").Replace(s)
	return dropSpacesAroundGlottalStop(s)
}

// dropSpacesAroundGlottalStop removes a space before ʔ (unless punctuation
// precedes it) and after ʔ (unless an opening quote follows): misaki's
// `(?<![!",.:;?»—…”]) (?=ʔ)|(?<=ʔ) (?!["«“])`.
func dropSpacesAroundGlottalStop(s string) string {
	r := []rune(s)
	var b strings.Builder
	for i, c := range r {
		if c == ' ' {
			var prev, next rune
			if i > 0 {
				prev = r[i-1]
			}
			if i+1 < len(r) {
				next = r[i+1]
			}
			if next == 'ʔ' && (prev == 0 || !strings.ContainsRune(`!",.:;?»—…”`, prev)) {
				continue
			}
			if prev == 'ʔ' && (next == 0 || !strings.ContainsRune(`"«“`, next)) {
				continue
			}
		}
		b.WriteRune(c)
	}
	return b.String()
}

// Path names which NJD JaPhonemes used.
type Path string

const (
	// PathText: the NJD of the text.
	PathText Path = "text"
	// PathReading: the NJD of the reading.
	PathReading Path = "reading"
)

// JaPhonemes gives the phonemes of a Japanese text. With a reading (the
// card's kana), the text's NJD is used when it reads the same (both folded
// to hiragana), else the reading's NJD; without one, the text's. njd is the
// sidecar's njd message. An empty result is ErrNoReading.
func JaPhonemes(text, reading string, njd func(string) ([]string, error)) (string, error) {
	p, _, err := jaPhonemes(text, reading, njd)
	return p, err
}

func jaPhonemes(text, reading string, njd func(string) ([]string, error)) (string, Path, error) {
	lines, err := njd(text)
	if err != nil {
		return "", "", err
	}
	path := PathText
	if reading != "" && njdRead(lines) != lang.ToHiragana(reading) {
		path = PathReading
		if lines, err = njd(reading); err != nil {
			return "", "", err
		}
	}
	p := NJDToPhonemes(lines)
	if p == "" {
		return "", path, ErrNoReading
	}
	return p, path, nil
}
