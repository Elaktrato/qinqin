package api

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"strings"
	"sync"

	"qinqin/internal/auth"
	"qinqin/internal/i18n"
	"qinqin/internal/lexicon"
	"qinqin/internal/mail"
)

// glossPreference is the gloss language a server answer that picks one
// gloss of a word (a list's gloss, a search hit's glosses, a character's
// meaning) prefers (lexicon.PreferGlossLanguage): the caller's interface
// language — the web app's resolved one (InterfaceLanguageHeader: it may be
// a workspace's own), else the account's stored setting when signed in,
// else the request's Accept-Language — negotiated against the interface
// languages as a mail's language is (mail.Language); en when nothing
// matches, and en when no live dictionary is glossed in it (its primary
// subtag): the answer is then the English one anyway, and the cached
// bodies and ETags keyed by it (characters, frequency decks) stay one per
// language a dictionary has, not one per interface language. Such a
// server list has no person's dictionary order, and without it the
// dictionary installed first (a Spanish JMdict) would answer everyone.
func (s *server) glossPreference(r *http.Request) string {
	var userID int64
	if u := s.optionalUser(r); u != nil {
		userID = u.ID
	}
	return s.glossPreferenceOf(r, userID)
}

// InterfaceLanguageHeader carries the web app's resolved interface language
// on its own-origin API requests (docs/contracts/i18n/README.md). Answers
// whose body depends on it vary on it.
const InterfaceLanguageHeader = "X-Qinqin-Interface-Language"

// maxInterfaceLanguageHeader bounds the header read: a language tag.
const maxInterfaceLanguageHeader = 35

// headerInterfaceLanguage is the request's InterfaceLanguageHeader
// negotiated against the interface languages, "" when it is absent or
// names none of them.
func headerInterfaceLanguage(r *http.Request) string {
	h := strings.TrimSpace(r.Header.Get(InterfaceLanguageHeader))
	if h == "" || len(h) > maxInterfaceLanguageHeader {
		return ""
	}
	got := i18n.Negotiate([]string{h}, mail.Languages())
	if got == i18n.DefaultLanguage && primarySubtag(h) != primarySubtag(got) {
		return ""
	}
	return got
}

// glossPreferenceOf is glossPreference for a caller already known (0: none).
func (s *server) glossPreferenceOf(r *http.Request, userID int64) string {
	return s.glossLangs.normalise(r.Context(), s.db, s.interfaceGlossLanguage(r, userID))
}

// interfaceGlossLanguage is glossPreferenceOf before the dictionaries
// narrow it.
func (s *server) interfaceGlossLanguage(r *http.Request, userID int64) string {
	if lang := headerInterfaceLanguage(r); lang != "" {
		return lang
	}
	setting := ""
	if userID != 0 {
		lang, err := auth.InterfaceLanguage(r.Context(), s.db, userID)
		if err != nil {
			// The preference only orders glosses: the browser's language does.
			log.Printf("gloss preference of user %d: %v", userID, err)
		}
		setting = lang
	}
	return i18n.Pick(setting, r.Header.Get("Accept-Language"), mail.Languages())
}

// varyGlossPreference marks an answer whose body depends on glossPreference
// (a character list, a frequency deck, a starter set, an entry): it varies
// on the header and on Accept-Language, so no cache gives one language's
// answer to another (the account's setting is per credential anyway).
func varyGlossPreference(w http.ResponseWriter) {
	w.Header().Add("Vary", InterfaceLanguageHeader+", Accept-Language")
}

// glossLanguages keeps the live dictionaries' gloss languages
// (lexicon.Store.GlossLanguages) under the dictionaries table's version,
// as the characters payloads are kept under the lexicon's: a request reads
// the version (one cheap query) and rereads the set only after a
// dictionary was installed, changed or removed.
type glossLanguages struct {
	mu      sync.Mutex
	version string
	langs   map[string]bool
}

// normalise is lang, or en when no live dictionary is glossed in lang's
// primary subtag. A failed read keeps lang: the preference only orders
// glosses.
func (c *glossLanguages) normalise(ctx context.Context, db *sql.DB, lang string) string {
	primary := primarySubtag(lang)
	if primary == "" || primary == "en" {
		return lang
	}
	has, err := c.has(ctx, db, primary)
	if err != nil {
		log.Printf("gloss languages: %v", err)
		return lang
	}
	if !has {
		return i18n.DefaultLanguage
	}
	return lang
}

// has reports whether a live dictionary is glossed in primary.
func (c *glossLanguages) has(ctx context.Context, db *sql.DB, primary string) (bool, error) {
	st := lexicon.Store{DB: db}
	v, err := st.GlossLanguagesVersion(ctx)
	if err != nil {
		return false, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.langs == nil || c.version != v {
		langs, version, err := st.GlossLanguages(ctx)
		if err != nil {
			return false, err
		}
		c.langs, c.version = langs, version
	}
	return c.langs[primary], nil
}
