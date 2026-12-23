package intake

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"sort"
	"strings"
)

// Reason is why an archive was refused (docs/contracts/uploads/intake.json
// "archiveReasons").
type Reason string

const (
	ReasonDamaged   Reason = "damaged"   // not a readable zip
	ReasonEntries   Reason = "entries"   // more members than the limit
	ReasonSize      Reason = "size"      // a member or all of them together too large
	ReasonRatio     Reason = "ratio"     // compressed too well: a zip bomb
	ReasonOverlap   Reason = "overlap"   // members share compressed data: a zip bomb
	ReasonName      Reason = "name"      // an unsafe or malformed member name
	ReasonDuplicate Reason = "duplicate" // a name twice (ignoring case), or a file where a folder is
	ReasonLink      Reason = "link"      // a symbolic link
	ReasonSpecial   Reason = "special"   // a device, pipe or socket
	ReasonEncrypted Reason = "encrypted" // an encrypted member
	ReasonMethod    Reason = "method"    // a compression method other than store and deflate
)

// ArchiveError is a refused archive. Name is the member concerned ("" for
// the archive as a whole); it is only ever quoted, never used as a path.
type ArchiveError struct {
	Reason Reason
	Name   string
	Detail string
}

// Error names the reason, the detail and the member, when there is one.
func (e *ArchiveError) Error() string {
	if e.Name != "" {
		return fmt.Sprintf("archive refused (%s): %s: %q", e.Reason, e.Detail, e.Name)
	}
	return fmt.Sprintf("archive refused (%s): %s", e.Reason, e.Detail)
}

func refuse(r Reason, name, format string, a ...any) error {
	return &ArchiveError{Reason: r, Name: name, Detail: fmt.Sprintf(format, a...)}
}

// ZipLimits bound an archive. MaxRatio applies to every member over
// RatioFloor uncompressed bytes and to the whole archive once it expands
// past RatioFloor.
type ZipLimits struct {
	MaxEntries int
	MaxEntry   int64 // uncompressed bytes of one member
	MaxTotal   int64 // uncompressed bytes of all members
	MaxRatio   int64 // uncompressed : compressed
}

// RatioFloor is the size below which the ratio is not judged: small, very
// repetitive files (a JSON list of zeros) compress well and are harmless.
const RatioFloor = 1 << 20

// NewZipReader opens the zip in r and checks it with CheckZip.
func NewZipReader(r io.ReaderAt, size int64, lim ZipLimits) (*zip.Reader, error) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return nil, refuse(ReasonDamaged, "", "not a readable zip archive")
	}
	if err := CheckZip(zr, size, lim); err != nil {
		return nil, err
	}
	return zr, nil
}

// CheckZip checks every member of zr, an archive of size bytes, before
// anything is read from it: the count, the declared sizes (Go's reader
// refuses a member that inflates past its declared size, so these are the
// sizes any reader gets), the compression ratio, overlapping members,
// names, duplicates (ignoring case) and file/folder clashes, and the kinds
// (regular files and folders only), encryption and the method.
func CheckZip(zr *zip.Reader, size int64, lim ZipLimits) error {
	if len(zr.File) > lim.MaxEntries {
		return refuse(ReasonEntries, "", "the archive has more than %d members", lim.MaxEntries)
	}
	files := map[string]bool{}    // lower-cased file names
	explicit := map[string]bool{} // lower-cased folders listed as members
	implied := map[string]bool{}  // lower-cased folders that hold a member
	var total uint64
	for _, f := range zr.File {
		name, ok := cleanMember(f.Name)
		if !ok {
			return refuse(ReasonName, f.Name, "unsafe member name")
		}
		mode := f.Mode()
		isDir := mode.IsDir()
		switch {
		case mode&fs.ModeSymlink != 0:
			return refuse(ReasonLink, f.Name, "symbolic links are not accepted")
		case mode&(fs.ModeDevice|fs.ModeCharDevice|fs.ModeNamedPipe|fs.ModeSocket|fs.ModeIrregular) != 0,
			!isDir && !mode.IsRegular():
			return refuse(ReasonSpecial, f.Name, "only files and folders are accepted")
		}
		if f.Flags&0x1 != 0 {
			return refuse(ReasonEncrypted, f.Name, "encrypted members are not accepted")
		}
		if f.Method != zip.Store && f.Method != zip.Deflate {
			return refuse(ReasonMethod, f.Name, "only stored and deflated members are accepted")
		}
		key := strings.ToLower(name)
		if files[key] || explicit[key] || (!isDir && implied[key]) {
			return refuse(ReasonDuplicate, f.Name, "a name appears twice, or a file where a folder is")
		}
		if isDir {
			explicit[key] = true
		} else {
			files[key] = true
		}
		// Every parent is a folder: a file of that name clashes.
		for i := strings.LastIndexByte(key, '/'); i > 0; i = strings.LastIndexByte(key[:i], '/') {
			parent := key[:i]
			if files[parent] {
				return refuse(ReasonDuplicate, f.Name, "a file where a folder is")
			}
			implied[parent] = true
		}
		if f.UncompressedSize64 > uint64(lim.MaxEntry) {
			return refuse(ReasonSize, f.Name, "a member expands to more than %d bytes", lim.MaxEntry)
		}
		total += f.UncompressedSize64
		if total > uint64(lim.MaxTotal) {
			return refuse(ReasonSize, "", "the archive expands to more than %d bytes", lim.MaxTotal)
		}
		if f.UncompressedSize64 > RatioFloor && f.UncompressedSize64 > uint64(lim.MaxRatio)*max(f.CompressedSize64, 1) {
			return refuse(ReasonRatio, f.Name, "a member is compressed more than %d:1", lim.MaxRatio)
		}
	}
	if total > RatioFloor && size > 0 && total > uint64(lim.MaxRatio)*uint64(size) {
		return refuse(ReasonRatio, "", "the archive is compressed more than %d:1", lim.MaxRatio)
	}
	return checkOverlap(zr, size)
}

// checkOverlap refuses members whose compressed data share bytes, or lie
// past the end of the archive.
func checkOverlap(zr *zip.Reader, size int64) error {
	type span struct {
		start, end uint64
		name       string
	}
	spans := make([]span, 0, len(zr.File))
	for _, f := range zr.File {
		off, err := f.DataOffset()
		if err != nil || off < 0 {
			return refuse(ReasonDamaged, f.Name, "a member's header is unreadable")
		}
		end := uint64(off) + f.CompressedSize64
		if end < uint64(off) || (size > 0 && end > uint64(size)) {
			return refuse(ReasonDamaged, f.Name, "a member lies past the end of the archive")
		}
		spans = append(spans, span{uint64(off), end, f.Name})
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].start < spans[j].start })
	for i := 1; i < len(spans); i++ {
		if spans[i].start < spans[i-1].end || spans[i].start == spans[i-1].start {
			return refuse(ReasonOverlap, spans[i].name, "members share compressed data")
		}
	}
	return nil
}
