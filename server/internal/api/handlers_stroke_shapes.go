package api

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"slices"

	"qinqin/internal/lang"
	"qinqin/internal/model"
	"qinqin/internal/strokes"
)

// shapesFormat versions the GET /api/stroke-shapes body (and its ETag): the shape encoding of contract 69.
const shapesFormat = 1

// strokeShapesBody is GET /api/stroke-shapes: the shape string of every candidate character of a language for the
// handwriting lookup (#70, docs/contracts/handwriting/README.md).
type strokeShapesBody struct {
	Language string            `json:"language"`
	Format   int               `json:"format"`
	Points   int               `json:"points"`
	Count    int               `json:"count"`
	Chars    map[string]string `json:"chars"` // encoding/json writes the keys sorted: code point order
}

// strokeShapesPayloads keeps the last body per language under the digest of the live strokes packs. Only a
// language some pack lists is kept, so arbitrary codes cannot grow the cache.
type strokeShapesPayloads struct{ payloadCache }

func (c *strokeShapesPayloads) get(ctx context.Context, sqlDB *sql.DB, language string) (*charactersPayload, error) {
	packs, err := strokes.Packs(ctx, sqlDB)
	if err != nil {
		return nil, err
	}
	listed := slices.ContainsFunc(packs, func(p model.StrokePack) bool { return slices.Contains(p.Languages, language) })
	return c.payloadCache.get(language, listed,
		func() (string, error) { return strokes.ShapesVersion(ctx, sqlDB) },
		func(version string) (*charactersPayload, error) {
			chars, err := strokes.Shapes(ctx, sqlDB, language)
			if err != nil {
				return nil, err
			}
			body := strokeShapesBody{Language: language, Format: shapesFormat, Points: strokes.ShapePoints, Count: len(chars), Chars: chars}
			return encodePayload(body, version, fmt.Sprintf(`W/"shapes%d-%s-%d-%s"`, shapesFormat, language, len(chars), version))
		})
}

// handleStrokeShapes serves GET /api/stroke-shapes?language=: the compact stroke shapes of every character with
// stroke data in the language (the strokes packs listing it), for the handwriting lookup of a signed-in caller; a
// regional code asks for its primary language; a missing or malformed language is 400. Validators and gzip as GET
// /api/characters.
func (s *dictAPI) handleStrokeShapes(w http.ResponseWriter, r *http.Request) {
	language := r.URL.Query().Get("language")
	if language == "" || !validLanguageParam(language) {
		writeError(w, http.StatusBadRequest, "bad_request", "Invalid language.")
		return
	}
	primary := lang.Primary(language)
	if primary == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "Invalid language.")
		return
	}
	p, err := s.shapes.get(r.Context(), s.db, primary)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	servePayload(w, r, p)
}
