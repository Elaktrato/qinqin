package api_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"qinqin/internal/lang"
	"qinqin/internal/levels"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
)

// The route answers #419 added to docs/contracts/ (dictionary/ and the
// api.json-style fixtures of other areas): each Go test seeds a real
// server, calls the route and compares the live answer's
// members and value types with the fixture's answer (sameMembers);
// the web tests decode the same answers through lib/api.

// contractFixture reads docs/contracts/<rel> as its top-level members.
func contractFixture(t *testing.T, rel string) map[string]json.RawMessage {
	t.Helper()
	b, err := os.ReadFile("../../../docs/contracts/" + rel)
	if err != nil {
		t.Fatal(err)
	}
	var f map[string]json.RawMessage
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatalf("%s: %v", rel, err)
	}
	return f
}

// fixtureAnswer is the answer of one route member ({route, answer}) of a fixture.
func fixtureAnswer(t *testing.T, f map[string]json.RawMessage, member string) any {
	t.Helper()
	var m struct {
		Route  string `json:"route"`
		Answer any    `json:"answer"`
	}
	if err := json.Unmarshal(f[member], &m); err != nil || m.Route == "" {
		t.Fatalf("fixture member %q: %v (route %q)", member, err, m.Route)
	}
	return m.Answer
}

// liveShape fails unless the live JSON answer has exactly the fixture
// answer's members and JSON value types (sameMembers).
func liveShape(t *testing.T, what, live string, want any) {
	t.Helper()
	var got any
	if err := json.Unmarshal([]byte(live), &got); err != nil {
		t.Fatalf("%s: live answer %q: %v", what, live, err)
	}
	before := t.Failed()
	sameMembers(t, what, want, got)
	if !before && t.Failed() {
		t.Logf("%s live: %s", what, live)
	}
}

// sameMembers compares members and JSON value types recursively; values
// are ignored. An array of the fixture's length is compared element by
// element, any other against the fixture's first element; an empty array
// matches only an empty one, so every element shape is shown.
func sameMembers(t *testing.T, where string, want, got any) {
	t.Helper()
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			t.Errorf("%s: got %T, want an object", where, got)
			return
		}
		for k := range w {
			if _, ok := g[k]; !ok {
				t.Errorf("%s: the answer lacks the contract's member %q", where, k)
			}
		}
		for k, gv := range g {
			wv, ok := w[k]
			if !ok {
				t.Errorf("%s: the answer has the member %q the contract lacks", where, k)
				continue
			}
			sameMembers(t, where+"."+k, wv, gv)
		}
	case []any:
		g, ok := got.([]any)
		if !ok {
			t.Errorf("%s: got %T, want an array", where, got)
			return
		}
		if (len(w) == 0) != (len(g) == 0) {
			t.Errorf("%s: %d elements, the contract shows %d", where, len(g), len(w))
			return
		}
		for i, ge := range g {
			we := w[0]
			if len(w) == len(g) {
				we = w[i]
			}
			sameMembers(t, fmt.Sprintf("%s[%d]", where, i), we, ge)
		}
	default:
		if fmt.Sprintf("%T", want) != fmt.Sprintf("%T", got) {
			t.Errorf("%s: type %T, the contract says %T", where, got, want)
		}
	}
}

// coversRoutes fails unless the members a test compared are exactly the
// fixture's route members, so a member added to a fixture is checked too.
func coversRoutes(t *testing.T, file string, f map[string]json.RawMessage, compared []string) {
	t.Helper()
	var routes []string
	for k, raw := range f {
		var m struct {
			Route string `json:"route"`
		}
		if json.Unmarshal(raw, &m) == nil && m.Route != "" {
			routes = append(routes, k)
		}
	}
	slices.Sort(routes)
	compared = slices.Clone(compared)
	slices.Sort(compared)
	if !slices.Equal(routes, compared) {
		t.Errorf("%s: the test compares %v, the fixture's routes are %v", file, compared, routes)
	}
}

// wantStatus calls a route and returns its body, failing on another status.
func wantStatus(t *testing.T, tsURL, method, path, token string, body any, status int) string {
	t.Helper()
	r := doJSON(t, method, tsURL, path, token, body)
	raw := readAll(t, r)
	if r.StatusCode != status {
		t.Fatalf("%s %s: status %d, want %d: %s", method, path, r.StatusCode, status, raw)
	}
	return raw
}

func TestContractDictionarySearch(t *testing.T) {
	ts, sqlDB := newServer(t)
	seedEntries(t, sqlDB)
	pk, err := pack.LoadPack(writeLevelsPack(t, "chars", `{"unit":"hanzi","levels":[{"name":"1","entries":["好"]},{"name":"2","entries":["行"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := levels.Import(context.Background(), sqlDB, pk); err != nil {
		t.Fatal(err)
	}
	f := contractFixture(t, "dictionary/search.json")
	live := wantStatus(t, ts.URL, "GET", "/api/search?q=hao&lang=zh", readerToken(t, ts.URL), nil, 200)
	liveShape(t, "search", live, fixtureAnswer(t, f, "search"))
}

// #789: a gloss hit found only by a rude meaning ranks after the others and
// carries its mark.
func TestContractDictionarySearchMeaning(t *testing.T) {
	ts, sqlDB := newServer(t)
	lang.Register(lang.Zh{})
	lookupImport(t, sqlDB, pack.Manifest{
		ID: "cedict-rude", Name: "CC-CEDICT test", Version: "1", Type: "dictionary", Language: "zh",
		License: "CC BY-SA 4.0", Attribution: "MDBG", Format: "cedict",
	}, "dictionary.txt", "高潮 高潮 [gao1 chao2] /high tide/climax/(vulgar) to come (have an orgasm)/\n來 来 [lai2] /to come/\n")
	f := contractFixture(t, "dictionary/search.json")
	live := wantStatus(t, ts.URL, "GET", "/api/search?q=come&lang=zh", readerToken(t, ts.URL), nil, 200)
	want := fixtureAnswer(t, f, "searchMeaning")
	liveShape(t, "searchMeaning", live, want)
	type hit struct {
		Written, Source, Mark string
		Glosses               []struct{ Gloss string }
	}
	var got, wantHits []hit
	raw, _ := json.Marshal(want)
	if err := json.Unmarshal(raw, &wantHits); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(live), &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, wantHits) {
		t.Errorf("hits %+v, want %+v", got, wantHits)
	}
}

func TestContractDictionaryLookup(t *testing.T) {
	tsURL := seedLookup(t)
	f := contractFixture(t, "dictionary/lookup.json")
	live := wantStatus(t, tsURL, "GET", lookupPath("ja", "宿題をした", "3"), readerToken(t, tsURL), nil, 200)
	liveShape(t, "lookup", live, fixtureAnswer(t, f, "lookup"))
}

// dictSeed is the server of the dictionary fixtures: seedEntries, the words
// 好好 (its characters) and its homophone 郝郝, a levels pack with 好 at level 1 and the signed-in ann.
type dictSeed struct {
	db                        *sql.DB
	url, ann                  string
	hao, haohao, fu, nu, suru int64
}

func seedDictionary(t *testing.T) dictSeed {
	t.Helper()
	ts, sqlDB := newServer(t)
	seedEntries(t, sqlDB)
	lookupImport(t, sqlDB, pack.Manifest{
		ID: "cedict-words", Name: "CC-CEDICT words", Version: "1", Type: "dictionary", Language: "zh",
		License: "CC BY-SA 4.0", Attribution: "MDBG", Format: "cedict",
	}, "dictionary.txt", "好好 好好 [hao3 hao3] /well/carefully/\n郝郝 郝郝 [hao3 hao3] /an example homophone/\n")
	pk, err := pack.LoadPack(writeLevelsPack(t, "chars", `{"unit":"hanzi","levels":[{"name":"1","entries":["好"]},{"name":"2","entries":["行"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := levels.Import(context.Background(), sqlDB, pk); err != nil {
		t.Fatal(err)
	}
	return dictSeed{
		db: sqlDB, url: ts.URL, ann: registerUser(t, ts.URL, "ann", ""),
		hao: lexID(t, sqlDB, "zh", "character", "好"), haohao: lexID(t, sqlDB, "zh", "word", "好好"),
		fu: lexID(t, sqlDB, "zh", "character", "复"), nu: lexID(t, sqlDB, "zh", "character", "女"),
		suru: lexID(t, sqlDB, "ja", "word", "j:1157170"),
	}
}

func idPath(prefix string, id int64, rest string) string {
	return prefix + strconv.FormatInt(id, 10) + rest
}

// entryAnswers calls the routes of entry.json in order and returns their
// live answers by fixture member.
func entryAnswers(t *testing.T, d dictSeed) map[string]string {
	t.Helper()
	out := map[string]string{}
	out["addSentence"] = wantStatus(t, d.url, "POST", idPath("/api/entries/", d.hao, "/sentences"), d.ann, map[string]any{"hanzi": "你好。"}, 201)
	var s struct {
		ID int64 `json:"id"`
	}
	json.Unmarshal([]byte(out["addSentence"]), &s)
	out["sentenceTranslation"] = wantStatus(t, d.url, "PUT", idPath("/api/entries/", d.hao, "/sentences/"+strconv.FormatInt(s.ID, 10)+"/translation"), d.ann, map[string]any{"translation": "Hello."}, 200)
	out["character"] = wantStatus(t, d.url, "GET", idPath("/api/entries/", d.hao, ""), d.ann, nil, 200)
	out["word"] = wantStatus(t, d.url, "GET", idPath("/api/entries/", d.haohao, ""), readerToken(t, d.url), nil, 200)
	out["japaneseWord"] = wantStatus(t, d.url, "GET", idPath("/api/entries/", d.suru, ""), readerToken(t, d.url), nil, 200)
	out["variants"] = wantStatus(t, d.url, "GET", idPath("/api/entries/", d.fu, ""), readerToken(t, d.url), nil, 200)
	out["charsUnderRadical"] = wantStatus(t, d.url, "GET", idPath("/api/entries/", d.nu, "/chars"), readerToken(t, d.url), nil, 200)
	wantStatus(t, d.url, "DELETE", idPath("/api/entries/", d.hao, "/sentences/"+strconv.FormatInt(s.ID, 10)), d.ann, nil, 204)
	return out
}

func TestContractDictionaryEntry(t *testing.T) {
	d := seedDictionary(t)
	f := contractFixture(t, "dictionary/entry.json")
	answers := entryAnswers(t, d)
	for member, live := range answers {
		liveShape(t, member, live, fixtureAnswer(t, f, member))
	}
	coversRoutes(t, "entry.json", f, slices.Collect(maps.Keys(answers)))
	edit := wantStatus(t, d.url, "PUT", idPath("/api/entries/", d.hao, ""), d.ann,
		map[string]any{"written": "好", "readings": []map[string]string{{"type": "pinyin", "value": "hǎo"}}}, 200)
	liveShape(t, "edit", edit, fixtureAnswer(t, contractFixture(t, "dictionary/edit.json"), "edit"))
}

// TestContractDictionaryLists: characters, entry bases, homophones and the
// scheme routes.
func TestContractDictionaryLists(t *testing.T) {
	d := seedDictionary(t)
	compared := map[string][]string{}
	check := func(file, member, method, path, token string, body any) {
		t.Helper()
		live := wantStatus(t, d.url, method, path, token, body, 200)
		liveShape(t, file+" "+member, live, fixtureAnswer(t, contractFixture(t, "dictionary/"+file), member))
		compared[file] = append(compared[file], member)
	}
	defer func() {
		for file, members := range compared {
			coversRoutes(t, file, contractFixture(t, "dictionary/"+file), members)
		}
	}()
	check("characters.json", "characters", "GET", "/api/characters?language=zh", readerToken(t, d.url), nil)
	check("characters.json", "stale", "GET", "/api/characters?language=ja", readerToken(t, d.url), nil)
	check("entry-bases.json", "withExtras", "POST", "/api/entries/bases", d.ann, map[string]any{"ids": []int64{d.hao, d.haohao, d.suru}, "with": []string{"glosses", "levels"}})
	// "with": ["pitch"]: する has a pitch pack row (heiban), 好 is Chinese (no kana reading, []).
	if _, err := packs.Import(context.Background(), d.db, writePitch(t, "p", "P", "ja", "CC0-1.0", []string{"為る\tする\t0"})); err != nil {
		t.Fatal(err)
	}
	check("entry-bases.json", "withPitch", "POST", "/api/entries/bases", d.ann, map[string]any{"ids": []int64{d.suru, d.hao}, "with": []string{"pitch"}})
	check("entry-bases.json", "plain", "POST", "/api/entries/bases", d.ann, map[string]any{"ids": []int64{d.hao}})
	check("homophones.json", "homophones", "GET", idPath("/api/entries/", d.haohao, "/homophones"), d.ann, nil)
	check("schemes.json", "schemes", "GET", "/api/schemes", "", nil)
	check("schemes.json", "characters", "GET", "/api/schemes/1/characters", readerToken(t, d.url), nil)
	check("schemes.json", "entries", "GET", "/api/schemes/1/entries", readerToken(t, d.url), nil)
	check("schemes.json", "levelEntries", "GET", "/api/schemes/1/entries?level=1", readerToken(t, d.url), nil)
}

// TestContractSegment: the answers of docs/contracts/segment/api.json.
func TestContractSegment(t *testing.T) {
	u := seedLookup(t)
	ann := registerUser(t, u, "ann", "")
	f := contractFixture(t, "segment/api.json")
	calls := map[string]struct {
		method, path string
		body         any
	}{
		"batch":    {"POST", "/api/segment", map[string]any{"lang": "ja", "text": "下をした"}},
		"readings": {"POST", "/api/segment", map[string]any{"lang": "ja", "text": "下をした", "readings": true}},
		"chinese":  {"POST", "/api/segment", map[string]any{"lang": "zh", "text": "我学习", "readings": true}},
		"at":       {"GET", "/api/segment/at?lang=ja&text=" + url.QueryEscape("したい") + "&offset=0", nil},
		"noMatch":  {"GET", "/api/segment/at?lang=ja&text=" + url.QueryEscape("をを") + "&offset=0", nil},
	}
	for member, call := range calls {
		liveShape(t, member, wantStatus(t, u, call.method, call.path, ann, call.body, 200), fixtureAnswer(t, f, member))
	}
	coversRoutes(t, "segment/api.json", f, slices.Collect(maps.Keys(calls)))
}

// TestContractStatsActivity: docs/contracts/stats/activity-api.json.
func TestContractStatsActivity(t *testing.T) {
	u, token, ws := statsServer(t)
	postEvent(t, u, token, ws, "2026-11-13T10:00:00Z", "review", `{}`)
	postEvent(t, u, token, ws, "2026-11-13T11:00:00Z", "read", `{"seconds":900}`)
	live := wantStatus(t, u, "GET", "/api/stats/activity?from=2026-11-10&to=2026-11-14", token, nil, 200)
	liveShape(t, "activity", live, fixtureAnswer(t, contractFixture(t, "stats/activity-api.json"), "activity"))
}

// TestContractLanguages: docs/contracts/languages/api.json and admin-api.json.
func TestContractLanguages(t *testing.T) {
	ts, sqlDB := newServer(t)
	seedEntries(t, sqlDB)
	admin := registerUser(t, ts.URL, "admin", "")
	wantStatus(t, ts.URL, "POST", "/api/workspaces", admin, map[string]string{"language": "zh"}, 201)
	adminFx := contractFixture(t, "languages/admin-api.json")
	liveShape(t, "register", wantStatus(t, ts.URL, "POST", "/api/admin/languages", admin, map[string]string{"code": "eo"}, 201), fixtureAnswer(t, adminFx, "register"))
	liveShape(t, "languages", wantStatus(t, ts.URL, "GET", "/api/languages", readerToken(t, ts.URL), nil, 200), fixtureAnswer(t, contractFixture(t, "languages/api.json"), "languages"))
	liveShape(t, "usage", wantStatus(t, ts.URL, "GET", "/api/admin/languages/usage", admin, nil, 200), fixtureAnswer(t, adminFx, "usage"))
	wantStatus(t, ts.URL, "DELETE", "/api/admin/languages/eo", admin, proofOf("admin"), 204)
}

// TestContractAdminSettings: docs/contracts/auth/admin-settings-api.json.
func TestContractAdminSettings(t *testing.T) {
	e := newMailEnv(t, mailOpts{configure: true})
	f := contractFixture(t, "auth/admin-settings-api.json")
	var compared []string
	check := func(member, method, path string, body any, status int) {
		t.Helper()
		liveShape(t, member, wantStatus(t, e.ts.URL, method, path, e.owner, body, status), fixtureAnswer(t, f, member))
		compared = append(compared, member)
	}
	defer func() { coversRoutes(t, "admin-settings-api.json", f, compared) }()
	check("auth", "GET", "/api/admin/settings/auth", nil, 200)
	check("patchAuth", "PATCH", "/api/admin/settings/auth", map[string]any{"registration": "invite", "currentPassword": "Secret-pass-1-owner"}, 200)
	check("smtp", "GET", "/api/admin/settings/smtp", nil, 200)
	check("putSmtp", "PUT", "/api/admin/settings/smtp", e.smtpPayload(), 200)
	check("testSmtp", "POST", "/api/admin/settings/smtp/test", map[string]any{"to": "a@example.com"}, 200)
	check("createInvite", "POST", "/api/admin/invites", map[string]any{"maxUses": 1, "expiresInDays": 7, "note": "for ben"}, 201)
	check("invites", "GET", "/api/admin/invites", nil, 200)
	check("audit", "GET", "/api/admin/audit?limit=2", nil, 200)
	// The fixture's token is the obvious fake of the other auth fixtures, never a real one.
	secretFree(t, "admin-settings-api.json", fixtureAnswer(t, f, "createInvite"))
}

// postUpload sends one file as multipart/form-data and returns the status and body.
func postUpload(t *testing.T, tsURL, path, token, field, filename string, content []byte) (int, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreateFormFile(field, filename)
	if err != nil {
		t.Fatal(err)
	}
	part.Write(content)
	mw.Close()
	req, err := http.NewRequest(http.MethodPost, tsURL+path, &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, readAll(t, resp)
}

// uploadAnswers calls the upload routes of uploads/answers.json and
// returns each member's status and body.
func uploadAnswers(t *testing.T) map[string]struct {
	status int
	body   string
} {
	t.Helper()
	ts, _ := newServer(t)
	admin := registerUser(t, ts.URL, "admin", "")
	out := map[string]struct {
		status int
		body   string
	}{}
	put := func(member string, status int, body string) {
		out[member] = struct {
			status int
			body   string
		}{status, body}
	}
	st, b := postUpload(t, ts.URL, "/api/admin/packs", admin, "pack", "notes.txt", []byte("not a zip"))
	put("badType", st, b)
	st, b = postUpload(t, ts.URL, "/api/themes/own/import", admin, "file", "theme.json", bytes.Repeat([]byte("a"), 300*1024))
	put("tooLarge", st, b)
	st, b = postUpload(t, ts.URL, "/api/admin/packs", "", "pack", "pack.zip", []byte("PK\x03\x04"))
	put("signedOut", st, b)
	r := doJSON(t, "POST", ts.URL, "/api/admin/packs", admin, map[string]string{"not": "multipart"})
	put("malformed", r.StatusCode, readAll(t, r))
	return out
}

// TestContractUploadAnswers: docs/contracts/uploads/answers.json, the
// intake's refusals as a route answers them, with the codes of intake.json.
func TestContractUploadAnswers(t *testing.T) {
	f := contractFixture(t, "uploads/answers.json")
	var intake struct {
		Shared struct {
			Malformed struct{ Code string } `json:"malformed"`
		} `json:"shared"`
		Rules []struct {
			Name     string
			TooLarge struct{ Code string } `json:"tooLarge"`
			BadType  struct{ Code string } `json:"badType"`
		} `json:"rules"`
	}
	b, err := os.ReadFile("../../../docs/contracts/uploads/intake.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &intake); err != nil {
		t.Fatal(err)
	}
	codes := map[string]string{"signedOut": "forbidden", "malformed": intake.Shared.Malformed.Code}
	for _, r := range intake.Rules {
		switch r.Name {
		case "pack":
			codes["badType"] = r.BadType.Code
		case "theme":
			codes["tooLarge"] = r.TooLarge.Code
		}
	}
	answers := uploadAnswers(t)
	coversRoutes(t, "uploads/answers.json", f, slices.Collect(maps.Keys(answers)))
	for member, live := range answers {
		var want struct {
			Status int `json:"status"`
			Answer struct {
				Error string `json:"error"`
			} `json:"answer"`
		}
		json.Unmarshal(f[member], &want)
		if live.status != want.Status || want.Answer.Error != codes[member] {
			t.Errorf("%s: live status %d, fixture %d %q, intake.json's code %q", member, live.status, want.Status, want.Answer.Error, codes[member])
		}
		liveShape(t, member, live.body, fixtureAnswer(t, f, member))
		var got struct {
			Error string `json:"error"`
		}
		json.Unmarshal([]byte(live.body), &got)
		if got.Error != codes[member] {
			t.Errorf("%s: live code %q, want %q", member, got.Error, codes[member])
		}
	}
}

// answersOf maps fixture members to live answers.
type answersOf map[string]string

// scopedDictionaryAnswers: yomitan/scopes-api.json, ben's own dictionary,
// a dry run, the group's (ann, its group admin) and the admin's list.
func scopedDictionaryAnswers(t *testing.T) answersOf {
	t.Helper()
	e := newScopeEnv(t)
	g := "/api/groups/" + e.group + "/dictionaries"
	out := answersOf{}
	code, b := e.upload(t, "/api/account/dictionaries/check", e.ben)
	if code != 200 {
		t.Fatalf("check = %d %s", code, b)
	}
	out["check"] = b
	if code, b = e.upload(t, "/api/account/dictionaries", e.ben); code != 201 {
		t.Fatalf("personal import = %d %s", code, b)
	}
	out["add"] = b
	if code, b = e.upload(t, g, e.ann); code != 201 {
		t.Fatalf("group import = %d %s", code, b)
	}
	out["mine"] = e.want(t, "GET", "/api/account/dictionaries", e.ben, nil, 200)
	out["group"] = e.want(t, "GET", g, e.ann, nil, 200)
	out["admin"] = e.want(t, "GET", "/api/admin/dictionaries/scoped", e.admin, nil, 200)
	return out
}

// frequencyAnswers: frequency/api.json.
func frequencyAnswers(t *testing.T) answersOf {
	t.Helper()
	tsURL, sqlDB, packID := seedRanks(t)
	alice := registerUser(t, tsURL, "alice", "")
	suru := lexID(t, sqlDB, "ja", "word", "j:1157170")
	return answersOf{
		"packs": wantStatus(t, tsURL, "GET", "/api/frequency-packs", "", nil, 200),
		"ranks": wantStatus(t, tsURL, "POST", "/api/entries/frequency-ranks", alice, map[string]any{"language": "ja", "ids": []int64{suru}}, 200),
		"top":   wantStatus(t, tsURL, "GET", "/api/frequency-packs/"+strconv.FormatInt(packID, 10)+"/top?size=500", alice, nil, 200),
	}
}

// starterAnswers: starter/api.json, the shipped sets and starter-ja with
// two of its words in the dictionary.
func starterAnswers(t *testing.T) answersOf {
	t.Helper()
	ts, sqlDB, _ := newServerWithDir(t)
	token := registerUser(t, ts.URL, "alice", "")
	var dictID int64
	if err := sqlDB.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at)
		VALUES ('d', 'd', '1', 'x', 'x', '2026-01-01T00:00:00Z') RETURNING id`).Scan(&dictID); err != nil {
		t.Fatal(err)
	}
	st := lexicon.Store{DB: sqlDB}
	for _, w := range [][3]string{{"j:1", "犬", "いぬ"}, {"j:2", "猫", "ねこ"}} {
		e := &lexicon.Entry{Language: "ja", Kind: "word", Key: w[0], Forms: []lexicon.Form{{Text: w[1]}},
			Readings: []lexicon.Reading{{Type: "kana", Value: w[2], Plain: w[2]}},
			Senses:   []lexicon.Sense{{Glosses: []string{"gloss of " + w[1]}}}}
		if _, err := st.Put(context.Background(), e, dictID); err != nil {
			t.Fatal(err)
		}
	}
	return answersOf{
		"sets": wantStatus(t, ts.URL, "GET", "/api/starter-sets", readerToken(t, ts.URL), nil, 200),
		"set":  wantStatus(t, ts.URL, "GET", "/api/starter-sets/starter-ja", token, nil, 200),
	}
}

// audioAnswers: audio/api.json, newAudioEnv's word 你好 and character 行.
func audioAnswers(t *testing.T) answersOf {
	t.Helper()
	e := newAudioEnv(t)
	return answersOf{
		"entry":   wantStatus(t, e.ts.URL, "GET", "/api/audio/entries/"+strconv.FormatInt(e.xing, 10), e.token, nil, 200),
		"resolve": wantStatus(t, e.ts.URL, "POST", "/api/audio/resolve", e.token, map[string]any{"entryIds": []int64{e.nihao, e.xing}}, 200),
	}
}

// eligibilityAnswers: cards/eligibility-api.json, TestStudyEligibility's
// JMdict excerpt.
func eligibilityAnswers(t *testing.T) answersOf {
	t.Helper()
	lang.Register(lang.Ja{})
	ts, sqlDB := newServer(t)
	lookupImport(t, sqlDB, pack.Manifest{
		ID: "jmdict-elig", Name: "JMdict test", Version: "1", Type: "dictionary", Language: "ja",
		License: "CC BY-SA 4.0", Attribution: "EDRDG", Format: "jmdict",
	}, "jmdict.xml", eligibilityJMdict)
	store := lexicon.Store{DB: sqlDB}
	alice := registerUser(t, ts.URL, "alice", "")
	ids := []int64{wordID(t, store, "食べる"), wordID(t, store, "私")}
	return answersOf{"eligibility": wantStatus(t, ts.URL, "POST", "/api/study/eligibility", alice, map[string]any{"ids": ids}, 200)}
}

// TestContractAreaAnswers: the last five fixtures of #419, each against its
// seeded server.
func TestContractAreaAnswers(t *testing.T) {
	for file, answers := range map[string]func(*testing.T) answersOf{
		"yomitan/scopes-api.json":    scopedDictionaryAnswers,
		"frequency/api.json":         frequencyAnswers,
		"starter/api.json":           starterAnswers,
		"audio/api.json":             audioAnswers,
		"cards/eligibility-api.json": eligibilityAnswers,
	} {
		t.Run(file, func(t *testing.T) {
			f := contractFixture(t, file)
			got := answers(t)
			for member, live := range got {
				liveShape(t, member, live, fixtureAnswer(t, f, member))
			}
			coversRoutes(t, file, f, slices.Collect(maps.Keys(got)))
		})
	}
}
