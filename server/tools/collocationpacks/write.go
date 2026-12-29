package main

import (
	"bufio"
	"bytes"
	"compress/bzip2"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"qinqin/internal/collocations"
	"qinqin/tools/internal/packkit"
)

// source is how a language's pack is built and credited.
type source struct {
	name           string // the language's English name
	input          string // what --input is, for errors
	read           func(buildInput) (*extraction, error)
	needsFrequency bool   // --frequency is required: only words of the frequency pack head a phrase
	perWord        int    // the most phrases a word lists (0: all)
	attribution    string // the manifest's attribution
	notice         func(version string) string
	licenceFrom    string // where the data comes from, for LICENSE
	inputLine      string // the source line of ATTRIBUTION.md, %s the file name, size and SHA-256
	probes         []string
}

const (
	enWiktURL   = "https://en.wiktionary.org"
	deWiktURL   = "https://de.wiktionary.org"
	kaikkiZhURL = "https://kaikki.org/dictionary/Chinese/"
	jmdictURL   = "https://www.edrdg.org/wiki/index.php/JMdict-EDICT_Dictionary_Project"
	edrdgLicURL = "https://www.edrdg.org/edrdg/licence.html"
	deDumpURL   = "https://dumps.wikimedia.org/dewiktionary/"
	kaikkiURL   = "https://kaikki.org/dictionary/"
	krdictURL   = "https://krdict.korean.go.kr"
	bySA2KRURI  = "https://creativecommons.org/licenses/by-sa/2.0/kr/"
)

// wordLangPerWord is the most phrases a word of a word language lists.
const wordLangPerWord = 30

// wiktSource is the source of a word language built from English Wiktionary's examples (wikt.go).
func wiktSource(code, name, sample string, needsFrequency bool, probes ...string) source {
	url := kaikkiURL + name + "/"
	return source{
		name: name, input: "kaikki.org's extract of English Wiktionary's " + name + " entries", read: readWikt(code),
		needsFrequency: needsFrequency, perWord: wordLangPerWord,
		attribution: "English Wiktionary contributors (" + enWiktURL + "), extracted by wiktextract via kaikki.org (" + url + ")",
		notice: func(v string) string {
			return "Typical partners of " + name + " words (" + sample + "), from the short usage examples of the " + name +
				" entries of [English Wiktionary](" + enWiktURL + "), written by Wiktionary's contributors, from the [kaikki.org](" +
				url + ") extract of " + v + ", shared under [CC BY-SA 4.0](" + packkit.BySA4URI + "). qinqin picked the phrases " +
				"with a program; the result may contain errors. This derived data is shared under the same licence."
		},
		licenceFrom: "from English Wiktionary (" + enWiktURL + ") via kaikki.org",
		inputLine:   "kaikki.org's extract of English Wiktionary's " + name + " entries (" + url + "), file %s",
		probes:      probes,
	}
}

// one reads a source of one file.
func one(read func(io.Reader) (*extraction, error)) func(buildInput) (*extraction, error) {
	return func(in buildInput) (*extraction, error) {
		var ex *extraction
		err := in.each(func(r io.Reader) error {
			var err error
			ex, err = read(r)
			return err
		})
		return ex, err
	}
}

var sources = map[string]source{
	"zh": {
		name: "Chinese", input: "kaikki.org's extract of English Wiktionary's Chinese entries",
		read:        one(readZh),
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
		name: "Japanese", input: "a JMdict XML file", read: one(readJa),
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
		name: "German", input: "a German Wiktionary pages-articles dump", read: one(readDe),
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
	"es": wiktSource("es", "Spanish", "llamar la atención, agua corriente", true, "atención", "llamar", "agua", "tomar", "decisión", "dar", "curso", "romper"),
	"pt": wiktSource("pt", "Portuguese", "peça de roupa, trabalho forçado", true, "trabalho", "pagar", "roupa", "areia", "fazer", "casa"),
	"fr": wiktSource("fr", "French", "avoir tort, lampe de poche", true, "avoir", "faire", "table", "énergie", "prendre", "maison", "regard"),
	"it": wiktSource("it", "Italian", "fare login, azienda agricola", true, "fare", "persona", "porta", "passare", "casa", "aria"),
	"ru": wiktSource("ru", "Russian", "банковский счёт, читать лекции", true, "счёт", "читать", "собака", "вести", "предложение", "широкий", "мозг"),
	"en": wiktSource("en", "English", "make a decision, maple syrup", true, "decision", "make", "time", "test", "green", "chance", "work"),
	"lt": wiktSource("lt", "Lithuanian", "šokoladinis tortas, karinis laipsnis", false, "tortas", "sistema", "žaisti", "sąskaita", "kaušas"),
	"ko": {
		name: "Korean", input: "the krdict folder of the Basic Korean Dictionary's export", read: readKo, perWord: wordLangPerWord,
		attribution: "National Institute of Korean Language (국립국어원), Basic Korean Dictionary (한국어기초사전, " + krdictURL + ")",
		notice: func(v string) string {
			return "Typical partners of Korean words (의견을 밝히다, 손을 빌리다), from the phrase examples of the National Institute " +
				"of Korean Language's [Basic Korean Dictionary](" + krdictURL + ") (한국어기초사전, export " + v + "), shared under " +
				"[CC BY-SA 2.0 KR](" + bySA2KRURI + "). qinqin picked the two-word phrases with a program; the result may contain " +
				"errors. This derived data is shared under [CC BY-SA 4.0](" + packkit.BySA4URI + "), a later version of that " +
				"licence with the same licence elements."
		},
		licenceFrom: "adapted from the Basic Korean Dictionary (한국어기초사전, " + krdictURL + ") of the National Institute of Korean Language, licensed under CC BY-SA 2.0 KR (" + bySA2KRURI + ")",
		inputLine:   "the Basic Korean Dictionary's full XML export (" + krdictURL + "), %s",
		probes:      []string{"의견", "밝히다", "손", "빌리다", "전화", "걸다", "마음", "문제"},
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

// inputLine is the file a build read: its name, size and SHA-256 (of a folder: the files' names, their total size and
// the SHA-256 of their bytes one after another, in name order).
type inputLine struct {
	path   string
	size   int64
	sha256 string
}

// buildInput is what a source reads: its files (one, or a folder's *.xml in name order) and the frequency ranks of
// the language's words (nil without --frequency).
type buildInput struct {
	paths []string
	ranks map[string]int
}

// each calls fn with each file opened (plain, gzip or bzip2).
func (in buildInput) each(fn func(io.Reader) error) error {
	for _, p := range in.paths {
		f, err := openInput(p)
		if err != nil {
			return err
		}
		err = fn(f)
		f.Close()
		if err != nil {
			if len(in.paths) > 1 {
				return fmt.Errorf("%s: %w", filepath.Base(p), err)
			}
			return err
		}
	}
	return nil
}

// openBuildInput is the input at path, a file or a folder of *.xml files, and its line for the credits.
func openBuildInput(path string) (buildInput, inputLine, error) {
	st, err := os.Stat(path)
	if err != nil {
		return buildInput{}, inputLine{}, err
	}
	if !st.IsDir() {
		size, sum, err := packkit.FileSHA256(path)
		return buildInput{paths: []string{path}}, inputLine{path: filepath.Base(path), size: size, sha256: sum}, err
	}
	paths, err := filepath.Glob(filepath.Join(path, "*.xml"))
	if err != nil {
		return buildInput{}, inputLine{}, err
	}
	if len(paths) == 0 {
		return buildInput{}, inputLine{}, fmt.Errorf("%s: no *.xml files", path)
	}
	slices.Sort(paths)
	h := sha256.New()
	var size int64
	var names []string
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			return buildInput{}, inputLine{}, err
		}
		n, err := io.Copy(h, f)
		f.Close()
		if err != nil {
			return buildInput{}, inputLine{}, err
		}
		size += n
		names = append(names, filepath.Base(p))
	}
	line := inputLine{path: "files " + strings.Join(names, ", "), size: size, sha256: hex.EncodeToString(h.Sum(nil))}
	return buildInput{paths: paths}, line, nil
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
