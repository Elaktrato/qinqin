package announcements_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"qinqin/internal/announcements"
	"qinqin/internal/dbtest"
	"qinqin/internal/groups"
)

const contractDir = "../../../docs/contracts/announcements"

func readFixture(t *testing.T, name string, v any) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(contractDir, name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// visibility.json: every case in a fresh world with groups A and B.
func TestVisibilityContract(t *testing.T) {
	var fx struct {
		Now   string `json:"now"`
		Cases []struct {
			Name         string `json:"name"`
			Announcement struct {
				Owner    *string  `json:"owner"`
				Audience string   `json:"audience"`
				Groups   []string `json:"groups"`
				Severity string   `json:"severity"`
				StartsAt string   `json:"startsAt"`
				EndsAt   *string  `json:"endsAt"`
			} `json:"announcement"`
			Reader    map[string]string `json:"reader"`
			Dismissed bool              `json:"dismissed"`
			Listed    bool              `json:"listed"`
			Active    bool              `json:"active"`
			Banner    bool              `json:"banner"`
			Public    bool              `json:"public"`
		} `json:"cases"`
	}
	readFixture(t, "visibility.json", &fx)
	now, err := time.Parse(time.RFC3339, fx.Now)
	if err != nil || len(fx.Cases) < 10 {
		t.Fatalf("now %q, %d cases", fx.Now, len(fx.Cases))
	}
	for _, c := range fx.Cases {
		t.Run(c.Name, func(t *testing.T) {
			db := dbtest.Open(t)
			at := now.Add(-48 * time.Hour)
			clock := func() time.Time { return at }
			gs := &groups.Store{DB: db, Now: clock}
			st := &announcements.Store{DB: db, Now: clock}
			root, reader, other := user(t, db, "root"), user(t, db, "reader"), user(t, db, "other")
			db.Exec(`UPDATE users SET admin = 1 WHERE id = ?`, root)
			ids := map[string]int64{}
			for _, name := range []string{"A", "B"} {
				g, err := gs.Create(ctx, root, name, "")
				if err != nil {
					t.Fatal(err)
				}
				ids[name] = g.ID
				if _, _, err := gs.SetMember(ctx, root, g.ID, other, groups.RoleGroupAdmin); err != nil {
					t.Fatal(err)
				}
				switch c.Reader[name] {
				case "active":
					_, _, err = gs.SetMember(ctx, root, g.ID, reader, groups.RoleMember)
				case "pending":
					_, _, err = gs.Request(ctx, other, g.ID, "reader")
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			a := c.Announcement
			in := announcements.Input{Audience: a.Audience, Severity: a.Severity, Lang: "en", Title: c.Name, Body: "b", StartsAt: &a.StartsAt, EndsAt: a.EndsAt}
			sc := announcements.ServerScope
			actor := root
			if a.Owner != nil {
				sc, actor, in.Audience = announcements.GroupScope(ids[*a.Owner]), other, ""
			} else {
				for _, g := range a.Groups {
					in.GroupIDs = append(in.GroupIDs, ids[g])
				}
			}
			made, err := st.Create(ctx, actor, sc, in)
			if err != nil {
				t.Fatal(err)
			}
			if c.Dismissed {
				at = now
				if err := st.Dismiss(ctx, reader, made.ID); err != nil {
					t.Fatal(err)
				}
			}
			list, err := announcements.Visible(ctx, db, reader, now)
			if err != nil {
				t.Fatal(err)
			}
			i := slices.IndexFunc(list, func(it announcements.Item) bool { return it.ID == made.ID })
			if (i >= 0) != c.Listed {
				t.Fatalf("listed = %v, want %v", i >= 0, c.Listed)
			}
			if i >= 0 {
				it := list[i]
				if it.Active != c.Active || it.Dismissed != c.Dismissed || (it.Active && !it.Dismissed) != c.Banner {
					t.Errorf("active %v dismissed %v, want active %v banner %v", it.Active, it.Dismissed, c.Active, c.Banner)
				}
			} else if c.Banner {
				t.Error("an unlisted announcement cannot be a banner")
			}
			pub, err := announcements.Public(ctx, db, now)
			if err != nil {
				t.Fatal(err)
			}
			if got := len(pub) == 1 && pub[0].ID == made.ID; got != c.Public {
				t.Errorf("public = %v, want %v", got, c.Public)
			}
		})
	}
}

// body.json: the server accepts exactly the valid bodies.
func TestBodyContract(t *testing.T) {
	var fx struct {
		Cases []struct {
			Name  string `json:"name"`
			Text  string `json:"text"`
			Valid bool   `json:"valid"`
		} `json:"cases"`
	}
	readFixture(t, "body.json", &fx)
	if len(fx.Cases) < 10 {
		t.Fatalf("%d cases", len(fx.Cases))
	}
	for _, c := range fx.Cases {
		got, err := announcements.CleanBody(c.Text)
		if (err == nil) != c.Valid {
			t.Errorf("%s: CleanBody error %v, want valid %v", c.Name, err, c.Valid)
		}
		if err == nil && got != c.Text {
			t.Errorf("%s: stored %q, the fixture's text is %q (fixtures hold trimmed bodies)", c.Name, got, c.Text)
		}
	}
}
