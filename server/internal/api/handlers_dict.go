package api

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"qinqin/internal/dict"
	"qinqin/internal/intake"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
	"qinqin/internal/randx"
)

// packSlug matches the manifest ids and versions usable as directory
// names under <data>/packs/: one path component, no separators, no
// leading dot.
var packSlug = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// dictionaryBody is one installed dictionary as served by the
// /api/dictionaries routes: the body of the list and install responses.
type dictionaryBody struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	License     string `json:"license"`
	Attribution string `json:"attribution"`
	Notice      string `json:"notice"`
	PackID      string `json:"packId"`
	Language    string `json:"language"`
	// GlossLanguage: the language the dictionary's meanings are written
	// in (en unless its manifest says otherwise).
	GlossLanguage string `json:"glossLanguage"`
	// Local: the server's own copy of a user's Yomitan file (#299); the
	// Sources page says so.
	Local bool `json:"local"`
	// Scope (#318): server, group or personal; a group dictionary also
	// names its group.
	Scope     string `json:"scope"`
	GroupID   int64  `json:"groupId,omitempty"`
	GroupName string `json:"groupName,omitempty"`
	// DefaultRank: a server dictionary's place in the administrator's
	// default order of its language (1 first); absent when it has none.
	DefaultRank int `json:"defaultRank,omitempty"`
}

func toDictionaryBody(d dict.Installed) dictionaryBody {
	return dictionaryBody{ID: d.ID, Name: d.Name, Version: d.Version, License: d.License, Attribution: d.Attribution,
		Notice: d.Notice, PackID: d.PackID, Language: d.Language, GlossLanguage: d.GlossLanguage, Local: d.Local, Scope: d.Scope, GroupID: d.GroupID,
		GroupName: d.GroupName}
}

// handleListDictionaries serves GET /api/dictionaries with every
// installed dictionary the caller may see (#318: the server's, their own
// and their groups'): those the administrator placed in a language's
// default order first (defaultRank), then the rest in install order.
func (s *dictAPI) handleListDictionaries(w http.ResponseWriter, r *http.Request) {
	list, err := s.dictionaryList(r)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// dictionaryList is the body of GET /api/dictionaries.
func (s *dictAPI) dictionaryList(r *http.Request) ([]dictionaryBody, error) {
	installed, err := dict.List(r.Context(), s.db)
	if err != nil {
		return nil, err
	}
	order, err := dict.DefaultOrder(r.Context(), s.db)
	if err != nil {
		return nil, err
	}
	ranks := dict.DefaultRanks(order, installed)
	list := make([]dictionaryBody, 0, len(installed))
	for _, d := range installed {
		b := toDictionaryBody(d)
		b.DefaultRank = ranks[d.ID]
		list = append(list, b)
	}
	slices.SortStableFunc(list, func(a, b dictionaryBody) int {
		if (a.DefaultRank == 0) != (b.DefaultRank == 0) {
			if a.DefaultRank == 0 {
				return 1
			}
			return -1
		}
		return a.DefaultRank - b.DefaultRank
	})
	return list, nil
}

// handlePutDictionaryDefaultOrder serves PUT
// /api/admin/dictionaries/default-order: {language, order} sets the
// default dictionary order of one study language (order: its installed
// server dictionaries' ids, first answers first; empty clears it). People
// without an order of their own see it; theirs always wins. The answer is
// GET /api/dictionaries'.
func (s *dictAPI) handlePutDictionaryDefaultOrder(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Language string  `json:"language"`
		Order    []int64 `json:"order"`
	}
	if !decodeBody(w, r, &req, 16<<10, true) {
		return
	}
	if req.Language == "" || req.Order == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Send language and order (dictionary ids).")
		return
	}
	_, err := dict.SetDefaultOrder(context.WithoutCancel(r.Context()), s.db, req.Language, req.Order, userOf(r).ID)
	if errors.Is(err, dict.ErrNotServerDictionary) {
		writeError(w, http.StatusBadRequest, "bad_request", "The order names a dictionary that is not a server dictionary of the language, or one twice.")
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	list, err := s.dictionaryList(r)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// handleInstallDictionary serves POST /api/admin/dictionaries: an admin
// uploads a dictionary pack as a zip in the multipart "pack" field. The
// pack is extracted, imported, and stored under
// <data>/packs/<id>-<version>/; a rejected upload never disturbs an
// installed pack's files. Packs of other types (levels, sentences)
// become installable through their own importers in later tasks.
func (s *dictAPI) handleInstallDictionary(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	packsDir := filepath.Join(s.dataDir, "packs")
	if err := os.MkdirAll(packsDir, 0o755); err != nil {
		writeInternal(w, r, err)
		return
	}
	// The extraction stages inside packsDir, so moving the pack into its
	// installed place is a same-directory rename; the zip waits beside it
	// (both swept as .stage-* when a crash leaves them).
	stage, err := os.MkdirTemp(packsDir, ".stage-")
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	zipPath := stage + ".zip"
	defer func() {
		os.Remove(zipPath)
		if stage != "" {
			os.RemoveAll(stage)
		}
	}()
	up, err := intake.Receive(w, r, intake.Dictionary, zipPath)
	if err != nil {
		writeUploadError(w, r, err)
		return
	}
	zf, err := os.Open(up.Path)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	defer zf.Close()
	// A failure that is not the pack's (a full disk) is 500 internal.
	if err := pack.ExtractZipAt(zf, up.Size, stage, pack.DefaultZipLimits); err != nil {
		writePackError(w, r, err, stage, s.dataDir)
		return
	}
	pk, err := pack.LoadExtracted(stage)
	if err != nil {
		writePackError(w, r, err, stage, s.dataDir)
		return
	}
	if pk.Manifest.Type != pack.TypeDictionary {
		writeError(w, http.StatusBadRequest, "pack_invalid", "Only dictionary packs install here.")
		return
	}
	if _, err := packDir(packsDir, pk.Manifest); err != nil {
		writeError(w, http.StatusBadRequest, "pack_invalid", "Invalid pack.")
		return
	}
	s.packMu.Lock()
	defer s.packMu.Unlock()
	// Through the pack system, as an upload: one transaction (a failed
	// import leaves nothing behind), then the licence texts, then the data
	// packages (packChanged).
	if _, err := packs.Import(r.Context(), s.db, pk, packs.WithOnChange(s.packChanged)); err != nil {
		if errors.Is(err, pack.ErrInvalidPack) {
			writeError(w, http.StatusBadRequest, "pack_invalid", "Invalid pack.")
			return
		}
		writeInternal(w, r, err)
		return
	}
	legacyToken := randx.Hex(16)
	if err := placePack(packsDir, pk.Manifest, pk.Dir, legacyToken); err != nil {
		// The import is committed: the dictionary is installed. The files
		// are only a re-install copy, so a failed move is logged, not a 500.
		log.Printf("dictionary %s: move files into place: %v", pk.Manifest.ID, err)
	}
	// pack.Dir is the stage itself or the one folder inside it; the
	// deferred cleanup removes what is left of the stage.

	// Audited like the uninstall (#583), once the import committed and its
	// files are in place; a dropped request no longer stops it, and a failed
	// row is a 500 although the dictionary is installed.
	if err := s.auditInstall(context.WithoutCancel(r.Context()), u.ID, pack.TypeDictionary, packs.RegistryID(pk.Manifest)); err != nil {
		writeInternal(w, r, err)
		return
	}

	d, err := dict.ByPack(r.Context(), s.db, pk.Manifest.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toDictionaryBody(d))
}

// handleUninstallDictionary serves DELETE /api/admin/dictionaries/{id}:
// the dictionary and its senses are soft-deleted; entries survive. The
// acting administrator re-authenticates; audited pack_uninstalled (#367).
func (s *dictAPI) handleUninstallDictionary(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "Dictionary not found.")
		return
	}
	if !s.requireAdminReauthBody(w, r, u.ID) {
		return
	}
	s.packMu.Lock()
	defer s.packMu.Unlock()
	// The route names the row id; the pack system uninstalls by pack id
	// (the dictionary, its licence texts, then the data packages).
	packID, err := dict.PackOf(r.Context(), s.db, id)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if scopedPackID(packID) {
		// A group or personal dictionary is its owner's (#318): not found here.
		writeError(w, http.StatusNotFound, "not_found", "Dictionary not found.")
		return
	}
	if err := packs.Uninstall(r.Context(), s.db, pack.TypeDictionary, packID, packs.WithOnChange(s.packChanged)); err != nil {
		if errors.Is(err, packs.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "Dictionary not found.")
			return
		}
		writeInternal(w, r, err)
		return
	}
	if err := s.auditUninstall(r, u.ID, pack.TypeDictionary, packID); err != nil {
		writeInternal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// packDir returns the pack's install directory: <packs>/<type>/<id>/<version>.
// Nesting by type and id means no two packs can share a directory whatever
// characters their ids and versions contain (a flat <id>-<version> name made
// es-test/1.0 and es/test-1.0 the same directory). Ids and versions must be
// plain names, and the result is checked to lie inside packsDir.
func packDir(packsDir string, m pack.Manifest) (string, error) {
	if !packSlug.MatchString(m.ID) || !packSlug.MatchString(m.Version) || !packSlug.MatchString(m.Type) {
		return "", fmt.Errorf("manifest id %q or version %q is not a safe directory name", m.ID, m.Version)
	}
	dest := filepath.Join(packsDir, m.Type, m.ID, m.Version)
	rel, err := filepath.Rel(packsDir, dest)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") || strings.Count(rel, string(filepath.Separator)) != 2 {
		return "", fmt.Errorf("pack directory for %q escapes the packs directory", m.ID)
	}
	return dest, nil
}

// placePack moves the extracted pack at src into its install directory.
// An installed copy is renamed aside first and removed only once the new
// files are in place, so a failed move leaves the old files as they were.
func placePack(packsDir string, m pack.Manifest, src, token string) error {
	dest, err := packDir(packsDir, m)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	aside := ""
	if _, err := os.Lstat(dest); err == nil {
		aside = dest + ".old-" + token
		if err := os.Rename(dest, aside); err != nil {
			return err
		}
	}
	if err := os.Rename(src, dest); err != nil {
		if aside != "" {
			if rerr := os.Rename(aside, dest); rerr != nil {
				log.Printf("api: put back %s after a failed replace: %v", dest, rerr)
			}
		}
		return err
	}
	if aside != "" {
		os.RemoveAll(aside)
	}
	return nil
}
