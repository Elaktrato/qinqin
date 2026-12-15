// Package webdist embeds the built qinqin web frontend and serves it as a
// single-page application.
package webdist

import (
	"embed"
	"errors"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
)

// distFS is the whole build output directory. The committed .gitkeep keeps
// the pattern matched (and the package compiling) before a build exists.
//
//go:embed all:dist
var distFS embed.FS

// Dist is the embedded web build, rooted at the build output directory.
var Dist fs.FS = mustSub(distFS, "dist")

// placeholder is served when no web build was bundled (bare Go build). The
// API stays usable; only the browser UI is missing.
const placeholder = "web build not bundled"

func mustSub(fsys fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		panic("webdist: embed dist: " + err.Error())
	}
	return sub
}

const (
	cacheNoStore    = "no-store"
	cacheNoCache    = "no-cache"
	cacheDay        = "public, max-age=86400"
	cacheImmutable  = "public, max-age=31536000, immutable"
	immutablePrefix = "_app/immutable/"
)

// extraTypes covers extensions the platform mime table may lack (Alpine
// ships no /etc/mime.types, so fonts would otherwise be octet-stream).
var extraTypes = map[string]string{
	".woff2": "font/woff2",
	".woff":  "font/woff",
	".ttf":   "font/ttf",
	".otf":   "font/otf",
	".txt":   "text/plain; charset=utf-8",
	// The web app manifest; the platform table may not know the extension.
	".webmanifest": "application/manifest+json",
}

func contentType(name string) string {
	ext := strings.ToLower(path.Ext(name))
	if t, ok := extraTypes[ext]; ok {
		return t
	}
	return mime.TypeByExtension(ext)
}

// absent reports whether err means "no such file" rather than an I/O fault.
func absent(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrInvalid)
}

// Handler serves a built SvelteKit SPA from fsys: index.html for /, any
// existing file as-is, and index.html for unknown paths (client-side
// routing). Requests never escape fsys. When fsys has no index.html it
// answers 200 text/html with a placeholder instead of a 404, so the
// embedded API remains reachable from a bare build. An I/O error is a 500,
// never a silent SPA fallback. Every response carries nosniff; index.html
// is no-store, content-hashed _app/immutable files are cached for a year,
// the service worker, manifest and boot/ scripts are no-cache and icons are
// cached a day. Every file carries a strong ETag, so a revalidation is a
// 304; a file with a precompressed copy beside it (name.br, name.gz, written
// by the web build) is sent in the coding the browser accepts (files.go),
// and the copy itself is not served at its own path. ETags and copies are
// worked out once per file and kept, so fsys must not change while the
// handler serves it.
func Handler(fsys fs.FS) http.Handler {
	s := &server{fsys: fsys}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")

		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}
		found, err := s.serveFile(w, r, name)
		if err != nil {
			serveFailure(w, name, err)
			return
		}
		if found {
			return
		}
		// Unknown paths are SPA routes; unknown assets also get the index,
		// which is what adapter-static's fallback promises.
		s.serveIndex(w, r)
	})
}

func serveFailure(w http.ResponseWriter, name string, err error) {
	log.Printf("webdist: serve %s: %v", name, err)
	w.Header().Set("Cache-Control", cacheNoStore)
	http.Error(w, "internal server error", http.StatusInternalServerError)
}

// cacheControl is the Cache-Control policy of a served file, "" for none.
func cacheControl(name string) string {
	switch {
	case name == "index.html":
		return cacheNoStore
	case strings.HasPrefix(name, immutablePrefix):
		return cacheImmutable
	// The worker and the manifest are revalidated on every load so an update
	// is seen at once; icons change rarely and may be reused for a day. The
	// worker lives at the root, so its scope is "/" without extra headers.
	// The first-paint scripts (boot/, #326: the policy allows no inline
	// script) change with the app, so they are revalidated too.
	case name == "service-worker.js" || name == "manifest.webmanifest" || strings.HasPrefix(name, "boot/"):
		return cacheNoCache
	case name == "favicon.svg" || strings.HasPrefix(name, "icons/"):
		return cacheDay
	}
	return ""
}

// serveFile writes the named regular file, reporting whether it existed. A
// missing file or directory is (false, nil), and so is a precompressed copy
// (name.br, name.gz beside name): copies are only sent in place of their
// file; any other failure is an error.
// http.ServeContent handles HEAD, ranges, If-None-Match and content length
// over the open file (nothing is copied); the type is taken from the
// extension because sniffing would label scripts and styles as text/plain.
func (s *server) serveFile(w http.ResponseWriter, r *http.Request, name string) (bool, error) {
	info, err := fs.Stat(s.fsys, name)
	if err != nil {
		if absent(err) {
			return false, nil
		}
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, nil
	}
	if copied, err := s.isCopy(name); copied || err != nil {
		return false, err
	}
	f, err := s.file(name, info.Size())
	if err != nil {
		if absent(err) {
			return false, nil
		}
		return false, err
	}
	ctype := contentType(name)
	rep := f.identity
	if v := f.negotiate(r, ctype); v != nil {
		rep = *v
	}
	// Open before writing any header, so the index or the error page that
	// answers a failed open carries only its own headers.
	body, err := s.open(rep.name)
	if err != nil {
		if absent(err) {
			return false, nil
		}
		return false, err
	}
	defer body.Close()
	h := w.Header()
	if ctype != "" {
		h.Set("Content-Type", ctype)
	}
	if cc := cacheControl(name); cc != "" {
		h.Set("Cache-Control", cc)
	}
	if len(f.variants) > 0 {
		h.Add("Vary", "Accept-Encoding")
	}
	h.Set("ETag", rep.etag)
	if rep.coding != "" {
		h.Set("Content-Encoding", rep.coding)
		// ServeContent leaves the length out when a coding is set; the
		// stored copy's size is the length on the wire.
		h.Set("Content-Length", strconv.FormatInt(rep.size, 10))
	}
	http.ServeContent(w, r, name, info.ModTime(), body)
	return true, nil
}

// serveIndex serves the SPA entry point, or the placeholder when the build
// does not contain one.
func (s *server) serveIndex(w http.ResponseWriter, r *http.Request) {
	found, err := s.serveFile(w, r, "index.html")
	if err != nil {
		serveFailure(w, "index.html", err)
		return
	}
	if found {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", cacheNoStore)
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, placeholder)
}
