# Natural voice: speech synthesized on the server

The **natural voice** is an optional voice the qinqin server makes itself: Kokoro-82M models and Piper voices in a
small sidecar process next to the Go server. A client never runs a model and downloads nothing ahead of time: it asks its own server
for a clip and plays an ordinary WAV file. The content security policy stays as it is. Plan:
`docs/superpowers/plans/2026-12-09-kokoro-speech-pack.md`.

- Japanese: Kokoro-82M v1.0 (voices `jf_alpha` = `female`, `jm_kumo` = `male`), pack `kokoro-ja`.
- Chinese: Kokoro-82M v1.1-zh (voices `zf_001` = `female`, `zm_010` = `male`), pack `kokoro-zh`.
- German: Piper voices `de_DE-kerstin-medium` (`female`, pack `piper-de-kerstin`) and `de_DE-thorsten-medium` (`male`,
  pack `piper-de-thorsten`).
- English: the Piper voice `en_GB-cori-medium` (`female`, British, pack `piper-en-cori`).
- Spanish: the Piper voice `es_ES-davefx-medium` (`male`, pack `piper-es-davefx`).
- European Portuguese: the Piper voice `pt_PT-tugão-medium` (`female`, pack `piper-pt-tugao`, stored as
  `pt_PT-tugao-medium`).
- Russian: Piper voices `ru_RU-natasha-medium` (`female`, pack `piper-ru-natasha`) and `ru_RU-denis-medium` (`male`,
  pack `piper-ru-denis`).
- Other languages (Croatian, Lithuanian, Malay, Korean) have no natural voice: the AI voice or the device voice
  speaks, as before. No Piper voice with a clean licence exists for hr, lt, ms or ko.
- Offline there is no natural voice. Clips already fetched in a session stay playable from the session's clip cache.
- It reads every play button and read aloud where the device voice would speak (never instead of a recording or the
  AI voice: `audio/ai-voice.json` `order`), and in Say it it is the model's wave, Play the model playing the same clip
  (`order.json`). A play waits at most 4 s for a clip, then the next voice speaks.

Owner code (built after this contract): `server/internal/speech/` (front ends, tokens, cache, limits),
`server/internal/speech/engine/` (the sidecar), `server/internal/fetchpack/` (pinned pack fetching),
`speech-engine/` (the Rust sidecar `qinqin-speech`). Web: `lib/api/speech.ts`, `lib/audio/naturalVoice.svelte.ts`,
`lib/speaking/modelSource.ts` (the `natural` model source), `lib/audio/player.ts` and `lib/audio/voice.ts` (the
`natural` step of a play and of read aloud).

## Fixtures

| File | What | Read by |
| --- | --- | --- |
| `api.json` | `GET`/`POST /api/speech`, `GET /api/speech/clips/{key}.wav`: valid and invalid requests, the answers, the clip headers, the `limits` | web: `lib/api/speech.contract.test.ts`; Go: `api` |
| `order.json` | the model sources of Say it: `{clip, ai, natural, deviceAudio, online}` → sources, and what Play the model plays | web: `lib/speaking/modelSource.contract.test.ts` |
| `ja-g2p.json` | Japanese: jpreprocess NJD lines → Kokoro phonemes, and the reading path | Go: `speech/frontend`; Rust: `speech-engine/tests/njd.rs` (the NJD lines) |
| `zh-g2p.json` | Chinese: hanzi + pinyin → spoken tones → Kokoro tokens | Go: `speech/frontend` |
| `kokoro.json` | token ids, the style row, the token cap, the quality guard, the silence trim, the WAV bytes | Go: `speech/kokoro` |
| `cache.json` | the clip key (an HMAC), the row shape, eviction | Go: `speech` |
| `fetch.json` | the pinned recipe shape and the admin routes: Available to install, fetch progress, the Speech settings | Go: `fetchpack`, `api`; web: the admin client |
| `engine.json` | the sidecar protocol over stdin/stdout (server-internal) | Go: `speech/engine`; Rust: `speech-engine/tests/protocol.rs` |
| `manifest.json` | the manifest of a `speech` pack (valid and invalid) | Go: `pack` |
| `piper.json` | Piper: espeak-ng clauses → sentences of phonemes → a voice's ids, against piper-tts 1.9.2's own output | Go: `speech/piper` |

Every fixture is also parsed and checked for consistency by `apps/web/tests/repo/speechContracts.test.ts` (it ties
`zh-g2p.json`'s spoken tones to `tones/sandhi.json` and recomputes the cache keys and the WAV bytes).

## Where the voice is offered

`GET /api/speech` says `enabled: true` only when all of these hold; otherwise every natural-voice control is hidden:

- the sidecar was found at start (`QINQIN_SPEECH_ENGINE`, default `/usr/libexec/qinqin/qinqin-speech`) and speaks
  protocol 2 (`engine.json`); the Piper languages also need espeak-ng loaded in it (hello's `espeak`);
- a usable `QINQIN_SECRET` is set (the clip key is derived from it, `cache.json`);
- at least one speech pack is installed with its files present;
- the administrator's switch "Offer the natural voice" is on (Server admin → Speech).

`languages` lists only the languages with an installed pack, one row each. A Kokoro language has both voices; a
Piper language has the voices of its installed packs (one pack per voice), `female` first, and its `pack` is the
first by id. A learner's workspace setting `naturalVoice` (`settings/workspace-settings.json`: `female` default,
`male`, `off`) picks the voice; `off` means "Device voice only". Where the voice picked is not installed (German with
only Thorsten), the server speaks with the language's first pack, and the client asks for it rather than falling back
to the device voice.

## Requests and limits

The text travels only in the `POST /api/speech` body, never in a URL. The server normalises it (NFC, trimmed, runs of
white space collapsed to one space) and then counts code points (at most 200) and token ids (at most 400, without the
two pads; Kokoro's own limit is 510). With `entryId` the server reads the entry's written form and its first reading
of the language after the same visibility check as `GET /api/entries/{id}` (a hidden entry is 404 `not_found`).

The limits are in `api.json` `limits`: one synthesis per sidecar at a time and one sidecar per language (per voice for the Piper voices, each its own pack; a `phonemize` loads no model); per user one
request in flight (a second waits behind it); a global queue of 16 waiting requests that wait at most 15 s
(then 503 `speech_busy` with `Retry-After: 5`); a synthesis timeout of 30 s (the sidecar is killed and restarted on
the next request); per user and rolling hour 120 new syntheses (cache misses) and 1,200 requests in all. A rate limit
is 429 `rate_limited` with `Retry-After`.

## Front ends

**Japanese** (`ja-g2p.json`). The sidecar's `njd` message runs jpreprocess 0.17.0 with the naist-jdic dictionary of
the `kokoro-ja` pack and answers the NJD lines (`surface,pos,pos1,pos2,pos3,ctype,cform,base,read,pron,acc/mora,
chain_rule,chain_flag`). The Go front end turns them into Kokoro phonemes: a port of misaki's cutlet path (misaki
Apache-2.0; cutlet MIT, Paul O'Leary McCann). Each NJD line is one word; misaki's `ja_words.txt` grouping is **not**
applied (its provenance is not stated), so `日本語を勉強しています。` gives `ɕi te i masɨ`, not misaki's
`ɕite imasɨ`. The `pron` field is read after dropping the devoicing marks `’` and `'`.

The reading path: with a reading (the card's kana), when the NJD of the text reads the same (the concatenated `read`
fields, katakana folded to hiragana, equal to the reading folded the same way), the text's NJD is used (`path: text`);
otherwise the NJD of the reading (`path: reading`). Without a reading the text's NJD is used. An empty phoneme string
is 422 `speech_no_reading`.

**Chinese** (`zh-g2p.json`). The pinyin comes from the card's reading (`entryId`: the entry's first reading; free
text: `reading`), or, without one, from the server's installed zh dictionaries (longest match, the first reading); a
character left unread is 422 `speech_no_reading`. The syllables get their citation tones from the reading (a syllable
without a mark is the neutral tone 5), then their spoken tones by the rules of `tones/README.md` with the text as one
word (`tones/sandhi.json`: the same function the web's tone card uses). Each syllable becomes misaki's
paddlespeech-style initial and final (`ZH_MAP`, zero initials `y`/`w`, `ü` after `j`/`q`/`x`/`n`/`l`, the apical
finals `ii` after `z`/`c`/`s` and `iii` after `zh`/`ch`/`sh`/`r`, erhua `R`), followed by the spoken tone digit.
Punctuation maps `。`→`.`, `，`/`、`→`,`, `？`→`?`, `！`→`!`; any other symbol is 422 `speech_no_reading`.
`zh-g2p.json` `source` names the misaki file the map is copied from.

**German, English, Spanish, Portuguese and Russian, Piper** (`piper.json`). The sidecar's `phonemize` runs
espeak-ng (the voice config's `espeak.voice`: `de`, `en-gb-x-rp`, `es`, `pt`, `ru`) and answers clauses: IPA phonemes, the clause's punctuation mark and whether it
ends a sentence. Go joins them as piper-tts 1.9.2 does: language-switch flags such as `(en)` dropped, the mark
appended, a space after a clause that does not end a sentence; a sentence's phonemes split into code points after NFD,
the voice's `vowel_clusters` (diphthongs) merged; ids from the voice's `phoneme_id_map` as `^`, each phoneme followed
by the pad `_`, `$`; a phoneme not in the map is dropped and counted. Each sentence is one synthesis (at most 2,048
ids) with the voice's `inference` scales (`noise_scale`, `length_scale`, `noise_w`); each sentence's samples are
scaled to a peak of 1 (piper-tts's default `normalize_audio`; silence stays silence), and sentences are joined with
200 ms of silence. The clip keeps the voice's own sample rate (`audio.sample_rate`, 22,050 Hz for every voice), and
the guard (whose one retry synthesizes the same ids again) and the trim below apply. The cache key's model and voice are the `.onnx` and the `.onnx.json` SHA-256, and its ids are
every sentence's ids in order.

## Model input, guard and audio (`kokoro.json`)

Token ids are the characters of the phoneme string looked up in the pack's `tokenizer.json` `model.vocab`, wrapped in
the pad id 0 on both sides; a character not in the vocab is dropped and counted (logged as a count, never the
character). The style vector is row `min(n, 509)` of the voice file (510 rows of 256 little-endian float32), where
`n` is the number of ids without the two pads. Speed is 1.

The quality guard looks at the samples of one synthesis: all non-finite, more than 1 % non-finite, or (over the finite
samples) an RMS below 1e-4 is a failure; then the server retries once with `.` appended to the phonemes. A second
failure is 502 `speech_failed`, and the client falls through to its next source. Up to 1 % non-finite samples are
set to 0. Leading and trailing silence (|x| ≤ 0.001) is trimmed to at most 50 ms (1,200 samples at 24 kHz).

A clip is WAV, 16-bit PCM, mono, 24,000 Hz (a Piper clip: its voice's rate). A sample is clamped to [-1, 1], multiplied by 32767 and rounded to the
nearest integer (ties away from zero).

## The clip cache (`cache.json`)

Clips are shared by everyone on the server. The key is `HMAC-SHA256(K, message)` in lowercase hex, where
`K = HMAC-SHA256(QINQIN_SECRET, "qinqin-speech-cache-1")` (the label derivation of `server/internal/secretbox`,
`Sealer.MAC`) and `message = "qinqin-speech-cache-1|<model sha256>|<voice sha256>|<speed>|<ids joined by ,>"` (the
ids with the pads, speed as the shortest decimal). So identical speech is made once, and a key cannot be computed
outside the server. A changed `QINQIN_SECRET` makes the old clips unreachable; they age out by the eviction below.

A row is `{key, bytes, seconds, modelSha, voiceSha, createdAt, usedAt}`: **no text and no user**. Files live at
`<data>/speech-cache/<key[:2]>/<key>.wav`. The cap is `QINQIN_SPEECH_CACHE_MB` (default 500 MB, decimal); after a new
clip is stored the least recently used clips go (`usedAt` ascending, then `key` ascending) until the total is within
the cap; a hit refreshes `usedAt`. The cache and the speech pack files are left out of backups: everything can be
fetched or made again.

**Japanese hits without the model.** A Japanese key needs the sidecar's `njd`. So that a hit does not bring the
model back after the idle unload, the server keeps, in memory only, a bounded map (4,096 entries, least recently used
dropped) from `HMAC-SHA256(K', input)` to the clip key of recent Japanese requests, where
`K' = HMAC-SHA256(QINQIN_SECRET, "qinqin-speech-input-1")` and the input is the model and voice sha256, the speed, the
language and the normalised text and reading. It holds no text; a hit there is served only while the clip is still
cached, and emptying the cache or a new ja pack empties it. Otherwise an `njd` on a stopped sidecar starts it with
the dictionary alone (`load` with only `dict`), and the model is loaded only for a synthesis.

**Accepted timing caveat.** A cached clip answers faster than a new one, so someone could learn that the same text was
spoken before on this server. There is no hit header. The content is mostly dictionary words, and nothing ties a clip
to a person.

## Privacy

The text is never in a URL, a log line, a metric or an error message. The request log prints method, path, status and
time; speech errors log only codes, the language and the token count. The sidecar never receives a user id; its stderr
is read, capped and logged only as a line count and error codes.

## Packs and fetching (`fetch.json`, `manifest.json`)

`kokoro-ja` and `kokoro-zh` (format `kokoro-onnx-1`) and the Piper voices `piper-de-kerstin`, `piper-de-thorsten`,
`piper-en-cori`, `piper-es-davefx`, `piper-pt-tugao`, `piper-ru-denis` and `piper-ru-natasha` (format `piper-onnx-1`,
one pack per voice) are packs of type `speech` that build no data package (clients
download nothing). They are not uploadable: an administrator installs them from Server admin → Packs → **Available to
install**, which makes the server fetch every file from a pinned recipe embedded in the binary (HTTPS URL at a commit
or tag, exact size, SHA-256; archive members likewise), or with `qinqin packs fetch <id> --out <dir>` followed by
`qinqin seed --packs <dir>` on a server without internet. Nothing is fetched without an administrator, and
`QINQIN_PACK_FETCH=off` hides Available to install (403 `pack_fetch_disabled`). One fetch runs at a time (409
`fetch_busy`); a failed download or check is 502 `pack_fetch_failed` in the progress state and leaves nothing behind.
The pack type joins `packages/pack-types.json` together with the server's pack-type table (`speech` appended last,
`languages: one`, `uploadable: false`, `package: null`).

A pack's files are stored under `<data>/packs/speech/<id>/<version>/`. The manifest (`manifest.json` here) lists each
file with its role: one `model`, two `voice` files (one `female`, one `male`), one `tokenizer`, for `ja` exactly the
nine naist-jdic files as `g2p-dict`, and the `licence` files. A Piper pack has one `model` that states its `voice`, one
`config` (the voice's `.onnx.json`) and the `licence` files: the voice's model card (`ATTRIBUTION-MODEL_CARD.md`, from
the same pinned revision), the licence texts of its training chain and an attribution. No voice file, fixture or
sample audio is in the repository, the image or a release: a voice is removed by deleting its recipe (ADR 0012).

## The sidecar (`engine.json`)

Server-internal: the Go server talks to `qinqin-speech` over its stdin and stdout. Each frame is a u32 little-endian
length, a JSON header of that length (at most 64 KiB), then an optional binary payload whose length the header states
(at most 32 MiB). The sidecar opens no socket, reads only `ORT_DYLIB_PATH` from its environment, gets the pack's files
as absolute paths in `load` (from the server, `/proc/self/fd/N`: files it opened and handed over, so the sidecar can
run as a user without access to the data directory), and answers every bad input with an error frame, never a panic. A protocol other than 2
on `hello` hides the feature. Protocol 2 added `phonemize`, the Piper `load` (`vits`) and `synth` (`scales`), and
hello's `espeak`.

## Changelog

- Contract 164: the folder is new (`CHANGELOG.md`).
