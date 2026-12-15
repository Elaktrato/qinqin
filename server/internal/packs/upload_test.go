package packs_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/dbtest"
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
