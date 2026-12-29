package ankiimport

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"
)

// textHeader is what the '#' lines of Anki's plain-text export say.
type textHeader struct {
	sep                     rune
	html                    bool
	columns                 []string
	deck                    string
	tags                    []string
	deckCol, tagsCol, guidC int // 0-based, -1 none
	notetypeCol             int
}

var separators = map[string]rune{"tab": '\t', "comma": ',', "semicolon": ';', "space": ' ', "pipe": '|', "colon": ':'}

// headerNames are the names that make a first row a header (besides the
// written and reading names): a meaning column and qinqin's own columns.
// One of them, or of the English, Chinese and Japanese written and reading
// names, is enough.
var headerNames = []string{"meaning", "meanings", "back", "english", "definition", "translation", "tags", "deck", "decks", "guid"}

// localNames are names in German, Croatian, Spanish, French, Italian,
// Portuguese, Russian, Korean, Lithuanian and Malay, by language: meaning words, language names and the written and reading names text.go
// added for them ("" for a name of every language). Many are everyday words
// a deck may start with ("Wort", "Deutsch", "makna") or pair as a note
// ("слово;Wort", "Deutsch;German"), so they make a header only when the
// first row has two non-empty cells or more, each a name of one same language.
var localNames = map[string][]string{
	"de": {"vorderseite", "rückseite", "wort", "begriff", "vokabel", "bedeutung", "übersetzung", "aussprache", "deutsch",
		"englisch", "kroatisch", "spanisch", "französisch", "italienisch", "portugiesisch", "russisch", "koreanisch",
		"litauisch", "malaiisch"},
	"en": {"german", "croatian", "spanish", "french", "italian", "portuguese", "russian", "korean", "lithuanian", "malay"},
	"hr": {"riječ", "značenje", "prijevod", "izgovor", "hrvatski"},
	"es": {"palabra", "significado", "traducción", "pronunciación", "español"},
	"fr": {"mot", "sens", "signification", "traduction", "prononciation", "français"},
	"it": {"parola", "significato", "traduzione", "pronuncia", "italiano"},
	"pt": {"palavra", "significado", "tradução", "pronúncia", "português"},
	"ru": {"слово", "значение", "перевод", "произношение", "русский"},
	"ko": {"단어", "뜻", "의미", "발음", "한국어"},
	"lt": {"žodis", "reikšmė", "vertimas", "tarimas", "lietuvių"},
	"ms": {"perkataan", "makna", "maksud", "terjemahan", "sebutan", "melayu"},
	"":   {"ipa"},
}

// localLanguages are the languages of a local name (nil: not one; every
// language for a name of every language).
func localLanguages(k string) map[string]bool {
	var out map[string]bool
	for code, names := range localNames {
		if slices.Contains(names, k) {
			if out == nil {
				out = map[string]bool{}
			}
			if code == "" {
				for c := range localNames {
					out[c] = true
				}
			}
			out[code] = true
		}
	}
	return out
}

// ReadText reads a text file (csv.json): Anki's "Notes in Plain Text"
// export with its '#' headers (separator, html, columns, deck, tags and the
// deck, tags, guid and notetype columns), or any CSV or TSV whose separator
// is sniffed from its first line and whose first row is a header when it
// names a known field. Every row is one note of one note type ("csv") with
// one new card; invalid UTF-8 is replaced.
func ReadText(r io.Reader) (*Collection, error) {
	br := bufio.NewReaderSize(r, 64<<10)
	if b, err := br.Peek(3); err == nil && bytes.Equal(b, []byte("\xef\xbb\xbf")) {
		_, _ = br.Discard(3) // the three bytes Peek just read
	}
	h := textHeader{deckCol: -1, tagsCol: -1, guidC: -1, notetypeCol: -1}
	for {
		b, _ := br.Peek(1)
		if len(b) == 0 || b[0] != '#' {
			break
		}
		line, err := readLine(br)
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, unreadable("The file could not be read.", err)
		}
		h.read(line)
		if err != nil {
			break
		}
	}
	if h.sep == 0 {
		first, _ := br.Peek(64 << 10)
		if i := bytes.IndexByte(first, '\n'); i >= 0 {
			first = first[:i]
		}
		switch {
		case bytes.IndexByte(first, '\t') >= 0:
			h.sep = '\t'
		case bytes.Count(first, []byte(";")) > bytes.Count(first, []byte(",")):
			h.sep = ';'
		default:
			h.sep = ','
		}
	}
	cr := csv.NewReader(br)
	cr.Comma, cr.LazyQuotes, cr.FieldsPerRecord = h.sep, true, -1
	var records [][]string
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, unreadable("The file is not a readable CSV or text export.", err)
		}
		if len(rec) > MaxColumns+4 {
			return nil, tooLarge("A row has more than " + strconv.Itoa(MaxColumns) + " columns.")
		}
		blank := true
		for i, c := range rec {
			rec[i] = strings.ToValidUTF8(c, "\ufffd")
			if strings.TrimSpace(c) != "" {
				blank = false
			}
		}
		if blank {
			continue
		}
		if len(records) > MaxNotes {
			return nil, tooLarge("The file has more than " + strconv.Itoa(MaxNotes) + " notes; import it in parts.")
		}
		records = append(records, rec)
	}
	names := h.columns
	if names == nil && len(records) > 0 && isHeaderRow(records[0]) {
		names = records[0]
		records = records[1:]
		for i, n := range names {
			switch fieldKey(n) {
			case "deck", "decks":
				h.deckCol = i
			case "tags":
				h.tagsCol = i
			case "guid":
				h.guidC = i
			}
		}
	}
	if len(records) > MaxNotes {
		return nil, tooLarge("The file has more than " + strconv.Itoa(MaxNotes) + " notes; import it in parts.")
	}
	width := len(names)
	if names == nil {
		for _, rec := range records {
			width = max(width, len(rec))
		}
	}
	special := func(i int) bool { return i == h.deckCol || i == h.tagsCol || i == h.guidC || i == h.notetypeCol }
	var keep []int
	var fields []string
	for i := range width {
		if special(i) {
			continue
		}
		keep = append(keep, i)
		if names != nil {
			fields = append(fields, strings.TrimSpace(names[i]))
		} else {
			fields = append(fields, "Field "+strconv.Itoa(len(keep)))
		}
	}
	if len(fields) > MaxColumns {
		return nil, tooLarge("A row has more than " + strconv.Itoa(MaxColumns) + " columns.")
	}
	col := &Collection{Format: FormatCSV, HTML: h.html, Decks: map[int64]string{}}
	col.NoteTypes = []NoteType{{ID: "csv", Name: "CSV", Fields: fields}}
	deckIDs := map[string]int64{}
	cell := func(rec []string, i int) string {
		if i < 0 || i >= len(rec) {
			return ""
		}
		return rec[i]
	}
	for _, rec := range records {
		n := Note{Fields: make([]string, len(keep))}
		size := 0
		for j, i := range keep {
			n.Fields[j] = cell(rec, i)
			size += len(n.Fields[j])
		}
		if size > MaxFieldsBytes {
			continue
		}
		deck := h.deck
		if h.deckCol >= 0 {
			deck = strings.TrimSpace(cell(rec, h.deckCol))
			if h.deckCol < len(names) && fieldKey(names[h.deckCol]) == "decks" {
				deck, _, _ = strings.Cut(deck, ";")
				deck = strings.TrimSpace(deck)
			}
		}
		var did int64
		if deck != "" {
			if did = deckIDs[deck]; did == 0 {
				if len(deckIDs) >= MaxDecks {
					return nil, tooLarge("The file has more than " + strconv.Itoa(MaxDecks) + " decks.")
				}
				did = int64(len(deckIDs) + 1)
				deckIDs[deck] = did
				col.Decks[did] = deck
			}
		}
		n.Tags = append(slices.Clone(h.tags), strings.Fields(cell(rec, h.tagsCol))...)
		n.GUID = strings.TrimSpace(cell(rec, h.guidC))
		n.Cards = []Card{{DeckID: did, New: true}}
		col.Notes = append(col.Notes, n)
	}
	if len(col.Notes) == 0 {
		return nil, errEmpty
	}
	return col, nil
}

// readLine reads one line without its end (a line over 64 KiB is cut).
func readLine(br *bufio.Reader) (string, error) {
	var b []byte
	for {
		part, isPrefix, err := br.ReadLine()
		if len(b) < 64<<10 {
			b = append(b, part...)
		}
		if err != nil {
			return string(b), err
		}
		if !isPrefix {
			return string(b), nil
		}
	}
}

func (h *textHeader) read(line string) {
	key, value, ok := strings.Cut(strings.TrimPrefix(line, "#"), ":")
	if !ok {
		return
	}
	key = strings.ToLower(strings.TrimSpace(key))
	value = strings.TrimRight(value, "\r")
	column := func() int {
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil || n < 1 || n > MaxColumns+4 {
			return -1
		}
		return n - 1
	}
	switch key {
	case "separator":
		v := strings.TrimSpace(value)
		if r, ok := separators[strings.ToLower(v)]; ok {
			h.sep = r
		} else if rs := []rune(value); len(rs) == 1 && rs[0] != '"' && rs[0] != '\n' && rs[0] != '\r' {
			h.sep = rs[0]
		}
	case "html":
		h.html = strings.EqualFold(strings.TrimSpace(value), "true")
	case "columns":
		sep := h.sep
		if sep == 0 {
			sep = '\t'
		}
		h.columns = strings.Split(value, string(sep))
		if len(h.columns) > MaxColumns+4 {
			h.columns = h.columns[:MaxColumns+4]
		}
	case "deck":
		h.deck = strings.TrimSpace(value)
	case "tags":
		h.tags = strings.Fields(value)
	case "deck column":
		h.deckCol = column()
	case "tags column":
		h.tagsCol = column()
	case "guid column":
		h.guidC = column()
	case "notetype column":
		h.notetypeCol = column()
	}
}

func isHeaderRow(rec []string) bool {
	var common map[string]bool
	cells, unknown := 0, false
	for _, c := range rec {
		k := fieldKey(c)
		if k == "" {
			continue
		}
		cells++
		langs := localLanguages(k)
		if langs == nil {
			if slices.Contains(writtenNames, k) || slices.Contains(readingNames, k) || slices.Contains(headerNames, k) ||
				k == "card_id" {
				return true
			}
			unknown = true
			continue
		}
		if common == nil {
			common = langs
			continue
		}
		for l := range common {
			if !langs[l] {
				delete(common, l)
			}
		}
	}
	return cells >= 2 && !unknown && len(common) > 0
}
