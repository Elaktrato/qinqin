package api

import (
	"net/http/httptest"
	"testing"

	"qinqin/internal/dbtest"
)

// The gloss language a server answer prefers: the account's interface
// language, else Accept-Language, against the interface languages; en when
// none matches. The shared form (sharedGlossPreference) is en also when no
// live server dictionary is glossed in the language picked.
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
		shared string
	}{
		{"anonymous, no header", 0, "", "", "en", "en"},
		{"anonymous, Spanish browser", 0, "es-MX,es;q=0.9,en;q=0.5", "", "es", "es"},
		{"anonymous, unsupported language", 0, "fr", "", "en", "en"},
		{"account setting wins", de, "es", "", "de", "de"},
		{"no account setting: the browser", none, "", "ja", "ja", "ja"},
		{"the web app's interface language wins", de, "es", "ja", "ja", "ja"},
		{"the header negotiated", 0, "", "es-MX", "es", "es"},
		{"the header in English", de, "", "en", "en", "en"},
		{"an unknown header is ignored", de, "", "fr", "de", "de"},
		{"a malformed header is ignored", 0, "es", "!!", "es", "es"},
		{"no dictionary glossed in it: English when shared", 0, "", "zh-Hans", "zh-Hans", "en"},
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
		for _, includeLocal := range []bool{false, true} {
			if got := s.sharedGlossPreference(r, c.user, includeLocal); got != c.shared {
				t.Errorf("%s: sharedGlossPreference(local %v) = %q, want %q", c.name, includeLocal, got, c.shared)
			}
		}
	}
}

// sharedGlossPreference reads the dictionaries per request: an install, a
// soft delete and a reinstall within one second each count at once. A
// personal or group dictionary never counts: it is not part of an answer
// shared by every user. A local server dictionary counts only for the
// answers of signed-in callers (includeLocal: frequency decks), not for the
// character list an anonymous caller gets too.
func TestSharedGlossPreferenceFollowsTheDictionaries(t *testing.T) {
	sqlDB := dbtest.Open(t)
	s := &server{db: sqlDB}
	shared := func(includeLocal bool) string {
		r := httptest.NewRequest("GET", "/api/characters", nil)
		r.Header.Set(InterfaceLanguageHeader, "es")
		return s.sharedGlossPreference(r, 0, includeLocal)
	}
	both := func(want string) [2]string { return [2]string{want, want} }
	check := func(what string, want [2]string) {
		t.Helper()
		for i, includeLocal := range []bool{false, true} {
			if got := shared(includeLocal); got != want[i] {
				t.Errorf("%s (local %v): %q, want %q", what, includeLocal, got, want[i])
			}
		}
	}
	check("no dictionary", both("en"))
	for _, d := range []struct{ name, scope string }{
		{"personal", "personal"},
		{"group", "group"},
	} {
		if _, err := sqlDB.Exec(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at, gloss_language, scope, local)
			VALUES (?, ?, '1', 'x', 'x', 't', 'es', ?, 1)`, "p-"+d.name, d.name, d.scope); err != nil {
			t.Fatal(err)
		}
		check("a "+d.name+" Spanish dictionary", both("en"))
	}
	var localID int64
	if err := sqlDB.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at, gloss_language, scope, local)
		VALUES ('p-local', 'local server', '1', 'x', 'x', 't', 'es', 'server', 1) RETURNING id`).Scan(&localID); err != nil {
		t.Fatal(err)
	}
	check("a local server Spanish dictionary", [2]string{"en", "es"})
	if _, err := sqlDB.Exec(`UPDATE dictionaries SET deleted_at = 't' WHERE id = ?`, localID); err != nil {
		t.Fatal(err)
	}
	check("the local server dictionary uninstalled", both("en"))
	var id int64
	if err := sqlDB.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at, gloss_language)
		VALUES ('d-es', 'd es', '1', 'x', 'x', 't', 'es') RETURNING id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	check("installed", both("es"))
	if _, err := sqlDB.Exec(`UPDATE dictionaries SET deleted_at = 't' WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	check("uninstalled", both("en"))
	if _, err := sqlDB.Exec(`UPDATE dictionaries SET deleted_at = NULL WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	check("reinstalled", both("es"))
}
