package search

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"unicode"
)

// NoteText is the absent rule of docs/contracts/notes/README.md, the one the
// web applies: a keyed row note:<entryId> is a note when it is live, its data
// is a JSON object (or a JSON string holding one), its version is 1, the key's
// canonical positive id equals the integer entryId and its text is not blank.
// It returns the entry id and the text as stored.
func NoteText(key, data string, deleted bool) (int64, string, bool) {
	if deleted {
		return 0, "", false
	}
	rest, ok := strings.CutPrefix(key, "note:")
	if !ok || rest == "" || rest[0] == '0' {
		return 0, "", false
	}
	for _, c := range rest {
		if c < '0' || c > '9' {
			return 0, "", false
		}
	}
	id, err := strconv.ParseInt(rest, 10, 64)
	if err != nil || id <= 0 {
		return 0, "", false
	}
	raw := []byte(data)
	var s string
	if json.Unmarshal(raw, &s) == nil {
		raw = []byte(s)
	}
	var obj map[string]json.RawMessage
	if !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) || json.Unmarshal(raw, &obj) != nil {
		return 0, "", false
	}
	if n, ok := number(obj["version"]); !ok || n != 1 {
		return 0, "", false
	}
	if n, ok := number(obj["entryId"]); !ok || n != float64(id) {
		return 0, "", false
	}
	var text string
	if json.Unmarshal(obj["text"], &text) != nil || strings.TrimFunc(text, jsSpace) == "" {
		return 0, "", false
	}
	return id, text, true
}

// number reads a JSON number (never a string or another type).
func number(raw json.RawMessage) (float64, bool) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || (raw[0] != '-' && (raw[0] < '0' || raw[0] > '9')) {
		return 0, false
	}
	var n float64
	if json.Unmarshal(raw, &n) != nil {
		return 0, false
	}
	return n, true
}

// jsSpace is what JavaScript's trim removes: Unicode White_Space and the
// byte order mark.
func jsSpace(r rune) bool { return unicode.IsSpace(r) || r == '\uFEFF' }
