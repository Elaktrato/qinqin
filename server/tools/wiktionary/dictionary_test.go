package main

import (
	"reflect"
	"testing"
)

func TestDictionaryLines(t *testing.T) {
	e, err := decodeEntry([]byte(`{"word":"ônibus","lang":"Portuguese","lang_code":"pt","pos":"noun",
		"sounds":[{"ipa":"/ˈo.ni.bus/","tags":["Brazil"]},{"ipa":"/ˈo.ni.bus/"},{"ipa":"/ˈɔ.ni.buʃ/","tags":["Portugal"]},{"rhymes":"-us"},{"ipa":"/a/"},{"ipa":"/b/"}],
		"forms":[{"form":"ônibus","tags":["plural"]}],
		"senses":[
			{"glosses":["bus"],"raw_glosses":["(Brazil) bus"],"tags":["Brazil"]},
			{"glosses":["coach","long-distance bus"]},
			{"tags":["no-gloss"]},
			{"glosses":["  "]}
		]}`))
	if err != nil {
		t.Fatal(err)
	}
	got, st := dictionaryLines(e, "pt")
	readings := []jsonReading{{"ipa", "/ˈo.ni.bus/"}, {"ipa", "/ˈɔ.ni.buʃ/"}, {"ipa", "/a/"}}
	want := []jsonEntry{
		{Written: "ônibus", Kind: "word", Readings: readings, Glosses: []string{"(Brazil) bus"}},
		{Written: "ônibus", Kind: "word", Readings: readings, Glosses: []string{"long-distance bus"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("lines\n got %+v\nwant %+v", got, want)
	}
	if st.forms != 1 || st.noGloss != 2 || !st.posDropped {
		t.Errorf("stats %+v", st)
	}

	// A form-of entry is kept: the inflected form finds its lemma.
	e, _ = decodeEntry([]byte(`{"word":"casas","lang_code":"es","pos":"noun","senses":[{"glosses":["plural of casa"],"form_of":[{"word":"casa"}],"tags":["form-of","plural"]}]}`))
	got, _ = dictionaryLines(e, "es")
	if len(got) != 1 || got[0].Glosses[0] != "plural of casa" || got[0].Readings != nil {
		t.Errorf("form-of: %+v", got)
	}
	// Another language's entry and a character entry.
	if got, _ := dictionaryLines(e, "pt"); got != nil {
		t.Errorf("other language: %+v", got)
	}
	e, _ = decodeEntry([]byte(`{"word":"日","lang_code":"zh","pos":"character","senses":[{"glosses":["sun"]}]}`))
	if got, _ := dictionaryLines(e, "zh"); len(got) != 1 || got[0].Kind != "character" {
		t.Errorf("character: %+v", got)
	}
}
