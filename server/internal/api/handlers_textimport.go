package api

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"
	"unicode/utf8"

	"qinqin/internal/library"
	"qinqin/internal/library/epub"
	"qinqin/internal/library/textimport"
	"qinqin/internal/netguard"
)

// WithImportPolicy sets the network guard of the text import's URL fetch
// (QINQIN_IMPORT_ALLOW_PRIVATE); the default refuses private targets.
func WithImportPolicy(p netguard.GuardPolicy) Option {
	return func(s *server) { s.importPolicy = p }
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
		writeError(w, http.StatusBadRequest, "bad_request", "Form field \"kind\" must be paste, file or url.")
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
		writeInternal(w, r)
	}
}

// handleImportText serves POST /api/library/import (#69): a paste, a
// text, epub or subtitle file, or a web page fetched through the network
// guard, read into chapters and either previewed (preview=1: 200 with
// the title, languages, format and chapters) or stored in the library of
// the caller's workspace named by "workspace" (201 with the book).
func (s *server) handleImportText(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, textimport.MaxBytes+multipartOverhead)
	if err := r.ParseMultipartForm(maxUploadMemory); err != nil {
		badBody(w, err)
		return
	}
	defer r.MultipartForm.RemoveAll()
	workspaceID, ok := parseWorkspaceID(r.FormValue("workspace"))
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "Form field \"workspace\" with a workspace id required.")
		return
	}
	store := s.library()
	// Unknown or foreign workspaces are refused before anything is read
	// or fetched.
	wsLang, err := store.WorkspaceLanguage(r.Context(), u.ID, workspaceID)
	if err != nil {
		libraryError(w, err)
		return
	}
	in := textimport.Input{
		Kind:              r.FormValue("kind"),
		URL:               r.FormValue("url"),
		Title:             r.FormValue("title"),
		WorkspaceLanguage: wsLang,
	}
	switch in.Kind {
	case textimport.KindPaste, textimport.KindFile:
		file, header, err := r.FormFile("file")
		if err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", "Multipart field \"file\" with the text required.")
			return
		}
		defer file.Close()
		data, err := io.ReadAll(io.LimitReader(file, textimport.MaxBytes+1))
		if err != nil {
			badBody(w, err)
			return
		}
		if len(data) > textimport.MaxBytes {
			writeError(w, http.StatusRequestEntityTooLarge, "too_large", "Text too large.")
			return
		}
		in.Data, in.Filename = data, header.Filename
	case textimport.KindURL:
		if in.URL == "" {
			writeError(w, http.StatusBadRequest, "bad_request", "Form field \"url\" required.")
			return
		}
		// A fetch takes the user's one import slot (shared with the
		// source import), which bounds outbound requests.
		if !s.startImport(u.ID) {
			writeError(w, http.StatusTooManyRequests, "import_busy", "Another import is already running.")
			return
		}
		defer s.endImport(u.ID)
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

	if r.FormValue("preview") == "1" {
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
	}, res.Chapters)
	if err != nil {
		libraryError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, book)
}

// importTimeoutSlack is the time the parse may take after a fetch.
const importTimeoutSlack = 10 * time.Second
