# Natural voice for Say it: Kokoro speech packs, synthesized on the server (owner decisions 2026-12-09) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: superpowers:subagent-driven-development (fresh implementer per task,
> independent review on the strongest model with a licensing, process-isolation, privacy and resource-limits focus,
> one fix wave, mutation checks of at least three new tests per phase). Steps use checkbox (`- [ ]`) syntax. Work
> test-first: write the test, run it, see it fail, implement, see it pass. The owner always runs plans
> subagent-driven, but nobody dispatches an implementer until the owner says "start".
>
> Task markers:
> - **[DOWNLOAD]** needs the owner's approval of each named download first (see "Downloads that need approval").
> - **[RUST]** needs the Rust toolchain in `/home/user/qq-tools/{rustup,cargo}`
>   (`export RUSTUP_HOME=/home/user/qq-tools/rustup CARGO_HOME=/home/user/qq-tools/cargo PATH=/home/user/qq-tools/cargo/bin:$PATH`).
> - **[DOCKER]** builds or runs in a local Alpine container, because the speech engine links Alpine's onnxruntime.

**Revision 2 (2026-12-09, owner):** the voice is made **on the server, not in the browser**. The owner asked whether
the CSP change (`'wasm-unsafe-eval'`) could be avoided. In the browser it cannot, so the server makes the audio:
the browser fetches an ordinary WAV from its own qinqin server, and the CSP stays as it is. Revision 1 (an engine in
the browser: onnxruntime-web, Cache Storage, a download on each device) is replaced wholesale. What carries over:
the licences, the pinned onnx-community model sources, readings taken from the card, the zh front end following the
app's pinyin and tone-sandhi rules, jpreprocess for Japanese, the data left out on purpose, the replaced row in
`docs/sources.md`, the licence-check extensions and the contracts.

**Goal:** In a plain browser the device voice (Web Speech) cannot be captured as audio. So Say it (#492/#519) shows no
model wave when there is no recorded clip and no AI voice. This plan adds an optional **natural voice made by the
server**:

- Kokoro-82M v1.0 (voices `jf_alpha`, `jm_kumo`) for Japanese, and Kokoro-82M v1.1-zh (voices `zf_001`, `zm_010`) for
  Chinese.
- The model runs in a small sidecar process next to the Go server.
- An administrator installs the packs (the server fetches pinned upstream files and checks their SHA-256) and switches
  the voice on for the server. Learners then get a model wave in any browser and in the Android app, while online.
- Play the model plays the same audio, so you hear the wave you see.
- Spanish stays on the device voice. Offline there is no natural voice: the device voice speaks, as today.

**Architecture:**

- **The sidecar** is `qinqin-speech`, a Rust binary in a new `speech-engine/` folder. It is built from source in a
  Docker stage and shipped in the image as `/usr/libexec/qinqin/qinqin-speech`. It links nothing at build time and
  loads Alpine's `libonnxruntime.so` (MIT) at run time, through the `ort` crate's `load-dynamic` feature. It runs
  jpreprocess 0.17.0 natively, with the naist-jdic dictionary read from the speech pack's files. The Go server talks
  to it over stdin/stdout with a length-prefixed protocol, and keeps the Go binary pure Go, static and
  `CGO_ENABLED=0`.
  - **No language logic in the sidecar.** It does three things: `njd` (text → jpreprocess NJD lines), `load`
    (model + voices), and `synth` (token ids + voice + speed → float samples).
  - **Everything else is Go**, in `server/internal/speech/`, and tested with a fake engine: the ja front end (a port
    of misaki's cutlet path), the zh front end (pinyin from the card, sandhi per `docs/contracts/tones/sandhi.json`,
    misaki's `ZH_MAP`), Kokoro tokens and voice style, the NaN/silence guard, WAV encoding, the cache, the queue and
    the limits.
- **The engine is optional.** It is detected at start like Tesseract (`journal.DetectTesseract`). If it is missing,
  or no pack is installed, or the administrator switched it off, the feature is hidden.
- **The packs** are `kokoro-ja` and `kokoro-zh`, of a new pack type `speech` that builds no data package. They are
  fetched by `server/internal/fetchpack`: a list of pinned recipes, a netguard downloader, a staged install through
  `packs.Import`. An administrator starts it from Server admin → Packs → **Available to install**, or with
  `qinqin packs fetch` on a server without internet. They are stored like every pack under
  `<data>/packs/speech/<id>/<version>/`.
- **The API:**
  - `GET /api/speech` gives the status: enabled, languages, voices.
  - `POST /api/speech` takes `{lang, text | entryId, reading?, voice}` and answers `{clip, seconds}`.
  - `GET /api/speech/clips/{key}.wav` serves the clip: immutable, ETag.

  The text travels in the POST body, so it is never in a URL or a log. Clips are kept in a server-wide cache keyed
  by an HMAC of (model SHA-256, voice SHA-256, speed, token ids). The cache holds no text and no user identity, has a
  size cap with LRU eviction, and is left out of backups.
- **The web** gets a client (`lib/api/speech.ts`), a user voice choice in Settings → Audio, the admin pages, and in
  `lib/speaking/modelSource.ts` a new step `natural`. Its order is decided in D3 below.

**Tech stack:**

- Go 1.27 stdlib (`archive/tar`, `compress/gzip`, `crypto/hmac`, `os/exec`), netguard, the existing ratelimit
  package, modernc SQLite.
- Rust 1.100.1 (Alpine 3.25's `rust`/`cargo` packages in the Docker stage and CI, owner decision 2026-12-09;
  `speech-engine/rust-toolchain.toml` pins local builds; linked dynamically against musl, which is Alpine's default,
  and `.cargo/config.toml` still sets `-C target-feature=-crt-static` for rustup's musl target, since a static musl
  binary cannot dlopen): jpreprocess 0.17.0
  (BSD-3-Clause, feature `tokenizer`) and its crate tree (S1: 129 crates; MIT/Apache-2.0, `Unicode-3.0` alone in 18,
  ISC in `libloading`, Unlicense, Zlib and BSL-1.0 as options, BSD-3-Clause), and `ort` **`=2.0.0-rc.15`** (MIT OR
  Apache-2.0, `default-features = false`, features `load-dynamic`, `std`, **`api-30`**), paired by S1 with Alpine's
  onnxruntime 1.30.
- Alpine 3.25 package `onnxruntime` **1.30.0-r0** (MIT) and its dependencies (abseil-cpp Apache-2.0; protobuf and re2
  BSD-3-Clause; libgcc/libstdc++ and icu, already in the image through Tesseract); S1 lists them.
- SvelteKit 2 / Svelte 5, vitest.
- **No new npm dependency, no wasm, no cgo.**

**Spec:** none separate; this plan holds the decisions (section "Decisions"). Inputs: the owner's decisions of
2026-12-09 (the feature; then "server-side, keep the CSP"). The feasibility spike is in
`/tmp/claude-1000/-home-user-www-github-qinqin--claude-worktrees-qinqin-v0100-finish-0f5f07/b6580a62-cf75-4e2d-af15-71b300630bbb/scratchpad/tts-spike/`
(`spike/jpp-wasm/`, `spike/node/ja_g2p.mjs`, `run_ja.mjs`, `run_zh_ort.mjs`, `nan_probe.mjs`, `samples/index.txt`,
`zh_run.log`). The scratchpad may be cleared, so S0 copies what we reuse into the ledger first.

**Branch / worktree:** branch `feat/kokoro-speech` from `origin/develop`; this plan's commits are its first.
Worktree `<wt>` = the executing session's worktree. The ledger (gitignored) is
`<wt>/.superpowers/sdd/2026-12-09-kokoro-speech/progress.md`.

**Dependency on #519 (decided):** the branch starts from `develop`, not from #519's
`origin/feat/492-speaking-waveforms`.

- Phases S, A, B, C, D and F touch no file #519 changes, so they can run now.
- **Phase E (`modelSource.ts`, `SpeakPanel.svelte`, `SlideCompare.svelte`, the session's play path) starts only after
  #519 is merged into `develop`.** Then merge `origin/develop` into `feat/kokoro-speech` with `--no-ff`, never a
  rebase.
- If #519's API changes before it merges, E1 follows the merged code.

**Numbers at build time:**

- ContractVersion: **164** (A1, 2026-12-09; `develop` was at 163; #519 takes none).
- Migration: `ls server/internal/db/migrations | tail -1` + 1 (`develop`'s last is `121_offline_device_bytes.sql`, so
  probably `122`).
- Record both in the ledger and in the CHANGELOG entry.

---

## Open questions for the owner (decided 2026-12-09)

**Owner decisions (2026-12-09):**

1. **Yes:** the natural voice reads every play button (task E3 runs).
2. **Yes, conditionally:** the image includes the engine by default (`WITH_SPEECH=1`) if S1 measures ≤ 60 MB and the
   vulnerability scan finds no unfixed HIGH/CRITICAL issue. S1 measured **≈ 57.7 MB** in the published image (see S1
   results). **Scan gate (owner, 2026-12-09):** CI's `security.yml` scan of the image built in B3 decides. Any unfixed
   HIGH/CRITICAL finding keeps `WITH_SPEECH` default off until it is fixed. There is no local Trivy database update.
   (Clarified for B3: B3 ships the default as `1`, and a finding in that scan switches it to `0` until fixed.)
3. **Order on every platform:** clip → AI voice → server natural voice → Android device audio → none.

The questions as they were put, with the recommendations the owner accepted:

1. **(a) Should the natural voice read every play button, not only Say it?** **Recommendation: yes, as task E3,
   after E1/E2.** When the server offers it and the learner is online, it speaks wherever a play button would
   otherwise use the device voice: the entry page and the cards. It never replaces a recorded clip or the AI voice.
   Offline, or on any failure, the device voice speaks as today. The learner can turn it off with the voice choice
   "Device voice only".
   - Why: one consistent, better voice everywhere, and most words become cache hits after their first play.
   - Cost: server CPU, bounded by the queue and the per-user limits.
2. **(b) Should the published image include the speech engine (`WITH_SPEECH=1` by default)?** The engine is the
   sidecar (2.4 MB) plus Alpine's `onnxruntime` and its libraries. S1 measured ≈ 57.7 MB on top of the image's
   Tesseract layer (≈ 68.6 MB with `WITH_OCR=0`; about 21 MB to download).
   That is over your 20 MB line, which is why it gets its own build argument. **Recommendation: yes, default on,
   if S1 measures ≤ 60 MB and Trivy reports no unfixed HIGH/CRITICAL finding in those packages.**
   - Without it, an admin of the published image cannot install the packs without building the image themselves.
   - The engine is inert until an admin installs a pack and the switch is on: no process runs and no port opens.
   - `--build-arg WITH_SPEECH=0` leaves it out.
   - If S1 measures more than 60 MB, I recommend default off, with an Admin-deploying note on how to build it in.
3. **(c) The order on Android.** You stated clip → AI voice → Android device audio → server voice. **Recommendation:
   clip → AI voice → server natural voice (online, enabled) → Android device audio → none, on every platform.**
   - The comparison is fairest when the model is the same voice on the phone and on the desktop: the pitch line and
     the timing the learner learns from don't change with the device.
   - Kokoro sounds better than many phones' installed voices, and some phones have no zh or ja voice at all.
   - A clip made once is cached on the server and served to the next learner.
   - The phone's voice stays the fallback offline and when the server is busy or fails, so nothing is lost.

---

## Decisions (licensing first, then the best UX, then the more private/secure option)

### D1. How the server runs the models: a sidecar process (decided)

What the server is today (read 2026-12-09):

- The `build` stage compiles `CGO_ENABLED=0 go build -trimpath`, "pure Go, no CGO, so the binary is static".
- The image is Alpine 3.25. CI builds one linux/amd64 image: there is no `platforms:` in `build.yml`.
- Releases attach no server binaries, only the add-on zips. Developers and e2e run `go build` without cgo.
- There is a precedent for a native helper: Tesseract, an external binary that `journal.DetectTesseract` finds at
  start, run with `exec.CommandContext` with a concurrency semaphore, a timeout and a queue wait.

| Option | Verdict |
| --- | --- |
| **cgo + onnxruntime C library in the Go binary** (for example the MIT `onnxruntime_go`) | **Rejected.** It ends the static `CGO_ENABLED=0` build for everyone: e2e, dev and CI builds would need a C toolchain and the library. The model's memory and any native crash would live inside the server process. |
| **wazero (pure Go, Apache-2.0) for the G2P wasm, plus native ORT for the model** | **Rejected.** wazero solves only the G2P. The model still needs native onnxruntime, so this means cgo again, or `purego` dlopen, which is fragile on musl and still loads native code into the server. Two runtimes for one feature. |
| **A sidecar process: Rust, with jpreprocess natively and the `ort` crate loading Alpine's `libonnxruntime.so` dynamically**, talking over stdin/stdout | **Chosen.** |

Why the sidecar:

- **Simple:** the Go build is unchanged; the server only gains an optional helper, exactly as with Tesseract. Without
  the binary the feature is hidden.
- **Secure:**
  - native code (ORT, the model parser) runs in another process. A crash, a leak or an exploit there does not touch
    the server's memory or its database handle;
  - the sidecar gets only the pack's files, through absolute paths in its `load` message, and an empty environment;
  - it opens no socket. stdin/stdout is the only channel, so no port is exposed even inside the container;
  - its output is size-capped by the Go reader.
- **Memory:** a loaded model takes about 0.3 GB (ja int8) to 0.4 GB (zh int8) peak RSS in the native sidecar (S1;
  the spike's 0.6–0.9 GB was Node + wasm). The process starts on the first request for its language and exits after
  10 minutes idle, which returns the memory. One process per language.
- **Licences:**
  - `ort` is MIT OR Apache-2.0. With `default-features = false` it downloads **no** prebuilt binary at build time; the
    `download-binaries` feature (pyke's CDN) is never enabled, and a `cargo tree -e features` check enforces it.
  - onnxruntime comes from Alpine's own package (MIT, built by Alpine for musl, on x86_64 and aarch64, so a future
    arm64 image works).
  - jpreprocess and naist-jdic are BSD-3-Clause.
- **The dictionary** is read natively from the pack's directory (`SystemDictionaryConfig::File`), so no wasm and no
  bytes-ABI are needed.

**Rust toolchain in builds (decided by the owner 2026-12-09, option a below):** the Docker stage `speech` is
`FROM alpine:3.25@sha256:69447917796609cfd4bc55d0e4989e311549510ca3c5ee4eb768e25dce5f78bc` (the runtime's own pinned
base), runs `apk add --no-cache rust cargo onnxruntime-dev` (Alpine's Rust **1.100.1-r0**; `onnxruntime-dev` checks the
headers and the version, 1.30.0), and builds with `cargo build --locked --release`. Alpine's `cargo` has no rustup, so
`speech-engine/rust-toolchain.toml` only pins local developer builds; the stage checks `rustc --version` reports
1.100.1.

> **S1 correction (2026-12-09; decided by the owner the same day: option a):** there is **no `rust:*-alpine3.25` image** yet (newest: `rust:1.100.1-alpine3.24`
> `@sha256:18f976945a72e7862f00f6aa3b3c96e4abb0db4316dbb098498b0eb1b936c915`), and Alpine 3.24's `onnxruntime-dev` is
> 1.24.4, not the runtime's 1.30.0, so a headers check there checks the wrong version. S1 built in the 3.24 rust image
> (with `-crt-static` off) and the binary ran on Alpine 3.25 against ORT 1.30. Two ways for B3:
> (a) `FROM alpine:3.25@sha256:6944…78bc` (the runtime's own pinned base) + `apk add rust cargo onnxruntime-dev`
> (Alpine 3.25 packages Rust **1.100.1-r0**, Apache-2.0 OR MIT; headers match 1.30; dynamic musl by default); or
> (b) the 3.24 rust image pinned by digest, without the headers check, the version check moved to the run-time `hello`.
> **Decided: (a)** (one base, one Alpine release, Dependabot already tracks it). DL1 is that base plus Alpine's
> `rust`/`cargo` packages instead of the rust image.
> The binary dlopens `/usr/lib/libonnxruntime.so.1` (the runtime package has no unversioned `.so`; that symlink is in
> `-dev`), so `ORT_DYLIB_PATH` defaults to that path.
> The session is created with `GraphOptimizationLevel::Level3`, never ORT's default `All`: with `All`,
> `model_q8f16.onnx` segfaults in session creation on Alpine's ORT 1.30 (S1, reproducible at 1 and 2 threads). The
> chosen int8 model works with either level; Level3 stays pinned as the safe setting.
The final stage installs `onnxruntime` (run time) and copies the binary. For non-Docker installs, `make speech-engine`
needs Rust and a system onnxruntime (documented). The CI workflow `speech-engine.yml` builds and tests inside the same
Alpine image.

### D2. The packs and how they reach the server

- **Pack ids `kokoro-ja` and `kokoro-zh`**, type `speech`, format `kokoro-onnx-1`, `package: null`: clients download
  nothing. They are stored like every installed pack, under `<data>/packs/speech/<id>/<version>/`. The admin list
  shows "Kokoro Japanese voice" and "Kokoro Chinese voice".
- **Fetched by the server, pinned.** `server/internal/fetchpack/recipes.json` is embedded in the binary and lists:
  - every file's HTTPS URL (Hugging Face `resolve/<commit>/…`, the GitHub release download), its exact byte size and
    its SHA-256;
  - for an archive, the members to extract, each with its name, size and SHA-256;
  - the pack's licence texts, which are committed (texts only) and embedded.

  The download goes through a netguard client: HTTPS only, at most 5 redirects, every hop to a public address, the
  reader capped at the pinned size, the hash checked while streaming. It writes into a stage that `packs.Import`
  installs. Any mismatch stops the install and leaves nothing behind.
- **Two ways to install.** Server admin → Packs → **Available to install**, with the licence check box as for
  uploads. Or `qinqin packs fetch <id> --out <dir>` followed by `qinqin seed --packs <dir>`, for servers without
  internet.
- **Nothing is fetched on its own.** An outbound fetch happens only when an administrator asks.
  `QINQIN_PACK_FETCH=off` hides Available to install.
- **Sources (unchanged from revision 1, re-checked 2026-12-09):**
  - **Japanese:** onnx-community `Kokoro-82M-v1.0-ONNX` at commit `1939ad2a8e416c0acfeecc08a694d14ef25f2231`
    (Apache-2.0), with voices `jf_alpha`/`jm_kumo` and `tokenizer.json`. **Model (owner, 2026-12-09):**
    `onnx/model_quantized.onnx` (int8, 92 MB). The q8f16 and fp32 variants are dropped.
  - **Chinese:** onnx-community `Kokoro-82M-v1.1-zh-ONNX` at commit `6cc0f0d2ebe369a68b0df87c2b65c1af8c0ac3e3`
    (licence metadata `apache-2.0`): **`onnx/model_quantized.onnx` (int8, 127 MB; owner, 2026-12-09; fp32 dropped)**,
    voices `zf_001`/`zm_010` as separate files, and `tokenizer.json`. This is the official conversion instead of
    sherpa's repack: nothing is sliced out of a `voices.bin`, and no tarball carries GPL espeak-ng-data. The sherpa
    `kokoro-int8-multi-lang-v1_1` stays rejected (GPL espeak-ng-data in its tarball, an unknown `lexicon-zh.txt`, a
    repack).
  - **Japanese G2P dictionary:** jpreprocess's own release asset
    `https://github.com/jpreprocess/jpreprocess/releases/download/v0.17.0/naist-jdic-jpreprocess.tar.gz`
    (16,484,063 bytes, SHA-256 `d4eeca55d17830325c8d837f12dd003c60d9ccc2ed89dabbbe6fb02c1e275a74`, S1). Its MD5
    `ec4d403e63de62ad6ae0a3d25b50c9f4` matches the crate's `prebuilt.json`. Only the nine dictionary files are
    extracted (`metadata.json`, `char_def.bin`, `matrix.mtx`, `dict.trie`, `dict.vals`, `dict.valsidx`, `unk.bin`,
    `dict.wordsidx`, `dict.words`, 44,450,262 bytes), each pinned. In the archive they are named
    `naist-jdic/<file>`, and there is one directory entry `naist-jdic/`, which the extractor skips (a directory, no
    data). Any other member, a link or a `..` path is refused.
- **Runtime-version coupling is no longer an issue.** The sidecar and onnxruntime come from the same image as the
  server. The sidecar reports `{protocol, ortVersion, jpreprocess}` on `hello`, and the server refuses a protocol it
  does not know (feature hidden, admin told why).
- **Backups.** Speech pack files and the clip cache are left out of server backups; everything can be fetched or made
  again. A restored server whose pack files are missing marks the pack "Files missing: reinstall" and does not fetch
  on its own.

### D3. The API, the cache and the limits

- **`GET /api/speech`** (signed in, read tokens allowed) answers
  `{enabled, languages: [{lang, voices: ["female","male"], pack: {id, version, licence, attribution}}], maxTextRunes}`.
  `enabled` is false when the engine is missing, no pack is installed, or the admin switch is off; the web then hides
  everything.
- **`POST /api/speech`** (signed in, a full session, no access tokens; maintenance class `deny`, since it writes the
  cache) takes the body `{lang, text?, entryId?, reading?, voice: "female"|"male"}`. Exactly one of `text` and
  `entryId` is given.
  - **With `entryId`** the server reads the entry's written form and its first reading of the language, after the
    same visibility check as `GET /api/entries/{id}` (a hidden entry gives 404).
  - **With `text`** it takes the text and an optional `reading` (the card's pinyin or kana).
  - **Normalising and limits.** The text is NFC-normalised, trimmed and whitespace-collapsed. It may have at most
    **200 code points** (else 413 `speech_too_long`), and the token ids at most **400** (Kokoro's limit is 510;
    else 413 `speech_too_long`).
  - **Success** is 200 `{clip: "/api/speech/clips/<key>.wav", seconds}`.
  - **Errors:** 404 `speech_unavailable` (disabled, or no pack for `lang`), 422 `speech_no_reading` (zh text without
    pinyin that the lexicon cannot read), 429 `rate_limited` with `Retry-After`, 503 `speech_busy` with
    `Retry-After: 5` (queue full or the wait timed out), 502 `speech_failed` (engine error, NaN after the retry).
- **`GET /api/speech/clips/{key}.wav`** (signed in, read tokens allowed) serves the cached WAV. `{key}` must match
  `^[0-9a-f]{64}$`. Headers: `Content-Type: audio/wav`, `ETag: "<key>"`,
  `Cache-Control: private, max-age=31536000, immutable`, `X-Content-Type-Options: nosniff`, Range with
  `http.ServeContent`. An evicted clip gives 404 `speech_clip_gone`, and the client asks again with POST. The web
  fetches clips with its token and plays them from object URLs, as it does recordings (`lib/audio/source.ts`).
  The browser's HTTP cache can reuse them; the service worker is not changed.
- **The cache key** is HMAC-SHA256 under a key derived with `secretbox`'s label derivation (label
  `qinqin-speech-cache-1`; A1 replaced the earlier HKDF wording) from `QINQIN_SECRET`, over
  `model sha256 | voice sha256 | speed | token ids`. So identical speech is made once for everyone, and a key cannot
  be computed outside the server.
  - Rows `speech_clips(key, bytes, seconds, model_sha, voice_sha, created_at, used_at)` hold **no text and no user
    id**. Files are stored at `<data>/speech-cache/<k[:2]>/<k>.wav`.
  - Cap: `QINQIN_SPEECH_CACHE_MB` (default 500); the least recently used clips go first.
  - There is no `X-…: hit` header. A timing difference between a hit and a miss remains (someone could learn that the
    same text was spoken before on this server); `docs/contracts/speech/README.md` documents this as accepted. The
    content is mostly dictionary words, and nothing ties a clip to a person.
- **Queue and limits** (in `docs/contracts/speech/api.json` `limits`):
  - one synthesis per process at a time, and one process per language;
  - per user at most 1 request in flight: a second waits behind it;
  - a global queue of 16 waiting requests, each waiting at most 15 s (then 503 `speech_busy`);
  - synthesis timeout 30 s, after which the sidecar is killed and restarted on the next request;
  - rate limits per user and rolling hour: 120 new syntheses (misses) and 1,200 requests in all (hits cost little but
    are counted, against scraping).
- **Quality guard.** If the samples are all non-finite, or near silence (RMS < 1e-4), the server retries once with
  `.` appended to the phonemes. After a second failure it answers 502 `speech_failed`, and the client falls through to
  the next source. Up to 1 % non-finite samples are zeroed. Leading and trailing silence is trimmed to 50 ms.
- **Format.** WAV, 16-bit PCM, mono, 24 kHz: a one-second word is about 48 KB. No Opus: no encoder with a clean licence
  is in the image or in Go's standard library today, and adding libopus is not worth it for clips this short. The
  response field `clip` carries the extension, so a later format change is compatible.
- **Privacy:**
  - the text is only in the POST body;
  - no log line, error message or metric carries it: the request log prints method, path, status and time; speech
    errors log only codes, the language and the token count;
  - a test asserts that a POST with a marker text leaves the marker in no log output;
  - the sidecar's stderr is read, capped and logged only as a line count and error codes, never echoed.

### D4. Settings

- **Server (admin).** Server admin → Speech, one switch "Offer the natural voice" (default on once a pack is installed
  and the engine is present). It is stored like the other server settings, and next to it:
  - the state of each language: installed or not, engine present or not, process running or idle;
  - the notes "Each language uses about 400 MB of memory while it is loaded (it unloads after 10 minutes idle)",
    "Making a word takes about a second of CPU", "Clips are cached (up to 500 MB)" (S1: 0.3–0.4 GB peak RSS with
    int8; a one-second word took about 0.75 s on the dev machine; re-check the numbers after the model choice);
  - **Empty cache**.

  The engine's environment settings live in `internal/config` and are documented in
  `docs/wiki/Admin-environment-variables.md`:

  | Variable | Default |
  | --- | --- |
  | `QINQIN_SPEECH_ENGINE` | `/usr/libexec/qinqin/qinqin-speech` |
  | `QINQIN_SPEECH_THREADS` | 2 |
  | `QINQIN_SPEECH_IDLE` | `10m` |
  | `QINQIN_SPEECH_CACHE_MB` | 500 |
  | `QINQIN_PACK_FETCH` | `on` |
- **Learner.** Settings → Audio (workspace settings, next to `audioDeviceVoice`) gets `naturalVoice`: `female`
  (default), `male` or `off`, with the label "Natural voice (from the server)" and a play-a-sample button. The control
  shows only when `GET /api/speech` says `enabled` and the workspace's language has a pack. No download, no size, no
  per-device state.
- **Offline.** No natural voice offline. The settings line says so ("Needs a connection to your server. Offline, your
  device's voice speaks."), and Say it falls through to the next source. Clips already played this session stay
  playable from the session's clip cache.
- **i18n.** en, de and ja are drafted in `messages/*.json`, with notes in `notes.json`; the de and ja drafts are listed
  in `docs/i18n/de/REVIEW.md` and `docs/i18n/ja/REVIEW.md`.

### D5. Say it integration

- **Source order.** `modelSources`: clip → AI voice → **natural** (the server voice) → Android device audio → none, per
  open question 3. The natural voice counts when `GET /api/speech` enabled it for the language, the learner's
  `naturalVoice` is not `off`, and the text is not empty. Offline, or on any failure, it falls through.
- **Label:** en "Model · natural voice", de "Vorlage · Sprachmodell", ja "お手本・音声モデル"
  (`study.speaking.slide.modelNatural`).
- **What you see is what you hear.** Play the model plays the same clip. The session's clip slots
  (`ClipCache`) hold the natural-voice clip just as they hold the AI voice's, so one POST serves both the wave and the
  play.
- **Readings.** The request carries the card's reading: `CardAudio` gains `reading?` and `entryId?`. On a card the web
  sends `entryId`, so the server uses the dictionary reading (right for 今日/きょう and for polyphones such as
  银行/yínháng). Free text (Say it on a page) sends `text` and, when known, `reading`. Without a reading:
  - ja uses jpreprocess;
  - zh reads the text with the server's installed zh dictionaries (longest match, the first reading); if a character
    stays unread, the answer is 422 `speech_no_reading`.

### D6. Licensing and documentation (phase F, except the licence texts phase C needs)

| Component | Licence | Where it is credited |
| --- | --- | --- |
| Kokoro-82M v1.0 weights, voices, tokenizer (hexgrad; ONNX by onnx-community) | Apache-2.0 | pack `LICENSE`, `NOTICE.md` and `ATTRIBUTION.md` (from the recipe), the Sources page, `docs/sources.md` |
| Kokoro-82M v1.1-zh weights, voices, tokenizer | Apache-2.0 | same, plus the model card's credit for LongMaoData (the Chinese data) |
| The CC BY audio in Kokoro v1.0's training data: Koniwa (`tnc`, CC BY 3.0), SIWIS (CC BY 4.0) | CC BY (the model card's own credit) | `ATTRIBUTION.md` of `kokoro-ja`, the Sources page |
| Synthetic training audio from closed TTS models (model card) | no terms on us; a provenance caveat | `docs/sources.md` states it, with the owner's decision of 2026-12-09 |
| naist-jdic in jpreprocess's build, NAIST | BSD-3-Clause style (the crate's `NOTICE.txt`) | `LICENSES/kokoro-ja/NAIST-JDIC-NOTICE.txt` in the pack (committed verbatim, embedded) |
| jpreprocess 0.17.0 and the sidecar's crate tree | BSD-3-Clause; the rest MIT/Apache-2.0/Unicode-3.0/Unlicense/BSL-1.0 | `speech-engine/THIRD-PARTY.md` (generated from `cargo metadata`); the image's `/usr/share/licenses/qinqin-speech/`; the new `check-licences.mjs cargo` mode |
| `ort` crate (pyke) | MIT OR Apache-2.0 | same |
| onnxruntime 1.30.0 (Alpine package) and its run-time dependencies (S1, APKINDEX `L:`): abseil-cpp 20260817.0 (48 sub-packages) Apache-2.0; protobuf 31.1 (`libprotobuf-lite`, and through Alpine's `protobuf` package also `libprotobuf`, `libprotoc`, `protoc`) BSD-3-Clause, with utf8_range (MIT, Yibo Cai and Google) compiled into `libprotobuf` (found in B3 via `protoc --notices`); re2 2025.11.05 BSD-3-Clause; already in the image through Tesseract: libgcc/libstdc++ 15.2.0 (Alpine: "GPL-2.0-or-later AND LGPL-2.1-or-later", with the GCC Runtime Library Exception) and icu 78.3 (ICU). No libgomp. | MIT and the listed licences | `LICENSING.md` (the image section), `docs/sources.md`. Alpine packages install **no** licence files (S1), so B3 copies the onnxruntime, abseil, protobuf and re2 licence texts into `/usr/share/licenses/qinqin-speech/` (from the `-dev`/source package or committed texts). **As built:** committed texts in `speech-engine/licences/alpine/` (resolved 2026-12-09, owner-approved download); utf8_range's MIT text is committed as `alpine/utf8_range-LICENSE.txt` and also ships in `alpine/protobuf-NOTICES.txt`, which the `speech` stage writes with `protoc --notices` |
| misaki (hexgrad): the cutlet path for ja and `ZH_MAP` and the zh rules, ported into Go | Apache-2.0 (cutlet originally MIT, Paul O'Leary McCann; zh_frontend adapted from PaddleSpeech, Apache-2.0) | file headers in `server/internal/speech/frontend/`, a `LICENSE-misaki` (Apache-2.0 text) and `NOTICE` there; **`LICENSING.md` "The code: MIT" gains this folder as an exception, as for the lemma tables and themes**; the Sources page "Speech front ends" |

- **Left out on purpose (unchanged):** misaki's `ja_words.txt` (spacing only, provenance not stated); pypinyin's and
  phrase-pinyin-data's phrase tables (MIT on the repository, but scraped from zdic.net and taken from CC-CEDICT);
  sherpa's `lexicon-zh.txt` (provenance unknown). Chinese readings come from the card or from the server's installed
  dictionaries; no new pinyin data is added.
- **Documentation to update:**
  - `docs/sources.md`: replace the **Kokoro-82M "REJECT for v1"** row in "Audio" with the owner's decision, and add a
    section "Speech packs (natural voice)".
  - `LICENSING.md`: a section "Speech packs (Kokoro): Apache-2.0", the Rust line in "Dependencies", the onnxruntime
    image line and the misaki exception.
  - The Sources page, `docs/releases/NEXT.md`, the wiki, `docs/ROADMAP.md` and an architecture record.

### D7. Tests (summary; each task names its own)

- **Go:**
  - the recipes (pinned, HTTPS, forms, licence texts);
  - the downloader against `httptest`: size and hash mismatch, a private-address redirect, a tarball with `..`, a link
    or an extra member, cancel, busy;
  - the manifest; the engine detection; the process manager, with a fake engine built from the test binary (the
    helper-process pattern): lazy start, idle exit, crash and restart, timeout and kill, the output cap, an unknown
    protocol;
  - the ja front end (`ja-g2p.json`, NJD lines from the fixture); the zh front end (`zh-g2p.json`, sandhi against
    `tones/sandhi.json`); tokens and style; the NaN guard and retry; WAV;
  - the cache: the key is an HMAC, nothing personal is stored, LRU eviction at the cap, a concurrent miss for the same
    key synthesizes once;
  - limits: per-user in flight, queue full, wait timeout, rate limits;
  - routes and authz; the entry visibility for `entryId`; the log privacy test; the backup exclusion; the reconcile
    for missing files.
- **Rust:**
  - protocol framing (the length cap, malformed input gives an error frame and no panic);
  - `njd` against the fixture with the dictionary directory in `QQ_NAIST_JDIC_DIR` (CI fetches DL4, cached);
  - `synth` only when `QQ_KOKORO_DIR` is set (never in CI).
- **Web:** the API client (`Wire<T>` contract test, #419); the voice setting; the admin pages; the source order and
  the label; Play the model sharing the clip.
- **End to end (CI):** with the **fake engine** (`server/cmd/qinqin-speech-fake`, test-only: speaks the protocol, gives
  a 0.5 s sine) and a fake pack. No model in CI.
- **Repository:** `check-sources`, `check-licences` (npm, go, cargo), `dockerfile.test.mjs`, the history scan.

### D8. Contracts

- A new folder `docs/contracts/speech/`.
- `packages/pack-types.json` gets the `speech` type with `package: null` (in C1, with the server's table); the speech
  pack manifest is `speech/manifest.json`; no catalogue or package schema change.
- `audio/ai-voice.json` `order` gains `natural`.
- `settings/workspace-settings.json` gains `naturalVoice`.
- `auth/errors.json` gains the speech and fetch codes.
- One CHANGELOG entry and one ContractVersion bump, in A1. Later tasks on the branch add to the same entry, with no
  second bump.

---

## Pinned upstream inputs

Checked on 2026-12-09 against the Hugging Face API (LFS SHA-256s). The spike's local `model_q8f16.onnx`,
`jf_alpha.bin`, `jm_kumo.bin` and v1.0 `tokenizer.json` were hashed and match. **S1 (2026-12-09) downloaded DL4, DL5,
DL6 and DL8 at the pinned URLs: every byte count and SHA-256 below matches, and the former "first fetch" values are
filled in.** The owner chose the int8 `model_quantized.onnx` for both languages on 2026-12-09, so the q8f16 and fp32
candidate rows are dropped.

| Pack | File | URL (prefix `https://huggingface.co/`) | Bytes | SHA-256 |
| --- | --- | --- | --- | --- |
| kokoro-ja | model (int8) | `onnx-community/Kokoro-82M-v1.0-ONNX/resolve/1939ad2a8e416c0acfeecc08a694d14ef25f2231/onnx/model_quantized.onnx` | 92,361,116 | `fbae9257e1e05ffc727e951ef9b9c98418e6d79f1c9b6b13bd59f5c9028a1478` |
| kokoro-ja | voice jf_alpha | `…/voices/jf_alpha.bin` | 522,240 | `56b479360aad9f367aeb8cef908f9201cf48b4555e488c5f4590c9dfcd978bb6` |
| kokoro-ja | voice jm_kumo | `…/voices/jm_kumo.bin` | 522,240 | `09e959d239724c734d65661f06f14cdabcddfd476bfaaad905a937099ae9e64f` |
| kokoro-ja | tokenizer | `…/tokenizer.json` | 3,497 | `77a02c8e164413299b4b4c403b14f8e0e1c1b727db4d46a09d6327b861060a34` (confirmed at the pinned commit, DL8) |
| kokoro-ja | G2P dictionary | `https://github.com/jpreprocess/jpreprocess/releases/download/v0.17.0/naist-jdic-jpreprocess.tar.gz` | 16,484,063 | `d4eeca55d17830325c8d837f12dd003c60d9ccc2ed89dabbbe6fb02c1e275a74` (members below) |
| kokoro-zh | model (int8) | `onnx-community/Kokoro-82M-v1.1-zh-ONNX/resolve/6cc0f0d2ebe369a68b0df87c2b65c1af8c0ac3e3/onnx/model_quantized.onnx` | 127,356,597 | `a39469be791eeaa3089c1ed5e58b8731d1f2462ea0e7dae2bc44388e58f973d8` |
| kokoro-zh | voice zf_001 | `…/voices/zf_001.bin` | 522,240 | `0a89ec12bb93fb9c74077924daf02568baad64e1f869389f5aaee01a386035f8` |
| kokoro-zh | voice zm_010 | `…/voices/zm_010.bin` | 522,240 | `73b088f7e0dc47adca4d6a642ee68843df90ff56ec2800c29d96609989d6de0a` |
| kokoro-zh | tokenizer | `…/tokenizer.json` | 4,944 | `5715a60b09d5e4b9074435d68c6ccd5675b9d48b220e109fdea3cda681e23d15` (git blob `247f772cbeee4f318601334cccf0c15b92914bfc`, checked) |

The dictionary archive's members (S1; archive names carry the `naist-jdic/` prefix):

| Member | Bytes | SHA-256 |
| --- | --- | --- |
| `naist-jdic/metadata.json` | 760 | `aafe076426ca4770b6ec895cd9a33100472c2e6b035ee662eec305e3a2256c36` |
| `naist-jdic/char_def.bin` | 2,360 | `ea2a920d9543b1cca9c55bff6f5b130b022e59eb6448d943fbf566c304f33d33` |
| `naist-jdic/matrix.mtx` | 3,792,264 | `a64b58ac89b2ca21f3ae6c56ca772f8d4488cc636f47b821b4cca9c0c67c95d2` |
| `naist-jdic/dict.trie` | 10,582,324 | `59ac0fe43bfaaa96ad3c08c6fb030b80196e51f50f40582563c47f17bb75f42b` |
| `naist-jdic/dict.vals` | 7,889,020 | `cbc03894dc18ff492aef6785d5fa7abd0f6fe614092906b49df00a6fa34caf09` |
| `naist-jdic/dict.valsidx` | 2,710,696 | `f071e5ae155326f8e8c3d7322ff897ebabe4d26dd119f826e54df52dcc32e5ab` |
| `naist-jdic/unk.bin` | 2,492 | `1ff6b44ab3145cd8ac731b9cb0500804feae5fa257aee8bc78a65a8dc80bb454` |
| `naist-jdic/dict.wordsidx` | 3,155,608 | `e6024e16879c7758daf960dc2c0e5733a6186c78cd26712eb7a55e4c3d70b240` |
| `naist-jdic/dict.words` | 16,314,738 | `2bdcb40c3e92c14544e83c14eef5dd119c01fadc21842e2520519a887b0040c2` |

**Licence texts committed under `server/internal/fetchpack/licences/`** (verbatim; a byte-compare test runs on the
maintainer's machine and writes nothing):

- Apache-2.0;
- jpreprocess `LICENSE` at v0.17.0;
- `crates/jpreprocess-naist-jdic/NOTICE.txt` at v0.17.0 (also in the cargo registry's
  `jpreprocess-naist-jdic-0.17.0/NOTICE.txt`);
- `KOKORO-ATTRIBUTION.md`, written by us, quoting the model cards: Koniwa CC BY 3.0, SIWIS CC BY 4.0, LongMaoData.

**Server disk:** kokoro-ja is about 138 MB and kokoro-zh about 128 MB (int8). Add the clip cache (500 MB cap by
default).

## Downloads that need approval (owner, one by one)

| Id | What | Source | Size | Needed by |
| --- | --- | --- | --- | --- |
| DL1 | S1: `rust:1.100.1-alpine3.24` pinned by digest (done). From B1 on (owner, 2026-12-09, option a): the runtime's pinned `alpine:3.25` base plus Alpine's `rust`/`cargo` 1.100.1-r0 packages | Docker Hub; Alpine main/community repository (via `apk`) | about 8 MB + about 250 MB of packages | S1, B1–B3 (local container builds; CI pulls its own) |
| DL2 | Alpine packages `onnxruntime`, `onnxruntime-dev` and their dependencies | Alpine community repository (via `apk` in the container) | about 30–60 MB | S1, B3 |
| DL3 | crates.io sources for `speech-engine` (jpreprocess tree, `ort`, `ort-sys`, serde) via `cargo fetch --locked` | crates.io | about 40 MB (jpreprocess's tree is mostly in the local registry already) | S1, B1 |
| DL4 | `naist-jdic-jpreprocess.tar.gz` | GitHub jpreprocess release v0.17.0 | 15.7 MB | S1, B2 (CI cache), C2 (recording the SHA-256) |
| DL5 | Kokoro v1.0 `model_quantized.onnx` (q8f16 and both ja voices are already in the spike) | onnx-community/Kokoro-82M-v1.0-ONNX @1939ad2a | 92.4 MB | S1 |
| DL6 | Kokoro v1.1-zh `model_quantized.onnx`, `tokenizer.json`, `voices/zf_001.bin`, `voices/zm_010.bin` | onnx-community/Kokoro-82M-v1.1-zh-ONNX @6cc0f0d2 | 127.4 MB + 1 MB + 5 KB | S1 |
| DL7 | ~~The fp32 `model.onnx` for ja and/or zh~~ **Not needed** (owner, 2026-12-09: int8 for both languages) | — | — | — |
| DL8 | v1.0 `tokenizer.json` at the pinned commit (the hash check) | onnx-community/Kokoro-82M-v1.0-ONNX @1939ad2a | 3.5 KB | C2 |
| DL9 | The real-app check: the server fetches both packs on a scratch instance | the sources above, through the server | about 270 MB (int8) | F4 |

CI downloads only DL1 and DL2 (inside the Docker and speech-engine jobs), DL3 (the cargo cache) and DL4 (cached by its
SHA-256). No model file is ever downloaded in CI.

---

## Gates

- **Go** (under the lock, proxies unset, the packages touched):
  `cd <wt>/server && flock /tmp/qinqin-go.lock env -u HTTPS_PROXY -u HTTP_PROXY -u https_proxy -u http_proxy -u NO_PROXY -u no_proxy GOTOOLCHAIN=auto GOFLAGS=-buildvcs=false sh -c 'gofmt -l . ; go vet <pkgs> && go test -count=1 -p 2 -timeout 30m <pkgs>'`.
  - `gofmt -l` prints nothing.
  - Run `-race` on `./internal/fetchpack` and `./internal/speech/...` (the process manager, the queue, the cache).
  - Run one full `./...` before the last commit of phase C.
  - Always `CGO_ENABLED=0`: a test asserts the server builds that way (D1).
- **Rust [RUST][DOCKER]:** `docker run --rm -v <wt>:/src -w /src/speech-engine -e QQ_NAIST_JDIC_DIR=/dict -e QQ_KOKORO_DIR=/kokoro -v <naist-jdic dir>:/dict:ro -v <kokoro dir>:/kokoro:ro alpine:3.25@sha256:69447917796609cfd4bc55d0e4989e311549510ca3c5ee4eb768e25dce5f78bc sh -c 'apk add --no-cache rust cargo rustfmt rust-clippy onnxruntime onnxruntime-dev && cargo fmt --check && cargo clippy --locked --all-targets -- -D warnings && cargo test --locked && cargo build --locked --release'`
  (the runtime's own base with Alpine's Rust 1.100.1 packages, owner decision 2026-12-09). **B1 correction:** the
  Alpine 3.25 package is `rust-clippy`, not `cargo-clippy` (`rustfmt` is right). The whole worktree is mounted, not
  only `speech-engine/`, because the tests read their fixtures from `docs/contracts/speech/`. The two read-only
  mounts make the `njd` and `synth` tests run instead of skipping (`<kokoro dir>` holds `model_quantized.onnx` and
  `voices/` with the two voice files).
  Outside the container, `cargo fmt --check` and `cargo clippy` also run with the local toolchain (B1: the local
  1.100.1 toolchain has no `rustfmt`/`clippy` components and adding them is a download outside DL1–DL9, so B1 ran
  both only in the container).
- **Web:** `npm --prefix <wt>/apps/web ci` once. Per web task, `run check`, `test` and `run build`; read the exit
  codes, never `| tail`. Run the full vitest with Node 26
  (`PATH=/home/user/qq-tools/node-v26.13.1-linux-x64/bin:$PATH`) before the last commit of a phase.
- **Routes:** after every route change, run `UPDATE_ROUTES_FIXTURE=1` for the route-walk and PWA fixture tests, make a
  deliberate classify decision (the speech routes are `bypass` in the service worker), run
  `node scripts/gen-api-docs.mjs`, and check that `--check` exits 0. Routes are rows in an `area_*.go` file with
  declared access (#417), read the caller with `userOf(r)`, and need a maintenance class, the authz matrix and
  `access_order_test.go`.
- **Repository:** `node scripts/check-sources.mjs`, `node --test scripts/*.test.mjs` and the
  `node scripts/check-licences.mjs` modes (`npm`, `go`, and `cargo` after B2) all exit 0.
- **No local browser automation.** Playwright runs only in CI, with the fake engine.
- **Commits:** one per task, explicit `git add <paths>`, a conventional message (`feat(speech): …`) with no
  attribution lines. Never push, merge (except the planned local `develop` merge in E0), tag, write to GitHub, or use
  `git stash`. `git status` is clean after each task.

## Global constraints

- **Nothing large is committed.** No model, voice, tokenizer, dictionary, built binary or generated audio. Add to
  `.gitignore`: `/plugins/data-speech/` and `/speech-engine/target/`. Add to `.dockerignore`: `plugins/data-speech` and
  `speech-engine/target`. The history scan in F4 prints nothing:
  `git log --all --name-only --format= | grep -Ei '\.(onnx|wav)$|voices/.*\.bin$|naist-jdic.*\.tar'`.
- **Test fixtures are text.** NJD lines and phoneme strings are a few lines derived from naist-jdic output
  (BSD-3-Clause, credited in the fixture README). Tokenizer subsets are hand-written. Voices are generated
  `Float32Array`s with a known pattern.
- **The browser talks only to its own server, and the CSP is unchanged.** The security headers files are not touched
  by this plan, and a test asserts `AppPolicy` has no `wasm-unsafe-eval`.
- **No user identity next to audio.** `speech_clips` has no user column. The per-user limits live in memory
  (ratelimit) only.
- **The text never appears in logs, URLs, metrics or error messages.** The sidecar never receives a user id.
- **Pack id pattern:** `speech` is appended last to the pack types (record 0008). The manifest has `type: speech`,
  `format: kokoro-onnx-1`, `language` ∈ {`ja`, `zh`}, and `files` (name → role, with roles `model`, `voice`,
  `tokenizer`, `g2p-dict`, `licence`). A voice file also gets a `voice` field (`female`/`male`).

## Review focus (strongest model; must-fix findings block)

1. **Licensing:**
   - every fetched file is pinned by commit or tag, size and SHA-256;
   - each pack carries LICENSE, NOTICE and ATTRIBUTION;
   - nothing GPL is fetched;
   - the `ort` crate is built without `download-binaries`;
   - the onnxruntime dependency licences are listed;
   - `check-sources` and `check-licences` (npm, go, cargo) pass;
   - the misaki port is marked as an Apache-2.0 exception in `LICENSING.md`;
   - the Sources page and `docs/sources.md` agree.
2. **Fetching safety:**
   - netguard on every hop, HTTPS only;
   - the size cap is enforced before hashing;
   - tar extraction accepts only pinned members, refuses links and `..`, and caps each member;
   - `.tmp` plus rename; cleanup on cancel and error;
   - one fetch at a time;
   - nothing is fetched without an administrator.
3. **The sidecar boundary:**
   - frame sizes are capped on both sides;
   - the sidecar gets only absolute paths under the pack directory;
   - its environment is empty (except the library path);
   - it is killed on timeout and on server shutdown;
   - no zombie processes;
   - a crash gives a 502 and a restart, never a server crash;
   - an unknown protocol version means the feature is hidden.
4. **Privacy:**
   - no text in logs, URLs or rows;
   - no user id in the cache;
   - the HMAC key is never logged;
   - the timing caveat is documented;
   - `entryId` respects the entry's visibility.
5. **Resource limits:**
   - per-user concurrency 1, a queue of 16 with a 15 s wait, a 30 s timeout, rate limits;
   - the 500 MB cache cap with LRU;
   - the idle unload frees the memory: the test checks the process exits.
6. **UX truthfulness:**
   - the label names the natural voice;
   - Play the model plays the wave's clip;
   - a NaN or silent result never shows as a flat model wave;
   - offline falls through clearly, and the settings line says so.

---

## Phase S — spikes that settle the last facts (no product code)

### Task S0: Keep the spike's sources

**Files:** the ledger only: `<wt>/.superpowers/sdd/2026-12-09-kokoro-speech/spike/`.

- [x] Copy `spike/jpp-wasm/{Cargo.toml,Cargo.lock,src/}`, `spike/node/*.mjs`, `samples/index.txt` and `zh_run.log`
  from the scratchpad path above. Record which files B1 and C5 start from (`ja_g2p.mjs` for the Go ja front end;
  `run_ja.mjs`/`run_zh_ort.mjs` for tokenisation and the style row; `zh_run.log` for the zh token examples).
- [x] Acceptance: the copies exist; nothing is committed. (Done 2026-12-09; B1 starts from S1's `s1-proto/` in the
  ledger rather than `jpp-wasm`.)

### Task S1: Sidecar prototype, ORT pairing, model choice, image cost [RUST][DOCKER][DOWNLOAD DL1–DL6, (DL7)]

**Files:** the ledger only.

- [ ] In `rust:<ver>-alpine` with `apk add onnxruntime onnxruntime-dev`:
  1. Note the Alpine onnxruntime version in Alpine 3.25 (the image's base).
  2. Pick the `ort` crate version whose `load-dynamic` API matches it; record the pair.
  3. Build a prototype binary that loads a model with `intra_op_num_threads` = 1, 2 and 4 and runs `synth` on given
     token ids.
  4. Use jpreprocess natively with `SystemDictionaryConfig::File(<unpacked DL4>)`.
- [ ] The jpreprocess check: the `run_frontend` output from the dictionary directory equals the spike's bundled
  output for the five spike sentences plus 今日は, 行った, 一日中, 東京タワー, 二〇二六年, ＡＢＣ and ｶﾀｶﾅ. Record the
  nine member names, sizes and SHA-256s, and the tarball's SHA-256.
- [ ] Models on native CPU, with the probe list from revision 1 (the five spike sentences, plus 200 Starter words and
  50 sentences per language from `server/internal/starter/sets`; ja phonemes from the spike's G2P, zh tokens by the
  misaki rules applied by hand from `zh_run.log`):
  - per model and thread count, count the all-NaN, partly non-finite and near-silent outputs, and how many the retry
    with a trailing `.` recovers;
  - record the real-time factor and the peak RSS;
  - ja: `model_quantized` and `model_q8f16`; zh: `model_quantized`; listen to the five sentences per voice and
    compare by ear with `samples/`;
  - zh: confirm the input names `input_ids`/`style`/`speed`, and that the vocab of `tokenizer.json` matches sherpa's
    `tokens.txt` for the spike's tokens;
  - only if an int8 model fails the rule below or sounds clearly worse, request DL7 and test fp32.
- [x] Decision rule (as amended by the owner, 2026-12-09):
  1. Pick the smallest model with zero failures left after the retry and at most 2 % that needed the retry. The
     former speed rule (RTF ≤ 0.5 at 2 threads) is replaced: the owner accepts int8's RTF ≈ 0.76 at 2 threads, since
     clips are cached and the wait is first-play only.
  2. **Result: int8 `model_quantized.onnx` for ja (v1.0 @1939ad2a) and zh (v1.1-zh @6cc0f0d2).** q8f16 and fp32 are
     dropped; DL7 is not needed. The session keeps `GraphOptimizationLevel::Level3`.
- [ ] Image cost: build the current image, and the image with `apk add onnxruntime` plus the prototype binary.
  Record the size difference, `apk info -R onnxruntime` (the dependency tree) with the licence of every package
  (`apk info -a`), and a Trivy run on that image (HIGH/CRITICAL with a fix).
- [ ] Acceptance:
  - the ledger records the ort pair, the chosen models per language with their numbers, the dictionary hashes, the
    image delta, the dependency licences and the Trivy result;
  - this plan's "Pinned upstream inputs" table and open question 2's estimate are corrected (amend the plan in the
    S1 commit: `docs(plan): kokoro speech — S1 results`).

#### S1 results (2026-12-09; details and raw numbers in the ledger)

**Status: done (model, scan gate and build base decided by the owner, 2026-12-09).** Every int8/q8f16 run missed the
original speed rule; the owner replaced it and chose int8 for both languages (see the decision rule above). The
pairing, dictionary, image-cost and licence parts are done; the local Trivy result was inconclusive and CI's scan of
the B3 image is the gate.

- **Base and pairing.** Alpine 3.25.0 has `onnxruntime` 1.30.0-r0. Pair: `ort =2.0.0-rc.15` with `api-30`
  (`api-31` refuses 1.30, verified). No `rust:*-alpine3.25` image exists; see the S1 correction under D1.
- **jpreprocess check: passed.** `run_frontend` from the dictionary directory is byte-identical to the bundled build
  for all 12 sentences listed above. Dictionary load 1 ms, 2.5 MB RSS (memory-mapped). Hashes: see "Pinned upstream
  inputs".
- **Probe list deviation.** The Starter sets have 146 (zh) and 145 (ja) words and no sentences. So the words were
  filled to 200 from `hsk-words` and `jlpt-words`, and the 50 sentences per language came from the bundled Tatoeba
  packs. With the 5 spike items that is 255 items × 2 voices = 510 syntheses per run.
- **Models on native CPU (WSL2, 4 vCPU of an i7-1360P), GraphOptimizationLevel 3.** RTF is the synthesis time divided
  by the audio time:

  | Model | Threads 1 | Threads 2 | Threads 4 | Peak RSS | Failures (first try / after retry) |
  | --- | --- | --- | --- | --- | --- |
  | ja `model_quantized` (int8) | 0.874 | **0.758** | 0.805 | 0.30 GB | 0 / 0 |
  | ja `model_q8f16` | 0.823 | 0.843 | 0.886 | 0.33 GB | 0 / 0 |
  | zh `model_quantized` (int8) | 0.826 | **0.767** | 0.959 | 0.39 GB | 0 / 0 |

  - **NaN rule: passes.** There were 0 all-NaN, partly non-finite or near-silent outputs in 5,100 syntheses (the
    spike's NaN was a one-thread wasm effect). No retry was needed.
  - **Speed rule: failed as written** (best RTF at 2 threads 0.76, against the limit of 0.5; 4 threads are slower
    than 2 on this machine). **The owner accepted RTF ≈ 0.76 at 2 threads (2026-12-09)** and replaced the rule.
  - `model_q8f16` with ORT's default optimization level (`All`) segfaults when the session is created. Level 3 is
    safe, and the sidecar pins it.
- **zh model.** The inputs are `input_ids`/`style`/`speed`, and the outputs `waveform`/`duration`. The vocab of
  `tokenizer.json` equals sherpa's `tokens.txt` for every symbol. The pinyin → token rules reproduce the spike's five
  token strings.
- **Samples for the owner** (5 spike items × 2 voices; not judged by ear in the session): `scratchpad/kokoro-s1/out/`
  `ja-int8-t2/`, `ja-q8f16-t2/`, `zh-int8-t2/`.
- **Image cost.**
  - Measured over plain Alpine 3.25: +68.6 MB (66.2 MB of packages + the 2.4 MB binary).
  - In the published image, Tesseract already brings libgcc, libstdc++ and icu (10.9 MB). So `WITH_SPEECH=1` adds
    **≈ 57.7 MB** (55 packages), about 21 MB to download.
  - Alpine's `protobuf` package drags in `protoc` and `libprotoc` (≈ 10 MB of it).
- **Dependency licences.**
  - onnxruntime: MIT.
  - abseil-cpp (48 sub-packages): Apache-2.0.
  - protobuf and re2: BSD-3-Clause.
  - libgcc/libstdc++ (GPL-2.0-or-later AND LGPL-2.1-or-later, with the runtime exception) and icu (ICU) are already
    in the image.
  - No package installs licence files.
  - In the crate tree, `Unicode-3.0` stands alone in 18 crates, and `libloading` is ISC. B2 adds both to `ALLOWED`,
    with a line in `LICENSING.md`. (**B2 correction:** `ISC` was already in `ALLOWED`; B2 added only `Unicode-3.0`
    and documented both.)
- **Trivy (0.77.0, offline): 0 HIGH/CRITICAL, but inconclusive.** The newest local database (2026-11-24) has no
  Alpine 3.25 data. A current database is a download outside DL1–DL9, so the check falls to CI's `security.yml` on
  the B3 image (owner decision below).
- **Formerly open for the owner, all decided on 2026-12-09:**
  1. Model: **int8 `model_quantized.onnx` for ja and zh**; RTF ≈ 0.76 at 2 threads accepted (cached clips make the
     wait first-play only). DL7 is not needed; q8f16 and fp32 are dropped.
  2. Scan gate: **CI's `security.yml` scan of the B3 image decides** open question 2; any unfixed HIGH/CRITICAL keeps
     `WITH_SPEECH` default off until fixed. No local Trivy database update.
  3. B3 build base: **option a** (the runtime's pinned `alpine:3.25` with Alpine's `rust`/`cargo` 1.100.1).

---

## Phase A — contracts

### Task A1: Speech contracts

**Files (as built 2026-12-09; the corrections are marked "Corrected" below):**

- Create `docs/contracts/speech/` with `README.md`, `api.json`, `order.json`, `ja-g2p.json`, `zh-g2p.json`,
  `kokoro.json`, `cache.json`, `fetch.json`, `engine.json` and `manifest.json` (the speech pack manifest).
- Create `apps/web/tests/repo/speechContracts.test.ts`: it parses every speech fixture and works the derived values
  out again, so no fixture can drift before its owners' tests exist (`contractsDocs.test.ts` needs every fixture named
  by a test).
- Modify `audio/ai-voice.json` (`order.natural`), `settings/workspace-settings.json` and `settings/README.md`,
  `auth/errors.json`, `CHANGELOG.md`, `README.md`, `overview.md` (read order), `version/version.json`,
  `server/internal/api/version.go`, `docs/wiki/API-Errors.md` (generated). The nine new error codes also need the
  web's `lib/api/apiErrors.ts`, `lib/i18n/messages/{en,de,ja,notes}.json` and `docs/i18n/{de,ja}/REVIEW.md`
  (drafts, reviewed with D2's strings), because `apiErrors.test.ts` requires a text for every catalogue code.
- Not modified in A1: `packages/pack-types.json`, `packages/manifest.json` and `packages/README.md` (moved to C1).

- [ ] `api.json`: the three routes of D3, with valid and invalid requests and answers:
  - both or neither of `text`/`entryId` → 400 `bad_request`;
  - 201 code points → 413;
  - an unknown voice → 400;
  - `lang` `es` → 404 `speech_unavailable`;
  - a clip key in uppercase → 404;
  - `limits` `{maxTextRunes: 200, maxTokens: 400, perUserInFlight: 1, queue: 16, queueWaitMs: 15000,
    synthTimeoutMs: 30000, missesPerHour: 120, requestsPerHour: 1200, cacheCapBytesDefault: 500000000}`;
  - headers of the clip answer.
- [ ] `order.json`: cases `{clip, ai, natural, deviceAudio, online} → sources` and the `play` rule (Play the model
  plays the wave's source, the same clip for `natural`). It must include: online with all sources; offline (natural
  skipped); natural failing (falls to device audio); `es`; `naturalVoice: off`.
- [ ] `ja-g2p.json`: the cases `{text, reading?, njd: [...], phonemes}`.
  - From the spike: 学校 → `ɡaʔkoː`, 先生 → `seɴseː`, ありがとうございます → `aɾʲiɡatoː ɡoʣaimasɨ`,
    今日はいい天気ですね。 → `kʲoː βa ii teŋkʲi desɨ ne.`, 日本語を勉強しています。 → `ɲihoŋɡo o beŋkʲoː ɕi te i masɨ.`
    (**Corrected:** the spike's `ɕite imasɨ` came from misaki's `ja_words.txt` grouping, which this plan leaves out;
    the fixture records S1's ungrouped output).
  - Edge cases with NJD from S1's build: ん before p/b, k/g, n, ʥ and ɲ, and at the end; っ; ー; `、？！`;
    full-width Latin and half-width katakana; devoicing marks `’` dropped; 一日中; 二〇二六年.
  - Reading-path cases: 今日は with `きょうは` (path text) and with `きょう` (path reading).
  - **Still open:** ん before m, 「」 and （）, half-width ASCII inside a sentence, ファイル and ヴァイオリン, and 今日
    with `こんにち`. S1 recorded no NJD for them, and running the S1 prototype's `njd` in its container was refused by
    the worktree guard of the A1 session. The coordinator runs it; B1, which records NJD for `tests/njd.rs` anyway,
    adds these cases to `ja-g2p.json`. **Done in B1** (with the sidecar's `njd`; ん before m is 運命 → `ɯmmeː`; the
    half-width ASCII cases are a dictionary word, PC, and a spelled-out one, qinqin).
- [ ] `zh-g2p.json`: `{hanzi, pinyin, numbered, citation, spoken, tokens}` (`numbered`: the syllables as the front
  end splits them, so the web test can rebuild them for `spokenTones`).
  - The spike's sentences from `zh_run.log`: 学校 `ㄒ月2ㄒ要4`, 老师 `ㄌㄠ3ㄕ十1`, 谢谢 `ㄒㄝ4ㄒㄝ5` (neutral from the
    reading), 今天天气很好。, 我在学习中文。.
  - Third-tone sandhi (你好, 很好, 展览馆), 一 (一个, 一天, 第一), 不 (不是, 不好).
  - Neutral tone, erhua (`huàr`), ü (`lǜ`, `nǚ`), an apostrophe (`Xī'ān`), zero initials, punctuation.

  Spoken tones must equal `tones/sandhi.json`'s `spoken` for every case both files share. `ZH_MAP` and the
  initial/final rules come from misaki `zh_frontend.py` at a pinned commit. **Corrected:** A1 could not record the
  commit (`source.commit` is `""`). There is no local copy, and looking it up is a download outside the approved set.
  The map in the fixture is S1's, which reproduces the spike's tokens. C5 pins the commit (with an approved lookup)
  before it ports the map, and its test refuses an empty commit.
- [ ] `kokoro.json`:
  - ids `[0, …, 0]`, with unknown characters dropped and reported;
  - style row = voice[`min(n, 509)`·256 … +256];
  - the 400-token cap;
  - the NaN/silence guard cases (all-NaN → retry with `.` → ok; all-NaN twice → `speech_failed`; RMS < 1e-4 →
    retry → `speech_failed`; ≤ 1 % non-finite → zeroed);
  - silence trim to 50 ms;
  - WAV header bytes for a 4-sample input.
- [ ] `cache.json`: the key input (`qinqin-speech-cache-1|<model sha>|<voice sha>|<speed>|<ids joined by ,>`), the
  key derivation, the row shape (no text, no user), and the eviction order. **Corrected:** the key comes from
  `secretbox`'s existing label derivation (`Sealer.MAC`: HMAC-SHA256 under HMAC-SHA256(secret, label)), not a new
  HKDF, so the cache adds no new primitive. Without a usable `QINQIN_SECRET` the natural voice is unavailable.
- [ ] `fetch.json`:
  - the recipe shape;
  - `GET /api/admin/packs/available` → `{enabled, packs: [{id, type, language, name, version, bytes, license,
    attribution, installed, state}]}`;
  - `POST /api/admin/packs/available/{id}` `{license}` → 202 / 409 licence mismatch / 409 `fetch_busy` / 403
    `pack_fetch_disabled`;
  - `GET …/{id}` → `{state: idle|fetching|verifying|installing|done|failed, done, total, error?}`;
  - `DELETE …/{id}` → cancel;
  - `GET`/`PUT /api/admin/speech` → `{enabled, languages: [{lang, installed, engine, process: running|idle}],
    cacheBytes}`;
  - `DELETE /api/admin/speech/cache`.
- [ ] `engine.json` (server-internal, read by the Go and Rust tests):
  - framing: u32 LE length of a JSON header, then an optional binary payload whose length the header states; at most
    64 KiB of header and 32 MiB of payload;
  - messages: `hello` → `{protocol: 1, ortVersion, jpreprocess}`; `load {model, voices: {female, male}, dict?,
    threads}`; `njd {text}` → `{lines}`; `synth {voice, ids, speed}` → header `{samples, nonFinite}` + f32 LE
    payload; `unload`; error frames `{error: code, message}`;
  - valid and invalid frames.
- [ ] Speech manifests: a valid one per language and invalid ones (an unknown role, no model, two models, `es`,
  `g2p-dict` on zh, a voice without `voice`, and more). **Corrected:** they live in `speech/manifest.json`.
  `packages/manifest.json` describes the manifest inside a data package zip, which `datapkg`'s contract test decodes,
  and a speech pack builds no package. The `speech` row of `packages/pack-types.json` and the README's pack-type list
  move to C1. The Go `TestTableMatchesTheContract` compares that fixture row by row with `pack.All`, and a `pack.All`
  row needs C1's registry table and handler.
- [ ] `ai-voice.json` `order`: `natural` after the AI voice, with its condition. This is `order.natural` with its own
  cases, because the web's `aiVoice.test.ts` runs `order.cases` against today's player; E3 folds them in. `workspace-settings.json`:
  `naturalVoice` (`female` default, `male`, `off`). Errors: `speech_unavailable` 404, `speech_no_reading` 422,
  `speech_too_long` 413, `speech_busy` 503, `speech_failed` 502, `speech_clip_gone` 404, `fetch_busy` 409,
  `pack_fetch_disabled` 403, `pack_fetch_failed` 502.
- [ ] CHANGELOG "## Natural voice: speech packs synthesized on the server (contract 164)"; bump `ContractVersion`
  to 164.
- [ ] Keep CI green. With the pack type moved to C1, the pack-type tests stay unchanged in A1.
- [ ] Commit `docs(contracts): natural voice (server speech), speech packs and fetching`.
- [ ] Acceptance: the fixtures parse, `handlers_version_test.go` passes, and `gen-api-docs --check` exits 0.

---

## Phase B — the sidecar

### Task B1: `speech-engine` crate [RUST][DOCKER][DOWNLOAD DL3]

**Files:**

- Create `speech-engine/Cargo.toml`, `Cargo.lock`, `rust-toolchain.toml`, `src/main.rs`, `src/protocol.rs`,
  `src/njd.rs`, `src/synth.rs`, `tests/protocol.rs`, `tests/njd.rs`, `README.md`, `LICENSE` (MIT), `.gitignore`.
- Modify `docs/wiki/Project-layout.md`.

- [x] Start from S1's prototype (ledger `s1-proto/`). Dependencies:
  `jpreprocess = { version = "=0.17.0", default-features = false, features = ["tokenizer"] }` (without `tokenizer`
  there is no `with_dictionaries`/`run_frontend`), `ort = { version = "=2.0.0-rc.15", default-features = false,
  features = ["load-dynamic", "std", "api-30"] }` (`api-30` = ORT 1.30; the crate default `api-31` fails to load
  Alpine's 1.30 with `BadVersion`), and `serde`/`serde_json`. `.cargo/config.toml` sets
  `-C target-feature=-crt-static`. The session uses `GraphOptimizationLevel::Level3`. No network code, no async
  runtime.
- [x] `main`:
  - `--version` prints the `hello` JSON;
  - otherwise it serves frames on stdin/stdout until EOF;
  - one model at a time: a second `load` replaces the first;
  - `njd` works without a model (it needs `dict`);
  - every error becomes an error frame, never a panic: `panic = "abort"` plus input validation;
  - `ORT_DYLIB_PATH` is the only environment it reads, defaulting to Alpine's path.
- [x] Tests:
  - framing: an oversize header gives an error frame and the process exits non-zero after it; malformed JSON gives an
    error frame; EOF gives a clean exit;
  - `njd`: the `ja-g2p.json` fixture lines when `QQ_NAIST_JDIC_DIR` is set, skipped (with a message) otherwise;
  - `synth` only with `QQ_KOKORO_DIR`;
  - `cargo tree -e features` contains no `download-binaries` (B1: a Rust test, `tests/features.rs`, so `cargo test`
    runs it; no separate script).
- [x] Commit `feat(speech): qinqin-speech sidecar (jpreprocess, onnxruntime via ort load-dynamic)`.

B1 notes (2026-12-09): the tests share `tests/common/mod.rs`. `load` may carry only `dict` (the dictionary alone,
for `njd` without a model); a failed load leaves nothing loaded; a stated request payload up to 32 MiB is skipped
before `bad_frame`; the exit statuses are 0/1/2 (`engine.json` note). The `ja-g2p.json` cases A1 left open were
recorded with the sidecar's `njd`; their phonemes come from the spike's port (`ja_g2p.mjs`), which also reproduces
every earlier case.

### Task B2: CI workflow and cargo licence check [RUST]

**Files:**

- Create `.github/workflows/speech-engine.yml` and `scripts/speech-third-party.mjs` (generates and checks
  `speech-engine/THIRD-PARTY.md` from `cargo metadata` and the registry `LICENSE*` files).
- Modify `scripts/check-licences.mjs` and its `.test.mjs` (a `cargo <metadata.json|->` mode: the SPDX `license` of
  every non-root package), `scripts/workflows.test.mjs` (digest pins), `LICENSING.md` ("Dependencies": the
  sidecar's crates).

- [x] The workflow runs on PRs touching `speech-engine/**`, the workflow, the Dockerfile or `check-licences`, and
  weekly. It runs in the pinned `alpine:3.25@sha256:6944…78bc` container (the runtime's base, as in the Dockerfile):
  `apk add rust cargo onnxruntime onnxruntime-dev` (plus `jq`, `nodejs` and whatever else the steps need), then
  `cargo fetch --locked`, then fetches DL4 and checks its SHA-256 against `server/internal/fetchpack/recipes.json`
  (read with `jq`: one source of truth), then `cargo test --locked` with `QQ_NAIST_JDIC_DIR`, then
  `cargo build --locked --release`, then `cargo metadata | node scripts/check-licences.mjs cargo -`, then
  `node scripts/speech-third-party.mjs --check`. Caches: the cargo registry, and DL4 by its hash.
- [x] `check-licences` tests:
  - `MIT OR Apache-2.0` passes; `Unicode-3.0` alone fails until it is added to `ALLOWED`; a missing licence fails;
  - add `Unicode-3.0`/`BSL-1.0` to `ALLOWED` only if the real tree needs one on its own, with a line in
    `LICENSING.md`.
- [x] Commit `ci(speech): build and test the speech engine, check crate licences`.

B2 notes (2026-12-09):

- `server/internal/fetchpack/recipes.json` does not exist yet (C2), so the workflow pins DL4's URL, size and SHA-256
  in its `env:` with a comment; C2 moves them (see C2).
- The workflow also runs `cargo fmt --check` and `cargo clippy` (the Rust gate), fails when the njd tests skip,
  checks `rustc --version` is 1.100.1 and that the release binary's `--version` reports ONNX Runtime 1.30. It
  installs `rustfmt rust-clippy nodejs curl git tar zstd` besides `rust cargo onnxruntime onnxruntime-dev` (git for
  checkout, GNU tar and zstd for `actions/cache`); `jq` comes with C2. Its paths also include
  `docs/contracts/speech/**` (the tests read those fixtures) and `scripts/speech-third-party.mjs`, and it also runs on
  pushes to `main`/`develop` (warm caches).
- Only `Unicode-3.0` was added to `ALLOWED` (18 ICU4X crates through lindera → `url` → `idna`); `ISC` was there
  already; `BSL-1.0` is never needed alone (`ryu` is `Apache-2.0 OR BSL-1.0`). Cargo's legacy `MIT/Apache-2.0` is read
  as OR.
- `THIRD-PARTY.md` lists all 143 crates of `cargo metadata` (every platform, build-time crates included), prints each
  distinct licence text once, and names the **8 crates whose package has no licence file**: `jlabel`, `jpreprocess`,
  `jpreprocess-core`, `-jpcommon`, `-njd`, `-window` (BSD-3-Clause) and `lindera-dictionary`, `lindera-segmenter`
  (MIT). **B3** must ship their licence texts in `/usr/share/licenses/qinqin-speech/` from committed copies (C2
  commits jpreprocess's `LICENSE`; lindera's MIT text and copyright line are still needed).
- **Local cargo runs:** cargo inside `speech-engine/` reads `rust-toolchain.toml`, and rustup then installs toolchain
  `1.100.1` with rustfmt and clippy (a download; the local toolchain is named `stable`). Run with
  `RUSTUP_TOOLCHAIN=stable-x86_64-unknown-linux-gnu RUSTUP_AUTO_INSTALL=0`. The crates fetched in B1 are in the
  scratchpad's `kokoro-b1/cargo-home` (use it as `CARGO_HOME` with `CARGO_NET_OFFLINE=true`), not in
  `/home/user/qq-tools/cargo`.

### Task B3: Docker stage, image, Makefile [DOCKER][DOWNLOAD DL1, DL2]

**Files:** modify `Dockerfile`, `scripts/dockerfile.test.mjs`, `.dockerignore`, `.gitignore`, `Makefile` (target
`speech-engine`), `docs/wiki/Development.md` (the stages list).

- [x] The new stage `speech`: `FROM alpine:3.25@sha256:<the runtime's digest>` (option a, owner 2026-12-09), then
  `apk add --no-cache rust cargo onnxruntime-dev` (check `rustc --version` is 1.100.1), then
  `COPY speech-engine`, then `cargo build --locked --release`, then copy the binary to `/out/qinqin-speech`, plus
  `THIRD-PARTY.md` and the crate licences to `/out/licenses/`.
- [x] The final stage with `ARG WITH_SPEECH` (**default `1`**, open question 2 as the owner decided it: CI's
  `security.yml` scan of this image is the gate, and a HIGH/CRITICAL finding there switches the default off until it is
  fixed): `apk add --no-cache onnxruntime`, the binary copied to `/usr/libexec/qinqin/qinqin-speech`, and the licences
  to `/usr/share/licenses/qinqin-speech/`. `WITH_SPEECH=0` installs neither.
- [x] `dockerfile.test.mjs`: the base pinned by digest (the same `alpine:3.25` digest as the runtime; no `rust:*`
  image); `--locked`; `WITH_SPEECH` and its default; the Go build still
  `CGO_ENABLED=0`; no `download-binaries`; no `plugins/data-speech` copied.
- [x] Locally: build with `WITH_SPEECH=0` and with `WITH_SPEECH=1`. `docker run --rm --entrypoint /usr/libexec/qinqin/qinqin-speech <img> --version`
  prints the hello JSON. Record the size difference, which should equal S1's.
- [x] Commit `build(docker): optional speech engine (qinqin-speech + Alpine onnxruntime)`.

B3 notes (2026-12-09):

- **Default and scan gate.** `WITH_SPEECH=1` in both the `speech` stage (`0` skips the Rust build; `/out` stays
  empty) and the runtime. `security.yml` builds the scanned image without `--build-arg WITH_SPEECH`, so it scans the
  default; its header comment says so and `dockerfile.test.mjs` asserts it. The server's default
  `QINQIN_SPEECH_ENGINE` (C4) was already `/usr/libexec/qinqin/qinqin-speech`; the test pins the match.
- **Local builds** (the `node`/`golang` bases are not local, so not the whole image): the `speech` stage on its own
  (`--target speech`, from the stage text), then a throwaway runtime of only the pinned `alpine:3.25` plus the
  Dockerfile's speech `RUN` verbatim (no `apk upgrade`, no Tesseract). `qinqin-speech --version` in it prints
  `{"type":"hello","protocol":1,"ortVersion":"1.30.0","jpreprocess":"0.17.0"}`. Sizes: plain `alpine:3.25` 8,460,337 B;
  `WITH_SPEECH=0` 8,460,337 B (nothing installed, no `/usr/libexec/qinqin`); `WITH_SPEECH=1` 77,216,877 B, so
  **+68.76 MB** over plain Alpine (S1: +68.6 MB; the extra ≈ 0.2 MB is the licence texts). In the published image
  Tesseract already brings libgcc, libstdc++ and icu, so S1's ≈ 57.7 MB stands. The stage's cargo build took 1 min 19 s;
  Alpine's `rust cargo onnxruntime-dev` download was most of the 24 minutes here (a slow mirror).
- **Licence texts in the image** (`/usr/share/licenses/qinqin-speech/`): `LICENSE`, `THIRD-PARTY.md` (it prints every
  crate's licence text, so the crate licences are not copied a second time) and `alpine/`:
  - Alpine 3.25 has **no `-doc` package** for onnxruntime, abseil-cpp, protobuf or re2, and their `-dev` packages carry
    no licence file (checked in the container). The only licence text Alpine ships here is `protoc --notices`
    (protobuf's `protoc`, installed with onnxruntime): Abseil (Apache-2.0), **utf8_range (MIT, Yibo Cai and Google,
    code inside libprotobuf)**, zlib, rules_cc and Bazel. The stage writes it to `alpine/protobuf-NOTICES.txt`.
  - abseil-cpp: the Apache-2.0 text (`server/internal/fetchpack/licences/APACHE-2.0.txt`) as
    `alpine/abseil-cpp-LICENSE.txt`.
  - **Resolved (2026-12-09, owner-approved download):** the `LICENSE` files of onnxruntime 1.30.0
    (MIT), protobuf 31.1 and re2 2025-11-05 (BSD-3-Clause), from each project's tag on raw.githubusercontent.com, are
    committed verbatim in `speech-engine/licences/alpine/` as `onnxruntime-LICENSE.txt`, `protobuf-LICENSE.txt` and
    `re2-LICENSE.txt` (README there names the URLs; `scripts/speech-third-party.test.mjs` pins each SHA-256).
    `node scripts/speech-third-party.mjs --check` exits 0.
  - utf8_range (MIT) is listed in the README's table and in D6. **Committed too (2026-12-09, owner-approved
    download):** protobuf v31.1's `third_party/utf8_range/LICENSE` ("Copyright (c) 2019 Yibo Cai", 1,091 bytes) as
    `speech-engine/licences/alpine/utf8_range-LICENSE.txt`, in `ALPINE_TEXTS` and pinned by SHA-256, so the image no
    longer depends only on `protoc --notices` (`alpine/protobuf-NOTICES.txt`) for it. The stage's
    `cp -R licences/alpine` puts it in `/usr/share/licenses/qinqin-speech/alpine/`.
- **Crates without a licence file** (B2's eight): `speech-third-party.mjs` takes committed texts from
  `COMMITTED_TEXTS`. jpreprocess's `LICENSE` (`server/internal/fetchpack/licences/JPREPROCESS-LICENSE.txt`) covers
  `jpreprocess`, `-core`, `-jpcommon`, `-njd`, `-window` and `jlabel` (repository `github.com/jpreprocess/jlabel`, the
  same JPreprocess organisation; its `Cargo.toml` names no authors). A committed text stands in only for the SPDX
  licence it was committed for. **Resolved (2026-12-09, owner-approved download):** lindera's MIT
  text for `lindera-dictionary` and `lindera-segmenter` 7.0.0 is committed as
  `speech-engine/licences/LINDERA-LICENSE.txt`, verbatim from
  `https://raw.githubusercontent.com/lindera/lindera/v7.0.0/LICENSE` ("Copyright (c) 2019 by the project authors.").
  `scripts/speech-third-party.test.mjs`'s pending list is now empty, and it pins the SHA-256 of the lindera text and
  the three Alpine texts.
- `speech-engine.yml` now also runs on changes to `server/internal/fetchpack/licences/**` (THIRD-PARTY.md prints the
  jpreprocess text from there).
- `docs/wiki/Development.md` said six stages; there were seven (`tessdata` was missing) and now eight.

---

## Phase C — server

### Task C1: Pack type `speech`, manifest, migration

**Files:**

- Modify `server/internal/pack/{types.go,formats.go,manifest.go}`; create `manifest_speech_test.go`.
- Create `server/internal/db/migrations/NNN_speech.sql` and `migrate_NNN_test.go`.
- Modify `docs/architecture/0008-pack-types.md`.

- [ ] The migration:
  - `speech_packs` (like `audio_packs`: `id`, `name`, `version`, `language`, `license`, `attribution`, `notice`,
    `license_files`, `state` `ready|files-missing`, `created_at`, `updated_at`, `deleted_at`);
  - `speech_clips` (`key` PK, `bytes`, `seconds`, `model_sha`, `voice_sha`, `created_at`, `used_at`; an index on
    `used_at`). **No user column, no text column.**
  - The server setting `speech_enabled` goes wherever the other admin server settings live (checked at build time;
    no new table if one exists).
  - Both tables are marked `ExportSkip` (no personal data).
- [ ] The pack type (moved here from A1): append `speech` to `docs/contracts/packages/pack-types.json` (`one`,
  `uploadable: false`, `package: null`) and to `pack.All`, with the web's `PACK_TYPE_LABELS`/`TYPE_ORDER` and their
  strings, and the pack-type list in `packages/README.md`, in one commit (Go `TestTableMatchesTheContract`, web
  `packTypes.contract.test.ts`).
- [ ] Manifest validation, test-first from `docs/contracts/speech/manifest.json` (not `packages/manifest.json`, which
  is the data-package manifest):
  - exactly one `model`, two `voice` files (female, male) and one `tokenizer`;
  - `g2p-dict` only for ja, and then exactly the nine names;
  - `language` ja or zh;
  - safe file names;
  - an upload gives 422 `pack_type_unsupported` with "install it from Available to install".
- [ ] `packs.Import`/`Uninstall`/`List`/`Find` know `speech` (no data package; `package: null`).
- [ ] Commit `feat(speech): speech pack type, manifest and tables`.

**As built (2026-12-09; corrections of the plan against the code):**

- Migration `122_speech`. `speech_packs` follows the registry rule of record 0008: `id INTEGER PRIMARY KEY` plus the
  unique `pack_id` (the plan's `id` alone would fail `TestEveryRegistryTableHasTheStandardColumns`), and one column
  more, `files` (the manifest's file list as JSON: what the installed files are checked against, and what C4 loads).
  `speech_clips` has exactly `cache.json`'s columns, `WITHOUT ROWID`, the key checked as 64 lowercase hex.
- `speech_enabled` is a `server_meta` key, like the shared-deck approval switch; no schema change. (C3 corrected the
  default to fetch.json's: absent is on.)
- **Corrected:** `ExportSkip` exists only in `auth.UserTable`, the registry of tables with a user column; neither table
  has one, so neither is in it (a personal export never sees them). `speech_clips` is classified in
  `storage.serverTables` (the storage report) and its `key` in the `atrest` inventory (`NotSecret`). Leaving packs
  and cache out of the server backup stays with C7.
- The import is a type package, `server/internal/speechpack` (record 0008, step 2): it checks every manifest file's
  size and SHA-256 (no link followed), copies them into `<data>/packs/speech/<id>/<version>/` through a stage (nothing
  is copied when an identical copy is there or the pack is that directory), writes the row with `UpsertRegistry`, and
  removes the pack's other versions after the commit; the uninstall deletes the files. `packs.WithSpeechStore` (and
  `packs.SpeechStore(dataDir)`) passes the store, as audio and fonts have theirs; seed, reseed and the admin
  uninstall pass it. The manifest's `files` and their rules are in `server/internal/pack/manifest_speech.go`; only a
  speech pack may state `files`.

### Task C2: `fetchpack`: recipes and the downloader [DOWNLOAD DL4, DL8 for pinning]

**Files:** create `server/internal/fetchpack/{recipes.json,recipes.go,fetch.go,tar.go,stage.go,doc.go}` with tests, and
`server/internal/fetchpack/licences/{APACHE-2.0.txt,JPREPROCESS-LICENSE.txt,NAIST-JDIC-NOTICE.txt,KOKORO-ATTRIBUTION.md}`.

- [ ] `recipes.json`: the two recipes from "Pinned upstream inputs" after S1. Fields: `{id, type, language, name,
  version, license ("Apache-2.0"; ja "Apache-2.0 AND BSD-3-Clause"), attribution, notice, files: [{name, role,
  voice?, url, bytes, sha256}], archives: [{url, bytes, sha256, members: [{member, name, role, bytes, sha256}]}],
  licenceFiles}`. **(From B2)** Move DL4's URL, size and SHA-256 out of `.github/workflows/speech-engine.yml`'s `env:`
  (`NAIST_JDIC_URL`, `NAIST_JDIC_BYTES`, `NAIST_JDIC_SHA256`) into this file, and make the workflow read them with `jq`
  (`apk add jq`); the cache key then hashes `recipes.json`'s value. Record the "first fetch" values with
  `go run ./cmd/qinqin packs fetch kokoro-ja --print-hashes` on the approved download; it refuses to install while a
  value is empty.
- [ ] `fetch.go`:
  - netguard `DialContext` (public addresses only), `CheckRedirect` (HTTPS, at most 5 hops), a timeout scaled by size,
    and the User-Agent `qinqin-pack-fetch`;
  - stream to `<stage>/<name>.tmp` through `LimitReader(bytes+1)` and a SHA-256 hasher; a size or hash mismatch
    fails; rename when done;
  - a progress callback; cancel through the context; one fetch at a time (`ErrBusy`).
- [ ] `tar.go`: gzip and tar; regular files only; member names from the recipe only; `..`, absolute paths and links
  refused; each member capped at its size and checked against its SHA-256; a missing member fails.
- [ ] `stage.go`: write `manifest.json` (`speech`, `kokoro-onnx-1`, files and roles, licence fields), copy the
  embedded licence files, run `packs.Import`, and clean the stage on every exit.
- [ ] Tests (`httptest.NewTLSServer`, with a netguard test policy allowing loopback only in tests):
  - the happy path with tiny fakes;
  - a short file, a long file, a wrong hash;
  - a redirect, a redirect to a private address (refused), too many hops;
  - a tarball with `../x`, a symlink, an extra member or a missing member;
  - cancel mid-file (the stage is gone);
  - a concurrent fetch → `ErrBusy`;
  - the recipe test: URLs only `https://huggingface.co/onnx-community/Kokoro-82M-v1.{0,1-zh}-ONNX/resolve/<40 hex>/…`
    or the jpreprocess v0.17.0 release; 64-hex hashes, none empty after pinning; sizes > 0; licence files present;
    no URL with `sherpa` or `espeak`.
- [ ] Commit `feat(fetchpack): pinned, checksummed pack fetching with the Kokoro recipes`.

**As built (2026-12-09; corrections of the plan against the code):**

- `recipes.json` is `{version: 1, recipes: [kokoro-ja, kokoro-zh]}`; the two recipes are the contract's `valid`
  recipes value for value (a test compares them, and the `available` answer's download sizes). Every size and
  SHA-256 is S1's, re-checked with `sha256sum` against S1's local copies; nothing was downloaded. **Corrected:** no
  `--print-hashes` run: every value was pinned already, and the CLI is C3's.
- API for C3: `fetchpack.Recipes()`, `Find(id)`, `Recipe.{Validate,Bytes,Manifest,MissingLicences}`, and a
  `Fetcher` (zero value ready) with `Fetch(ctx, r, out, progress)` (a complete pack directory for
  `qinqin packs fetch --out`) and `Install(ctx, db, r, tmpRoot, progress, packs.Option...)` (stage, `packs.Import`,
  stage removed). Errors: `ErrBusy`, `ErrFailed` (`pack_fetch_failed`), `ErrRecipe`/`ErrUnpinned`; a cancellation
  returns the context's error, not `ErrFailed`. `Progress{State, Done, Total}` uses the contract's states.
- The client: a `net.Dialer` whose `Control` applies `netguard.AllowedAddr` (no private targets) to the dialled
  address, `CheckRedirect` (HTTPS, at most 5 hops, `netguard.CheckHost`), no proxy, no compression. The tests' policy
  is three unexported fields (loopback only, a test root, host → test server), so no production path can admit a
  private address.
- **Corrected (licence file names):** the server keeps a pack's licence texts only from root files named
  `LICENSE*`, `NOTICE*`, `ATTRIBUTION*` (`packs.StoreTexts`), and a speech pack's manifest allows no folder but
  `naist-jdic/`. The embedded texts are therefore copied as `LICENSE` (Apache-2.0), `LICENSE-jpreprocess.txt`,
  `NOTICE-naist-jdic.txt` and `ATTRIBUTION.md`, not under their `licences/` names and not as
  `LICENSES/kokoro-ja/…` (D6). The recipes have `notice: ""` (the contract's value), so no pack carries a separate
  `NOTICE.md`.
- **Resolved (2026-12-09, owner-approved download):** jpreprocess's `LICENSE` at v0.17.0 is committed verbatim as
  `licences/JPREPROCESS-LICENSE.txt` (SHA-256 `f8767dd0…f555`, pinned in `TestLicenceTextsAreVerbatim`), and
  `pendingLicences` is empty, so `kokoro-ja` installs. The onnx-community model cards at the pinned commits carry only
  `license: apache-2.0` and no credits; the credits live in the upstream `hexgrad/Kokoro-82M` and
  `hexgrad/Kokoro-82M-v1.1-zh` cards, which F1 quotes after a separate download approval. Until then
  `KOKORO-ATTRIBUTION.md` keeps its own wording of the recorded credits.
- **Resolved (2026-12-09, owner-approved download):** the two hexgrad model cards were downloaded at their commits
  (`hexgrad/Kokoro-82M` `f3ff3571791e39611d31c381e3a41a3af07b4987`, `hexgrad/Kokoro-82M-v1.1-zh`
  `01e7505bd6a7a2ac4975463114c3a7650a9f7218`; not committed), and `KOKORO-ATTRIBUTION.md` now quotes them verbatim
  and briefly, with the card URLs at those commits: the v1.0 card's CC BY table rows (Koniwa `tnc`, CC BY 3.0; SIWIS,
  CC BY 4.0) with the sentence above them, its synthetic-audio line, the v1.1-zh card's LongMaoData sentence and its
  synthetic-English sentence, plus the Apache-2.0 statement (both cards: `license: apache-2.0`). This replaces F1's
  quoting step for the attribution file. No test pins the file's wording (`TestLicenceFiles` checks only that each
  recipe carries it).
- Maintainer-only tests: `QQ_CARGO_REGISTRY` (the naist-jdic notice byte-compare) and `QQ_NAIST_JDIC_TARBALL` (the
  real archive's hash and extraction); both passed on 2026-12-09. The Apache-2.0 text is compared with the
  repository's `apps/web/static/TESSERACT-APACHE-2.0.TXT` on every run.

### Task C3: Admin routes and the CLI

**Files:**

- Create `server/internal/api/area_admin_fetch.go` and `handlers_admin_fetch.go` with tests.
- Modify `server/cmd/qinqin/` (`packs fetch <id> [--out <dir>] [--print-hashes]`), the generated API docs,
  `docs/wiki/API-Reference.md` and the route fixtures.

- [ ] The routes of `fetch.json` (`available` and `speech`):
  - admin session only (no access tokens);
  - `POST` compares the licence string (409 on a mismatch), starts the fetch in the background and answers 202;
    progress is kept in memory; `DELETE` cancels;
  - `QINQIN_PACK_FETCH=off` → `{enabled: false, packs: []}`, and `POST` answers 403;
  - `PUT /api/admin/speech` sets the switch; `DELETE /api/admin/speech/cache` empties the cache.
- [ ] The CLI `qinqin packs fetch kokoro-ja --out plugins/data-speech/kokoro-ja` uses the same code without the import;
  then `qinqin seed --packs …,plugins/data-speech`.
- [ ] Tests: a non-admin → 403; an access token refused; a licence mismatch → 409; busy → 409; fetching off → 403;
  progress through the states with a fake fetcher; the CLI's folder is imported by `seed` (fake recipe, httptest).
- [ ] Commit `feat(api): install speech packs from the pinned list (admin) and qinqin packs fetch`.

**As built (2026-12-09; corrections of the plan against the code):**

- The routes are the area `adminFetchAPI` (`area_admin_fetch.go`): access `admin`, no tokens, owner `admin`.
  Maintenance classes: the GETs `read`, POST, PUT and the cache DELETE `write`; **DELETE of a running fetch is `allow`**
  (it stores nothing, only removes the stage, and stopping a download never waits). The new GETs stay `bypass` in the
  service worker (`classify.ts` unchanged: admin state is never cached).
- The background job uses `fetchpack.Fetcher.Fetch` into `<data>/packs/.stage-fetch-*` and then imports with
  `packs.Import` itself, **not `Fetcher.Install`**: the import must hold the API's pack mutex (every pack import and
  uninstall is serialised), and holding it for the whole download would block other pack work for minutes. The stage
  is a `.stage-*` directory (temporary in the storage report; the stage sweeper removes one a crash left, never the
  running fetch's). The job counts as a write in flight for maintenance mode and installs nothing while maintenance
  is on. `Fetch`'s own `done` is shown as `verifying` until the import, then `installing`, then `done`. A cancel
  (DELETE or shutdown) leaves `idle`; `ErrFailed` is `failed` `pack_fetch_failed` with the bytes so far; anything
  else `failed` `internal` (logged).
- **Corrected (the switch's default):** `fetch.json` says the switch defaults to on, so `speech_enabled` absent means
  **on** (`internal/speech`: `Enabled`, `SetEnabled`; C1's note and the migration comment said off). Nothing is
  offered anyway until a pack is installed and the engine is present.
- **Corrected (engine reason):** the contract's `engine.reason` is a code (`missing`, `failed`, `protocol`), C4's
  `Status.Reason` a sentence; `Status.Code` was added to `speech/engine` (no ORT: `failed`).
- `GET /api/admin/speech` reads the engine through the interface `api.SpeechEngine` (`Status`, `Running`; serve passes
  C4's manager with `WithSpeechEngine`) and the cache through `api.SpeechCache` (`Bytes`, `Clear`). **Left for C6:**
  until the speech service passes its cache with `WithSpeechCache`, the API uses `speech.ClipTable`
  (`internal/speech/clips.go`): `SUM(bytes)` of `speech_clips`, and emptying removes `<data>/speech-cache/`, then the
  rows (no locking against a writer, since none exists yet). The pack rows are read with `speechpack.State` and
  `speechpack.ReadyLanguages` (no SQL in the api package, record 0003). `secret` is `ok` with a current sealer, else `missing` or `invalid` from `QINQIN_SECRET` as the doctor
  settings hold it. No audit rows (the contract asks for none; a new audit action would need its web label).
- The CLI is `qinqin packs fetch <id> [--out <dir>] [--print-hashes]` (`--out` defaults to `plugins/data-speech/<id>`,
  now gitignored; it opens no database). `--print-hashes` prints `<sha256>  <bytes>  <name>` of every fetched file,
  read back from disk: every recipe value is pinned, and the fetcher never downloads an unpinned recipe, so there is no
  "first fetch" mode. **Corrected (tests):** the CLI test uses a fake fetcher, not httptest: the real fetcher's test
  policy (loopback, test roots) is unexported on purpose, so only `fetchpack`'s own tests drive it with httptest.

### Task C4: Engine detection and the process manager

**Files:**

- Create `server/internal/speech/engine/{detect.go,process.go,frame.go,manager.go}` with tests, and the test-only
  `server/cmd/qinqin-speech-fake/main.go` (it speaks `engine.json`, gives a sine for `synth` and canned lines for
  `njd`, and on flags misbehaves: crash, hang, oversize, a wrong protocol, NaN once).
- Modify `server/internal/config` (the variables of D4) and `config.Reference`, and
  `docs/wiki/Admin-environment-variables.md`.

- [ ] `Detect(ctx, path)` runs `--version` with a 10 s timeout and parses `hello`. A missing binary, a failure or an
  unknown `protocol` gives `Available: false` with a reason the admin page shows. It never fails the server.
- [ ] `Manager`:
  - one process per language, started on the first request with an empty environment plus `ORT_DYLIB_PATH`;
  - `load` with the pack's absolute file paths and `threads`;
  - requests serialized per process;
  - `QINQIN_SPEECH_IDLE` → `unload`, then close stdin, wait 2 s, then kill;
  - a crash or a timeout (30 s) → kill, then 502 for that request, then a fresh start on the next;
  - stdout frames capped (64 KiB header, 32 MiB payload);
  - stderr drained into a capped buffer, logged only as counts and codes;
  - `Shutdown(ctx)` kills everything (wired into the server's ordered shutdown);
  - `cmd.WaitDelay`, so no zombies.
- [ ] Tests (the fake engine built with `go build` in `TestMain` into a temp dir):
  - lazy start; two requests serialized; the idle exit (the process is really gone: `ProcessState`);
  - crash → 502 → restart; hang → kill at the timeout; an oversize frame → kill and error; a wrong protocol → hidden;
  - shutdown kills; `-race`.
- [ ] A test that the server package still builds with `CGO_ENABLED=0` (it runs `go build` on `./cmd/qinqin` with that
  environment).
- [ ] Commit `feat(speech): detect the speech engine and run it as a managed sidecar`.

**As built (2026-12-09; corrections of the plan against the code):**

- `Detect(ctx, path, ortDylib)`: the hello's `ortVersion` depends on the library the sidecar loads, so `--version`
  runs with the same environment as the serving sidecar. A hello with `ortVersion: null` is `Available: false` with
  its own reason, like an unknown protocol (decided for C4).
- `ORT_DYLIB_PATH` is read by `internal/config` (`Speech.ORTDylib`) like `TESSDATA_PREFIX`: passed through when the
  operator sets it, else the sidecar gets `ORT_DYLIB_PATH=/usr/lib/libonnxruntime.so.1`. Its environment is that one
  variable; it runs in `/` with no arguments.
- The manager's API (for C6): `NewManager(Status, Options)`, `Synth(ctx, lang, Pack, voice, ids, speed)`,
  `NJD(ctx, lang, Pack, text)`, `Running(lang)`, `Shutdown(ctx)`; `PackFromManifest(dir, manifest)` builds the `Pack`
  (directory plus relative names; every load path is checked absolute and under it). `ErrFailed` (an `*EngineError`
  unwraps to it) is 502 `speech_failed`, `ErrUnavailable` 404 `speech_unavailable`. Errors carry codes only; the
  sidecar's error message is dropped. A process loads the whole pack (model, voices and, for ja, the dictionary) at
  start; a changed pack is loaded again into the running process. A refused load stops the process.
- The caller's context bounds only its own wait; a written request runs to its answer or the 30 s timeout in the
  background, so the stream never loses step.
- The stdin/stdout pipes are the server's own `os.Pipe`s (not exec's), so a kill interrupts a blocked read or write
  with a deadline; `cmd.WaitDelay` bounds the stderr copy.
- The fake engine reads its misbehave flags also from `<argv[0]>.flags` (one per line): the manager starts the sidecar
  without arguments, and a shell wrapper would add `PWD` to its environment. Flags: `--protocol`, `--no-ort`,
  `--version-exit`, `--crash-once`, `--hang-once`, `--hang`, `--oversize header|payload`, `--nan-once`, `--slow`,
  `--ignore-eof`, `--log`, `--stderr-lines`.
- The D4 variables also go into `docker-compose.yml` (`TestDocumentedEnvReachesTheStack` requires every documented
  server variable there). `QINQIN_PACK_FETCH` reads like `QINQIN_AUTO_SEED` (`0`, `false`, `off` turn it off).
  Wrong values of the others are ignored with a log line: threads 1–8, idle `1m`–`24h`, cache 1–1,000,000 MB.
- Serve: `detectSpeech` runs after `detectOCR`; the ordered shutdown kills the sidecars right after the HTTP server
  stopped (before the mail queue), within `backgroundGrace`. The manager is not yet handed to the API (C6/C7).
- The `CGO_ENABLED=0` build test is `internal/speech/engine/build_test.go`.

### Task C5: Front ends, tokens, guard, WAV (Go)

**Files:** create `server/internal/speech/frontend/{ja.go,zh.go,zhmap.go,sandhi.go,LICENSE-misaki,NOTICE}` with tests
(including `*_contract_test.go` against `ja-g2p.json`, `zh-g2p.json` and `tones/sandhi.json`), and
`server/internal/speech/kokoro/{tokens.go,style.go,guard.go,wav.go}` with tests (against `kokoro.json`).

- [ ] `ja.go`: port `ja_g2p.mjs` (S0) to Go: `NJDToPhonemes(lines []string) string`, without the `ja_words.txt`
  grouping. The header credits misaki (Apache-2.0), cutlet (MIT, Paul O'Leary McCann) and jpreprocess/naist-jdic.
  Use `internal/lang`'s kana folding. `JaPhonemes(text, reading string, njd func(string) ([]string, error))`:
  1. With a reading, if the NJD of the text reads the same (folded), use it.
  2. Otherwise use the NJD of the reading.
  3. Without a reading, use the NJD of the text.
  4. An empty result → `ErrNoReading`.
- [ ] `zh.go`:
  1. `pinyin.ToNumbered` on the reading, aligned with the hanzi.
  2. Spoken tones by `sandhi.go`, a Go port of `apps/web/src/lib/exercises/toneSandhi.ts`. It must pass
     `tones/sandhi.json` `spoken` exactly as the web does, which keeps one rule for both sides.
  3. The neutral tone from the reading; the misaki/paddlespeech initial/final split (`ii`/`iii`, ü, zero initials).
  4. Erhua `R`; `ZH_MAP` (copied from misaki `zh_frontend.py` at A1's pinned commit, credited) plus the tone digit.
  5. misaki's punctuation map; an unknown symbol → `ErrNoReading`.

  `ZhReading(hanzi, lookup)`: longest match over the server's installed zh dictionaries (the lookup package's
  existing function), taking the first reading; an unread character → `ErrNoReading`.
- [ ] `kokoro`: `Vocab(tokenizerJSON)`, `Tokens(phonemes, vocab) (ids, dropped)`, `StyleRow(voice []float32, n)`,
  `Guard(samples)` (ok, nan or silent; zeroes ≤ 1 %), `TrimSilence`, `WAV(samples, 24000)`.
- [ ] `LICENSE-misaki` is the Apache-2.0 text, byte for byte equal to the fetchpack copy (a test compares them).
  `NOTICE` names misaki and PaddleSpeech.
- [ ] Tests: every fixture case; the sandhi contract; property tests (ja output only uses vocab characters, no double
  spaces); a `ZhReading` case with a fake lookup.
- [ ] Commit `feat(speech): Japanese and Chinese front ends, Kokoro tokens, guard and WAV`.

**As built (2026-12-09; corrections of the plan against the code):**

- misaki is pinned at `d67010ea49951087bd93e86a24f48f877edb2425` (2025-03-18; owner-approved download of
  `misaki/zh_frontend.py`): `zh-g2p.json` `source.commit`, `frontend.MisakiCommit`, the headers and `NOTICE`. The
  fixture's `zhMap` was already misaki's map, key for key; no case changed. `LICENSING.md` gains one line: the folder
  (except `sandhi.go`, qinqin's own MIT port of `toneSandhi.ts`) stays Apache-2.0.
- **Corrected (pinyin):** `pinyin.ToNumbered("zhǎnlǎnguǎn")` split as `zhan lang uan`: the splitter accepted a bare
  zero-initial `uan`. Pinyin writes such syllables with `y`/`w`, so the splitter now never takes a bare `i`/`u`/`ü`
  syllable inside a run (a whole token still goes to `parse` as before); a case in `pinyin_test.go`.
- `JaPhonemes(text, reading, njd)` as planned (no context; C6 closes over it). An NJD line whose surface holds a
  comma is read back together; a line it cannot read is skipped.
- `ZhPhonemes(hanzi, reading)`: the reading is split with `pinyin.ToNumbered` (its punctuation ignored) and aligned
  one syllable per Han character; the text's `。，、？！.,?!` become tokens, any other non-Han symbol (and Latin) is
  `ErrNoReading`. **Erhua** comes from the reading, not misaki's word lists: a neutral-tone `er` (CC-CEDICT's `r5`,
  `ToNumbered`'s `er5`) after a syllable is `R` on it, on 儿 or as a syllable more than the characters (画 read
  `huàr`); a full `er2` stays a syllable (女儿); `e` with erhua is `er` (misaki's `_eR → _er`); never across
  punctuation. The syllabic nasals `n`/`m` map to ㄋ/ㄇ (pypinyin's finals in misaki); `ê`, `ng`, `yo` are
  `ErrNoReading`. misaki's `/` word separator is not written (there is no segmenter; the fixture has none).
- `ZhReading(hanzi, lookup ZhLookup)`, `ZhLookup func(forms []string) (map[string]string, error)`: one batched call
  with every Han substring up to 8 characters, the answer the first pinyin reading (marked) of the best entry.
  **Left for C6:** no existing lexicon function answers that (`lexicon.Store.Pinyin` is toneless and skips unread
  characters), so C6 adds the query beside it, and must keep the text out of its error (`Pinyin`'s error quotes it).
- `kokoro`: `ParseVocab(tokenizerJSON) (Vocab, error)` (the plan's `Vocab(...)`; `Vocab` is the type; every key one
  character, ids 0–255, `$` = 0), `Tokens`, `CheckLength` (`ErrTooLong`, `speech_too_long`), `ParseVoice` and
  `StyleRow`, `Guard` (a copy with ≤ 1 % non-finite zeroed) and `GuardWithRetry(func(retry bool))` (`ErrFailed`,
  `speech_failed`), `TrimSilence` (silence compared in float32, so ±0.001 is silence), `WAV`.
- Maintainer-only tests (skipped without the variables): `QQ_KOKORO_JA_TOKENIZER`/`QQ_KOKORO_ZH_TOKENIZER` (the
  fixture subsets carry the real ids; every character the front ends write is in the real vocab, except `«`/`»`,
  which the contract drops) and `QQ_MISAKI_ZH_FRONTEND` (the Go map is misaki's `ZH_MAP`). All passed on 2026-12-09
  against S1's local copies.

### Task C6: The speech service: requests, cache, limits, privacy

**Files:** create `server/internal/speech/{service.go,cache.go,limits.go,doc.go}` with tests.

- [ ] `Service.Speak(ctx, user, req)`:
  1. Validate and normalise (NFC, trim, collapse, ≤ 200 code points).
  2. Resolve `entryId` through the entry store with the caller's visibility (404 when hidden).
  3. Front end, then tokens (≤ 400).
  4. Compute the key (HMAC, `cache.json`).
  5. On a hit, touch `used_at` and return.
  6. On a miss: the rate limit (misses), then the queue (per-user in-flight 1, global 16, wait 15 s), then the
     manager's `synth`, then the guard with one retry (`.` appended), then trim, WAV, write `.tmp` and rename, insert
     the row, evict the least recently used above the cap.
  7. Concurrent misses for the same key share one synthesis (singleflight).
- [ ] The HMAC key is `secretbox`'s `Sealer.MAC("qinqin-speech-cache-1", message)` (`speech/cache.json`; the same
  root the secretbox uses). It is never written or logged.
- [ ] Privacy: the service logs only `lang`, the token count, the duration and error codes. A test captures the log
  output of a full POST (through the API test server) with the text `PRIVACY-MARKER-語` and asserts the marker is
  absent; the same check covers the sidecar's stderr path.
- [ ] Tests:
  - a hit doesn't call the engine; same text and voice from two users → one row and one synthesis;
  - the rows have no user or text; eviction at a small cap;
  - NaN once → ok; NaN twice → `speech_failed`;
  - limits: in flight, queue full → busy, wait timeout, rate limits with `Retry-After`;
  - zh text without a reading and no dictionary → `speech_no_reading`;
  - `-race`.
- [ ] Commit `feat(speech): speak with a shared, private clip cache and bounded resources`.

**As built (2026-12-09; corrections of the plan against the code):**

- API for C7: `speech.NewService(Options{DB, DataDir, Engine, Sealer, Cache, Limits, Logf, Now})`;
  `Service.Speak(ctx, userID, Request{Lang, Text *string, EntryID *int64, Reading *string, Voice}) (Result, error)`;
  `Result{Key, Seconds}` with `Clip()` (`/api/speech/clips/<key>.wav`). A failure is a `*speech.Error{Status, Code,
  Message, RetryAfter}` with the codes of `auth/errors.json` (`bad_request`, `not_found`, `speech_unavailable`,
  `speech_too_long`, `speech_no_reading`, `rate_limited`, `speech_busy` with `RetryAfter` 5, `speech_failed`); any other
  error is internal, a context error the client's. The route maps them and writes `Retry-After`. `Engine` is an
  interface (`Available`, `Synth`, `NJD`); `*engine.Manager` is one. A nil `Sealer` (no usable `QINQIN_SECRET`), a
  missing engine, the switch off or no ready pack of the language is `speech_unavailable`.
- `speech.Cache` (`NewCache(db, dataDir, capBytes)`): `ClipKey`, `ValidKey`, `Path`, `Lookup` (refreshes `used_at`; a
  row whose file is gone is dropped and misses), `Put` (temporary file, rename, row, LRU eviction in one write
  transaction, files removed after the commit), `Bytes`, `Clear`. Writes are serialized, so emptying never races a
  store. It is `api.SpeechCache`: serve now passes it with `WithSpeechCache` (`QINQIN_SPEECH_CACHE_MB` × 1,000,000);
  C7 builds the service with the same cache.
- Limits: the two hourly budgets are `ratelimit.Buckets` (a full bucket of the hour's budget refilling evenly, so a
  rolling hour never allows more), keyed by `ratelimit.Keyer` HMACs of the user id. Every valid-shaped POST spends a
  request; a miss spends a synthesis before it queues. The queue counts a request as waiting from its admission
  until it runs (its user's slot, then the language's slot, one 15 s deadline for both); a request that joins
  another's synthesis of the same clip (singleflight by key) stops counting. Once a synthesis starts it runs to its
  end even when its request is gone (the manager's 30 s timeout bounds it), so the clip is there for the waiters.
  **Added:** a Japanese request needs the sidecar's `njd` before the key is known (hit or miss), and it may wait
  behind a synthesis; it waits at most the queue's 15 s, then `speech_busy`.
- `entryId`: `lexicon.Store.Get` loads only what ctx's viewer may see, plus the `LocalHidden` check of
  `entryFromPath`; an entry of another language than `lang` is 400 `bad_request` (the contract had no case). The
  user's own patch of the entry (overlay) is not applied: the shared entry's first form and first reading
  (`pinyin` for zh, `kana` for ja) are read.
- The lexicon query is `lexicon.Store.PinyinReadings(ctx, forms)`: the stored (tone-marked) first pinyin reading of
  the best-ranked entry per form, local headwords filtered as the Best resolutions do (`NoLocal` set from
  `pack.LocalHidden`); its errors carry only a count.
- A reading longer than 1,024 bytes after normalising is `speech_too_long` (the sidecar's `njd` limit); the texts and
  readings are normalised the same way (NFC, white space collapsed).
- **Moved to C7 (privacy through the API):** the routes come in C7, so C6's marker test runs the service and the real
  sidecar boundary (`qinqin-speech-fake` with the new test flag `--echo-stderr`, which writes every `njd` text to its
  stderr) and checks the service's, the manager's and the standard logger's output, the errors, the rows, the file
  names and the database files. C7 adds the same marker check of the request log through the API test server.
- **For C7 (contract):** `api.json`'s `seconds: 0.5` for "the fake engine's sine" does not match
  `qinqin-speech-fake`, which answers 600 samples per id (学校's 8 ids: 0.2 s). C6's in-process fake answers 0.5 s;
  C7 either changes the fake binary's sine length or the fixture's `seconds`.

### Task C7: Routes, reconcile, backup

**Files:**

- Create `server/internal/api/area_speech.go`, `handlers_speech.go` and tests.
- Modify the authz matrix, `maintenance_routes.go`, the route fixtures, the generated docs,
  `docs/wiki/API-Routes.md`, the backup and offsite exclusion lists (next to `ai-speech/`), and the startup
  reconcile.

- [ ] Routes from D3:
  - `GET /api/speech` (`accUser`, read tokens);
  - `POST /api/speech` (`accUser`, `noTok`, maintenance `deny`; body ≤ 4 KiB, decoded strictly);
  - `GET /api/speech/clips/{file}` (`accUser`, read tokens; `file` parsed with `^([0-9a-f]{64})\.wav$`, the path
    built only from the parsed key).

  The service worker classifies all three as `bypass` (the route-walk fixture records it).
- [ ] Reconcile at start:
  - a speech pack's files are missing → `state = files-missing` (no outbound request: assert the fetcher is never
    called);
  - orphan clip files without a row are deleted, and rows without a file are dropped;
  - the engine is detected and the result kept for `GET /api/speech` and the admin page.
- [ ] Backup: the server backup and the offsite copy leave out `packs/speech/` and `speech-cache/`, as they leave out
  `ai-speech/`. A test checks the file list. `docs/wiki/Admin-backup-and-recovery.md` is updated.
- [ ] Tests:
  - 401 without a session; POST with an access token refused; the clip with a read token allowed;
  - `entryId` of another user's private dictionary entry → 404;
  - an evicted clip → 404 `speech_clip_gone`; ETag and 304; Range 206;
  - `enabled: false` when the engine is missing, no pack is installed, or the switch is off;
  - the route walk, the authz matrix and `access_order_test.go` pass;
  - `AppPolicy` unchanged (no `wasm-unsafe-eval`).
- [ ] Commit `feat(api): natural voice routes, reconcile and backup exclusion`.

**As built (2026-12-10; decisions given for C7 and corrections of the plan against the code):**

- **Routes.** The area `speechAPI` (`area_speech.go`, `handlers_speech.go`): `GET /api/speech` and
  `GET /api/speech/clips/{file}` are `accUser`, `tokReadGlobal` (no per-workspace data; both added to the v1 token
  table of `tokengate_test.go` with api.json as the spec, and to `auth/tokens-routes.json`), `POST /api/speech` is
  `accUser`, `noTok`; all three `ownServer` (the caller's own patch of an entry is read from the session, as on
  `GET /api/entries/{id}`). **Corrected (maintenance):** the plan's and fetch.json's "class deny" is the class
  `write` of `maintenance_routes.go` (503 `maintenance` before the handler), as C3 found; the two GETs are `read`.
  POST decodes strictly with `decodeBody` (4 KiB, `too_large`; an unknown member `bad_request`) and maps
  `*speech.Error` to its code, message and `Retry-After` (`handleSpeak` is listed in `dynamicCodeWriters`). The clip
  route parses `^([0-9a-f]{64})\.wav$`, builds the path only from the key (`Cache.Path`), and answers a missing file
  404 `speech_clip_gone`; headers as api.json (`setFileHeaders` adds the files' sandbox CSP as for audio clips),
  Range and `If-None-Match` through `serveContent`. The service worker classifies all three `bypass`
  (`classify.ts` unchanged: the route loop of `classify.test.ts` asserts it from the fixture). **Added:**
  `body_decode_test.go` now scans the receivers `adminFetchAPI` and `speechAPI` too (C3's routes had escaped the
  scan), with cases for `POST /api/speech`, `POST /api/admin/packs/available/{id}` and `PUT /api/admin/speech`.
  **Corrected (files):** `docs/wiki/API-Routes.md` is generated by `scripts/gen-api-docs.mjs`; the hand-written rows
  are in `docs/wiki/API-Reference.md` (Audio, and the 4 KiB body limit).
- **One cache (decided).** Serve's new step `reconcileSpeech` (after `detectSpeech`, before the bundled installs)
  makes the one `*speech.Cache` (`QINQIN_SPEECH_CACHE_MB`) and passes it with `WithSpeechCache`; `api.newServer`
  builds the service after the options (`initSpeech`) with that cache, the engine of `WithSpeechEngine` (when it is
  also a `speech.Engine`, as `*engine.Manager` is), `QINQIN_SECRET`'s sealer and `log.Printf`. Without
  `WithSpeechCache` both share a new default cache. A test empties the cache through Server admin and gets
  `speech_clip_gone` for a clip the route made.
- **Entry edits (decided).** With `entryId` the voice speaks what the learner sees: `speech.Options.Entry`
  (`EntryFunc` → `EntryView{Language, Written, Readings}`, `ErrNoEntry`); the API passes the view of
  `GET /api/entries/{id}` (the visibility check, now `server.visibleEntry` shared with `entryFromPath`, the
  server's and groups' corrections, then the caller's `overlay.Apply`), and `speech.DefaultEntry` is the same
  without corrections. The written form is the entry's `written` (its display form), no longer the raw first form;
  this replaces C6's note "the user's own patch is not applied".
- **Fake seconds (decided).** Contract kept: `qinqin-speech-fake` now answers 12,000 samples (0.5 s) for every
  synth, whatever the ids; C4's manager test checks that length.
- **Lexicon errors (decided).** `lexicon.Store.Pinyin`'s errors name a count, not the text (a test with a marker).
  Other lexicon errors that quote a form or a search text (`search.go`, `lexicon.go` best-entry lookups,
  `compounds.go`) are not on the speech path and stay as they are; noted for a later clean-up.
- **Reconcile.** `speechpack.Reconcile` marks a ready pack `files-missing` when a manifest file is not a regular file
  of its size (sizes only: hashing 200 MB at every start is too slow; the service reads the files it uses, an install
  checks every hash) and never sets one back to ready. `Cache.Reconcile` removes every file under `speech-cache/` that
  is not a clip with a row (orphans, `.tmp-*`, anything else) and drops rows without a file. The engine detection
  stays `detectSpeech`'s, kept in the manager's `Status` for `GET /api/speech` (`Service.Status`) and the admin page.
  The step has no fetcher; an API test checks that a files-missing pack is listed as such and never reaches the
  fetcher.
- **Backup.** `backup.WriteServer` (also the off-site copy) skips `packs/speech/` (`backup.SpeechPacksDir`, tied to
  `packs.SpeechStore` by a test) and never had `speech-cache/`; `EstimateServerBytes` skips it too.
- **Privacy through the API.** `TestSpeakLeavesNoTraceOfTheText` sends marker texts (success and every refusal,
  also as `lang`, `voice`, an unknown member and malformed JSON) through the test server and finds the marker in no
  standard-log line (the API and the service log there), answer, header, clip URL, row or file name. There is no
  per-request access log in the server; the metrics label is the route pattern.

---

## Phase D — web (no engine in the browser)

### Task D1: API client and status

**Files:** create `apps/web/src/lib/api/speech.ts`, `speech.contract.test.ts` (`Wire<T>` against `api.json`, #419),
`apps/web/src/lib/audio/naturalVoice.svelte.ts` and its test.

- [ ] `getSpeechStatus()` (cached per session, refreshed on reconnect). `speak({lang, text?, entryId?, reading?,
  voice}) → Promise<string /* clip url */ | null>`, which never rejects: null on 404/422/429/502/503 and when offline.
  A 429 or 503 sets a cool-down from `Retry-After`, as the AI voice does. A clip fetch that gives `speech_clip_gone`
  asks once again with POST.
- [ ] `naturalVoice.svelte.ts`: `available(lang)` and the learner's `naturalVoice` setting.
- [ ] Tests: the contract; the cool-down; offline → null without a request; clip gone → one retry.
- [ ] Commit `feat(web): natural voice client`.

**As built (2026-12-09; corrections of the plan against the code):**

- `lib/api/speech.ts` holds the wire calls only: `fetchSpeechStatus(api?)` (an answer that is not a status, e.g. an
  older server's 404, reads as nothing offered: `readSpeechStatus`), `requestSpeech(body, api?)` and
  `fetchSpeechClip(path)` (only a path matching the clip pattern is ever fetched: `isClipPath`).
- **Corrected (where the state lives):** "cached per session" follows record 0009: the session owns a `NaturalVoice`
  (`session.naturalVoice`, `lib/audio/naturalVoice.svelte.ts`), next to `session.aiVoice`. Its `getSpeechStatus()` reads
  `GET /api/speech` once per session (concurrent calls share one request; offline it stays unknown and is asked again),
  and `watch(window)` marks it stale on an `online` event, so the next need (Settings, a play) reads it again; the event
  itself sends no request, which keeps the reconnect's requests the sync's (`eventsSync.dom.test.ts`). `speak(req)` is the method of that object; it uses the
  session's clip slots (`ClipCache`), so a clip already played plays again offline. `available(lang)`, `usable(lang)`,
  `choice` (the setting), `pack(lang)` (the credit) and `cooling` are what D2 and E1–E3 read. `SessionDeps.offline`
  now also passes the connectivity's `online`.
- **Moved here from D2:** `readNaturalVoice` and `NATURAL_VOICE_KEY` in `lib/audio/settings.ts` (the voice reads the
  setting). `readAudioSettings` is unchanged, so the `parse` cases of `workspace-settings.json` stay as they are.
- The cool-down follows `audio/ai-voice.json` `order.natural`: Retry-After of a 429 or 503, else `cooldownMs` (60 s),
  after a 502, a network failure or a clip gone twice. A text the server cannot read (422, 413) or an entry it hides
  (404 `not_found`) is null for that request only, with no cool-down; 404 `speech_unavailable` reads the status again.
  Requests the client can tell are invalid (no text or both, an entry id that is not a positive integer, more than
  `maxTextRunes`, a language or voice the status does not list) are never sent.

### Task D2: Settings → Audio: the voice choice

**Files:** modify `apps/web/src/lib/settings/AudioSettings.svelte` (+ `AudioSettings.test.ts`, dom test),
`lib/audio/settings.ts` (`naturalVoice` key, default `female`), the i18n files (en/de/ja + notes), and
`docs/i18n/{de,ja}/REVIEW.md`.

- [ ] A radio group "Natural voice (from the server)": Female / Male / Device voice only. The note "Needs a connection
  to your server. Offline, your device's voice speaks.", a "Play a sample" button, and a licence link to
  `/sources#sources-speech`. Shown only when `GET /api/speech` is enabled for the workspace's language.
- [ ] Tests: hidden when disabled or for es; it saves `naturalVoice`; the sample plays through the player seam.
- [ ] Screenshots: a new baseline only, rendered by CI (no existing baseline regenerated, #402).
- [ ] Commit `feat(settings): choose the natural voice`.

**As built (2026-12-09; corrections of the plan against the code):**

- `AudioSettings.svelte` takes `language`, `natural` (the session's `NaturalVoice`) and `player` (`{ play }`, the
  session's player) as props from the settings page; without `natural` it shows no voice choice, so the existing
  server-rendered `AudioSettings.test.ts` stays as it is. The natural voice is its own level-4 section after Audio
  (like the AI voice): a `RadioList` (Female, Male, Device voice only), the note, a line that says why the device
  voice speaks *now* (offline, or the voice cooling down after a failure), Play a sample (the AI voice's sample
  sentence, made in the chosen voice and played as `naturalClip(url)`; disabled offline), the credit (the pack's
  attribution and licence "as stated" from `GET /api/speech`) and a link row to `/sources#sources-speech` (the anchor
  comes with F1). `onChange` takes `Record<string, unknown>` now.
- **Corrected (tests):** the dom tests are a new `AudioSettings.dom.test.ts` (the dom project only runs
  `*.dom.test.ts`); `naturalVoice` parsing is tested in `lib/audio/settings.test.ts` (D1).
- **Deferred to F3 (screenshots):** no screenshot spec is added here. The e2e stack has no `GET /api/speech` until C7
  and no engine until F3's fake engine, so a baseline now would show nothing of the voice; F3 adds the new baseline
  (rendered by CI, #402).

### Task D3: Server admin: Available to install and Speech

**Files:** modify `apps/web/src/lib/settings/PackManager.svelte` (+ dom tests) and `AdminSettings.svelte` (a Speech
section), `lib/api/admin*.ts` (+ a contract test against `fetch.json`), the i18n files and REVIEW.md.

- [ ] Available to install: name, language, size, licence and attribution as stated. Install opens the licence check
  box, then progress with Cancel, then Installed. The Speech tab of the installed list shows "Files missing:
  reinstall" when that applies. With fetching off, the section explains `QINQIN_PACK_FETCH`.
- [ ] Speech: the switch "Offer the natural voice", each language's state (installed, engine present or missing with
  the reason, running/idle), the memory and CPU notes of D4, the cache size, and Empty cache (confirm sheet). Without
  the engine: "This server build has no speech engine (build with WITH_SPEECH=1)".
- [ ] Tests: the check box gates Install; the progress states; the error texts; the switch saves; the engine-missing
  text.
- [ ] Commit `feat(admin): install speech packs and switch the natural voice`.

**As built (2026-12-09; corrections of the plan against the code):**

- **Corrected (files):** the client is one new `lib/api/adminSpeech.ts` (`listAvailable`, `startFetch`,
  `fetchProgress`, `waitForFetch`, `cancelFetch`, `getSpeechAdmin`, `putSpeechAdmin`, `clearSpeechCache`) with
  `adminSpeech.contract.test.ts` against `fetch.json`. A malformed list reads as fetching off, so the old pack tests
  (which answer unknown routes with `[]`) see no new status or alert.
- **Corrected (component):** Available to install is its own `lib/settings/AvailablePacks.svelte` (+
  `AvailablePacks.dom.test.ts`), placed in `PackManager.svelte` before "Upload a pack". It lists the packs from `GET
  /api/admin/packs/available`, follows a fetch that is already running when the page opens, and polls the progress
  once a second (`fetchProgressText` in `packsView.ts`). The licence check is the same switch and wording as the
  upload's review, and it sends the licence exactly as shown. Errors are the codes' texts (`apiErrorText`).
- **Files missing:** the flag comes from the available list (`filesMissing`), not from `GET /api/admin/packs`.
  `PackManager` takes the list from `AvailablePacks` (`onlist`) and marks the speech pack in the installed list ("Files
  missing: reinstall it from Available to install"); Available to install offers Reinstall.
- **Corrected (section):** Speech is a new admin section `speech` (`lib/admin/sections.ts`: the tile "Speech" with
  the `sound` icon in the Server group after AI; `AdminSettings.svelte`; the e2e route lists of `axe.spec.ts` and
  `phone-width.spec.ts`), with `lib/admin/SpeechAdmin.svelte` and `speechView.ts` (+ `SpeechAdmin.dom.test.ts`).
  The page also shows the engine found (protocol, ONNX Runtime, jpreprocess), why there is none (`missing` with the
  `WITH_SPEECH=1` text, `failed`, `protocol`), `QINQIN_SECRET` missing or invalid, and a link row to Packs. The
  switch reverts if the PUT fails. Empty cache uses the plain confirm sheet (the route needs no re-authentication).
- **Corrected (D4 notes):** the server does not expose `QINQIN_SPEECH_IDLE` or `QINQIN_SPEECH_CACHE_MB` to the page,
  so the notes give the defaults and name the variables ("about 400 MB … unloads after 10 minutes without use
  (QINQIN_SPEECH_IDLE)", "up to 500 MB by default (QINQIN_SPEECH_CACHE_MB)"). They also say that the cache holds no
  text and no account and is not backed up.
- No screenshot here, for the same reason as D2 (F3).

---

## Phase E — integration into Say it (starts only after #519 is merged into `develop`)

### Task E0: Merge `develop`

- [ ] `git fetch origin && git merge --no-ff origin/develop`, resolve, run the gates, record the merge commit.
- [ ] Re-read the merged `lib/speaking/modelSource.ts`, `SpeakPanel.svelte`, `SlideCompare.svelte`,
  `lib/audio/cue.ts`, `lib/audio/aiVoice.svelte.ts` and the session's play path. Adjust E1–E3 to the merged names in
  the ledger.

**As built (2026-12-10; corrections of the plan against the code):**

- **Corrected (what E0 merges):** #519 was not in `develop` yet, so E0 merged `origin/feat/492-speaking-waveforms`
  (head `9bcdbac26`, #519) with `--no-ff` instead of `develop`; when #519 lands in `develop`, the speech branch merges
  `develop` and the same commits fold in. Conflicts: `docs/i18n/{de,ja}/REVIEW.md` (both sides' new sections kept, the
  speech sections first) and `docs/wiki/Android.md` (#519's longer "Device voice" line, then this branch's "Natural
  voice" line). #519 changed no contract version: the speech contract stays 164.
- The merged names E1–E3 use: `lib/speaking/modelSource.ts` (`ModelSource`, `modelSources`, `modelLoader`,
  `firstModelAudio`), `SlideCompare.svelte` (`modelSource` prop → row label), `SpeakPanel.svelte` (`loadModel`,
  `onPlayModel`), `lib/audio/player.ts` (`createPlayer`, `SpeakVia`, `naturalClip`), `lib/audio/button.ts`
  (`activate`, `buttonState`, `canSound`), `lib/audio/voice.ts` (read aloud's sources).

### Task E1: The `natural` model source and its label

**Files:** modify `apps/web/src/lib/speaking/modelSource.ts` (+ tests and a contract test against `speech/order.json`),
`lib/audio/cue.ts` (`CardAudio.entryId?`, `reading?`), `SlideCompare.svelte` (label), `SpeakPanel.svelte`,
`lib/features/flashcards/cards/speaking.ts` (`voiceAudio` true when the natural voice can give audio),
`docs/contracts/cards/speaking.json`, the i18n files.

- [ ] `ModelSource` gains `'natural'`. The order is clip → ai → natural → device (open question 3; if the owner
  overrules, swap the last two). The loader posts through D1 and reads the clip through the session's `ClipCache`. A
  failure (null) falls through.
- [ ] Label `study.speaking.slide.modelNatural`: en "Model · natural voice", de "Vorlage · Sprachmodell",
  ja "お手本・音声モデル".
- [ ] Tests: every `order.json` case; offline skips natural; an AI failure falls to natural; natural failing falls to
  Android device audio; es never uses it; the label renders; the privacy line in Say it now also says the text goes to
  your own server for the natural voice (the wording is checked against `SpeakPanel`'s current line).
- [ ] Commit `feat(speaking): the server's natural voice gives the model's wave`.

**As built (2026-12-10; corrections of the plan against the code):**

- `ModelSource` gains `natural`; `modelSources` is clip (alone) → ai → natural → device. The loader asks
  `NaturalSpeech.speak(naturalRequest(audio))` (`lib/audio/cue.ts`: the text the voices say with the word's pinyin,
  `CardAudio.reading`), the same request the player's natural step sends (E2), so the clip is the session's one.
  `NaturalVoice.mayTry(lang)` decides whether it is tried: chosen, online, not cooling down, and offered as far as the
  session knows (before `GET /api/speech` answered it may be, and `speak` reads the status first). A null answer falls
  through. An AI failure before it tells the AI voice's notice that the device voice speaks only when it is next.
- **Corrected (the label):** de „Vorlage · Natürliche Stimme“, ja 「お手本・自然な音声」 (en "Model · natural voice" as
  planned) instead of „Vorlage · Sprachmodell“ / 「お手本・音声モデル」: review focus 6 asks that the label name the
  natural voice, and Settings → Audio, the pack type and the Sources page call it that.
- **Corrected (readings):** a card sends `text` with its pinyin (`reading`), not `entryId`: a Japanese card speaks its
  pinned kana reading as the text (an `entryId` would make the server take the first reading), and a pinned pinyin
  keeps a polyphone right. Free text sends the text alone.
- **Corrected (`order.json`):** its first case listed every source as a candidate beside a recording; #519 decided a
  recording is the model alone. The fixture follows the merged code (CHANGELOG, contract 164 unchanged).
- Review focus 6: `audible()` (≤ 1 % non-finite samples and an RMS of at least 1e-4, as `kokoro.json`'s guard) keeps a
  clip of NaN or silence from showing as a flat model wave: the take's wave alone with the note. The privacy line gains a
  second sentence while the model's wave is the natural voice ("made on your own server from the text, never from your
  recording"); the first sentence (about the take) was right as it was.
- Tests: `modelSource.contract.test.ts` (every `order.json` case through the real loader), `modelSource.natural.test.ts`,
  `SpeakPanel.natural.dom.test.ts`; `speechContracts.test.ts`'s written-out rule follows the corrected case.

### Task E2: Play the model plays the same clip

**Files:** the session's play path (whichever file #519 left as the owner of "Play the model"), with tests.

- [ ] When the wave's source is `natural`, Play the model plays that clip from the `ClipCache`: one POST serves both.
  On failure it uses the next source, as today. No overlap when pressed twice.
- [ ] Tests: one `speak` call (spy) for the wave and the play; the fallback order.
- [ ] Commit `feat(speaking): Play the model plays the natural voice you see`.

**As built (2026-12-10; corrections of the plan against the code):**

- The owner of "Play the model" is the shared player: Say it and the cards press it through `activate` (#519 left it
  there; the wave's own "Play the model" in SlideCompare already plays the decoded blob). `createPlayer` takes the
  session's `NaturalSpeech` as its last argument (`session.player` passes `session.naturalVoice`), and `speak` tries,
  after the AI voice, the natural voice whenever `mayTry(lang)` (unless `via.natural === false`), then the device voice.
  `activate` passes the card's `reading` (`SpeakVia.reading`), so the request equals Say it's (`naturalRequest`) and
  `NaturalVoice.speak` answers from the session's slots: one POST, the same object URL, the same bytes, in either order.
- On failure: no clip (speak's null) → the device voice when allowed; a clip that will not play cools the natural voice
  down (`failed`) → the device voice. A newer play, speak or stop drops a late clip (one token for the AI and the
  natural step), so pressing twice never overlaps.
- Tests: `lib/audio/player.natural.test.ts` (the step, its fallbacks, stop and double press, and the one-POST check
  through `modelLoader` and `activate` with a real `NaturalVoice`).

### Task E3 (only if open question 1 is answered yes): every play button

**Files:** `lib/audio/player.ts` and `voice.ts` (a `natural` step after the AI voice, before the device voice),
with tests.

- [ ] Order: clip → AI voice → natural (online, enabled, `naturalVoice ≠ off`) → device voice. A spinner shows while
  waiting; after 4 s without a clip the device voice speaks instead.
- [ ] Tests: the order; the timeout fallback; `off` behaves exactly as today; offline behaves as today.
- [ ] Commit `feat(audio): the natural voice reads play buttons`.

**As built (2026-12-10; corrections of the plan against the code):**

- **Where the step lives:** the player's `speak` (E2) tries the natural voice after the AI voice whenever
  `NaturalSpeech.mayTry(lang)`, or when the clip of the request is still in the session's slots (`cached`: it plays
  again offline, as `Install-and-offline.md` and the speech README say). E3 adds the wait: no clip within
  `NATURAL_VOICE_WAIT_MS` (4 s) and the device voice speaks; the request goes on and fills the slots for the next play;
  a slow answer is not a failure (no cool-down). Read aloud gets `naturalVoiceSource` in `voice.ts` (one request at a
  time, `prepare` queues the next sentence, the same 4 s), chained by `readerAloud.svelte.ts` as AI voice → natural
  voice → device voice when the session knows the server speaks the book's language.
- **Visibility:** `CardAudio.natural`/`ButtonInput.natural` say the natural voice is *known* to speak the language now
  (`NaturalVoice.usable`): a play button, `canSound`, `listeningSound` and a course's listening lessons then count it
  as a voice even without a device voice, and the button's title is "Natural voice" when it speaks first. The status
  is read when a play first tries the voice, by Settings → Audio, by Say it's model, and by a listening, dictation or
  speaking card that would otherwise have no sound (`resolveListening` asks `GET /api/speech` once then). A play
  button on a device with no voice at all appears once the session knows; no request is sent on page load.
- **Corrected (spinner):** no separate spinner. The play button's pressed state (■, `aria-pressed`) already shows from
  the tap until the sound ends, as it does while the AI voice fetches; the wait is at most 4 s.
- `audio/ai-voice.json`: `order.natural` folded into `order.cases` (every case says `natural` and `naturalCooling`; one
  more case: the natural voice with the device fallback off). `voiceOrder` learns the step;
  `lib/audio/player.order.test.ts` runs every case through the real shared player (a play button) and through read
  aloud's real sources; `speechContracts.test.ts` checks the folded shape.
- `Device voice only` (`naturalVoice: off`) leaves every path exactly as before (`mayTry` false, `usable` false).
- Docs: `Flashcards-study-sessions.md` (Say it's sources, the natural voice's label, Play the model, offline),
  `Admin-data-packs.md` and `NEXT.md` (the "comes with #519" lines), `Android.md` (#519's device-voice file only when
  the natural voice does not give the model), `ROADMAP.md`, record 0012's "Touched by", `contracts/audio/README.md` and
  `speech/README.md`.
- Tests: `player.natural.test.ts` (the wait, the offline replay), `voice.natural.test.ts`, `button.natural.test.ts`,
  `player.order.test.ts`.

---

## Phase F — licences, docs, end-to-end, real-app check

### Task F1: Licensing documents, Sources page, licence lint

**Files:** modify `LICENSING.md`, `docs/sources.md`, `scripts/check-sources.mjs` (+ test: `FETCHED_PACKS` gains
`kokoro-ja` and `kokoro-zh`; optionally a check that the "Speech packs" section names each recipe's commit SHA from
`recipes.json`), `apps/web/src/routes/sources/+page.svelte` and `lib/sources/sections.ts` (a "Speech" section, with
id `sources-speech`, from `GET /api/speech`'s pack credits, plus a core credit "Speech front ends and engine": misaki,
cutlet, jpreprocess, naist-jdic, onnxruntime, ort), `page.dom.test.ts`, the i18n files.

- [x] `docs/sources.md`: replace the "Kokoro-82M … REJECT for v1" row with a **USE (owner decisions 2026-12-09,
  synthesized on the server)** row. The new section "Speech packs (natural voice)" covers: the pinned inputs, the
  licence evidence (model cards quoted, with their dates), the CC BY training-data credits, the synthetic-data caveat,
  the image packages and their licences (from S1), and the rejected alternatives (sherpa's repack; phrase-pinyin-data;
  `ja_words.txt`; the in-browser engine of revision 1, rejected for the CSP).
- [x] `LICENSING.md`: "### Speech packs (Kokoro): Apache-2.0"; the misaki-derived `server/internal/speech/frontend/`
  added to "Not everything inside the Go server is MIT"; the Rust crates and Alpine's onnxruntime in
  "Dependencies"/the image paragraph.
- [x] Commit `docs(licensing): the natural voice's licences and sources` (the orchestrator's wording of the planned
  `docs(licensing): speech packs, front ends and engine credited`).

**As built (2026-12-10; corrections of the plan against the code):**

- The misaki exception and the Rust line in `LICENSING.md` were already there (C5, B2); F1 added the speech-pack
  section and the image paragraph (onnxruntime, abseil-cpp, protobuf with utf8_range, re2, libgcc/libstdc++/icu, and
  where their texts are in the image).
- **Rule k** of `check-sources.mjs` (the optional check, taken): when `server/internal/fetchpack/recipes.json` exists,
  the `## Speech packs` section of `docs/sources.md` must name each recipe's id in backticks, its licence as stated and
  every pinned commit (`/resolve/<sha>/`) and release tag (`/releases/download/<tag>/`) of its downloads. A test
  checks that every recipe of the real file is in `FETCHED_PACKS`.
- `docs/sources.md` also records the alternatives the owner did not take on 2026-12-09: **Supertonic** (OpenRAIL-M)
  and a **Spanish** natural voice (every Spanish G2P is GPL espeak-ng).
- **Corrected (Sources page):** the section is "Natural voice" (`sources-speech`), placed after Audio and **always
  shown**: the speech front ends are in every server, so their credits are not tied to an installed pack. Its table
  lists `GET /api/speech`'s languages (pack id, version, licence and attribution as stated), only for a signed-in
  visitor (the route needs a session; signed out it says so and asks nothing). The credits are a separate list
  `speechCredits` in `lib/sources/coreCredits.ts` (not under "Built into the app"): Kokoro-82M (with the CC BY
  training audio, LongMaoData and the synthetic-audio note), misaki, PaddleSpeech, cutlet, jpreprocess, naist-jdic,
  ONNX Runtime (with its Alpine libraries) and ort. `sections.test.ts` checks that the `Speech packs` section of
  `docs/sources.md` names every one of them, so the page and the doc cannot drift apart. The copyright lines are in
  `lib/i18n/allowlist.json`; 14 new keys (`sources.speech.*`, `sources.error.speech`) with de/ja drafts in REVIEW.md.

### Task F2: Wiki, NEXT.md, roadmap, architecture record

**Files:**

- Modify `docs/wiki/`: `Admin-data-packs.md` (the "Fetched by the server" row, Available to install),
  `Admin-environment-variables.md`, `Admin-deploying.md` (`WITH_SPEECH`, memory and CPU), `Admin-hardening.md` (the
  sidecar boundary, outbound fetch only on an admin action), `Admin-backup-and-recovery.md`, `Data-and-licences.md`,
  `Settings-tour.md`, `Flashcards-study-sessions.md` (Say it's sources and the offline behaviour), `Install-and-offline.md`
  (no natural voice offline), `Android.md` (the order on Android), `Project-layout.md` (`speech-engine/`),
  `Development.md` (the stage and `make speech-engine`).
- Modify `docs/releases/NEXT.md` (an "Added" entry: what it does, the admin steps, the sizes, the memory, contract N)
  and `docs/ROADMAP.md`.
- Create `docs/architecture/0012-server-speech-engine.md` (the next free number; 0011 is the last): the context
  (in-browser rejected for the CSP), the decision D1 with the options table, the consequences.
- Update `apps/web/tests/repo/wikiDocs.test.ts`/`architectureDocs.test.ts` if they list pages.

- [x] Commit `docs: natural voice wiki, roadmap and architecture record` (the orchestrator's wording of the planned
  `docs: natural voice in the wiki, release notes and an architecture record`).

**As built (2026-12-10; corrections of the plan against the code):**

- Record `0012-server-speech-engine.md` is **Accepted** (the server side it describes is built), "Touched by: #519",
  and records the owner decisions of 2026-12-09: int8 for ja and zh; the engine on the server, the CSP unchanged; the
  engine in the default image, gated by CI's image scan; the `speech` stage on `alpine:3.25`; every play button; the
  order clip → AI voice → natural voice → device voice on every platform (Android: the server voice before the
  phone's); Supertonic not taken (OpenRAIL-M); Spanish on the device voice (every Spanish G2P is GPL espeak-ng).
  `Architecture-overview.md` now cites records 0001 to 0012 and has a paragraph on it; `Development.md` names it.
- `Admin-environment-variables.md`, `Admin-backup-and-recovery.md`, `Project-layout.md` (`speech-engine/`) and
  `Development.md` (the stage, `make speech-engine`) already had C4/C7/B1/B3's text; F2 added links, the
  `qinqin packs fetch` row in the command-line table of `Admin-backup-and-recovery.md` (C3 left the wiki's CLI page
  without it) and a `Project-layout.md` row for `server/internal/speech`, `speechpack` and `fetchpack`.
- **Moved to phase E:** `Flashcards-study-sessions.md` (Say it's sources and Play the model). The Say it integration
  (E1–E3) waits for #519, so the page keeps describing what exists; the other pages and NEXT.md say that Say it's model
  wave from the natural voice comes with #519. The pages describe the decided play-button order (E3) as the feature's
  behaviour, so E3 must land before this branch merges, or those lines change with it.
- The C7 note "other lexicon errors that quote a form or a search text are noted for a later clean-up" is now a
  Maintenance line in `docs/ROADMAP.md` (no issue yet).
- No `wikiDocs.test.ts`/`architectureDocs.test.ts` change was needed: both discover pages and records themselves; the
  record has its row in `docs/architecture/README.md`.

### Task F3: End-to-end with the fake engine

**Files:** create `apps/web/e2e/tests/natural-voice.spec.ts`; e2e global setup (build `qinqin-speech-fake` and point
`QINQIN_SPEECH_ENGINE` at it); a test-only recipe and fake pack through `testHooks` (`s.test`), never a production route
(the route walk asserts it).

- [ ] Scenario (CI only):
  1. The admin installs the fake pack from Available to install and switches the voice on.
  2. The learner picks Male in Settings → Audio.
  3. A ja speaking card without a clip: record with the fake microphone. The model row says "Model · natural voice",
     Play the model plays the clip (audio element events), and one POST is seen for both.
  4. The admin switches it off; the learner reloads and gets the old behaviour.
  5. Offline, it falls through to the next source with the note.
- [ ] Commit `test(e2e): natural voice with a fake speech engine`.

**As built (2026-12-10; corrections of the plan against the code):**

- **Corrected (how the fake pack is installed):** `testHooks` (`s.test`) are set only by the Go tests' `With*` options;
  the e2e suite runs the real `qinqin serve` binary, which has no way to reach them, and a test recipe would have to
  point the fetcher at a loopback HTTP server, which netguard refuses (HTTPS, public addresses only) and must keep
  refusing. So the fake pack is installed the way a server without internet installs a real one:
  `apps/web/e2e/support/speechPack.ts` writes a `kokoro-ja` pack of short text files at test time (the manifest's
  shape, sizes and SHA-256; the tokenizer's vocab is `kokoro.json`'s `jaVocab`), and `qinqin seed --packs` installs it
  before the server starts (`startServer`'s `seed`). No production route, recipe or flag changes; nothing is
  downloaded or committed (no `.onnx`/`.wav` names in history). Scenario step 1 is therefore "the server has the pack;
  Server admin → Speech shows the engine and the voice, Available to install lists `kokoro-ja` as installed (never
  fetched: an Install would leave the machine)". The switch is on by default (fetch.json), so step 4 switches it off.
- The global setup builds `server/cmd/qinqin-speech-fake` (`buildSpeechFake`; `QINQIN_E2E_SPEECH_ENGINE` uses another
  build) into `QINQIN_E2E_SPEECH_FAKE`; only the natural voice's servers (`support/speech.ts`, `startSpeechServer`)
  get `QINQIN_SPEECH_ENGINE`, so every other spec and screenshot still sees no engine. `QINQIN_SECRET` is the suite's
  throw-away random secret (`serverEnv`). No Go change was needed: seeding a speech pack is covered by
  `seed_order_test.go` and `packs_fetch_test.go`, and the wiring was tried over HTTP against the built binary.
- Say it's take comes from a stand-in `MediaRecorder` whose take is a fixed 16 kHz WAV (`fakeRecorder`), so the waves
  are the same on every run; "audio element events" are read by wrapping `HTMLMediaElement.prototype.play`
  (`watchAudio`: the `blob:` source and its `ended`).
- Tests (`tests/natural-voice.spec.ts`): Server admin → Speech and Packs (phone width, axe); Settings → Sound and
  speaking: Male saved, the sample one POST with `voice: male`, the clip fetched and played to its end (phone width,
  axe); the speaking card: Play the model through the natural voice (one POST, one clip, played), then the take shows
  "Model · natural voice" with the model's wave, the privacy line and the wave's Play the model, still one POST;
  offline: Settings' line and the device voice speaking the model with no request; switched off: no section in
  Settings and the device voice.
- **Screenshots (deferred here from D2 and D3):** `screenshots/natural-voice.spec.ts`, new baselines
  `natural-settings`, `natural-admin-speech`, `natural-available` and `natural-say-it` (`.phone`/`.desktop`, qinqin Day
  and Night), each shot as its region; the admin shots run before the first clip is made, so the cache is empty and
  the engine idle. The PNGs are rendered by CI and approved by the owner (none committed with this task).

### Task F4: Real-app check and the history scan [DOWNLOAD DL9]

- [x] On a scratch data directory (never the live one), with an image built with `WITH_SPEECH=1`, on a free
  127.0.0.1 port: install `kokoro-ja` and `kokoro-zh` from Available to install. In the ledger, record the fetch
  times, the disk sizes, the first-synthesis latency (cold and warm), the RSS per language, and that the idle unload
  frees the memory.
- [ ] The owner checks it in their own browser and the Android app (no local Playwright, per the standing rule): a
  word and a sentence per language sound right and show the wave; Play the model equals the wave; offline falls
  back; the admin switch hides it.
- [x] The history scan (prints nothing):
  - `git ls-files plugins/data-speech speech-engine/target`;
  - `git log --all --name-only --format= | grep -Ei '\.(onnx|wav)$|voices/.*\.bin$|naist-jdic.*\.tar'`.
- [ ] Commit nothing for the check itself. The notes go into the PR description draft in the ledger.

F4 results (2026-12-10, branch at 98826bea5, everything but phase E; items 1 and 3 done, item 2 waits for the owner):

- **Set-up.** Not the published image (its pinned `node`/`golang` bases are not local) and **no web build**: the
  worktree has no `apps/web/node_modules` and `npm ci` is not run, so the Go binary was built
  `CGO_ENABLED=0` with the empty `webdist` (the API works; `/` answers "web build not bundled"). The helper came from
  `docker build --target speech` (cargo 45 s in the stage). The scratch runtime: the pinned `alpine:3.25`,
  `apk add onnxruntime`, the helper at `/usr/libexec/qinqin/qinqin-speech`, the Go binary; a fresh data directory,
  a fresh random `QINQIN_SECRET`, `QINQIN_AUTO_SEED=0`, `QINQIN_BOOTSTRAP_ADMIN=off` with an admin and a learner made
  by `qinqin adduser`, published on 127.0.0.1:8098 only. The start logs `speech: engine protocol 1, ONNX Runtime 1.30.0`.
- **Fetch (DL9) through `POST /api/admin/packs/available/{id}`** (the body needs `{"license": "<the pack's licence>"}`;
  one fetch at a time, a second is `fetch_busy`): `kokoro-ja` 109,893,156 B in 12.2 s, `kokoro-zh` 128,406,021 B in
  15.2 s (progress `fetching` → `installing` → `done`). **238.3 MB downloaded, not the plan's ≈ 270 MB.** On disk:
  `kokoro-ja` 137,886,428 B (the naist-jdic archive unpacked: 44.4 MB), `kokoro-zh` 128,421,752 B. All 17 files
  re-hashed independently against `server/internal/fetchpack/recipes.json`: sizes and SHA-256 match. Then
  `GET /api/admin/speech`: engine available, `secret: ok`, ja and zh `installed: true`; `GET /api/speech` (learner):
  `enabled: true`, both languages, both voices, the pack credits.
- **Synthesis** (`POST /api/speech` as the learner, both voices; zh with the card reading). Server-side times from the
  log; the second identical request returned the same `clip` every time:

  | Text | Voice | Miss | Hit | Clip |
  | --- | --- | --- | --- | --- |
  | ja 学校 | jf_alpha / jm_kumo | 1,171 ms cold (model load 485 ms) / 852 ms | 2–3 ms | 0.65 s / 0.80 s |
  | ja ありがとうございます | jf_alpha / jm_kumo | 1,443 / 1,338 ms | 2–3 ms | 1.43 s / 1.40 s |
  | ja 今日はいい天気ですね。 | jf_alpha / jm_kumo | 1,571 / 1,430 ms | 2–3 ms | 1.60 s / 1.45 s |
  | zh 学校 (xuéxiào) | zf_001 / zm_010 | 1,428 ms cold (model load 783 ms) / 629 ms | 2 ms | 0.78 s / 0.70 s |
  | zh 谢谢 (xièxie) | zf_001 / zm_010 | 634 / 621 ms | 2 ms | 0.74 s / 0.70 s |
  | zh 今天天气很好。 (jīntiān tiānqì hěn hǎo.) | zf_001 / zm_010 | 1,625 / 1,700 ms | 3 ms | 1.69 s / 1.68 s |

  Warm synthesis runs at about real time (0.85–1.0 × the clip's length) with the default 2 threads on this machine.
- **WAVs.** All 12 clips: RIFF 16-bit PCM, 24,000 Hz, mono, length = the API's `seconds`. Not silent: RMS 0.097–0.125
  (ja) and 0.065–0.072 (zh) of full scale. `jm_kumo` touches full scale in two clips (10 samples each, 0.03 %): a
  very light clip, not audible as distortion. `GET /api/speech/clips/<key>.wav`: `audio/wav`,
  `Cache-Control: private, max-age=31536000, immutable`, the key as ETag.
- **Memory (RSS).** Go server ≈ 107–117 MB with the speech service. Each loaded language is its own sidecar: ja
  188 MB after the first clip, 218 MB after the sentences; zh 219–245 MB. **Both together ≈ 465 MB**; one language is
  well under the "about 400 MB" the env-var docs give per language.
- **Idle unload** (`QINQIN_SPEECH_IDLE=1m` for the check): each sidecar exited about 60 s after its last clip
  (`speech: ja engine stopped (idle, exit status 0, 0 stderr lines)`), and no `qinqin-speech` process was left.
- **Finding: a Japanese cache hit after the idle unload starts the sidecar and loads the model.** The key needs `njd`
  first (C6's note), and the manager's lazy start loads the model with it: the hit took 511 ms (model load 505 ms)
  and brings back the ≈ 200 MB process for ten minutes. A Chinese hit after the unload stays 3 ms and starts nothing.
  A possible follow-up: let `njd` run without `load`, or remember the key of a recent Japanese text in memory.

**After F4 (2026-12-10): Japanese cache hits without the model.** Both follow-ups were done, one on top of the other:

- **Recent keys (service).** `speech.Service` keeps an in-memory LRU of 4,096 entries from an input key to the clip
  key of recent Japanese requests (`recent.go`). The input key is `Sealer.MAC("qinqin-speech-input-1", message)` over
  the model and voice sha256, the speed, the language and the normalised text and reading (each length-prefixed), so
  the map holds HMACs and clip keys only, never a text. A map entry plus a cached clip (`Cache.Lookup`, which also
  refreshes `used_at`) is served without the engine; an entry whose clip was evicted or whose file is gone is dropped
  and the request takes the normal path. `Cache.Clear` empties the map (the cache's generation counter moves on, and
  an entry stored by a request that started before the Clear is not kept), and so does reading the ja pack again (a
  new version or a reinstall). Chinese requests never use it (their phonemes need no sidecar, and the lexicon reading
  depends on the caller's visibility). The map is per process: a restart empties it.
- **Dictionary-only `njd` (manager).** When an `njd` needs a load and no model is loaded (no sidecar runs, or the
  running one has only the dictionary), the manager sends `load` with `dict` alone (B1 accepts it); the first
  synthesis then loads the full pack into the same sidecar (a load replaces both). An `njd` while the full pack is
  loaded uses it. Serialization, the idle unload, the kill on timeout and the reaping are unchanged.
- **Measured in tests** (fake engine): after the idle unload a repeated Japanese request is served in about 2 ms with
  no sidecar start and no request to the engine; with an empty map (a new service over the same cache)
  the hit starts one sidecar whose only load is the dictionary (`start,load:dict,njd`), about 3 ms with the fake; a
  miss still goes `njd`, `load` of the full pack, `synth`. The cost: a Japanese miss on a stopped sidecar now loads
  the dictionary twice (alone, then with the model); the real-app timing of that and the real dictionary-only RSS are
  for the next real-app check.
  **Measured on the real scratch server (2026-12-10, `QINQIN_SPEECH_IDLE=1m`):** a cached Japanese clip after a
  restart answers in 8 ms and starts a dictionary-only sidecar of 3.7 MB RSS; the repeat is a memory hit in 6 ms; after
  the idle unload the repeat starts nothing (6 ms); a cached clip not yet in memory starts a 5.9 MB dictionary-only
  sidecar (8 ms). A new Japanese text (a miss) took 2,281 ms including the model load, and the sidecar then held
  212 MB. Before the fix, a hit after the unload took 511 ms and brought back about 200 MB.
- **Chinese text without a reading** answers 422 `speech_no_reading` here because no dictionary pack is installed
  (`QINQIN_AUTO_SEED=0`); with the seeded CC-CEDICT the lexicon supplies it. That matches the contract.
- **Privacy.** The server's log (all 12 clips and the 422 attempts) holds none of the texts or readings: only
  `speech: <lang> clip made, <n> tokens, <ms> ms`, the engine starts, loads and stops.
- **History scan:** `git ls-files plugins/data-speech speech-engine/target` and
  `git log --all --name-only --format= | grep -Ei '\.(onnx|wav)$|voices/.*\.bin$|naist-jdic.*\.tar'` both print
  nothing.
- **For the owner (item 2):** the scratch server stays up on 127.0.0.1:8098 with the default `QINQIN_SPEECH_IDLE=10m`
  for API checks; without a web build the browser UI and the Android check need an image with the web app.

---

## Task order and parallelism

- **Spikes:** S0, then S1.
- **Contracts:** A1 comes after S1.
- **Sidecar track (after A1):** B1 → B2 → B3.
- **Server track (after A1):** C1 → C2 → C3. C4 needs only A1 and the fake engine, and runs alongside them. C5 runs
  alongside C1–C4. C6 needs C4 and C5. C7 comes after C6.
- **Web:** D1–D3 run against the contracts any time after A1.
- **Integration:** E0–E3 start only after #519 merges.
- **Docs and tests:** F1/F2 any time after C2. F3 after D3, C7 and E2. F4 is last; it needs B3.

## Risks and notes for the owner

- **Quality:** `docs/sources.md` graded Kokoro's Mandarin D and its Japanese C. The owner's decision accepts them for
  the comparison. The owner chose the int8 models (2026-12-09); S1 left samples for listening.
- **Server load:** about 0.3–0.4 GB of memory per loaded language (S1, int8) and roughly a second of CPU per new
  word. The queue, the
  per-user limits, the idle unload and the shared cache keep it bounded. Small servers can leave the packs
  uninstalled: nothing runs then.
- **The synthetic training audio** (model card) is a provenance caveat, not a licence term on us. It is documented,
  not hidden.
- **Timing side channel:** a cached clip answers faster than a new one. This is documented and accepted: no identity
  is stored, and the content is mostly dictionary words.
- **Image size and CVEs:** Alpine's onnxruntime brings native dependencies into the image. The Trivy gate covers them;
  `WITH_SPEECH=0` is the escape hatch on a release day.
