package profiles_test

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"qinqin/internal/profiles"
)

// The contract fixtures (docs/contracts/profiles/): the audience rule and
// the answers of the routes, decoded strictly into the package's types.

type audienceFixture struct {
	Audiences []string        `json:"audiences"`
	Relations []string        `json:"relations"`
	Parts     []string        `json:"parts"`
	Defaults  json.RawMessage `json:"defaults"`
	Cases     []struct {
		Name     string `json:"name"`
		Audience string `json:"audience"`
		Relation string `json:"relation"`
		Visible  bool   `json:"visible"`
	} `json:"cases"`
	Stored []struct {
		Name     string `json:"name"`
		Stored   int64  `json:"stored"`
		Audience string `json:"audience"`
	} `json:"stored"`
}

func strict(t *testing.T, raw json.RawMessage, v any) {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		t.Errorf("%s: %v", raw, err)
	}
}

func read(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile("../../../docs/contracts/profiles/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}

func TestAudienceFixture(t *testing.T) {
	var f audienceFixture
	read(t, "audience.json", &f)
	for i, name := range f.Audiences {
		a, ok := profiles.ParseAudience(name)
		if !ok || int(a) != i || a.String() != name {
			t.Errorf("audience %q: %v %v", name, a, ok)
		}
	}
	for _, r := range f.Relations {
		if !profiles.ValidRelation(profiles.Relation(r)) {
			t.Errorf("relation %q", r)
		}
	}
	if len(f.Parts) != len(profiles.Parts) {
		t.Errorf("parts %v, want %v", f.Parts, profiles.Parts)
	}
	for i, p := range f.Parts {
		if i < len(profiles.Parts) && profiles.Parts[i] != p {
			t.Errorf("part %d %q, want %q", i, profiles.Parts[i], p)
		}
	}
	var def profiles.Privacy
	strict(t, f.Defaults, &def)
	if def != profiles.DefaultPrivacy() {
		t.Errorf("defaults %+v, want %+v", def, profiles.DefaultPrivacy())
	}
	for _, c := range f.Cases {
		a, _ := profiles.ParseAudience(c.Audience)
		if got := profiles.Visible(a, profiles.Relation(c.Relation)); got != c.Visible {
			t.Errorf("%s: Visible(%s, %s) = %v", c.Name, c.Audience, c.Relation, got)
		}
	}
	for _, c := range f.Stored {
		if got := profiles.AudienceOf(c.Stored).String(); got != c.Audience {
			t.Errorf("%s: AudienceOf(%d) = %s, want %s", c.Name, c.Stored, got, c.Audience)
		}
	}
}

type apiFixture struct {
	Limits struct {
		NameMax      int `json:"nameMax"`
		AboutMax     int `json:"aboutMax"`
		Tints        int `json:"tints"`
		LanguagesMax int `json:"languagesMax"`
		SharedDecks  int `json:"sharedDecksMax"`
		SharedNotes  int `json:"sharedNotesMax"`
	} `json:"limits"`
	Mine struct {
		Answer json.RawMessage `json:"answer"`
	} `json:"mine"`
	Save struct {
		Put json.RawMessage `json:"put"`
	} `json:"save"`
	Privacy struct {
		Put    json.RawMessage `json:"put"`
		Answer struct {
			Privacy json.RawMessage `json:"privacy"`
		} `json:"answer"`
	} `json:"privacy"`
	Preview struct {
		As []string `json:"as"`
	} `json:"preview"`
	Person struct {
		Answer json.RawMessage `json:"answer"`
	} `json:"person"`
	Requester struct {
		Answer json.RawMessage `json:"answer"`
	} `json:"requester"`
}

func TestAPIFixture(t *testing.T) {
	var f apiFixture
	read(t, "api.json", &f)
	if f.Limits.NameMax != profiles.NameMax || f.Limits.AboutMax != profiles.AboutMax || f.Limits.Tints != profiles.Tints ||
		f.Limits.LanguagesMax != profiles.LanguagesMax || f.Limits.SharedDecks != profiles.SharedDecksMax || f.Limits.SharedNotes != profiles.SharedNotesMax {
		t.Errorf("limits %+v", f.Limits)
	}
	var mine profiles.MineAnswer
	strict(t, f.Mine.Answer, &mine)
	if mine.Profile.Relation != profiles.Self || mine.Profile.SharedItems == nil || mine.Privacy.Shared != profiles.Groups {
		t.Errorf("mine relation %q, shared items %+v, shared audience %v", mine.Profile.Relation, mine.Profile.SharedItems, mine.Privacy.Shared)
	}
	strict(t, f.Save.Put, &profiles.Fields{})
	var p profiles.Privacy
	strict(t, f.Privacy.Put, &p)
	strict(t, f.Privacy.Answer.Privacy, &profiles.Privacy{})
	for _, as := range f.Preview.As {
		if _, ok := profiles.PreviewRelation(as); !ok {
			t.Errorf("preview as %q", as)
		}
	}
	for _, raw := range []json.RawMessage{f.Person.Answer, f.Requester.Answer} {
		var a profiles.PersonAnswer
		strict(t, raw, &a)
		if a.Profile.Relation == profiles.Self || a.Profile.Relation == profiles.None {
			t.Errorf("person relation %q", a.Profile.Relation)
		}
	}
}
