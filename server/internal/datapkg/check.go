package datapkg

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"qinqin/internal/intake"
)

// The reasons Check gives for a package (qinqin doctor, #309).
const (
	ReasonMissing   = "missing"   // a pack plans it and it has no row yet
	ReasonBuilding  = "building"  // first build pending
	ReasonFailed    = "failed"    // the last build failed
	ReasonFormat    = "format"    // built for an older formatVersion
	ReasonChanged   = "changed"   // its packs changed since the build (sources, languages, licence texts)
	ReasonFile      = "file"      // the current revision's file is missing or not of the row's size
	ReasonUnplanned = "unplanned" // no pack plans it any more and it is not a tombstone yet
	ReasonDamaged   = "damaged"   // deep: the file fails the verification steps
)

// verifyZip bounds what Verify reads of a package file: generous (a
// lexicon's data.sqlite and an audio package's clips), since the server
// wrote the file; a file past them is damaged.
var verifyZip = intake.ZipLimits{MaxEntries: 500_000, MaxEntry: 8 << 30, MaxTotal: 32 << 30, MaxRatio: 200}

// Trouble is one package Check found wanting: Reason is one of the
// Reason constants, Detail the verification failure of a damaged file.
type Trouble struct {
	ID     string
	Reason string
	Detail string
}

// Check reports, without writing anything, every package a reconcile would
// build or tombstone, by the same rule (stale), and, when deep, every ready
// file that fails the verification steps a client follows (Verify). A
// damaged file of the right size is not rebuilt by a reconcile: Discard it
// first.
func (r Registry) Check(ctx context.Context, deep bool) ([]Trouble, error) {
	specs, err := Plan(ctx, r.DB)
	if err != nil {
		return nil, err
	}
	planned := map[string]bool{}
	var out []Trouble
	for _, s := range specs {
		planned[s.ID] = true
		row, ok, err := r.row(ctx, s.ID)
		if err != nil {
			return nil, err
		}
		reason := ""
		switch {
		case !ok:
			reason = ReasonMissing
		case row.errText != "" || row.state == stateFailed:
			reason = ReasonFailed
		case row.state != stateReady:
			reason = ReasonBuilding
		case row.formatVersion != FormatVersionOf(s.Type):
			reason = ReasonFormat
		case row.meta != specKey(s):
			reason = ReasonChanged
		case !r.fileIntact(row):
			reason = ReasonFile
		}
		if reason != "" {
			out = append(out, Trouble{ID: s.ID, Reason: reason})
			continue
		}
		if deep {
			if err := r.Verify(ctx, s.ID); err != nil {
				if ctx.Err() != nil {
					return nil, ctx.Err()
				}
				out = append(out, Trouble{ID: s.ID, Reason: ReasonDamaged, Detail: err.Error()})
			}
		}
	}
	ids, err := r.rowIDs(ctx)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		if !planned[id] {
			out = append(out, Trouble{ID: id, Reason: ReasonUnplanned})
		}
	}
	slices.SortFunc(out, func(a, b Trouble) int {
		switch {
		case a.ID < b.ID:
			return -1
		case a.ID > b.ID:
			return 1
		}
		return 0
	})
	return out, nil
}

// Verify checks the current revision's file of a ready package by the
// verification steps of docs/contracts/packages/README.md, as a client
// would: 1. the file's SHA-256 is the row's; 2. manifest.json's id,
// revision, contentHash and instanceId are the row's and the server's;
// 3. every listed file's size and SHA-256 match; 4. its formatVersion is
// the one this server builds.
func (r Registry) Verify(ctx context.Context, id string) error {
	var (
		p                 pkgRow
		fileSHA, typeName string
	)
	err := r.DB.QueryRowContext(ctx, `SELECT id, state, revision, content_hash, file_sha256, bytes, type FROM packages WHERE id = ?`, id).
		Scan(&p.id, &p.state, &p.revision, &p.contentHash, &fileSHA, &p.bytes, &typeName)
	if err != nil {
		return err
	}
	if p.state != stateReady || p.revision < 1 {
		return fmt.Errorf("not ready")
	}
	instance, err := InstanceID(ctx, r.DB)
	if err != nil {
		return err
	}
	path := r.filePath(id, p.revision)
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != fileSHA || n != p.bytes {
		return errors.New("step 1: the file's SHA-256 or size is not the registry's")
	}
	// The file is the server's own build, but it is read like any zip (#324's
	// rule): checked by the intake before a member is read.
	zr, err := intake.NewZipReader(f, n, verifyZip)
	if err != nil {
		return fmt.Errorf("step 2: %w", err)
	}
	members := map[string]*zip.File{}
	for _, zf := range zr.File {
		members[zf.Name] = zf
	}
	mf, ok := members["manifest.json"]
	if !ok {
		return errors.New("step 2: no manifest.json")
	}
	data, err := readMember(mf)
	if err != nil {
		return fmt.Errorf("step 2: %w", err)
	}
	m, err := ParseManifest(data)
	if err != nil {
		return fmt.Errorf("step 2: %w", err)
	}
	if m.ID != id || m.Revision != p.revision || m.ContentHash != p.contentHash || m.InstanceID != instance {
		return errors.New("step 2: the manifest's id, revision, contentHash or instanceId is not the registry's")
	}
	for _, lf := range m.Files {
		zf, ok := members[lf.Name]
		if !ok {
			return fmt.Errorf("step 3: listed file %s is missing", lf.Name)
		}
		rc, err := zf.Open()
		if err != nil {
			return fmt.Errorf("step 3: %s: %w", lf.Name, err)
		}
		c := &countingHash{h: sha256.New()}
		_, err = io.Copy(c, rc)
		rc.Close()
		if err != nil {
			return fmt.Errorf("step 3: %s: %w", lf.Name, err)
		}
		if c.n != lf.Bytes || hex.EncodeToString(c.h.Sum(nil)) != lf.SHA256 {
			return fmt.Errorf("step 3: %s does not match its listed size and SHA-256", lf.Name)
		}
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	if m.FormatVersion != FormatVersionOf(Type(typeName)) {
		return fmt.Errorf("step 4: formatVersion %d, this server builds %d", m.FormatVersion, FormatVersionOf(Type(typeName)))
	}
	return nil
}

func readMember(zf *zip.File) ([]byte, error) {
	rc, err := zf.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(io.LimitReader(rc, 16<<20))
}

// Discard removes the current revision's file of a package (a damaged file
// Verify refused), under the registry lock, so the next reconcile builds it
// again under the same revision. Package files are derived data.
func (r Registry) Discard(ctx context.Context, id string) error {
	if _, _, err := ParseID(id); err != nil {
		return err
	}
	unlock, err := r.lock(ctx)
	if err != nil {
		return fmt.Errorf("datapkg: lock: %w", err)
	}
	defer unlock()
	row, ok, err := r.row(ctx, id)
	if err != nil || !ok || row.revision < 1 {
		return err
	}
	if err := os.Remove(r.filePath(id, row.revision)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
