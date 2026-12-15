package offsite

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"qinqin/internal/secretbox"
)

func codeOf(err error) string {
	var fe *FieldError
	if errors.As(err, &fe) {
		return fe.Code
	}
	if err == nil {
		return ""
	}
	return "other: " + err.Error()
}

func s3Input(secret *string) Input {
	return Input{Settings: Settings{Target: TargetS3, S3: S3Settings{Endpoint: "https://s3.example.com", Region: "eu-central-1", Bucket: "bkt", AccessKey: "AKID"},
		Frequency: "daily", Time: "03:00", TimeZone: "UTC", Keep: 7}, SecretValue: secret}
}

func TestSecretIsSealedNeverReturnedAndBoundToItsTarget(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	got, err := w.store.Save(ctx, s3Input(ptr("the-s3-secret")), 1)
	if err != nil || got.Secret != SecretSet || got.S3.Endpoint != "https://s3.example.com" {
		t.Fatalf("save = %+v, %v", got, err)
	}
	var ct []byte
	var fp string
	w.db.QueryRow(`SELECT secret_ct, secret_fp FROM offsite_backup_settings`).Scan(&ct, &fp)
	if len(ct) == 0 || bytes.Contains(ct, []byte("the-s3-secret")) || fp != w.store.Current.Fingerprint() {
		t.Fatalf("stored secret ct=%x fp=%s", ct, fp)
	}
	// Keeping it needs no re-entry while the target stays.
	in := s3Input(nil)
	in.Keep = 9
	if _, err := w.store.Save(ctx, in, 1); err != nil {
		t.Fatalf("keep the secret: %v", err)
	}
	// Moving the target does.
	for name, mut := range map[string]func(*Input){
		"endpoint": func(i *Input) { i.S3.Endpoint = "https://evil.example.com" },
		"bucket":   func(i *Input) { i.S3.Bucket = "other" },
		"access":   func(i *Input) { i.S3.AccessKey = "AKID2" },
		"region":   func(i *Input) { i.S3.Region = "us-east-1" },
		"style":    func(i *Input) { i.S3.PathStyle = true },
		"webdav": func(i *Input) {
			i.Target = TargetWebDAV
			i.WebDAV = WebDAVSettings{URL: "https://dav.example.com/x", Username: "me"}
		},
	} {
		in := s3Input(nil)
		mut(&in)
		if _, err := w.store.Save(ctx, in, 1); codeOf(err) != ErrCodeReentry {
			t.Errorf("%s moved without the secret: %v", name, err)
		}
	}
	// A prefix change is not a move.
	in = s3Input(nil)
	in.S3.Prefix = "sub"
	if _, err := w.store.Save(ctx, in, 1); err != nil {
		t.Errorf("prefix: %v", err)
	}
	// Clearing it is refused for a remote target.
	if _, err := w.store.Save(ctx, s3Input(ptr("")), 1); codeOf(err) != ErrCodeSecretRequired {
		t.Errorf("clear: %v", err)
	}
	// Another QINQIN_SECRET cannot open it: undecryptable, re-entry needed.
	other := &Store{DB: w.db, Current: secretbox.NewSealer(bytes.Repeat([]byte{9}, 32)), Policy: w.store.Policy}
	s, _ := other.Load(ctx)
	if s.Secret != SecretUndecryptable {
		t.Fatalf("secret under another QINQIN_SECRET = %s", s.Secret)
	}
	if _, err := other.Save(ctx, s3Input(nil), 1); codeOf(err) != ErrCodeReentry {
		t.Fatalf("save under another secret: %v", err)
	}
	if _, err := other.Prepare(ctx, Net{}); err == nil || CodeOf(err) == "" {
		t.Fatalf("prepare under another secret: %v", err)
	} else if CodeOf(err) != CodeNoKey && CodeOf(err) != CodeSecretUnavailable {
		t.Fatalf("prepare under another secret: %v", err)
	}
	// Without QINQIN_SECRET a credential cannot be stored.
	none := &Store{DB: w.db, Policy: w.store.Policy}
	if _, err := none.Save(ctx, s3Input(ptr("x")), 1); codeOf(err) != ErrCodeSecretUnavailable {
		t.Fatalf("no QINQIN_SECRET: %v", err)
	}
	// The local target drops the credential.
	w.store.LocalDir = t.TempDir()
	got, err = w.store.Save(ctx, Input{Settings: Settings{Target: TargetLocal, Frequency: "daily", Time: "03:00", TimeZone: "UTC", Keep: 7}}, 1)
	if err != nil || got.Secret != SecretNone || got.S3.Endpoint != "" {
		t.Fatalf("local = %+v, %v", got, err)
	}
}

func TestSaveValidation(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	cases := map[string]struct {
		mut  func(*Input)
		code string
	}{
		"target":         {func(i *Input) { i.Target = "ftp" }, ErrCodeTarget},
		"http endpoint":  {func(i *Input) { i.S3.Endpoint = "http://s3.example.com" }, ErrCodeEndpoint},
		"metadata":       {func(i *Input) { i.S3.Endpoint = "https://169.254.169.254" }, ErrCodeEndpoint},
		"region":         {func(i *Input) { i.S3.Region = "EU Central" }, ErrCodeRegion},
		"bucket":         {func(i *Input) { i.S3.Bucket = "Bad_Bucket" }, ErrCodeBucket},
		"prefix":         {func(i *Input) { i.S3.Prefix = "../up" }, ErrCodePrefix},
		"access key":     {func(i *Input) { i.S3.AccessKey = "" }, ErrCodeAccessKey},
		"schedule":       {func(i *Input) { i.Time = "25:00" }, ErrCodeSchedule},
		"zone":           {func(i *Input) { i.TimeZone = "Nowhere/City" }, ErrCodeSchedule},
		"keep 0":         {func(i *Input) { i.Keep = 0 }, ErrCodeKeep},
		"keep 91":        {func(i *Input) { i.Keep = 91 }, ErrCodeKeep},
		"enable no key":  {func(i *Input) { i.Enabled = true }, ErrCodeKeyRequired},
		"no secret":      {func(i *Input) { i.SecretValue = nil }, ErrCodeSecretRequired},
		"newline secret": {func(i *Input) { i.SecretValue = ptr("a\nb") }, ErrCodeSecretRequired},
		"local unset": {func(i *Input) {
			i.Target = TargetLocal
		}, ErrCodeLocalDir},
		"webdav url": {func(i *Input) {
			i.Target = TargetWebDAV
			i.WebDAV = WebDAVSettings{URL: "https://user:pw@dav.example.com/", Username: "me"}
		}, ErrCodeURL},
		"webdav user": {func(i *Input) {
			i.Target = TargetWebDAV
			i.WebDAV = WebDAVSettings{URL: "https://dav.example.com/", Username: "a:b"}
		}, ErrCodeUsername},
	}
	for name, c := range cases {
		in := s3Input(ptr("secret"))
		c.mut(&in)
		if _, err := w.store.Save(ctx, in, 1); codeOf(err) != c.code {
			t.Errorf("%s: %v, want %s", name, err, c.code)
		}
	}
	var n int
	w.db.QueryRow(`SELECT COUNT(*) FROM offsite_backup_settings`).Scan(&n)
	if n != 0 {
		t.Fatal("an invalid save wrote a row")
	}
	// The weekday of a daily schedule is not kept.
	in := s3Input(ptr("secret"))
	in.Weekday = 4
	got, err := w.store.Save(ctx, in, 1)
	if err != nil || got.Weekday != 0 {
		t.Fatalf("daily weekday = %+v, %v", got, err)
	}
}

func TestRotateReSealsWithTheNewSecret(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	if _, err := w.store.Save(ctx, s3Input(ptr("rotate-me")), 1); err != nil {
		t.Fatal(err)
	}
	newer := secretbox.NewSealer(bytes.Repeat([]byte{8}, 32))
	rot := &Store{DB: w.db, Current: newer, Previous: w.store.Current, Policy: w.store.Policy}
	if n, err := rot.Rotate(ctx); err != nil || n != 1 {
		t.Fatalf("rotate = %d, %v", n, err)
	}
	only := &Store{DB: w.db, Current: newer, Policy: w.store.Policy}
	r, _ := only.load(ctx)
	if got, err := only.open(r); err != nil || got != "rotate-me" {
		t.Fatalf("after rotation = %q, %v", got, err)
	}
}

func TestDefaultsAndKeyRow(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	s, err := w.store.Load(ctx)
	if err != nil || s.Target != TargetS3 || s.Keep != 7 || s.Key != nil || s.Enabled {
		t.Fatalf("defaults = %+v, %v", s, err)
	}
	k := w.key()
	s, _ = w.store.Load(ctx)
	if s.Key == nil || s.Key.ID != k.ID || s.Enabled {
		t.Fatalf("after a key = %+v", s)
	}
	if strings.Contains(strings.ToLower(s.Key.ID), "age") {
		t.Fatal("the key id is the recipient")
	}
	if _, err := w.store.Prepare(ctx, Net{}); CodeOf(err) != CodeNotConfigured {
		t.Fatalf("prepare without a target: %v", err)
	}
}

// TestPausedByRestoreIsClearedBySaving (#579): the flag a server backup's
// copy sets reads true until an admin saves the settings; a new key does not
// clear it.
func TestPausedByRestoreIsClearedBySaving(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	if p, err := w.store.PausedByRestore(ctx); err != nil || p {
		t.Fatalf("no settings: %v, %v", p, err)
	}
	w.key()
	if _, err := w.store.DB.ExecContext(ctx, `UPDATE offsite_backup_settings SET paused_by_restore = 1`); err != nil {
		t.Fatal(err)
	}
	if p, _ := w.store.PausedByRestore(ctx); !p {
		t.Fatal("the flag of a restored copy does not read")
	}
	w.key()
	if p, _ := w.store.PausedByRestore(ctx); !p {
		t.Fatal("a new key cleared the flag")
	}
	if _, err := w.store.Save(ctx, s3Input(ptr("the-s3-secret")), 1); err != nil {
		t.Fatal(err)
	}
	if p, _ := w.store.PausedByRestore(ctx); p {
		t.Fatal("saving the settings did not clear the flag")
	}
}
