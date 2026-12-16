package api_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/ai"
	"qinqin/internal/journal"
)

// Admin-provided AI (#342, docs/contracts/ai-server/).

const serverKey = "sk-fake-server-key-0001"

type serverAIEnv struct {
	journalEnv
	bob     string
	bobID   int64
	bobWS   int64
	classID string
}

// newServerAIEnv: root (server admin) and bob, who has a workspace with one
// entry b1, is a member of the group Class and has no key of his own.
func newServerAIEnv(t *testing.T) serverAIEnv {
	t.Helper()
	return newServerAIEnvWith(t, ai.Fake{})
}

func newServerAIEnvWith(t *testing.T, p ai.Provider) serverAIEnv {
	t.Helper()
	e := serverAIEnv{journalEnv: newJournalEnv(t, p, false)}
	e.bob = registerUser(t, e.url, "bob", e.token)
	e.bobWS = createWorkspace(t, e.url, e.bob, "zh", "")
	e.db.QueryRow(`SELECT id FROM users WHERE username = 'bob'`).Scan(&e.bobID)
	body, _ := json.Marshal(map[string]any{"date": "2026-11-15", "title": "T", "text": "你好。", "source": "typed"})
	if r := doRaw(t, http.MethodPut, e.url, "/api/journal/entries/b1?workspace="+strconv.FormatInt(e.bobWS, 10), e.bob, string(body)); r.StatusCode != 200 {
		t.Fatalf("bob entry: %d", r.StatusCode)
	}
	var g struct {
		Group struct {
			ID int64 `json:"id"`
		} `json:"group"`
	}
	decodeJSON(t, doJSON(t, "POST", e.url, "/api/admin/groups", e.token, map[string]any{"name": "Class"}), &g)
	e.classID = strconv.FormatInt(g.Group.ID, 10)
	e.want(t, "PUT", "/api/admin/groups/"+e.classID+"/members/"+strconv.FormatInt(e.bobID, 10), e.token, map[string]any{"role": "member"}, 201)
	return e
}

func (e serverAIEnv) want(t *testing.T, method, path, token string, body any, status int) string {
	t.Helper()
	r := doJSON(t, method, e.url, path, token, body)
	b := readAll(t, r)
	if r.StatusCode != status {
		t.Fatalf("%s %s = %d %s, want %d", method, path, r.StatusCode, b, status)
	}
	return b
}

func (e serverAIEnv) storeServerKey(t *testing.T, provider string) {
	t.Helper()
	e.want(t, "PUT", "/api/admin/ai/server", e.token, map[string]any{"provider": provider, "key": serverKey, "currentPassword": "Secret-pass-1-root"}, 200)
}

func (e serverAIEnv) allow(t *testing.T, key, value string) {
	t.Helper()
	e.want(t, "PUT", "/api/admin/groups/"+e.classID+"/permissions", e.token, map[string]any{"values": map[string]string{key: value}}, 200)
}

func (e serverAIEnv) bobStatus(t *testing.T) ai.Status {
	t.Helper()
	var st ai.Status
	decodeJSON(t, doJSON(t, "GET", e.url, "/api/ai/status", e.bob, nil), &st)
	return st
}

func (e serverAIEnv) bobReview(t *testing.T) (*http.Response, string) {
	t.Helper()
	r := doJSON(t, "POST", e.url, "/api/journal/review", e.bob, map[string]any{"workspaceId": e.bobWS, "entryId": "b1"})
	return r, readAll(t, r)
}

func (e serverAIEnv) spent(t *testing.T) (calls, tokens int64) {
	t.Helper()
	e.db.QueryRow(`SELECT COALESCE(SUM(calls), 0), COALESCE(SUM(input_tokens + output_tokens), 0) FROM ai_server_usage WHERE user_id = ?`, e.bobID).Scan(&calls, &tokens)
	return
}

func TestServerKeyAdminRoutes(t *testing.T) {
	e := newServerAIEnv(t)
	got := e.want(t, "GET", "/api/admin/ai/server", e.token, nil, 200)
	if !strings.Contains(got, `"key":null`) || !strings.Contains(got, `"reason":"no_key"`) {
		t.Errorf("before a key: %s", got)
	}
	e.want(t, "GET", "/api/admin/ai/server", e.bob, nil, 403)
	e.want(t, "PUT", "/api/admin/ai/server", e.bob, map[string]any{"provider": "openai", "key": serverKey}, 403)
	// Without the administrator's password nothing is stored.
	e.want(t, "PUT", "/api/admin/ai/server", e.token, map[string]any{"provider": "openai", "key": serverKey}, 422)
	e.want(t, "PUT", "/api/admin/ai/server", e.token, map[string]any{"provider": "nope", "key": serverKey, "currentPassword": "Secret-pass-1-root"}, 404)
	e.storeServerKey(t, "openai")
	got = e.want(t, "GET", "/api/admin/ai/server", e.token, nil, 200)
	if strings.Contains(got, serverKey) || !strings.Contains(got, `"hint":"…0001"`) || !strings.Contains(got, `"usable":true`) || !strings.Contains(got, `"providerName":"OpenAI"`) {
		t.Errorf("after the key: %s", got)
	}
	var validate int
	e.db.QueryRow(`SELECT COUNT(*) FROM ai_calls WHERE kind = 'validate' AND user_id = 1`).Scan(&validate)
	if validate != 1 {
		t.Errorf("%d validation calls on the administrator's hour, want 1", validate)
	}
	// A key the provider rejects is not stored.
	r := doJSON(t, "PUT", e.url, "/api/admin/ai/server", e.token, map[string]any{"provider": "gemini", "key": "sk-fake-bad-server-key-1", "currentPassword": "Secret-pass-1-root"})
	if er := errOf(t, r); r.StatusCode != 422 || er.Error != "key_rejected" {
		t.Errorf("rejected key: %d %+v", r.StatusCode, er)
	}
	// The model alone, for the provider stored; another provider needs its key.
	got = e.want(t, "PUT", "/api/admin/ai/server", e.token, map[string]any{"provider": "openai", "model": "gpt-x-mini", "currentPassword": "Secret-pass-1-root"}, 200)
	if !strings.Contains(got, `"model":"gpt-x-mini"`) || !strings.Contains(got, `"provider":"openai"`) {
		t.Errorf("model change: %s", got)
	}
	r = doJSON(t, "PUT", e.url, "/api/admin/ai/server", e.token, map[string]any{"provider": "anthropic", "currentPassword": "Secret-pass-1-root"})
	if er := errOf(t, r); r.StatusCode != 422 || er.Error != "invalid_key" {
		t.Errorf("another provider without a key: %d %+v", r.StatusCode, er)
	}
	var audits int
	e.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'settings_changed' AND detail LIKE '%aiServerKey%'`).Scan(&audits)
	if audits != 2 {
		t.Errorf("%d audit rows, want 2", audits)
	}
	e.want(t, "DELETE", "/api/admin/ai/server", e.token, map[string]any{}, 422)
	e.want(t, "DELETE", "/api/admin/ai/server", e.token, map[string]any{"currentPassword": "Secret-pass-1-root"}, 204)
	if got := e.want(t, "GET", "/api/admin/ai/server", e.token, nil, 200); !strings.Contains(got, `"reason":"no_key"`) {
		t.Errorf("after the removal: %s", got)
	}
}

func TestServerKeyServesMembersWithinTheirBudget(t *testing.T) {
	e := newServerAIEnv(t)
	e.storeServerKey(t, "openai")
	// aiServerKey is off by default: bob has no AI, as before #342.
	if st := e.bobStatus(t); st.Source != "" || st.Reason != "no_key" || st.Server != nil {
		t.Fatalf("not allowed yet: %+v", st)
	}
	if r, b := e.bobReview(t); r.StatusCode != 409 || !strings.Contains(b, "no_key") {
		t.Fatalf("review before the permission: %d %s", r.StatusCode, b)
	}
	e.allow(t, "aiServerKey", "allow")
	st := e.bobStatus(t)
	if !st.Available || st.Source != ai.SourceServer || st.Server == nil || st.Server.Provider != "openai" || st.Active == nil ||
		st.Active.Provider != "openai" || st.Budget == nil || st.Budget.Calls.Limit != 0 || st.Key != nil {
		t.Fatalf("allowed: %+v", st)
	}
	r, b := e.bobReview(t)
	var rev journal.Review
	if err := json.Unmarshal([]byte(b), &rev); r.StatusCode != 200 || err != nil || rev.Provider != "openai" {
		t.Fatalf("review with the server's key: %d %s", r.StatusCode, b)
	}
	if calls, _ := e.spent(t); calls != 1 {
		t.Errorf("spent %d calls, want 1", calls)
	}
	// A group budget of one call: used up.
	e.want(t, "PUT", "/api/admin/ai/budgets/groups/"+e.classID, e.token, map[string]any{"limits": map[string]any{"calls": 1}}, 200)
	st = e.bobStatus(t)
	if st.Available || st.Reason != "budget_exhausted" || st.Budget.Exhausted != "person" || st.Budget.Calls != (ai.BudgetMeter{Used: 1, Limit: 1}) {
		t.Errorf("used up: %+v %+v", st, st.Budget)
	}
	r, b = e.bobReview(t)
	var refused struct {
		Error, Scope, Key, ResetsAt string
		Used, Limit                 int64
	}
	_ = json.Unmarshal([]byte(b), &refused)
	if r.StatusCode != 429 || refused.Error != "budget_exhausted" || refused.Scope != "person" || refused.Key != "calls" ||
		refused.Used != 1 || refused.Limit != 1 || refused.ResetsAt == "" || r.Header.Get("Retry-After") == "" {
		t.Errorf("refused: %d %s", r.StatusCode, b)
	}
	if calls, _ := e.spent(t); calls != 1 {
		t.Errorf("a refused request was counted: %d", calls)
	}
	// bob's override lifts it; the server total then stops everyone.
	e.want(t, "PUT", "/api/admin/ai/budgets/users/"+strconv.FormatInt(e.bobID, 10), e.token, map[string]any{"limits": map[string]any{"calls": 0}}, 200)
	if r, b := e.bobReview(t); r.StatusCode != 200 {
		t.Fatalf("review with no limit: %d %s", r.StatusCode, b)
	}
	e.want(t, "PUT", "/api/admin/ai/budgets/total", e.token, map[string]any{"limits": map[string]any{"calls": 2}}, 200)
	r, b = e.bobReview(t)
	if r.StatusCode != 429 || !strings.Contains(b, `"scope":"total"`) || strings.Contains(b, `"used"`) || strings.Contains(b, `"limit"`) {
		t.Errorf("total used up (without the total's numbers): %d %s", r.StatusCode, b)
	}
	if st := e.bobStatus(t); st.Budget == nil || st.Budget.Exhausted != "total" {
		t.Errorf("status with the total used up: %+v", st.Budget)
	}
	// A key of his own: his requests leave the server's key and its budget.
	if r := putKey2(t, e.url, e.bob, "gemini", map[string]string{"key": "sk-fake-bob-gemini-0001x"}); r.StatusCode != 200 {
		t.Fatalf("bob key: %d", r.StatusCode)
	}
	if st := e.bobStatus(t); st.Source != ai.SourceOwn || st.Budget == nil || st.Server == nil || st.Server.Provider != "openai" {
		t.Errorf("own key: %+v", st)
	}
	r, b = e.bobReview(t)
	if err := json.Unmarshal([]byte(b), &rev); r.StatusCode != 200 || err != nil || rev.Provider != "gemini" {
		t.Errorf("review with his own key: %d %s", r.StatusCode, b)
	}
	if calls, _ := e.spent(t); calls != 2 {
		t.Errorf("his own key was counted: %d", calls)
	}
	// aiOwnKey denied: the server's key stands in again.
	e.allow(t, "aiOwnKey", "deny")
	e.want(t, "PUT", "/api/admin/ai/budgets/total", e.token, map[string]any{"limits": map[string]any{}}, 200)
	r, b = e.bobReview(t)
	if err := json.Unmarshal([]byte(b), &rev); r.StatusCode != 200 || err != nil || rev.Provider != "openai" {
		t.Errorf("review with aiOwnKey denied: %d %s", r.StatusCode, b)
	}
	// Without the server's key, the old answer: permission_denied for aiOwnKey.
	e.want(t, "DELETE", "/api/admin/ai/server", e.token, map[string]any{"currentPassword": "Secret-pass-1-root"}, 204)
	r, b = e.bobReview(t)
	if r.StatusCode != 403 || !strings.Contains(b, `"permission":"aiOwnKey"`) {
		t.Errorf("no server key, aiOwnKey denied: %d %s", r.StatusCode, b)
	}
	if st := e.bobStatus(t); st.Available || st.Reason != "permission_denied" || st.Source != "" {
		t.Errorf("status: %+v", st)
	}
}

func TestAIBudgetAdminRoutes(t *testing.T) {
	e := newServerAIEnv(t)
	e.want(t, "GET", "/api/admin/ai/budgets", e.bob, nil, 403)
	e.want(t, "PUT", "/api/admin/ai/budgets/server", e.bob, map[string]any{"limits": map[string]any{"calls": 1}}, 403)
	e.want(t, "PUT", "/api/admin/ai/budgets/server", e.token, map[string]any{"limits": map[string]any{"calls": -1}}, 400)
	e.want(t, "PUT", "/api/admin/ai/budgets/groups/9999", e.token, map[string]any{"limits": map[string]any{"calls": 1}}, 404)
	e.want(t, "PUT", "/api/admin/ai/budgets/users/9999", e.token, map[string]any{"limits": map[string]any{"calls": 1}}, 404)
	e.want(t, "PUT", "/api/admin/ai/budgets/users/x", e.token, map[string]any{"limits": map[string]any{"calls": 1}}, 404)
	got := e.want(t, "PUT", "/api/admin/ai/budgets/groups/"+e.classID, e.token, map[string]any{"limits": map[string]any{"calls": 300, "tokens": nil}}, 200)
	if strings.TrimSpace(got) != `{"limits":{"calls":300,"tokens":null}}` {
		t.Errorf("answer %q", got)
	}
	var detail string
	e.db.QueryRow(`SELECT detail FROM auth_audit WHERE action = 'ai_budget_changed'`).Scan(&detail)
	if detail != `{"calls":300,"groupId":`+e.classID+`,"scope":"group"}` {
		t.Errorf("audit detail %s", detail)
	}
	e.want(t, "PUT", "/api/admin/ai/budgets/server", e.token, map[string]any{"limits": map[string]any{"tokens": 5000}}, 200)
	got = e.want(t, "GET", "/api/admin/ai/budgets", e.token, nil, 200)
	for _, want := range []string{`"server":{"calls":null,"tokens":5000}`, `"total":{"calls":null,"tokens":null}`, `"name":"Class"`, `"users":[]`, `"nearShare":0.9`} {
		if !strings.Contains(got, want) {
			t.Errorf("budgets lack %s: %s", want, got)
		}
	}
	// Deleting the group takes its budget with it.
	e.want(t, "DELETE", "/api/admin/groups/"+e.classID, e.token, map[string]any{"confirm": "Class", "currentPassword": "Secret-pass-1-root"}, 204)
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM ai_budgets WHERE scope = 'group'`).Scan(&n)
	if n != 0 {
		t.Errorf("%d group budgets after the group went", n)
	}
}

// A budget counts every provider call of a request (a repair too) and the
// tokens of each, input and output together.
func TestServerKeyBudgetCountsCallsAndTokens(t *testing.T) {
	e := newServerAIEnvWith(t, repairing{})
	e.storeServerKey(t, "openai")
	e.allow(t, "aiServerKey", "allow")
	if r, b := e.bobReview(t); r.StatusCode != 200 {
		t.Fatalf("review: %d %s", r.StatusCode, b)
	}
	var calls, in, out int64
	e.db.QueryRow(`SELECT calls, input_tokens, output_tokens FROM ai_server_usage WHERE user_id = ?`, e.bobID).Scan(&calls, &in, &out)
	if calls != 2 || in != 7 || out != 3 {
		t.Errorf("spent %d calls, %d in, %d out; want 2, 7, 3 (review and its repair)", calls, in, out)
	}
	e.want(t, "PUT", "/api/admin/ai/budgets/server", e.token, map[string]any{"limits": map[string]any{"tokens": 10}}, 200)
	st := e.bobStatus(t)
	if st.Budget == nil || st.Budget.Tokens != (ai.BudgetMeter{Used: 10, Limit: 10}) || st.Reason != "budget_exhausted" {
		t.Errorf("token budget: %+v", st.Budget)
	}
	got := e.want(t, "GET", "/api/admin/ai/budgets", e.token, nil, 200)
	if !strings.Contains(got, `"people":[{"id":`+strconv.FormatInt(e.bobID, 10)+`,"name":"bob","spent":{"calls":2,"inputTokens":7,"outputTokens":3},"limits":{"calls":0,"tokens":10}}]`) {
		t.Errorf("spending per person: %s", got)
	}
}

// An AI voice speaks with the server's key when it is for the voice's provider.
func TestServerKeySpeaks(t *testing.T) {
	e := newServerAIEnv(t)
	e.storeServerKey(t, "openai")
	e.allow(t, "aiServerKey", "allow")
	speak := func(provider, text string) (int, string) {
		r := doJSON(t, "POST", e.url, "/api/ai/speech", e.bob, map[string]any{"text": text, "lang": "zh", "provider": provider})
		return r.StatusCode, readAll(t, r)
	}
	if status, b := speak("openai", "你好"); status != 200 {
		t.Fatalf("speak with the server's key: %d %s", status, b)
	}
	if calls, _ := e.spent(t); calls != 1 {
		t.Errorf("spent %d calls, want 1", calls)
	}
	// A member cannot choose a pricier speech model on the server's key.
	if r := doJSON(t, "POST", e.url, "/api/ai/speech", e.bob, map[string]any{"text": "早上好", "lang": "zh", "provider": "openai", "model": "tts-1-hd"}); r.StatusCode != 200 {
		t.Fatalf("speak with a model: %d %s", r.StatusCode, readAll(t, r))
	}
	var model string
	e.db.QueryRow(`SELECT model FROM ai_speech_clips WHERE user_id = ? ORDER BY rowid DESC LIMIT 1`, e.bobID).Scan(&model)
	if model != "gpt-4o-mini-tts" {
		t.Errorf("the server key spoke with %q, want the default gpt-4o-mini-tts", model)
	}
	if status, b := speak("gemini", "再见"); status != 409 || !strings.Contains(b, "no_key") {
		t.Errorf("a voice of another provider: %d %s", status, b)
	}
	e.want(t, "PUT", "/api/admin/ai/budgets/server", e.token, map[string]any{"limits": map[string]any{"calls": 2}}, 200)
	if status, b := speak("openai", "谢谢"); status != 429 || !strings.Contains(b, "budget_exhausted") {
		t.Errorf("a voice over the budget: %d %s", status, b)
	}
	// Without aiOwnKey and aiServerKey not even a cached clip is served.
	if status, _ := speak("openai", "你好"); status != 200 {
		t.Errorf("a cached clip: %d", status)
	}
	e.allow(t, "aiServerKey", "deny")
	e.allow(t, "aiOwnKey", "deny")
	if status, b := speak("openai", "你好"); status != 403 || !strings.Contains(b, "aiOwnKey") {
		t.Errorf("a cached clip with AI denied: %d %s", status, b)
	}
}

// A photo is judged by the server key's model when the server's key serves
// the person: a model that cannot see photos is refused before any call.
func TestServerKeyPhotoNeedsVision(t *testing.T) {
	e := newServerAIEnv(t)
	e.storeServerKey(t, "deepseek")
	e.want(t, "PUT", "/api/admin/ai/server", e.token, map[string]any{"provider": "deepseek", "model": "deepseek-v4-pro", "currentPassword": "Secret-pass-1-root"}, 200)
	e.allow(t, "aiServerKey", "allow")
	photo := e.uploadOK(t, e.bob, e.bobWS)
	status, out := e.transcribe(t, e.bob, e.bobWS, photo, "ai")
	if status != 409 || out["error"] != "no_vision" {
		t.Fatalf("transcribe = %d %v, want 409 no_vision", status, out)
	}
	if calls, _ := e.spent(t); calls != 0 {
		t.Errorf("%d calls spent, want 0", calls)
	}
}

// A selection left pointing at a key that is gone (a forgotten unreadable
// key) counts as none: the status and the request agree on the server's key.
func TestServerKeyStandsInForAStaleSelection(t *testing.T) {
	e := newServerAIEnv(t)
	e.storeServerKey(t, "openai")
	e.allow(t, "aiServerKey", "allow")
	if r := putKey2(t, e.url, e.bob, "gemini", map[string]string{"key": "sk-fake-bob-gemini-0001x"}); r.StatusCode != 200 {
		t.Fatalf("bob key: %d", r.StatusCode)
	}
	if _, err := e.db.Exec(`DELETE FROM ai_keys WHERE user_id = ?`, e.bobID); err != nil {
		t.Fatal(err)
	}
	if st := e.bobStatus(t); st.Source != ai.SourceServer || !st.Available {
		t.Fatalf("status: source %q available %v reason %q", st.Source, st.Available, st.Reason)
	}
	var rev struct {
		Provider string `json:"provider"`
	}
	r, b := e.bobReview(t)
	if err := json.Unmarshal([]byte(b), &rev); r.StatusCode != 200 || err != nil || rev.Provider != "openai" {
		t.Errorf("review: %d %s", r.StatusCode, b)
	}
}

// Unreadable keys (the secret changed): the administrator must enter the
// server's key again, and a person's unreadable own key for a voice's
// provider leaves the voice to the server's key.
func TestServerKeyUnreadableKeys(t *testing.T) {
	e := newServerAIEnv(t)
	e.storeServerKey(t, "openai")
	e.allow(t, "aiServerKey", "allow")
	if r := putKey2(t, e.url, e.bob, "openai", map[string]string{"key": "sk-fake-bob-openai-0001x"}); r.StatusCode != 200 {
		t.Fatalf("bob key: %d", r.StatusCode)
	}
	e.db.Exec(`UPDATE ai_keys SET secret_fp = 'gone' WHERE user_id = ?`, e.bobID)
	r := doJSON(t, "POST", e.url, "/api/ai/speech", e.bob, map[string]any{"text": "你好", "lang": "zh", "provider": "openai"})
	if b := readAll(t, r); r.StatusCode != 200 {
		t.Fatalf("speak beside an unreadable own key: %d %s", r.StatusCode, b)
	}
	if calls, _ := e.spent(t); calls != 1 {
		t.Errorf("spent %d calls with the server's key, want 1", calls)
	}
	e.db.Exec(`UPDATE ai_server_key SET secret_fp = 'gone'`)
	r = doJSON(t, "PUT", e.url, "/api/admin/ai/server", e.token, map[string]any{"provider": "openai", "model": "gpt-x-mini", "currentPassword": "Secret-pass-1-root"})
	if er := errOf(t, r); r.StatusCode != 422 || er.Error != "invalid_key" {
		t.Errorf("model-only save of an unreadable key: %d %+v", r.StatusCode, er)
	}
}
