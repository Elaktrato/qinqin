// Package storage measures where a server's disk space goes (#310,
// docs/contracts/storage/): the data directory by category, the database by
// table group, and both per user and per pack. A scan reads file sizes and
// the database's page usage only, never a file's or a row's content, and a
// report names no file, item or content: sizes, counts, user ids, pack and
// table names.
package storage

import (
	"cmp"
	"context"
	"database/sql"
	"slices"
	"sync/atomic"
	"time"
)

// The categories of the data directory (docs/contracts/storage/storage.json).
const (
	CatDatabase             = "database"
	CatPacks                = "packs"
	CatImportedDictionaries = "importedDictionaries"
	CatDataPackages         = "dataPackages"
	CatBooks                = "books"
	CatJournalPhotos        = "journalPhotos"
	CatAvatars              = "avatars"
	CatAIAudio              = "aiAudio"
	CatBackups              = "backups"
	CatCache                = "cache"
	CatTemporary            = "temporary"
	CatOther                = "other"
)

// Categories is every category in the order a report lists them.
var Categories = []string{CatDatabase, CatPacks, CatImportedDictionaries, CatDataPackages, CatBooks, CatJournalPhotos,
	CatAvatars, CatAIAudio, CatBackups, CatCache, CatTemporary, CatOther}

// LargestItems is how many of the largest user items a report keeps.
const LargestItems = 20

// LargestTables is how many of the largest tables a report lists.
const LargestTables = 15

// Usage is a size in bytes and the number of files (or rows) it is made of.
type Usage struct {
	Bytes int64 `json:"bytes"`
	Files int64 `json:"files"`
}

// Share is an owner's part of the database: exact rows, estimated bytes
// (each table's bytes times the owner's share of its rows).
type Share struct {
	Bytes int64 `json:"bytes"`
	Rows  int64 `json:"rows"`
}

// Category is one category's usage.
type Category struct {
	ID string `json:"id"`
	Usage
}

// Group is one table group's bytes.
type Group struct {
	ID    string `json:"id"`
	Bytes int64  `json:"bytes"`
}

// Table is one table with its indexes.
type Table struct {
	Name  string `json:"name"`
	Group string `json:"group"`
	Bytes int64  `json:"bytes"`
	Rows  int64  `json:"rows"`
}

// Database is the database file and what its pages hold.
type Database struct {
	FileBytes int64   `json:"fileBytes"`
	WALBytes  int64   `json:"walBytes"`
	SHMBytes  int64   `json:"shmBytes"`
	PageBytes int64   `json:"pageBytes"` // page count times page size: the sum of the groups
	Groups    []Group `json:"groups"`
	Tables    []Table `json:"tables"` // the largest, at most LargestTables
}

// Pack is one pack: installed (a live registry row) or only a folder left
// under packs/.
type Pack struct {
	Type      string `json:"type"`
	PackID    string `json:"packId"`
	Name      string `json:"name"`
	Version   string `json:"version"`
	Installed bool   `json:"installed"`
	Local     bool   `json:"local"`
	Files     Usage  `json:"files"` // packs/<type>/<id>/
	Audio     Usage  `json:"audio"` // its distinct clips in audio/
	Fonts     Usage  `json:"fonts"` // its distinct font slices in fonts/
	Database  Share  `json:"database"`
	Total     int64  `json:"totalBytes"`
}

// User is one user's storage.
type User struct {
	ID            int64 `json:"id"`
	Books         Usage `json:"books"`
	JournalPhotos Usage `json:"journalPhotos"`
	Avatars       Usage `json:"avatars"`
	AIAudio       Usage `json:"aiAudio"`
	Backups       Usage `json:"backups"`
	Database      Share `json:"database"`
	SearchIndex   Share `json:"searchIndex"`
	Total         int64 `json:"totalBytes"`
}

// Item is one of the largest user items: a book with its derived files, a
// journal photo, a safety export, a profile picture or a user's AI audio
// cache. It carries no name, id or date.
type Item struct {
	Category string `json:"category"`
	UserID   int64  `json:"userId"`
	Bytes    int64  `json:"bytes"`
}

// Disk is the volume of the data directory.
type Disk struct {
	TotalBytes int64 `json:"totalBytes"`
	FreeBytes  int64 `json:"freeBytes"`
}

// Report is one scan's result.
type Report struct {
	ComputedAt string     `json:"computedAt"`
	DurationMs int64      `json:"durationMs"`
	Disk       *Disk      `json:"disk"`
	TotalBytes int64      `json:"totalBytes"`
	Files      int64      `json:"files"`
	Categories []Category `json:"categories"`
	Database   Database   `json:"database"`
	Packs      []Pack     `json:"packs"`
	Largest    []Item     `json:"largest"`
	Orphans    []Category `json:"orphans"` // files under the id of a user who no longer exists
	// Users is every user, largest first; the API pages it and adds names.
	Users []User `json:"-"`
	// Items is every user item, largest first, for the file browser (#317).
	Items []FileItem `json:"-"`
}

// FileItem is one user item in the file browser (#317): a book with its
// derived files, a journal photo, a user's profile pictures, a user's AI
// audio cache or a safety export. Metadata only: no name, title, id or
// content.
type FileItem struct {
	Category   string `json:"category"`
	UserID     int64  `json:"userId"`
	Bytes      int64  `json:"bytes"`
	Files      int64  `json:"files"`
	ModifiedAt string `json:"modifiedAt"`
	modified   time.Time
}

// The phases of a scan.
const (
	PhaseFiles    = "files"
	PhaseDatabase = "database"
	PhaseDone     = "done"
)

// Progress is a running scan's progress, safe to read while it runs.
type Progress struct {
	phase atomic.Value
	files atomic.Int64
	bytes atomic.Int64
}

// ProgressSnapshot is a Progress at one moment.
type ProgressSnapshot struct {
	Phase string `json:"phase"`
	Files int64  `json:"files"`
	Bytes int64  `json:"bytes"`
}

func (p *Progress) setPhase(s string) { p.phase.Store(s) }

// Snapshot reads the progress.
func (p *Progress) Snapshot() ProgressSnapshot {
	ph, _ := p.phase.Load().(string)
	if ph == "" {
		ph = PhaseFiles
	}
	return ProgressSnapshot{Phase: ph, Files: p.files.Load(), Bytes: p.bytes.Load()}
}

// Deps is what a scan reads.
type Deps struct {
	DB      *sql.DB
	DataDir string
	Now     func() time.Time
}

func (d Deps) now() time.Time {
	if d.Now != nil {
		return d.Now().UTC()
	}
	return time.Now().UTC()
}

// Scan measures the data directory and the database. It reads sizes only.
func Scan(ctx context.Context, d Deps, p *Progress) (*Report, error) {
	if p == nil {
		p = &Progress{}
	}
	start := time.Now()
	p.setPhase(PhaseFiles)
	users, err := userIDs(ctx, d.DB)
	if err != nil {
		return nil, err
	}
	registry, err := installedPacks(ctx, d.DB)
	if err != nil {
		return nil, err
	}
	w := newWalk(users, registry, p)
	if err := w.run(ctx, d.DataDir); err != nil {
		return nil, err
	}
	p.setPhase(PhaseDatabase)
	db, err := measureDB(ctx, d.DB, registry)
	if err != nil {
		return nil, err
	}
	r := assemble(d, w, db, registry)
	r.Disk = DiskOf(d.DataDir)
	r.DurationMs = time.Since(start).Milliseconds()
	p.setPhase(PhaseDone)
	return r, nil
}

// assemble builds the report from the walk and the database's numbers.
func assemble(d Deps, w *walk, db *dbSizes, registry map[packKey]*Pack) *Report {
	r := &Report{ComputedAt: d.now().Format(time.RFC3339)}
	for _, id := range Categories {
		u := w.cats[id]
		r.Categories = append(r.Categories, Category{ID: id, Usage: u})
		r.TotalBytes += u.Bytes
		r.Files += u.Files
	}
	for _, id := range Categories {
		if u, ok := w.orphans[id]; ok {
			r.Orphans = append(r.Orphans, Category{ID: id, Usage: u})
		}
	}
	r.Database = Database{FileBytes: w.dbFile, WALBytes: w.dbWAL, SHMBytes: w.dbSHM, PageBytes: db.pageBytes, Groups: db.groups, Tables: db.tables}

	for id, u := range w.users {
		u.Database = db.users[id]
		u.SearchIndex = db.search[id]
		u.Total = u.Books.Bytes + u.JournalPhotos.Bytes + u.Avatars.Bytes + u.AIAudio.Bytes + u.Backups.Bytes + u.Database.Bytes + u.SearchIndex.Bytes
		r.Users = append(r.Users, *u)
	}
	slices.SortFunc(r.Users, func(a, b User) int { return cmp.Or(cmp.Compare(b.Total, a.Total), cmp.Compare(a.ID, b.ID)) })

	for k, p := range w.packs {
		if _, ok := registry[k]; !ok {
			registry[k] = p
		}
	}
	for _, p := range registry {
		p.Database = db.packs[packKey{p.Type, p.PackID}]
		p.Audio = db.packAudio[packKey{p.Type, p.PackID}]
		for sha := range db.packFonts[packKey{p.Type, p.PackID}] {
			if size, ok := w.fontBlobs[sha]; ok {
				p.Fonts.Bytes += size
				p.Fonts.Files++
			}
		}
		p.Total = p.Files.Bytes + p.Audio.Bytes + p.Fonts.Bytes + p.Database.Bytes
		r.Packs = append(r.Packs, *p)
	}
	slices.SortFunc(r.Packs, func(a, b Pack) int {
		return cmp.Or(cmp.Compare(b.Total, a.Total), cmp.Compare(a.Type, b.Type), cmp.Compare(a.PackID, b.PackID))
	})
	r.Largest = w.largest()
	r.Items = make([]FileItem, 0, len(w.files))
	for _, fi := range w.files {
		fi.ModifiedAt = fi.modified.UTC().Format(time.RFC3339)
		r.Items = append(r.Items, *fi)
	}
	slices.SortFunc(r.Items, func(a, b FileItem) int {
		return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), cmp.Compare(a.UserID, b.UserID), cmp.Compare(b.ModifiedAt, a.ModifiedAt))
	})
	if r.Packs == nil {
		r.Packs = []Pack{}
	}
	if r.Orphans == nil {
		r.Orphans = []Category{}
	}
	return r
}

// userIDs is every user's id.
func userIDs(ctx context.Context, db *sql.DB) (map[int64]bool, error) {
	rows, err := db.QueryContext(ctx, `SELECT id FROM users`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}
