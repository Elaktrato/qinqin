package auth_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"qinqin/internal/auth"
)

func testCred(n byte) webauthn.Credential {
	return webauthn.Credential{
		ID:                bytes.Repeat([]byte{n}, 16),
		PublicKey:         []byte{0xa5, n},
		AttestationFormat: "none",
		Transport:         []protocol.AuthenticatorTransport{"internal", "hybrid"},
		Flags:             webauthn.CredentialFlags{UserPresent: true, UserVerified: true, BackupEligible: true, BackupState: true},
		Authenticator:     webauthn.Authenticator{AAGUID: bytes.Repeat([]byte{1}, 16), SignCount: 3},
	}
}

func TestPasskeyHandleIsRandomStableAndResolvable(t *testing.T) {
	sqlDB, _ := usersFixture(t)
	ctx := context.Background()
	a, b := mkUser(t, sqlDB, "alice", false), mkUser(t, sqlDB, "bob", false)
	if h, err := auth.PasskeyHandle(ctx, sqlDB, a, false); err != nil || h != nil {
		t.Fatalf("no handle before the first registration: %x %v", h, err)
	}
	ha, err := auth.PasskeyHandle(ctx, sqlDB, a, true)
	if err != nil || len(ha) != 32 {
		t.Fatalf("handle %x %v", ha, err)
	}
	again, _ := auth.PasskeyHandle(ctx, sqlDB, a, true)
	hb, _ := auth.PasskeyHandle(ctx, sqlDB, b, true)
	if !bytes.Equal(ha, again) || bytes.Equal(ha, hb) {
		t.Fatal("the handle must be stable per user and differ between users")
	}
	if bytes.Contains(ha, []byte(fmt.Sprint(a))) && len(ha) < 8 {
		t.Fatal("handle derived from the id")
	}
	if uid, err := auth.UserByPasskeyHandle(ctx, sqlDB, hb); err != nil || uid != b {
		t.Fatalf("resolve = %d %v", uid, err)
	}
	if _, err := auth.UserByPasskeyHandle(ctx, sqlDB, bytes.Repeat([]byte{9}, 32)); !errors.Is(err, auth.ErrPasskeyNotFound) {
		t.Fatalf("unknown handle: %v", err)
	}
}

func TestAddPasskeyStoresOnlyPublicDataAndIssuesRecoveryCodesOnce(t *testing.T) {
	sqlDB, _ := usersFixture(t)
	ctx := context.Background()
	uid := mkUser(t, sqlDB, "alice", false)
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	pk, codes, err := auth.AddPasskey(ctx, sqlDB, uid, "  Laptop  ", testCred(1), at)
	if err != nil {
		t.Fatal(err)
	}
	if pk.Name != "Laptop" || pk.CreatedAt != "2026-12-01T10:00:00Z" || pk.LastUsedAt != nil || !pk.BackedUp || len(pk.Transports) != 2 {
		t.Fatalf("passkey %+v", pk)
	}
	if len(codes) != auth.RecoveryCodeCount {
		t.Fatalf("the first passkey of an account without codes issues a set, got %d", len(codes))
	}
	_, codes2, err := auth.AddPasskey(ctx, sqlDB, uid, "Phone", testCred(2), at)
	if err != nil || codes2 != nil {
		t.Fatalf("a second passkey keeps the codes: %v %v", codes2, err)
	}
	if _, _, err := auth.AddPasskey(ctx, sqlDB, uid, "Again", testCred(2), at); !errors.Is(err, auth.ErrPasskeyExists) {
		t.Fatalf("duplicate credential id: %v", err)
	}
	for _, bad := range []string{"", "   ", string(bytes.Repeat([]byte("x"), 65))} {
		if _, _, err := auth.AddPasskey(ctx, sqlDB, uid, bad, testCred(3), at); !errors.Is(err, auth.ErrPasskeyName) {
			t.Fatalf("name %q: %v", bad, err)
		}
	}
	st, err := auth.LoadMFAState(ctx, sqlDB, uid)
	if err != nil || st.Passkeys != 2 || st.RecoveryCodesLeft != auth.RecoveryCodeCount {
		t.Fatalf("state %+v %v", st, err)
	}
	creds, err := auth.PasskeyCredentials(ctx, sqlDB, uid)
	if err != nil || len(creds) != 2 || !bytes.Equal(creds[0].PublicKey, []byte{0xa5, 1}) || !creds[0].Flags.BackupEligible ||
		creds[0].Authenticator.SignCount != 3 || creds[0].AttestationFormat != "none" {
		t.Fatalf("credentials %+v %v", creds, err)
	}
	var audited int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'passkey_added'`).Scan(&audited)
	if audited != 2 {
		t.Fatalf("audit rows %d", audited)
	}
}

func TestAddPasskeyLimit(t *testing.T) {
	sqlDB, _ := usersFixture(t)
	ctx := context.Background()
	uid := mkUser(t, sqlDB, "alice", false)
	for i := 0; i < auth.MaxPasskeys; i++ {
		if _, _, err := auth.AddPasskey(ctx, sqlDB, uid, "k", testCred(byte(10+i)), time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := auth.AddPasskey(ctx, sqlDB, uid, "k", testCred(99), time.Now()); !errors.Is(err, auth.ErrPasskeyLimit) {
		t.Fatalf("limit: %v", err)
	}
}

func TestRenameAndRemovePasskeyAreOwnOnly(t *testing.T) {
	sqlDB, _ := usersFixture(t)
	ctx := context.Background()
	a, b := mkUser(t, sqlDB, "alice", false), mkUser(t, sqlDB, "bob", false)
	pa, _, _ := auth.AddPasskey(ctx, sqlDB, a, "A", testCred(1), time.Now())
	if err := auth.RenamePasskey(ctx, sqlDB, b, pa.ID, "stolen"); !errors.Is(err, auth.ErrPasskeyNotFound) {
		t.Fatalf("rename of another user's passkey: %v", err)
	}
	if err := auth.RemovePasskey(ctx, sqlDB, b, pa.ID); !errors.Is(err, auth.ErrPasskeyNotFound) {
		t.Fatalf("remove of another user's passkey: %v", err)
	}
	if err := auth.RenamePasskey(ctx, sqlDB, a, pa.ID, "Work key"); err != nil {
		t.Fatal(err)
	}
	list, _ := auth.ListPasskeys(ctx, sqlDB, a)
	if len(list) != 1 || list[0].Name != "Work key" {
		t.Fatalf("list %+v", list)
	}
	if other, _ := auth.ListPasskeys(ctx, sqlDB, b); len(other) != 0 {
		t.Fatalf("bob sees %+v", other)
	}
	// The last passkey of an account without an authenticator takes the
	// recovery codes with it.
	if err := auth.RemovePasskey(ctx, sqlDB, a, pa.ID); err != nil {
		t.Fatal(err)
	}
	if n, _ := auth.RecoveryCodesLeft(ctx, sqlDB, a); n != 0 {
		t.Fatalf("codes left %d", n)
	}
	var audited int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action IN ('passkey_renamed', 'passkey_removed')`).Scan(&audited)
	if audited != 2 {
		t.Fatalf("audit rows %d", audited)
	}
}

func TestRemovingTheAuthenticatorKeepsCodesWhilePasskeysRemain(t *testing.T) {
	m, uid := mfaFixture(t)
	ctx := context.Background()
	at := time.Now()
	enrol(t, m, uid, at)
	if _, codes, err := auth.AddPasskey(ctx, m.DB, uid, "Key", testCred(1), at); err != nil || codes != nil {
		t.Fatalf("an account with codes keeps them: %v %v", codes, err)
	}
	if err := auth.DisableTOTP(ctx, m.DB, uid); err != nil {
		t.Fatal(err)
	}
	if n, _ := auth.RecoveryCodesLeft(ctx, m.DB, uid); n != auth.RecoveryCodeCount {
		t.Fatalf("codes left %d: the passkey still needs them", n)
	}
	st, _ := auth.LoadMFAState(ctx, m.DB, uid)
	if st.TOTP || st.Passkeys != 1 || st.RecoveryCodesLeft != auth.RecoveryCodeCount {
		t.Fatalf("state %+v", st)
	}
}

func TestRecordPasskeyUse(t *testing.T) {
	sqlDB, _ := usersFixture(t)
	ctx := context.Background()
	uid := mkUser(t, sqlDB, "alice", false)
	auth.AddPasskey(ctx, sqlDB, uid, "A", testCred(1), time.Now())
	c := testCred(1)
	c.Authenticator.SignCount = 9
	c.Flags.BackupState = false
	at := time.Date(2026, 12, 1, 11, 0, 0, 0, time.UTC)
	if err := auth.RecordPasskeyUse(ctx, sqlDB, uid, c, at); err != nil {
		t.Fatal(err)
	}
	creds, _ := auth.PasskeyCredentials(ctx, sqlDB, uid)
	if creds[0].Authenticator.SignCount != 9 || creds[0].Flags.BackupState {
		t.Fatalf("not updated: %+v", creds[0])
	}
	list, _ := auth.ListPasskeys(ctx, sqlDB, uid)
	if list[0].LastUsedAt == nil || *list[0].LastUsedAt != "2026-12-01T11:00:00Z" {
		t.Fatalf("last used %v", list[0].LastUsedAt)
	}
	// A counter can never go back through this path.
	c.Authenticator.SignCount = 4
	auth.RecordPasskeyUse(ctx, sqlDB, uid, c, at)
	creds, _ = auth.PasskeyCredentials(ctx, sqlDB, uid)
	if creds[0].Authenticator.SignCount != 9 {
		t.Fatalf("counter went back to %d", creds[0].Authenticator.SignCount)
	}
}

func TestResetMFARemovesEveryPasskey(t *testing.T) {
	sqlDB, users := usersFixture(t)
	ctx := context.Background()
	admin := mkUser(t, sqlDB, "root", true)
	uid := mkUser(t, sqlDB, "alice", false)
	auth.AddPasskey(ctx, sqlDB, uid, "A", testCred(1), time.Now())
	auth.AddPasskey(ctx, sqlDB, uid, "B", testCred(2), time.Now())
	if err := users.ResetUserMFA(ctx, admin, uid); err != nil {
		t.Fatal(err)
	}
	st, _ := auth.LoadMFAState(ctx, sqlDB, uid)
	if st.Passkeys != 0 || st.RecoveryCodesLeft != 0 {
		t.Fatalf("state after reset %+v", st)
	}
	var detail string
	sqlDB.QueryRow(`SELECT detail FROM auth_audit WHERE action = 'mfa_reset'`).Scan(&detail)
	if detail == "" || !bytes.Contains([]byte(detail), []byte(`"passkeys":2`)) {
		t.Fatalf("audit detail %s", detail)
	}
}
