package offsite

import (
	"regexp"
	"slices"
	"time"
)

// Object names on a target (docs/contracts/offsite-backup/). Retention and
// the restore test only ever look at names matching backupPattern; nothing
// else on a target is read or deleted.
const (
	backupPrefix = "qinqin-backup-"
	backupSuffix = ".tar.gz.age"
	stampLayout  = "20060102T150405Z"
)

var (
	backupPattern = regexp.MustCompile(`^qinqin-backup-(\d{8}T\d{6}Z)-([0-9a-f]{16})\.tar\.gz\.age$`)
	keyIDPattern  = regexp.MustCompile(`^[0-9a-f]{16}$`)
)

// BackupName is the object name of a backup made at t with key keyID.
func BackupName(t time.Time, keyID string) string {
	return backupPrefix + t.UTC().Format(stampLayout) + "-" + keyID + backupSuffix
}

// KeyName is the object name of the wrapped key keyID.
func KeyName(keyID string) string { return "qinqin-backup-key-" + keyID + ".age" }

// BackupObject is a parsed backup name.
type BackupObject struct {
	Name  string
	At    time.Time
	KeyID string
}

// ParseBackupName parses a backup object name.
func ParseBackupName(name string) (BackupObject, bool) {
	m := backupPattern.FindStringSubmatch(name)
	if m == nil {
		return BackupObject{}, false
	}
	at, err := time.Parse(stampLayout, m[1])
	if err != nil {
		return BackupObject{}, false
	}
	return BackupObject{Name: name, At: at, KeyID: m[2]}, true
}

// backups returns the backup names of names, oldest first (the stamp sorts;
// a tie sorts by key id).
func backups(names []string) []string {
	var out []string
	for _, n := range names {
		if _, ok := ParseBackupName(n); ok {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return out
}

// PruneList is what retention deletes: every backup name but the newest
// keep, oldest first. Other names are never listed.
func PruneList(names []string, keep int) []string {
	b := backups(names)
	if keep < 1 {
		keep = 1
	}
	if len(b) <= keep {
		return nil
	}
	return b[:len(b)-keep]
}

// Newest is the newest backup name, "" when there is none.
func Newest(names []string) string {
	b := backups(names)
	if len(b) == 0 {
		return ""
	}
	return b[len(b)-1]
}
