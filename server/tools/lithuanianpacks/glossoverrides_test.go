package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/tools/internal/packkit"
)

// The committed gloss-overrides.tsv parses; the fixture's lines go to the pack that holds the word's meanings
// (namas and vaikas: Wiktionary's; pamiršti, an lt-words-ai word: lt-de-ai) and the one finding no gloss is reported;
// the report says which "+" lines moved a gloss and which added one, and names the one meant to move that added.
func TestGlossOverrides(t *testing.T) {
	f, err := os.Open("gloss-overrides.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	ovs, err := packkit.ParseGlossOverrides(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(ovs) < 20 {
		t.Errorf("%d lines", len(ovs))
	}
	out := buildFixture(t)
	en := readLines[glossLine](t, filepath.Join(out, idMeaningEN, "glosses.json"))
	if s := en["vaikas|noun"].Senses; len(s) != 2 || s[0][0] != "kid" || s[1][0] != "child" {
		t.Errorf("vaikas senses %v", s)
	}
	if s := en["namas|noun"].Senses; len(s) == 0 || s[0][0] != "house, building" {
		t.Errorf("namas senses %v", s)
	}
	de := readLines[glossLine](t, filepath.Join(out, idMeaningDEAI, "glosses.json"))
	if s := de["pamiršti|verb"].Senses; len(s) != 1 || s[0][0] != "nicht mehr wissen, vergessen" {
		t.Errorf("lt-de-ai pamiršti senses %v", s)
	}
	report, err := os.ReadFile(filepath.Join(out, "REPORT.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"- applied: en 4, de 1; finding no gloss: 1", `en namas|noun "no such gloss"`,
		`- "+" lines: moved 1, added 2 (line 3 en vaikas|noun added; line 7 en geras|adjective moved; line 8 en labai|adverb added)`,
		`- "+" lines meant to move a gloss that added it (the source reworded it: update the line): line 8: en labai|adverb "extremely"`} {
		if !strings.Contains(string(report), want) {
			t.Errorf("report: no %q in\n%s", want, report)
		}
	}
}

// Applied to the pinned enwiktionary-lt-en, a "+" line moves a sense the word has to the front instead of adding a
// near-duplicate: narys has Wiktionary's "member (person who belongs to an organization, etc.)" once, first. Every "+"
// line meant to move a sense (meantToMove: aikštė, narys, ryšys, šokti, tirpti) names a gloss the pinned packs of its
// language have for the word, so that a reworded gloss upstream fails here instead of becoming an addition.
func TestGlossOverridesPinnedPack(t *testing.T) {
	dir := "../../../plugins/data/"
	path := dir + "enwiktionary-lt-en/glosses.json"
	if _, err := os.Stat(path); err != nil {
		t.Skip("no pinned pack (make data)")
	}
	f, err := os.Open("gloss-overrides.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	ovs, err := packkit.ParseGlossOverrides(f)
	if err != nil {
		t.Fatal(err)
	}
	packs := map[string][]string{"en": {idMeaningEN, idMeaningENAI}, "de": {idMeaningDE, idMeaningDEAI}}
	has := map[string]bool{} // lang, key, gloss
	for lang, ids := range packs {
		for _, id := range ids {
			p := dir + id + "/glosses.json"
			if _, err := os.Stat(p); err != nil {
				t.Skipf("no pinned pack %s (make data)", id)
			}
			for _, l := range readLines[packkit.GlossLine](t, p) {
				for _, s := range l.Senses {
					for _, g := range s {
						has[lang+"\t"+l.Key+"\t"+g] = true
					}
				}
			}
		}
	}
	moving := 0
	for _, o := range ovs {
		if o.Gloss != packkit.GlossAddFirst && o.Gloss != packkit.GlossAddLast || !meantToMove(o) {
			continue
		}
		moving++
		if !has[o.Lang+"\t"+o.Key+"\t"+o.Repl] {
			t.Errorf("line %d: %s %s: %q, meant to move, is no gloss of the pinned packs", o.Line, o.Lang, o.Key, o.Repl)
		}
	}
	if moving < 8 {
		t.Errorf("%d \"+\" lines meant to move", moving)
	}
	// Every German sense of kinietis carries a label after the overrides, as the English ones do (but the plural's).
	var deLines []packkit.GlossLine
	for _, l := range readLines[packkit.GlossLine](t, dir+idMeaningDEAI+"/glosses.json") {
		deLines = append(deLines, l)
	}
	deLines, _, _ = packkit.ApplyGlossOverrides(deLines, "de", ovs, nil)
	for _, l := range deLines {
		if l.Key != "kinietis|noun" {
			continue
		}
		if len(l.Senses) != 3 {
			t.Errorf("kinietis German senses %v", l.Senses)
		}
		for _, s := range l.Senses {
			if !strings.HasPrefix(s[0], "(umgangssprachlich") && !strings.HasPrefix(s[0], "(im Plural)") {
				t.Errorf("kinietis German sense without a label: %q", s[0])
			}
		}
	}
	var lines []packkit.GlossLine
	for _, l := range readLines[packkit.GlossLine](t, path) {
		lines = append(lines, l)
	}
	lines, _, _ = packkit.ApplyGlossOverrides(lines, "en", ovs, nil)
	for _, l := range lines {
		if l.Key != "narys|noun" {
			continue
		}
		var member []string
		for _, s := range l.Senses {
			if strings.Contains(strings.Join(s, "; "), "member") {
				member = append(member, s...)
			}
		}
		if len(member) != 1 || !strings.Contains(l.Senses[0][0], "member") {
			t.Errorf("narys senses %v", l.Senses)
		}
		return
	}
	t.Error("no narys|noun")
}
