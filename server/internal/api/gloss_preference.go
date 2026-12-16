package api

import (
	"log"
	"net/http"

	"qinqin/internal/auth"
	"qinqin/internal/i18n"
	"qinqin/internal/mail"
)

// glossPreference is the gloss language a server answer that picks one
// gloss of a word (a list's gloss, a search hit's glosses, a character's
// meaning) prefers (lexicon.PreferGlossLanguage): the caller's interface
// language — the account's stored setting when signed in, else the
// request's Accept-Language — negotiated against the interface languages
// as a mail's language is (mail.Language); en when nothing matches. Such a
// server list has no person's dictionary order, and without it the
// dictionary installed first (a Spanish JMdict) would answer everyone.
func (s *server) glossPreference(r *http.Request) string {
	var userID int64
	if u := s.optionalUser(r); u != nil {
		userID = u.ID
	}
	return s.glossPreferenceOf(r, userID)
}

// glossPreferenceOf is glossPreference for a caller already known (0: none).
func (s *server) glossPreferenceOf(r *http.Request, userID int64) string {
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
