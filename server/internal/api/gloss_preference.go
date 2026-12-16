package api

import (
	"log"
	"net/http"
	"strings"

	"qinqin/internal/auth"
	"qinqin/internal/i18n"
	"qinqin/internal/mail"
)

// glossPreference is the gloss language a server answer that picks one
// gloss of a word (a list's gloss, a search hit's glosses, a character's
// meaning) prefers (lexicon.PreferGlossLanguage): the caller's interface
// language — the web app's resolved one (InterfaceLanguageHeader: it may be
// a workspace's own), else the account's stored setting when signed in,
// else the request's Accept-Language — negotiated against the interface
// languages as a mail's language is (mail.Language); en when nothing
// matches. Such a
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
