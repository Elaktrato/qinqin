package api

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"qinqin/internal/metrics"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
)

const maxInstallBody = 4 << 10 // {"license": "..."}

// handleInstallStaged serves POST /api/admin/packs/staged/{token}: the
// body must echo the staged manifest's licence string exactly, which
// proves the admin was shown the licence the server parsed. The import
// then runs in the background and the route answers 202.
func (s *dictAPI) handleInstallStaged(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var req struct {
		License string `json:"license"`
	}
	if !decodeBody(w, r, &req, maxInstallBody, true) {
		return
	}
	token := r.PathValue("token")
	var refusal string // "": the import starts
	found := s.stages().with(token, u.ID, s.now(), func(st *stagedPack) {
		switch {
		case st.status == stageImporting:
			refusal = "importing"
		case st.status != stageStaged:
			refusal = "processed"
		case req.License != st.license:
			refusal = "licence"
		default:
			st.status = stageImporting
		}
	})
	switch {
	case !found:
		writeError(w, http.StatusNotFound, "not_found", "Staged pack not found.")
	case refusal == "importing":
		writeError(w, http.StatusConflict, "pack_import_running", "This pack is already being imported.")
	case refusal == "processed":
		writeError(w, http.StatusConflict, "conflict", "This staged pack was already installed or refused.")
	case refusal == "licence":
		writeError(w, http.StatusConflict, "licence_mismatch", "Confirm the pack's licence: the licence sent is not the staged pack's.")
	default:
		// The job outlives the request: a proxy timeout or a closed tab
		// must not abort or half-apply the import. The server's shutdown
		// does cancel it (#170): the import's transaction rolls back, and
		// the admin stages the pack again.
		ctx, cancel := context.WithCancel(context.WithoutCancel(r.Context()))
		stop := context.AfterFunc(s.bg, cancel)
		s.goBackground(func() {
			defer stop()
			defer cancel()
			s.runStagedImport(ctx, token, u.ID)
		})
		writeJSON(w, http.StatusAccepted, map[string]string{"status": stageImporting})
	}
}

// shutdownImportText is the failure of an import the server's shutdown
// cancelled before it committed.
const shutdownImportText = "The server shut down before the import finished; nothing was installed. Upload the pack again."

// filesWarning is shown when the import was committed but its files
// could not be moved into place.
const filesWarning = "Installed, but the pack files could not be moved into place — see the server log"

// auditWarning is shown when the pack was installed but its audit row
// could not be written (#583).
const auditWarning = "Installed, but the audit log could not be written — see the server log"

// joinWarning adds next to the warnings so far, once each.
func joinWarning(so, next string) string {
	switch {
	case so == "":
		return next
	case strings.Contains(so, next):
		return so
	}
	return so + "; " + next
}

// runStagedImport imports the staged pack under the pack mutex, moves its
// files into <data>/packs/<type>/<id>/<version>/ and records the outcome.
// Whatever happens — an error, a panic — the pack mutex is released, the
// stage directory removed, the status set and the done hook told.
func (s *dictAPI) runStagedImport(ctx context.Context, token string, userID int64) {
	var st stagedPack
	s.stages().with(token, userID, s.now(), func(p *stagedPack) { st = *p })
	started := time.Now()

	var (
		summary, warning, errMsg string
		installed                *packs.Installed
	)
	func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("pack import of %s panicked: %v\n%s", st.pack.ID, r, debug.Stack())
				errMsg, installed, summary, warning = "import failed — see the server log", nil, "", ""
			}
		}()
		s.packMu.Lock()
		defer s.packMu.Unlock()
		importer := s.test.importPack
		if importer == nil {
			// Uploads never carry audio packs (the stage handler refuses them), so no audio store;
			// font packs keep their slices under <data>/fonts.
			importer = func(ctx context.Context, sqlDB *sql.DB, p pack.Pack) (string, error) {
				return packs.Import(ctx, sqlDB, p, packs.WithFontStore(filepath.Join(s.dataDir, "fonts")), packs.WithOnChange(s.packChanged))
			}
		}
		var err error
		if ctx.Err() != nil {
			errMsg = shutdownImportText
			return
		}
		// The import reports how far it is (the Yomitan import: banks read).
		ctx := pack.WithProgress(ctx, func(done, total int) {
			s.stages().with(token, userID, s.now(), func(p *stagedPack) { p.progress = &stageProgress{Done: done, Total: total} })
		})
		if summary, err = importer(ctx, s.db, st.pack); err != nil {
			errMsg = packErrorText(err, st.dir, s.dataDir)
			if ctx.Err() != nil {
				errMsg = shutdownImportText
			}
			return
		}
		// The import is committed. From here a problem is a warning, not a
		// failure: the pack is installed, and a shutdown no longer stops the
		// few steps left (the audit row, moving its files, reading its row
		// back).
		ctx = context.WithoutCancel(ctx)
		if err := s.auditInstall(ctx, userID, st.pack.Type, st.registryID); err != nil {
			log.Printf("pack %s: audit: %v", st.pack.ID, err)
			warning = auditWarning
		}
		if err := placePack(filepath.Join(s.dataDir, "packs"), st.pack.Manifest, st.root, token); err != nil {
			log.Printf("pack %s: move files into place: %v", st.pack.ID, err)
			warning = joinWarning(warning, filesWarning)
		}
		found, err := packs.Find(ctx, s.db, st.pack.Type, st.registryID)
		if err != nil {
			log.Printf("pack %s: read back registry row: %v", st.pack.ID, err)
			warning = joinWarning(warning, filesWarning)
			return
		}
		installed = &found
	}()
	os.RemoveAll(st.dir)
	metrics.PackImported(st.pack.Type, errMsg == "", time.Since(started))

	s.stages().with(token, userID, s.now(), func(p *stagedPack) {
		p.expires = s.now().Add(stageTTL)
		if errMsg != "" {
			p.status, p.errMsg = stageFailed, errMsg
			return
		}
		p.status, p.summary, p.result, p.warning = stageDone, summary, installed, warning
	})
	if s.test.importDone != nil {
		s.test.importDone <- token
	}
}

// handleStagedStatus serves GET /api/admin/packs/staged/{token}: the state of an uploaded pack:
// staged (checked, waiting), importing (with progress), done (with the installed pack and a
// summary) or failed (with the error); 404 for an unknown token.
func (s *dictAPI) handleStagedStatus(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var out struct {
		Status   string           `json:"status"`
		Progress *stageProgress   `json:"progress,omitempty"`
		Pack     *packs.Installed `json:"pack,omitempty"`
		Summary  string           `json:"summary,omitempty"`
		Error    string           `json:"error,omitempty"`
		Warning  string           `json:"warning,omitempty"`
	}
	found := s.stages().with(r.PathValue("token"), u.ID, s.now(), func(st *stagedPack) {
		out.Status, out.Pack, out.Summary, out.Error, out.Warning = st.status, st.result, st.summary, st.errMsg, st.warning
		if st.status == stageImporting {
			out.Progress = st.progress
		}
	})
	if !found {
		writeError(w, http.StatusNotFound, "not_found", "Staged pack not found.")
		return
	}
	writeJSON(w, http.StatusOK, out)
}
