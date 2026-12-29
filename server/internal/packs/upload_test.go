package packs_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lemma"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
)

func TestCheckUploadType(t *testing.T) {
	for _, c := range []struct {
		typ  string
		says string // "" for an uploadable type
	}{
		{pack.TypeTheme, ""},
		{pack.TypeFont, ""},
		{pack.TypeAudio, "scripts/fetch-audio"},
		{pack.TypeSpeech, "qinqin packs fetch"},
		{"nope", "Unsupported pack type: nope."},
	} {
		err := packs.CheckUploadType(c.typ)
		var nu *packs.NotUploadableError
		if (c.says == "") != (err == nil) || (err != nil && (!errors.As(err, &nu) || !strings.Contains(nu.Reason, c.says))) {
			t.Errorf("CheckUploadType(%q) = %v", c.typ, err)
		}
	}
}

func TestReviewUploadMeasuresThemesAndNamesTheReplacedPack(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	p := themePack(t)
	rv, err := packs.ReviewUpload(ctx, sqlDB, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(rv.Themes) != 1 || rv.Themes[0].ID != "test-dark" || len(rv.Themes[0].Checks) == 0 ||
		rv.RegistryID != "test-themes" || rv.License != "MIT" || rv.Replaces != nil {
		t.Fatalf("review before import = %+v", rv)
	}
	if _, err := packs.Import(ctx, sqlDB, p); err != nil {
		t.Fatal(err)
	}
	rv, err = packs.ReviewUpload(ctx, sqlDB, p)
	if err != nil || rv.Replaces == nil || rv.Replaces.Version != "1.0" {
		t.Fatalf("review after import = %+v, %v", rv, err)
	}
}

// A broken theme, font or images pack is refused before the licence review.
func TestReviewUploadRefusesBrokenContent(t *testing.T) {
	sqlDB := dbtest.Open(t)
	theme := themePack(t)
	if err := os.WriteFile(filepath.Join(theme.Dir, "themes.json"), []byte(`[{"id":"x"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	font, sha := fontPack(t)
	if err := os.Remove(filepath.Join(font.Dir, "slices", sha+".woff2")); err != nil {
		t.Fatal(err)
	}
	pictures := imagesPack(t)
	if err := os.Remove(filepath.Join(pictures.Dir, "pictures", "1F415.svg")); err != nil {
		t.Fatal(err)
	}
	for name, p := range map[string]pack.Pack{"theme": theme, "font": font, "images": pictures} {
		if _, err := packs.ReviewUpload(context.Background(), sqlDB, p); !errors.Is(err, pack.ErrInvalidPack) {
			t.Errorf("%s: ReviewUpload = %v, want an invalid pack", name, err)
		}
	}
}

// A lemma-rules pack is parsed and its language keeps one live pack; a
// pack that is no theme has no theme review.
func TestReviewUploadChecksLemmaRules(t *testing.T) {
	sqlDB := dbtest.Open(t)
	t.Cleanup(func() { lemma.SetInstalled(nil) })
	ctx := context.Background()
	first := buildPack(t, "lemma-rules", "es-rules", "Spanish rules", "CC0-1.0", "rules-json", map[string]string{"rules.json": xaRules})
	rv, err := packs.ReviewUpload(ctx, sqlDB, first)
	if err != nil || rv.Themes != nil || rv.Replaces != nil {
		t.Fatalf("review = %+v, %v", rv, err)
	}
	broken := buildPack(t, "lemma-rules", "es-broken", "Broken rules", "CC0-1.0", "rules-json", map[string]string{"rules.json": `{"format": 2}`})
	if _, err := packs.ReviewUpload(ctx, sqlDB, broken); !errors.Is(err, pack.ErrInvalidPack) || strings.Contains(err.Error(), "already has") {
		t.Errorf("broken table = %v, want an invalid table", err)
	}
	if _, err := packs.Import(ctx, sqlDB, first); err != nil {
		t.Fatal(err)
	}
	other := buildPack(t, "lemma-rules", "es-other", "Other rules", "CC0-1.0", "rules-json", map[string]string{"rules.json": xaRules})
	if _, err := packs.ReviewUpload(ctx, sqlDB, other); !errors.Is(err, pack.ErrInvalidPack) {
		t.Errorf("second pack for the language = %v, want an invalid pack", err)
	}
}

// A word family, saying or collocation pack whose data file does not parse is refused at the upload's review, not
// first at the import.
func TestReviewUploadParsesFamilySayingAndCollocationPacks(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	for typ, build := range map[string]func(*testing.T) pack.Pack{
		pack.TypeFamilies: familiesPack, pack.TypeSayings: sayingsPack, pack.TypeCollocations: collocationsPack,
	} {
		p := build(t)
		if _, err := packs.ReviewUpload(ctx, sqlDB, p); err != nil {
			t.Fatalf("%s: a good pack: %v", typ, err)
		}
		files, err := os.ReadDir(p.Dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			if f.Name() == "manifest.json" || f.IsDir() || strings.HasPrefix(strings.ToUpper(f.Name()), "LICENSE") {
				continue
			}
			if err := os.WriteFile(filepath.Join(p.Dir, f.Name()), []byte("not\ta\tpack\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := packs.ReviewUpload(ctx, sqlDB, p); !errors.Is(err, pack.ErrInvalidPack) {
			t.Errorf("%s: a broken data file: %v", typ, err)
		}
	}
}
