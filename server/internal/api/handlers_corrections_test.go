package api_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"qinqin/internal/lexicon"
)

// Dictionary corrections (#333, docs/contracts/corrections/).
// groupEnv: root is the server admin, ann leads Class 3B, ben is a member,
// cat is in no group.

var correctionRoutes = []struct{ method, path string }{
	{"POST", "/api/entries/1/corrections"}, {"GET", "/api/corrections/mine"}, {"DELETE", "/api/corrections/1"},
	{"GET", "/api/groups/1/corrections"}, {"POST", "/api/groups/1/corrections/1/decision"}, {"GET", "/api/groups/1/corrections/export"},
}

type correctionDTO struct {
	ID       int64  `json:"id"`
	Kind     string `json:"kind"`
	Status   string `json:"status"`
	Note     string `json:"note"`
	License  string `json:"license"`
	Conflict bool   `json:"conflict"`
	Author   *struct {
		Username string `json:"username"`
	} `json:"author"`
	Entry struct {
		Written string `json:"written"`
	} `json:"entry"`
}

type correctedEntry struct {
	Readings []struct {
		Value string `json:"value"`
	} `json:"readings"`
	SenseGroups []struct {
		Glosses   []string `json:"glosses"`
		Corrected string   `json:"corrected"`
	} `json:"senseGroups"`
	Corrections []struct {
		ID    int64 `json:"id"`
		Group *struct {
			Name string `json:"name"`
		} `json:"group"`
	} `json:"corrections"`
}

// correctionEntry puts 猫 (two senses of a share-alike dictionary; Japanese, so the lookup runs) and returns its id and the dictionary's.
func (e *groupEnv) correctionEntry() (entry, dict int64) {
	e.t.Helper()
	if err := e.db.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at)
		VALUES ('cedict-t', 'CC-CEDICT', '1', 'CC BY-SA 4.0', 'test', '2026-01-01T00:00:00Z') RETURNING id`).Scan(&dict); err != nil {
		e.t.Fatal(err)
	}
	en := &lexicon.Entry{Language: "ja", Kind: "word", Key: "猫", Forms: []lexicon.Form{{Text: "猫"}},
		Readings: []lexicon.Reading{{Type: "pinyin", Value: "mao1", Plain: "mao"}},
		Senses:   []lexicon.Sense{{Glosses: []string{"cat"}}, {Glosses: []string{"wrong sense"}}}}
	id, err := lexicon.Store{DB: e.db}.Put(context.Background(), en, dict)
	if err != nil {
		e.t.Fatal(err)
	}
	return id, dict
}

func (e *groupEnv) suggest(token string, entry int64, body map[string]any, status int) correctionDTO {
	e.t.Helper()
	var c correctionDTO
	got := e.want("POST", "/api/entries/"+itoa(entry)+"/corrections", token, body, status)
	if status == 201 {
		if err := json.Unmarshal([]byte(got), &c); err != nil {
			e.t.Fatal(err)
		}
	}
	return c
}

func (e *groupEnv) corrections(token, path string, status int) []correctionDTO {
	e.t.Helper()
	var out struct {
		Corrections []correctionDTO `json:"corrections"`
	}
	got := e.want("GET", path, token, nil, status)
	if status == 200 {
		if err := json.Unmarshal([]byte(got), &out); err != nil {
			e.t.Fatal(err)
		}
	}
	return out.Corrections
}

func (e *groupEnv) entryAs(token string, entry int64) correctedEntry {
	e.t.Helper()
	var out correctedEntry
	if err := json.Unmarshal([]byte(e.want("GET", "/api/entries/"+itoa(entry), token, nil, 200)), &out); err != nil {
		e.t.Fatal(err)
	}
	return out
}

func meaning(dict int64, ord int, gloss string, group string) map[string]any {
	b := map[string]any{"kind": "meaning", "reason": "the sense is wrong", "source": "https://www.mdbg.net/",
		"patch": map[string]any{"sense": map[string]any{"dictionaryId": dict, "ord": ord, "glosses": []string{gloss}}}}
	if group != "" {
		b["groupId"] = json.Number(group)
	}
	return b
}

func TestCorrectionRoutesNeedASession(t *testing.T) {
	e := newGroupEnv(t)
	for _, rt := range correctionRoutes {
		e.want(rt.method, rt.path, "", nil, 401)
	}
	// The admin routes answer 403 without a session, like every admin route.
	for _, p := range []string{"GET /api/admin/corrections", "POST /api/admin/corrections/1/decision", "GET /api/admin/corrections/export"} {
		m, path, _ := strings.Cut(p, " ")
		e.want(m, path, "", nil, 403)
	}
}

func TestCorrectionServerScope(t *testing.T) {
	e := newGroupEnv(t)
	entry, dict := e.correctionEntry()
	c := e.suggest(e.ben, entry, meaning(dict, 1, "right sense", ""), 201)
	if c.Status != "pending" || c.License != "CC BY-SA 4.0" {
		t.Fatalf("suggested %+v", c)
	}
	// Only admins see the server queue; a group admin is not one.
	e.want("GET", "/api/admin/corrections", e.ann, nil, 403)
	q := e.corrections(e.root, "/api/admin/corrections", 200)
	if len(q) != 1 || q[0].Author == nil || q[0].Author.Username != "ben" || q[0].Entry.Written != "猫" {
		t.Fatalf("queue %+v", q)
	}
	// Others cannot withdraw it; its author's list does not hold others'.
	e.want("DELETE", "/api/corrections/"+itoa(c.ID), e.cat, nil, 404)
	if l := e.corrections(e.cat, "/api/corrections/mine", 200); len(l) != 0 {
		t.Errorf("cat's list %+v", l)
	}
	if en := e.entryAs(readerToken(e.t, e.url), entry); en.SenseGroups[1].Glosses[0] != "wrong sense" {
		t.Errorf("a pending suggestion applied: %+v", en)
	}
	e.want("POST", "/api/admin/corrections/"+itoa(c.ID)+"/decision", e.root, map[string]any{"action": "approve",
		"patch": map[string]any{"sense": map[string]any{"dictionaryId": dict, "ord": 1, "glosses": []string{"edited sense"}}}, "note": "thanks"}, 200)
	// Everyone, also a reader in none of the groups, gets the corrected sense, labelled.
	en := e.entryAs(readerToken(e.t, e.url), entry)
	if en.SenseGroups[1].Glosses[0] != "edited sense" || en.SenseGroups[1].Corrected != "server" || len(en.Corrections) != 1 || en.Corrections[0].Group != nil {
		t.Errorf("anonymous entry %+v", en)
	}
	// The lookup popup applies it too.
	look := e.want("GET", "/api/lookup?lang=ja&text=%E7%8C%AB&offset=0", readerToken(e.t, e.url), nil, 200)
	if !strings.Contains(look, "edited sense") || strings.Contains(look, "wrong sense") {
		t.Errorf("lookup %s", look)
	}
	// It labels the corrected sense, and only that one (#381).
	if strings.Count(look, `"corrected":"server"`) != 1 {
		t.Errorf("lookup labels %s", look)
	}
	mine := e.corrections(e.ben, "/api/corrections/mine", 200)
	if len(mine) != 1 || mine[0].Status != "approved" || mine[0].Note != "thanks" || mine[0].Author != nil {
		t.Errorf("mine %+v", mine)
	}
	ex := e.want("GET", "/api/admin/corrections/export", e.root, nil, 200)
	if !strings.Contains(ex, `"qinqin-corrections"`) || !strings.Contains(ex, "edited sense") || strings.Contains(ex, "ben") {
		t.Errorf("export %s", ex)
	}
	// Reverting brings the pack value back.
	e.want("POST", "/api/admin/corrections/"+itoa(c.ID)+"/decision", e.root, map[string]any{"action": "revert"}, 200)
	if en := e.entryAs(readerToken(e.t, e.url), entry); en.SenseGroups[1].Glosses[0] != "wrong sense" || len(en.Corrections) != 0 {
		t.Errorf("after revert %+v", en)
	}
	e.want("POST", "/api/admin/corrections/"+itoa(c.ID)+"/decision", e.root, map[string]any{"action": "reject"}, 409)
}

func TestCorrectionGroupScopeAndBlocks(t *testing.T) {
	e := newGroupEnv(t)
	entry, dict := e.correctionEntry()
	e.suggest(e.cat, entry, meaning(dict, 1, "x", e.group), 404) // cat is no member
	c := e.suggest(e.ben, entry, meaning(dict, 1, "class sense", e.group), 201)
	if q := e.corrections(e.root, "/api/admin/corrections", 200); len(q) != 0 {
		t.Errorf("the server queue lists a group suggestion: %+v", q)
	}
	e.want("POST", "/api/admin/corrections/"+itoa(c.ID)+"/decision", e.root, map[string]any{"action": "approve"}, 404)
	e.corrections(e.ben, "/api/groups/"+e.group+"/corrections", 403) // a member is no group admin
	if q := e.corrections(e.ann, "/api/groups/"+e.group+"/corrections", 200); len(q) != 1 {
		t.Fatalf("group queue %+v", q)
	}
	// Ben blocks ann: she no longer sees or decides his suggestion.
	e.want("POST", "/api/safety/blocks", e.ben, map[string]any{"userId": e.annID}, 204)
	if q := e.corrections(e.ann, "/api/groups/"+e.group+"/corrections", 200); len(q) != 0 {
		t.Errorf("blocked author listed: %+v", q)
	}
	e.want("POST", "/api/groups/"+e.group+"/corrections/"+itoa(c.ID)+"/decision", e.ann, map[string]any{"action": "approve"}, 404)
	e.want("DELETE", "/api/safety/blocks/"+itoa(e.annID), e.ben, nil, 204)
	e.want("POST", "/api/groups/"+e.group+"/corrections/"+itoa(c.ID)+"/decision", e.ann, map[string]any{"action": "approve"}, 200)
	// Members get the group's correction, labelled with the group; cat does not.
	en := e.entryAs(e.ben, entry)
	if en.SenseGroups[1].Glosses[0] != "class sense" || en.SenseGroups[1].Corrected != "group" || len(en.Corrections) != 1 || en.Corrections[0].Group == nil || en.Corrections[0].Group.Name != "Class 3B" {
		t.Errorf("member entry %+v", en)
	}
	if en := e.entryAs(e.cat, entry); en.SenseGroups[1].Glosses[0] != "wrong sense" {
		t.Errorf("outsider entry %+v", en)
	}
	// Reverting works across a block.
	e.want("POST", "/api/safety/blocks", e.ben, map[string]any{"userId": e.annID}, 204)
	e.want("POST", "/api/groups/"+e.group+"/corrections/"+itoa(c.ID)+"/decision", e.ann, map[string]any{"action": "revert"}, 200)
	if ex := e.want("GET", "/api/groups/"+e.group+"/corrections/export", e.ann, nil, 200); strings.Contains(ex, "class sense") {
		t.Errorf("a reverted correction exported: %s", ex)
	}
}

func TestCorrectionReadingLayersUnderTheOverlay(t *testing.T) {
	e := newGroupEnv(t)
	entry, _ := e.correctionEntry()
	c := e.suggest(e.ben, entry, map[string]any{"kind": "reading", "reason": "tone", "patch": map[string]any{"readings": []map[string]string{{"type": "pinyin", "value": "mao2"}}}}, 201)
	e.want("POST", "/api/admin/corrections/"+itoa(c.ID)+"/decision", e.root, map[string]any{"action": "approve"}, 200)
	if en := e.entryAs(e.cat, entry); en.Readings[0].Value != "mao2" {
		t.Errorf("server reading %+v", en.Readings)
	}
	// Cat's personal overlay sits on top of the server correction.
	e.want("PUT", "/api/entries/"+itoa(entry), e.cat, map[string]any{"readings": []map[string]any{{"type": "pinyin", "value": "mao3"}}}, 200)
	if en := e.entryAs(e.cat, entry); en.Readings[0].Value != "mao3" {
		t.Errorf("overlay reading %+v", en.Readings)
	}
	if en := e.entryAs(e.ben, entry); en.Readings[0].Value != "mao2" {
		t.Errorf("ben's reading %+v", en.Readings)
	}
	bases := e.want("POST", "/api/entries/bases", e.ben, map[string]any{"ids": []int64{entry}}, 200)
	if !strings.Contains(bases, "mao2") {
		t.Errorf("bases %s", bases)
	}
	// Invalid input is 422.
	e.suggest(e.ben, entry, map[string]any{"kind": "reading", "reason": "", "patch": map[string]any{"readings": []map[string]string{{"type": "pinyin", "value": "x"}}}}, 422)
	e.suggest(e.ben, entry, map[string]any{"kind": "reading", "reason": "x", "source": "javascript:x", "patch": map[string]any{"readings": []map[string]string{{"type": "pinyin", "value": "x"}}}}, 422)
}

func init() {
	type seeded struct{ entry, dict int64 }
	seeds := map[*groupEnv]seeded{}
	seed := func(e *groupEnv) seeded {
		if s, ok := seeds[e]; ok {
			return s
		}
		var s seeded
		s.entry, s.dict = e.correctionEntry()
		seeds[e] = s
		return s
	}
	// ann (the class's group admin) has blocked ben.
	groupSuggestion := func(t *testing.T, e *groupEnv) int64 {
		s := seed(e)
		return e.suggest(e.ben, s.entry, meaning(s.dict, 1, "ben's fix", e.group), 201).ID
	}
	blockProbes["POST /api/entries/{id}/corrections"] = func(t *testing.T, e *groupEnv) {
		// Suggesting reaches nobody: ann's group queue never shows ben's suggestion.
		groupSuggestion(t, e)
		if q := e.corrections(e.ann, "/api/groups/"+e.group+"/corrections", 200); len(q) != 0 {
			t.Errorf("ben's suggestion listed for ann across the block: %+v", q)
		}
	}
	blockProbes["GET /api/groups/{id}/corrections"] = func(t *testing.T, e *groupEnv) {
		groupSuggestion(t, e)
		for _, c := range e.corrections(e.ann, "/api/groups/"+e.group+"/corrections", 200) {
			t.Errorf("listed across the block: %+v", c)
		}
	}
	blockProbes["POST /api/groups/{id}/corrections/{correctionId}/decision"] = func(t *testing.T, e *groupEnv) {
		id := groupSuggestion(t, e)
		e.want("POST", "/api/groups/"+e.group+"/corrections/"+itoa(id)+"/decision", e.ann, map[string]any{"action": "approve"}, 404)
	}
	// The server queue: root blocks ben for these two probes.
	serverProbe := func(t *testing.T, e *groupEnv, check func(id int64)) {
		s := seed(e)
		id := e.suggest(e.ben, s.entry, meaning(s.dict, 1, "ben's server fix", ""), 201).ID
		e.want("POST", "/api/safety/blocks", e.root, map[string]any{"userId": e.benID}, 204)
		defer e.want("DELETE", "/api/safety/blocks/"+itoa(e.benID), e.root, nil, 204)
		check(id)
	}
	blockProbes["GET /api/admin/corrections"] = func(t *testing.T, e *groupEnv) {
		serverProbe(t, e, func(int64) {
			if q := e.corrections(e.root, "/api/admin/corrections", 200); len(q) != 0 {
				t.Errorf("listed across the block: %+v", q)
			}
		})
	}
	blockProbes["POST /api/admin/corrections/{id}/decision"] = func(t *testing.T, e *groupEnv) {
		serverProbe(t, e, func(id int64) {
			e.want("POST", "/api/admin/corrections/"+itoa(id)+"/decision", e.root, map[string]any{"action": "reject"}, 404)
		})
	}
}

// Furigana follow an approved reading correction, under the caller's own
// overlay (#381).
func TestCorrectionReadingReachesFurigana(t *testing.T) {
	e := newGroupEnv(t)
	var dict int64
	if err := e.db.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at)
		VALUES ('jmdict-t', 'JMdict', '1', 'CC BY-SA 4.0', 'test', '2026-01-01T00:00:00Z') RETURNING id`).Scan(&dict); err != nil {
		t.Fatal(err)
	}
	entry, err := lexicon.Store{DB: e.db}.Put(context.Background(), &lexicon.Entry{Language: "ja", Kind: "word", Key: "猫",
		Forms: []lexicon.Form{{Text: "猫"}}, Readings: []lexicon.Reading{{Type: "kana", Value: "ねこ", Plain: "ねこ"}},
		Senses: []lexicon.Sense{{Glosses: []string{"cat"}}}}, dict)
	if err != nil {
		t.Fatal(err)
	}
	furigana := func(token string) string {
		t.Helper()
		return e.want("POST", "/api/segment", token, map[string]any{"lang": "ja", "text": "猫", "readings": true}, 200)
	}
	if b := furigana(e.ben); !strings.Contains(b, `"value":"ねこ"`) {
		t.Fatalf("before %s", b)
	}
	c := e.suggest(e.ben, entry, map[string]any{"kind": "reading", "reason": "test", "patch": map[string]any{"readings": []map[string]string{{"type": "kana", "value": "びょう"}}}}, 201)
	e.want("POST", "/api/admin/corrections/"+itoa(c.ID)+"/decision", e.root, map[string]any{"action": "approve"}, 200)
	if b := furigana(e.ben); !strings.Contains(b, `"value":"びょう"`) {
		t.Errorf("corrected %s", b)
	}
	e.want("PUT", "/api/entries/"+itoa(entry), e.cat, map[string]any{"readings": []map[string]any{{"type": "kana", "value": "にゃん"}}}, 200)
	if b := furigana(e.cat); !strings.Contains(b, `"value":"にゃん"`) {
		t.Errorf("overlay %s", b)
	}
}
