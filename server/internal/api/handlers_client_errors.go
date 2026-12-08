package api

import (
	"net/http"
	"strconv"

	"qinqin/internal/clienterror"
)

// handleClientError takes the web app's report of an uncaught error in the browser (#490,
// docs/contracts/client-errors/): a page that showed "Something went wrong" leaves one line in the server
// log. A full session (accUser); a body of at most 2 KiB (413 too_large), decoded strictly; a report whose
// fields are not in their form is 400 bad_request; at most clienterror.PerHour logged reports an account and hour
// (429 rate_limited). The line holds the route id, the error's name, its message scrubbed again, the client and
// its version: no address, no account, nothing of the body beyond these fields. 204.
func (s *server) handleClientError(w http.ResponseWriter, r *http.Request) {
	var rep clienterror.Report
	if !decodeBody(w, r, &rep, clienterror.MaxBytes, true) {
		return
	}
	if !rep.Valid() {
		writeError(w, http.StatusBadRequest, "bad_request", "Not an error report.")
		return
	}
	// Only a report that would be logged counts: a refused body writes nothing.
	if ok, wait := s.clientErrors.take(userOf(r).ID, s.now(), clienterror.PerHour); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(secondsCeil(wait)))
		writeError(w, http.StatusTooManyRequests, "rate_limited", "Too many error reports this hour. Try again later.")
		return
	}
	s.clientErrorLog("%s", rep.Line())
	w.WriteHeader(http.StatusNoContent)
}
