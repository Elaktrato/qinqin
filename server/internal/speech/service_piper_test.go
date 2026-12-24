package speech

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

func newPiperFixture(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t, Limits{})
	installPiperPack(t, f.db, f.dataDir, "piper-de-thorsten", "de", "male")
	installPiperPack(t, f.db, f.dataDir, "piper-de-kerstin", "de", "female")
	installPiperPack(t, f.db, f.dataDir, "piper-en-cori", "en", "female")
	return f
}

// GET /api/speech: one row per language, with the voices its packs give.
func TestStatusMergesThePiperVoices(t *testing.T) {
	f := newPiperFixture(t)
	st, err := f.svc.Status(context.Background())
	if err != nil || !st.Enabled {
		t.Fatalf("%+v %v", st, err)
	}
	got := map[string]Language{}
	var order []string
	for _, l := range st.Languages {
		got[l.Lang] = l
		order = append(order, l.Lang)
	}
	if !slices.Equal(order, []string{"de", "en", "ja", "zh"}) {
		t.Errorf("languages %v", order)
	}
	if de := got["de"]; !slices.Equal(de.Voices, []string{"female", "male"}) || de.Pack.PackID != "piper-de-kerstin" {
		t.Errorf("de: %+v", de)
	}
	// Each voice credits its own pack.
	if de := got["de"]; de.Packs["female"].PackID != "piper-de-kerstin" || de.Packs["male"].PackID != "piper-de-thorsten" {
		t.Errorf("de packs: %+v", de.Packs)
	}
	if ja := got["ja"]; ja.Packs["female"].PackID != ja.Pack.PackID || ja.Packs["male"].PackID != ja.Pack.PackID {
		t.Errorf("ja packs: %+v", ja.Packs)
	}
	if en := got["en"]; !slices.Equal(en.Voices, []string{"female"}) {
		t.Errorf("en: %+v", en)
	}
	if ja := got["ja"]; !slices.Equal(ja.Voices, []string{"female", "male"}) {
		t.Errorf("ja: %+v", ja)
	}
	// Without espeak-ng the Piper voices are not offered.
	f.eng.noPiper = true
	st, _ = f.svc.Status(context.Background())
	for _, l := range st.Languages {
		if l.Lang == "de" || l.Lang == "en" {
			t.Errorf("%s offered without espeak-ng", l.Lang)
		}
	}
	if _, err := f.svc.Speak(context.Background(), 1, Request{Lang: "de", Voice: "male", Text: str("Hund")}); !isCode(err, "speech_unavailable") {
		t.Errorf("speak without espeak-ng: %v", err)
	}
}

func isCode(err error, code string) bool {
	var se *Error
	return errors.As(err, &se) && se.Code == code
}

// A voice picks its Piper pack; a voice no pack gives falls back to the
// language's voice.
func TestSpeakPicksThePiperVoice(t *testing.T) {
	f := newPiperFixture(t)
	ctx := context.Background()
	for _, c := range []struct{ lang, voice, text, model string }{
		{"de", "male", "der Hund", "piper-de-thorsten.onnx"},
		{"de", "female", "der Hund", "piper-de-kerstin.onnx"},
		{"en", "male", "the dog", "piper-en-cori.onnx"},
	} {
		res, err := f.svc.Speak(ctx, 1, Request{Lang: c.lang, Voice: c.voice, Text: str(c.text)})
		if err != nil {
			t.Fatalf("%+v: %v", c, err)
		}
		if res.Seconds != 0.5 {
			t.Errorf("%+v: %v s", c, res.Seconds)
		}
		if last := f.eng.vits[len(f.eng.vits)-1]; last != c.model {
			t.Errorf("%+v: synthesized with %s", c, last)
		}
	}
	// thorsten and kerstin read the same ids into different clips.
	if f.rows(t) != 3 {
		t.Errorf("%d clips", f.rows(t))
	}
}

// Two sentences are synthesized one by one and joined by the sentence
// silence; the same text again is a hit without the engine.
func TestSpeakPiperSentencesAndHits(t *testing.T) {
	f := newPiperFixture(t)
	ctx := context.Background()
	req := Request{Lang: "de", Voice: "male", Text: str("Guten Morgen. Wie geht es")}
	res, err := f.svc.Speak(ctx, 1, req)
	if err != nil {
		t.Fatal(err)
	}
	if res.Seconds != 1.2 {
		t.Errorf("%v s, want 0.5 + 0.2 + 0.5", res.Seconds)
	}
	if len(f.eng.ids) != 2 || f.eng.ids[0][0] != 1 || f.eng.ids[0][len(f.eng.ids[0])-1] != 2 {
		t.Errorf("ids %v", f.eng.ids)
	}
	again, err := f.svc.Speak(ctx, 1, req)
	if err != nil || again.Key != res.Key {
		t.Fatalf("%+v %v", again, err)
	}
	if f.eng.count() != 2 || len(f.eng.phonemized) != 1 {
		t.Errorf("a hit ran the engine: %d syntheses, %d phonemizes", f.eng.count(), len(f.eng.phonemized))
	}
	// Nothing the voice can say.
	if _, err := f.svc.Speak(ctx, 1, Request{Lang: "de", Voice: "male", Text: str("123")}); !isCode(err, "speech_no_reading") {
		t.Errorf("digits only: %v", err)
	}
	if strings.Contains(f.logs.String(), "Morgen") {
		t.Errorf("the text reached the log: %s", f.logs)
	}
}
