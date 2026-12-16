package api

import (
	"net/http/httptest"
	"testing"

	"qinqin/internal/dbtest"
)

// The gloss language a server list prefers: the account's interface
// language, else Accept-Language, against the interface languages; en,
// also when no live dictionary is glossed in the language picked.
func TestGlossPreference(t *testing.T) {
	sqlDB := dbtest.Open(t)
	s := &server{db: sqlDB}
	for _, l := range []string{"en", "de", "es", "ja"} {
		if _, err := sqlDB.Exec(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at, gloss_language)
			VALUES (?, ?, '1', 'x', 'x', 't', ?)`, "d-"+l, "d-"+l, l); err != nil {
			t.Fatal(err)
		}
	}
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
		header string
		want   string
	}{
		{"anonymous, no header", 0, "", "", "en"},
		{"anonymous, Spanish browser", 0, "es-MX,es;q=0.9,en;q=0.5", "", "es"},
		{"anonymous, unsupported language", 0, "fr", "", "en"},
		{"account setting wins", de, "es", "", "de"},
		{"no account setting: the browser", none, "", "ja", "ja"},
		{"the web app's interface language wins", de, "es", "ja", "ja"},
		{"the header negotiated", 0, "", "es-MX", "es"},
		{"the header in English", de, "", "en", "en"},
		{"an unknown header is ignored", de, "", "fr", "de"},
		{"a malformed header is ignored", 0, "es", "!!", "es"},
		{"no dictionary glossed in it: English", 0, "", "zh-Hans", "en"},
	} {
		r := httptest.NewRequest("GET", "/api/search", nil)
		if c.accept != "" {
			r.Header.Set("Accept-Language", c.accept)
		}
		if c.header != "" {
			r.Header.Set(InterfaceLanguageHeader, c.header)
		}
		if got := s.glossPreferenceOf(r, c.user); got != c.want {
			t.Errorf("%s: glossPreference = %q, want %q", c.name, got, c.want)
		}
	}
}
