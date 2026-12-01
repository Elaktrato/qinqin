package api_test

import (
	"net/http"
	"strconv"
	"testing"

	"qinqin/internal/avatar"
	"qinqin/internal/backup"
	"qinqin/internal/intake"
	"qinqin/internal/library/textimport"
	"qinqin/internal/pack"
	"qinqin/internal/yomitan"
)

// fileCSP is the policy of every stored-file response (#324): a file is
// never a page.
const fileCSP = "default-src 'none'; sandbox"

// The domain packages' own caps are the upload contract's
// (docs/contracts/uploads/intake.json): a cap changed in one place only
// fails here.
func TestUploadLimitsAreTheContracts(t *testing.T) {
	checks := []struct {
		what      string
		got, want int64
	}{
		{"avatar.MaxBytes", avatar.MaxBytes, intake.Avatar.MaxBytes},
		{"textimport.MaxBytes", textimport.MaxBytes, intake.TextImport.MaxBytes},
		{"textimport.MaxBytes (epub upload)", textimport.MaxBytes, intake.Epub.MaxBytes},
		{"backup.MaxUpload", backup.MaxUpload, intake.Backup.MaxBytes},
		{"backup.MaxEntries", backup.MaxEntries, int64(intake.BackupZip.MaxEntries)},
		{"backup.MaxTotal", backup.MaxTotal, intake.BackupZip.MaxTotal},
		{"backup.MaxJSONFile", backup.MaxJSONFile, intake.BackupZip.MaxEntry},
		{"pack.DefaultZipLimits.MaxFiles", int64(pack.DefaultZipLimits.MaxFiles), int64(intake.PackZip.MaxEntries)},
		{"pack.DefaultZipLimits.MaxBytes", pack.DefaultZipLimits.MaxBytes, intake.PackZip.MaxTotal},
		{"yomitan.MaxMembers", int64(yomitan.MaxMembers), int64(intake.YomitanZip.MaxEntries)},
		{"yomitan.MaxBankBytes", yomitan.MaxBankBytes, intake.YomitanZip.MaxEntry},
		{"yomitan.MaxTotalBytes", yomitan.MaxTotalBytes, intake.YomitanZip.MaxTotal},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %d, the contract says %d", c.what, c.got, c.want)
		}
	}
}

// #324: the client's file name is display metadata only; a bidi override
// in it never reaches the book's title.
func TestImportTitleDropsControlCharactersOfTheFileName(t *testing.T) {
	ts, _ := newServer(t)
	alice := registerUser(t, ts.URL, "alice", "")
	zh := newWorkspace(t, ts.URL, alice, "zh", "")
	srt := []byte("1\n00:00:01,000 --> 00:00:02,000\n你好\n")
	resp := importText(t, ts.URL, alice, map[string]string{"workspace": strconv.FormatInt(zh, 10), "kind": "file", "preview": "1"},
		"C:\\subs\\gpj.\u202Eevil\u2066.srt", srt)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("preview = %d", resp.StatusCode)
	}
	var p previewBody
	decodeJSON(t, resp, &p)
	if p.Title != "gpj.evil" {
		t.Fatalf("title %q, want the name without its control characters", p.Title)
	}
}
