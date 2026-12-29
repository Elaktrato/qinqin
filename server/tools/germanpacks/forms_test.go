package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/lemmaforms"
)

// TestForms: a table's single-word forms and the pages of inflected forms lead to the word, one row per person and
// case, with the shared grammemes; phrases, old forms, a pronoun's whole paradigm, a gender alone and a derived word
// (Freundin, Lehrer) lead nowhere.
func TestForms(t *testing.T) {
	src := `{"word":"sein","lang_code":"de","pos":"verb","forms":[{"form":"war","tags":["past"]},{"form":"gewesen","tags":["participle","past"]},{"form":"irregular","tags":["table-tags"]},{"form":"bin","tags":["first-person","indicative","present","singular"]},{"form":"war","tags":["first-person","indicative","preterite","singular"]},{"form":"wäre","tags":["first-person","singular","subjunctive","subjunctive-ii"]},{"form":"bin gewesen","tags":["first-person","multiword-construction","perfect","singular"]},{"form":"sein","tags":["auxiliary"]}],"senses":[{"glosses":["to be"]}]}
{"word":"war","lang_code":"de","pos":"verb","senses":[{"glosses":["first-person singular preterite of sein"],"tags":["first-person","form-of","preterite","singular"],"form_of":[{"word":"sein"}]}]}
{"word":"muss","lang_code":"de","pos":"verb","senses":[{"glosses":["first/third-person singular present of müssen"],"tags":["first-person","form-of","present","singular","third-person"],"form_of":[{"word":"müssen"}]}]}
{"word":"Plan","lang_code":"de","pos":"noun","forms":[{"form":"Pläne","tags":["nominative","genitive","accusative","plural"]},{"form":"die Pläne","tags":["includes-article","nominative","plural"]},{"form":"Plane","tags":["dative","singular","archaic"]}],"senses":[{"glosses":["plan"]}]}
{"word":"gut","lang_code":"de","pos":"adj","forms":[{"form":"besser","tags":["comparative"]},{"form":"am besten","tags":["superlative"]},{"form":"besser","tags":["comparative","masculine","predicative","singular"]}],"senses":[{"glosses":["good"]}]}
{"word":"er","lang_code":"de","pos":"pron","forms":[{"form":"ich","tags":["first-person","nominative","singular"]}],"senses":[{"glosses":["he"]}]}
{"word":"mir","lang_code":"de","pos":"pron","senses":[{"glosses":["dative of ich: me"],"tags":["dative","form-of"],"form_of":[{"word":"ich"}]}]}
{"word":"Essen","lang_code":"de","pos":"noun","senses":[{"glosses":["gerund of essen; eating"],"tags":["form-of","gerund","neuter"],"form_of":[{"word":"essen"}]},{"glosses":["meal"]}]}
{"word":"Freundin","lang_code":"de","pos":"noun","senses":[{"glosses":["female equivalent of Freund"],"tags":["feminine","form-of"],"form_of":[{"word":"Freund"}]}]}
{"word":"Berlin","lang_code":"de","pos":"name","forms":[{"form":"Berlins","tags":["genitive"]}],"senses":[{"glosses":["Berlin"]}]}
{"word":"house","lang_code":"en","pos":"noun","forms":[{"form":"houses","tags":["plural"]}],"senses":[{"glosses":["Haus"]}]}
not json
`
	rows, st, err := readForms(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range rows {
		got = append(got, strings.TrimSuffix(r.line(), "\n"))
	}
	want := []string{
		"gewesen\tsein\tverb\tPCP",
		"bin\tsein\tverb\tpres,1per,sing",
		"war\tsein\tverb\tpret,1per,sing",
		"wäre\tsein\tverb\tpret,subj,1per,sing",
		"muss\tmüssen\tverb\tpres,1per,sing",
		"muss\tmüssen\tverb\tpres,3per,sing",
		"Pläne\tPlan\tnoun\tnomn,plur",
		"Pläne\tPlan\tnoun\tgent,plur",
		"Pläne\tPlan\tnoun\taccs,plur",
		"besser\tgut\tadj\tCOMP",
		"mir\tich\tpron\tdatv",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("rows:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if st.skipped != 1 { // am besten; bin gewesen and die Pläne are left out by their tags before
		t.Fatalf("skipped %d, want 1", st.skipped)
	}
}

// TestBuildForms writes a pack the server's reader accepts.
func TestBuildForms(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in.jsonl")
	if err := os.WriteFile(in, []byte(`{"word":"gehen","lang_code":"de","pos":"verb","forms":[{"form":"ging","tags":["past"]}],"senses":[{"glosses":["to go"]}]}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "de-forms")
	var log bytes.Buffer
	if err := buildForms(in, "2026-12-29", out, &log); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(log.String(), "1 forms of 1 lemmas") {
		t.Fatalf("report %q", log.String())
	}
	for _, f := range []string{"manifest.json", lemmaforms.FileGz, "LICENSE", "ATTRIBUTION.md"} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Fatal(err)
		}
	}
	if err := buildForms(filepath.Join(dir, "missing.jsonl"), "2026-12-29", filepath.Join(dir, "x"), &log); err == nil {
		t.Fatal("a missing extract builds")
	}
}
