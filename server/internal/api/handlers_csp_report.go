package api

import (
	"errors"
	"net/http"

	"qinqin/internal/secheaders"
)

// handleCSPReport takes the browsers' content security policy violation
// reports (#326, docs/contracts/headers/): public (reports carry no
// credentials), never CORS, 204 whatever the report says. Each becomes at
// most one sanitised log line (secheaders.Reports: directive, refused
// origin or keyword, first path segment; 30 lines a minute). A body over
// 16 KiB is 413 too_large.
func (s *server) handleCSPReport(w http.ResponseWriter, r *http.Request) {
	body, err := readBodyErr(w, r, secheaders.ReportMaxBytes)
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeTooLarge(w)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	s.cspReports.Record(body)
	w.WriteHeader(http.StatusNoContent)
}
