package journalshare_test

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"qinqin/internal/journalshare"
)

// TestLimitsMatchTheContract: docs/contracts/journal-sharing/api.json's
// limits, statuses and notice kinds are the store's.
func TestLimitsMatchTheContract(t *testing.T) {
	b, err := os.ReadFile("../../../docs/contracts/journal-sharing/api.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Limits struct {
			MaxPeople    int `json:"maxPeople"`
			MaxGroups    int `json:"maxGroups"`
			CommentRunes int `json:"commentRunes"`
			FieldRunes   int `json:"fieldRunes"`
			MaxComments  int `json:"maxComments"`
			ContextRunes int `json:"contextRunes"`
		} `json:"limits"`
		Statuses []string `json:"statuses"`
		Notices  []string `json:"noticeKinds"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	l := f.Limits
	if l.MaxPeople != journalshare.MaxPeople || l.MaxGroups != journalshare.MaxGroups || l.CommentRunes != journalshare.MaxCommentRunes ||
		l.FieldRunes != journalshare.MaxFieldRunes || l.MaxComments != journalshare.MaxComments || l.ContextRunes != journalshare.ContextRunes {
		t.Errorf("limits %+v differ from the store's", l)
	}
	if !slices.Equal(f.Statuses, []string{journalshare.StatusOpen, journalshare.StatusAccepted, journalshare.StatusDismissed}) {
		t.Errorf("statuses %v", f.Statuses)
	}
	want := []string{journalshare.NoticeShared, journalshare.NoticeComment, journalshare.NoticeCorrection, journalshare.NoticeReply, journalshare.NoticeAccepted, journalshare.NoticeDismissed}
	if !slices.Equal(f.Notices, want) {
		t.Errorf("notices %v", f.Notices)
	}
}
