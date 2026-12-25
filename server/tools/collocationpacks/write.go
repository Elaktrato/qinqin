package main

import (
	"bufio"
	"bytes"
	"compress/bzip2"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"

	"qinqin/internal/collocations"
	"qinqin/tools/internal/packkit"
)

// source is how a language's pack is built and credited.
type source struct {
	name        string // the language's English name
	input       string // what --input is, for errors
	read        func(io.Reader) (*extraction, error)
	attribution string // the manifest's attribution
	notice      func(version string) string
	licenceFrom string // where the data comes from, for LICENSE
	inputLine   string // the source line of ATTRIBUTION.md, %s the file name, size and SHA-256
	probes      []string
}

const (
	enWiktURL   = "https://en.wiktionary.org"
	deWiktURL   = "https://de.wiktionary.org"
	kaikkiZhURL = "https://kaikki.org/dictionary/Chinese/"
	jmdictURL   = "https://www.edrdg.org/wiki/index.php/JMdict-EDICT_Dictionary_Project"
	edrdgLicURL = "https://www.edrdg.org/edrdg/licence.html"
	deDumpURL   = "https://dumps.wikimedia.org/dewiktionary/"
)

var sources = map[string]source{
	"zh": {
		name: "Chinese", input: "kaikki.org's extract of English Wiktionary's Chinese entries", read: readZh,
		attribution: "English Wiktionary contributors (" + enWiktURL + "), extracted by wiktextract via kaikki.org (" + kaikkiZhURL + ")",
		notice: func(v string) string {
			return "Typical partners of Chinese words (打电话, 解决问题), from the short usage examples of the Chinese entries of " +
				"[English Wiktionary](" + enWiktURL + "), written by Wiktionary's contributors, from the [kaikki.org](" + kaikkiZhURL +
				") extract of " + v + ", shared under [CC BY-SA 4.0](" + packkit.BySA4URI + "). qinqin picked the phrases with a " +
				"program; the result may contain errors. This derived data is shared under the same licence."
		},
		licenceFrom: "from English Wiktionary (" + enWiktURL + ") via kaikki.org",
		inputLine:   "kaikki.org's extract of English Wiktionary's Chinese entries (" + kaikkiZhURL + "), file %s",
		probes:      []string{"电话", "问题", "决定", "打", "做", "照片", "感冒", "习惯"},
	},
	"ja": {
		name: "Japanese", input: "a JMdict XML file", read: readJa,
		attribution: "Electronic Dictionary Research and Development Group (EDRDG), JMdict (" + jmdictURL + ")",
		notice: func(v string) string {
			return "Typical partners of Japanese words (電話を切る, 気が合う), from the expressions of [JMdict](" + jmdictURL +
				"), the property of the Electronic Dictionary Research and Development Group, used in conformance with the " +
				"Group's [licence](" + edrdgLicURL + "), JMdict of " + v + ", shared under [CC BY-SA 4.0](" + packkit.BySA4URI +
				"). qinqin picked the noun + particle + verb expressions with a program; the result may contain errors. This " +
				"derived data is shared under the same licence."
		},
		licenceFrom: "from JMdict (" + jmdictURL + "), the property of the Electronic Dictionary Research and Development Group, used in conformance with the Group's licence (" + edrdgLicURL + ")",
		inputLine:   "JMdict (" + jmdictURL + "), file %s",
		probes:      []string{"電話", "気", "手", "問題", "風邪", "切る", "合う"},
	},
	"de": {
		name: "German", input: "a German Wiktionary pages-articles dump", read: readDe,
		attribution: "German Wiktionary contributors (" + deWiktURL + "), from the Wikimedia dump (" + deDumpURL + ")",
		notice: func(v string) string {
			return "Typical partners of German words (eine Entscheidung treffen, bissiger Hund), from the \"Charakteristische " +
				"Wortkombinationen\" of the German entries of [German Wiktionary](" + deWiktURL + "), written by Wiktionary's " +
				"contributors, from the Wikimedia [dump](" + deDumpURL + ") of " + v + ", shared under [CC BY-SA 4.0](" +
				packkit.BySA4URI + "). qinqin cut the lists into phrases with a program; the result may contain errors. This " +
				"derived data is shared under the same licence."
		},
		licenceFrom: "from German Wiktionary (" + deWiktURL + ") via the Wikimedia dumps (" + deDumpURL + ")",
		inputLine:   "German Wiktionary's pages-articles dump (" + deDumpURL + "), file %s",
		probes:      []string{"Entscheidung", "Frage", "Kaffee", "Geld", "Angst", "Hund", "treffen", "schwer", "Rolle", "Zeit"},
	},
}

func languageList() string {
	return strings.Join(slices.Sorted(maps.Keys(sources)), ", ")
}

func manifestFor(language, version string) packkit.Manifest {
	s := sources[language]
	return packkit.Manifest{
		ID: language + "-collocations", Name: s.name + " words that go together", Version: version, Type: collocations.Type,
		Language: language, License: "CC BY-SA 4.0", Format: collocations.Format, Attribution: s.attribution, Notice: s.notice(version),
	}
}

// openInput opens a plain, gzip or bzip2 file (told apart by their magic bytes).
func openInput(path string) (io.ReadCloser, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	br := bufio.NewReaderSize(f, 1<<16)
	if magic, _ := br.Peek(3); bytes.Equal(magic, []byte("BZh")) {
		return struct {
			io.Reader
			io.Closer
		}{bzip2.NewReader(br), f}, nil
	}
	f.Close()
	return packkit.Open(path)
}

// inputLine is the file a build read: its name, size and SHA-256.
type inputLine struct {
	path   string
	size   int64
	sha256 string
}

func attributionText(m packkit.Manifest, s source, in inputLine, rows int) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "# %s\n\n%s\n\n", m.Name, m.Notice)
	fmt.Fprintf(&b, "- Source: "+s.inputLine+", %d bytes, SHA-256 %s.\n", in.path, in.size, in.sha256)
	fmt.Fprintf(&b, "- Built by `go run ./tools/collocationpacks build --language %s` (server/tools/collocationpacks): %d collocations.\n", m.Language, rows)
	b.WriteString("- Licence: CC BY-SA 4.0 (LICENSE).\n")
	return b.Bytes()
}

func reportText(m packkit.Manifest, ex *extraction, in inputLine) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "# %s: build report\n\n", m.ID)
	fmt.Fprintf(&b, "- input: %s (%d bytes, SHA-256 %s), %d lines, %d entries read, %d candidates\n", in.path, in.size, in.sha256,
		ex.lines, ex.entries, ex.seen)
	b.WriteString(packkit.BadLinesLine("the input", ex.badLines))
	words := map[string]int{}
	for _, r := range ex.rows {
		words[r.Word]++
	}
	fmt.Fprintf(&b, "- collocations kept: %d, of %d words (%s)\n", len(ex.rows), len(words), countList(ex.vias))
	fmt.Fprintf(&b, "- candidates left out: %s\n", countList(ex.drops))
	b.WriteString("\n## Sample words\n\n")
	for _, w := range sources[m.Language].probes {
		var ps []string
		for _, r := range ex.rows {
			if r.Word == w {
				ps = append(ps, r.Phrase+" ["+r.Partner+"]")
			}
		}
		fmt.Fprintf(&b, "- %s (%d): %s\n", w, len(ps), strings.Join(ps[:min(15, len(ps))], ", "))
	}
	return b.Bytes()
}

func countList(m map[string]int) string {
	if len(m) == 0 {
		return "none"
	}
	var parts []string
	for _, k := range slices.Sorted(maps.Keys(m)) {
		parts = append(parts, fmt.Sprintf("%s %d", k, m[k]))
	}
	return strings.Join(parts, ", ")
}
