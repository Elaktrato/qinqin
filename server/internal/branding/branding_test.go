package branding_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"strings"
	"testing"
	"time"

	"qinqin/internal/avatar"
	"qinqin/internal/branding"
	"qinqin/internal/dbtest"
)

var at = time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)

func TestCleanNameAndAccent(t *testing.T) {
	for in, want := range map[string]string{"  Acme  ": "Acme", "": "", strings.Repeat("字", 60): strings.Repeat("字", 60)} {
		if got, err := branding.CleanName(in); err != nil || got != want {
			t.Errorf("CleanName(%q) = %q, %v", in, got, err)
		}
	}
	for _, in := range []string{strings.Repeat("a", 61), "a\tb", "a\u0085b"} {
		if _, err := branding.CleanName(in); !errors.Is(err, branding.ErrInput) {
			t.Errorf("CleanName(%q) = %v, want ErrInput", in, err)
		}
	}
	for in, want := range map[string]string{"#AbCdEf": "#abcdef", " ": "", "#000000": "#000000"} {
		if got, err := branding.CleanAccent(in); err != nil || got != want {
			t.Errorf("CleanAccent(%q) = %q, %v", in, got, err)
		}
	}
	for _, in := range []string{"abcdef", "#abc", "#abcdeg", "rgb(0,0,0)"} {
		if _, err := branding.CleanAccent(in); !errors.Is(err, branding.ErrInput) {
			t.Errorf("CleanAccent(%q) = %v, want ErrInput", in, err)
		}
	}
}

func TestCleanTexts(t *testing.T) {
	if _, err := branding.CleanTexts(make([]branding.Text, branding.MaxTranslations+1)); !errors.Is(err, branding.ErrInput) {
		t.Errorf("too many languages: %v", err)
	}
	for _, bad := range [][]branding.Text{
		{{Lang: "", Body: "x"}}, {{Lang: "en_US", Body: "x"}}, {{Lang: "en", Body: "x\x00"}},
		{{Lang: "en", Body: strings.Repeat("a", branding.MaxBodyRunes+1)}},
	} {
		if _, err := branding.CleanTexts(bad); !errors.Is(err, branding.ErrInput) {
			t.Errorf("%q: %v, want ErrInput", bad[0].Lang, err)
		}
	}
	got, err := branding.CleanTexts([]branding.Text{{Lang: "zh-Hant", Body: " a\r\nb\t "}})
	if err != nil || got[0].Body != "a\nb" {
		t.Errorf("%+v %v", got, err)
	}
}

func TestReadPageFallsBackByLanguage(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()
	if _, err := branding.SavePage(ctx, db, branding.Actor{}, branding.KindPrivacy, []branding.Text{
		{Lang: "ja", Body: "日本語"}, {Lang: "zh-Hant", Body: "繁體"}, {Lang: "de", Body: "Deutsch"}}, false, at); err != nil {
		t.Fatal(err)
	}
	for lang, want := range map[string]string{"zh-Hant": "繁體", "ZH-hant": "繁體", "zh": "繁體", "zh-Hans": "繁體", "fr": "Deutsch", "": "Deutsch"} {
		p, err := branding.ReadPage(ctx, db, branding.KindPrivacy, lang)
		if err != nil || p.Body != want {
			t.Errorf("%q: %q %v, want %q", lang, p.Body, err, want)
		}
	}
	if _, err := branding.ReadPage(ctx, db, branding.KindImprint, "en"); !errors.Is(err, branding.ErrNotFound) {
		t.Errorf("no imprint: %v", err)
	}
}

func TestTermsVersions(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()
	terms := []branding.Text{{Lang: "en", Body: "Be kind."}}
	for i, c := range []struct {
		texts      []branding.Text
		newVersion bool
		want       int
	}{
		{terms, true, 1},  // the first text is version 1, newVersion or not
		{terms, false, 1}, // an edit keeps it
		{terms, true, 2},
		{nil, false, 2}, // removed: the number stays, so a new text never repeats one
		{terms, false, 3},
	} {
		set, err := branding.SavePage(ctx, db, branding.Actor{}, branding.KindTerms, c.texts, c.newVersion, at)
		if err != nil || set.Version != c.want {
			t.Fatalf("step %d: version %d %v, want %d", i, set.Version, err, c.want)
		}
	}
	if err := branding.Accept(ctx, db, 1, 3, at); !errors.Is(err, branding.ErrNotRequired) {
		t.Errorf("not required: %v", err)
	}
}

func TestNormalizeLogoKeepsOnlyPixels(t *testing.T) {
	var b bytes.Buffer
	png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, 100, 900)))
	out, err := branding.NormalizeLogo(context.Background(), b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(out))
	if err != nil || img.Bounds().Dx() != 56 || img.Bounds().Dy() != 512 {
		t.Fatalf("%v %v, want 56×512", img.Bounds(), err)
	}
	small := image.NewNRGBA(image.Rect(0, 0, 40, 20))
	b.Reset()
	png.Encode(&b, small)
	out, _ = branding.NormalizeLogo(context.Background(), b.Bytes())
	if img, _ := png.Decode(bytes.NewReader(out)); img.Bounds().Dx() != 40 {
		t.Errorf("a small logo keeps its size: %v", img.Bounds())
	}
	for _, bad := range [][]byte{[]byte("GIF89a"), []byte("<svg/>"), nil} {
		if _, err := branding.NormalizeLogo(context.Background(), bad); !errors.Is(err, avatar.ErrUnsupported) {
			t.Errorf("%q: %v", bad, err)
		}
	}
}
