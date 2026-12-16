package branding

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/png"
	"time"

	xdraw "golang.org/x/image/draw"

	"qinqin/internal/auth"
	"qinqin/internal/avatar"
	"qinqin/internal/dbx"
	"qinqin/internal/imaging"
)

// LogoMaxSide is the longest side of the stored logo, in pixels; a smaller
// upload keeps its size.
const LogoMaxSide = 512

// ErrNoLogo: the server has no logo (or not the one asked for).
var ErrNoLogo = errors.New("no logo")

// NormalizeLogo turns an upload into the stored logo: read as a profile
// picture is (avatar.Decode: JPEG, PNG or WebP sniffed from the content,
// no animation, the size checked before decoding, in a shared decode slot),
// scaled to fit LogoMaxSide without cropping, the EXIF orientation of a JPEG
// applied, and written again as a new PNG, transparency kept. Only pixels
// are copied: nothing else of the uploaded file survives.
func NormalizeLogo(ctx context.Context, data []byte) ([]byte, error) {
	src, orientation, release, err := avatar.Decode(ctx, data)
	if err != nil {
		return nil, err
	}
	defer release()
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w > LogoMaxSide || h > LogoMaxSide {
		if w >= h {
			w, h = LogoMaxSide, max(1, h*LogoMaxSide/w)
		} else {
			w, h = max(1, w*LogoMaxSide/h), LogoMaxSide
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, b, xdraw.Src, nil)
	var buf bytes.Buffer
	if err := png.Encode(&buf, imaging.Orient(dst, orientation)); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// logoHash names a logo: the first 16 hex digits of the SHA-256 of its PNG.
func logoHash(png []byte) string {
	sum := sha256.Sum256(png)
	return hex.EncodeToString(sum[:8])
}

// SetLogo stores a normalised logo (branding_changed, field logo) and
// answers the branding.
func SetLogo(ctx context.Context, db *sql.DB, actor Actor, png []byte, now time.Time) (Branding, error) {
	return writeLogo(ctx, db, actor, png, logoHash(png), now)
}

// RemoveLogo removes the logo; removing none changes nothing.
func RemoveLogo(ctx context.Context, db *sql.DB, actor Actor, now time.Time) (Branding, error) {
	return writeLogo(ctx, db, actor, nil, "", now)
}

func writeLogo(ctx context.Context, db *sql.DB, actor Actor, png []byte, hash string, now time.Time) (Branding, error) {
	tx, err := dbx.BeginWrite(ctx, db)
	if err != nil {
		return Branding{}, err
	}
	defer tx.Rollback()
	var cur string
	if err := tx.QueryRowContext(ctx, `SELECT logo_hash FROM branding WHERE id = 1`).Scan(&cur); err != nil {
		return Branding{}, fmt.Errorf("read logo: %w", err)
	}
	if cur != hash {
		if _, err := tx.ExecContext(ctx, `UPDATE branding SET logo = ?, logo_hash = ?, updated_at = ? WHERE id = 1`,
			png, hash, now.UTC().Format(time.RFC3339)); err != nil {
			return Branding{}, fmt.Errorf("write logo: %w", err)
		}
		if err := auth.Audit(ctx, tx, auth.AuditEvent{Action: "branding_changed", ActorID: actor.ID,
			Detail: map[string]any{"field": "logo", "enabled": hash != ""}}); err != nil {
			return Branding{}, err
		}
	}
	b, err := Load(ctx, tx)
	if err != nil {
		return Branding{}, err
	}
	return b, tx.Commit()
}

// Logo reads the logo's PNG and its hash (ErrNoLogo for none).
func Logo(ctx context.Context, q dbx.Querier) ([]byte, string, error) {
	var data []byte
	var hash string
	err := q.QueryRowContext(ctx, `SELECT logo, logo_hash FROM branding WHERE id = 1`).Scan(&data, &hash)
	if err != nil {
		return nil, "", fmt.Errorf("read logo: %w", err)
	}
	if hash == "" || len(data) == 0 {
		return nil, "", ErrNoLogo
	}
	return data, hash, nil
}
