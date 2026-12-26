package speech

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"

	"qinqin/internal/pack"
	"qinqin/internal/speech/engine"
	"qinqin/internal/speech/piper"
	"qinqin/internal/speechpack"
)

// languages merges the ready packs into one row per language: the voices
// its packs give (female first), each voice's pack and its first pack (the
// one that speaks a voice that is not installed). A Piper
// voice is left out when the engine cannot serve Piper voices.
func languages(ready []speechpack.Ready, piperOK bool) []Language {
	var out []Language
	for _, r := range ready {
		if r.Piper && !piperOK {
			continue
		}
		if len(out) == 0 || out[len(out)-1].Lang != r.Language {
			out = append(out, Language{Lang: r.Language, Pack: r, Packs: map[string]speechpack.Ready{}})
		}
		l := &out[len(out)-1]
		for _, v := range r.Voices {
			if !slices.Contains(l.Voices, v) {
				l.Voices = append(l.Voices, v)
				l.Packs[v] = r
			}
		}
		slices.SortFunc(l.Voices, func(a, b string) int { return voiceOrder(a) - voiceOrder(b) })
	}
	return out
}

func voiceOrder(v string) int {
	if v == pack.VoiceFemale {
		return 0
	}
	return 1
}

// packVoice is the voice of a Piper pack from its file list ("" for a
// Kokoro pack, which has both).
func packVoice(filesJSON string) string {
	var files []pack.File
	if json.Unmarshal([]byte(filesJSON), &files) != nil {
		return ""
	}
	m := pack.Manifest{Format: pack.FormatPiperONNX, Files: files}
	if _, ok := m.SpeechFile(pack.RoleConfig, ""); !ok {
		return ""
	}
	return m.PiperVoice()
}

// loadPiper reads a Piper pack's config into lp, with the hashes of its
// clip keys: the model's and the config's (which stands for the voice:
// it holds the id map and the scales).
func loadPiper(lp *langPack, dir string, m pack.Manifest) error {
	model, _ := m.SpeechFile(pack.RoleModel, "")
	cfgFile, ok := m.SpeechFile(pack.RoleConfig, "")
	if !ok {
		return errors.New("no config")
	}
	f, err := os.Open(filepath.Join(dir, filepath.FromSlash(cfgFile.Name)))
	if err != nil {
		return err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, piper.MaxConfigBytes+1))
	if err != nil {
		return err
	}
	cfg, err := piper.ParseConfig(raw)
	if err != nil {
		return err
	}
	lp.piper = &cfg
	lp.modelSHA = model.SHA256
	lp.femaleSHA, lp.maleSHA = cfgFile.SHA256, cfgFile.SHA256
	return nil
}

// speakPiper answers a request for a Piper voice: the text is read by the
// engine's espeak-ng into clauses, the front end makes each sentence's ids,
// and the clip (the sentences joined by a short silence) is found in the
// cache or made within the limits. A text asked for recently finds its clip
// without the engine, as a Japanese one does.
func (s *Service) speakPiper(ctx context.Context, user int64, lang string, lp *langPack, text string, out *outcome) (Result, error) {
	cfg := lp.piper
	voiceSHA := lp.femaleSHA
	gen := s.cache.generation()
	in := inputKey(s.sealer, lp.modelSHA, voiceSHA, Speed, lang, text, "")
	if key, ok := s.recent.get(gen, in); ok {
		seconds, hit, err := s.cache.Lookup(ctx, key)
		if err != nil {
			return Result{}, err
		}
		if hit {
			return Result{Key: key, Seconds: seconds}, nil
		}
		s.recent.forget(in)
	}

	// The phonemize runs on the language's sidecar and may wait behind a
	// synthesis: at most the queue's wait, then speech_busy.
	phCtx, cancel := context.WithTimeout(ctx, s.lim.lim.QueueWait)
	clauses, err := s.engine.Phonemize(phCtx, lang, lp.pk, cfg.Voice, text)
	cancel()
	if err != nil {
		if ctx.Err() == nil && errors.Is(err, context.DeadlineExceeded) {
			return Result{}, errBusy
		}
		return Result{}, mapErr(ctx, err)
	}
	var sentences [][]int
	var all []int
	dropped := 0
	for _, ph := range cfg.Sentences(piperClauses(clauses)) {
		ids, d := cfg.IDs(ph)
		dropped += d
		if len(ids) > engine.MaxVITSIDs {
			return Result{}, errTooLong
		}
		if len(ids) <= 3 { // BOS, pad, EOS: nothing to say
			continue
		}
		sentences = append(sentences, ids)
		all = append(all, ids...)
		out.ids += len(ids)
	}
	if dropped > 0 {
		s.logf("speech: %s %d phonemes not in the voice's id map", lang, dropped)
	}
	if len(sentences) == 0 {
		return Result{}, errNoReading
	}
	key := ClipKey(s.sealer, lp.modelSHA, voiceSHA, Speed, all)
	remember := func(key string) { s.recent.put(gen, s.cache.generation(), in, key) }
	if seconds, ok, err := s.cache.Lookup(ctx, key); err != nil {
		return Result{}, err
	} else if ok {
		remember(key)
		return Result{Key: key, Seconds: seconds}, nil
	}

	if err := s.lim.miss(user); err != nil {
		return Result{}, err
	}
	t, err := s.lim.enter()
	if err != nil {
		return Result{}, err
	}
	defer t.done()
	if err := t.user(ctx, user); err != nil {
		return Result{}, err
	}
	gap := make([]float32, cfg.SampleRate*piper.SentenceSilenceMs/1000)
	job := synthJob{lang: lang, lp: lp, voiceSHA: voiceSHA, key: key, rate: cfg.SampleRate,
		synth: func(work context.Context, _ bool) ([]float32, error) {
			var samples []float32
			for i, ids := range sentences {
				got, err := s.engine.SynthVITS(work, lang, lp.pk, ids, cfg.Scales)
				if err != nil {
					return nil, err
				}
				if i > 0 {
					samples = append(samples, gap...)
				}
				samples = append(samples, piper.Normalize(got.Values)...)
			}
			return samples, nil
		}}
	res, err := s.share(ctx, t, job, out)
	if err == nil {
		remember(res.Key)
	}
	return res, err
}

// piperClauses are the engine's clauses as the front end takes them.
func piperClauses(in []engine.Clause) []piper.Clause {
	out := make([]piper.Clause, len(in))
	for i, c := range in {
		out[i] = piper.Clause{Phonemes: c.Phonemes, Terminator: c.Terminator, Sentence: c.Sentence}
	}
	return out
}
