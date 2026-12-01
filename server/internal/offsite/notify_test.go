package offsite

import (
	"context"
	"slices"
	"testing"
)

func TestAdminRecipientsAreActiveAdminsWithAConfirmedAddress(t *testing.T) {
	w := newWorld(t) // alice (1) is an admin without an address
	for _, q := range []string{
		`INSERT INTO users (username, hash, admin, updated_at, email, email_norm, email_verified_at) VALUES ('bob', 'x', 1, 't', 'bob@example.org', 'bob@example.org', 't')`,
		`INSERT INTO users (username, hash, admin, updated_at, email, email_norm) VALUES ('carol', 'x', 1, 't', 'carol@example.org', 'carol@example.org')`,
		`INSERT INTO users (username, hash, admin, updated_at, email, email_norm, email_verified_at, disabled_at) VALUES ('dan', 'x', 1, 't', 'dan@example.org', 'dan@example.org', 't', 't')`,
		`INSERT INTO users (username, hash, admin, updated_at, email, email_norm, email_verified_at) VALUES ('erin', 'x', 0, 't', 'erin@example.org', 'erin@example.org', 't')`,
	} {
		if _, err := w.db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	got, err := AdminRecipients(context.Background(), w.db)
	if err != nil {
		t.Fatal(err)
	}
	var mails []string
	for _, r := range got {
		mails = append(mails, r.Email)
	}
	if !slices.Equal(mails, []string{"bob@example.org"}) {
		t.Fatalf("recipients = %v", mails)
	}
}
