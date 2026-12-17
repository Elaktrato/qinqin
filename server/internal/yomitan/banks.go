package yomitan

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode/utf8"

	"qinqin/internal/pack"
)

// Tag is one row of a tag bank.
type Tag struct {
	Name, Category, Notes string
}

// Tags are the tag bank's rows by name.
type Tags map[string]Tag

// PartOfSpeech is the tag category whose definition tags are a sense's
// part of speech.
const PartOfSpeech = "partOfSpeech"

// Term is the sense one term row gives (docs/contracts/yomitan/README.md,
// "Term rows").
type Term struct {
	Expression string            `json:"expression"`
	Reading    string            `json:"reading"`
	POS        []string          `json:"pos"`
	Tags       []string          `json:"tags"`
	Glosses    []string          `json:"glosses"`
	Rich       [][]Node          `json:"rich"`
	TagNotes   map[string]string `json:"tagNotes"`
}

// Info is one line of a kanji sense's rich.info: key onyomi, kunyomi,
// stat (with its name and label) or freq.
type Info struct {
	Key   string `json:"key"`
	Name  string `json:"name,omitempty"`
	Label string `json:"label,omitempty"`
	Value string `json:"value"`
}

// Kanji is the sense one kanji row gives.
type Kanji struct {
	Character string   `json:"character"`
	Glosses   []string `json:"glosses"`
	Tags      []string `json:"tags"`
	Info      []Info   `json:"info"`
}

func rowError(what string) error {
	return fmt.Errorf("%w: %s", pack.ErrInvalidPack, what)
}

// cellString decodes a string or null cell.
func cellString(raw json.RawMessage) (string, bool) {
	raw = bytes.TrimSpace(raw)
	if bytes.Equal(raw, []byte("null")) {
		return "", true
	}
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return "", false
	}
	return s, true
}

func fields(s string) []string { return strings.Fields(s) }

// ParseTerm reads one term row of a dictionary of format format (1 and 2
// share the v1 row). ok is false for a row that gives no sense.
func ParseTerm(row json.RawMessage, format int, tags Tags, isImage func(string) bool) (Term, bool, error) {
	var cells []json.RawMessage
	if t := bytes.TrimSpace(row); len(t) == 0 || t[0] != '[' || json.Unmarshal(row, &cells) != nil {
		return Term{}, false, rowError("the row is not a list")
	}
	minCells := 6
	if format < 3 {
		minCells = 5
	}
	if len(cells) < minCells {
		return Term{}, false, rowError(fmt.Sprintf("the row has %d cells, at least %d expected", len(cells), minCells))
	}
	expression, ok := cellString(cells[0])
	if expression = strings.TrimSpace(cleanText(expression)); !ok || expression == "" {
		return Term{}, false, rowError("the expression must be a non-empty string")
	}
	reading, ok := cellString(cells[1])
	if !ok {
		return Term{}, false, rowError("the reading must be a string")
	}
	if reading = strings.TrimSpace(cleanText(reading)); reading == "" {
		reading = expression
	}
	defTags, ok := cellString(cells[2])
	if !ok {
		return Term{}, false, rowError("the definition tags must be a string")
	}
	var items []json.RawMessage
	var termTags string
	if format >= 3 {
		if t := bytes.TrimSpace(cells[5]); len(t) == 0 || t[0] != '[' || json.Unmarshal(cells[5], &items) != nil {
			return Term{}, false, rowError("the glossary must be a list")
		}
		if len(cells) > 7 {
			if termTags, ok = cellString(cells[7]); !ok {
				return Term{}, false, rowError("the term tags must be a string")
			}
		}
	} else {
		items = cells[5:]
	}

	t := Term{Expression: expression, Reading: reading, POS: []string{}, Tags: []string{}, Glosses: []string{}, TagNotes: map[string]string{}}
	note := func(name string) {
		if tg, ok := tags[name]; ok && tg.Notes != "" {
			t.TagNotes[name] = tg.Notes
		}
	}
	for _, name := range fields(defTags) {
		if tags[name].Category == PartOfSpeech {
			t.POS = append(t.POS, name)
		} else {
			t.Tags = append(t.Tags, name)
		}
		note(name)
	}
	for _, name := range fields(termTags) {
		t.Tags = append(t.Tags, name)
		note(name)
	}
	var rich [][]Node
	anyRich := false
	if len(items) > MaxGlosses {
		items = items[:MaxGlosses]
	}
	for _, it := range items {
		text, nodes := gloss(it, isImage)
		if text == "" {
			continue
		}
		if !hasElement(nodes) {
			nodes = nil
		} else {
			anyRich = true
		}
		t.Glosses = append(t.Glosses, text)
		rich = append(rich, nodes)
	}
	if anyRich {
		t.Rich = rich
	}
	return t, len(t.Glosses) > 0, nil
}

func hasElement(nodes []Node) bool {
	for _, n := range nodes {
		if n.Tag != "" {
			return true
		}
	}
	return false
}

// gloss is the plain text and rich tree of one glossary item; "" for an
// item that gives no gloss.
func gloss(raw json.RawMessage, isImage func(string) bool) (string, []Node) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return "", nil
	}
	switch raw[0] {
	case '"':
		var s string
		if json.Unmarshal(raw, &s) != nil {
			return "", nil
		}
		return textGloss(s)
	case '{':
	default:
		return "", nil // a deinflection [term, [rules]], or not an item
	}
	var item struct {
		Type    string          `json:"type"`
		Text    string          `json:"text"`
		Content json.RawMessage `json:"content"`
	}
	if json.Unmarshal(raw, &item) != nil {
		return "", nil
	}
	switch item.Type {
	case "text":
		return textGloss(item.Text)
	case "structured-content":
		nodes := Sanitize(item.Content, isImage)
		return PlainText(nodes), nodes
	case "image":
		var e rawElement
		if json.Unmarshal(raw, &e) != nil {
			return "", nil
		}
		text := firstNonEmpty(shortText(str(e.Description)), shortText(str(e.Title)), shortText(str(e.Alt)))
		if text == "" {
			return "", nil
		}
		e.Tag = "img"
		s := &sanitizer{isImage: isImage}
		return text, s.image(e)
	}
	return "", nil
}

// maxTextLines caps the lines a text gloss keeps apart in rich; the rest
// joins the last line.
const maxTextLines = 200

// textGloss is the plain text of a text item (one line) and, when the text
// has more than one non-empty line, its lines with br between them: the
// line breaks of a plain-text dictionary separate its headword line and
// numbered senses.
func textGloss(t string) (string, []Node) {
	t = cleanText(strings.ReplaceAll(t, "\r", ""))
	plain := strings.Join(strings.Fields(t), " ")
	if plain == "" {
		return "", nil
	}
	var lines []string
	for _, l := range strings.Split(t, "\n") {
		if l = strings.Join(strings.Fields(l), " "); l != "" {
			lines = append(lines, l)
		}
	}
	if len(lines) < 2 {
		return plain, nil
	}
	if len(lines) > maxTextLines {
		lines = append(lines[:maxTextLines-1], strings.Join(lines[maxTextLines-1:], " "))
	}
	nodes := make([]Node, 0, 2*len(lines)-1)
	for i, l := range lines {
		if i > 0 {
			nodes = append(nodes, Node{Tag: "br"})
		}
		nodes = append(nodes, Node{Text: l})
	}
	return plain, nodes
}

// ParseKanji reads one kanji row; freq is the character's kanji_meta
// frequency ("" none).
func ParseKanji(row json.RawMessage, format int, tags Tags, freq string) (Kanji, error) {
	var cells []json.RawMessage
	if t := bytes.TrimSpace(row); len(t) == 0 || t[0] != '[' || json.Unmarshal(row, &cells) != nil {
		return Kanji{}, rowError("the row is not a list")
	}
	if len(cells) < 4 || (format >= 3 && len(cells) < 5) {
		return Kanji{}, rowError(fmt.Sprintf("the row has %d cells, too few", len(cells)))
	}
	char, ok := cellString(cells[0])
	if char = strings.TrimSpace(char); !ok || utf8.RuneCountInString(char) != 1 {
		return Kanji{}, rowError("the character must be one character")
	}
	strs := make([]string, 3)
	for i := 1; i <= 3; i++ {
		if strs[i-1], ok = cellString(cells[i]); !ok {
			return Kanji{}, rowError("the readings and tags must be strings")
		}
	}
	k := Kanji{Character: char, Glosses: []string{}, Tags: fields(strs[2]), Info: []Info{}}
	if k.Tags == nil {
		k.Tags = []string{}
	}
	var meanings []json.RawMessage
	stats := map[string]json.RawMessage{}
	if format >= 3 {
		if json.Unmarshal(cells[4], &meanings) != nil {
			return Kanji{}, rowError("the meanings must be a list")
		}
		if len(cells) > 5 && !bytes.Equal(bytes.TrimSpace(cells[5]), []byte("null")) {
			if json.Unmarshal(cells[5], &stats) != nil {
				return Kanji{}, rowError("the stats must be an object")
			}
		}
	} else {
		meanings = cells[4:]
	}
	for _, m := range meanings {
		if s, ok := cellString(m); ok {
			if s = strings.TrimSpace(cleanText(s)); s != "" {
				k.Glosses = append(k.Glosses, s)
			}
		}
	}
	if on := fields(cleanText(strs[0])); len(on) > 0 {
		k.Info = append(k.Info, Info{Key: "onyomi", Value: strings.Join(on, ", ")})
	}
	if kun := fields(cleanText(strs[1])); len(kun) > 0 {
		k.Info = append(k.Info, Info{Key: "kunyomi", Value: strings.Join(kun, ", ")})
	}
	keys := make([]string, 0, len(stats))
	for key := range stats {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		v := scalar(stats[key])
		if v == "" {
			continue
		}
		label := key
		if n := tags[key].Notes; n != "" {
			label = n
		}
		k.Info = append(k.Info, Info{Key: "stat", Name: shortText(key), Label: shortText(label), Value: shortText(v)})
	}
	if freq != "" {
		k.Info = append(k.Info, Info{Key: "freq", Value: freq})
	}
	return k, nil
}

// scalar is a string or number cell as text ("" otherwise).
func scalar(raw json.RawMessage) string {
	if s, ok := cellString(raw); ok {
		return strings.TrimSpace(s)
	}
	var n json.Number
	if json.Unmarshal(raw, &n) == nil {
		return n.String()
	}
	return ""
}

// frequencyText is a meta row's freq data as text: its displayValue, else
// its value (a number, a numeric string, {value, displayValue}, or
// {reading, frequency: any of those}).
func frequencyText(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) > 0 && raw[0] == '{' {
		var obj struct {
			Value        json.RawMessage `json:"value"`
			DisplayValue string          `json:"displayValue"`
			Frequency    json.RawMessage `json:"frequency"`
		}
		if json.Unmarshal(raw, &obj) != nil {
			return ""
		}
		if obj.Frequency != nil {
			return frequencyText(obj.Frequency)
		}
		if d := strings.TrimSpace(obj.DisplayValue); d != "" {
			return shortText(d)
		}
		return scalar(obj.Value)
	}
	return scalar(raw)
}

// MaxRowBytes caps one row of a bank: the decoder holds a whole row, and
// parsing it costs a multiple of its size, so a bank of one huge row must
// not reach the parser. MaxGlosses caps the glossary items read from a row.
const (
	MaxRowBytes int64 = 2 << 20
	MaxGlosses        = 256
	// rowSlack is what the decoder may read ahead of a row's end.
	rowSlack int64 = 64 << 10
)

var errRowTooLarge = errors.New("yomitan: row too large")

// rowReader fails a read that would go past ceiling, the input offset at
// which the row being decoded is too large.
type rowReader struct {
	r       io.Reader
	read    int64
	ceiling int64
}

func (r *rowReader) Read(p []byte) (int, error) {
	if r.ceiling > 0 {
		room := r.ceiling - r.read
		if room <= 0 {
			return 0, errRowTooLarge
		}
		if int64(len(p)) > room {
			p = p[:room]
		}
	}
	n, err := r.r.Read(p)
	r.read += int64(n)
	return n, err
}

// eachRow streams the rows of the JSON array bank name.
func (s *Source) eachRow(name string, limit int64, fn func(i int, row json.RawMessage) error) error {
	f, err := s.Open(name, limit)
	if err != nil {
		return err
	}
	defer f.Close()
	rr := &rowReader{r: f}
	dec := json.NewDecoder(rr)
	tok, err := dec.Token()
	if err != nil {
		return fmt.Errorf("%w: %s: %v", pack.ErrInvalidPack, name, err)
	}
	if tok != json.Delim('[') {
		return fmt.Errorf("%w: %s is not a JSON list of rows", pack.ErrInvalidPack, name)
	}
	for i := 0; dec.More(); i++ {
		var row json.RawMessage
		rr.ceiling = dec.InputOffset() + MaxRowBytes + rowSlack
		if err := dec.Decode(&row); err != nil {
			if errors.Is(err, errRowTooLarge) {
				return fmt.Errorf("%w: %s row %d is larger than %d bytes", pack.ErrInvalidPack, name, i, MaxRowBytes)
			}
			return fmt.Errorf("%w: %s row %d: %v", pack.ErrInvalidPack, name, i, err)
		}
		if int64(len(row)) > MaxRowBytes {
			return fmt.Errorf("%w: %s row %d is larger than %d bytes", pack.ErrInvalidPack, name, i, MaxRowBytes)
		}
		if err := fn(i, row); err != nil {
			return fmt.Errorf("%s row %d: %w", name, i, err)
		}
	}
	if _, err := dec.Token(); err != nil {
		return fmt.Errorf("%w: %s: %v", pack.ErrInvalidPack, name, err)
	}
	return nil
}

// ReadTags reads every tag bank.
func (s *Source) ReadTags() (Tags, error) {
	tags := Tags{}
	for _, name := range s.Banks("tag") {
		err := s.eachRow(name, MaxSmallBytes, func(_ int, row json.RawMessage) error {
			var cells []json.RawMessage
			if json.Unmarshal(row, &cells) != nil || len(cells) < 1 {
				return rowError("a tag row must be a list")
			}
			tag, ok := cellString(cells[0])
			if !ok || strings.TrimSpace(tag) == "" {
				return rowError("a tag needs a name")
			}
			tg := Tag{Name: tag}
			if len(cells) > 1 {
				tg.Category, _ = cellString(cells[1])
			}
			if len(cells) > 3 {
				tg.Notes, _ = cellString(cells[3])
				tg.Notes = shortText(tg.Notes)
			}
			if _, seen := tags[tag]; !seen {
				tags[tag] = tg
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return tags, nil
}

// KanjiFrequencies reads the kanji_meta freq rows: the first per character.
func (s *Source) KanjiFrequencies() (map[string]string, error) {
	out := map[string]string{}
	for _, name := range s.Banks("kanji_meta") {
		err := s.eachRow(name, MaxBankBytes, func(_ int, row json.RawMessage) error {
			var cells []json.RawMessage
			if json.Unmarshal(row, &cells) != nil || len(cells) != 3 {
				return rowError("want [kanji, type, data]")
			}
			char, _ := cellString(cells[0])
			kind, _ := cellString(cells[1])
			if kind != "freq" || char == "" {
				return nil
			}
			if _, seen := out[char]; !seen {
				if v := frequencyText(cells[2]); v != "" {
					out[char] = v
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// MetaCounts counts the term_meta rows by type: freq, pitch, and others.
func (s *Source) MetaCounts() (freq, pitch, other int, err error) {
	for _, name := range s.Banks("term_meta") {
		err = s.eachRow(name, MaxBankBytes, func(_ int, row json.RawMessage) error {
			var cells []json.RawMessage
			if json.Unmarshal(row, &cells) != nil || len(cells) != 3 {
				return rowError("want [term, type, data]")
			}
			kind, _ := cellString(cells[1])
			switch kind {
			case "freq":
				freq++
			case "pitch":
				pitch++
			default:
				other++
			}
			return nil
		})
		if err != nil {
			return 0, 0, 0, err
		}
	}
	return freq, pitch, other, nil
}

// HasDictionaryBanks reports whether the dictionary has term or kanji banks.
func (s *Source) HasDictionaryBanks() bool {
	return len(s.Banks("term")) > 0 || len(s.Banks("kanji")) > 0
}

// BankCount is the number of term and kanji banks: the import's progress
// total.
func (s *Source) BankCount() int { return len(s.Banks("term")) + len(s.Banks("kanji")) }

// EachTerm streams every term row of the term banks in order; fn gets the
// rows that give a sense. More than MaxTermRows rows refuse the pack.
func (s *Source) EachTerm(format int, tags Tags, isImage func(string) bool, done func(bank string), fn func(t Term) error) error {
	rows := 0
	for _, name := range s.Banks("term") {
		err := s.eachRow(name, MaxBankBytes, func(_ int, row json.RawMessage) error {
			if rows++; rows > MaxTermRows {
				return rowError(fmt.Sprintf("more than %d term rows", MaxTermRows))
			}
			t, ok, err := ParseTerm(row, format, tags, isImage)
			if err != nil || !ok {
				return err
			}
			return fn(t)
		})
		if err != nil {
			return err
		}
		if done != nil {
			done(name)
		}
	}
	return nil
}

// EachKanji streams every kanji row of the kanji banks in order.
func (s *Source) EachKanji(format int, tags Tags, freqs map[string]string, done func(bank string), fn func(k Kanji) error) error {
	for _, name := range s.Banks("kanji") {
		err := s.eachRow(name, MaxBankBytes, func(_ int, row json.RawMessage) error {
			var char string
			var cells []json.RawMessage
			if json.Unmarshal(row, &cells) == nil && len(cells) > 0 {
				char, _ = cellString(cells[0])
			}
			k, err := ParseKanji(row, format, tags, freqs[strings.TrimSpace(char)])
			if err != nil {
				return err
			}
			return fn(k)
		})
		if err != nil {
			return err
		}
		if done != nil {
			done(name)
		}
	}
	return nil
}
