package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"qinqin/internal/library"
	"qinqin/internal/library/feeds"
	"qinqin/internal/library/textimport"
)

const (
	// maxFeedBody caps the JSON body of the feed routes (an address and a key).
	maxFeedBody = 8 << 10
	// feedItemKeyLen is the length of an item's key (hex SHA-256).
	feedItemKeyLen = 64
	// feedSource is the source of a book read from a feed.
	feedSource = "feed"
)

// feedItemAnswer is one item of a feed (POST /api/library/feeds/read).
type feedItemAnswer struct {
	Key       string `json:"key"`
	Title     string `json:"title"`
	Link      string `json:"link"`
	Published string `json:"published"` // RFC 3339, "" when the feed does not say
	Summary   string `json:"summary"`
	// Full: the item carries its whole text, which is read instead of its page.
	Full bool `json:"full"`
}

// feedAnswer is a feed as read (POST /api/library/feeds/read).
type feedAnswer struct {
	URL       string           `json:"url"` // the address the feed was read from, after redirects
	Title     string           `json:"title"`
	SiteURL   string           `json:"siteUrl"`
	FetchedAt string           `json:"fetchedAt"`
	Items     []feedItemAnswer `json:"items"`
}

// feedError maps a feed fetch or parse error to a response; errors never carry the address.
func feedError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, feeds.ErrNotFeed):
		writeError(w, http.StatusUnprocessableEntity, "feed_unreadable", "Not an RSS or Atom feed, and no page that announces one.")
	case errors.Is(err, textimport.ErrBlocked), errors.Is(err, textimport.ErrFetch), errors.Is(err, textimport.ErrTooLarge):
		importError(w, r, err)
	default:
		writeInternal(w, r, err)
	}
}

// feedFetcher is the guarded fetcher of a feed document.
func (s *studyAPI) feedFetcher() *textimport.Fetcher {
	return &textimport.Fetcher{Policy: s.importPolicy, MaxBytes: feeds.MaxBytes, Accept: feeds.Accept}
}

// loadFeed returns the caller's feed at raw from memory or from the network; a fetch takes the user's import slot
// unless the caller holds it (held). It writes the error response itself and reports false.
func (s *studyAPI) loadFeed(w http.ResponseWriter, r *http.Request, userID int64, raw string, refresh, held bool) (feeds.Feed, string, time.Time, bool) {
	if feed, final, at, ok := s.feeds.Get(userID, raw, refresh); ok {
		return feed, final, at, true
	}
	if !held {
		release, ok := s.imports.acquire(userID, 1)
		if !ok {
			writeError(w, http.StatusTooManyRequests, "import_busy", "Another import is already running.")
			return feeds.Feed{}, "", time.Time{}, false
		}
		defer release()
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*textimport.FetchTimeout+importTimeoutSlack)
	defer cancel()
	feed, final, err := feeds.Load(ctx, s.feedFetcher(), raw)
	if err != nil {
		feedError(w, r, err)
		return feeds.Feed{}, "", time.Time{}, false
	}
	at := s.feeds.Put(userID, raw, final, feed)
	return feed, final, at, true
}

// handleSuggestedFeeds serves GET /api/library/feeds/suggested?language=: the feeds the reader suggests, easiest
// first; every language without the parameter.
func (s *studyAPI) handleSuggestedFeeds(w http.ResponseWriter, r *http.Request) {
	lang := r.URL.Query().Get("language")
	if len(lang) > maxLanguageLen {
		writeError(w, http.StatusBadRequest, "bad_request", "language too long.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"feeds": feeds.Suggested(lang)})
}

// handleReadFeed serves POST /api/library/feeds/read {url, refresh}: the feed at url (or the one the page at url
// announces), fetched through the network guard and kept in memory for feeds.TTL; refresh fetches it again once
// it is older than feeds.RefreshAfter.
func (s *studyAPI) handleReadFeed(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var in struct {
		URL     string `json:"url"`
		Refresh bool   `json:"refresh"`
	}
	if !decodeBody(w, r, &in, maxFeedBody, true) {
		return
	}
	if in.URL == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "url required.")
		return
	}
	feed, final, at, ok := s.loadFeed(w, r, u.ID, in.URL, in.Refresh, false)
	if !ok {
		return
	}
	out := feedAnswer{URL: final, Title: feed.Title, SiteURL: feed.SiteURL, FetchedAt: at.UTC().Format(time.RFC3339), Items: []feedItemAnswer{}}
	for _, it := range feed.Items {
		a := feedItemAnswer{Key: it.Key, Title: it.Title, Link: it.Link, Summary: it.Summary, Full: it.Full()}
		if !it.Published.IsZero() {
			a.Published = it.Published.Format(time.RFC3339)
		}
		out.Items = append(out.Items, a)
	}
	writeJSON(w, http.StatusOK, out)
}

// handleImportFeedItem serves POST /api/library/feeds/import {workspaceId, url, key}: the item key of the feed at
// url becomes a book of the workspace (source "feed", source id the key). An item that carries its whole text is
// read from it; any other is read from its page, through the network guard, with its own text as the fallback
// when the page cannot be read. 409 book_exists when the item is in the workspace already.
func (s *studyAPI) handleImportFeedItem(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var in struct {
		WorkspaceID int64  `json:"workspaceId"`
		URL         string `json:"url"`
		Key         string `json:"key"`
	}
	if !decodeBody(w, r, &in, maxFeedBody, true) {
		return
	}
	if in.WorkspaceID <= 0 || in.URL == "" || len(in.Key) != feedItemKeyLen {
		writeError(w, http.StatusBadRequest, "bad_request", "workspaceId, url and key required.")
		return
	}
	store := s.library()
	wsLang, err := store.WorkspaceLanguage(r.Context(), u.ID, in.WorkspaceID)
	if err != nil {
		libraryError(w, r, err)
		return
	}
	if has, err := store.HasSource(r.Context(), u.ID, in.WorkspaceID, feedSource, in.Key); err != nil {
		libraryError(w, r, err)
		return
	} else if has {
		libraryError(w, r, library.ErrDuplicate)
		return
	}
	if s.refuseOverQuota(w, r, u.ID, sourceBookRule, 1) {
		return
	}
	// The whole import holds the user's one import slot: the feed, the article's page and reading the text.
	release, ok := s.imports.acquire(u.ID, 1)
	if !ok {
		writeError(w, http.StatusTooManyRequests, "import_busy", "Another import is already running.")
		return
	}
	defer release()
	feed, _, _, ok := s.loadFeed(w, r, u.ID, in.URL, false, true)
	if !ok {
		return
	}
	var item *feeds.Item
	for i := range feed.Items {
		if feed.Items[i].Key == in.Key {
			item = &feed.Items[i]
			break
		}
	}
	if item == nil {
		writeError(w, http.StatusNotFound, "not_found", "This item is no longer in the feed.")
		return
	}
	res, ok := s.readFeedItem(w, r, *item, wsLang)
	if !ok {
		return
	}
	stored, err := json.Marshal(res.Chapters)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if s.refuseOverQuota(w, r, u.ID, sourceBookRule, int64(len(stored))) {
		return
	}
	book, err := store.Create(r.Context(), library.Book{
		UserID:      u.ID,
		WorkspaceID: in.WorkspaceID,
		Language:    res.Language,
		Title:       res.Title,
		Author:      feed.Title,
		Source:      feedSource,
		SourceID:    item.Key,
		SourceURL:   item.Link,
	}, res.Chapters)
	if err != nil {
		libraryError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, book)
}

// readFeedItem reads an item's text: its own when it is whole, else its page, else its own however short. The
// caller holds the import slot. It writes the error response itself and reports false.
func (s *studyAPI) readFeedItem(w http.ResponseWriter, r *http.Request, item feeds.Item, wsLang string) (textimport.Result, bool) {
	if item.Full() {
		res, err := textimport.FromHTML(item.Content, item.Title, wsLang)
		if err != nil {
			importError(w, r, err)
			return textimport.Result{}, false
		}
		return res, true
	}
	pageErr := error(textimport.ErrEmpty)
	if item.Link != "" {
		ctx, cancel := context.WithTimeout(r.Context(), textimport.FetchTimeout+importTimeoutSlack)
		im := textimport.Importer{Fetcher: &textimport.Fetcher{Policy: s.importPolicy}}
		res, err := im.Import(ctx, textimport.Input{Kind: textimport.KindURL, URL: item.Link, Title: item.Title, WorkspaceLanguage: wsLang})
		cancel()
		if err == nil {
			return res, true
		}
		pageErr = err
	}
	if item.Content != "" {
		if res, err := textimport.FromHTML(item.Content, item.Title, wsLang); err == nil {
			return res, true
		}
	}
	importError(w, r, pageErr)
	return textimport.Result{}, false
}
