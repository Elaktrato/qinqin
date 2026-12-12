package api

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"qinqin/internal/fonts"
	"qinqin/internal/images"
	"qinqin/internal/intake"
	"qinqin/internal/lemmapack"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
	"qinqin/internal/randx"
	"qinqin/internal/sentences"
	"qinqin/internal/themes"
	"qinqin/internal/yomitan"
)

// handleListPacks serves GET /api/admin/packs: every live pack of every
// type with the licence and attribution it was installed under, as the
// pack stated them. Packs without a recorded licence (sentence packs
// imported before the registry) list with empty fields; the web shows
// them as "Licence not recorded".
func (s *dictAPI) handleListPacks(w http.ResponseWriter, r *http.Request) {
	list, err := packs.List(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r)
		return
	}
	if list == nil {
		list = []packs.Installed{}
	}
	writeJSON(w, http.StatusOK, list)
}

// handleUninstallPack serves DELETE /api/admin/packs/{type}/{packId}:
// uninstalls one pack of any type. Pack files under <data>/packs stay, but
// for a speech pack's, which are its data (<data>/packs/speech/<id>).
// The acting administrator re-authenticates; audited pack_uninstalled (#367).
func (s *dictAPI) handleUninstallPack(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	if scopedPackID(r.PathValue("packId")) {
		writeError(w, http.StatusNotFound, "not_found", "Pack not found.") // #318: a group or personal pack is its owner's
		return
	}
	if !s.requireAdminReauthBody(w, r, u.ID) {
		return
	}
	s.packMu.Lock()
	defer s.packMu.Unlock()
	err := packs.Uninstall(r.Context(), s.db, r.PathValue("type"), r.PathValue("packId"),
		packs.WithAudioStore(filepath.Join(s.dataDir, "audio")), packs.WithFontStore(filepath.Join(s.dataDir, "fonts")),
		packs.WithSpeechStore(packs.SpeechStore(s.dataDir)),
		packs.WithOnChange(s.packChanged))
	switch {
	case errors.Is(err, packs.ErrUnknownType):
		writeError(w, http.StatusNotFound, "not_found", "Unknown pack type.")
	case errors.Is(err, packs.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Pack not found.")
	case err != nil:
		writeInternal(w, r)
	default:
		if err := s.auditUninstall(r, u.ID, r.PathValue("type"), r.PathValue("packId")); err != nil {
			writeInternal(w, r)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// sentencePackBody is one registered sentence pack on the public list.
type sentencePackBody struct {
	PackID      string `json:"packId"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Language    string `json:"language"`
	License     string `json:"license"`
	Attribution string `json:"attribution"`
	Notice      string `json:"notice"`
}

// handleListSentencePacks serves GET /api/sentence-packs: the live
// registered sentence packs by name, public like the other pack lists so
// the Sources page can credit them. Legacy packs without a registry row
// have nothing to credit and are not listed.
func (s *dictAPI) handleListSentencePacks(w http.ResponseWriter, r *http.Request) {
	packs, err := sentences.ListPacks(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r)
		return
	}
	list := make([]sentencePackBody, 0, len(packs))
	for _, p := range packs {
		list = append(list, sentencePackBody{p.PackID, p.Name, p.Version, p.Language, p.License, p.Attribution, p.Notice})
	}
	writeJSON(w, http.StatusOK, list)
}

// packErrorText turns an import or extraction error into text safe to
// show: validation and zip-limit reasons are kept, filesystem paths never
// are. Errors that are not the pack's fault read "import failed" and go
// to the server log.
// writePackError answers a failed pack check: 400 pack_invalid naming the
// rule (no server path) when the pack is at fault, else 500 internal with
// the cause in the log (spec Ruling: not the admin's pack to fix).
func writePackError(w http.ResponseWriter, r *http.Request, err error, paths ...string) {
	if !errors.Is(err, pack.ErrInvalidPack) {
		log.Printf("pack: %v", err)
		writeInternal(w, r)
		return
	}
	writeError(w, http.StatusBadRequest, "pack_invalid", packErrorText(err, paths...))
}

func packErrorText(err error, paths ...string) string {
	if !errors.Is(err, pack.ErrInvalidPack) {
		log.Printf("pack: %v", err)
		return "import failed — see the server log"
	}
	msg := err.Error()
	for _, p := range paths {
		msg = replacePathPrefix(msg, p)
	}
	if i := strings.Index(msg, "invalid pack: "); i >= 0 {
		msg = msg[i+len("invalid pack: "):]
	}
	return "invalid pack: " + msg
}

// replacePathPrefix replaces each occurrence of path in msg that is a
// whole path prefix (followed by a separator, space, colon or the end,
// and not the tail of a longer name) with "pack".
func replacePathPrefix(msg, path string) string {
	if path == "" {
		return msg
	}
	var out strings.Builder
	for {
		i := strings.Index(msg, path)
		if i < 0 {
			out.WriteString(msg)
			return out.String()
		}
		end := i + len(path)
		boundaryAfter := end == len(msg) || strings.ContainsRune("/ :;,)\"'", rune(msg[end]))
		if boundaryAfter {
			out.WriteString(msg[:i])
			out.WriteString("pack")
		} else {
			out.WriteString(msg[:end])
		}
		msg = msg[end:]
	}
}

// stagedManifest is the manifest as the server parsed it.
type stagedManifest struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Type        string   `json:"type"`
	Language    string   `json:"language"`
	Languages   []string `json:"languages,omitempty"` // a strokes pack's languages (it has no language)
	License     string   `json:"license"`
	Attribution string   `json:"attribution"`
	Notice      string   `json:"notice"`
	Format      string   `json:"format"`
}

// stagedReplaces is what installing a staged pack would replace.
type stagedReplaces struct {
	Version     string `json:"version"`
	License     string `json:"license"`
	Attribution string `json:"attribution"`
}

// stagedTheme is one theme of a staged theme pack with its measured
// contrast (docs/contracts/themes/README.md, Contrast): reported for the
// review, never a reason to refuse the pack.
type stagedTheme struct {
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Family  string         `json:"family"`
	Scheme  string         `json:"scheme"`
	Checks  []themes.Check `json:"checks"`
	Failing int            `json:"failing"`
}

// stagedResponse is the body of a successful POST /api/admin/packs.
// Themes is present for a theme pack only.
type stagedResponse struct {
	Token     string          `json:"token"`
	ExpiresAt string          `json:"expiresAt"`
	Manifest  stagedManifest  `json:"manifest"`
	Replaces  *stagedReplaces `json:"replaces"`
	Files     int             `json:"files"`
	Bytes     int64           `json:"bytes"`
	Themes    []stagedTheme   `json:"themes,omitempty"`
}

// handleStagePack serves POST /api/admin/packs: the multipart "pack" zip
// is streamed to disk, extracted and validated into a stage directory and
// described back (manifest as parsed, what it would replace) so the admin
// can review the licence before anything is imported. A stage slot is
// reserved before the body is read, so concurrent uploads cannot each
// spool a full-size pack.
func (s *dictAPI) handleStagePack(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	packsDir := filepath.Join(s.dataDir, "packs")
	if err := os.MkdirAll(packsDir, 0o755); err != nil {
		writeInternal(w, r)
		return
	}
	s.sweepStages(packsDir)
	ss := s.stages()
	if !ss.reserve(s.now()) {
		writeError(w, http.StatusTooManyRequests, "pack_staged", "Finish or discard a staged pack first.")
		return
	}
	reserved := true
	defer func() {
		if reserved {
			ss.release()
		}
	}()

	token := randx.Hex(16) // 128 bits
	dir := filepath.Join(packsDir, ".stage-"+token)
	zipPath := dir + ".zip"
	staged := false
	defer func() {
		os.Remove(zipPath)
		if !staged {
			os.RemoveAll(dir)
		}
	}()

	up, err := intake.Receive(w, r, intake.Pack, zipPath)
	if err != nil {
		writeUploadError(w, r, err)
		return
	}
	size, language := up.Size, strings.TrimSpace(up.Fields["language"])
	if err := os.Mkdir(dir, 0o755); err != nil {
		writeInternal(w, r)
		return
	}
	zf, err := os.Open(zipPath)
	if err != nil {
		writeInternal(w, r)
		return
	}
	defer zf.Close()
	// A plain Yomitan zip (index.json at the top, no manifest.json) is not
	// unpacked: it is staged as a manifest written from its index beside the
	// zip itself (docs/contracts/yomitan/README.md, "The pack").
	if zr, err := zip.NewReader(zf, size); err == nil && yomitan.IsPlainZip(zr) {
		zf.Close()
		if err := stageYomitan(dir, zipPath, language); err != nil {
			if yomitan.IsLanguageRequired(err) {
				writeError(w, http.StatusUnprocessableEntity, "pack_language_required", "This Yomitan dictionary names no study language: choose one and upload it again.")
				return
			}
			writePackError(w, r, err, dir, s.dataDir)
			return
		}
	} else if err := pack.ExtractZipAt(zf, size, dir, pack.DefaultZipLimits); err != nil {
		if !errors.Is(err, pack.ErrInvalidPack) {
			log.Printf("pack: unpack upload: %v", err)
			writeInternal(w, r)
			return
		}
		writePackError(w, r, err, dir, s.dataDir)
		return
	}
	if r.Context().Err() != nil {
		return // the client went away: do not hold a slot for nobody
	}
	pk, err := pack.LoadExtracted(dir)
	if err != nil {
		writePackError(w, r, err, dir, s.dataDir)
		return
	}
	m := pk.Manifest
	if m.Type == pack.TypeAudio {
		writeError(w, http.StatusUnprocessableEntity, "pack_type_unsupported", "Audio packs cannot be uploaded: install them with scripts/fetch-audio-kanjialive.sh (or the Commons tool) and `qinqin seed`.")
		return
	}
	if m.Type == pack.TypeSpeech {
		writeError(w, http.StatusUnprocessableEntity, "pack_type_unsupported", "Speech packs cannot be uploaded: install it from Available to install (Server admin → Packs), or with `qinqin packs fetch` and `qinqin seed` on a server without internet.")
		return
	}
	if !packs.Installable(m.Type) {
		writeError(w, http.StatusUnprocessableEntity, "pack_type_unsupported", "Unsupported pack type: "+m.Type+".")
		return
	}
	if _, err := packDir(packsDir, m); err != nil {
		writeError(w, http.StatusBadRequest, "pack_invalid", "Invalid pack: the id and version must be plain names.")
		return
	}
	// A theme pack's themes.json is validated now and every theme measured,
	// so the admin reviews the contrast with the licence.
	var review []stagedTheme
	if m.Type == pack.TypeTheme {
		list, err := themes.CheckPack(pk)
		if err != nil {
			writePackError(w, r, err, dir, s.dataDir)
			return
		}
		for _, t := range list {
			checks := themes.Review(t)
			review = append(review, stagedTheme{ID: t.ID, Name: t.Name, Family: t.Family, Scheme: t.Scheme,
				Checks: checks, Failing: themes.Failing(checks)})
		}
	}
	// A font pack's faces.json and every slice file are checked now: a
	// broken pack is refused before the licence review, not after it.
	if m.Type == pack.TypeFont {
		if _, err := fonts.CheckPack(pk); err != nil {
			writePackError(w, r, err, dir, s.dataDir)
			return
		}
	}
	// An images pack's lists and every picture (a drawing, no active content)
	// are checked now: a broken pack is refused before the licence review.
	if m.Type == pack.TypeImages {
		if _, err := images.CheckPack(pk); err != nil {
			writePackError(w, r, err, dir, s.dataDir)
			return
		}
	}
	// A lemma-rules pack's table is parsed and bounded now, and a language
	// keeps one live pack: a broken or conflicting table is refused before
	// the licence review.
	if m.Type == pack.TypeLemmaRules {
		_, _, err := lemmapack.CheckPack(pk)
		if err == nil {
			err = lemmapack.CheckLanguage(r.Context(), s.db, m.ID, m.Language)
		}
		if err != nil {
			writePackError(w, r, err, dir, s.dataDir)
			return
		}
	}
	// The registry row a pack's import writes can differ from its manifest
	// (KANJIDIC2 stores its fixed terms under a fixed id): review and echo
	// what will actually be stored.
	registryID, license, attribution := packs.RegistryTerms(m)
	resp := stagedResponse{Token: token, Manifest: stagedManifest{ID: m.ID, Name: m.Name, Version: m.Version,
		Type: m.Type, Language: m.Language, Languages: m.Languages, License: license, Attribution: attribution, Notice: m.Notice, Format: m.Format},
		Themes: review}
	switch old, err := packs.Find(r.Context(), s.db, m.Type, registryID); {
	case err == nil:
		resp.Replaces = &stagedReplaces{Version: old.Version, License: old.License, Attribution: old.Attribution}
	case !errors.Is(err, packs.ErrNotFound):
		writeInternal(w, r)
		return
	}
	// The walk skips what it cannot read (the callback never fails), so it has no error to give.
	_ = filepath.WalkDir(pk.Dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			resp.Files++
			if info, err := d.Info(); err == nil {
				resp.Bytes += info.Size()
			}
		}
		return nil
	})
	now := s.now()
	st := &stagedPack{token: token, dir: dir, root: pk.Dir, userID: u.ID, pack: pk, expires: now.Add(stageTTL),
		status: stageStaged, license: license, registryID: registryID}
	ss.put(st) // converts the reservation into a stage
	reserved = false
	staged = true
	resp.ExpiresAt = st.expires.UTC().Format(time.RFC3339)
	writeJSON(w, http.StatusCreated, resp)
}

// handleDiscardStaged serves DELETE /api/admin/packs/staged/{token}.
func (s *dictAPI) handleDiscardStaged(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	dir, found, busy := s.stages().discard(r.PathValue("token"), u.ID, s.now())
	switch {
	case !found:
		writeError(w, http.StatusNotFound, "not_found", "Staged pack not found.")
	case busy:
		writeError(w, http.StatusConflict, "pack_import_running", "Already importing.")
	default:
		os.RemoveAll(dir)
		w.WriteHeader(http.StatusNoContent)
	}
}

// stageYomitan stages the plain Yomitan zip at zipPath into dir: its
// members checked, manifest.json written from index.json (language the
// upload's choice), the zip moved in as yomitan.ZipName. A file without
// term or kanji banks is refused (a frequency or pitch dictionary).
func stageYomitan(dir, zipPath, language string) error {
	src, err := yomitan.OpenZip(zipPath)
	if err != nil {
		return err
	}
	ix, err := src.ReadIndex()
	hasBanks := src.HasDictionaryBanks()
	src.Close()
	if err != nil {
		return err
	}
	if !hasBanks {
		return fmt.Errorf("%w: the Yomitan file has no term or kanji banks: a frequency or pitch dictionary is installed as a frequency pack (wiki, Data pack format)", pack.ErrInvalidPack)
	}
	m, err := yomitan.ManifestFor(ix, language)
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), raw, 0o644); err != nil {
		return err
	}
	return os.Rename(zipPath, filepath.Join(dir, yomitan.ZipName))
}
