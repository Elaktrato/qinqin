package ai

import (
	"context"
	"errors"
	"testing"
	"time"

	"qinqin/internal/dbtest"
)

// The server's key (#342): stored sealed, described without the key, bound
// to its provider (and a custom endpoint's address), rotated, removed with
// its custom endpoint.

func TestServerKeyStore(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	ks := &ServerKeyStore{DB: sqlDB, Current: NewSealer(secretBytes(1, 32)), Now: time.Now}
	if _, err := ks.Info(ctx); !errors.Is(err, ErrNoKey) {
		t.Fatalf("Info without a key = %v", err)
	}
	if err := ks.SetModel(ctx, "m"); !errors.Is(err, ErrNoKey) {
		t.Errorf("SetModel without a key = %v", err)
	}
	if err := ks.Put(ctx, "anthropic", testKey, "claude-haiku-5-5", PutOptions{}); err != nil {
		t.Fatal(err)
	}
	info, err := ks.Info(ctx)
	if err != nil || info.Provider != "anthropic" || info.Hint != "…1234" || info.State != KeyOK || info.Model != "claude-haiku-5-5" || info.LastUsedAt != nil {
		t.Fatalf("info = %+v, %v", info, err)
	}
	creds, provider, err := ks.Credentials(ctx)
	if err != nil || creds.APIKey != testKey || creds.Model != "claude-haiku-5-5" || provider != "anthropic" {
		t.Fatalf("credentials: %v %v", provider, err)
	}
	if info, _ = ks.Info(ctx); info.LastUsedAt == nil {
		t.Error("last_used_at not stamped")
	}
	if err := ks.SetModel(ctx, "claude-opus-5-5"); err != nil {
		t.Fatal(err)
	}
	if err := ks.SetModel(ctx, "bad model"); err == nil {
		t.Error("an invalid model was accepted")
	}
	// Bound to the provider: moving the row to another provider makes it unreadable.
	if _, err := sqlDB.Exec(`UPDATE ai_server_key SET provider = 'openai'`); err != nil {
		t.Fatal(err)
	}
	if info, _ = ks.Info(ctx); info.State != KeyUndecryptable {
		t.Errorf("a key moved to another provider reads as %s", info.State)
	}
	if _, _, err := ks.Credentials(ctx); !errors.Is(err, ErrKeyUndecryptable) {
		t.Errorf("credentials of a moved key = %v", err)
	}
	// Replacing it stores one row; an empty key needs AllowEmptyKey.
	if err := ks.Put(ctx, "openai", "", "gpt-x", PutOptions{}); err == nil {
		t.Error("an empty key was stored")
	}
	if err := ks.Put(ctx, "openai", testKey, "gpt-x", PutOptions{}); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, sqlDB, `SELECT COUNT(*) FROM ai_server_key`); n != 1 {
		t.Errorf("%d rows", n)
	}
	if err := DeleteServerKey(ctx, sqlDB); err != nil {
		t.Fatal(err)
	}
	if _, err := ks.Info(ctx); !errors.Is(err, ErrNoKey) {
		t.Errorf("Info after the delete = %v", err)
	}
}

func TestServerKeyRotate(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	old := &ServerKeyStore{DB: sqlDB, Current: NewSealer(secretBytes(1, 32))}
	if err := old.Put(ctx, "anthropic", testKey, "m", PutOptions{}); err != nil {
		t.Fatal(err)
	}
	cur := &ServerKeyStore{DB: sqlDB, Current: NewSealer(secretBytes(2, 32)), Previous: old.Current}
	n, err := cur.Rotate(ctx)
	if err != nil || n != 1 {
		t.Fatalf("rotated %d, %v", n, err)
	}
	fresh := &ServerKeyStore{DB: sqlDB, Current: cur.Current}
	if creds, _, err := fresh.Credentials(ctx); err != nil || creds.APIKey != testKey {
		t.Errorf("after the rotation: %v", err)
	}
}

func TestServerKeyOfACustomEndpoint(t *testing.T) {
	cs, sqlDB := newCustom(t)
	ctx := context.Background()
	sp, err := cs.Create(ctx, 1, validInput())
	if err != nil {
		t.Fatal(err)
	}
	reg := &Registry{Custom: cs}
	ks := &ServerKeyStore{DB: sqlDB, Current: NewSealer(secretBytes(1, 32)), AADFor: reg.ServerAADFor}
	if err := ks.Put(ctx, sp.ID, testKey, "m", PutOptions{}); err != nil {
		t.Fatal(err)
	}
	if info, _ := ks.Info(ctx); info.State != KeyOK {
		t.Fatalf("state %s", info.State)
	}
	// Repointing the endpoint's address leaves the key unreadable.
	if _, err := sqlDB.Exec(`UPDATE ai_custom_providers SET base_url = 'https://elsewhere.example/v1' WHERE id = ?`, sp.ID); err != nil {
		t.Fatal(err)
	}
	if info, _ := ks.Info(ctx); info.State != KeyUndecryptable {
		t.Errorf("a repointed endpoint's key reads as %s", info.State)
	}
	if err := ks.Put(ctx, "custom-nope", testKey, "m", PutOptions{}); err == nil {
		t.Error("a key for an unknown endpoint was stored")
	}
	if err := DeleteCustomProvider(ctx, sqlDB, sp.ID); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, sqlDB, `SELECT COUNT(*) FROM ai_server_key`); n != 0 {
		t.Error("the server's key outlived its endpoint")
	}
}

func TestServerForResolvesTheServerKey(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	reg := &Registry{Custom: &CustomStore{DB: sqlDB}}
	svc := &Service{Fake: true, Registry: reg, Secret: SecretOK,
		ServerKey: &ServerKeyStore{DB: sqlDB, Current: NewSealer(secretBytes(3, 32)), AADFor: reg.ServerAADFor}}
	if _, _, _, err := svc.ServerFor(ctx); !errors.Is(err, ErrNoServerKey) {
		t.Errorf("without a key: %v", err)
	}
	if _, ok, err := svc.ServerDescription(ctx); ok || err != nil {
		t.Errorf("description without a key: %v %v", ok, err)
	}
	if err := svc.ServerKey.Put(ctx, "openai", testKey, "gpt-4o-mini", PutOptions{}); err != nil {
		t.Fatal(err)
	}
	_, spec, creds, err := svc.ServerFor(ctx)
	if err != nil || spec.ID != "openai" || creds.Provider != "openai" || creds.APIKey != testKey || creds.Model != "gpt-4o-mini" {
		t.Fatalf("ServerFor: %s %v", spec.ID, err)
	}
	desc, ok, err := svc.ServerDescription(ctx)
	if err != nil || !ok || desc.Provider != "openai" || desc.Name == "" || !desc.Speech {
		t.Errorf("description %+v %v %v", desc, ok, err)
	}
	if _, _, _, err := svc.ServerSpeakerFor(ctx, "gemini"); !errors.Is(err, ErrNoServerKey) {
		t.Errorf("a voice of another provider: %v", err)
	}
	reg.Enabled = map[string]bool{"anthropic": true}
	if _, ok, _ := svc.ServerDescription(ctx); ok {
		t.Error("a turned-off provider's key reads as usable")
	}
	var nilSvc *Service
	if _, _, _, err := nilSvc.ServerFor(ctx); !errors.Is(err, ErrNoServerKey) {
		t.Errorf("nil service: %v", err)
	}
}
