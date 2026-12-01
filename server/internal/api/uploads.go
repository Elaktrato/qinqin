package api

import (
	"errors"
	"log"
	"net/http"

	"qinqin/internal/intake"
)

// writeUploadError answers a failed intake.Receive (#324,
// docs/contracts/uploads/README.md): a refused upload with the rule's own
// status, code and message, a client that went away as such, anything
// else (the disk) as 500 internal.
func writeUploadError(w http.ResponseWriter, r *http.Request, err error) {
	var refused *intake.Error
	switch {
	case errors.As(err, &refused):
		writeError(w, refused.Status, refused.Code, refused.Message)
	case errors.Is(err, intake.ErrClientGone):
		writeClientGone(w)
	default:
		log.Printf("upload %s: %v", r.URL.Path, err)
		writeInternal(w, r)
	}
}

// formField is a small form field of an upload, or the URL query
// parameter of that name (r.FormValue read both before #324).
func formField(up *intake.Upload, r *http.Request, name string) string {
	if v, ok := up.Fields[name]; ok {
		return v
	}
	return r.URL.Query().Get(name)
}
