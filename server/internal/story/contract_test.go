package story

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"qinqin/internal/ai"
)

// TestStoryContract runs docs/contracts/story/story.json: the limits and the
// "uses" cases (the "pick" cases are the web's).
func TestStoryContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/story/story.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Limits map[string]int `json:"limits"`
		Uses   []struct {
			Name     string   `json:"name"`
			Language string   `json:"language"`
			Words    []string `json:"words"`
			Text     string   `json:"text"`
			Used     []struct {
				Word string `json:"word"`
				Form string `json:"form"`
			} `json:"used"`
			In  []string `json:"in"`
			Out []string `json:"out"`
		} `json:"uses"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	limits := map[string]int{
		"minWords": ai.MinStoryWords, "maxWords": ai.MaxStoryWords, "maxWordRunes": ai.MaxStoryWordRunes,
		"maxTopicRunes": ai.MaxStoryTopicRunes, "maxTitleRunes": MaxTitleRunes,
		"maxTitleTranslationRunes": MaxTitleTranslationRunes, "maxParagraphs": MaxParagraphs, "maxTextRunes": MaxTextRunes,
	}
	for k, v := range limits {
		if fx.Limits[k] != v {
			t.Errorf("limit %s: fixture %d, code %d", k, fx.Limits[k], v)
		}
	}
	if len(fx.Limits) != len(limits) {
		t.Errorf("the fixture has %d limits, the code %d", len(fx.Limits), len(limits))
	}
	for _, c := range fx.Uses {
		var used []ai.StoryUse
		for _, u := range c.Used {
			used = append(used, ai.StoryUse{Word: u.Word, Form: u.Form})
		}
		in, out := Uses(c.Language, c.Words, c.Text, used)
		if !slices.Equal(in, c.In) || !slices.Equal(out, c.Out) {
			t.Errorf("%s: in %q out %q, want %q %q", c.Name, in, out, c.In, c.Out)
		}
	}
}
