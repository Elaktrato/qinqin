package feeds

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/url"
)

// The levels of a suggested feed (suggested.json).
const (
	LevelBeginner     = "beginner"
	LevelIntermediate = "intermediate"
	LevelAdvanced     = "advanced"
)

// SuggestedFeed is one feed the reader suggests.
type SuggestedFeed struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	URL       string `json:"url"`
	SiteURL   string `json:"siteUrl"`
	Language  string `json:"language"`
	Level     string `json:"level"`
	LevelHint string `json:"levelHint"`
}

//go:embed suggested.json
var suggestedJSON []byte

var suggested = mustSuggestions(suggestedJSON)

func mustSuggestions(data []byte) []SuggestedFeed {
	out, err := parseSuggestions(data)
	if err != nil {
		panic(err)
	}
	return out
}

func parseSuggestions(data []byte) ([]SuggestedFeed, error) {
	var doc struct {
		Feeds []SuggestedFeed `json:"feeds"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, s := range doc.Feeds {
		u, err := url.Parse(s.URL)
		switch {
		case s.ID == "" || seen[s.ID]:
			return nil, fmt.Errorf("feeds: suggestion id %q empty or repeated", s.ID)
		case err != nil || u.Scheme != "https" || u.Host == "":
			return nil, fmt.Errorf("feeds: suggestion %s: url must be https", s.ID)
		case s.Language != "zh" && s.Language != "ja":
			return nil, fmt.Errorf("feeds: suggestion %s: language %q", s.ID, s.Language)
		case s.Level != LevelBeginner && s.Level != LevelIntermediate && s.Level != LevelAdvanced:
			return nil, fmt.Errorf("feeds: suggestion %s: level %q", s.ID, s.Level)
		case s.Name == "":
			return nil, fmt.Errorf("feeds: suggestion %s: no name", s.ID)
		}
		seen[s.ID] = true
	}
	return doc.Feeds, nil
}

// Suggested returns the suggested feeds of a language, easiest first ("" lists every language).
func Suggested(language string) []SuggestedFeed {
	rank := map[string]int{LevelBeginner: 0, LevelIntermediate: 1, LevelAdvanced: 2}
	out := []SuggestedFeed{}
	for lvl := range 3 {
		for _, s := range suggested {
			if rank[s.Level] == lvl && (language == "" || s.Language == language) {
				out = append(out, s)
			}
		}
	}
	return out
}
