package strokes

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"qinqin/internal/dbx"
	"qinqin/internal/model"
)

// The handwriting lookup's shapes (#70, contract 69, docs/contracts/handwriting/README.md): per stroke, the median
// in the unit box resampled by arc length to ShapePoints points, each coordinate quantised to 64 steps and written
// as one ShapeAlphabet character, x then y. A character's shape is its strokes concatenated.

// ShapePoints is the number of points a stroke is resampled to.
const ShapePoints = 6

// ShapeAlphabet is the base64url alphabet the quantised coordinates are written in.
const ShapeAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"

type pt struct{ x, y float64 }

func dist(a, b pt) float64 { return math.Sqrt((a.x-b.x)*(a.x-b.x) + (a.y-b.y)*(a.y-b.y)) }

// resample returns n points evenly spaced by arc length along ps, the first and last kept; a path of one point or
// of length 0 is n copies of its first point. The arithmetic follows the contract (and the web's resampleShape)
// step for step, so both sides quantise alike.
func resample(ps []pt, n int) []pt {
	total := 0.0
	for i := 1; i < len(ps); i++ {
		total += dist(ps[i-1], ps[i])
	}
	out := make([]pt, 0, n)
	if len(ps) == 1 || total == 0 {
		for range n {
			out = append(out, ps[0])
		}
		return out
	}
	step := total / float64(n-1)
	out = append(out, ps[0])
	seg, at := 1, 0.0
	for k := 1; k < n-1; k++ {
		target := float64(k) * step
		for seg < len(ps)-1 && at+dist(ps[seg-1], ps[seg]) < target {
			at += dist(ps[seg-1], ps[seg])
			seg++
		}
		a, b := ps[seg-1], ps[seg]
		l := dist(a, b)
		t := 0.0
		if l != 0 {
			t = math.Min(1, math.Max(0, (target-at)/l))
		}
		out = append(out, pt{a.x + (b.x-a.x)*t, a.y + (b.y-a.y)*t})
	}
	return append(out, ps[len(ps)-1])
}

func quant(v float64) byte {
	steps := float64(len(ShapeAlphabet) - 1)
	return ShapeAlphabet[int(math.Floor(math.Min(1, math.Max(0, v))*steps+0.5))]
}

// EncodeShape is the shape string of a character's medians (stroke data: 1024 box, y up, baseline 900). Every
// median must hold at least one point of two numbers (validMedians).
func EncodeShape(medians [][][]float64) string {
	var b strings.Builder
	b.Grow(len(medians) * 2 * ShapePoints)
	for _, m := range medians {
		unit := make([]pt, len(m))
		for i, p := range m {
			unit[i] = pt{p[0] / 1024, (900 - p[1]) / 1024}
		}
		for _, p := range resample(unit, ShapePoints) {
			b.WriteByte(quant(p.x))
			b.WriteByte(quant(p.y))
		}
	}
	return b.String()
}

// validMedians reports whether every median has at least one point and every point at least two numbers.
func validMedians(medians [][][]float64) bool {
	if len(medians) == 0 {
		return false
	}
	for _, m := range medians {
		if len(m) == 0 {
			return false
		}
		for _, p := range m {
			if len(p) < 2 {
				return false
			}
		}
	}
	return true
}

// ShapesVersion is a digest of the live strokes packs (id, content hash, order, languages): the shapes of every
// language are a function of it.
func ShapesVersion(ctx context.Context, q dbx.Querier) (string, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT pack_id, content_hash, ord, languages FROM stroke_packs WHERE deleted_at IS NULL ORDER BY ord, pack_id`)
	if err != nil {
		return "", fmt.Errorf("strokes: shapes version: %w", err)
	}
	defer rows.Close()
	h := sha256.New()
	for rows.Next() {
		var id, hash, langs string
		var ord int64
		if err := rows.Scan(&id, &hash, &ord, &langs); err != nil {
			return "", fmt.Errorf("strokes: shapes version: %w", err)
		}
		fmt.Fprintf(h, "%s\t%s\t%d\t%s\n", id, hash, ord, langs)
	}
	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("strokes: shapes version: %w", err)
	}
	return hex.EncodeToString(h.Sum(nil)[:12]), nil
}

// Shapes returns the shape string of every character of the live strokes packs whose languages list lang, in the
// shape GET /hanzi/ serves for lang: a character several such packs carry takes the pack with the fewest
// languages, then the one registered first (LookupFor). A line without usable medians is left out. A language no
// pack lists has no shapes.
func Shapes(ctx context.Context, q dbx.Querier, lang string) (map[string]string, error) {
	packs, err := Packs(ctx, q)
	if err != nil {
		return nil, err
	}
	listing := packs[:0:0]
	for _, p := range packs {
		if slices.Contains(p.Languages, lang) {
			listing = append(listing, p)
		}
	}
	// Packs is in ord order; a stable sort by the number of languages keeps it among equals.
	slices.SortStableFunc(listing, func(a, b model.StrokePack) int { return len(a.Languages) - len(b.Languages) })
	out := map[string]string{}
	for _, p := range listing {
		if err := packShapes(ctx, q, p.PackID, out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// packShapes adds the shapes of pack's characters not already in out.
func packShapes(ctx context.Context, q dbx.Querier, packID string, out map[string]string) error {
	rows, err := q.QueryContext(ctx, `SELECT char, data FROM strokes WHERE pack_id = ?`, packID)
	if err != nil {
		return fmt.Errorf("strokes: shapes of %s: %w", packID, err)
	}
	defer rows.Close()
	for rows.Next() {
		var char, data string
		if err := rows.Scan(&char, &data); err != nil {
			return fmt.Errorf("strokes: shapes of %s: %w", packID, err)
		}
		if _, done := out[char]; done {
			continue
		}
		var d struct {
			Medians [][][]float64 `json:"medians"`
		}
		if json.Unmarshal([]byte(data), &d) != nil || !validMedians(d.Medians) {
			continue
		}
		out[char] = EncodeShape(d.Medians)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("strokes: shapes of %s: %w", packID, err)
	}
	return nil
}
