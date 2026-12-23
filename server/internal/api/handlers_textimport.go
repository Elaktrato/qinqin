package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"
	"unicode/utf8"

	"qinqin/internal/intake"
	"qinqin/internal/library"
	"qinqin/internal/library/epub"
	"qinqin/internal/library/textimport"
	"qinqin/internal/netguard"
)

// WithImportPolicy sets the network guard of the text import's URL fetch
// (QINQIN_IMPORT_ALLOW_PRIVATE); the default refuses private targets.
func WithImportPolicy(p netguard.GuardPolicy) Option {
	return func(s *server) { s.studyArea.importPolicy = p }
}

// importPreviewChapter is one chapter of an import preview.
type importPreviewChapter struct {
	Title      string `json:"title"`
	Paragraphs int    `json:"paragraphs"`
}

// importPreview is the answer of POST /api/library/import with preview=1
// (docs/contracts/library/README.md, "Importing your own text").
type importPreview struct {
	Title            string                 `json:"title"`
	Author           string                 `json:"author"`
	Language         string                 `json:"language"`
	DetectedLanguage string                 `json:"detectedLanguage"`
	Format           string                 `json:"format"`
	Encoding         string                 `json:"encoding"`
	Source           string                 `json:"source"`
	SourceURL        string                 `json:"sourceUrl"`
	ChapterCount     int                    `json:"chapterCount"`
	Characters       int                    `json:"characters"`
	Chapters         []importPreviewChapter `json:"chapters"`
}

// importError maps a parse or fetch error to a response.
func importError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, textimport.ErrBadKind):
		writeError(w, http.StatusBadRequest, "bad_request", "Form field \"kind\" must be paste, file, url or pdf.")
	case errors.Is(err, textimport.ErrUnsupported):
		writeError(w, http.StatusUnsupportedMediaType, "import_unsupported", "Not a text, epub, subtitle file or web page this import reads.")
	case errors.Is(err, textimport.ErrEncoding):
		writeError(w, http.StatusUnprocessableEntity, "import_encoding", "The text's encoding was not recognised; save it as UTF-8.")
	case errors.Is(err, textimport.ErrEmpty):
		writeError(w, http.StatusUnprocessableEntity, "import_empty", "No readable Chinese or Japanese text.")
	case errors.Is(err, textimport.ErrTooLarge):
		writeError(w, http.StatusRequestEntityTooLarge, "too_large", "Text too large.")
	case errors.Is(err, textimport.ErrBlocked):
		writeError(w, http.StatusUnprocessableEntity, "url_blocked", "This address cannot be fetched.")
	case errors.Is(err, textimport.ErrFetch):
		writeError(w, http.StatusBadGateway, "fetch_failed", "The page could not be fetched.")
	case errors.Is(err, epub.ErrInvalid):
		writeError(w, http.StatusUnprocessableEntity, "epub_unreadable", "Not a readable epub.")
	default:
		writeInternal(w, r, err)
	}
}

// handleImportText serves POST /api/library/import (#69): a paste, a
// text, epub or subtitle file, a web page fetched through the network
// guard, or the pages' text of a PDF read on the device (#469), read into chapters and either previewed (preview=1: 200 with
// the title, languages, format and chapters) or stored in the library of
// the caller's workspace named by "workspace" (201 with the book).
func (s *studyAPI) handleImportText(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	up, err := intake.Receive(w, r, intake.TextImport, "")
	if err != nil {
		writeUploadError(w, r, err)
		return
	}
	if s.refuseOverQuota(w, r, u.ID, intake.TextImport, up.Size) {
		return
	}
	workspaceID, ok := parseWorkspaceID(formField(up, r, "workspace"))
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "Form field \"workspace\" with a workspace id required.")
		return
	}
	store := s.library()
	// Unknown or foreign workspaces are refused before anything is read
	// or fetched.
	wsLang, err := store.WorkspaceLanguage(r.Context(), u.ID, workspaceID)
	if err != nil {
		libraryError(w, r, err)
		return
	}
	in := textimport.Input{
		Kind:              formField(up, r, "kind"),
		URL:               formField(up, r, "url"),
		Title:             formField(up, r, "title"),
		WorkspaceLanguage: wsLang,
	}
	video, ok := importVideo(formField(up, r, "videoName"), formField(up, r, "videoMs"), in.Kind)
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request",
			"Form fields \"videoName\" and \"videoMs\" go together, with a subtitle file: a name of 1 to 255 characters and a length in milliseconds from 1 to under 100 hours.")
		return
	}
	in.Video = video
	// Every import takes the user's one import slot (shared with the
	// source and feed imports and the book upload): one person parses one
	// text at a time (a video's subtitle lines too), and a fetch's
	// outbound requests stay bounded.
	releaseImport, ok := s.imports.acquire(u.ID, 1)
	if !ok {
		writeError(w, http.StatusTooManyRequests, "import_busy", "Another import is already running.")
		return
	}
	defer releaseImport()
	if lines := formField(up, r, "lines"); lines != "" {
		s.importSubtitleLines(w, r, up, in, lines)
		return
	}
	switch in.Kind {
	case textimport.KindPaste, textimport.KindFile, textimport.KindPDF:
		if !up.Present {
			writeError(w, http.StatusBadRequest, "bad_request", "Multipart field \"file\" with the text required.")
			return
		}
		in.Data, in.Filename = up.Data, up.Name
	case textimport.KindURL:
		if in.URL == "" {
			writeError(w, http.StatusBadRequest, "bad_request", "Form field \"url\" required.")
			return
		}
	default:
		importError(w, r, textimport.ErrBadKind)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), textimport.FetchTimeout+importTimeoutSlack)
	defer cancel()
	im := textimport.Importer{Fetcher: &textimport.Fetcher{Policy: s.importPolicy}}
	res, err := im.Import(ctx, in)
	if err != nil {
		importError(w, r, err)
		return
	}

	if formField(up, r, "preview") == "1" {
		p := importPreview{
			Title: res.Title, Author: res.Author, Language: res.Language, DetectedLanguage: res.Detected,
			Format: string(res.Format), Encoding: res.Encoding, Source: res.Source, SourceURL: res.SourceURL,
			ChapterCount: len(res.Chapters), Chapters: []importPreviewChapter{},
		}
		for i, c := range res.Chapters {
			for _, para := range c.Paragraphs {
				for _, run := range para {
					p.Characters += utf8.RuneCountInString(run.Text)
				}
			}
			if i < textimport.PreviewChapters {
				p.Chapters = append(p.Chapters, importPreviewChapter{Title: c.Title, Paragraphs: len(c.Paragraphs)})
			}
		}
		writeJSON(w, http.StatusOK, p)
		return
	}

	// The quota counts what is stored (#424, as #330 uploads-3 did for
	// /api/library/upload): an epub's chapters may be far larger than the
	// upload, and a fetched page arrives as no upload at all.
	stored, err := json.Marshal(res.Chapters)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if int64(len(stored)) > up.Size && s.refuseOverQuota(w, r, u.ID, intake.TextImport, int64(len(stored))) {
		return
	}
	// Create checks the workspace's language against the book's: a text
	// that is clearly another language is a language_mismatch.
	book, err := store.Create(r.Context(), library.Book{
		UserID:      u.ID,
		WorkspaceID: workspaceID,
		Language:    res.Language,
		Title:       res.Title,
		Author:      res.Author,
		Source:      res.Source,
		SourceID:    res.SourceID,
		SourceURL:   res.SourceURL,
		Video:       res.Video,
	}, res.Chapters)
	if err != nil {
		libraryError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, book)
}

// importVideo reads a video text's form fields (#470): both absent is no
// video; otherwise both must be there, with kind file, a name that is not
// blank once cleaned and at most library.MaxVideoName code points, and a
// length in whole milliseconds from 1 to library.MaxVideoMs.
func importVideo(name, ms, kind string) (*library.Video, bool) {
	if name == "" && ms == "" {
		return nil, true
	}
	if kind != textimport.KindFile {
		return nil, false
	}
	clean, ok := textimport.CleanVideoName(name)
	if !ok {
		return nil, false
	}
	n, err := strconv.ParseInt(ms, 10, 64)
	if err != nil || n < 1 || n > library.MaxVideoMs {
		return nil, false
	}
	return &library.Video{Name: clean, DurationMs: n}, true
}

// importSubtitleLines answers lines=1 (#554): a video's second subtitle, a
// subtitle file of kind file read into its lines by the same reader and
// stored nowhere. It goes with no video and no preview; no language is
// asked for.
func (s *studyAPI) importSubtitleLines(w http.ResponseWriter, r *http.Request, up *intake.Upload, in textimport.Input, lines string) {
	if lines != "1" || in.Kind != textimport.KindFile || in.Video != nil || formField(up, r, "preview") != "" {
		writeError(w, http.StatusBadRequest, "bad_request",
			"Form field \"lines\" is 1, with kind file and a subtitle file, without a video or a preview.")
		return
	}
	if !up.Present {
		writeError(w, http.StatusBadRequest, "bad_request", "Multipart field \"file\" with the subtitles required.")
		return
	}
	res, err := textimport.ReadSubtitleLines(up.Name, up.Data, in.WorkspaceLanguage)
	if err != nil {
		importError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, res)
}

// importTimeoutSlack is the time the parse may take after a fetch.
const importTimeoutSlack = 10 * time.Second
