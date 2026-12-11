package offlinedict

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/pack"
)

// docs/contracts/offline/device-size.json: the device estimate (devicesize.go) of a few files, cut into chunks by the
// writer, against the web's measure of the same chunks written into its device database
// (apps/web/src/lib/offline/deviceSize.test.ts): the two must agree byte for byte. The files are the fixture lexicon's
// two dictionaries, a dictionary of edge lines (a continued entry, multi-byte numbers, Latin-1 and other gloss
// words, integer attribute keys) and a stroke file of mixed stroke data.
// UPDATE_OFFLINE_DEVICE_FIXTURE=1 rewrites the file.

// edgeLines are hand-written lines the client accepts, each choosing a different serialisation path (object keys in
// the writer's order, sorted, so the chunks hold them byte for byte).
var edgeLines = []string{
	`["e",5,"word",-3,true,{"10":"ten","2":"two","a":"中","b":"ü"},[["中文",["trad"],1],["中文",[],0],["Ab",[],70000]],[["pinyin","zhōng wén","zhongwen",[],0],["bopomofo","ㄓㄨㄥ","",[],0]]]`,
	`["s",5,0,["n"],["tag"],["Chinese (language)","café—au lait","Straße 12"],["x"],""]`,
	`["s",5,1,[],[],["CHINESE",""],[],"{\"tag\":\"span\",\"content\":\"中\"}"]`,
	`["l",5,6,"variant"]`,
	`["e",70001,"character",0,false,{},[],[]]`,
	`["s",70001,0,[],[],["a"],[],""]`,
	`["l",70001,70002,"radical"]`,
}

var strokeLines = []string{
	`["k","中",{"medians":[[[1,2],[3,-4]],[[5,6]]],"radStrokes":[0],"strokes":["M 1 2 L 3 4","M 5 6"]}]`,
	`["k","a",{"0":null,"1":true,"s":"ÿ","t":"Ā","w":-2147483648,"x":1.5,"y":-0,"z":2147483648}]`,
	`["k","𠀀",{"medians":[],"strokes":[]}]`,
}

type deviceFile struct {
	Name        string     `json:"name"`
	Kind        string     `json:"kind"`
	ID          any        `json:"id"`
	Chunks      [][]string `json:"chunks"`
	DeviceBytes int64      `json:"deviceBytes"`
}

// chunked writes lines with a small chunk target and returns them as the writer cut them, with its estimate.
func chunked(t *testing.T, sub subject, lines []string, target int64) ([][]string, int64) {
	t.Helper()
	dir := t.TempDir()
	cw := newChunkWriter(dir, sub, target)
	for _, l := range lines {
		var v []any
		dec := json.NewDecoder(strings.NewReader(l))
		dec.UseNumber()
		if err := dec.Decode(&v); err != nil {
			t.Fatal(err)
		}
		if err := cw.line(v...); err != nil {
			t.Fatal(err)
		}
	}
	_, chunks, _, err := cw.finish()
	if err != nil {
		t.Fatal(err)
	}
	var out [][]string
	var all []string
	for i := range chunks {
		raw, _ := os.ReadFile(filepath.Join(dir, chunkName(i)))
		gz, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		text, _ := io.ReadAll(gz)
		part := strings.Split(strings.TrimSuffix(string(text), "\n"), "\n")
		out = append(out, part)
		all = append(all, part...)
	}
	if strings.Join(all, "\n") != strings.Join(lines, "\n") {
		t.Fatalf("%s: the chunks do not hold the lines", sub)
	}
	return out, cw.device.bytes()
}

func TestDeviceSizeFixture(t *testing.T) {
	_, lines := fixtureWorld(t)
	var files []deviceFile
	add := func(name string, sub subject, lines []string, target int64) {
		chunks, n := chunked(t, sub, lines, target)
		if n <= 0 {
			t.Fatalf("%s: no estimate", name)
		}
		// The estimate is the same when the lines arrive one by one with their chunk and line index.
		d := newDeviceEstimate(sub)
		for ci, c := range chunks {
			for li, l := range c {
				d.add([]byte(l+"\n"), ci, li)
			}
		}
		if got := d.bytes(); got != n {
			t.Errorf("%s: %d bytes line by line, the writer says %d", name, got, n)
		}
		f := deviceFile{Name: name, Kind: sub.formatType(), Chunks: chunks, DeviceBytes: n}
		if sub.isDictionary() {
			f.ID = sub.dictionary
		} else {
			f.ID = sub.language
		}
		files = append(files, f)
	}
	add("the fixture lexicon's Chinese dictionary, in several chunks", dictionarySubject(fixtureZhDict), lines[dictionarySubject(fixtureZhDict).String()], 256)
	add("the fixture lexicon's Japanese dictionary", dictionarySubject(fixtureJaDict), lines[dictionarySubject(fixtureJaDict).String()], ChunkTarget)
	add("edge lines, one per chunk", dictionarySubject(3), edgeLines, 1)
	add("edge lines in one chunk", dictionarySubject(3), edgeLines, ChunkTarget)
	add("a stroke file", strokesSubject("zh"), strokeLines, ChunkTarget)
	continued := false
	for _, c := range files[0].Chunks[1:] {
		continued = continued || strings.HasPrefix(c[0], `["s"`)
	}
	if len(files[0].Chunks) < 3 || !continued {
		t.Errorf("the Chinese dictionary should come in several chunks, one starting with a continued sense (%d chunks)", len(files[0].Chunks))
	}
	checkFixture(t, "device-size.json", "UPDATE_OFFLINE_DEVICE_FIXTURE", map[string]any{
		"version": 1,
		"rule":    "offline/device-size",
		"_doc": "The catalogue's deviceBytes (README.md, Catalogue): the space a file takes in the device database once kept, " +
			"estimated by the server while it writes the file. files: each file as the writer cut it into chunks (lines in order) and " +
			"its estimate, with dictionary id or stroke language; revision 1. The web writes the same chunks into its device database " +
			"and measures it as deviceSize.real.test.ts does (each record's V8 structured serialisation, its primary key and an entry's " +
			"index entries in IndexedDB's key encoding): the sum must equal deviceBytes. Go: server/internal/offlinedict/devicesize_test.go " +
			"(UPDATE_OFFLINE_DEVICE_FIXTURE=1); web: apps/web/src/lib/offline/deviceSize.test.ts.",
		"files": files,
	})
}

func TestCatalogueDeviceBytes(t *testing.T) {
	w := newWorld(t)
	w.dictionary(1, "zh-a", "zh", pack.ScopeServer, 0)
	w.entry(10, "zh", "a", "好人", "hao3ren2", 1, "good person")
	w.exec(`INSERT INTO stroke_packs (pack_id, name, version, languages, license, attribution, ord, updated_at) VALUES ('p', 'P', '1', '["zh"]', 'L', 'A', 1, 't')`)
	w.exec(`INSERT INTO strokes (pack_id, char, data) VALUES ('p', '好', '{"strokes":["M 1 2"]}')`)
	cat, err := w.store.Catalogue(viewer(0))
	if err != nil {
		t.Fatal(err)
	}
	if cat.Dictionaries[0].DeviceBytes != nil || cat.Strokes[0].DeviceBytes != nil {
		t.Errorf("a building row has deviceBytes: %+v %+v", cat.Dictionaries[0], cat.Strokes[0])
	}
	estimate := func(sub subject) int64 {
		d := newDeviceEstimate(sub)
		for i, l := range w.lines(sub, 1) {
			d.add([]byte(l+"\n"), 0, i)
		}
		return d.bytes()
	}
	for _, sub := range []subject{dictionarySubject(1), strokesSubject("zh")} {
		w.build(sub)
	}
	cat, _ = w.store.Catalogue(viewer(0))
	d, s := cat.Dictionaries[0], cat.Strokes[0]
	if d.DeviceBytes == nil || *d.DeviceBytes != estimate(dictionarySubject(1)) || *d.DeviceBytes <= d.Bytes {
		t.Errorf("dictionary deviceBytes %v, want the estimate of its lines (%d), more than the %d bytes download", d.DeviceBytes, estimate(dictionarySubject(1)), d.Bytes)
	}
	if s.DeviceBytes == nil || *s.DeviceBytes != estimate(strokesSubject("zh")) {
		t.Errorf("strokes deviceBytes %v, want %d", s.DeviceBytes, estimate(strokesSubject("zh")))
	}
	// A file built before migration 121 has no estimate: the catalogue leaves the field out, and the next (equal)
	// build fills it in without a new revision.
	w.exec(`UPDATE offline_dictionary_files SET device_bytes = 0`)
	cat, _ = w.store.Catalogue(viewer(0))
	raw, _ := json.Marshal(cat)
	if strings.Contains(string(raw), "deviceBytes") {
		t.Errorf("a file without an estimate lists deviceBytes: %s", raw)
	}
	w.build(dictionarySubject(1))
	cat, _ = w.store.Catalogue(viewer(0))
	if got := cat.Dictionaries[0]; got.Revision != 1 || got.DeviceBytes == nil || *got.DeviceBytes != *d.DeviceBytes {
		t.Errorf("after an equal build: revision %d, deviceBytes %v, want 1 and %d", got.Revision, got.DeviceBytes, *d.DeviceBytes)
	}
	var n int
	if err := w.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM offline_dictionary_files WHERE subject = 'dictionary:1'`).Scan(&n); err != nil || n != 1 {
		t.Errorf("%d rows for the dictionary, want 1 (%v)", n, err)
	}
}
