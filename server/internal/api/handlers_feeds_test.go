package api_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"qinqin/internal/netguard"
)

type feedBody struct {
	URL       string `json:"url"`
	Title     string `json:"title"`
	SiteURL   string `json:"siteUrl"`
	FetchedAt string `json:"fetchedAt"`
	Items     []struct {
		Key       string `json:"key"`
		Title     string `json:"title"`
		Link      string `json:"link"`
		Published string `json:"published"`
		Summary   string `json:"summary"`
		Full      bool   `json:"full"`
	} `json:"items"`
}

// newsSite serves a page announcing a feed, the feed, and its articles' pages. hits counts the feed's fetches.
func newsSite(t *testing.T, hits *int) *httptest.Server {
	t.Helper()
	long := strings.Repeat("今天北京下雪了。", 60)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, `<html><head><link rel="alternate" type="application/rss+xml" href="/rss"></head><body>新闻</body></html>`)
		case "/rss":
			*hits++
			w.Header().Set("Content-Type", "application/rss+xml")
			fmt.Fprintf(w, `<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/"><channel><title>小新闻</title><link>%[1]s/</link>
<item><title>下雪</title><link>%[1]s/a/1</link><guid>1</guid><pubDate>Wed, 16 Dec 2026 14:00:36 +0000</pubDate><content:encoded><![CDATA[<p>%[2]s</p>]]></content:encoded></item>
<item><title>上学</title><link>/a/2</link><guid>2</guid><description>他们去上学。</description></item>
<item><title>坏的</title><link>/a/gone</link><guid>3</guid><description>他们</description></item>
<item><title>日本語</title><link>/a/ja</link><guid>4</guid></item>
</channel></rss>`, srv.URL, long)
		case "/a/2":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, `<html><body><nav>首页</nav><article><p>他们今天早上一起去学校上学。</p></article></body></html>`)
		case "/a/ja":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, `<html><body><article><p>今日は学校に行きました。</p></article></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestReadFeedThroughAPageAndFromMemory(t *testing.T) {
	hits := 0
	site := newsSite(t, &hits)
	ts := newImportServer(t, netguard.GuardPolicy{AllowPrivate: true})
	alice := registerUser(t, ts.URL, "alice", "")
	r := doJSON(t, http.MethodPost, ts.URL, "/api/library/feeds/read", alice, map[string]any{"url": site.URL + "/"})
	var f feedBody
	decodeJSON(t, r, &f)
	if r.StatusCode != 200 || f.URL != site.URL+"/rss" || f.Title != "小新闻" || f.SiteURL != site.URL+"/" || len(f.Items) != 4 || f.FetchedAt == "" {
		t.Fatalf("%d %+v", r.StatusCode, f)
	}
	first := f.Items[0]
	if !first.Full || first.Published != "2026-12-16T14:00:36Z" || first.Link != site.URL+"/a/1" || len(first.Key) != 64 {
		t.Fatalf("first item %+v", first)
	}
	if f.Items[1].Full || f.Items[1].Link != site.URL+"/a/2" || f.Items[1].Summary != "他们去上学。" {
		t.Fatalf("second item %+v", f.Items[1])
	}
	// Again, and by the feed's own address: from memory; a refresh within a minute too.
	for _, body := range []map[string]any{{"url": site.URL + "/"}, {"url": site.URL + "/rss"}, {"url": site.URL + "/rss", "refresh": true}} {
		if r := doJSON(t, http.MethodPost, ts.URL, "/api/library/feeds/read", alice, body); r.StatusCode != 200 {
			t.Fatalf("%v: %d", body, r.StatusCode)
		}
	}
	if hits != 1 {
		t.Fatalf("the feed was fetched %d times", hits)
	}
	// Another user fetches for themselves.
	bob := registerUser(t, ts.URL, "bobby", alice)
	if r := doJSON(t, http.MethodPost, ts.URL, "/api/library/feeds/read", bob, map[string]any{"url": site.URL + "/rss"}); r.StatusCode != 200 || hits != 2 {
		t.Fatalf("bob: %d, %d fetches", r.StatusCode, hits)
	}
}

func TestReadFeedRefusals(t *testing.T) {
	hits := 0
	site := newsSite(t, &hits)
	strict := newImportServer(t, netguard.GuardPolicy{})
	alice := registerUser(t, strict.URL, "alice", "")
	if r := doJSON(t, http.MethodPost, strict.URL, "/api/library/feeds/read", alice, map[string]any{"url": site.URL + "/rss"}); r.StatusCode != 422 || importErrCode(t, r) != "url_blocked" || hits != 0 {
		t.Fatalf("private by default: %d, %d fetches", r.StatusCode, hits)
	}
	for _, bad := range []string{"file:///etc/passwd", "http://169.254.169.254/", "javascript:alert(1)"} {
		if r := doJSON(t, http.MethodPost, strict.URL, "/api/library/feeds/read", alice, map[string]any{"url": bad}); r.StatusCode != 422 || importErrCode(t, r) != "url_blocked" {
			t.Errorf("%s: %d", bad, r.StatusCode)
		}
	}
	ts := newImportServer(t, netguard.GuardPolicy{AllowPrivate: true})
	alice = registerUser(t, ts.URL, "alice", "")
	cases := map[string]struct {
		status int
		code   string
	}{
		site.URL + "/a/2":    {422, "feed_unreadable"},
		site.URL + "/a/gone": {502, "fetch_failed"},
	}
	for url, want := range cases {
		if r := doJSON(t, http.MethodPost, ts.URL, "/api/library/feeds/read", alice, map[string]any{"url": url}); r.StatusCode != want.status || importErrCode(t, r) != want.code {
			t.Errorf("%s: %d", url, r.StatusCode)
		}
	}
	if r := doJSON(t, http.MethodPost, ts.URL, "/api/library/feeds/read", alice, map[string]any{}); r.StatusCode != 400 {
		t.Errorf("no url: %d", r.StatusCode)
	}
	if r := doJSON(t, http.MethodPost, ts.URL, "/api/library/feeds/read", "", map[string]any{"url": site.URL + "/rss"}); r.StatusCode != 401 {
		t.Errorf("no session: %d", r.StatusCode)
	}
}

func TestImportFeedItems(t *testing.T) {
	hits := 0
	site := newsSite(t, &hits)
	ts := newImportServer(t, netguard.GuardPolicy{AllowPrivate: true})
	alice := registerUser(t, ts.URL, "alice", "")
	zh := newWorkspace(t, ts.URL, alice, "zh", "")
	r := doJSON(t, http.MethodPost, ts.URL, "/api/library/feeds/read", alice, map[string]any{"url": site.URL + "/rss"})
	var f feedBody
	decodeJSON(t, r, &f)
	read := func(i int, workspace int64) *http.Response {
		return doJSON(t, http.MethodPost, ts.URL, "/api/library/feeds/import", alice,
			map[string]any{"workspaceId": workspace, "url": site.URL + "/rss", "key": f.Items[i].Key})
	}
	// The whole text in the feed.
	r = read(0, zh)
	var b struct {
		libBook
		SourceURL string `json:"sourceUrl"`
	}
	decodeJSON(t, r, &b)
	if r.StatusCode != 201 || b.Title != "下雪" || b.Source != "feed" || b.SourceID != f.Items[0].Key || b.Author != "小新闻" || b.SourceURL != site.URL+"/a/1" {
		t.Fatalf("full text: %d %+v", r.StatusCode, b)
	}
	if r := read(0, zh); r.StatusCode != 409 || importErrCode(t, r) != "book_exists" {
		t.Fatalf("again: %d", r.StatusCode)
	}
	// A summary only: the page is read.
	r = read(1, zh)
	decodeJSON(t, r, &b)
	if r.StatusCode != 201 || b.Title != "上学" || b.ChapterCount != 1 {
		t.Fatalf("page: %d %+v", r.StatusCode, b)
	}
	// The page is gone: the item's own text, however short.
	if r := read(2, zh); r.StatusCode != 201 {
		t.Fatalf("fallback: %d", r.StatusCode)
	}
	// A Japanese article is no Chinese book.
	if r := read(3, zh); r.StatusCode != 422 || importErrCode(t, r) != "language_mismatch" {
		t.Fatalf("mismatch: %d", r.StatusCode)
	}
	// Bad requests, another user's workspace, an item no longer in the feed.
	if r := doJSON(t, http.MethodPost, ts.URL, "/api/library/feeds/import", alice, map[string]any{"workspaceId": zh, "url": site.URL + "/rss", "key": "short"}); r.StatusCode != 400 {
		t.Errorf("short key: %d", r.StatusCode)
	}
	if r := doJSON(t, http.MethodPost, ts.URL, "/api/library/feeds/import", alice, map[string]any{"workspaceId": zh, "url": site.URL + "/rss", "key": strings.Repeat("0", 64)}); r.StatusCode != 404 {
		t.Errorf("unknown key: %d", r.StatusCode)
	}
	bob := registerUser(t, ts.URL, "bobby", alice)
	if r := doJSON(t, http.MethodPost, ts.URL, "/api/library/feeds/import", bob, map[string]any{"workspaceId": zh, "url": site.URL + "/rss", "key": f.Items[1].Key}); r.StatusCode != 404 || importErrCode(t, r) != "workspace_not_found" {
		t.Errorf("bob into alice's workspace: %d", r.StatusCode)
	}
}

func TestSuggestedFeeds(t *testing.T) {
	ts, _ := newServer(t)
	alice := registerUser(t, ts.URL, "alice", "")
	var out struct {
		Feeds []struct {
			ID, Name, URL, Language, Level, LevelHint string
		} `json:"feeds"`
	}
	r := doJSON(t, http.MethodGet, ts.URL, "/api/library/feeds/suggested?language=ja", alice, nil)
	decodeJSON(t, r, &out)
	if r.StatusCode != 200 || len(out.Feeds) == 0 {
		t.Fatalf("%d %+v", r.StatusCode, out)
	}
	for _, f := range out.Feeds {
		if f.Language != "ja" || !strings.HasPrefix(f.URL, "https://") || f.Level == "" {
			t.Errorf("%+v", f)
		}
	}
}

// A German feed that carries its articles whole (as tagesschau and Meduza do) is read from the feed: the page is
// not fetched. A teaser of a sentence or two still reads the page.
func TestImportFeedItemsWithWords(t *testing.T) {
	pages := 0
	long := strings.Repeat("Heute schneit es in Berlin, und die Kinder spielen draußen. ", 10)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/rss":
			w.Header().Set("Content-Type", "application/rss+xml")
			fmt.Fprintf(w, `<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/"><channel><title>Nachrichten</title><link>%[1]s/</link>
<item><title>Schnee</title><link>%[1]s/a/1</link><guid>1</guid><description>Es schneit.</description><content:encoded><![CDATA[<p>%[2]s</p>]]></content:encoded></item>
<item><title>Schule</title><link>%[1]s/a/2</link><guid>2</guid><description>Die Kinder gehen heute wieder in die Schule.</description></item>
</channel></rss>`, srv.URL, long)
		case "/a/1", "/a/2":
			pages++
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, `<html><body><article><p>Die Kinder gehen heute früh zusammen in die Schule.</p></article></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	ts := newImportServer(t, netguard.GuardPolicy{AllowPrivate: true})
	alice := registerUser(t, ts.URL, "alice", "")
	de := newWorkspace(t, ts.URL, alice, "de", "")
	r := doJSON(t, http.MethodPost, ts.URL, "/api/library/feeds/read", alice, map[string]any{"url": srv.URL + "/rss"})
	var f feedBody
	decodeJSON(t, r, &f)
	if r.StatusCode != 200 || len(f.Items) != 2 || !f.Items[0].Full || f.Items[1].Full {
		t.Fatalf("feed: %d %+v", r.StatusCode, f)
	}
	for i, title := range []string{"Schnee", "Schule"} {
		r := doJSON(t, http.MethodPost, ts.URL, "/api/library/feeds/import", alice,
			map[string]any{"workspaceId": de, "url": srv.URL + "/rss", "key": f.Items[i].Key})
		var b libBook
		decodeJSON(t, r, &b)
		if r.StatusCode != 201 || b.Title != title || pages != i {
			t.Fatalf("item %d: %d %+v, %d pages fetched", i, r.StatusCode, b, pages)
		}
	}
}
