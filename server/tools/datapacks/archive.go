package main

import (
	"archive/zip"
	"compress/flate"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// required are the files every remote pack carries at its top: the manifest,
// the licence text and the attribution notice travel inside the archive.
var required = []string{"manifest.json", "LICENSE", "ATTRIBUTION.md"}

// zipTime is every member's modification time, so one pack directory always
// gives the same bytes (the zip format cannot store times before 1980).
var zipTime = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)

// stored are the extensions kept as they are: compressing them again gains
// nothing.
var stored = map[string]bool{".gz": true, ".zip": true, ".png": true, ".jpg": true, ".webp": true, ".woff2": true, ".ogg": true, ".mp3": true}

// Extraction limits: no shipped pack comes near them.
const (
	maxMembers  = 10000
	maxUnpacked = 1 << 30
)

// manifestInfo is what the tool reads from a pack's manifest.json.
type manifestInfo struct {
	ID            string   `json:"id"`
	Version       string   `json:"version"`
	Language      string   `json:"language"`
	Languages     []string `json:"languages"`
	GlossLanguage string   `json:"glossLanguage"`
	Type          string   `json:"type"`
}

// pinLanguage is the list's language column for m: its language, or its
// languages comma-separated, or "-" for a pack of no language.
func (m manifestInfo) pinLanguage() string {
	switch {
	case m.Language != "":
		return m.Language
	case len(m.Languages) > 0:
		return strings.Join(m.Languages, ",")
	}
	return "-"
}

// pinGloss is the list's meaning-language column for m: "-" for English,
// and for a grammar pack, whose explanation language does not narrow which
// packs a server installs (#766, pack.Manifest.ChoiceGloss).
func (m manifestInfo) pinGloss() string {
	if m.GlossLanguage == "" || m.GlossLanguage == "en" || m.Type == "grammar" {
		return "-"
	}
	return m.GlossLanguage
}

func readManifest(dir string) (manifestInfo, error) {
	var m manifestInfo
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return m, err
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return m, fmt.Errorf("%s: %w", filepath.Join(dir, "manifest.json"), err)
	}
	return m, nil
}

// osMetadata reports the names file managers leave in folders, which no pack
// holds (internal/pack's isOSMetadata skips the same names).
func osMetadata(name string) bool {
	switch name {
	case "__MACOSX", ".DS_Store", "Thumbs.db", "desktop.ini":
		return true
	}
	return strings.HasPrefix(name, "._")
}

// packFiles lists the files of the pack directory dir as slash paths, sorted.
// Only regular files are allowed, and no other name may start with a dot;
// file-manager metadata (osMetadata) is left out.
func packFiles(dir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == dir {
			return nil
		}
		if osMetadata(d.Name()) {
			// What a file manager leaves (as the server's pack loader skips it).
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") {
			return fmt.Errorf("%s: hidden files are not packed; remove it", p)
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s: only regular files are packed (no links)", p)
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	sort.Strings(files)
	return files, err
}

// checkPackDir checks that dir is the pack id: its manifest names id and
// states a version, and it carries every required file.
func checkPackDir(dir, id string) (manifestInfo, error) {
	m, err := readManifest(dir)
	if err != nil {
		return m, err
	}
	if m.ID != id {
		return m, fmt.Errorf("%s: manifest id %q, want the directory's name %q", dir, m.ID, id)
	}
	if m.Version == "" {
		return m, fmt.Errorf("%s: manifest has no version", dir)
	}
	for _, f := range required {
		if info, err := os.Stat(filepath.Join(dir, f)); err != nil || !info.Mode().IsRegular() {
			return m, fmt.Errorf("%s: every remote pack carries %s (missing %s)", dir, strings.Join(required, ", "), f)
		}
	}
	return m, nil
}

// writeZip writes the pack directory dir as a zip whose one top folder is id
// to w. The same files always give the same bytes: members in path order,
// one fixed time, mode 0644, maximum compression (already compressed files
// stored).
func writeZip(w io.Writer, dir, id string) error {
	files, err := packFiles(dir)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(w)
	zw.RegisterCompressor(zip.Deflate, func(out io.Writer) (io.WriteCloser, error) {
		return flate.NewWriter(out, flate.BestCompression)
	})
	for _, rel := range files {
		h := &zip.FileHeader{Name: id + "/" + rel, Method: zip.Deflate, Modified: zipTime}
		if stored[strings.ToLower(path.Ext(rel))] {
			h.Method = zip.Store
		}
		h.SetMode(0o644)
		dst, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		src, err := os.Open(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			return err
		}
		_, err = io.Copy(dst, src)
		src.Close()
		if err != nil {
			return err
		}
	}
	return zw.Close()
}

// buildZip writes the pack directory dir as out (see writeZip) and returns
// the archive's size and SHA-256.
func buildZip(dir, id, out string) (int64, string, error) {
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return 0, "", err
	}
	f, err := os.Create(out)
	if err != nil {
		return 0, "", err
	}
	h := sha256.New()
	cw := &countWriter{w: io.MultiWriter(f, h)}
	if err := writeZip(cw, dir, id); err != nil {
		f.Close()
		os.Remove(out)
		return 0, "", err
	}
	if err := f.Close(); err != nil {
		return 0, "", err
	}
	return cw.n, hex.EncodeToString(h.Sum(nil)), nil
}

type countWriter struct {
	w io.Writer
	n int64
}

func (c *countWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

// memberPath checks a zip member's name for the pack id and returns its path
// below the pack's folder. The name must be <id>/<clean relative path>: no
// absolute path, no "..", no backslash, no empty or dot segment.
func memberPath(name, id string) (string, error) {
	rest, ok := strings.CutPrefix(name, id+"/")
	if !ok || rest == "" || strings.Contains(name, `\`) || path.IsAbs(rest) {
		return "", fmt.Errorf("member %q is not inside %s/", name, id)
	}
	trimmed := strings.TrimSuffix(rest, "/")
	if path.Clean(trimmed) != trimmed {
		return "", fmt.Errorf("member %q is not a clean path", name)
	}
	for _, seg := range strings.Split(trimmed, "/") {
		if seg == "" || seg == "." || seg == ".." || strings.HasPrefix(seg, ".") {
			return "", fmt.Errorf("member %q has a refused segment %q", name, seg)
		}
	}
	return rest, nil
}

// extractZip unpacks the archive zipFile, whose one top folder must be id,
// into the new directory dest (dest becomes the pack directory). Only regular
// files and folders are written, each inside dest.
func extractZip(zipFile, id, dest string) error {
	zr, err := zip.OpenReader(zipFile)
	if err != nil {
		return fmt.Errorf("%s: %w", zipFile, err)
	}
	defer zr.Close()
	if len(zr.File) > maxMembers {
		return fmt.Errorf("%s: %d members, at most %d", zipFile, len(zr.File), maxMembers)
	}
	if err := os.Mkdir(dest, 0o755); err != nil {
		return err
	}
	var total uint64
	for _, f := range zr.File {
		rel, err := memberPath(f.Name, id)
		if err != nil {
			return fmt.Errorf("%s: %w", zipFile, err)
		}
		// memberPath refused every escape already; the target is checked
		// against dest once more where it is built.
		target, err := inside(dest, strings.TrimSuffix(rel, "/"))
		if err != nil {
			return fmt.Errorf("%s: %w", zipFile, err)
		}
		mode := f.Mode()
		if mode.IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if !mode.IsRegular() || strings.HasSuffix(rel, "/") {
			return fmt.Errorf("%s: member %q is not a regular file", zipFile, f.Name)
		}
		total += f.UncompressedSize64
		if total > maxUnpacked {
			return fmt.Errorf("%s: more than %d bytes unpacked", zipFile, maxUnpacked)
		}
		if err := extractMember(f, target); err != nil {
			return fmt.Errorf("%s: %s: %w", zipFile, f.Name, err)
		}
	}
	return nil
}

// inside joins the slash path rel to dest and fails unless the result lies
// strictly inside dest.
func inside(dest, rel string) (string, error) {
	target := filepath.Join(dest, filepath.FromSlash(rel))
	base := filepath.Clean(dest) + string(os.PathSeparator)
	if !strings.HasPrefix(filepath.Clean(target), base) {
		return "", fmt.Errorf("member %q is outside the pack folder", rel)
	}
	return target, nil
}

func extractMember(f *zip.File, target string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	src, err := f.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	// The reader checks the CRC-32 and the size the header states at EOF.
	n, err := io.Copy(dst, io.LimitReader(src, int64(f.UncompressedSize64)+1))
	if cerr := dst.Close(); err == nil {
		err = cerr
	}
	if err == nil && uint64(n) != f.UncompressedSize64 {
		err = errors.New("size differs from the header")
	}
	return err
}
