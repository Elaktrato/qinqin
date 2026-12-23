package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"qinqin/internal/intake"
	"qinqin/internal/lang"
	"qinqin/internal/library"
	"qinqin/internal/library/epub"
)

func (s *server) library() library.Store {
	return library.Store{DB: s.db, Dir: filepath.Join(s.dataDir, "books"), Linked: s.linkedBook}
}

// libraryError maps a store error to a response; internal errors never
// leak details.
func libraryError(w http.ResponseWriter, r *http.Request, err error) {
	var mismatch *library.LanguageMismatchError
	switch {
	case errors.Is(err, library.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
	case errors.Is(err, library.ErrDuplicate):
		writeError(w, http.StatusConflict, "book_exists", "Book already in library.")
	case errors.Is(err, library.ErrWorkspaceNotFound):
		writeError(w, http.StatusNotFound, "workspace_not_found", "No such workspace.")
	case errors.As(err, &mismatch):
		writeError(w, http.StatusUnprocessableEntity, "language_mismatch", err.Error(),
			map[string]any{"workspaceLanguage": mismatch.Workspace, "bookLanguage": mismatch.Book})
	case errors.Is(err, library.ErrPositionTooLong):
		writeError(w, http.StatusRequestEntityTooLarge, "too_large", "position too long.")
	case errors.Is(err, library.ErrPositionEmpty):
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "position required.")
	case errors.Is(err, library.ErrLabelTooLong):
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "label is longer than 120 characters.")
	case errors.Is(err, library.ErrTooMany):
		writeError(w, http.StatusConflict, "bookmark_limit", "This book already has 200 bookmarks.")
	default:
		writeInternal(w, r, err)
	}
}

// bookID reads the {id} path value; a malformed id is a missing book.
func bookID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
		return 0, false
	}
	return id, true
}

// parseWorkspaceID reads a workspace id given as a request parameter: a
// positive integer.
func parseWorkspaceID(raw string) (int64, bool) {
	id, err := strconv.ParseInt(raw, 10, 64)
	return id, err == nil && id > 0
}

// epubLanguage maps a language tag to its primary subtag (zh of zh-CN,
// de of de_AT); "" for an empty or malformed tag.
func epubLanguage(tag string) string {
	code, ok := lang.ValidCode(tag)
	if !ok {
		return ""
	}
	primary, _, _ := strings.Cut(code, "-")
	return primary
}

// handleUploadBook serves POST /api/library/upload: the multipart
// "file" field carries an epub, which is parsed and stored in the
// library of the caller's workspace named by the "workspace" field
// (required; 404 when it is not the caller's). The book's language is
// the epub's dc:language, or the "language" form field only when the
// epub declares none; it must be the workspace's (422 otherwise). The
// parse takes the user's one import slot (429 import_busy while another
// import runs).
func (s *studyAPI) handleUploadBook(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	up, err := intake.Receive(w, r, intake.Epub, "")
	if err != nil {
		writeUploadError(w, r, err)
		return
	}
	if s.refuseOverQuota(w, r, u.ID, intake.Epub, up.Size) {
		return
	}
	workspaceID, ok := parseWorkspaceID(formField(up, r, "workspace"))
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "Form field \"workspace\" with a workspace id required.")
		return
	}
	store := s.library()
	// Unknown or foreign workspaces are refused before the epub is parsed.
	if _, err := store.WorkspaceLanguage(r.Context(), u.ID, workspaceID); err != nil {
		libraryError(w, r, err)
		return
	}
	data := up.Data
	// The parse takes the user's one import slot (shared with the text,
	// feed and source imports), so one user parses one book at a time.
	release, ok := s.imports.acquire(u.ID, 1)
	if !ok {
		writeError(w, http.StatusTooManyRequests, "import_busy", "Another import is already running.")
		return
	}
	defer release()

	meta, chapters, err := epub.Parse(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		if errors.Is(err, epub.ErrInvalid) {
			writeError(w, http.StatusUnprocessableEntity, "epub_unreadable", "Not a readable epub.")
			return
		}
		writeInternal(w, r, err)
		return
	}
	// The quota counts what is stored (#330 review uploads-3): the chapters
	// may be far larger than the compressed epub.
	stored, err := json.Marshal(chapters)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if int64(len(stored)) > up.Size && s.refuseOverQuota(w, r, u.ID, intake.Epub, int64(len(stored))) {
		return
	}
	// The epub's own dc:language decides; the form field only fills in
	// a missing one. An epub that declares an unsupported language is
	// refused whatever the form says.
	declared := strings.TrimSpace(meta.Language) != ""
	language := epubLanguage(meta.Language)
	if !declared {
		language = epubLanguage(formField(up, r, "language"))
	}
	if language == "" {
		msg := "language must be a language code"
		if declared {
			msg = "the epub's language must be a language code"
		}
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", msg+".")
		return
	}
	title := meta.Title
	if title == "" {
		title = chapters[0].Title
	}

	sum := sha256.Sum256(data)
	// Create checks the workspace's language against the book's.
	book, err := store.Create(r.Context(), library.Book{
		UserID:      u.ID,
		WorkspaceID: workspaceID,
		Language:    language,
		Title:       title,
		Author:      meta.Author,
		Source:      "upload",
		SourceID:    hex.EncodeToString(sum[:]),
	}, chapters)
	if err != nil {
		libraryError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, book)
}

// handleListBooks serves GET /api/library/books?workspace=<id>: the
// books of one of the caller's workspaces (404 when it is not the
// caller's), or of all the caller's workspaces without the parameter.
func (s *studyAPI) handleListBooks(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	store := s.library()
	var workspaceID int64
	if r.URL.Query().Has("workspace") {
		id, ok := parseWorkspaceID(r.URL.Query().Get("workspace"))
		if !ok {
			writeError(w, http.StatusBadRequest, "bad_request", "workspace must be a workspace id.")
			return
		}
		if _, err := store.WorkspaceLanguage(r.Context(), u.ID, id); err != nil {
			libraryError(w, r, err)
			return
		}
		workspaceID = id
	}
	books, err := store.List(r.Context(), u.ID, workspaceID)
	if err != nil {
		libraryError(w, r, err)
		return
	}
	if books == nil {
		books = []library.Book{}
	}
	writeJSON(w, http.StatusOK, books)
}

// handleGetBook serves GET /api/library/books/{id}: one of the caller's books (title, author,
// source and licence, chapter count, reading position); 404 for another user's or an unknown book.
func (s *studyAPI) handleGetBook(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id, ok := bookID(w, r)
	if !ok {
		return
	}
	book, err := s.library().Get(r.Context(), u.ID, id)
	if err != nil {
		libraryError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, book)
}

// handleGetChapter serves GET /api/library/books/{id}/chapters/{n}: chapter n (zero-based) of one
// of the caller's books; 404 for an unknown book or an n out of range.
func (s *studyAPI) handleGetChapter(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id, ok := bookID(w, r)
	if !ok {
		return
	}
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
		return
	}
	ch, err := s.library().Chapter(r.Context(), u.ID, id, n)
	if err != nil {
		libraryError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, ch)
}

// handleSetBookPosition serves PUT /api/library/books/{id}/position
// with the body {"position": string}.
func (s *studyAPI) handleSetBookPosition(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id, ok := bookID(w, r)
	if !ok {
		return
	}
	var in struct {
		Position string `json:"position"`
	}
	if !decodeBody(w, r, &in, 2*library.MaxPositionLen, true) {
		return
	}
	// The store refuses a position over the cap (413).
	if err := s.library().SetPosition(r.Context(), u.ID, id, in.Position); err != nil {
		libraryError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleDeleteBook serves DELETE /api/library/books/{id}: deletes one of the caller's books with
// its chapters, bookmarks and highlights; the copies group members got of a shared book go with it
// (#322). 204, 404 for another user's or an unknown book.
func (s *studyAPI) handleDeleteBook(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id, ok := bookID(w, r)
	if !ok {
		return
	}
	if err := s.library().Delete(r.Context(), u.ID, id); err != nil {
		libraryError(w, r, err)
		return
	}
	s.pruneCopies(r.Context(), id) // #322: the members' copies of a shared book go with it
	w.WriteHeader(http.StatusNoContent)
}
