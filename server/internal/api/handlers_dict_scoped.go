package api

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"qinqin/internal/auth"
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
func (s *dictAPI) handleMyDictionaries(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	list, err := dict.ListScoped(r.Context(), s.db, pack.PurgeUser, u.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"dictionaries": list})
}

// handleImportMyDictionary serves POST /api/account/dictionaries: the caller uploads a Yomitan
// dictionary zip that only they see (#318); their quota is checked first. Answers the installed
// dictionary.
func (s *dictAPI) handleImportMyDictionary(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	s.importScoped(w, r, pack.InstallScope{Scope: pack.ScopePersonal, UserID: u.ID, InstalledBy: u.ID})
}

// handleDeleteMyDictionary serves DELETE /api/account/dictionaries/{id}:
// another user's dictionary answers 404.
func (s *dictAPI) handleDeleteMyDictionary(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	s.deleteScoped(w, r, r.PathValue("id"), pack.PurgeUser, u.ID)
}

// handleGroupDictionaries serves GET /api/groups/{id}/dictionaries: the group's own dictionaries
// (#318), {dictionaries}, for its group admins.
func (s *dictAPI) handleGroupDictionaries(w http.ResponseWriter, r *http.Request) {
	gid := groupOf(r)
	list, err := dict.ListScoped(r.Context(), s.db, pack.PurgeGroup, gid)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"dictionaries": list})
}

// handleImportGroupDictionary serves POST /api/groups/{id}/dictionaries: a group admin uploads a
// Yomitan dictionary zip for the group's members (#318); the installer's quota is checked first.
// Answers the installed dictionary.
func (s *dictAPI) handleImportGroupDictionary(w http.ResponseWriter, r *http.Request) {
	u, gid := userOf(r), groupOf(r)
	s.importScoped(w, r, pack.InstallScope{Scope: pack.ScopeGroup, GroupID: gid, InstalledBy: u.ID})
}

// handleDeleteGroupDictionary serves DELETE
// /api/groups/{id}/dictionaries/{dictId}: another group's answers 404.
func (s *dictAPI) handleDeleteGroupDictionary(w http.ResponseWriter, r *http.Request) {
	gid := groupOf(r)
	s.deleteScoped(w, r, r.PathValue("dictId"), pack.PurgeGroup, gid)
}

// maxScopedUnpacked is what a personal or group Yomitan dictionary may
// unpack to (#330 review uploads-3).
const maxScopedUnpacked = 256 << 20

// scopedUpload is a personal or group dictionary's upload as receiveScoped
// read it: a plain Yomitan zip in a temporary file, staged (its manifest
// written from its index) in a temporary directory. done removes both.
type scopedUpload struct {
	stage    string
	pack     pack.Pack
	size     int64  // the zip's size
	unpacked uint64 // the sum of its entries' sizes
	language string // the language the person chose ("" = the file's)
	done     func()
}

// counted is what the dictionary counts towards the installer's quota
// (#317, #330 review uploads-3): what it unpacks to, or the file's size if
// that is larger.
func (u *scopedUpload) counted() int64 { return max(u.size, int64(u.unpacked)) }

// receiveScoped receives a plain Yomitan zip (multipart "pack", field
// "language" first) and stages it in a temporary directory under the packs
// folder; it answers the refusal itself (ok false). The caller calls done.
func (s *server) receiveScoped(w http.ResponseWriter, r *http.Request) (*scopedUpload, bool) {
	packsDir := filepath.Join(s.dataDir, "packs")
	if err := os.MkdirAll(packsDir, 0o755); err != nil {
		writeInternal(w, r, err)
		return nil, false
	}
	s.sweepStages(packsDir)
	stage, err := os.MkdirTemp(packsDir, ".stage-")
	if err != nil {
		writeInternal(w, r, err)
		return nil, false
	}
	zipPath := stage + ".zip"
	u := &scopedUpload{stage: stage, done: func() {
		os.Remove(zipPath)
		os.RemoveAll(stage)
	}}
	ok := false
	defer func() {
		if !ok {
			u.done()
		}
	}()
	up, err := intake.Receive(w, r, intake.Pack, zipPath)
	if err != nil {
		writeUploadError(w, r, err)
		return nil, false
	}
	u.size, u.language = up.Size, strings.TrimSpace(up.Fields["language"])
	zr, err := zip.OpenReader(zipPath)
	plain := err == nil && yomitan.IsPlainZip(&zr.Reader)
	if err == nil {
		for _, f := range zr.File {
			u.unpacked += f.UncompressedSize64
		}
		zr.Close()
	}
	if !plain {
		writeError(w, http.StatusBadRequest, "pack_invalid", "Only a Yomitan dictionary (its .zip as downloaded) can be added here.")
		return nil, false
	}
	// A personal or group dictionary unpacks to at most maxScopedUnpacked
	// (#330 review uploads-3; an administrator's has the archive rules'
	// 2 GiB). The zip's entries state their sizes, and reading an entry
	// past its stated size fails, so the sum bounds what the import reads.
	if u.unpacked > maxScopedUnpacked {
		writeError(w, http.StatusRequestEntityTooLarge, "too_large",
			fmt.Sprintf("This dictionary unpacks to more than %d MiB; a personal or group dictionary may unpack to at most that.", maxScopedUnpacked>>20))
		return nil, false
	}
	if err := stageYomitan(stage, zipPath, u.language); err != nil {
		if yomitan.IsLanguageRequired(err) {
			writeError(w, http.StatusUnprocessableEntity, "pack_language_required", "This Yomitan dictionary names no study language: choose one and upload it again.")
			return nil, false
		}
		writePackError(w, r, err, stage, s.dataDir)
		return nil, false
	}
	pk, err := pack.LoadExtracted(stage)
	if err != nil {
		writePackError(w, r, err, stage, s.dataDir)
		return nil, false
	}
	if !packSlug.MatchString(pk.Manifest.ID) {
		writeError(w, http.StatusBadRequest, "pack_invalid", "Invalid pack.")
		return nil, false
	}
	u.pack = pk
	ok = true
	return u, true
}

// importScoped receives a plain Yomitan zip, checks the installer's quota
// and imports it into sc.
func (s *server) importScoped(w http.ResponseWriter, r *http.Request, sc pack.InstallScope) {
	u, ok := s.receiveScoped(w, r)
	if !ok {
		return
	}
	defer u.done()
	// The quota (#317): what the dictionary unpacks to counts towards the
	// installer's total (#330 review uploads-3: before, the zip's size,
	// while the import grew the database by up to 200 times that).
	counted := u.counted()
	if err := storage.CheckQuota(r.Context(), s.db, s.dataDir, sc.InstalledBy, storage.QuotaTotal, max(counted, 1), false); err != nil {
		var over *storage.QuotaExceeded
		if errors.As(err, &over) {
			writeError(w, http.StatusRequestEntityTooLarge, "quota_exceeded", "This upload does not fit your storage quota.",
				map[string]any{"category": over.Category, "usedBytes": over.Used, "limitBytes": over.Limit})
			return
		}
		writeInternal(w, r, err)
		return
	}
	pk := u.pack
	sc.Bytes = counted
	pk.Manifest.ID = pack.ScopedID(sc, pk.Manifest.ID)
	ctx := pack.WithInstallScope(r.Context(), sc)
	s.dictArea.packMu.Lock()
	defer s.dictArea.packMu.Unlock()
	// No data package holds a scoped dictionary: no rebuild (packChanged).
	if _, err := packs.Import(ctx, s.db, pk); err != nil {
		writePackError(w, r, err, u.stage, s.dataDir)
		return
	}
	// The import committed: what follows runs to the end whether or not the
	// request is still open. A group admin's dictionary reaches every
	// member: audited first (#583); a failed row is a 500 once the rest is
	// done, as for the uninstall. A personal one is the person's own data,
	// like their other uploads.
	ctx = context.WithoutCancel(ctx)
	var auditErr error
	if sc.Scope == pack.ScopeGroup {
		auditErr = s.auditGroupDictionary(ctx, "group_dictionary_added", sc.InstalledBy, sc.GroupID, pk.Manifest.ID)
	}
	d, err := dict.ScopedByPack(ctx, s.db, pk.Manifest.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	s.offlineScopedChanged(ctx, d.ID) // a re-import of a kept dictionary: its offline file again (#455)
	if auditErr != nil {
		writeInternal(w, r, auditErr)
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

// dictionaryCheck is the body of a dry run (#366 part 2): what the import
// of the same upload would install.
type dictionaryCheck struct {
	Format       string `json:"format"`
	Name         string `json:"name"`
	Version      string `json:"version"`
	Language     string `json:"language"`
	FileLanguage string `json:"fileLanguage"`
	License      string `json:"license"`
	Attribution  string `json:"attribution"`
	Terms        int    `json:"terms"`
	Kanji        int    `json:"kanji"`
	Bytes        int64  `json:"bytes"`
	Fits         bool   `json:"fits"`
}

// handleCheckMyDictionary serves POST /api/account/dictionaries/check: a dry run of a personal
// dictionary import (checkScoped): the upload is read and checked and the answer says what would be
// installed and whether it fits the caller's quota; nothing is stored.
func (s *dictAPI) handleCheckMyDictionary(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	s.checkScoped(w, r, u.ID)
}

// handleCheckGroupDictionary serves POST /api/groups/{id}/dictionaries/check: a dry run of a group
// dictionary import by a group admin (checkScoped): the upload is read and checked and the answer
// says what would be installed and whether it fits the quota; nothing is stored.
func (s *dictAPI) handleCheckGroupDictionary(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	s.checkScoped(w, r, u.ID)
}

// checkScoped is the dry run of importScoped: the same upload, gate and
// checks, every row of the file read, and the answer is what the import
// would install and whether it fits the installer's quota. It is
// read-only: the upload and its stage are removed, nothing is written to
// the database and nothing counts towards the quota.
func (s *server) checkScoped(w http.ResponseWriter, r *http.Request, installer int64) {
	u, ok := s.receiveScoped(w, r)
	if !ok {
		return
	}
	defer u.done()
	got, err := dict.CheckYomitan(u.pack.Dir)
	if err != nil {
		writePackError(w, r, err, u.stage, s.dataDir)
		return
	}
	fits := true
	if err := storage.CheckQuota(r.Context(), s.db, s.dataDir, installer, storage.QuotaTotal, max(u.counted(), 1), false); err != nil {
		var over *storage.QuotaExceeded
		if !errors.As(err, &over) {
			writeInternal(w, r, err)
			return
		}
		fits = false
	}
	m := u.pack.Manifest
	fileLanguage := ""
	if src, err := yomitan.Open(u.pack.Dir); err == nil {
		if ix, err := src.ReadIndex(); err == nil {
			fileLanguage = strings.ToLower(strings.TrimSpace(ix.SourceLanguage))
		}
		src.Close()
	}
	writeJSON(w, http.StatusOK, dictionaryCheck{Format: m.Format, Name: m.Name, Version: m.Version, Language: m.Language,
		FileLanguage: fileLanguage, License: m.License, Attribution: m.Attribution, Terms: got.Terms, Kanji: got.Kanji,
		Bytes: u.counted(), Fits: fits})
}

// deleteScoped purges the dictionary rawID when where (over the scope
// columns, ?1 = owner) holds for it; else 404.
func (s *server) deleteScoped(w http.ResponseWriter, r *http.Request, rawID, where string, owner int64) {
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "Dictionary not found.")
		return
	}
	s.dictArea.packMu.Lock()
	defer s.dictArea.packMu.Unlock()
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
		writeInternal(w, r, err)
		return
	}
	s.offlineSweep() // its offline files leave the disk (#455)
	if where == pack.PurgeGroup {
		if err := s.auditGroupDictionary(context.WithoutCancel(r.Context()), "group_dictionary_removed", userOf(r).ID, owner, packID); err != nil {
			writeInternal(w, r, err)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// auditGroupDictionary writes a group dictionary's audit row (#583): the
// group admin, the group and the dictionary's pack id. For a Yomitan file
// that id is made from the file's title (pack.ScopedID, yomitan's slug),
// cut to 64 bytes: administrators see a scoped dictionary's metadata
// anyway.
func (s *server) auditGroupDictionary(ctx context.Context, action string, actorID, groupID int64, packID string) error {
	return auth.Audit(ctx, s.db, auth.AuditEvent{Action: action, ActorID: actorID,
		Detail: map[string]any{"groupId": groupID, "packId": auditPackID(packID)}})
}

// handleAdminScopedDictionaries serves GET /api/admin/dictionaries/scoped: every group and personal
// dictionary on the server (#318), largest first, metadata only (owner, language, size), never
// their content.
func (s *dictAPI) handleAdminScopedDictionaries(w http.ResponseWriter, r *http.Request) {
	out, err := dict.ListAdminScoped(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"dictionaries": out})
}

// scopedPackID reports a group or personal pack's id (#318): the admin
// pack routes never list or touch one.
func scopedPackID(packID string) bool { return strings.HasPrefix(packID, "~") }
