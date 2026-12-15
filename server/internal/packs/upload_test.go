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
		typ string
		ok  bool
	}{
		{pack.TypeTheme, true},
		{pack.TypeFont, true},
		{pack.TypeAudio, false},
		{pack.TypeSpeech, false},
		{"nope", false},
	} {
		err := packs.CheckUploadType(c.typ)
		var nu *packs.NotUploadableError
		if c.ok != (err == nil) || (err != nil && (!errors.As(err, &nu) || nu.Reason == "")) {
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

func TestReviewUploadRefusesBrokenContent(t *testing.T) {
	p := themePack(t)
	if err := os.WriteFile(filepath.Join(p.Dir, "themes.json"), []byte(`[{"id":"x"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := packs.ReviewUpload(context.Background(), dbtest.Open(t), p); !errors.Is(err, pack.ErrInvalidPack) {
		t.Fatalf("ReviewUpload = %v, want an invalid pack", err)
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
