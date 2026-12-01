package offsite

import (
	"slices"
	"testing"
	"time"
)

func TestBackupNames(t *testing.T) {
	at := time.Date(2026, 12, 1, 3, 15, 9, 0, time.FixedZone("x", 3600))
	if got := BackupName(at, "0123456789abcdef"); got != "qinqin-backup-20261201T021509Z-0123456789abcdef.tar.gz.age" {
		t.Fatalf("BackupName = %q", got)
	}
	if got := KeyName("0123456789abcdef"); got != "qinqin-backup-key-0123456789abcdef.age" {
		t.Fatalf("KeyName = %q", got)
	}
	b, ok := ParseBackupName("qinqin-backup-20261201T021509Z-0123456789abcdef.tar.gz.age")
	if !ok || b.KeyID != "0123456789abcdef" || !b.At.Equal(at) {
		t.Fatalf("parse = %+v %v", b, ok)
	}
	for _, bad := range []string{
		"qinqin-backup-20261201T021509Z-0123456789abcdef.tar.gz", "qinqin-backup-20261301T021509Z-0123456789abcdef.tar.gz.age",
		"qinqin-backup-20261201T021509Z-0123456789ABCDEF.tar.gz.age", "x/qinqin-backup-20261201T021509Z-0123456789abcdef.tar.gz.age",
		"qinqin-backup-key-0123456789abcdef.age", "notes.txt", "qinqin-backup-20261201T021509Z-0123456789abcdef.tar.gz.age.part",
	} {
		if _, ok := ParseBackupName(bad); ok {
			t.Errorf("%q parsed as a backup", bad)
		}
	}
}

func TestPruneKeepsTheNewestAndTouchesNothingElse(t *testing.T) {
	names := []string{
		"qinqin-backup-20261125T030000Z-aaaaaaaaaaaaaaaa.tar.gz.age",
		"qinqin-backup-20261127T030000Z-aaaaaaaaaaaaaaaa.tar.gz.age",
		"qinqin-backup-20261126T030000Z-bbbbbbbbbbbbbbbb.tar.gz.age",
		"qinqin-backup-key-aaaaaaaaaaaaaaaa.age",
		"someone-elses-file.tar.gz.age",
		"qinqin-backup-20261128T030000Z-aaaaaaaaaaaaaaaa.tar.gz.age",
	}
	got := PruneList(names, 2)
	want := []string{"qinqin-backup-20261125T030000Z-aaaaaaaaaaaaaaaa.tar.gz.age", "qinqin-backup-20261126T030000Z-bbbbbbbbbbbbbbbb.tar.gz.age"}
	if !slices.Equal(got, want) {
		t.Fatalf("PruneList = %v, want %v", got, want)
	}
	if got := PruneList(names, 10); len(got) != 0 {
		t.Fatalf("keep 10 pruned %v", got)
	}
	if got := Newest(names); got != "qinqin-backup-20261128T030000Z-aaaaaaaaaaaaaaaa.tar.gz.age" {
		t.Fatalf("Newest = %q", got)
	}
	if Newest([]string{"notes.txt"}) != "" {
		t.Fatal("Newest of no backups")
	}
}
