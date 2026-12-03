package api

import (
	"archive/zip"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"qinqin/internal/dict"
	"qinqin/internal/intake"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
	"qinqin/internal/storage"
	"qinqin/internal/yomitan"
)

// Group and personal dictionaries (#318, docs/contracts/yomitan/README.md
// "Scopes"). A user imports a Yomitan file for themselves (Settings → Data,
// gated by importDictionaries); a group admin for the group. Both are local
// packs, seen only by their scope, counted towards the installer's storage
// quota, never in a data package and never reviewed for redistribution
// (no staging: nothing is redistributed). An admin sees their metadata only.

// handleMyDictionaries serves GET /api/account/dictionaries: the caller's
// personal dictionaries.
func (s *server) handleMyDictionaries(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	list, err := dict.ListScoped(r.Context(), s.db, pack.PurgeUser, u.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"dictionaries": list})
}

// handleImportMyDictionary serves POST /api/account/dictionaries.
func (s *server) handleImportMyDictionary(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	s.importScoped(w, r, pack.InstallScope{Scope: pack.ScopePersonal, UserID: u.ID, InstalledBy: u.ID})
}

// handleDeleteMyDictionary serves DELETE /api/account/dictionaries/{id}:
// another user's dictionary answers 404.
func (s *server) handleDeleteMyDictionary(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	s.deleteScoped(w, r, r.PathValue("id"), pack.PurgeUser, u.ID)
}

// handleGroupDictionaries serves GET /api/groups/{id}/dictionaries.
func (s *server) handleGroupDictionaries(w http.ResponseWriter, r *http.Request) {
	_, gid, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	list, err := dict.ListScoped(r.Context(), s.db, pack.PurgeGroup, gid)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"dictionaries": list})
}

// handleImportGroupDictionary serves POST /api/groups/{id}/dictionaries.
func (s *server) handleImportGroupDictionary(w http.ResponseWriter, r *http.Request) {
	u, gid, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	s.importScoped(w, r, pack.InstallScope{Scope: pack.ScopeGroup, GroupID: gid, InstalledBy: u.ID})
}

// handleDeleteGroupDictionary serves DELETE
// /api/groups/{id}/dictionaries/{dictId}: another group's answers 404.
func (s *server) handleDeleteGroupDictionary(w http.ResponseWriter, r *http.Request) {
	_, gid, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	s.deleteScoped(w, r, r.PathValue("dictId"), pack.PurgeGroup, gid)
}

// maxScopedUnpacked is what a personal or group Yomitan dictionary may
// unpack to (#330 review uploads-3).
const maxScopedUnpacked = 256 << 20

// importScoped receives a plain Yomitan zip (multipart "pack", field
// "language" first), checks the installer's quota and imports it into sc.
func (s *server) importScoped(w http.ResponseWriter, r *http.Request, sc pack.InstallScope) {
	packsDir := filepath.Join(s.dataDir, "packs")
	if err := os.MkdirAll(packsDir, 0o755); err != nil {
		writeInternal(w, r)
		return
	}
	s.sweepStages(packsDir)
	stage, err := os.MkdirTemp(packsDir, ".stage-")
	if err != nil {
		writeInternal(w, r)
		return
	}
	zipPath := stage + ".zip"
	defer func() {
		os.Remove(zipPath)
		os.RemoveAll(stage)
	}()
	up, err := intake.Receive(w, r, intake.Pack, zipPath)
	if err != nil {
		writeUploadError(w, r, err)
		return
	}
	zr, err := zip.OpenReader(zipPath)
	plain := err == nil && yomitan.IsPlainZip(&zr.Reader)
	var unpacked uint64
	if err == nil {
		for _, f := range zr.File {
			unpacked += f.UncompressedSize64
		}
		zr.Close()
	}
	if !plain {
		writeError(w, http.StatusBadRequest, "pack_invalid", "Only a Yomitan dictionary (its .zip as downloaded) can be added here.")
		return
	}
	// A personal or group dictionary unpacks to at most maxScopedUnpacked
	// (#330 review uploads-3; an administrator's has the archive rules'
	// 2 GiB). The zip's entries state their sizes, and reading an entry
	// past its stated size fails, so the sum bounds what the import reads.
	if unpacked > maxScopedUnpacked {
		writeError(w, http.StatusRequestEntityTooLarge, "too_large",
			fmt.Sprintf("This dictionary unpacks to more than %d MiB; a personal or group dictionary may unpack to at most that.", maxScopedUnpacked>>20))
		return
	}
	// The quota (#317): what the dictionary unpacks to counts towards the
	// installer's total (#330 review uploads-3: before, the zip's size,
	// while the import grew the database by up to 200 times that).
	counted := max(up.Size, int64(unpacked))
	if err := storage.CheckQuota(r.Context(), s.db, s.dataDir, sc.InstalledBy, storage.QuotaTotal, max(counted, 1), false); err != nil {
		var over *storage.QuotaExceeded
		if errors.As(err, &over) {
			writeError(w, http.StatusRequestEntityTooLarge, "quota_exceeded", "This upload does not fit your storage quota.",
				map[string]any{"category": over.Category, "usedBytes": over.Used, "limitBytes": over.Limit})
			return
		}
		writeInternal(w, r)
		return
	}
	if err := stageYomitan(stage, zipPath, strings.TrimSpace(up.Fields["language"])); err != nil {
		if yomitan.IsLanguageRequired(err) {
			writeError(w, http.StatusUnprocessableEntity, "pack_language_required", "This Yomitan dictionary names no study language: choose one and upload it again.")
			return
		}
		writePackError(w, r, err, stage, s.dataDir)
		return
	}
	pk, err := pack.LoadExtracted(stage)
	if err != nil {
		writePackError(w, r, err, stage, s.dataDir)
		return
	}
	if !packSlug.MatchString(pk.Manifest.ID) {
		writeError(w, http.StatusBadRequest, "pack_invalid", "Invalid pack.")
		return
	}
	sc.Bytes = counted
	pk.Manifest.ID = pack.ScopedID(sc, pk.Manifest.ID)
	ctx := pack.WithInstallScope(r.Context(), sc)
	s.packMu.Lock()
	defer s.packMu.Unlock()
	// No data package holds a scoped dictionary: no rebuild (packChanged).
	if _, err := packs.Import(ctx, s.db, pk); err != nil {
		writePackError(w, r, err, stage, s.dataDir)
		return
	}
	d, err := dict.ScopedByPack(ctx, s.db, pk.Manifest.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

// deleteScoped purges the dictionary rawID when where (over the scope
// columns, ?1 = owner) holds for it; else 404.
func (s *server) deleteScoped(w http.ResponseWriter, r *http.Request, rawID, where string, owner int64) {
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "Dictionary not found.")
		return
	}
	s.packMu.Lock()
	defer s.packMu.Unlock()
	packID, err := dict.ScopedPackOf(r.Context(), s.db, id, where, owner)
	if errors.Is(err, dict.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "Dictionary not found.")
		return
	}
	if err == nil {
		err = dict.Purge(r.Context(), s.db, pack.PurgeOne, packID)
	}
	if err != nil {
		log.Printf("dictionary %d: purge: %v", id, err)
		writeInternal(w, r)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleAdminScopedDictionaries serves GET /api/admin/dictionaries/scoped.
func (s *server) handleAdminScopedDictionaries(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	out, err := dict.ListAdminScoped(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"dictionaries": out})
}

// scopedPackID reports a group or personal pack's id (#318): the admin
// pack routes never list or touch one.
func scopedPackID(packID string) bool { return strings.HasPrefix(packID, "~") }
