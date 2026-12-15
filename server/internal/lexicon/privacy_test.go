package lexicon_test

import (
	"context"
	"strings"
	"testing"

	"qinqin/internal/lexicon"
)

// quotesLearnerText reports whether err carries the marked text of a test.
func quotesLearnerText(err error) bool {
	return err != nil && (strings.Contains(err.Error(), "PRIVACY-MARKER") || strings.Contains(err.Error(), "隱私"))
}

// No lexicon error carries what a learner looked up or stored: the errors
// name a size instead (the natural voice's privacy rule, as in Pinyin).
func TestErrorsQuoteNoLearnerText(t *testing.T) {
	st := newStore(t)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := st.CompoundCandidates(cancelled, "zh", "隱私PRIVACY-MARKER", "", 0); err == nil || quotesLearnerText(err) {
		t.Errorf("CompoundCandidates error %v: want one that quotes no text", err)
	}
	e := &lexicon.Entry{Language: "zh", Kind: "word", Key: "隱私PRIVACY-MARKER"}
	if _, err := st.Put(cancelled, e, 1); err == nil || quotesLearnerText(err) {
		t.Errorf("Put error %v: want one that quotes no text", err)
	}
}
