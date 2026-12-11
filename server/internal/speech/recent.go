package speech

import (
	"container/list"
	"strconv"
	"strings"
	"sync"

	"qinqin/internal/secretbox"
)

// InputLabel is the label of the request input's derivation: the key of
// the recent-keys map is Sealer.MAC(InputLabel, message) over everything
// that determines a Japanese clip. It lives in memory only, so changing it
// only empties that map.
const InputLabel = "qinqin-speech-input-1"

// recentCap bounds the recent-keys map.
const recentCap = 4096

// inputKey is the recent-keys map's key of a Japanese request: the raw
// HMAC-SHA256 of message = InputLabel|model sha256|voice sha256|speed|lang|
// the normalised text and the reading, each as its byte length and ':'
// before it (so no two inputs share a message). Neither the text nor the
// reading is kept: without QINQIN_SECRET the key cannot be computed from
// a text.
func inputKey(s *secretbox.Sealer, modelSHA, voiceSHA string, speed float64, lang, text, reading string) string {
	var b strings.Builder
	b.WriteString(InputLabel)
	for _, part := range []string{modelSHA, voiceSHA, strconv.FormatFloat(speed, 'f', -1, 64), lang} {
		b.WriteByte('|')
		b.WriteString(part)
	}
	for _, part := range []string{text, reading} {
		b.WriteByte('|')
		b.WriteString(strconv.Itoa(len(part)))
		b.WriteByte(':')
		b.WriteString(part)
	}
	return string(s.MAC(InputLabel, []byte(b.String())))
}

// recentKeys maps the input keys of recent Japanese requests to their clip
// keys, the least recently used dropped beyond cap (plan, After F4): a
// repeated Japanese text finds its clip without the sidecar's njd, so a
// hit after the idle unload starts nothing. An entry only names a clip;
// the caller still asks the cache, so an evicted or cleared clip falls
// through to the normal path. The map is emptied when the cache is
// cleared (its generation changes) and when a pack is read again.
type recentKeys struct {
	cap int

	mu    sync.Mutex
	gen   uint64 // the cache generation the entries belong to
	order *list.List
	byKey map[string]*list.Element
}

type recentEntry struct{ in, clip string }

func newRecentKeys(capacity int) *recentKeys {
	return &recentKeys{cap: capacity, order: list.New(), byKey: map[string]*list.Element{}}
}

// sync empties the map when the cache generation moved on (r.mu held).
func (r *recentKeys) sync(gen uint64) {
	if gen != r.gen {
		r.order.Init()
		clear(r.byKey)
		r.gen = gen
	}
}

// get is the clip key of in, if the map holds it for the cache generation
// gen.
func (r *recentKeys) get(gen uint64, in string) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sync(gen)
	e := r.byKey[in]
	if e == nil {
		return "", false
	}
	r.order.MoveToFront(e)
	return e.Value.(recentEntry).clip, true
}

// put remembers in's clip key, found or made in the cache generation gen;
// nothing when the cache was cleared since.
func (r *recentKeys) put(gen, now uint64, in, clip string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sync(now)
	if gen != now {
		return
	}
	if e := r.byKey[in]; e != nil {
		e.Value = recentEntry{in: in, clip: clip}
		r.order.MoveToFront(e)
		return
	}
	r.byKey[in] = r.order.PushFront(recentEntry{in: in, clip: clip})
	for r.order.Len() > r.cap {
		last := r.order.Back()
		r.order.Remove(last)
		delete(r.byKey, last.Value.(recentEntry).in)
	}
}

// forget drops in (its clip is gone from the cache).
func (r *recentKeys) forget(in string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if e := r.byKey[in]; e != nil {
		r.order.Remove(e)
		delete(r.byKey, in)
	}
}

// reset empties the map (a pack was read again).
func (r *recentKeys) reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.order.Init()
	clear(r.byKey)
}
