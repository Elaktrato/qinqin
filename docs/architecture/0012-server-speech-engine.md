# 0012. Server: the natural voice runs in a speech sidecar, never in the browser

## Status

Accepted

Touched by: #519; revised 2026-12-24 (Piper voices, espeak-ng). The Say it integration (the `natural` model source after the AI voice, Play the model playing the
same clip, every play button and read aloud) is built on #519's merged code; a later change to #519 that changes what
this record names updates it.

## Context

In a plain browser the device voice (Web Speech) cannot be captured as audio, so Say it shows no model wave when a
word has no recording and no AI voice. The owner decided on 2026-12-09 to add an optional **natural voice**: Kokoro-82M
(v1.0 for Japanese, v1.1-zh for Chinese) speaking from packs an administrator installs. The plan with every decision is
`docs/superpowers/plans/2026-12-09-kokoro-speech-pack.md`; the data rules are the contract `docs/contracts/speech/`.

The first revision of the plan ran the model **in the browser** (onnxruntime-web, a download on each device). That needs
`'wasm-unsafe-eval'` in the Content-Security-Policy; the owner asked whether the CSP change could be avoided, and in the
browser it cannot. So the server makes the audio, and the browser fetches an ordinary WAV from its own server.

What the server was before (read 2026-12-09): the Go binary is built `CGO_ENABLED=0` and is static; the image is
Alpine 3.25; there was already one optional native helper, Tesseract, found at start by `DetectTesseract` and run as a
separate process with a concurrency limit and a timeout.

The owner's decisions of 2026-12-09:

- **Models:** the int8 `onnx/model_quantized.onnx` for ja and for zh (a real-time factor of about 0.76 at two threads
  is accepted: clips are cached, so the wait is first-play only).
- **Where:** the engine runs on the server, not in the browser; the CSP stays unchanged.
- **The image:** the engine is in the default image (`WITH_SPEECH=1`, about 57.7 MB on top of the published image),
  gated by CI's image scan (`security.yml`): an unfixed HIGH or CRITICAL finding switches the default off until it is
  fixed. `--build-arg WITH_SPEECH=0` leaves it out.
- **The build:** the `speech` stage is the runtime's own pinned `alpine:3.25` with Alpine's `rust`/`cargo` 1.100.1
  (there is no `rust:*-alpine3.25` image, and only 3.25's `onnxruntime-dev` matches the runtime's ONNX Runtime 1.30).
- **Every play button:** where the server offers it, the natural voice speaks wherever a play button would otherwise
  use the device voice, not only in Say it (it never replaces a recording or the AI voice).
- **The order, on every platform, Android included:** clip → AI voice → the server's natural voice → device voice →
  none. The natural voice comes before Android's own voice, so the model sounds the same on every device.
- **Not taken:** Supertonic, because its model licence is OpenRAIL-M (use restrictions); a Spanish natural voice,
  because every Spanish grapheme-to-phoneme front end is GPL espeak-ng, so Spanish stays on the device voice. (Revised
  on 2026-12-24, below: the code is AGPL now, and espeak-ng is allowed.)

### Revision of 2026-12-24: Piper voices and espeak-ng

The owner asked for machine voices for German and English (the study languages without a Kokoro voice) and approved
Piper voices on 2026-12-24. Why the earlier "no" to GPL software no longer holds: in 2026-12-09 qinqin's code was MIT,
and loading GPL-3.0 espeak-ng into the sidecar would have put a GPL library into an MIT program's image. Since PR 964
the code is AGPL-3.0-or-later (`LICENSING.md`), which is compatible with GPL-3.0-or-later, so the sidecar may load
`libespeak-ng` (GPL-3.0-or-later, Alpine's `espeak-ng` package, with `pcaudiolib` GPL-3.0-or-later and `alsa-lib`
LGPL-2.1-or-later). The image ships their licence texts (`speech-engine/licences/alpine/`).

- **Voices:** Piper VITS voices (format `piper-onnx-1`) whose whole training chain is permissively licensed, each
  checked against its model card at a pinned revision of `rhasspy/piper-voices`: German `de_DE-thorsten-medium` (male,
  CC0), `de_DE-kerstin-medium` (female, CC0 and CC BY 4.0) and British English `en_GB-cori-medium` (female, CC BY 4.0);
  the same day Spanish `es_ES-davefx-medium` (male, CC0), European Portuguese `pt_PT-tugão-medium` (female, CC0 and
  CC BY 4.0) and Russian `ru_RU-denis-medium` (male, CC0) and `ru_RU-natasha-medium` (female, CC BY 4.0), as recipes
  alone. `PiperLanguages` (de, en, es, pt, ru) names the languages for which such voices exist.
- **One pack per voice:** so a single voice can be dropped on its own if a licence question comes up. Git holds only
  each voice's download address, size, SHA-256 and licence texts (`recipes.json`, `licences/`); no voice, test fixture
  or sample audio is committed, baked into the image or attached to a release. Removing a voice is deleting its recipe.
- **No voice for Croatian:** there is no Piper voice with a clean licence for hr (nor lt, ms or ko). Those languages
  keep the AI voice or the device voice, in the usual order.
- **What runs where:** espeak-ng is a C library, and the Go server stays pure Go, so the sidecar loads it (by its soname,
  at run time, like ONNX Runtime) and does one more piece of language work: espeak-ng's own text-to-phonemes, clause by
  clause (`phonemize`). Turning phonemes into Piper's ids (the voice's id map, diphthong merging, sentence silence) is
  Go (`server/internal/speech/piper`), checked against Piper's own output (`docs/contracts/speech/piper.json`). The
  sidecar protocol is 2: hello reports the espeak-ng version (null when it cannot load it; the Piper languages are then
  hidden).
- **The image** grows by about 20 MB more (espeak-ng and its data) with `WITH_SPEECH=1`.

## Decision

The natural voice is made by **a sidecar process**, `qinqin-speech` (Rust, `speech-engine/`), that the Go server starts
and talks to over stdin/stdout. Options considered:

| Option | Verdict |
| --- | --- |
| cgo and the onnxruntime C library inside the Go binary | **Rejected.** It ends the static `CGO_ENABLED=0` build for everyone (e2e, development and CI would need a C toolchain and the library), and the model's memory and any native crash would live inside the server process. |
| wazero (pure Go) for the reading front end, plus native onnxruntime for the model | **Rejected.** It solves only the front end; the model still needs native code, so cgo again, or loading the library from Go at run time, which is fragile on musl and still loads native code into the server. Two runtimes for one feature. |
| An engine in the browser (onnxruntime-web) | **Rejected** for the CSP (`'wasm-unsafe-eval'`), and for a download of about 100 MB per device. |
| **A sidecar process**: Rust, jpreprocess natively, the `ort` crate loading Alpine's `libonnxruntime.so` at run time, stdin/stdout only | **Chosen.** |

The rules that follow:

- **The Go server stays pure Go.** No cgo, no native library in the server process; the server builds with
  `CGO_ENABLED=0` as before. The sidecar is optional: it is found at start by `Detect` (in
  `server/internal/speech/engine`), like Tesseract, and without it, without a pack or with the admin switch off the
  feature is hidden. A protocol the server does not know hides the feature too.
- **The sidecar does no language work of its own.** It does these things (`docs/contracts/speech/engine.json`): read
  Japanese text into jpreprocess NJD lines, read a Piper language's text into espeak-ng's phonemes (the revision above),
  load a Kokoro model with its voices or a Piper voice, and synthesize ids. Everything else is Go, in
  `server/internal/speech/`: the Japanese and Chinese front ends (a port of misaki, Apache-2.0, in
  `server/internal/speech/frontend/`), Kokoro's tokens and voice style, the quality guard, WAV, the clip cache, the
  queue and the limits.
- **The boundary is narrow.** The `Manager` (`NewManager`) starts one process per language (one per voice for Piper packs) on its first request, with
  an empty environment except `ORT_DYLIB_PATH`, in `/`, with no arguments; it opens the pack's files itself
  (`openPack`, `server/internal/speech/engine/packfiles.go`) and hands them over as descriptors from fd 3 on, which a load names `/proc/self/fd/N`, so the
  process needs no access to the data directory and runs as the helpers' user (#622, `server/internal/helperproc`); frames are size-capped on both sides; a request is killed after 30 seconds, a
  process unloads after `QINQIN_SPEECH_IDLE` without use, and `Shutdown` kills every process when the server stops.
  The sidecar opens no socket, reads no other variable and writes nothing but its frames; its error messages are
  dropped and only codes are logged.
- **The text stays private.** It travels only in the body of `POST /api/speech`, never in a URL, a log line, an error
  or a metric. The clip cache (`NewCache`) is keyed by an HMAC under a key derived from `QINQIN_SECRET`, holds no text
  and no user id, has a size cap with least-recently-used eviction, and is left out of backups.
- **The models are packs the server fetches, never bundled.** `server/internal/fetchpack` downloads exactly the pinned
  files of `server/internal/fetchpack/recipes.json` (HTTPS through the network guard, every size and SHA-256 checked
  while streaming), and only when an administrator asks (Server admin → Packs → Available to install, or
  `qinqin packs fetch`). `server/internal/speechpack` installs them under `<data>/packs/speech/<id>/<version>/`.
- **The browser only plays audio.** The web app asks `POST /api/speech` and plays the WAV from its own server; no engine,
  no wasm and no change to `AppPolicy`.

## Consequences

- The Go build, the development setup and the end-to-end stack are unchanged: CI runs the feature with a fake engine
  (`server/cmd/qinqin-speech-fake`), never a model.
- A crash or leak in ONNX Runtime or the model parser stays in the sidecar; the server answers 502 `speech_failed` and
  starts a fresh process on the next request. An exploit runs outside the server process and, in the image, as the
  helpers' user (uid 10002, #622), with no access to the data directory, the server's environment or its memory. Only
  when `QINQIN_HELPER_AS` is empty, or that user cannot run the binary or read `ORT_DYLIB_PATH`, does the engine run as
  the server's user, and an exploit then reaches what the server holds (`docs/security/threat-model.md`).
- The image grows by about 57.7 MB (Alpine's `onnxruntime` and its libraries, about 21 MB to download) unless built with
  `WITH_SPEECH=0`, and the image scan now covers those packages. A non-Docker install needs Rust to build the engine
  (`make speech-engine`) and a system ONNX Runtime 1.30.
- Each loaded language costs about 0.3 to 0.4 GB of memory in its sidecar and about a second of CPU per new word; the
  queue (16 waiting, 15 seconds each), one synthesis per user at a time, hourly per-user limits, the idle unload and the
  shared cache keep it bounded. A small server can leave the packs uninstalled: then nothing runs.
- The natural voice needs the server: offline, the device voice speaks as before.
- A cached clip answers faster than a new one, so someone could tell that a text was spoken before on the server. This
  is documented in `docs/contracts/speech/README.md` and accepted: no identity is stored, and the content is mostly
  dictionary words.
- A second language model, or a later engine, follows the same pattern: a new recipe and pack, a front end in Go, the
  same sidecar protocol.

## Allowed / Not allowed

- Allowed: language logic, limits and caching in Go under `server/internal/speech/`; a new speech pack as a pinned
  recipe in `server/internal/fetchpack/recipes.json`; a new sidecar command added to `docs/contracts/speech/engine.json`
  with its Go and Rust tests.
- Not allowed: cgo or a native library loaded into the Go server; an engine, wasm or `'wasm-unsafe-eval'` in the web
  app; the sidecar opening a socket, reading a user id or receiving a path outside its pack; the text in a URL, log,
  metric, error or cache row; a model, voice, dictionary or generated audio committed to the repository or baked into
  the image or a release; a fetch nobody asked for; a front end or voice under a licence that is not compatible with
  AGPL-3.0-or-later, or a voice whose training chain includes a non-commercial or unclear licence; two voices in one
  Piper pack.

## Enforcement

- `server/internal/speech/engine/build_test.go` (`TestTheServerBuildsWithoutCgo`) builds the server with
  `CGO_ENABLED=0`.
- `server/internal/speech/engine/manager_test.go` drives the manager with the fake engine: the lazy start with an empty
  environment, the idle exit, a crash and restart, the timeout, an oversize frame, a wrong protocol, shutdown, and that
  the text never reaches a log or an error.
- `server/internal/speech/privacy_test.go` and `server/internal/api/handlers_speech_test.go`
  (`TestSpeakLeavesNoTraceOfTheText`) send marker texts through the service and the API and find them in no log line,
  answer, row or file name; `TestSpeechLeavesTheAppPolicyAlone` keeps `wasm-unsafe-eval` out of `AppPolicy`.
- `server/internal/fetchpack/recipes_test.go` (pinned HTTPS sources, hashes and licence texts) and
  `server/internal/fetchpack/fetch_test.go` (size and hash mismatches, redirects, private addresses, cancel, one fetch
  at a time).
- `scripts/dockerfile.test.mjs` pins the `speech` stage (the runtime's base by digest, `--locked`, `WITH_SPEECH` and its
  default, no `download-binaries`); the `speech-engine` workflow runs the Rust tests, `cargo clippy` and the crate
  licence check (`scripts/check-licences.mjs` cargo mode) and keeps `speech-engine/THIRD-PARTY.md` current.
- `scripts/check-sources.mjs` (rule k) keeps `docs/sources.md` naming each speech pack, its licence and its pins.
- `server/internal/pack/manifest_speech_test.go` (one model with its voice, one config per Piper pack) and
  `server/internal/speech/piper/piper_contract_test.go` (ids equal to Piper's own) follow the contract; the
  `speech-engine` workflow installs Alpine's espeak-ng and fails unless the binary loads it.
- Review: that a new speech feature keeps the text out of logs and URLs, and that nothing in the web app starts making
  speech itself.
