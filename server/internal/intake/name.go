package intake

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxDisplayName caps a sanitised display name in bytes.
const MaxDisplayName = 255

// DisplayName turns the file name a client sent into display metadata:
// the last path element (either separator), valid UTF-8, without control,
// format (bidi overrides and isolates, zero-width) or other invisible
// characters, trimmed, at most MaxDisplayName bytes on a character
// boundary. It is never used as a path: files on the server get names the
// server makes.
func DisplayName(name string) string {
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	name = strings.ToValidUTF8(name, "�")
	var b strings.Builder
	for _, r := range name {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == ' ' || r == ' ' {
			continue
		}
		b.WriteRune(r)
	}
	out := strings.TrimSpace(b.String())
	if len(out) > MaxDisplayName {
		cut := MaxDisplayName
		for cut > 0 && !utf8.RuneStart(out[cut]) {
			cut--
		}
		out = strings.TrimSpace(out[:cut])
	}
	return out
}

// Name limits of an archive member.
const (
	MaxMemberName  = 1024 // bytes
	MaxMemberDepth = 32   // path elements
)

// cleanMember checks one archive member name (a trailing "/" marks a
// directory) and returns it without that slash. It refuses empty names,
// NUL and other control characters, backslashes, absolute names, drive
// letters, ".", ".." and empty elements, and names over the length and
// depth limits. Names that are not UTF-8 (a legacy encoding) are kept:
// their bytes cannot express a traversal the checks above miss.
func cleanMember(name string) (string, bool) {
	if len(name) > MaxMemberName {
		return "", false
	}
	name = strings.TrimSuffix(name, "/")
	if name == "" || strings.HasPrefix(name, "/") || strings.ContainsRune(name, '\\') {
		return "", false
	}
	for i := 0; i < len(name); i++ {
		if c := name[i]; c < 0x20 || c == 0x7f {
			return "", false
		}
	}
	if len(name) >= 2 && name[1] == ':' && isLetter(name[0]) {
		return "", false
	}
	parts := strings.Split(name, "/")
	if len(parts) > MaxMemberDepth {
		return "", false
	}
	for _, p := range parts {
		if p == "" || p == "." || p == ".." {
			return "", false
		}
	}
	return name, true
}

func isLetter(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }
