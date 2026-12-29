package packs

import (
	"context"
	"database/sql"
	"errors"

	"qinqin/internal/collocations"
	"qinqin/internal/deckpacks"
	"qinqin/internal/exampacks"
	"qinqin/internal/families"
	"qinqin/internal/fonts"
	"qinqin/internal/images"
	"qinqin/internal/lemmaforms"
	"qinqin/internal/lemmapack"
	"qinqin/internal/pack"
	"qinqin/internal/phrasebooks"
	"qinqin/internal/sayings"
	"qinqin/internal/themes"
)

// NotUploadableError says why a pack of its type cannot be installed by an
// upload; Error is the text the admin reads.
type NotUploadableError struct{ Reason string }

// Error is the reason, as the administrator reads it.
func (e *NotUploadableError) Error() string { return e.Reason }

// CheckUploadType refuses a pack type an upload cannot install, with a
// *NotUploadableError that says how such a pack is installed instead.
func CheckUploadType(typ string) error {
	switch {
	case typ == pack.TypeAudio:
		return &NotUploadableError{"Audio packs cannot be uploaded: install them with scripts/fetch-audio-kanjialive.sh (or the Commons tool) and `qinqin seed`."}
	case typ == pack.TypeSpeech:
		return &NotUploadableError{"Speech packs cannot be uploaded: install it from Available to install (Server admin → Packs), or with `qinqin packs fetch` and `qinqin seed` on a server without internet."}
	case !Installable(typ):
		return &NotUploadableError{"Unsupported pack type: " + typ + "."}
	}
	return nil
}

// ThemeReview is one theme of an uploaded theme pack with its measured
// contrast (docs/contracts/themes/README.md, Contrast): reported for the
// review, never a reason to refuse the pack.
type ThemeReview struct {
	ID, Name, Family, Scheme string
	Checks                   []themes.Check
	Failing                  int
}

// UploadReview is what the admin reviews before an uploaded pack is
// imported.
type UploadReview struct {
	// Themes is set for a theme pack only.
	Themes []ThemeReview
	// RegistryID, License and Attribution are what the import will store,
	// which can differ from the manifest (RegistryTerms).
	RegistryID, License, Attribution string
	// Replaces is the live pack the import would replace, if any.
	Replaces *Installed
}

// ReviewUpload checks the content of an uploaded pack of an uploadable type
// (CheckUploadType) before the licence review, so a broken or conflicting
// pack is refused before the admin accepts it, not after: a theme pack's
// themes are validated and measured, a font or images pack's files checked,
// and a lemma-rules table parsed, bounded and checked against the one live
// pack its language may keep, a form index read line by line, and an exam, phrasebook, word family, saying or
// collocation pack's data file parsed whole. A content error wraps pack.ErrInvalidPack.
func ReviewUpload(ctx context.Context, sqlDB *sql.DB, p pack.Pack) (UploadReview, error) {
	var rv UploadReview
	m := p.Manifest
	switch m.Type {
	case pack.TypeTheme:
		list, err := themes.CheckPack(p)
		if err != nil {
			return rv, err
		}
		for _, t := range list {
			checks := themes.Review(t)
			rv.Themes = append(rv.Themes, ThemeReview{ID: t.ID, Name: t.Name, Family: t.Family, Scheme: t.Scheme,
				Checks: checks, Failing: themes.Failing(checks)})
		}
	case pack.TypeFont:
		if _, err := fonts.CheckPack(p); err != nil {
			return rv, err
		}
	case pack.TypeImages:
		if _, err := images.CheckPack(p); err != nil {
			return rv, err
		}
	case pack.TypeLemmaRules:
		if _, _, err := lemmapack.CheckPack(p); err != nil {
			return rv, err
		}
		if err := lemmapack.CheckLanguage(ctx, sqlDB, m.ID, m.Language); err != nil {
			return rv, err
		}
	case pack.TypeLemmaForms:
		if _, _, err := lemmaforms.CheckPack(p); err != nil {
			return rv, err
		}
	case pack.TypeDecks:
		if _, _, err := deckpacks.CheckPack(p); err != nil {
			return rv, err
		}
	case pack.TypeExam:
		if _, _, err := exampacks.CheckPack(p); err != nil {
			return rv, err
		}
	case pack.TypePhrasebook:
		if _, _, err := phrasebooks.CheckPack(p); err != nil {
			return rv, err
		}
	case pack.TypeFamilies:
		if _, err := families.CheckPack(p); err != nil {
			return rv, err
		}
	case pack.TypeSayings:
		if _, err := sayings.CheckPack(p); err != nil {
			return rv, err
		}
	case pack.TypeCollocations:
		if _, err := collocations.CheckPack(p); err != nil {
			return rv, err
		}
	}
	rv.RegistryID, rv.License, rv.Attribution = RegistryTerms(m)
	switch old, err := Find(ctx, sqlDB, m.Type, rv.RegistryID); {
	case err == nil:
		rv.Replaces = &old
	case !errors.Is(err, ErrNotFound):
		return rv, err
	}
	return rv, nil
}
