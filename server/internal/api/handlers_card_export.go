package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/deckexport"
	"qinqin/internal/workspaces"
)

// ticketCardExport is the ticket kind of a card export (#141).
const ticketCardExport = "card-export"

// cardExportTimeout bounds the building and streaming of one card export.
const cardExportTimeout = 5 * time.Minute

// cardExports allows one running card export per user.
type cardExports struct {
	mu      sync.Mutex
	running map[int64]bool
}

func (c *cardExports) begin(userID int64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.running == nil {
		c.running = map[int64]bool{}
	}
	if c.running[userID] {
		return false
	}
	c.running[userID] = true
	return true
}

func (c *cardExports) end(userID int64) {
	c.mu.Lock()
	delete(c.running, userID)
	c.mu.Unlock()
}

// cardExportDir holds the temporary Anki collections while they stream.
func (s *server) cardExportDir() string { return filepath.Join(s.dataDir, "tmp", "card-export") }

// handleCardExportStart serves POST /api/export/cards
// (docs/contracts/export/README.md): it checks the request and that some of
// its cards are the caller's live cards in the caller's workspace, and
// issues a 60 s single-use download ticket that carries the request.
func (s *server) handleCardExportStart(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	body, ok := readBody(w, r, deckexport.MaxBodyBytes)
	if !ok {
		return
	}
	req, err := deckexport.ParseRequest(body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", badRequestText(err))
		return
	}
	owned, err := workspaces.Owned(r.Context(), s.db, u.ID, req.WorkspaceID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	if !owned {
		writeError(w, http.StatusNotFound, "not_found", "No such workspace.")
		return
	}
	if ok, retry := s.authLimiter("card-export").Allow(int64Key(u.ID)); !ok {
		writeRateLimitedAs(w, retry, "exports")
		return
	}
	chosen, _, err := deckexport.SelectCards(r.Context(), s.db, u.ID, req)
	if err != nil {
		writeInternal(w, r)
		return
	}
	if len(chosen) == 0 {
		writeError(w, http.StatusUnprocessableEntity, "export_no_cards", "None of these cards is one of your cards in this workspace.")
		return
	}
	csvOnly := deckexport.CSVOnly(chosen)
	if req.Format == deckexport.FormatAPKG && csvOnly == len(chosen) {
		writeError(w, http.StatusUnprocessableEntity, "export_no_anki_cards",
			"None of these cards can go to Anki (only vocab, reverse and cloze cards can); export them as CSV.")
		return
	}
	token := s.tickets.issueExtra(u.ID, ticketCardExport, ticketTTL, s.now(), string(body))
	writeJSON(w, http.StatusOK, map[string]any{
		"url": "/api/export/cards/" + token, "expiresInSeconds": int(ticketTTL.Seconds()),
		"cards": len(chosen), "csvOnly": csvOnly,
	})
}

// badRequestText is a request error's reason as a sentence.
func badRequestText(err error) string {
	msg := strings.TrimPrefix(err.Error(), deckexport.ErrBadRequest.Error()+": ")
	if msg == "" {
		return "Bad request."
	}
	return strings.ToUpper(msg[:1]) + msg[1:] + "."
}

// handleCardExportDownload serves GET /api/export/cards/{ticket}: the live
// ticket is the credential. The CSV streams row by row; the Anki package is
// built in a temporary file (removed at the end) and streamed from it.
func (s *server) handleCardExportDownload(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	uid, extra, ok := s.tickets.consumeExtra(r.PathValue("ticket"), ticketCardExport, s.now())
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "This download link is not valid any more.")
		return
	}
	who, err := auth.ActiveUser(r.Context(), s.db, uid)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "This download link is not valid any more.")
		return
	}
	req, err := deckexport.ParseRequest([]byte(extra))
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "This download link is not valid any more.")
		return
	}
	if !s.cardExports.begin(uid) {
		writeError(w, http.StatusConflict, "export_running", "An export of your cards is already running.")
		return
	}
	defer s.cardExports.end(uid)
	ctx, cancel := context.WithTimeout(r.Context(), cardExportTimeout)
	defer cancel()
	now := s.now()
	x, err := deckexport.Prepare(ctx, s.db, uid, req, now)
	switch {
	case errors.Is(err, deckexport.ErrTooLarge):
		writeError(w, http.StatusUnprocessableEntity, "export_too_large", err.Error())
		return
	case err != nil && r.Context().Err() != nil:
		writeClientGone(w)
		return
	case err != nil:
		log.Printf("card export: user %d: %v", uid, err)
		writeInternal(w, r)
		return
	}
	tw := &trackWriter{ResponseWriter: w}
	dw := newDeadlineWriter(tw, http.NewResponseController(w), streamWindow, time.Now)
	ext, typ := "csv", "text/csv; charset=utf-8"
	if req.Format == deckexport.FormatAPKG {
		ext, typ = "apkg", "application/octet-stream"
	}
	w.Header().Set("Content-Type", typ)
	w.Header().Set("Content-Disposition", `attachment; filename="`+downloadName("qinqin-cards", who.Username, now, ext)+`"`)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if req.Format == deckexport.FormatAPKG {
		err = os.MkdirAll(s.cardExportDir(), 0o700)
		if err == nil {
			err = deckexport.WriteAPKG(ctx, dw, x, s.cardExportDir())
		}
	} else {
		err = deckexport.WriteCSV(ctx, dw, x)
	}
	if err == nil {
		return
	}
	if !tw.wrote {
		w.Header().Del("Content-Disposition")
		w.Header().Del("Content-Type")
		switch {
		case errors.Is(err, deckexport.ErrTooLarge):
			writeError(w, http.StatusUnprocessableEntity, "export_too_large", err.Error())
		case errors.Is(err, deckexport.ErrNothingForAnki):
			writeError(w, http.StatusUnprocessableEntity, "export_no_anki_cards",
				"None of these cards can go to Anki (only vocab, reverse and cloze cards can); export them as CSV.")
		case r.Context().Err() != nil:
			writeClientGone(w)
		default:
			log.Printf("card export: user %d: %v", uid, err)
			writeInternal(w, r)
		}
		return
	}
	if r.Context().Err() == nil {
		log.Printf("card export: user %d: cut short: %v", uid, err)
	}
	// Part of the file is out: end the connection so the download fails
	// instead of looking complete.
	panic(http.ErrAbortHandler)
}
