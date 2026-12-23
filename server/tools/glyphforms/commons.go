package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/glyphforms"
	"qinqin/internal/lexicon"
)

// batch is the titles per API query (the API's limit for a client without
// the apihighlimits right).
const batch = 50

// maxRawBytes bounds a downloaded file before it is cleaned.
const maxRawBytes = 2 << 20

// page is what Commons says about one file.
type page struct {
	Of, Script         string // the character and script the file is of
	Exists             bool
	URL, SHA1, Licence string
	Author, Revised    string
}

// fileState is one downloaded and checked drawing, or why it is left out.
type fileState struct {
	SVG        []byte
	Reason     string // "" when usable
	recoloured bool
	counted    bool // in dropped or recolor
}

// build is one run: the pages, the drawings, the rows and the counts.
type build struct {
	cfg     config
	log     io.Writer
	pages   map[string]*page // by title
	files   map[string]*fileState
	rows    []glyphforms.Row
	dropped map[string]int // reason -> files
	recolor int
	logMu   sync.Mutex
	paceMu  sync.Mutex
	last    time.Time // when the latest request was let through (pace)
}

func newBuild(c config, log io.Writer) *build {
	return &build{cfg: c, log: log, pages: map[string]*page{}, files: map[string]*fileState{}, dropped: map[string]int{}}
}

func title(char, script string) string { return "File:" + char + "-" + script + ".svg" }

// titleRe reads a title back: the character and the script.
var titleRe = regexp.MustCompile(`^File:(.+)-(oracle|bronze|seal|clerical)\.svg$`)

// collect asks Commons for every candidate's file in every script, then
// picks the rows.
func (b *build) collect(ctx context.Context, chars []string, variants map[string][]string) error {
	cands := map[string][]string{}
	var titles []string
	seen := map[string]bool{}
	for _, c := range chars {
		cands[c] = candidates(c, variants)
		for _, v := range cands[c] {
			for _, s := range glyphforms.Scripts {
				if t := title(v, s); !seen[t] {
					seen[t] = true
					titles = append(titles, t)
				}
			}
		}
	}
	fmt.Fprintf(b.log, "asking Commons about %d file titles\n", len(titles))
	for start := 0; start < len(titles); start += batch {
		if err := b.query(ctx, titles[start:min(start+batch, len(titles))]); err != nil {
			return err
		}
		if start/batch%20 == 19 {
			fmt.Fprintf(b.log, "  %d of %d titles\n", start+batch, len(titles))
		}
	}
	if err := b.prefetch(ctx, chars, cands); err != nil {
		return err
	}
	for _, c := range chars {
		for _, s := range glyphforms.Scripts {
			for _, v := range cands[c] {
				p := b.pages[title(v, s)]
				if p == nil || !p.Exists || p.Script != s {
					continue
				}
				if !b.usable(ctx, p) {
					continue
				}
				b.rows = append(b.rows, glyphforms.Row{Char: c, Script: s, File: glyphforms.FileName(p.Of, s), Of: p.Of,
					Author: p.Author, License: p.Licence, Page: glyphforms.PageURL(p.Of, s), Revised: p.Revised})
				break
			}
		}
	}
	glyphforms.SortRows(b.rows)
	return nil
}

// usable reports whether p's file may be bundled: its licence and credit,
// then (once per file, unless prefetch did it) its download, checksum and
// the picture gate. A file is counted in dropped or recolor once.
func (b *build) usable(ctx context.Context, p *page) bool {
	name := glyphforms.FileName(p.Of, p.Script)
	st, done := b.files[name]
	if !done {
		st = b.check(ctx, p)
		b.files[name] = st
	}
	if !st.counted {
		st.counted = true
		if st.Reason != "" {
			b.dropped[st.Reason]++
		} else if st.recoloured {
			b.recolor++
		}
	}
	return st.Reason == ""
}

// check works out one file's state; it touches nothing of b but the log
// (under logMu), so prefetch runs it from several goroutines.
func (b *build) check(ctx context.Context, p *page) *fileState {
	st := &fileState{}
	if st.Reason = precheck(p); st.Reason != "" {
		return st
	}
	raw, err := b.get(ctx, p.URL, maxRawBytes)
	switch {
	case err != nil:
		st.Reason = "download failed"
		b.logf("  %s: %v\n", p.URL, err)
	case sha1Hex(raw) != p.SHA1:
		st.Reason = "checksum differs from Commons"
	default:
		svg, recoloured, err := clean(raw, idPrefix(p.Of, p.Script))
		if err != nil {
			st.Reason = "refused by the picture gate"
			b.logf("  %s: %v\n", title(p.Of, p.Script), err)
		} else {
			st.SVG, st.recoloured = svg, recoloured
		}
	}
	return st
}

// precheck is why p's file is left out before any download, or "".
func precheck(p *page) string {
	switch {
	case !glyphforms.AllowedLicence(p.Licence):
		return "licence not allowed: " + p.Licence
	case p.Author == "":
		return "no author for " + p.Licence
	case !strings.HasPrefix(p.URL, "https://upload.wikimedia.org/"):
		return "file URL not on upload.wikimedia.org"
	}
	return ""
}

// workers is how many downloads run at once.
const workers = 4

// prefetch downloads and checks, with a few workers, the file each
// character would take per script (its first candidate that passes
// precheck); collect then needs a download only where one of them failed.
func (b *build) prefetch(ctx context.Context, chars []string, cands map[string][]string) error {
	var todo []*page
	seen := map[string]bool{}
	for _, c := range chars {
		for _, s := range glyphforms.Scripts {
			for _, v := range cands[c] {
				p := b.pages[title(v, s)]
				if p == nil || !p.Exists || precheck(p) != "" {
					continue
				}
				if name := glyphforms.FileName(p.Of, p.Script); !seen[name] {
					seen[name] = true
					todo = append(todo, p)
				}
				break
			}
		}
	}
	b.logf("downloading %d drawings\n", len(todo))
	states := make([]*fileState, len(todo))
	next := make(chan int)
	var wg sync.WaitGroup
	var done atomic.Int64
	for range workers {
		wg.Go(func() {
			for i := range next {
				states[i] = b.check(ctx, todo[i])
				if n := done.Add(1); n%500 == 0 {
					b.logf("  %d of %d drawings\n", n, len(todo))
				}
			}
		})
	}
	for i := range todo {
		select {
		case next <- i:
		case <-ctx.Done():
		}
	}
	close(next)
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return err
	}
	for i, p := range todo {
		b.files[glyphforms.FileName(p.Of, p.Script)] = states[i]
	}
	return nil
}

func (b *build) logf(format string, args ...any) {
	b.logMu.Lock()
	defer b.logMu.Unlock()
	fmt.Fprintf(b.log, format, args...)
}

func sha1Hex(b []byte) string {
	h := sha1.Sum(b)
	return hex.EncodeToString(h[:])
}

// apiAnswer is the part of a formatversion=2 query answer the tool reads.
type apiAnswer struct {
	Error *struct {
		Code, Info string
	} `json:"error"`
	Query struct {
		Normalized []struct{ From, To string } `json:"normalized"`
		Redirects  []struct{ From, To string } `json:"redirects"`
		Pages      []struct {
			Title     string `json:"title"`
			Missing   bool   `json:"missing"`
			Invalid   bool   `json:"invalid"`
			ImageInfo []struct {
				URL         string `json:"url"`
				SHA1        string `json:"sha1"`
				Timestamp   string `json:"timestamp"`
				ExtMetadata map[string]struct {
					Value any `json:"value"`
				} `json:"extmetadata"`
			} `json:"imageinfo"`
		} `json:"pages"`
	} `json:"query"`
}

// query asks about one batch of titles and records a page for each.
func (b *build) query(ctx context.Context, titles []string) error {
	v := url.Values{
		"action": {"query"}, "format": {"json"}, "formatversion": {"2"}, "redirects": {"1"}, "maxlag": {"5"},
		"prop": {"imageinfo"}, "iiprop": {"url|sha1|timestamp|extmetadata"},
		"iiextmetadatafilter": {"LicenseShortName|Artist|Attribution"}, "titles": {strings.Join(titles, "|")},
	}
	var ans apiAnswer
	for attempt := 0; ; attempt++ {
		raw, err := b.get(ctx, b.cfg.api+"?"+v.Encode(), 32<<20)
		if err != nil {
			return err
		}
		ans = apiAnswer{}
		if err := json.Unmarshal(raw, &ans); err != nil {
			return fmt.Errorf("commons: %w", err)
		}
		if ans.Error == nil {
			break
		}
		if ans.Error.Code != "maxlag" || attempt == 5 {
			return fmt.Errorf("commons: %s: %s", ans.Error.Code, ans.Error.Info)
		}
		if err := sleep(ctx, 5*time.Second); err != nil {
			return err
		}
	}
	// A title reaches its page through normalisation and redirects.
	follow := map[string]string{}
	for _, n := range ans.Query.Normalized {
		follow[n.From] = n.To
	}
	for _, r := range ans.Query.Redirects {
		follow[r.From] = r.To
	}
	byTitle := map[string]int{}
	for i, p := range ans.Query.Pages {
		byTitle[p.Title] = i
	}
	for _, t := range titles {
		final := t
		for range 3 {
			next, ok := follow[final]
			if !ok {
				break
			}
			final = next
		}
		pg := &page{}
		b.pages[t] = pg
		m := titleRe.FindStringSubmatch(final)
		asked := titleRe.FindStringSubmatch(t)
		i, ok := byTitle[final]
		if m == nil || asked == nil || m[2] != asked[2] || !lexicon.IsHan(m[1]) || !ok {
			continue // a redirect outside the naming scheme, or to another script, is not followed
		}
		p := ans.Query.Pages[i]
		if p.Missing || p.Invalid || len(p.ImageInfo) == 0 {
			continue
		}
		ii := p.ImageInfo[0]
		ts, err := time.Parse(time.RFC3339, ii.Timestamp)
		if err != nil {
			continue
		}
		pg.Of, pg.Script, pg.Exists = m[1], m[2], true
		pg.URL, pg.SHA1, pg.Revised = ii.URL, strings.ToLower(ii.SHA1), ts.UTC().Format(time.RFC3339)
		pg.Licence = metaText(ii.ExtMetadata["LicenseShortName"].Value)
		pg.Author = author(metaText(ii.ExtMetadata["Attribution"].Value), metaText(ii.ExtMetadata["Artist"].Value), pg.Licence)
	}
	return nil
}

// maxAuthor is the longest credit a row may hold (glyphforms: 300 bytes).
const maxAuthor = 300

// cutBytes shortens s to at most limit bytes on a rune boundary, ending in
// "…" when it was cut.
func cutBytes(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	budget := limit - len("…")
	end := 0
	for i, r := range s {
		if i+utf8.RuneLen(r) > budget {
			break
		}
		end = i + utf8.RuneLen(r)
	}
	return strings.TrimSpace(s[:end]) + "…"
}

// anonymous is the credit of a public-domain drawing whose page names no
// author: the project that made it.
const anonymous = glyphforms.Anonymous

// author is the credit of a file: the attribution its page asks for (the
// Attribution field: CC BY asks for credit "in the manner specified"), else
// its Artist field, else for public domain and CC0 the project; a CC BY file
// without either has none (left out).
func author(attribution, artist, licence string) string {
	for _, credit := range []string{attribution, artist} {
		// Commons' "see the File history section below" placeholder names nobody.
		if glyphforms.IsBoilerplate(credit) {
			continue
		}
		if credit = cutBytes(credit, maxAuthor); credit != "" {
			return credit
		}
	}
	l := strings.ToLower(licence)
	if l == "public domain" || strings.HasPrefix(l, "cc0") {
		return anonymous
	}
	return ""
}

var (
	tagRe   = regexp.MustCompile(`<[^>]*>`)
	spaceRe = regexp.MustCompile(`\s+`)
)

// metaText turns an extmetadata value (HTML) into one line of plain text
// without control characters.
func metaText(v any) string {
	s, _ := v.(string)
	s = html.UnescapeString(tagRe.ReplaceAllString(s, " "))
	s = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) || (r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) {
			return ' '
		}
		return r
	}, s)
	return strings.TrimSpace(spaceRe.ReplaceAllString(s, " "))
}

// get fetches u with the tool's User-Agent, at the shared pace, retrying a
// 429 or 5xx answer with backoff.
func (b *build) get(ctx context.Context, u string, limit int64) ([]byte, error) {
	var wait time.Duration
	for attempt := 0; ; attempt++ {
		if err := sleep(ctx, wait); err != nil {
			return nil, err
		}
		if err := b.pace(ctx); err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", b.cfg.agent)
		res, err := b.cfg.client.Do(req)
		if err != nil {
			if attempt < 4 {
				wait = time.Duration(attempt+1) * 5 * time.Second
				continue
			}
			return nil, err
		}
		body, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
		res.Body.Close()
		switch {
		case err != nil:
			return nil, err
		case res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500:
			if attempt < 4 {
				wait = time.Duration(attempt+1) * 10 * time.Second
				continue
			}
			return nil, fmt.Errorf("%s: %s", u, res.Status)
		case res.StatusCode != http.StatusOK:
			return nil, fmt.Errorf("%s: %s", u, res.Status)
		case int64(len(body)) > limit:
			return nil, fmt.Errorf("%s: larger than %d bytes", u, limit)
		}
		return body, nil
	}
}

// pace waits until the configured delay has passed since the previous
// request of any worker, so the workers together keep the rate of one
// request per delay; they overlap only in waiting for answers.
func (b *build) pace(ctx context.Context) error {
	b.paceMu.Lock()
	next := b.last.Add(b.cfg.delay)
	now := time.Now()
	if next.Before(now) {
		next = now
	}
	b.last = next
	b.paceMu.Unlock()
	return sleep(ctx, time.Until(next))
}

func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

var errNoSVG = errors.New("no <svg> root")
