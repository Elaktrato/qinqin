package safety_test

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"testing"

	"qinqin/internal/dbx"
	"qinqin/internal/groups"
	// The registered content kinds (rules.json "kinds") as the server has them.
	_ "qinqin/internal/corrections"
	_ "qinqin/internal/journalshare"
	_ "qinqin/internal/libraryshare"
	"qinqin/internal/safety"
	_ "qinqin/internal/shareddecks"
	_ "qinqin/internal/sharednotes"
)

func readFixture(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile("../../../docs/contracts/safety/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}

// rules.json names the store's lists.
func TestRulesFixture(t *testing.T) {
	var f struct {
		Reasons       []string       `json:"reasons"`
		Actions       []string       `json:"actions"`
		Kinds         []string       `json:"kinds"`
		ReservedKinds []string       `json:"reservedKinds"`
		Limits        map[string]int `json:"limits"`
	}
	readFixture(t, "rules.json", &f)
	if !slices.Equal(f.Reasons, safety.Reasons()) {
		t.Errorf("reasons %v, store %v", f.Reasons, safety.Reasons())
	}
	if !slices.Equal(f.Actions, safety.Actions()) {
		t.Errorf("actions %v, store %v", f.Actions, safety.Actions())
	}
	if !slices.Equal(f.Kinds, safety.Kinds()) {
		t.Errorf("kinds %v, store %v", f.Kinds, safety.Kinds())
	}
	if !slices.Equal(f.ReservedKinds, safety.ReservedKinds()) {
		t.Errorf("reserved kinds %v, store %v", f.ReservedKinds, safety.ReservedKinds())
	}
	if f.Limits["note"] != safety.MaxNoteRunes || f.Limits["message"] != safety.MaxMessageRunes || f.Limits["queue"] != safety.MaxList {
		t.Errorf("limits %v", f.Limits)
	}
}

// interact.json replayed against a store.
func TestInteractFixture(t *testing.T) {
	var f struct {
		Cases []struct {
			Name      string      `json:"name"`
			Blocks    [][2]string `json:"blocks"`
			NoContact []string    `json:"noContact"`
			A, B      string
			Want      bool `json:"want"`
		} `json:"cases"`
	}
	readFixture(t, "interact.json", &f)
	if len(f.Cases) < 10 {
		t.Fatalf("only %d cases", len(f.Cases))
	}
	for _, c := range f.Cases {
		t.Run(c.Name, func(t *testing.T) {
			w := newWorld(t)
			// The fixture's world: dan and eve in the club without a group
			// admin (newWorld put ann there; she leaves), zoe disabled.
			w.g.Remove(ctx, w.root, w.club, w.ann, false)
			w.g.SetMember(ctx, w.root, w.club, w.eve, groups.RoleMember)
			ids := map[string]int64{"root": w.root, "ann": w.ann, "ben": w.ben, "cat": w.cat, "dan": w.dan, "eve": w.eve, "nobody": 9999}
			ids["zoe"] = user(t, w.db, "zoe")
			w.db.Exec(`UPDATE users SET disabled_at = 't' WHERE id = ?`, ids["zoe"])
			for _, b := range c.Blocks {
				if _, err := w.db.Exec(`INSERT INTO user_blocks (user_id, target_id, created_at) VALUES (?, ?, 't')`, ids[b[0]], ids[b[1]]); err != nil {
					t.Fatal(err)
				}
			}
			w.s.Contact = func(_ context.Context, _ dbx.Querier, id int64) (bool, error) {
				for _, n := range c.NoContact {
					if ids[n] == id {
						return false, nil
					}
				}
				return true, nil
			}
			got, err := w.s.CanInteract(ctx, ids[c.A], ids[c.B])
			if err != nil {
				t.Fatal(err)
			}
			if got != c.Want {
				t.Errorf("CanInteract(%s, %s) = %v, want %v", c.A, c.B, got, c.Want)
			}
		})
	}
}
