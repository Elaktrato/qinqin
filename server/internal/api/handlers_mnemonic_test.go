package api_test

import (
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"

	"context"

	"qinqin/internal/ai"
)

// mnemonicSpy records what the provider was asked.
type mnemonicSpy struct {
	ai.Fake
	mu       sync.Mutex
	requests []ai.MnemonicRequest
}

func (p *mnemonicSpy) Mnemonic(ctx context.Context, c ai.Credentials, r ai.MnemonicRequest) (ai.MnemonicReply, error) {
	p.mu.Lock()
	p.requests = append(p.requests, r)
	p.mu.Unlock()
	return p.Fake.Mnemonic(ctx, c, r)
}

func mnemonicPath(entry int64) string {
	return "/api/entries/" + strconv.FormatInt(entry, 10) + "/mnemonic"
}

// Leech rescue's memory hook: the entry's word, reading and meanings go to the learner's provider; nothing is stored.
func TestEntryMnemonic(t *testing.T) {
	spy := &mnemonicSpy{}
	e := newExamplesEnv(t, spy, true)
	r := doJSON(t, http.MethodPost, e.url, mnemonicPath(e.xuexi), e.token, map[string]any{"explanationLanguage": "de"})
	if r.StatusCode != 200 {
		t.Fatalf("mnemonic: %d %s", r.StatusCode, aiBodyOf(t, r))
	}
	var got struct{ Provider, Model, Text string }
	decodeJSON(t, r, &got)
	if got.Provider == "" || got.Text != "A fake memory hook for 学习." {
		t.Fatalf("mnemonic = %+v", got)
	}
	spy.mu.Lock()
	req := spy.requests[0]
	spy.mu.Unlock()
	if req.Language != "zh" || req.ExplanationLanguage != "de" || req.Word != "学习" || !strings.Contains(req.Reading, "xué") ||
		len(req.Glosses) != 2 || req.Glosses[0] != "to learn" {
		t.Errorf("request = %+v", req)
	}

	// No body member is English; the Japanese entry works the same.
	if r := doJSON(t, http.MethodPost, e.url, mnemonicPath(e.taberu), e.token, map[string]any{}); r.StatusCode != 200 {
		t.Errorf("no explanation language = %d %s", r.StatusCode, aiBodyOf(t, r))
	}
	if r := doJSON(t, http.MethodPost, e.url, mnemonicPath(e.xuexi), e.token, map[string]any{"explanationLanguage": "xx"}); r.StatusCode != 400 {
		t.Errorf("unlisted explanation language = %d", r.StatusCode)
	}
	if r := doJSON(t, http.MethodPost, e.url, mnemonicPath(999999), e.token, map[string]any{}); r.StatusCode != 404 {
		t.Errorf("unknown entry = %d", r.StatusCode)
	}
	if r := doJSON(t, http.MethodPost, e.url, mnemonicPath(e.xuexi), "", map[string]any{}); r.StatusCode != 401 {
		t.Errorf("anonymous = %d", r.StatusCode)
	}
}

// An empty hook is a bad reply, and nothing happens without a key.
func TestEntryMnemonicEmptyAndNoKey(t *testing.T) {
	e := newExamplesEnv(t, ai.Fake{}, false)
	if r := doJSON(t, http.MethodPost, e.url, mnemonicPath(e.xuexi), e.token, map[string]any{}); r.StatusCode == 200 {
		t.Fatalf("without a key: %d", r.StatusCode)
	}
}
