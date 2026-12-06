package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"qinqin/internal/ankiimport"
	"qinqin/internal/intake"
	"qinqin/internal/lexicon"
	"qinqin/internal/starter"
	"qinqin/internal/study"
	"qinqin/internal/study/rows"
	"qinqin/internal/workspaces"
)

// ankiImportTimeout bounds reading, matching and writing one import.
const ankiImportTimeout = 10 * time.Minute

// ankiImportDir holds the uploaded file and the collection copy while an
// import reads them; both are removed when it answers.
func (s *server) ankiImportDir() string { return filepath.Join(s.dataDir, "tmp", "anki-import") }

// handleAnkiImportPreview serves POST /api/import/anki/preview
// (docs/contracts/anki-import/README.md): the note types and their mapping,
// the decks, the counts and the unmatched notes. It stores nothing.
func (s *server) handleAnkiImportPreview(w http.ResponseWriter, r *http.Request) {
	s.ankiImport(w, r, false)
}

// handleAnkiImport serves POST /api/import/anki: the same reading, then
// the cards, decks and review events are written.
func (s *server) handleAnkiImport(w http.ResponseWriter, r *http.Request) { s.ankiImport(w, r, true) }

func (s *server) ankiImport(w http.ResponseWriter, r *http.Request, write bool) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	release, ok := s.ankiImports.acquire(u.ID, 1)
	if !ok {
		writeError(w, http.StatusConflict, "anki_import_running", "An import of yours is already running.")
		return
	}
	defer release()
	dir := s.ankiImportDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		writeInternal(w, r)
		return
	}
	var name [12]byte
	rand.Read(name[:])
	up, err := intake.Receive(w, r, intake.Anki, filepath.Join(dir, "upload-"+hex.EncodeToString(name[:])))
	if err != nil {
		writeUploadError(w, r, err)
		return
	}
	defer up.Remove()
	ws, ok := parseWorkspaceID(formField(up, r, "workspace"))
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "Form field \"workspace\" with a workspace id required.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), ankiImportTimeout)
	defer cancel()
	language, err := workspaces.Language(ctx, s.db, u.ID, ws)
	if errors.Is(err, workspaces.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "No such workspace.")
		return
	}
	if err != nil {
		writeInternal(w, r)
		return
	}
	o := ankiimport.Options{UserID: u.ID, WorkspaceID: ws, Language: language, Now: s.now().UTC(),
		FallbackDeck: strings.TrimSuffix(up.Name, filepath.Ext(up.Name))}
	if raw := strings.TrimSpace(formField(up, r, "mapping")); raw != "" {
		if json.Unmarshal([]byte(raw), &o.Mappings) != nil {
			writeError(w, http.StatusBadRequest, "bad_request", "Form field \"mapping\" must be a JSON object of note type mappings.")
			return
		}
	}
	if deck := strings.TrimSpace(formField(up, r, "deck")); deck != "" && deck != "anki" {
		if deck != ankiimport.GeneralDeckID {
			if _, live, err := study.Get(ctx, s.db, u.ID, ws, rows.Decks, deck); err != nil || !live {
				writeError(w, http.StatusNotFound, "not_found", "No such deck.")
				return
			}
		}
		o.Deck = deck
	}
	var col *ankiimport.Collection
	switch up.Type {
	case intake.TypeZip:
		col, err = ankiimport.ReadPackage(ctx, up.Path, dir)
	default:
		var f *os.File
		if f, err = os.Open(up.Path); err == nil {
			col, err = ankiimport.ReadText(f)
			f.Close()
		}
	}
	var plan *ankiimport.Plan
	if err == nil {
		plan, err = ankiimport.Build(ctx, col, o, starter.Lexicon{Store: lexicon.Store{DB: s.db}})
	}
	if err != nil {
		writeAnkiImportError(w, r, err)
		return
	}
	if !write {
		writeJSON(w, http.StatusOK, ankiPreview(col, plan, o))
		return
	}
	res, err := ankiimport.Write(ctx, s.db, plan, o)
	if err != nil {
		writeAnkiImportError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func writeAnkiImportError(w http.ResponseWriter, r *http.Request, err error) {
	if e, ok := ankiimport.IsError(err); ok {
		status := http.StatusUnprocessableEntity
		if e.Code == ankiimport.CodeTooLarge {
			status = http.StatusRequestEntityTooLarge
		}
		writeError(w, status, e.Code, e.Message)
		return
	}
	log.Printf("anki import %s: %v", r.URL.Path, err)
	writeInternal(w, r)
}

// The preview answer (anki-import/preview.json).
type ankiPreviewType struct {
	ID      string             `json:"id"`
	Name    string             `json:"name"`
	Cloze   bool               `json:"cloze"`
	Fields  []string           `json:"fields"`
	Mapping ankiimport.Mapping `json:"mapping"`
	Notes   int                `json:"notes"`
	Samples [][]string         `json:"samples"`
}

type ankiPreviewDeck struct {
	Name  string `json:"name"`
	Cards int    `json:"cards"`
}

type ankiPreviewBody struct {
	Format    string            `json:"format"`
	NoteTypes []ankiPreviewType `json:"noteTypes"`
	Decks     []ankiPreviewDeck `json:"decks"`
	Counts    ankiimport.Counts `json:"counts"`
	Unmatched []ankiimport.Word `json:"unmatched"`
}

// ankiPreview lists the note types that have notes (with three samples,
// each field cleaned and cut), the decks the matched cards go into and the
// counts.
func ankiPreview(col *ankiimport.Collection, p *ankiimport.Plan, o ankiimport.Options) ankiPreviewBody {
	out := ankiPreviewBody{Format: p.Format, NoteTypes: []ankiPreviewType{}, Decks: []ankiPreviewDeck{}, Counts: p.Counts,
		Unmatched: p.Unmatched}
	byType := make([]*ankiPreviewType, len(col.NoteTypes))
	for _, n := range col.Notes {
		pt := byType[n.Type]
		if pt == nil {
			nt := col.NoteTypes[n.Type]
			pt = &ankiPreviewType{ID: nt.ID, Name: nt.Name, Cloze: nt.Cloze, Fields: nt.Fields, Mapping: p.Mappings[nt.ID], Samples: [][]string{}}
			byType[n.Type] = pt
		}
		pt.Notes++
		if len(pt.Samples) < 3 {
			sample := make([]string, len(n.Fields))
			for i, f := range n.Fields {
				sample[i] = cutRunes(ankiimport.CleanField(f, col.HTML), 120)
			}
			pt.Samples = append(pt.Samples, sample)
		}
	}
	for _, pt := range byType {
		if pt != nil {
			out.NoteTypes = append(out.NoteTypes, *pt)
		}
	}
	if o.Deck == "" {
		counts := map[string]int{}
		for _, c := range p.Cards {
			counts[c.Deck]++
		}
		for name, n := range counts {
			out.Decks = append(out.Decks, ankiPreviewDeck{Name: name, Cards: n})
		}
		slices.SortFunc(out.Decks, func(a, b ankiPreviewDeck) int { return strings.Compare(a.Name, b.Name) })
	}
	return out
}

func cutRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "…"
}
