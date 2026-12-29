package main

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strings"

	"qinqin/internal/sayings"
	"qinqin/tools/internal/packkit"
)

const (
	enWiktURL = "https://en.wiktionary.org"
	kaikkiURL = "https://kaikki.org/dictionary/"
)

// minSayings is the fewest sayings a pack is written with: fewer means the
// wrong extract (or a change of its format). A variable for the tests.
var minSayings = 10

// languageNames are the languages a pack may be built for, by code, with
// the English name kaikki.org files their extract under.
var languageNames = map[string]string{
	"zh": "Chinese", "ja": "Japanese", "ko": "Korean", "de": "German", "es": "Spanish", "pt": "Portuguese",
	"ru": "Russian", "lt": "Lithuanian", "ms": "Malay", "en": "English", "fr": "French", "it": "Italian",
}

// kindWords name a language's sayings in the pack's name and notice.
var kindWords = map[string]string{
	"zh": "chengyu and proverbs", "ja": "yojijukugo, proverbs and idioms",
}

func languageList() string {
	return strings.Join(slices.Sorted(maps.Keys(languageNames)), ", ")
}

func manifestFor(language, version string) packkit.Manifest {
	name := languageNames[language]
	extract := kaikkiURL + name + "/"
	what := cmpOr(kindWords[language], "proverbs and idioms")
	return packkit.Manifest{
		ID: language + "-sayings", Name: name + " sayings (Wiktionary)", Version: version, Type: sayings.Type,
		Language: language, License: "CC BY-SA 4.0", Format: sayings.Format,
		Attribution: "English Wiktionary contributors (" + enWiktURL + "), extracted by wiktextract via kaikki.org (" + extract + ")",
		Notice: name + " " + what + " with their meanings, literal meanings, examples and origins, from the " + name +
			" entries of [English Wiktionary](" + enWiktURL + "), written by Wiktionary's contributors, from the [kaikki.org](" +
			extract + ") extract of " + version + ", shared under [CC BY-SA 4.0](" + packkit.BySA4URI + "). qinqin picked " +
			"and ordered them with a program; the result may contain errors. This derived data is shared under the same licence.",
	}
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// inputLine is the extract a build read: its file name, size and SHA-256.
type inputLine struct {
	path   string
	size   int64
	sha256 string
}

func attributionText(m packkit.Manifest, name string, in inputLine, n int) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "# %s\n\n%s\n\n", m.Name, m.Notice)
	fmt.Fprintf(&b, "- Source: kaikki.org's extract of English Wiktionary's %s entries (%s%s/), file %s, %d bytes, SHA-256 %s.\n",
		name, kaikkiURL, name, in.path, in.size, in.sha256)
	fmt.Fprintf(&b, "- Built by `go run ./tools/sayingpacks build --language %s` (server/tools/sayingpacks): %d sayings.\n", m.Language, n)
	b.WriteString("- Licence: CC BY-SA 4.0 (LICENSE). Each saying's authors are listed in the history of its Wiktionary page.\n")
	return b.Bytes()
}

func reportText(m packkit.Manifest, name string, ex *extraction, list []sayings.Saying, in inputLine) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "# %s: build report\n\n", m.ID)
	fmt.Fprintf(&b, "- extract: %s (%d bytes, SHA-256 %s), %d lines, %d %s entries\n", in.path, in.size, in.sha256, ex.lines, ex.entries, name)
	b.WriteString(packkit.BadLinesLine("the extract", ex.badLines))
	fmt.Fprintf(&b, "- sayings kept: %d (", len(list))
	first := true
	for _, k := range sayings.Kinds {
		if ex.byKind[k] == 0 {
			continue
		}
		if !first {
			b.WriteString(", ")
		}
		first = false
		fmt.Fprintf(&b, "%s %d, %d with a literal meaning", k, ex.byKind[k], ex.literal[k])
	}
	fmt.Fprintf(&b, "), %d with an example\n\n## The first 25\n\n", ex.examples)
	for _, s := range list[:min(25, len(list))] {
		fmt.Fprintf(&b, "- %s", s.Text)
		if s.Reading != "" {
			fmt.Fprintf(&b, " (%s)", s.Reading)
		}
		fmt.Fprintf(&b, " [%s]: %s", s.Kind, s.Meanings[0])
		if s.Literal != "" {
			fmt.Fprintf(&b, "; literally “%s”", s.Literal)
		}
		b.WriteString("\n")
	}
	return b.Bytes()
}
