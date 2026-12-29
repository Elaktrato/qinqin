package main

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strings"

	"qinqin/internal/families"
	"qinqin/tools/internal/packkit"
)

const (
	enWiktURL = "https://en.wiktionary.org"
	kaikkiURL = "https://kaikki.org/dictionary/"
)

// languageNames are the languages a pack may be built for, by code, with
// the English name kaikki.org files their extract under.
var languageNames = map[string]string{
	// Lithuanian and Malay were tried on 2026-12-24 and gave under 2,000 links
	// each, too few to be worth a pack.
	"de": "German", "ru": "Russian", "es": "Spanish", "pt": "Portuguese", "fr": "French", "it": "Italian",
}

// probes are words whose families the report prints, so a reviewer sees
// what a build gives.
var probes = map[string][]string{
	"de": {"Fahrer", "Abfahrt", "Lehrerin", "Kindergarten", "verstehen", "Zeitung", "schön", "Erfahrung"},
	"ru": {"учительница", "писатель", "разговаривать", "домашний", "самолёт", "читать", "перевод"},
	"es": {"panadero", "escritor", "enseñanza", "librería"},
	"pt": {"padeiro", "escritor", "ensino", "livraria"},
	"fr": {"boulanger", "écrivain", "enseignement", "librairie", "voyageur", "chanteuse"},
	"it": {"panettiere", "scrittore", "insegnamento", "libreria", "viaggiatore", "cantante"},
}

func languageList() string {
	codes := slices.Sorted(maps.Keys(languageNames))
	return strings.Join(codes, ", ")
}

func manifestFor(language, version string) packkit.Manifest {
	name := languageNames[language]
	extract := kaikkiURL + name + "/"
	return packkit.Manifest{
		ID: language + "-families", Name: name + " word families (Wiktionary)", Version: version, Type: families.Type,
		Language: language, License: "CC BY-SA 4.0", Format: families.Format,
		Attribution: "English Wiktionary contributors (" + enWiktURL + "), extracted by wiktextract via kaikki.org (" + extract + ")",
		Notice: "Which " + name + " word is made from which (Fahrer from fahren), from the etymologies, the derivation meanings " +
			"(\"agent noun of\") and the \"Derived terms\" lists of the " + name + " entries of [English Wiktionary](" + enWiktURL + "), " +
			"written by Wiktionary's contributors, from the [kaikki.org](" + extract + ") extract of " + version +
			", shared under [CC BY-SA 4.0](" + packkit.BySA4URI + "). qinqin picked the links with a program and joined them into " +
			"families; the result may contain errors. This derived data is shared under the same licence.",
	}
}

// inputLine is the extract a build read: its file name, size and SHA-256.
type inputLine struct {
	path   string
	size   int64
	sha256 string
}

func attributionText(m packkit.Manifest, name string, in inputLine, links int) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "# %s\n\n%s\n\n", m.Name, m.Notice)
	fmt.Fprintf(&b, "- Source: kaikki.org's extract of English Wiktionary's %s entries (%s%s/), file %s, %d bytes, SHA-256 %s.\n",
		name, kaikkiURL, name, in.path, in.size, in.sha256)
	fmt.Fprintf(&b, "- Built by `go run ./tools/familypacks build --language %s` (server/tools/familypacks): %d links.\n", m.Language, links)
	b.WriteString("- Licence: CC BY-SA 4.0 (LICENSE). Each word's authors are listed in the history of its Wiktionary page.\n")
	return b.Bytes()
}

// graph is the kept links as the report walks them.
type graph struct {
	parents, children map[string][]string
}

func newGraph(links []families.Link) graph {
	g := graph{parents: map[string][]string{}, children: map[string][]string{}}
	for _, l := range links {
		g.parents[l.Word] = append(g.parents[l.Word], l.From)
		g.children[l.From] = append(g.children[l.From], l.Word)
	}
	return g
}

// roots walks up from w, as the server does (families.Lookup), to the words
// that come from nothing.
func (g graph) roots(w string) []string {
	seen := map[string]bool{}
	var out []string
	var walk func(string, int)
	walk = func(x string, d int) {
		if seen[x] || d > families.MaxDepth {
			return
		}
		seen[x] = true
		if len(g.parents[x]) == 0 {
			out = append(out, x)
			return
		}
		for _, p := range g.parents[x] {
			walk(p, d+1)
		}
	}
	walk(w, 0)
	slices.Sort(out)
	return out
}

// members is every word below root, breadth first, sorted.
func (g graph) members(root string) []string {
	depth := map[string]int{root: 0}
	queue := []string{root}
	for len(queue) > 0 {
		x := queue[0]
		queue = queue[1:]
		if depth[x] >= families.MaxDepth {
			continue
		}
		for _, c := range g.children[x] {
			if _, ok := depth[c]; !ok {
				depth[c] = depth[x] + 1
				queue = append(queue, c)
			}
		}
	}
	delete(depth, root)
	return slices.Sorted(maps.Keys(depth))
}

func reportText(m packkit.Manifest, name string, ex *extraction, links []families.Link, vias map[string]int, drops dropReasons, in inputLine) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "# %s: build report\n\n", m.ID)
	fmt.Fprintf(&b, "- extract: %s (%d bytes, SHA-256 %s), %d lines, %d %s entries, %d spellings kept\n",
		in.path, in.size, in.sha256, ex.lines, ex.entries, name, len(ex.words))
	b.WriteString(packkit.BadLinesLine("the extract", ex.badLines))
	fmt.Fprintf(&b, "- links kept: %d (", len(links))
	for i, k := range slices.Sorted(maps.Keys(vias)) {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%s %d", k, vias[k])
	}
	b.WriteString(")\n- links left out:")
	if len(drops) == 0 {
		b.WriteString(" none")
	}
	for i, k := range slices.Sorted(maps.Keys(drops)) {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, " %s %d", k, drops[k])
	}
	b.WriteString("\n")
	g := newGraph(links)
	type fam struct {
		root string
		size int
	}
	var fams []fam
	for w := range g.children {
		if len(g.parents[w]) == 0 {
			fams = append(fams, fam{w, len(g.members(w))})
		}
	}
	slices.SortFunc(fams, func(a, b fam) int {
		if a.size != b.size {
			return b.size - a.size
		}
		return strings.Compare(a.root, b.root)
	})
	fmt.Fprintf(&b, "- families (roots with at least one word): %d\n\n## Largest families\n\n", len(fams))
	for _, f := range fams[:min(20, len(fams))] {
		fmt.Fprintf(&b, "- %s: %d words\n", f.root, f.size)
	}
	b.WriteString("\n## Sample words\n\n")
	for _, w := range probes[m.Language] {
		roots := g.roots(w)
		if len(g.parents[w]) == 0 && len(g.children[w]) == 0 {
			fmt.Fprintf(&b, "- %s: no family\n", w)
			continue
		}
		for _, r := range roots {
			ms := g.members(r)
			fmt.Fprintf(&b, "- %s: from %s (%d words): %s\n", w, r, len(ms), strings.Join(ms[:min(25, len(ms))], ", "))
		}
	}
	return b.Bytes()
}
