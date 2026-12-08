package offlinedict

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
)

// The space a file takes in the device database once kept (#455, the catalogue's deviceBytes): an estimate the
// builder takes while it writes the lines, so a person sees what keeping a dictionary costs before switching it on.
//
// It is the measure of apps/web/src/lib/offline/deviceSize.real.test.ts, taken without a browser: each line becomes
// the record the web writes (apps/web/src/lib/offline/chunks.ts writeLines: an entry with its form texts, plain
// readings and gloss words, a sense, a link, a stroke character), each record counts as its V8 structured
// serialisation (the serializer Chromium's IndexedDB writes) plus its primary key and, for an entry, its index entries
// in IndexedDB's key encoding (a number 9 bytes, a string 1 + 2 per UTF-16 unit, an array 1 + its members). LevelDB's
// per-entry overhead and its compression are left out: it is the uncompressed payload, and the screens say "about".
// docs/contracts/offline/device-size.json pins it to the web's measure byte for byte; the real dictionaries are
// compared in deviceSize.real.test.ts. The revision is taken as 1 (the estimate is made before the revision is
// known; a revision below 64 serialises alike).

// estimateRevision is the revision the estimate writes into each record.
const estimateRevision = 1

// senseSeqPerChunk is chunks.ts SEQ_PER_CHUNK: a sense's seq is chunk index × this + its line index in the chunk.
const senseSeqPerChunk = 10_000_000

// jsObject is a JavaScript object with its properties in V8's order (integer keys ascending, then insertion order).
type jsObject struct {
	keys []string
	vals []any
}

func (o *jsObject) set(k string, v any) { o.keys, o.vals = append(o.keys, k), append(o.vals, v) }

func obj(kv ...any) *jsObject {
	o := &jsObject{}
	for i := 0; i+1 < len(kv); i += 2 {
		o.set(kv[i].(string), kv[i+1])
	}
	return o
}

// deviceEstimate adds up the device bytes of a file's lines in order. An entry's record is counted once its last
// sense is seen (its gloss words grow with each sense, also across a chunk boundary, as writeLines continues it).
type deviceEstimate struct {
	strokes bool
	dict    float64
	lang    string
	total   int64
	open    *openEntry
	bad     bool
}

type openEntry struct {
	rec   *jsObject // without glossWords
	id    float64
	index int64 // the index entries of formTexts, plains and id
	words []any
	seen  map[string]bool
}

func newDeviceEstimate(sub subject) *deviceEstimate {
	return &deviceEstimate{strokes: !sub.isDictionary(), dict: float64(sub.dictionary), lang: sub.language}
}

// entryKeyBytes is keyBytes([dict, rev, id]): an entry's primary key, also stored with each of its index entries.
const entryKeyBytes = 1 + 3*9

// add counts one line, the index-th of chunk chunk. A line it cannot read spoils the estimate (bytes reports 0)
// and never the build: the client refuses such a line anyway.
func (d *deviceEstimate) add(line []byte, chunk, index int) {
	if d.bad {
		return
	}
	if err := d.addLine(line, chunk, index); err != nil {
		d.bad = true
	}
}

var errLine = errors.New("offlinedict: a line the estimate cannot read")

func (d *deviceEstimate) addLine(line []byte, chunk, index int) error {
	dec := json.NewDecoder(bytes.NewReader(line))
	dec.UseNumber()
	v, err := decodeJS(dec)
	if err != nil {
		return err
	}
	a, ok := v.([]any)
	if !ok || len(a) == 0 {
		return errLine
	}
	rev := float64(estimateRevision)
	switch a[0] {
	case "e":
		if len(a) != 8 {
			return errLine
		}
		d.flush()
		forms, okF := a[6].([]any)
		readings, okR := a[7].([]any)
		id, okI := a[1].(float64)
		if !okF || !okR || !okI {
			return errLine
		}
		e := &openEntry{id: id, seen: map[string]bool{}, words: []any{}}
		var formRecs, readingRecs, texts, plains []any
		have := map[string]bool{}
		for _, f := range forms {
			fa, ok := f.([]any)
			if !ok || len(fa) != 3 {
				return errLine
			}
			formRecs = append(formRecs, obj("text", fa[0], "flags", fa[1], "pri", fa[2]))
			if t, ok := fa[0].(string); ok && !have[t] {
				have[t] = true
				texts = append(texts, t)
				e.index += keyBytes(t) + entryKeyBytes
			}
		}
		have = map[string]bool{}
		for _, r := range readings {
			ra, ok := r.([]any)
			if !ok || len(ra) != 5 {
				return errLine
			}
			readingRecs = append(readingRecs, obj("type", ra[0], "value", ra[1], "plain", ra[2], "flags", ra[3], "pri", ra[4]))
			if p, ok := ra[2].(string); ok && p != "" && !have[p] {
				have[p] = true
				plains = append(plains, p)
				e.index += keyBytes(p) + entryKeyBytes
			}
		}
		e.index += 9 + entryKeyBytes // the id index
		e.rec = obj("dict", d.dict, "rev", rev, "id", id, "kind", a[2], "pri", a[3], "uk", a[4], "attrs", a[5],
			"forms", orEmpty(formRecs), "readings", orEmpty(readingRecs), "formTexts", orEmpty(texts), "plains", orEmpty(plains))
		d.open = e
	case "s":
		if len(a) != 8 {
			return errLine
		}
		seq := float64(chunk*senseSeqPerChunk + index)
		rec := obj("dict", d.dict, "rev", rev, "entryId", a[1], "ord", a[2], "seq", seq, "pos", a[3], "tags", a[4], "glosses", a[5],
			"xrefs", a[6], "rich", a[7])
		d.total += serializedSize(rec) + 1 + 5*9
		glosses, ok := a[5].([]any)
		if !ok {
			return errLine
		}
		if d.open != nil {
			for _, g := range glosses {
				s, _ := g.(string)
				for _, w := range glossWords(s) {
					if !d.open.seen[w] {
						d.open.seen[w] = true
						d.open.words = append(d.open.words, w)
						d.open.index += keyBytes(w) + entryKeyBytes
					}
				}
			}
		}
	case "l":
		if len(a) != 4 {
			return errLine
		}
		rec := obj("dict", d.dict, "rev", rev, "fromId", a[1], "toId", a[2], "type", a[3])
		d.total += serializedSize(rec) + keyBytes([]any{d.dict, rev, a[1], a[2], a[3]})
	case "k":
		if len(a) != 3 {
			return errLine
		}
		rec := obj("lang", d.lang, "rev", rev, "char", a[1], "data", a[2])
		d.total += serializedSize(rec) + keyBytes([]any{d.lang, rev, a[1]})
	default:
		return errLine
	}
	return nil
}

func orEmpty(l []any) []any {
	if l == nil {
		return []any{}
	}
	return l
}

// flush counts the open entry.
func (d *deviceEstimate) flush() {
	if d.open == nil {
		return
	}
	d.open.rec.set("glossWords", d.open.words)
	d.total += serializedSize(d.open.rec) + entryKeyBytes + d.open.index
	d.open = nil
}

// bytes ends the estimate: the device bytes of every line added, or 0 when a line could not be read.
func (d *deviceEstimate) bytes() int64 {
	d.flush()
	if d.bad {
		return 0
	}
	return d.total
}

// glossWords is chunks.ts glossWords for one gloss: the lower-case words (letters and digits of any script).
func glossWords(g string) []string {
	return strings.FieldsFunc(strings.ToLower(g), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
}

// decodeJS decodes one JSON value as JSON.parse does: numbers as float64, objects as jsObject in V8's property order.
func decodeJS(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '[':
			out := []any{}
			for dec.More() {
				v, err := decodeJS(dec)
				if err != nil {
					return nil, err
				}
				out = append(out, v)
			}
			_, err := dec.Token()
			return out, err
		case '{':
			o := &jsObject{}
			at := map[string]int{}
			for dec.More() {
				k, err := dec.Token()
				if err != nil {
					return nil, err
				}
				key, _ := k.(string)
				v, err := decodeJS(dec)
				if err != nil {
					return nil, err
				}
				if i, dup := at[key]; dup {
					o.vals[i] = v // JSON.parse: the last value, at the first key's place
					continue
				}
				at[key] = len(o.keys)
				o.set(key, v)
			}
			_, err := dec.Token()
			return v8Order(o), err
		}
		return nil, io.ErrUnexpectedEOF
	case json.Number:
		return t.Float64()
	default:
		return t, nil // string, bool or nil
	}
}

// arrayIndex reports whether k is an array index (a canonical decimal below 2^32 - 1): V8 lists such keys first.
func arrayIndex(k string) (uint64, bool) {
	n, err := strconv.ParseUint(k, 10, 32)
	if err != nil || n == math.MaxUint32 || strconv.FormatUint(n, 10) != k {
		return 0, false
	}
	return n, true
}

func v8Order(o *jsObject) *jsObject {
	type kv struct {
		k string
		v any
		n uint64
	}
	var idx, rest []kv
	for i, k := range o.keys {
		if n, ok := arrayIndex(k); ok {
			idx = append(idx, kv{k, o.vals[i], n})
		} else {
			rest = append(rest, kv{k, o.vals[i], 0})
		}
	}
	if len(idx) == 0 {
		return o
	}
	slices.SortFunc(idx, func(a, b kv) int { return int(int64(a.n) - int64(b.n)) })
	out := &jsObject{}
	for _, p := range append(idx, rest...) {
		out.set(p.k, p.v)
	}
	return out
}

// keyBytes is a key's size in IndexedDB's key encoding, as deviceSize.real.test.ts counts it.
func keyBytes(k any) int64 {
	switch x := k.(type) {
	case float64:
		return 9
	case string:
		return 1 + 2*utf16Len(x)
	case []any:
		n := int64(1)
		for _, m := range x {
			n += keyBytes(m)
		}
		return n
	}
	return 0
}

func utf16Len(s string) int64 {
	var n int64
	for _, r := range s {
		n += int64(utf16.RuneLen(r))
	}
	return n
}

// serializedSize is the length of node:v8 serialize(v) (V8's ValueSerializer, format 15): the header, then the value.
func serializedSize(v any) int64 {
	s := v8Size{n: 2}
	s.value(v)
	return s.n
}

type v8Size struct{ n int64 }

func varintLen(u uint64) int64 {
	n := int64(1)
	for u >= 0x80 {
		u >>= 7
		n++
	}
	return n
}

func (s *v8Size) value(v any) {
	switch x := v.(type) {
	case nil, bool:
		s.n++ // null, true, false: a tag
	case float64:
		s.number(x)
	case string:
		s.str(x)
	case []any: // a dense array: 'A' length, the elements, '$' 0 length
		s.n += 1 + varintLen(uint64(len(x)))
		for _, e := range x {
			s.value(e)
		}
		s.n += 2 + varintLen(uint64(len(x)))
	case *jsObject: // 'o', each key and value, '{' count
		s.n++
		for i, k := range x.keys {
			if n, ok := arrayIndex(k); ok {
				s.number(float64(n))
			} else {
				s.str(k)
			}
			s.value(x.vals[i])
		}
		s.n += 1 + varintLen(uint64(len(x.keys)))
	}
}

// number: a small integer (a Smi: 32 bits in Node) is 'I' and its zigzag varint, anything else 'N' and 8 bytes.
func (s *v8Size) number(f float64) {
	if f == math.Trunc(f) && f >= math.MinInt32 && f <= math.MaxInt32 && !(f == 0 && math.Signbit(f)) {
		i := int32(f)
		s.n += 1 + varintLen(uint64(uint32((i<<1)^(i>>31))))
		return
	}
	s.n += 9
}

// str: a string of Latin-1 characters only is one byte per character, any other two per UTF-16 unit, after a
// padding tag when the characters would start at an odd offset.
func (s *v8Size) str(x string) {
	oneByte := true
	for _, r := range x {
		if r > 0xFF {
			oneByte = false
			break
		}
	}
	units := utf16Len(x)
	if oneByte {
		s.n += 1 + varintLen(uint64(units)) + units
		return
	}
	bl := 2 * units
	if (s.n+1+varintLen(uint64(bl)))&1 == 1 {
		s.n++
	}
	s.n += 1 + varintLen(uint64(bl)) + bl
}
