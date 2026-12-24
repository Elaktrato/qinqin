package offlinedict

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"

	"qinqin/internal/datapkg"
	"qinqin/internal/pack"
)

// Chunk is one chunk of a file as the catalogue lists it.
type Chunk struct {
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

// Source is a stroke pack a stroke file was built from (its credit).
type Source struct {
	PackID      string `json:"packId"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	License     string `json:"license"`
	Attribution string `json:"attribution"`
	Notice      string `json:"notice"`
}

// built is a file written into a temporary directory.
type built struct {
	dir         string
	contentHash string
	chunks      []Chunk
	bytes       int64
	items       int
	sources     []Source
	// deviceBytes estimates the space the file takes in the device database (devicesize.go); 0: no estimate.
	deviceBytes int64
}

// countWriter counts and hashes what reaches the chunk file.
type countWriter struct {
	w   io.Writer
	sum hash.Hash
	n   int64
}

func (c *countWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.sum.Write(p[:n])
	c.n += int64(n)
	return n, err
}

// chunkWriter cuts the line stream into gzip files of about target compressed bytes, never inside a line, and
// takes the content hash over every line.
//
// It runs in three stages, so a build uses three cores instead of one (a large dictionary took about 12 s, a
// server with every language some 10 minutes for all its files): the caller's goroutine encodes and hashes the
// lines (line), a packer goroutine compresses them and cuts the chunks, and an estimator goroutine takes the device
// estimate. Lines travel in batches, in order, and each stage keeps the order, so the files, the chunks and the
// estimate are byte for byte what one goroutine makes. The goroutines start with the first full batch; finish (or
// abort) ends them.
type chunkWriter struct {
	dir    string
	target int64
	hasher *datapkg.ContentHasher
	enc    *json.Encoder
	buf    bytes.Buffer // the last line encoded
	device *deviceEstimate

	// The batch being filled: the lines' bytes and where each ends.
	batch lineBatch
	// work feeds the packer; nil until the first batch is sent. done closes when the packer and the estimator have
	// ended; failed is set when the packer could not write, after its err (line then answers it, and the packer
	// drains the rest).
	work   chan lineBatch
	done   chan struct{}
	failed atomic.Bool
	packer packer
	// estimateErr is a panic of the device estimate, which fails the build like a packing error; the estimator
	// writes it, the others read it after done.
	estimateErr error
}

// lineBatch is a run of lines in order: data holds them, ends[i] is where line i ends. chunk and index, set by the
// packer, are the chunk each line went into and its place in that chunk.
type lineBatch struct {
	data         []byte
	ends         []int
	chunk, index []int
}

// batchBytes is the size of the line batches the stages pass on.
const batchBytes = 64 << 10

// packer is the compressing stage: it owns the open chunk.
type packer struct {
	dir    string
	target int64
	chunks []Chunk
	f      *os.File
	cw     *countWriter
	gz     *gzip.Writer
	lineN  int // the lines of the open chunk so far
	// pending counts the uncompressed bytes since the last flush: deflate holds its output back, so the writer
	// flushes every quarter target of input and then reads the compressed size (at most one flush past the target).
	pending int64
	err     error
}

func newChunkWriter(dir string, sub subject, target int64) *chunkWriter {
	c := &chunkWriter{dir: dir, target: target, hasher: datapkg.NewContentHasher("qinqin-offline", sub.formatType(), FormatVersion),
		device: newDeviceEstimate(sub), packer: packer{dir: dir, target: target}}
	c.enc = json.NewEncoder(&c.buf)
	c.enc.SetEscapeHTML(false)
	return c
}

// line writes one JSON array line.
func (c *chunkWriter) line(v ...any) error {
	if c.failed.Load() {
		return c.packer.err // set before failed
	}
	c.buf.Reset()
	if err := c.enc.Encode(v); err != nil { // Encode ends the line with \n
		return err
	}
	if _, err := c.hasher.Write(c.buf.Bytes()); err != nil {
		return err
	}
	c.batch.data = append(c.batch.data, c.buf.Bytes()...)
	c.batch.ends = append(c.batch.ends, len(c.batch.data))
	if len(c.batch.data) >= batchBytes {
		c.send()
	}
	return nil
}

// send passes the filled batch to the packer, starting the stages on the first one.
func (c *chunkWriter) send() {
	if c.work == nil {
		c.work, c.done = make(chan lineBatch, 4), make(chan struct{})
		estimates := make(chan lineBatch, 4)
		estimated := make(chan struct{})
		go func() {
			defer close(estimated)
			for b := range estimates {
				if c.estimateErr == nil {
					c.estimateErr = c.estimate(b)
				}
			}
		}()
		go func() {
			defer close(c.done)
			defer func() { <-estimated }()
			defer close(estimates)
			for b := range c.work {
				if c.packer.err != nil {
					continue // drained: line answers the error
				}
				if err := c.packer.packSafe(&b); err != nil {
					c.packer.err = err
					c.failed.Store(true)
					continue
				}
				estimates <- b
			}
		}()
	}
	c.work <- c.batch
	c.batch = lineBatch{}
}

// wait sends what is left, ends the stages and answers the first error of a stage.
func (c *chunkWriter) wait() error {
	c.stop()
	if c.packer.err != nil {
		return c.packer.err
	}
	return c.estimateErr
}

// estimate adds the batch's lines to the device estimate. It runs on the estimator goroutine, outside the
// recover of the build's caller, so a panic comes back as an error.
func (c *chunkWriter) estimate(b lineBatch) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("offline: device estimate: %v", r)
		}
	}()
	start := 0
	for i, end := range b.ends {
		c.device.add(b.data[start:end], b.chunk[i], b.index[i])
		start = end
	}
	return nil
}

// packSafe is pack on the packer goroutine, outside the recover of the build's caller: a panic comes back as an
// error.
func (p *packer) packSafe(b *lineBatch) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("offline: packing a chunk: %v", r)
			// The open chunk may be half-written: drop it without its gzip writer, so nothing touches it again.
			if p.f != nil {
				_ = p.f.Close() // the build fails with err
			}
			p.f, p.cw, p.gz = nil, nil, nil
		}
	}()
	return p.pack(b)
}

// stop sends what is left and ends the stages.
func (c *chunkWriter) stop() {
	if len(c.batch.ends) > 0 {
		c.send()
	}
	if c.work == nil {
		return
	}
	close(c.work)
	<-c.done
	c.work = nil
}

// abort ends the stages after a failed build and closes the open chunk; the directory is removed by the caller.
func (c *chunkWriter) abort() {
	c.batch = lineBatch{}
	c.stop()
	_ = c.packer.close() // the build already failed; its error is the one reported
}

// pack compresses the batch's lines into the chunks, recording for each the chunk and place it took.
func (p *packer) pack(b *lineBatch) error {
	b.chunk, b.index = make([]int, len(b.ends)), make([]int, len(b.ends))
	start := 0
	for i, end := range b.ends {
		line := b.data[start:end]
		start = end
		if p.f == nil {
			if err := p.open(); err != nil {
				return err
			}
		}
		if _, err := p.gz.Write(line); err != nil {
			return err
		}
		b.chunk[i], b.index[i] = len(p.chunks), p.lineN
		p.lineN++
		p.pending += int64(len(line))
		if p.pending < max(p.target/4, 1) {
			continue
		}
		p.pending = 0
		if err := p.gz.Flush(); err != nil {
			return err
		}
		if p.cw.n >= p.target {
			if err := p.close(); err != nil {
				return err
			}
		}
	}
	return nil
}

// open starts the next chunk.
func (p *packer) open() error {
	f, err := os.Create(filepath.Join(p.dir, chunkName(len(p.chunks))))
	if err != nil {
		return err
	}
	p.f = f
	p.cw = &countWriter{w: f, sum: sha256.New()}
	gz, err := gzip.NewWriterLevel(p.cw, gzip.BestCompression)
	if err != nil {
		return err
	}
	p.gz = gz
	return nil
}

// close ends the open chunk, if any.
func (p *packer) close() error {
	if p.f == nil {
		return nil
	}
	err := p.gz.Close()
	if serr := p.f.Sync(); err == nil {
		err = serr
	}
	if cerr := p.f.Close(); err == nil {
		err = cerr
	}
	p.chunks = append(p.chunks, Chunk{SHA256: hex.EncodeToString(p.cw.sum.Sum(nil)), Bytes: p.cw.n})
	p.f, p.cw, p.gz, p.pending, p.lineN = nil, nil, nil, 0, 0
	return err
}

// finish ends the file. A file without lines still has one chunk (an empty gzip member), so every ready file
// has chunks and a client handles an empty dictionary like any other. The device estimate is complete after it.
func (c *chunkWriter) finish() (string, []Chunk, int64, error) {
	if err := c.wait(); err != nil {
		c.packer.close()
		return "", nil, 0, err
	}
	p := &c.packer
	if p.f == nil && len(p.chunks) == 0 {
		if err := p.open(); err != nil {
			return "", nil, 0, err
		}
	}
	if err := p.close(); err != nil {
		return "", nil, 0, err
	}
	sum, err := c.hasher.Sum()
	var total int64
	for _, ch := range p.chunks {
		total += ch.Bytes
	}
	return sum, p.chunks, total, err
}

// jsonList decodes a stored JSON list column (flags, pos, tags, glosses, xrefs) into its canonical form; an empty
// column is the empty list.
func jsonList(raw string) ([]any, error) {
	out := []any{}
	if strings.TrimSpace(raw) == "" {
		return out, nil
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = []any{}
	}
	return out, nil
}

// batch is how many entries a dictionary build reads per query round.
const batch = 500

// entryRow is one entry of a batch with its children, as the "e", "s" and "l" lines carry them.
type entryRow struct {
	id       int64
	kind     string
	pri      int
	uk       bool
	attrs    map[string]string
	forms    [][]any
	readings [][]any
	senses   [][]any
	links    [][]any
}

// writeDictionary streams the lines of dictionary id (docs/contracts/offline/chunks.json): every live entry with a
// live sense of the dictionary, in id order, each followed by its senses of this dictionary and its links. A link's
// target is a live entry that is not a headword of a group or personal dictionary, unless it is one of this
// dictionary's own entries.
func writeDictionary(ctx context.Context, tx *sql.Tx, id int64, w *chunkWriter) (int, error) {
	rows, err := tx.QueryContext(ctx, `SELECT DISTINCT s.entry_id FROM senses s JOIN entries e ON e.id = s.entry_id
		WHERE s.dictionary_id = ? AND s.deleted_at IS NULL AND e.deleted_at IS NULL ORDER BY s.entry_id`, id)
	if err != nil {
		return 0, err
	}
	var ids []any
	for rows.Next() {
		var e int64
		if err := rows.Scan(&e); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	for start := 0; start < len(ids); start += batch {
		part := ids[start:min(start+batch, len(ids))]
		list, err := readBatch(ctx, tx, id, part)
		if err != nil {
			return 0, err
		}
		for _, e := range list {
			if err := w.line("e", e.id, e.kind, e.pri, e.uk, e.attrs, e.forms, e.readings); err != nil {
				return 0, err
			}
			for _, s := range e.senses {
				if err := w.line(append([]any{"s", e.id}, s...)...); err != nil {
					return 0, err
				}
			}
			for _, l := range e.links {
				if err := w.line(append([]any{"l", e.id}, l...)...); err != nil {
					return 0, err
				}
			}
		}
		if err := ctx.Err(); err != nil {
			return 0, err
		}
	}
	return len(ids), nil
}

func readBatch(ctx context.Context, tx *sql.Tx, dict int64, ids []any) ([]*entryRow, error) {
	in := pack.Placeholders(len(ids))
	byID := map[int64]*entryRow{}
	var order []*entryRow
	each := func(query string, args []any, scan func(*sql.Rows) error) error {
		rows, err := tx.QueryContext(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			if err := scan(rows); err != nil {
				return err
			}
		}
		return rows.Err()
	}
	err := each(`SELECT id, kind, pri, uk, attrs FROM entries WHERE id IN (`+in+`) AND deleted_at IS NULL ORDER BY id`, ids, func(rows *sql.Rows) error {
		var (
			e     entryRow
			attrs string
		)
		if err := rows.Scan(&e.id, &e.kind, &e.pri, &e.uk, &attrs); err != nil {
			return err
		}
		e.attrs = map[string]string{}
		if strings.TrimSpace(attrs) != "" {
			if err := json.Unmarshal([]byte(attrs), &e.attrs); err != nil {
				return fmt.Errorf("attrs of entry %d: %w", e.id, err)
			}
			if e.attrs == nil {
				e.attrs = map[string]string{}
			}
		}
		e.forms, e.readings, e.senses, e.links = [][]any{}, [][]any{}, [][]any{}, [][]any{}
		byID[e.id] = &e
		order = append(order, &e)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("offlinedict: entries: %w", err)
	}
	err = each(`SELECT entry_id, text, flags, pri FROM forms WHERE entry_id IN (`+in+`) AND deleted_at IS NULL ORDER BY entry_id, ord, id`, ids, func(rows *sql.Rows) error {
		var (
			eid         int64
			text, flags string
			pri         int
		)
		if err := rows.Scan(&eid, &text, &flags, &pri); err != nil {
			return err
		}
		fl, err := jsonList(flags)
		if err != nil {
			return fmt.Errorf("flags of a form of entry %d: %w", eid, err)
		}
		if e := byID[eid]; e != nil {
			e.forms = append(e.forms, []any{text, fl, pri})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("offlinedict: forms: %w", err)
	}
	err = each(`SELECT entry_id, type, value, plain, flags, pri FROM readings WHERE entry_id IN (`+in+`) AND deleted_at IS NULL ORDER BY entry_id, ord, id`, ids, func(rows *sql.Rows) error {
		var (
			eid                      int64
			typ, value, plain, flags string
			pri                      int
		)
		if err := rows.Scan(&eid, &typ, &value, &plain, &flags, &pri); err != nil {
			return err
		}
		fl, err := jsonList(flags)
		if err != nil {
			return fmt.Errorf("flags of a reading of entry %d: %w", eid, err)
		}
		if e := byID[eid]; e != nil {
			e.readings = append(e.readings, []any{typ, value, plain, fl, pri})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("offlinedict: readings: %w", err)
	}
	args := append([]any{dict}, ids...)
	err = each(`SELECT entry_id, ord, pos, tags, glosses, xrefs, rich FROM senses WHERE dictionary_id = ? AND entry_id IN (`+in+`) AND deleted_at IS NULL
		ORDER BY entry_id, ord, id`, args, func(rows *sql.Rows) error {
		var (
			eid                             int64
			ord                             int
			pos, tags, glosses, xrefs, rich string
		)
		if err := rows.Scan(&eid, &ord, &pos, &tags, &glosses, &xrefs, &rich); err != nil {
			return err
		}
		line := []any{ord}
		for _, raw := range []string{pos, tags, glosses, xrefs} {
			l, err := jsonList(raw)
			if err != nil {
				return fmt.Errorf("a sense of entry %d: %w", eid, err)
			}
			line = append(line, l)
		}
		if e := byID[eid]; e != nil {
			e.senses = append(e.senses, append(line, rich))
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("offlinedict: senses: %w", err)
	}
	err = each(`SELECT l.from_id, l.to_id, l.type FROM entry_links l JOIN entries b ON b.id = l.to_id
		WHERE l.from_id IN (`+in+`) AND l.deleted_at IS NULL AND b.deleted_at IS NULL
		  AND (b.ext_key NOT LIKE '`+pack.ScopedKeyPrefix+`%' OR EXISTS (SELECT 1 FROM senses s2 WHERE s2.entry_id = b.id AND s2.dictionary_id = ? AND s2.deleted_at IS NULL))
		ORDER BY l.from_id, l.to_id, l.type`, append(slices.Clone(ids), dict), func(rows *sql.Rows) error {
		var (
			from, to int64
			typ      string
		)
		if err := rows.Scan(&from, &to, &typ); err != nil {
			return err
		}
		if e := byID[from]; e != nil {
			e.links = append(e.links, []any{to, typ})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("offlinedict: links: %w", err)
	}
	return order, nil
}

// writeStrokes streams the stroke lines of a language: every character of the written forms of the language's
// server dictionaries that a live stroke pack has, in code point order, from the pack GET /hanzi/ would serve it from
// for that language (strokes.LookupFor: a pack listing the language first, the one with the fewest languages, then
// the registration order; a character only another pack has comes from that pack). It returns the packs used.
func writeStrokes(ctx context.Context, tx *sql.Tx, lang string, w *chunkWriter) (int, []Source, error) {
	rows, err := tx.QueryContext(ctx, `SELECT DISTINCT f.text FROM forms f JOIN entries e ON e.id = f.entry_id
		WHERE e.language = ? AND e.deleted_at IS NULL AND f.deleted_at IS NULL AND e.ext_key NOT LIKE '`+pack.ScopedKeyPrefix+`%'
		  AND EXISTS (SELECT 1 FROM senses s JOIN dictionaries d ON d.id = s.dictionary_id
		              WHERE s.entry_id = e.id AND s.deleted_at IS NULL AND d.deleted_at IS NULL AND d.scope = '`+pack.ScopeServer+`')`, lang)
	if err != nil {
		return 0, nil, err
	}
	want := map[string]bool{}
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			rows.Close()
			return 0, nil, err
		}
		for _, r := range text {
			want[string(r)] = true
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, nil, err
	}
	packs, err := strokePacks(ctx, tx, lang)
	if err != nil {
		return 0, nil, err
	}
	from := map[string]int{} // character -> index in packs
	for i, p := range packs {
		rows, err := tx.QueryContext(ctx, `SELECT char FROM strokes WHERE pack_id = ?`, p.PackID)
		if err != nil {
			return 0, nil, err
		}
		for rows.Next() {
			var c string
			if err := rows.Scan(&c); err != nil {
				rows.Close()
				return 0, nil, err
			}
			if _, done := from[c]; !done && want[c] {
				from[c] = i
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return 0, nil, err
		}
	}
	chars := make([]string, 0, len(from))
	for c := range from {
		chars = append(chars, c)
	}
	slices.SortFunc(chars, func(a, b string) int { return int([]rune(a)[0]) - int([]rune(b)[0]) })
	used := map[int]bool{}
	for start := 0; start < len(chars); start += batch {
		part := chars[start:min(start+batch, len(chars))]
		data := map[string]string{}
		for i, p := range packs {
			var mine []any
			for _, c := range part {
				if from[c] == i {
					mine = append(mine, c)
				}
			}
			if len(mine) == 0 {
				continue
			}
			used[i] = true
			rows, err := tx.QueryContext(ctx, `SELECT char, data FROM strokes WHERE pack_id = ? AND char IN (`+pack.Placeholders(len(mine))+`)`,
				append([]any{p.PackID}, mine...)...)
			if err != nil {
				return 0, nil, err
			}
			for rows.Next() {
				var c, d string
				if err := rows.Scan(&c, &d); err != nil {
					rows.Close()
					return 0, nil, err
				}
				data[c] = d
			}
			rows.Close()
			if err := rows.Err(); err != nil {
				return 0, nil, err
			}
		}
		for _, c := range part {
			if !json.Valid([]byte(data[c])) {
				return 0, nil, fmt.Errorf("offlinedict: stroke data of %q is not JSON", c)
			}
			if err := w.line("k", c, json.RawMessage(data[c])); err != nil {
				return 0, nil, err
			}
		}
	}
	sources := []Source{}
	for i, p := range packs {
		if used[i] {
			sources = append(sources, p)
		}
	}
	return len(chars), sources, nil
}

// strokePacks are the live stroke packs in the order a reader of lang takes a character from (strokes.LookupFor).
func strokePacks(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, lang string) ([]Source, error) {
	rows, err := q.QueryContext(ctx, `SELECT pack_id, name, version, languages, license, attribution, notice FROM stroke_packs
		WHERE deleted_at IS NULL ORDER BY ord, pack_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type ranked struct {
		Source
		rank int
	}
	var list []ranked
	for rows.Next() {
		var (
			p     ranked
			langs string
		)
		if err := rows.Scan(&p.PackID, &p.Name, &p.Version, &langs, &p.License, &p.Attribution, &p.Notice); err != nil {
			return nil, err
		}
		var ls []string
		if err := json.Unmarshal([]byte(langs), &ls); err != nil {
			return nil, fmt.Errorf("offlinedict: languages of stroke pack %s: %w", p.PackID, err)
		}
		if slices.Contains(ls, lang) {
			p.rank = 1 + max(0, 100-len(ls))
		}
		list = append(list, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	slices.SortStableFunc(list, func(a, b ranked) int { return b.rank - a.rank })
	out := make([]Source, len(list))
	for i, p := range list {
		out[i] = p.Source
	}
	return out, nil
}
