package readnext

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"qinqin/internal/courses"
	"qinqin/internal/freq"
	"qinqin/internal/lemma"
	"qinqin/internal/levels"
	"qinqin/internal/lexicon"
	"qinqin/internal/library"
	"qinqin/internal/library/sources/graded"
	"qinqin/internal/segment"
)

const (
	// MaxSampleRunes is how much of a chapter is counted: whole paragraphs until this many code points, the one
	// crossing it included.
	MaxSampleRunes = 20000
	// MaxPieceRunes is the longest text segmented at once: a longer paragraph is cut after sentence punctuation,
	// as the reader's chunks are (apps/web/src/lib/features/reader/annotations.ts).
	MaxPieceRunes = 4000
	// DefaultBudget is how long one request counts texts that are not counted yet.
	DefaultBudget = 2 * time.Second
	// RetryAfterSeconds is when the client asks again while something is pending.
	RetryAfterSeconds = 2
	// tallyFormat is the version of a book's tally file.
	tallyFormat = 1
)

// Segmenter segments a text (segment.Service).
type Segmenter interface {
	Segment(ctx context.Context, language, text string) ([]segment.Match, error)
}

// Memory keeps the tallies of the texts every user shares (graded readers, course texts) and lets one text be
// counted at a time on this server. The zero value is ready to use; one per server.
type Memory struct {
	mu      sync.Mutex
	entries map[string]memEntry
	// counting is held while a text is segmented: a request that cannot take it counts nothing more.
	counting sync.Mutex
}

type memEntry struct {
	fp      string
	tally   Tally
	sampled bool
}

func (m *Memory) get(key, fp string) (memEntry, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.entries[key]
	return e, ok && e.fp == fp
}

func (m *Memory) put(key string, e memEntry) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.entries == nil {
		m.entries = map[string]memEntry{}
	}
	m.entries[key] = e
}

// Service answers POST /api/library/read-next.
type Service struct {
	DB      *sql.DB
	Books   library.Store
	Segment Segmenter
	Memory  *Memory
	// Build identifies the server binary (its segmenter's rules are code): part of the fingerprint.
	Build string
	// Budget is how long a request counts; DefaultBudget when 0.
	Budget time.Duration
	// Now is the clock; time.Now when nil.
	Now func() time.Time
	// Graded lists the graded reader files; graded.Files when nil.
	Graded func() ([]graded.File, error)
}

func (s Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Fingerprint identifies everything the segmenter reads for language: the lexicon, the language's frequency packs,
// its word level lists, its lemma rules and the server build. A tally counted under another fingerprint is counted
// again.
func (s Service) Fingerprint(ctx context.Context, language string) (string, error) {
	lex, err := lexicon.Store{DB: s.DB}.CharactersVersion(ctx)
	if err != nil {
		return "", err
	}
	parts := []string{"build:" + s.Build, "lexicon:" + lex}
	packs, err := freq.Store{DB: s.DB}.Packs(ctx)
	if err != nil {
		return "", fmt.Errorf("readnext: frequency packs: %w", err)
	}
	for _, p := range packs {
		if p.Language == language {
			parts = append(parts, fmt.Sprintf("frequency:%d:%d:%s", p.ID, p.Ord, p.ContentHash))
		}
	}
	words, err := levels.LanguageWordsVersion(ctx, s.DB, language)
	if err != nil {
		return "", err
	}
	parts = append(parts, "levels:"+words)
	if t := lemma.For(language); t != nil {
		parts = append(parts, "lemma:"+t.Language+":"+t.Version)
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\n")))
	return hex.EncodeToString(sum[:12]), nil
}

// job is a candidate that may still need counting.
type job struct {
	cand    Candidate
	counted bool
	tally   Tally
	// count counts the candidate's text, or as much of it as it can before stop says so, and keeps what it counted
	// (the cache of its kind): the tally, whether the text was sampled, and whether the count is complete.
	count func(ctx context.Context, stop func() bool) (t Tally, sampled, complete bool, err error)
}

// Suggest answers a workspace of the user: its candidates' figures against known. A workspace that is not the
// user's is library.ErrWorkspaceNotFound.
func (s Service) Suggest(ctx context.Context, userID, workspaceID int64, known Known) (Answer, error) {
	language, err := s.Books.WorkspaceLanguage(ctx, userID, workspaceID)
	if err != nil {
		return Answer{}, err
	}
	fp, err := s.Fingerprint(ctx, language)
	if err != nil {
		return Answer{}, err
	}
	books, err := s.Books.List(ctx, userID, workspaceID)
	if err != nil {
		return Answer{}, err
	}
	gradedJobs, err := s.gradedJobs(language, fp, books)
	if err != nil {
		return Answer{}, err
	}
	courseJobs, err := s.courseJobs(ctx, language, fp)
	if err != nil {
		return Answer{}, err
	}
	bookJobs := s.bookJobs(language, fp, userID, books)

	// The shared, short texts are counted first; then the books.
	jobs := append(append(gradedJobs, courseJobs...), bookJobs...)
	budget := s.Budget
	if budget == 0 {
		budget = DefaultBudget
	}
	deadline := s.now().Add(budget)
	stop := func() bool { return s.now().After(deadline) }
	ans := Answer{Candidates: []Candidate{}}
	for i := range jobs {
		j := &jobs[i]
		if !j.counted {
			if stop() || !s.Memory.counting.TryLock() {
				ans.Pending++
				continue
			}
			t, sampled, complete, err := j.count(ctx, stop)
			s.Memory.counting.Unlock()
			if err != nil {
				if ctx.Err() != nil {
					return Answer{}, ctx.Err()
				}
				log.Printf("readnext: %s: %v", j.cand.Key, err)
				continue
			}
			if !complete {
				// A long chapter counted in part: the rest next time, from where this request stopped.
				ans.Pending++
				continue
			}
			j.tally, j.cand.Sampled, j.counted = t, sampled, true
		}
		j.cand.Figures = FiguresOf(j.tally, known)
		if j.cand.Tokens > 0 {
			ans.Candidates = append(ans.Candidates, j.cand)
		}
	}
	if ans.Pending > 0 {
		ans.RetryAfter = RetryAfterSeconds
	}
	// Candidates are listed graded, course, book while counting; the answer lists books first (README).
	ordered := make([]Candidate, 0, len(ans.Candidates))
	for _, kind := range []string{KindBook, KindGraded, KindCourse} {
		for _, c := range ans.Candidates {
			if c.Kind == kind {
				ordered = append(ordered, c)
			}
		}
	}
	ans.Candidates = ordered
	return ans, nil
}

// sample is the part of a chapter that is counted: whole paragraphs until MaxSampleRunes code points, the one
// crossing the limit included; sampled says that paragraphs were left out.
func sample(paragraphs []string) (taken []string, sampled bool) {
	total := 0
	for i, p := range paragraphs {
		if total >= MaxSampleRunes {
			return paragraphs[:i], true
		}
		total += utf8.RuneCountInString(p)
	}
	return paragraphs, false
}

// countFrom tallies paragraphs[from:] (long ones cut into pieces), one paragraph at a time, until they are done or,
// once it counted one, stop says so; it answers the tally of what it counted and the next paragraph to count.
func (s Service) countFrom(ctx context.Context, language string, paragraphs, names []string, from int, stop func() bool) (Tally, int, error) {
	var t Tally
	i := from
	for ; i < len(paragraphs); i++ {
		if i > from && stop() {
			break
		}
		pieces := cut(paragraphs[i], MaxPieceRunes)
		matches := make([][]segment.Match, len(pieces))
		for k, piece := range pieces {
			if strings.TrimSpace(piece) == "" {
				continue
			}
			ms, err := s.Segment.Segment(ctx, language, piece)
			if err != nil {
				return Tally{}, 0, err
			}
			matches[k] = ms
		}
		t = Merge(t, Count(language, pieces, matches, names))
	}
	return t, i, nil
}

// countText counts a whole short text (graded readers, course texts: never cut short).
func (s Service) countText(ctx context.Context, language string, paragraphs, names []string) (Tally, bool, error) {
	taken, sampled := sample(paragraphs)
	t, _, err := s.countFrom(ctx, language, taken, names, 0, func() bool { return false })
	return t, sampled, err
}

// cut splits a paragraph longer than max code points after sentence punctuation, else at max.
func cut(p string, max int) []string {
	runes := []rune(p)
	if len(runes) <= max {
		return []string{p}
	}
	var sentences [][]rune
	start := 0
	for i, r := range runes {
		if strings.ContainsRune("。！？!?", r) {
			sentences = append(sentences, runes[start:i+1])
			start = i + 1
		}
	}
	if start < len(runes) {
		sentences = append(sentences, runes[start:])
	}
	var out []string
	var acc []rune
	flush := func() {
		if len(acc) > 0 {
			out = append(out, string(acc))
			acc = nil
		}
	}
	for _, sentence := range sentences {
		if len(acc)+len(sentence) > max {
			flush()
		}
		if len(sentence) > max {
			for i := 0; i < len(sentence); i += max {
				acc = append([]rune(nil), sentence[i:min(i+max, len(sentence))]...)
				flush()
			}
			continue
		}
		acc = append(acc, sentence...)
	}
	flush()
	return out
}

func (s Service) gradedJobs(language, fp string, books []library.Book) ([]job, error) {
	files := s.Graded
	if files == nil {
		files = graded.Files
	}
	all, err := files()
	if err != nil {
		return nil, fmt.Errorf("readnext: graded readers: %w", err)
	}
	inLibrary := map[string]library.Book{}
	for _, b := range books {
		if b.Source == graded.SourceID && b.ID > inLibrary[b.SourceID].ID {
			inLibrary[b.SourceID] = b
		}
	}
	var out []job
	for _, f := range all {
		if f.Language != language {
			continue
		}
		for _, t := range f.Texts {
			ref := &GradedRef{ID: t.ID, Level: t.Level, LevelName: f.Levels[t.Level]}
			parts := t.Parts()
			if b, ok := inLibrary[t.ID]; ok {
				id := b.ID
				ref.BookID = &id
				// A story is counted from the chapter its book is at, which is also where it opens.
				if c, _, ok := position(b.Position); ok {
					ref.Chapter = min(c, len(parts)-1)
				}
			}
			var paragraphs []string
			for _, p := range parts[ref.Chapter:] {
				paragraphs = append(paragraphs, p.Paragraphs...)
			}
			key := "graded:" + t.ID
			memKey := key + ":" + strconv.Itoa(ref.Chapter)
			j := job{cand: Candidate{Key: key, Kind: KindGraded, Language: language, Title: t.Title, Graded: ref}}
			if e, ok := s.Memory.get(memKey, fp); ok {
				j.counted, j.tally, j.cand.Sampled = true, e.tally, e.sampled
			}
			j.count = func(ctx context.Context, _ func() bool) (Tally, bool, bool, error) {
				tally, sampled, err := s.countText(ctx, language, paragraphs, t.Names)
				if err == nil {
					s.Memory.put(memKey, memEntry{fp: fp, tally: tally, sampled: sampled})
				}
				return tally, sampled, err == nil, err
			}
			out = append(out, j)
		}
	}
	return out, nil
}

func (s Service) courseJobs(ctx context.Context, language, fp string) ([]job, error) {
	texts, err := courses.ReadingTexts(ctx, s.DB, language)
	if err != nil {
		return nil, err
	}
	var out []job
	for _, t := range texts {
		key := "course:" + t.Course + ":" + t.Unit
		entryFP := fp + ":" + t.Hash
		j := job{cand: Candidate{Key: key, Kind: KindCourse, Language: language, Title: t.Title,
			Course: &CourseRef{ID: t.Course, Unit: t.Unit, UnitTitle: t.UnitTitle}}}
		if e, ok := s.Memory.get(key, entryFP); ok {
			j.counted, j.tally, j.cand.Sampled = true, e.tally, e.sampled
		}
		body := t.Body
		j.count = func(ctx context.Context, _ func() bool) (Tally, bool, bool, error) {
			var paragraphs []string
			for _, line := range strings.Split(body, "\n") {
				if strings.TrimSpace(line) != "" {
					paragraphs = append(paragraphs, line)
				}
			}
			tally, sampled, err := s.countText(ctx, language, paragraphs, nil)
			if err == nil {
				s.Memory.put(key, memEntry{fp: entryFP, tally: tally, sampled: sampled})
			}
			return tally, sampled, err == nil, err
		}
		out = append(out, j)
	}
	return out, nil
}

// tallyFile is a book's derived tally file (library.DerivedTally).
type tallyFile struct {
	Format int `json:"format"`
	// Created is the book's creation stamp: a file of another book with a reused id is ignored.
	Created  string                  `json:"created"`
	Chapters map[string]chapterTally `json:"chapters"`
}

type chapterTally struct {
	Paragraphs int    `json:"paragraphs"`
	Title      string `json:"title"`
	// FP is the fingerprint the tally was counted under; "" when only the chapter's shape is known.
	FP      string `json:"fp"`
	Sampled bool   `json:"sampled"`
	// Done is how many paragraphs of the sample are counted; Complete: all of them (the tally is the chapter's).
	Done     int  `json:"done"`
	Complete bool `json:"complete"`
	Tokens   int  `json:"tokens"`
	// Types are the tally's entries and counts, flat: entry, count, entry, count, … (a plain array decodes fast).
	Types []int64 `json:"types"`
}

func (ct chapterTally) tally() Tally {
	t := Tally{Tokens: ct.Tokens, Types: make([]TypeCount, 0, len(ct.Types)/2)}
	for i := 0; i+1 < len(ct.Types); i += 2 {
		t.Types = append(t.Types, TypeCount{Entry: ct.Types[i], Count: int(ct.Types[i+1])})
	}
	return t
}

func flat(t Tally) []int64 {
	out := make([]int64, 0, 2*len(t.Types))
	for _, tc := range t.Types {
		out = append(out, tc.Entry, int64(tc.Count))
	}
	return out
}

func (s Service) readTallyFile(userID int64, b library.Book) tallyFile {
	created := b.CreatedAt.UTC().Format(time.RFC3339)
	empty := tallyFile{Format: tallyFormat, Created: created, Chapters: map[string]chapterTally{}}
	raw, err := s.Books.ReadDerived(userID, b.ID, library.DerivedTally)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("readnext: tally of book %d: %v", b.ID, err)
		}
		return empty
	}
	var f tallyFile
	if json.Unmarshal(raw, &f) != nil || f.Format != tallyFormat || f.Created != created || f.Chapters == nil {
		return empty
	}
	return f
}

// writeTallyFile keeps a book's tally file; a failure is logged (the tally is counted again next time).
func (s Service) writeTallyFile(userID, bookID int64, f tallyFile) {
	raw, err := json.Marshal(f)
	if err == nil {
		err = s.Books.WriteDerived(userID, bookID, library.DerivedTally, raw)
	}
	if err != nil && !errors.Is(err, library.ErrNotFound) { // deleted while counting: nothing to keep
		log.Printf("readnext: keep the tally of book %d: %v", bookID, err)
	}
}

// position reads a stored "<chapter>:<paragraph>" (apps/web/src/lib/features/reader/position.ts); ok false when
// malformed.
func position(s string) (chapter, paragraph int, ok bool) {
	a, b, found := strings.Cut(s, ":")
	if !found || a == "" || b == "" || strings.ContainsAny(a+b, "+-") {
		return 0, 0, false
	}
	c, err1 := strconv.Atoi(a)
	p, err2 := strconv.Atoi(b)
	return c, p, err1 == nil && err2 == nil
}

// bookJobs: one job per library book (not a graded reader) with a next chapter.
func (s Service) bookJobs(language, fp string, userID int64, books []library.Book) []job {
	var out []job
	for _, b := range books {
		// A linked copy of a shared book (#322) has no file of its own to count.
		if b.Source == graded.SourceID || b.Source == library.SourceShared || b.ChapterCount == 0 {
			continue
		}
		file := s.readTallyFile(userID, b)
		// The chapters are read at most once a request, and only when the file does not know enough.
		var chapters []library.Chapter
		var readErr error
		dirty := false
		load := func() ([]library.Chapter, error) {
			if chapters == nil && readErr == nil {
				chapters, readErr = s.Books.Chapters(userID, b.ID)
			}
			return chapters, readErr
		}
		shape := func(n int) (int, string, error) {
			if ct, ok := file.Chapters[strconv.Itoa(n)]; ok {
				return ct.Paragraphs, ct.Title, nil
			}
			cs, err := load()
			if err != nil {
				return 0, "", err
			}
			if n >= len(cs) {
				return 0, "", library.ErrNotFound
			}
			// Kept, so the next request need not read the book for it.
			file.Chapters[strconv.Itoa(n)] = chapterTally{Paragraphs: len(cs[n].Paragraphs), Title: cs[n].Title}
			dirty = true
			return len(cs[n].Paragraphs), cs[n].Title, nil
		}
		chapter := 0
		if c, p, ok := position(b.Position); ok {
			chapter = min(c, b.ChapterCount-1)
			n, _, err := shape(chapter)
			if err != nil {
				log.Printf("readnext: book %d: %v", b.ID, err)
				continue
			}
			if p >= n-1 {
				chapter++
			}
		}
		if chapter >= b.ChapterCount {
			continue // read to the end
		}
		n, title, err := shape(chapter)
		if err != nil {
			log.Printf("readnext: book %d: %v", b.ID, err)
			continue
		}
		if dirty {
			s.writeTallyFile(userID, b.ID, file)
		}
		key := fmt.Sprintf("book:%d:%d", b.ID, chapter)
		j := job{cand: Candidate{Key: key, Kind: KindBook, Language: language, Title: b.Title,
			Book: &BookRef{ID: b.ID, Chapter: chapter, Chapters: b.ChapterCount, ChapterTitle: title}}}
		if ct, ok := file.Chapters[strconv.Itoa(chapter)]; ok && ct.FP == fp && ct.Complete {
			j.counted, j.tally, j.cand.Sampled = true, ct.tally(), ct.Sampled
		}
		ch := chapter
		j.count = func(ctx context.Context, stop func() bool) (Tally, bool, bool, error) {
			cs, err := load()
			if err != nil {
				return Tally{}, false, false, err
			}
			if ch >= len(cs) {
				return Tally{}, false, false, library.ErrNotFound
			}
			paragraphs := make([]string, len(cs[ch].Paragraphs))
			for i, p := range cs[ch].Paragraphs {
				var sb strings.Builder
				for _, run := range p {
					sb.WriteString(run.Text)
				}
				paragraphs[i] = sb.String()
			}
			taken, sampled := sample(paragraphs)
			// Resume a count an earlier request cut short under the same fingerprint.
			var base Tally
			from := 0
			if ct, ok := file.Chapters[strconv.Itoa(ch)]; ok && ct.FP == fp && !ct.Complete && ct.Done <= len(taken) {
				base, from = ct.tally(), ct.Done
			}
			part, next, err := s.countFrom(ctx, language, taken, nil, from, stop)
			if err != nil {
				return Tally{}, false, false, err
			}
			tally := Merge(base, part)
			complete := next >= len(taken)
			file.Chapters[strconv.Itoa(ch)] = chapterTally{Paragraphs: n, Title: title, FP: fp, Sampled: sampled, Done: next,
				Complete: complete, Tokens: tally.Tokens, Types: flat(tally)}
			s.writeTallyFile(userID, b.ID, file)
			return tally, sampled, complete, nil
		}
		out = append(out, j)
	}
	return out
}
