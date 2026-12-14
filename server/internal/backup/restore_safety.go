package backup

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The safety export a restore writes first (the user's data as it was) and the rule that keeps the newest ones.

// SafetyDir is where a user's pre-restore exports live.
func SafetyDir(dataDir string, userID int64) string {
	return filepath.Join(dataDir, "backups", "pre-restore", strconv.FormatInt(userID, 10))
}

// WriteSafetyExport writes the user's current data to <data>/backups/
// pre-restore/<id>/<ts>.zip (temp file, then rename) and removes the older
// ones (pruneSafetyDir).
func WriteSafetyExport(ctx context.Context, d RestoreDeps, userID int64) (string, error) {
	dir := SafetyDir(d.DataDir, userID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("backup: safety export dir: %w", err)
	}
	now := d.now().UTC()
	final := filepath.Join(dir, now.Format(safetyLayout)+".zip")
	tmp := final + ".part"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", fmt.Errorf("backup: safety export: %w", err)
	}
	_, err = WriteUser(ctx, d.DB, d.DataDir, userID, f, Meta{AppVersion: AppVersion, SchemaVersion: SchemaVersion(ctx, d.DB), Now: now})
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return "", fmt.Errorf("backup: safety export: %w", err)
	}
	if err := os.Rename(tmp, final); err != nil {
		os.Remove(tmp)
		return "", err
	}
	pruneSafetyDir(dir, now)
	return final, nil
}

// pruneSafetyDir keeps the newest three safety exports, however old, so the
// last copy is never lost, and the oldest one younger than 7 days, so a burst
// of restores cannot push out the copy taken before it; the rest go. The
// count is fixed (#424): a copy counts towards no quota, and "also every one
// younger than 7 days" let a user fill the disk by restoring the same
// archive again and again.
func pruneSafetyDir(dir string, now time.Time) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var names []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".zip") {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names) // names are timestamps (UTC): oldest first
	week := now.UTC().AddDate(0, 0, -7).Format(safetyLayout) + ".zip"
	keptWeek := false
	for _, n := range names[:max(0, len(names)-safetyKept)] {
		if !keptWeek && n >= week {
			keptWeek = true
			continue
		}
		os.Remove(filepath.Join(dir, n))
	}
}

// safetyKept is how many of the newest safety exports a user keeps.
const safetyKept = 3

// safetyLayout names a safety export by when it was taken.
const safetyLayout = "20060102-150405.000"

// LatestSafetyExport returns the newest safety export of the user, if any.
func LatestSafetyExport(dataDir string, userID int64) (string, bool) {
	entries, err := os.ReadDir(SafetyDir(dataDir, userID))
	if err != nil {
		return "", false
	}
	best := ""
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".zip") && e.Name() > best {
			best = e.Name()
		}
	}
	if best == "" {
		return "", false
	}
	return filepath.Join(SafetyDir(dataDir, userID), best), true
}

// SweepSafetyExports applies the retention rule (the newest three, however old, and the oldest of the last 7 days) to every user.
func SweepSafetyExports(dataDir string, _ time.Duration, now time.Time) {
	root := filepath.Join(dataDir, "backups", "pre-restore")
	users, _ := os.ReadDir(root)
	for _, u := range users {
		pruneSafetyDir(filepath.Join(root, u.Name()), now)
	}
}
