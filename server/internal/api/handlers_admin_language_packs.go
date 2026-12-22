package api

import (
	"context"
	"log"
	"net/http"
	"slices"

	"qinqin/internal/auth"
	"qinqin/internal/lang"
	"qinqin/internal/periodic"
	"qinqin/internal/study"
)

// LanguagePacks installs and removes the bundled packs one study language at
// a time (Server admin → Packs → Languages on this server), after the first
// start: cmd/qinqin implements it over the seed roots; nil: the section is
// empty. A removal soft-deletes the packs (every pack type keeps the
// learners' cards, notes and progress, and a reinstall revives its data).
type LanguagePacks interface {
	// Bundled lists the study languages the bundled packs offer with what of
	// them is installed, sorted by code.
	Bundled(ctx context.Context) ([]BundledLanguage, error)
	// Install imports the bundled packs of language that are not installed in
	// their bundled version, with the dictionaries in the meaning languages
	// named besides English, telling progress after each pack; it records
	// the server's language choice.
	Install(ctx context.Context, language string, meanings []string, progress func(done, total int)) (int, error)
	// Remove uninstalls the installed bundled packs of language alone (a pack
	// of several languages, such as the stroke orders, stays), calling
	// removed after each, and records the server's language choice.
	Remove(ctx context.Context, language string, removed func(typ, packID string)) (int, error)
}

// BundledLanguage is one study language the bundled packs offer.
type BundledLanguage struct {
	Code string `json:"code"`
	// Packs and Installed count its bundled packs with English meanings (or
	// none) and how many of them are installed; Bytes is their size on disk.
	Packs     int   `json:"packs"`
	Installed int   `json:"installed"`
	Bytes     int64 `json:"bytes"`
	// Meanings are its dictionaries in other meaning languages.
	Meanings []BundledMeaning `json:"meanings"`
}

// BundledMeaning is a meaning language besides English of one study
// language's bundled dictionaries.
type BundledMeaning struct {
	Code      string `json:"code"`
	Packs     int    `json:"packs"`
	Installed int    `json:"installed"`
	Bytes     int64  `json:"bytes"`
}

// WithLanguagePacks sets the per-language install and removal.
func WithLanguagePacks(l LanguagePacks) Option {
	return func(s *server) { s.adminArea.firstSeed.languages = l }
}

// languageJob is a running or failed per-language install.
type languageJob struct {
	Language string `json:"language"`
	// Kind is install or remove (a removal shows no progress), or setup
	// (no language) while the first-start seed from Setup runs.
	Kind  string `json:"kind"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
}

// languagePackRow is one language of GET /api/admin/language-packs: what is
// bundled and installed, and how much the learners use it.
type languagePackRow struct {
	BundledLanguage
	// Workspaces and Cards count every user's workspaces in the language and
	// their live study cards (numbers only, never whose).
	Workspaces int `json:"workspaces"`
	Cards      int `json:"cards"`
}

// languagePacksAnswer is the answer of the language-packs routes.
type languagePacksAnswer struct {
	Languages []languagePackRow `json:"languages"`
	// Running is the install running now (null: none); Failed names the
	// language whose last install failed ("" none; the log has the reason).
	Running *languageJob `json:"running"`
	Failed  string       `json:"failed"`
}

const maxLanguagePacksBody = 4 << 10

func (s *adminAPI) languagePacksAnswer(ctx context.Context) (languagePacksAnswer, error) {
	f := &s.firstSeed
	out := languagePacksAnswer{Languages: []languagePackRow{}}
	if f.languages == nil {
		return out, nil
	}
	bundled, err := f.languages.Bundled(ctx)
	if err != nil {
		return out, err
	}
	workspaces, err := lang.WorkspaceCounts(ctx, s.db)
	if err != nil {
		return out, err
	}
	cards, err := study.CardsByLanguage(ctx, s.db)
	if err != nil {
		return out, err
	}
	for _, b := range bundled {
		row := languagePackRow{BundledLanguage: b, Cards: cards[b.Code]}
		if row.Meanings == nil {
			row.Meanings = []BundledMeaning{}
		}
		for _, w := range workspaces {
			if w.Code == b.Code {
				row.Workspaces = w.Workspaces
			}
		}
		out.Languages = append(out.Languages, row)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.job != nil {
		job := *f.job
		out.Running = &job
	} else if f.running {
		out.Running = &languageJob{Kind: "setup"} // the first-start seed from Setup
	}
	out.Failed = f.jobFailed
	return out, nil
}

// languagePacksOrError reads the answer, or answers 500 (false).
func (s *adminAPI) languagePacksOrError(w http.ResponseWriter, r *http.Request) (languagePacksAnswer, bool) {
	out, err := s.languagePacksAnswer(r.Context())
	if err != nil {
		writeInternal(w, r, err)
		return out, false
	}
	w.Header().Set("Cache-Control", "no-store")
	return out, true
}

// handleGetLanguagePacks serves GET /api/admin/language-packs: each study
// language the bundled packs offer, with how many of its packs (and of its
// dictionaries in other meaning languages) are installed and their size on
// disk, how many workspaces study it and their cards, and the per-language
// install running or the language whose last install failed.
func (s *adminAPI) handleGetLanguagePacks(w http.ResponseWriter, r *http.Request) {
	if out, ok := s.languagePacksOrError(w, r); ok {
		writeJSON(w, http.StatusOK, out)
	}
}

// bundledLanguage finds code among the bundled languages.
func (s *adminAPI) bundledLanguage(ctx context.Context, code string) (BundledLanguage, bool, error) {
	if s.firstSeed.languages == nil {
		return BundledLanguage{}, false, nil
	}
	list, err := s.firstSeed.languages.Bundled(ctx)
	if err != nil {
		return BundledLanguage{}, false, err
	}
	i := slices.IndexFunc(list, func(b BundledLanguage) bool { return b.Code == code })
	if i < 0 {
		return BundledLanguage{}, false, nil
	}
	return list[i], true, nil
}

// handleInstallLanguagePacks serves POST /api/admin/language-packs/{code}
// {meanings}: installs, in the background, the bundled packs of one study
// language that are not installed yet, with its dictionaries in the meaning
// languages named besides English (each one the language offers). Answers
// 202 with the language list; 404 for a language the bundled packs do not
// offer, 409 seed_running while an install or the first-start seed runs.
// Audited packs_seeded.
func (s *adminAPI) handleInstallLanguagePacks(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	var body struct {
		Meanings []string `json:"meanings"`
	}
	if !decodeBody(w, r, &body, maxLanguagePacksBody, true) {
		return
	}
	code := r.PathValue("code")
	b, ok, err := s.bundledLanguage(r.Context(), code)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "The bundled packs offer no such language.")
		return
	}
	meanings := []string{}
	for _, m := range body.Meanings {
		if m == "en" || slices.Contains(meanings, m) {
			continue
		}
		if !slices.ContainsFunc(b.Meanings, func(o BundledMeaning) bool { return o.Code == m }) {
			writeError(w, http.StatusBadRequest, "bad_request", "The bundled dictionaries of this language offer no meanings in "+quoteCode(m)+".")
			return
		}
		meanings = append(meanings, m)
	}
	f := &s.firstSeed
	reseed := s.reseeding()
	f.mu.Lock()
	if f.running || f.job != nil || reseed {
		f.mu.Unlock()
		writeError(w, http.StatusConflict, "seed_running", "Packs are already being installed.")
		return
	}
	f.job = &languageJob{Language: code, Kind: "install"}
	f.jobFailed = ""
	f.mu.Unlock()
	parent := s.bg
	if parent == nil {
		parent = context.Background()
	}
	actor := admin.ID
	started := s.goBackground(func() {
		var n int
		err := periodic.Call("packs: install a language", log.Printf, func() error {
			s.dictArea.packMu.Lock()
			defer s.dictArea.packMu.Unlock()
			var err error
			n, err = f.languages.Install(parent, code, meanings, func(done, total int) {
				f.mu.Lock()
				f.job.Done, f.job.Total = done, total
				f.mu.Unlock()
			})
			return err
		})
		if err != nil {
			log.Printf("packs: install the language %s: %v", code, err)
		}
		detail := map[string]any{"language": auditPackID(code), "meanings": auditList(meanings), "count": n}
		if err != nil {
			detail["reason"] = "failed"
		}
		if aErr := auth.Audit(context.WithoutCancel(parent), s.db, auth.AuditEvent{Action: "packs_seeded", ActorID: actor, Detail: detail}); aErr != nil {
			log.Printf("packs: audit of the language install: %v", aErr)
		}
		f.mu.Lock()
		f.job = nil
		if err != nil {
			f.jobFailed = code
		}
		f.mu.Unlock()
		if s.test.firstSeedDone != nil {
			s.test.firstSeedDone()
		}
	})
	if !started {
		f.mu.Lock()
		f.job = nil
		f.mu.Unlock()
		writeError(w, http.StatusConflict, "conflict", "The server is shutting down.")
		return
	}
	if out, ok := s.languagePacksOrError(w, r); ok {
		writeJSON(w, http.StatusAccepted, out)
	}
}

// handleRemoveLanguagePacks serves DELETE /api/admin/language-packs/{code}
// {currentPassword | mfaCode}: uninstalls the installed bundled packs of one
// study language (its dictionaries in every meaning language too; a pack of
// several languages stays). The learners' workspaces, cards, notes and
// progress stay: they show no meanings until the language is installed
// again, which revives the packs' data. The acting administrator
// re-authenticates; each pack is audited pack_uninstalled. Answers the
// language list; 404 when none of its bundled packs is installed, 409
// seed_running while an install runs.
func (s *adminAPI) handleRemoveLanguagePacks(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	if !s.requireAdminReauthBody(w, r, u.ID) {
		return
	}
	code := r.PathValue("code")
	b, ok, err := s.bundledLanguage(r.Context(), code)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if !ok || b.Installed+installedMeanings(b) == 0 {
		writeError(w, http.StatusNotFound, "not_found", "No bundled pack of this language is installed.")
		return
	}
	f := &s.firstSeed
	reseed := s.reseeding()
	f.mu.Lock()
	if f.running || f.job != nil || reseed {
		f.mu.Unlock()
		writeError(w, http.StatusConflict, "seed_running", "Packs are being installed; remove the language once that is done.")
		return
	}
	// Held as a job so no install starts meanwhile; a removal shows no progress.
	f.job = &languageJob{Language: code, Kind: "remove"}
	f.mu.Unlock()
	defer func() {
		f.mu.Lock()
		f.job = nil
		f.mu.Unlock()
	}()
	// The removal and its audit rows finish even when the client goes away.
	ctx := context.WithoutCancel(r.Context())
	var auditErr error
	err = func() error {
		s.dictArea.packMu.Lock()
		defer s.dictArea.packMu.Unlock()
		_, err := f.languages.Remove(ctx, code, func(typ, packID string) {
			if aErr := s.auditUninstall(r.WithContext(ctx), u.ID, typ, packID); aErr != nil && auditErr == nil {
				auditErr = aErr
			}
		})
		return err
	}()
	if err == nil {
		err = auditErr
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	f.mu.Lock()
	f.job = nil // done: the answer shows nothing running
	if f.jobFailed == code {
		f.jobFailed = ""
	}
	f.mu.Unlock()
	if out, ok := s.languagePacksOrError(w, r); ok {
		writeJSON(w, http.StatusOK, out)
	}
}

// reseeding reports whether the update's reseed runs (it imports packs too).
func (s *adminAPI) reseeding() bool {
	s.apply.mu.Lock()
	defer s.apply.mu.Unlock()
	return s.apply.seeding
}

func installedMeanings(b BundledLanguage) int {
	n := 0
	for _, m := range b.Meanings {
		n += m.Installed
	}
	return n
}
