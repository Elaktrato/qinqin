package api

import (
	"testing"

	"qinqin/internal/intake"
)

// writeUploadError's codes in dynamicCodeWriters are every code an intake
// rule can answer.
func TestIntakeCodesAreListed(t *testing.T) {
	listed := map[string]bool{}
	for _, c := range dynamicCodeWriters["writeUploadError"] {
		listed[c] = true
	}
	codes := []string{intake.Timeout.Code, intake.Malformed.Code}
	for _, r := range intake.Rules() {
		codes = append(codes, r.TooLarge.Code, r.BadType.Code)
	}
	for _, c := range codes {
		if !listed[c] {
			t.Errorf("%s is not in dynamicCodeWriters[writeUploadError]", c)
		}
	}
}
