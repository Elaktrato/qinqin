// Package api is a small route table for the apitypes tests: one route per
// thing the walk reads.
package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type route struct {
	pattern string
	handler http.HandlerFunc
}

type server struct{}

func writeJSON(w http.ResponseWriter, status int, v any) {
	b, _ := json.Marshal(v)
	w.WriteHeader(status)
	_, _ = w.Write(b)
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]any{"error": code, "status": status})
}

func decodeBody(w http.ResponseWriter, r *http.Request, v any, limit int64, strict bool) bool {
	return json.NewDecoder(http.MaxBytesReader(w, r.Body, limit)).Decode(v) == nil
}

func writeRawJSON(w http.ResponseWriter, body []byte) { _, _ = w.Write(body) }

func (s *server) routes() []route {
	return []route{
		{"GET /struct", s.handleStruct},
		{"GET /literal", s.handleLiteral},
		{"GET /built", s.handleBuilt},
		{"GET /spread", s.handleSpread},
		{"GET /helper", s.handleHelper},
		{"DELETE /thing", s.handleDelete},
		{"GET /raw", s.handleRaw},
		{"GET /file", s.handleFile},
		{"GET /iface", s.handleIface},
		{"GET /call", s.handleCall},
		{"PUT /wrapped", s.wrap("x")},
		{"POST /body", s.handleBody},
		{"GET /status", s.handleStatus},
		{"POST /signin", s.handleSignIn},
		{"DELETE /wrapped", s.only(s.handleDelete)},
		{"GET /either", s.handleEither},
		{"GET /mixed", s.handleMixed},
		{"GET /pair", s.handlePair},
		{"GET /commaok", s.handleCommaOK},
	}
}

// Thing has every member rule.
type Thing struct {
	Embedded
	*Extra
	ID       int64            `json:"id"`
	Name     string           `json:"name,omitempty"`
	Parent   *Thing           `json:"parent"`
	Note     *string          `json:"note,omitzero"`
	Data     []byte           `json:"data"`
	At       time.Time        `json:"at"`
	Raw      json.RawMessage  `json:"raw"`
	Tags     map[string][]int `json:"tags"`
	Count    int              `json:"count,string"`
	Hidden   string           `json:"-"`
	internal string
	Untagged bool
	Opt      []*int `json:"opt"`
	Big      *int64 `json:"big,string"`
	Span     [2]int `json:"span"`
}

// Embedded's members sit in Thing's object.
type Embedded struct {
	Kind string `json:"kind"`
	ID   string `json:"id"` // Thing's own id wins
}

// Extra is embedded by pointer: its members may be missing.
type Extra struct {
	More int `json:"more"`
}

// handleStruct serves GET /struct?limit=&kind=: a whole Thing, with every member rule.
func (s *server) handleStruct(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, Thing{})
}

func (s *server) handleLiteral(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("x") != "" {
		writeError(w, http.StatusBadRequest, "bad")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"a": 1, "b": map[string]any{"c": "d"}, "things": []Thing{}})
}

func (s *server) handleBuilt(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{"a": true}
	if r.URL.Query().Get("x") != "" {
		out["b"] = "x"
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) handleSpread(w http.ResponseWriter, r *http.Request) {
	s.writeWith(w, map[string]any{"extra": 1})
}

func (s *server) writeWith(w http.ResponseWriter, extra map[string]any) {
	out := map[string]any{"base": "x"}
	for k, v := range extra {
		out[k] = v
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) handleHelper(w http.ResponseWriter, r *http.Request) {
	s.answer(w, http.StatusCreated, Extra{})
}

func (s *server) answer(w http.ResponseWriter, status int, v any) {
	writeJSON(w, status, v)
}

// handleDelete serves DELETE /thing and DELETE /wrapped: removes the thing, 204.
func (s *server) handleDelete(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) handleRaw(w http.ResponseWriter, r *http.Request) {
	body, err := json.Marshal(Extra{})
	if err != nil {
		return
	}
	writeRawJSON(w, body)
}

func (s *server) handleFile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	_, _ = io.WriteString(w, "hello")
	fmt.Fprintln(w)
}

func (s *server) handleIface(w http.ResponseWriter, r *http.Request) {
	var next any
	if r.URL.Query().Get("x") != "" {
		next = 5
	}
	writeJSON(w, http.StatusOK, map[string]any{"next": next})
}

func (s *server) handleCall(w http.ResponseWriter, r *http.Request) {
	m, err := s.build(r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal")
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (s *server) build(r *http.Request) (map[string]any, error) {
	if r == nil {
		return nil, fmt.Errorf("no request")
	}
	return map[string]any{"built": 1}, nil
}

// wrap makes the handler of PUT /wrapped: the kind it was made for.
func (s *server) wrap(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"kind": kind})
	}
}

type bodyIn struct {
	Name string `json:"name"`
}

// handleBody serves POST /body.
func (s *server) handleBody(w http.ResponseWriter, r *http.Request) {
	var in bodyIn
	if !decodeBody(w, r, &in, 1<<10, true) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) handleStatus(w http.ResponseWriter, r *http.Request) {
	status := http.StatusOK
	if r.Method == "PUT" {
		status = http.StatusCreated
	}
	writeJSON(w, status, Extra{})
}

func (s *server) handleSignIn(w http.ResponseWriter, r *http.Request) {
	body := map[string]any{"status": "ok"}
	s.addSession(r, body, "t")
	writeJSON(w, http.StatusOK, body)
}

// addSession sets keys on the caller's map, one from a call's second result.
func (s *server) addSession(r *http.Request, body map[string]any, token string) {
	if r.Header.Get("Cookie") == "" {
		body["token"] = token
		return
	}
	_, body["session"] = split(token)
}

func split(t string) (string, int) { return t, len(t) }

// only wraps a handler; the wrapper calls it through a variable.
// only wraps a handler (its own doc comment is not the route's).
func (s *server) only(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		next(w, r)
	}
}

func (s *server) handleEither(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{"ok": true}
	if r.URL.Query().Get("x") != "" {
		out = map[string]any{"ok": false, "reason": "x"}
	}
	writeJSON(w, http.StatusOK, out)
}

// The walk sees only some of these assignments: the Go type stands.
func (s *server) handleMixed(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{"ok": true}
	if r.URL.Query().Get("x") != "" {
		out, _ = s.build(r)
	}
	writeJSON(w, http.StatusOK, out)
}

func pair() (any, error) { return Extra{}, nil }

func (s *server) handlePair(w http.ResponseWriter, r *http.Request) {
	var v any = "str"
	if r.URL.Query().Get("x") != "" {
		v, _ = pair()
	}
	writeJSON(w, http.StatusOK, map[string]any{"v": v})
}

var cache = map[string]any{}

func (s *server) handleCommaOK(w http.ResponseWriter, r *http.Request) {
	var v any
	v, _ = cache["k"]
	writeJSON(w, http.StatusOK, map[string]any{"v": v})
}
