package backup

import (
	"encoding/json"
	"testing"
)

// The accepted terms versions (#339) are in account.json, newest first, and left out when
// there are none.
func TestExportCarriesTheAcceptedTerms(t *testing.T) {
	w := newWorld(t)
	if _, err := w.DB.Exec(`INSERT INTO terms_acceptances (user_id, version, accepted_at) VALUES (?, 1, '2026-12-01T10:00:00Z'), (?, 2, '2026-12-10T10:00:00Z')`, w.AliceUID, w.AliceUID); err != nil {
		t.Fatal(err)
	}
	data, _ := exportBytes(t, w, w.AliceUID)
	files, _ := unzipAll(t, data)
	var acc struct {
		TermsAccepted []struct {
			Version    int    `json:"version"`
			AcceptedAt string `json:"acceptedAt"`
		} `json:"termsAccepted"`
	}
	if err := json.Unmarshal(files[NameAccount], &acc); err != nil {
		t.Fatal(err)
	}
	if len(acc.TermsAccepted) != 2 || acc.TermsAccepted[0].Version != 2 || acc.TermsAccepted[1].AcceptedAt != "2026-12-01T10:00:00Z" {
		t.Errorf("termsAccepted = %+v", acc.TermsAccepted)
	}

	data, _ = exportBytes(t, w, w.BobID)
	files, _ = unzipAll(t, data)
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(files[NameAccount], &raw); err != nil {
		t.Fatal(err)
	}
	if _, ok := raw["termsAccepted"]; ok {
		t.Error("bob's account.json names termsAccepted without any acceptance")
	}
}
