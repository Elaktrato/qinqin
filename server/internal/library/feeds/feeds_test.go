package feeds

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"qinqin/internal/library/textimport"
	"qinqin/internal/netguard"
)

const rss = `<rss version="2.0"><channel><title>T</title><item><title>一</title><guid>1</guid></item></channel></rss>`

// The test servers listen on 127.0.0.1: the fetcher reaches them only with AllowPrivate.
func fetcher() *textimport.Fetcher {
	return &textimport.Fetcher{Policy: netguard.GuardPolicy{AllowPrivate: true}, MaxBytes: MaxBytes, Accept: Accept}
}

func TestLoadReadsAFeed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept"), "application/rss+xml") {
			t.Errorf("accept %q", r.Header.Get("Accept"))
		}
		w.Header().Set("Content-Type", "application/rss+xml")
		fmt.Fprint(w, rss)
	}))
	defer srv.Close()
	feed, final, err := Load(context.Background(), fetcher(), srv.URL+"/rss")
	if err != nil || feed.Title != "T" || len(feed.Items) != 1 || final != srv.URL+"/rss" {
		t.Fatalf("%+v %q %v", feed, final, err)
	}
}

func TestLoadFollowsTheFeedAPageAnnounces(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><link rel="alternate stylesheet" type="text/css" href="/x.css"><link rel="alternate" type="application/rss+xml" href="/feed.xml"></head></html>`)
	})
	mux.HandleFunc("/feed.xml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/xml")
		fmt.Fprint(w, rss)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	feed, final, err := Load(context.Background(), fetcher(), srv.URL+"/")
	if err != nil || len(feed.Items) != 1 || final != srv.URL+"/feed.xml" {
		t.Fatalf("%+v %q %v", feed, final, err)
	}
}

func TestLoadRefusesAPageWithoutAFeed(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "text/html")
		// A page that announces itself: discovery takes one step only.
		fmt.Fprint(w, `<html><head><link rel="alternate" type="application/atom+xml" href="/"></head></html>`)
	}))
	defer srv.Close()
	if _, _, err := Load(context.Background(), fetcher(), srv.URL+"/"); !errors.Is(err, ErrNotFeed) || calls != 2 {
		t.Fatalf("err %v after %d calls", err, calls)
	}
}

func TestLoadKeepsTheNetworkGuard(t *testing.T) {
	hit := false
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit = true }))
	defer srv.Close()
	strict := &textimport.Fetcher{Accept: Accept}
	if _, _, err := Load(context.Background(), strict, srv.URL); !errors.Is(err, textimport.ErrBlocked) || hit {
		t.Fatalf("err %v, hit %v", err, hit)
	}
	// A page on a public address may not announce a feed on a private one: the second fetch is guarded too.
	page := []byte(`<html><head><link rel="alternate" type="application/rss+xml" href="http://169.254.169.254/feed"></head></html>`)
	f := fakeFetcher{pages: map[string]textimport.Page{
		"https://pub.example/": {Body: page, ContentType: "text/html", URL: "https://pub.example/"},
	}, guard: strict}
	if _, _, err := Load(context.Background(), f, "https://pub.example/"); !errors.Is(err, textimport.ErrBlocked) {
		t.Fatalf("discovered address: err %v", err)
	}
}

// fakeFetcher serves pages it knows and hands any other address to guard.
type fakeFetcher struct {
	pages map[string]textimport.Page
	guard *textimport.Fetcher
}

func (f fakeFetcher) Fetch(ctx context.Context, raw string) (textimport.Page, error) {
	if p, ok := f.pages[raw]; ok {
		return p, nil
	}
	return f.guard.Fetch(ctx, raw)
}

func TestParseKeepsAtMostMaxItems(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<rss version="2.0"><channel><title>T</title>`)
	for i := range MaxItems + 5 {
		fmt.Fprintf(&b, `<item><title>%d</title><guid>%d</guid></item>`, i, i)
	}
	b.WriteString(`</channel></rss>`)
	feed, err := Parse([]byte(b.String()), "https://x.example/")
	if err != nil || len(feed.Items) != MaxItems || feed.Items[0].Title != "0" {
		t.Fatalf("%d items, %v", len(feed.Items), err)
	}
}

func TestParseReadsALegacyCharset(t *testing.T) {
	// 日本 in Shift_JIS.
	doc := "<?xml version=\"1.0\" encoding=\"Shift_JIS\"?><rss version=\"2.0\"><channel><title>\x93\xfa\x96\x7b</title></channel></rss>"
	feed, err := Parse([]byte(doc), "https://x.example/")
	if err != nil || feed.Title != "日本" {
		t.Fatalf("%q %v", feed.Title, err)
	}
}

func TestParseDropsScriptsFromSummaries(t *testing.T) {
	doc := `<rss version="2.0"><channel><title>T</title><item><title>a</title><description>&lt;script&gt;alert(1)&lt;/script&gt;&lt;p&gt;你好&lt;/p&gt;</description></item></channel></rss>`
	feed, err := Parse([]byte(doc), "https://x.example/")
	if err != nil || feed.Items[0].Summary != "你好" {
		t.Fatalf("%+v %v", feed.Items, err)
	}
}

func TestCacheServesAFeedForItsUserUntilItExpires(t *testing.T) {
	now := time.Date(2026, 12, 17, 6, 0, 0, 0, time.UTC)
	c := NewCache(func() time.Time { return now })
	c.Put(1, "https://a.example/", "https://a.example/rss", Feed{Title: "A"})
	if f, final, _, ok := c.Get(1, "https://a.example/rss", false); !ok || f.Title != "A" || final != "https://a.example/rss" {
		t.Fatal("the address after redirects is kept too")
	}
	if _, _, _, ok := c.Get(2, "https://a.example/", false); ok {
		t.Fatal("another user's feed")
	}
	now = now.Add(RefreshAfter - time.Second)
	if _, _, _, ok := c.Get(1, "https://a.example/", true); !ok {
		t.Fatal("a refresh within RefreshAfter is served from memory")
	}
	now = now.Add(time.Second)
	if _, _, _, ok := c.Get(1, "https://a.example/", true); ok {
		t.Fatal("a refresh from RefreshAfter fetches again")
	}
	if _, _, _, ok := c.Get(1, "https://a.example/", false); !ok {
		t.Fatal("without refresh it is served")
	}
	now = now.Add(TTL)
	if _, _, _, ok := c.Get(1, "https://a.example/", false); ok {
		t.Fatal("expired")
	}
}

func TestCacheStaysBounded(t *testing.T) {
	now := time.Date(2026, 12, 17, 6, 0, 0, 0, time.UTC)
	c := NewCache(func() time.Time { return now })
	for i := range maxEntries * 2 {
		now = now.Add(time.Millisecond)
		c.Put(int64(i), "u", "u", Feed{})
	}
	if len(c.m) > maxEntries {
		t.Fatalf("%d entries", len(c.m))
	}
	if _, _, _, ok := c.Get(int64(maxEntries*2-1), "u", false); !ok {
		t.Fatal("the newest entry was evicted")
	}
}

func TestSuggestedFeedsAreValidAndEasiestFirst(t *testing.T) {
	if _, err := parseSuggestions(suggestedJSON); err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"zh", "ja"} {
		list := Suggested(lang)
		if len(list) == 0 {
			t.Fatalf("%s: no suggestions", lang)
		}
		rank := map[string]int{LevelBeginner: 0, LevelIntermediate: 1, LevelAdvanced: 2}
		for i, s := range list {
			if s.Language != lang || (i > 0 && rank[s.Level] < rank[list[i-1].Level]) {
				t.Fatalf("%s: %+v", lang, list)
			}
		}
	}
	if len(Suggested("ko")) != 0 || len(Suggested("")) != len(suggested) {
		t.Fatal("language filter")
	}
}

func TestParseSuggestionsRefusesBadEntries(t *testing.T) {
	for _, doc := range []string{
		`{"feeds":[{"id":"a","name":"A","url":"http://a.example/","language":"zh","level":"beginner"}]}`,
		`{"feeds":[{"id":"a","name":"A","url":"https://a.example/","language":"ko","level":"beginner"}]}`,
		`{"feeds":[{"id":"a","name":"A","url":"https://a.example/","language":"zh","level":"easy"}]}`,
		`{"feeds":[{"id":"a","name":"A","url":"https://a.example/","language":"zh","level":"beginner"},{"id":"a","name":"B","url":"https://b.example/","language":"zh","level":"beginner"}]}`,
	} {
		if _, err := parseSuggestions([]byte(doc)); err == nil {
			t.Errorf("accepted %s", doc)
		}
	}
}

// TestSuggestedLive fetches every suggested feed from the internet (QINQIN_FEED_CHECK=1): each must be a feed with
// items. It runs under the strict network policy, as the server does.
func TestSuggestedLive(t *testing.T) {
	if os.Getenv("QINQIN_FEED_CHECK") != "1" {
		t.Skip("set QINQIN_FEED_CHECK=1 to fetch the suggested feeds")
	}
	f := &textimport.Fetcher{MaxBytes: MaxBytes, Accept: Accept}
	for _, s := range suggested {
		t.Run(s.ID, func(t *testing.T) {
			feed, _, err := Load(context.Background(), f, s.URL)
			if err != nil || len(feed.Items) == 0 {
				t.Fatalf("%s: %d items, %v", s.URL, len(feed.Items), err)
			}
			full := 0
			for _, it := range feed.Items {
				if it.Full() {
					full++
				}
			}
			t.Logf("%s: %q, %d items, %d with full text", s.ID, feed.Title, len(feed.Items), full)
		})
	}
}
