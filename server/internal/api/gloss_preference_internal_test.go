package api

import (
	"net/http/httptest"
	"testing"

	"qinqin/internal/dbtest"
)

// The gloss language a server list prefers: the account's interface
// language, else Accept-Language, against the interface languages; en.
func TestGlossPreference(t *testing.T) {
	sqlDB := dbtest.Open(t)
	s := &server{db: sqlDB}
	res, err := sqlDB.Exec(`INSERT INTO users (username, hash, admin, updated_at, created_at, interface_language)
		VALUES ('gloss-de', 'x', 0, 't', 't', 'de')`)
	if err != nil {
		t.Fatal(err)
	}
	de, _ := res.LastInsertId()
	res, err = sqlDB.Exec(`INSERT INTO users (username, hash, admin, updated_at, created_at) VALUES ('gloss-none', 'x', 0, 't', 't')`)
	if err != nil {
		t.Fatal(err)
	}
	none, _ := res.LastInsertId()
	for _, c := range []struct {
		name   string
		user   int64
		accept string
		want   string
	}{
		{"anonymous, no header", 0, "", "en"},
		{"anonymous, Spanish browser", 0, "es-MX,es;q=0.9,en;q=0.5", "es"},
		{"anonymous, unsupported language", 0, "fr", "en"},
		{"account setting wins", de, "es", "de"},
		{"no account setting: the browser", none, "ja", "ja"},
	} {
		r := httptest.NewRequest("GET", "/api/search", nil)
		if c.accept != "" {
			r.Header.Set("Accept-Language", c.accept)
		}
		if got := s.glossPreferenceOf(r, c.user); got != c.want {
			t.Errorf("%s: glossPreference = %q, want %q", c.name, got, c.want)
		}
	}
}
