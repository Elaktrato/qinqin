package feeds

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

const fixturePath = "../../../../docs/contracts/library/feeds.json"

type fixture struct {
	Limits struct {
		MaxItems, MaxTitle, MaxSummary, MaxURL, MaxBytes int
	} `json:"limits"`
	FullTextMin         int      `json:"fullTextMin"`
	FullTextWordsMin    int      `json:"fullTextWordsMin"`
	CacheMinutes        int      `json:"cacheMinutes"`
	RefreshAfterSeconds int      `json:"refreshAfterSeconds"`
	Levels              []string `json:"levels"`
	Cases               []struct {
		Name  string `json:"name"`
		Base  string `json:"base"`
		Input string `json:"input"`
		Want  struct {
			Title   string `json:"title"`
			SiteURL string `json:"siteUrl"`
			Items   []struct {
				Title, Link, Published, Summary, Key string
				Full                                 bool
			} `json:"items"`
		} `json:"want"`
	} `json:"cases"`
	NotFeeds []struct {
		Name, Input string
	} `json:"notFeeds"`
}

func loadFixture(t *testing.T) fixture {
	t.Helper()
	raw, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatal(err)
	}
	var f fixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

var countPattern = regexp.MustCompile(`\$(han|words):(\d+)`)

// expand writes "$han:n" as n Han characters and "$words:n" as n words сло́во (a stress mark inside each).
func expand(s string) string {
	return countPattern.ReplaceAllStringFunc(s, func(m string) string {
		sub := countPattern.FindStringSubmatch(m)
		n, _ := strconv.Atoi(sub[2])
		if sub[1] == "han" {
			return strings.Repeat("字", n)
		}
		return strings.TrimSpace(strings.Repeat("сло́во ", n))
	})
}

func TestContractLimits(t *testing.T) {
	f := loadFixture(t)
	if f.Limits.MaxItems != MaxItems || f.Limits.MaxTitle != MaxTitle || f.Limits.MaxSummary != MaxSummary ||
		f.Limits.MaxURL != MaxURL || f.Limits.MaxBytes != MaxBytes || f.FullTextMin != FullTextMin || f.FullTextWordsMin != FullTextWordsMin {
		t.Fatalf("limits %+v, fullTextMin %d, fullTextWordsMin %d", f.Limits, f.FullTextMin, f.FullTextWordsMin)
	}
	if time.Duration(f.CacheMinutes)*time.Minute != TTL || time.Duration(f.RefreshAfterSeconds)*time.Second != RefreshAfter {
		t.Fatalf("cache %d min, refresh %d s", f.CacheMinutes, f.RefreshAfterSeconds)
	}
	want := []string{LevelBeginner, LevelIntermediate, LevelAdvanced}
	if strings.Join(f.Levels, ",") != strings.Join(want, ",") {
		t.Fatalf("levels %v", f.Levels)
	}
}

func TestContractCases(t *testing.T) {
	for _, c := range loadFixture(t).Cases {
		t.Run(c.Name, func(t *testing.T) {
			feed, err := Parse([]byte(expand(c.Input)), c.Base, "")
			if err != nil {
				t.Fatal(err)
			}
			if feed.Title != c.Want.Title || feed.SiteURL != c.Want.SiteURL {
				t.Fatalf("feed %q %q", feed.Title, feed.SiteURL)
			}
			if len(feed.Items) != len(c.Want.Items) {
				t.Fatalf("%d items, want %d", len(feed.Items), len(c.Want.Items))
			}
			for i, w := range c.Want.Items {
				got := feed.Items[i]
				published := ""
				if !got.Published.IsZero() {
					published = got.Published.Format(time.RFC3339)
				}
				sum := sha256.Sum256([]byte(c.Base + "\n" + w.Key))
				if got.Title != w.Title || got.Link != w.Link || published != w.Published ||
					got.Summary != expand(w.Summary) || got.Full() != w.Full || got.Key != hex.EncodeToString(sum[:]) {
					t.Errorf("item %d: %+v (published %q, full %v), want %+v", i, got, published, got.Full(), w)
				}
			}
		})
	}
}

func TestContractNotFeeds(t *testing.T) {
	for _, c := range loadFixture(t).NotFeeds {
		if _, err := Parse([]byte(c.Input), "https://x.example/", ""); !errors.Is(err, ErrNotFeed) {
			t.Errorf("%s: err %v", c.Name, err)
		}
	}
}
