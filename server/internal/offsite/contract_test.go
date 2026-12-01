package offsite

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"
)

type contract struct {
	Targets, Frequencies, Kinds, Triggers, Statuses, SecretStates, SettingFields, RunErrors []string
	Limits                                                                                  map[string]int64
	Names                                                                                   struct {
		Backup     struct{ At, KeyID, Name string }
		Key        struct{ KeyID, Name string }
		Pattern    string
		NotBackups []string
	}
	Schedule []struct {
		Name, Frequency, Time, TimeZone, After, Next string
		Weekday                                      int
	}
}

func readContract(t *testing.T) contract {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/offsite-backup/offsite-backup.json")
	if err != nil {
		t.Fatal(err)
	}
	var c contract
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// docs/contracts/offsite-backup/offsite-backup.json: the vocabularies,
// limits, names and schedule cases are the server's.
func TestContract(t *testing.T) {
	c := readContract(t)
	for name, pair := range map[string][2][]string{
		"targets":      {c.Targets, {TargetS3, TargetWebDAV, TargetLocal}},
		"frequencies":  {c.Frequencies, {string(Daily), string(Weekly)}},
		"kinds":        {c.Kinds, {KindBackup, KindRestoreTest}},
		"triggers":     {c.Triggers, {TriggerSchedule, TriggerManual}},
		"statuses":     {c.Statuses, {StatusRunning, StatusOK, StatusFailed}},
		"secretStates": {c.SecretStates, {string(SecretSet), string(SecretNone), string(SecretUndecryptable)}},
		"runErrors": {c.RunErrors, {CodeNotConfigured, CodeSecretUnavailable, CodeNoKey, CodeLocalDir, CodeInsufficient, CodeTooLarge, CodeBlocked,
			CodeUnreachable, CodeTLS, CodeDenied, CodeNotFound, CodeTarget, CodeBackup, CodeInterrupted, CodeWrongPassphrase, CodeNoBackup, CodeKeyMissing, CodeCorrupt}},
	} {
		if !slices.Equal(pair[0], pair[1]) {
			t.Errorf("%s = %v, the server's %v", name, pair[0], pair[1])
		}
	}
	want := map[string]int64{"passphraseMin": MinPassphrase, "passphraseMax": MaxPassphrase, "keepMin": 1, "keepMax": MaxKeep, "keepDefault": DefaultKeep,
		"runsAnswered": 10, "runsKept": keepRuns, "maxObjectBytes": MaxObject}
	for k, v := range want {
		if c.Limits[k] != v {
			t.Errorf("limits.%s = %d, the server's %d", k, c.Limits[k], v)
		}
	}
	if c.Names.Pattern != backupPattern.String() {
		t.Errorf("pattern = %s, the server's %s", c.Names.Pattern, backupPattern)
	}
	at, _ := time.Parse(time.RFC3339, c.Names.Backup.At)
	if got := BackupName(at, c.Names.Backup.KeyID); got != c.Names.Backup.Name {
		t.Errorf("backup name = %s, want %s", got, c.Names.Backup.Name)
	}
	if got := KeyName(c.Names.Key.KeyID); got != c.Names.Key.Name {
		t.Errorf("key name = %s", got)
	}
	for _, n := range c.Names.NotBackups {
		if _, ok := ParseBackupName(n); ok {
			t.Errorf("%s parsed as a backup", n)
		}
	}
	for _, sc := range c.Schedule {
		s, err := ParseSchedule(sc.Frequency, sc.Weekday, sc.Time, sc.TimeZone)
		if err != nil {
			t.Errorf("%s: %v", sc.Name, err)
			continue
		}
		after, _ := time.Parse(time.RFC3339, sc.After)
		if got := s.Next(after).UTC().Format(time.RFC3339); got != sc.Next {
			t.Errorf("%s: next = %s, want %s", sc.Name, got, sc.Next)
		}
	}
}
