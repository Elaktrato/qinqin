package storage

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// walk is one pass over the data directory: stat only, symlinks never
// followed, a file with several hard links counted once.
type walk struct {
	known    map[int64]bool
	registry map[packKey]*Pack
	p        *Progress

	cats    map[string]Usage
	orphans map[string]Usage
	users   map[int64]*User
	packs   map[packKey]*Pack    // folders under packs/ without a live registry row
	items   map[string]*Item     // items of several files (a book, a user's pictures or clips), keyed by path; never reported
	singles []Item               // one-file items (a photo, a safety export): only the largest are kept
	files   map[string]*FileItem // every user item for the file browser (#317), keyed by item or path

	fontBlobs            map[string]int64 // sha -> size of fonts/<xx>/<sha>.woff2
	dbFile, dbWAL, dbSHM int64
	seen                 map[[2]uint64]bool // device and inode of files with several links
}

func newWalk(known map[int64]bool, registry map[packKey]*Pack, p *Progress) *walk {
	w := &walk{known: known, registry: registry, p: p, cats: map[string]Usage{}, orphans: map[string]Usage{},
		users: map[int64]*User{}, packs: map[packKey]*Pack{}, items: map[string]*Item{}, files: map[string]*FileItem{}, fontBlobs: map[string]int64{},
		seen: map[[2]uint64]bool{}}
	for id := range known {
		w.users[id] = &User{ID: id}
	}
	return w
}

func (w *walk) run(ctx context.Context, root string) error {
	n := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission) {
				return nil // gone meanwhile, or not ours to read: skipped
			}
			return err
		}
		if n++; n%256 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		if st, ok := info.Sys().(*syscall.Stat_t); ok && st.Nlink > 1 {
			key := [2]uint64{uint64(st.Dev), uint64(st.Ino)}
			if w.seen[key] {
				return nil
			}
			w.seen[key] = true
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		w.add(strings.Split(filepath.ToSlash(rel), "/"), info.Size(), info.ModTime())
		w.p.files.Add(1)
		w.p.bytes.Add(info.Size())
		return nil
	})
	if err == nil {
		err = ctx.Err()
	}
	return err
}

// owner parses a user id folder name ("" or a non-canonical number: none).
func owner(name string) (int64, bool) {
	id, err := strconv.ParseInt(name, 10, 64)
	if err != nil || id <= 0 || strconv.FormatInt(id, 10) != name {
		return 0, false
	}
	return id, true
}

// add files one file of the given path segments and size.
func (w *walk) add(s []string, size int64, mod time.Time) {
	cat, uid, item := w.classify(s, size)
	u := w.cats[cat]
	u.Bytes += size
	u.Files++
	w.cats[cat] = u
	if uid == 0 {
		return
	}
	if !w.known[uid] {
		o := w.orphans[cat]
		o.Bytes += size
		o.Files++
		w.orphans[cat] = o
		return
	}
	usr := w.users[uid]
	var f *Usage
	switch cat {
	case CatBooks:
		f = &usr.Books
	case CatJournalPhotos:
		f = &usr.JournalPhotos
	case CatAvatars:
		f = &usr.Avatars
	case CatAIAudio:
		f = &usr.AIAudio
	case CatBackups:
		f = &usr.Backups
	default:
		return
	}
	f.Bytes += size
	f.Files++
	if item != "" {
		key := item
		if item == singleItem {
			key = strings.Join(s, "/")
		}
		fi := w.files[key]
		if fi == nil {
			fi = &FileItem{Category: cat, UserID: uid}
			w.files[key] = fi
		}
		fi.Bytes += size
		fi.Files++
		if mod.After(fi.modified) {
			fi.modified = mod
		}
	}
	if item == singleItem {
		w.singles = append(w.singles, Item{Category: cat, UserID: uid, Bytes: size})
		if len(w.singles) > 4*LargestItems {
			w.singles = topItems(w.singles)
		}
		return
	}
	if item != "" {
		it := w.items[item]
		if it == nil {
			it = &Item{Category: cat, UserID: uid}
			w.items[item] = it
		}
		it.Bytes += size
	}
}

// classify answers a file's category, its owner (0: none) and the key of
// the user item it belongs to ("" none).
func (w *walk) classify(s []string, size int64) (cat string, uid int64, item string) {
	base := s[len(s)-1]
	if len(s) == 1 {
		switch base {
		case "qinqin.db":
			w.dbFile += size
			return CatDatabase, 0, ""
		case "qinqin.db-wal":
			w.dbWAL += size
			return CatDatabase, 0, ""
		case "qinqin.db-shm":
			w.dbSHM += size
			return CatDatabase, 0, ""
		}
		return CatOther, 0, ""
	}
	userCat := func(cat string) (string, int64, string) {
		id, ok := owner(s[1])
		if !ok || len(s) < 3 {
			return cat, 0, ""
		}
		return cat, id, ""
	}
	switch s[0] {
	case "books":
		if len(s) >= 4 && strings.HasPrefix(s[2], ".restore-") {
			return CatTemporary, 0, ""
		}
		cat, uid, _ = userCat(CatBooks)
		if uid != 0 && len(s) == 3 {
			book, _, _ := strings.Cut(base, ".")
			item = "books/" + s[1] + "/" + book
		}
		return cat, uid, item
	case "journal":
		cat, uid, _ = userCat(CatJournalPhotos)
		if uid != 0 {
			item = singleItem
		}
		return cat, uid, item
	case "avatars":
		if strings.HasPrefix(base, ".tmp-") {
			return CatTemporary, 0, ""
		}
		cat, uid, _ = userCat(CatAvatars)
		if uid != 0 {
			item = "avatars/" + s[1]
		}
		return cat, uid, item
	case "ai-speech":
		cat, uid, _ = userCat(CatAIAudio)
		if uid != 0 {
			item = "ai-speech/" + s[1]
		}
		return cat, uid, item
	case "backups":
		if len(s) >= 4 && s[1] == "pre-restore" {
			if id, ok := owner(s[2]); ok {
				return CatBackups, id, singleItem
			}
		}
		return CatBackups, 0, ""
	case "packs":
		if strings.HasPrefix(s[1], ".stage-") {
			return CatTemporary, 0, ""
		}
		if len(s) < 4 {
			return CatPacks, 0, ""
		}
		k := packKey{s[1], s[2]}
		p := w.registry[k]
		if p == nil {
			p = w.packs[k]
			if p == nil {
				p = &Pack{Type: s[1], PackID: s[2]}
				w.packs[k] = p
			}
		}
		p.Files.Bytes += size
		p.Files.Files++
		if p.Local {
			return CatImportedDictionaries, 0, ""
		}
		return CatPacks, 0, ""
	case "audio":
		return CatPacks, 0, ""
	case "fonts":
		if sha, ok := strings.CutSuffix(base, ".woff2"); ok {
			w.fontBlobs[sha] = size
		}
		return CatPacks, 0, ""
	case "packages", "offline": // #455: the offline dictionary files are built data, like the packages
		return CatDataPackages, 0, ""
	case "cache":
		return CatCache, 0, ""
	case "tmp":
		return CatTemporary, 0, ""
	}
	return CatOther, 0, ""
}

// singleItem marks a file that is an item by itself: a large server holds
// many, so they are not kept in a map.
const singleItem = "\x00single"

// largest is the LargestItems largest user items, largest first.
func (w *walk) largest() []Item {
	out := append([]Item{}, w.singles...)
	for _, it := range w.items {
		out = append(out, *it)
	}
	return topItems(out)
}

// topItems sorts items largest first (ties by category order, then owner)
// and keeps LargestItems.
func topItems(out []Item) []Item {
	order := map[string]int{}
	for i, c := range Categories {
		order[c] = i
	}
	slices.SortFunc(out, func(a, b Item) int {
		return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), cmp.Compare(order[a.Category], order[b.Category]), cmp.Compare(a.UserID, b.UserID))
	})
	if len(out) > LargestItems {
		out = out[:LargestItems]
	}
	return out
}

// DiskOf is the size and free space of the volume holding dir (nil when it
// cannot be read). qinqin doctor (#309) warns from it too.
func DiskOf(dir string) *Disk {
	if _, err := os.Stat(dir); err != nil {
		return nil
	}
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return nil
	}
	return &Disk{TotalBytes: int64(st.Blocks) * int64(st.Bsize), FreeBytes: int64(st.Bavail) * int64(st.Bsize)}
}
