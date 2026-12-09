# Natural voice for Say it: Kokoro speech packs in the browser (owner decision 2026-12-09) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: superpowers:subagent-driven-development (fresh implementer per task,
> independent review on the strongest model with a licensing, files, memory and security focus, one fix wave,
> mutation checks of at least three new tests per phase). Steps use checkbox (`- [ ]`) syntax. Work test-first:
> write the test, run it, see it fail, implement, see it pass. The owner always runs plans subagent-driven, but
> nobody dispatches an implementer until the owner says "start". Tasks marked **[DOWNLOAD]** need the owner's
> approval of each named download first (name, source, size, listed under "Downloads that need approval"); tasks
> marked **[RUST]** need the Rust toolchain in `/home/user/qq-tools/{rustup,cargo}`
> (`export RUSTUP_HOME=/home/user/qq-tools/rustup CARGO_HOME=/home/user/qq-tools/cargo PATH=/home/user/qq-tools/cargo/bin:$PATH`).

**Goal:** In a plain browser the device voice (Web Speech) gives no samples, so Say it (#492/#519) shows no model wave
when there is no recorded clip and no AI voice. This plan adds an **optional, opt-in speech engine that runs in the
browser**: Kokoro-82M v1.0 (voices `jf_alpha`, `jm_kumo`) for Japanese and Kokoro-82M v1.1-zh (voices `zf_001`,
`zm_010`) for Chinese, run by onnxruntime-web (wasm, one thread) in a Web Worker. An administrator installs the speech
packs on the server, which fetches pinned upstream files and checks each SHA-256. A learner turns on the natural voice
for one device, downloads it with its size shown, and from then on Say it gets a model wave, also offline. Play the
model plays the same audio, so the learner hears the wave they see. Spanish stays on the device voice.

**Architecture:**

- **Server.** A new pack type `speech`, format `kokoro-onnx-1`. A speech pack is a folder with the model, the voices, the tokenizer,
  for Japanese the dictionary of the G2P front end (the step that turns text into phonemes), and its licence files.
  It is imported into a content-addressed store `<data>/speech/` (like `<data>/audio/`). From it the server builds an
  optional data package `speech.<packId>`, whose `data.sqlite` lists every file with its SHA-256 and the hashes of its
  4 MiB chunks. The big files are served chunk by chunk from `GET /api/speech/files/{sha256}/{chunk}`.
- **Fetching packs.** `server/internal/fetchpack` adds a generic list of packs to fetch, compiled into the server:
  pinned HTTPS URLs, byte sizes and SHA-256s. It has a downloader behind netguard that checks every size and hash, and
  a staged install that goes through `packs.Import`. Two ways in: Server admin → Packs → **Available to install** (a
  licence check box, as for uploads), and `qinqin packs fetch <id> --out <dir>` for servers without internet. No model
  file is ever committed.
- **Runtime.** The code that runs the model comes from the server's own build:
  - the onnxruntime-web `.wasm`, copied from the web build's `node_modules` (same version as the bundled JS);
  - the Japanese G2P wasm (`wasm/g2p-ja/`, Rust: jpreprocess 0.17.0 with a plain C ABI, the dictionary loaded from
    bytes), built from source in a Docker stage.

  Both sit in `/opt/qinqin/speech-runtime/` and are listed in each speech package.
- **Web.** These modules live in `apps/web/src/lib/speech/`:
  - `store.ts`: download, verify, cache in Cache Storage `qinqin-speech-v1`, remove.
  - `ja.ts`: the misaki cutlet port, reusing the spike's `ja_g2p.mjs`, plus a path for a reading the caller already
    has.
  - `zh.ts`: pinyin → Kokoro zh tokens, using the app's existing `parsePinyin`/`spokenTones`.
  - `kokoro.ts`: token ids, choosing the style from the voice, and the NaN/silence guard.
  - `g2pWasm.ts`: the ABI loader.
  - `speech.worker.ts`: onnxruntime-web, `numThreads = 1`, the wasm bytes passed in through `env.wasm.wasmBinary`.
  - `engine.ts`: the page side, with a per-session LRU of WAV blobs.

  `lib/speaking/modelSource.ts` gets a new step `engine` after the Android device audio. A device setting
  "Natural voice" sits in Settings → Audio.

**Tech stack:** Go 1.27 stdlib (`archive/tar`, `compress/gzip`, `crypto/sha256`, netguard), the existing modernc SQLite;
SvelteKit 2 / Svelte 5, vitest; **new npm dependency `onnxruntime-web`** (MIT; its dependencies flatbuffers and long
are Apache-2.0, protobufjs is BSD-3-Clause, guid-typescript is ISC, platform is MIT). Rust (pinned in
`wasm/g2p-ja/rust-toolchain.toml`, target `wasm32-unknown-unknown`): jpreprocess 0.17.0 (BSD-3-Clause), whose crate
tree is MIT/Apache-2.0/Unicode-3.0/Unlicense/BSL-1.0/BSD-3-Clause, plus lindera-dictionary 7.0.0. No wasm-bindgen.

**Spec:** none separate; this plan holds the decisions (section "Decisions"). Inputs:

- the owner's decision of 2026-12-09;
- the feasibility spike in
  `/tmp/claude-1000/-home-user-www-github-qinqin--claude-worktrees-qinqin-v0100-finish-0f5f07/b6580a62-cf75-4e2d-af15-71b300630bbb/scratchpad/tts-spike/`
  (`spike/jpp-wasm/`, `spike/node/ja_g2p.mjs`, `run_ja.mjs`, `run_zh_ort.mjs`, `nan_probe.mjs`, `samples/index.txt`).
  The scratchpad may be cleared: task S0 copies the parts we reuse into the ledger first.

**Branch / worktree:** branch `feat/kokoro-speech` from `origin/develop` (this plan's commit is its first). Worktree
`<wt>` = the executing session's worktree. Ledger (gitignored): `<wt>/.superpowers/sdd/2026-12-09-kokoro-speech/progress.md`.

**Dependency on #519 (decided):** the feature branch starts from `develop`, not from #519's branch
`origin/feat/492-speaking-waveforms`.

- Phases S, A, B, C, D and F touch no file that #519 changes, so they run now.
- **Phase E (the integration into `modelSource.ts`, `SpeakPanel.svelte`, `SlideCompare.svelte` and the session's
  play path) starts only after #519 is merged into `develop`.** Then merge `origin/develop` into `feat/kokoro-speech`
  (`git merge --no-ff`, never a rebase).
- If #519 changes its API before it merges (for example `ModelSource`, `ModelLoaderDeps` or the `CardAudio` fields),
  E1 follows the merged code, not this plan's sketch.

**Numbers at build time:** ContractVersion = the next free one when A1 is built (`develop` is at **163**, and #519
takes none). Migration = `ls server/internal/db/migrations | tail -1` + 1 (`develop`'s last is
`121_offline_device_bytes.sql`, so probably `122`). Record both in the ledger, and in the CHANGELOG entry.

---

## Open questions for the owner (each with my recommendation; the plan follows the recommendation unless overruled)

1. **Should the natural voice speak every play button in a plain browser, or only Say it?** The brief's minimum is Say
   it: the wave, and Play the model when the engine made the wave. **Recommendation: yes, as task E3, after E1/E2
   land.** In a browser where it is downloaded, the natural voice replaces the device voice on the entry page's and the
   cards' play buttons, behind a second switch "Use it for all play buttons" (default on). It never replaces a clip or
   the AI voice, and never the Android app's device voice. Without your answer E3 is not built.
2. **Content Security Policy.** WebAssembly needs `'wasm-unsafe-eval'` in `script-src`, and today's policy has none.
   **Recommendation:** allow it only in the response of the speech worker's script, the built file
   `_app/immutable/workers/speech.worker-<hash>.js`, chosen by its name in the build manifest. Every page and every
   other worker keep today's policy. `'wasm-unsafe-eval'` allows compiling wasm only, never JS `eval`. Alternative:
   allow it in the app's whole policy (simpler, but wider).
3. **Docker image default.** The speech runtime (onnxruntime wasm, 14.8 MB, and the G2P wasm, about 1.4 MB) adds about
   16 MB to the image and a Rust build stage (a few minutes, cached). That is under your 20 MB line for a build
   argument of its own, but the Rust stage costs build time. **Recommendation: `WITH_SPEECH=1` by default**, so any
   server can offer the packs without being rebuilt; `--build-arg WITH_SPEECH=0` leaves the runtime out, and the admin
   page then says the packs need a build with it.

---

## Decisions (licensing first, then the best UX, then the more private/secure option)

### D1. Distribution: the server's pack system, files fetched by the server, nothing fetched by the browser from third parties

- **Packs `kokoro-ja` and `kokoro-zh`.** The pack type is `speech`, so the packages are `speech.kokoro-ja` and
  `speech.kokoro-zh`. The pack ids drop the `speech-` prefix because the package id already carries the type. The
  admin list shows "Kokoro Japanese voice" and "Kokoro Chinese voice".
- **What exists today.** Bundled packs are seeded from `plugins/data`. Large packs with a clear licence (Kanji alive
  audio, KanjiVG, the pictures) are fetched by a script in a Docker stage with pinned SHA-256s and seeded from the
  image. Uploads are capped at 128 MiB, and audio cannot be uploaded at all. No server fetches a pack at runtime yet.
- **Why speech packs are fetched at runtime instead.** Baking 220 MB of models into every image is wrong: most servers
  never use the feature, and it is far over the 20 MB line. So the server fetches the pinned upstream files when an
  administrator asks. The list of packs to fetch (`server/internal/fetchpack/recipes.json`, embedded) pins:
  - for every file: the HTTPS URL (Hugging Face `resolve/<commit>/…`, GitHub release download), the exact byte size
    and its SHA-256;
  - for each file taken out of an archive: its name, size and SHA-256;
  - the pack's licence texts, which are committed (licence texts only, never data) and embedded in the server.

  The download goes through a netguard client: HTTPS only, at most 5 redirects, every hop to a public address, a cap
  at the pinned size, the hash checked while streaming. It writes into a stage that `packs.Import` installs. A mismatch
  stops the install and leaves nothing behind.
- **Which upstream sources.**
  - **Japanese:** onnx-community `Kokoro-82M-v1.0-ONNX` at commit `1939ad2a8e416c0acfeecc08a694d14ef25f2231`
    (Apache-2.0). Files: `onnx/model_q8f16.onnx` (86,033,585 bytes; or `model_quantized.onnx`, 92,361,116 bytes, if
    S1 finds fewer NaN outputs), `voices/jf_alpha.bin` and `voices/jm_kumo.bin` (522,240 bytes each),
    `tokenizer.json`.
  - **Chinese:** onnx-community `Kokoro-82M-v1.1-zh-ONNX` at commit `6cc0f0d2ebe369a68b0df87c2b65c1af8c0ac3e3`,
    licence metadata `apache-2.0`, checked 2026-12-09. **This official ONNX conversion replaces the sherpa repack.**
    It has separate voice files, so nothing is sliced out of `voices.bin`, and no tarball carries GPL espeak-ng data.
    Files: `onnx/model_quantized.onnx` (int8, 127,356,597 bytes; byte-identical to `model_uint8.onnx`),
    `voices/zf_001.bin` and `voices/zm_010.bin` (522,240 bytes each), `tokenizer.json`. Task S1 must confirm on
    onnxruntime-web (wasm, one thread) that it takes the inputs `input_ids`/`style`/`speed`, uses the misaki-zh token
    set and gives no NaN on the probe set. If it fails, the fallback is `model_fp16.onnx` (163,630,554 bytes, same
    repository). The sherpa `kokoro-int8-multi-lang-v1_1` stays rejected: its tarball bundles GPL espeak-ng-data,
    `lexicon-zh.txt` has an unknown provenance, and it is a repack.
- **The G2P wasm: built from our source, never a release asset.** The crate `wasm/g2p-ja/` (MIT, ours; depends on
  BSD-3-Clause jpreprocess) is built in the Docker stage `g2p` (a pinned `rust:<ver>-alpine@sha256` image,
  `cargo build --locked --release --target wasm32-unknown-unknown`, `wasm-opt` skipped, `--remap-path-prefix`) and in
  the CI workflow `speech-runtime.yml`. CI builds it twice in clean directories and fails unless the two SHA-256s
  match, so the build is reproducible. Nothing is published to GitHub releases: that would mean a second root of trust
  and writes to GitHub, and the server already builds its own runtime. Non-Docker installs run `make speech-runtime`.
- **The jpreprocess dictionary: fetched by the server from jpreprocess's own release.** The tarball is
  `https://github.com/jpreprocess/jpreprocess/releases/download/v0.17.0/naist-jdic-jpreprocess.tar.gz` (15.7 MB;
  the crate's `prebuilt.json` gives MD5 `ec4d403e63de62ad6ae0a3d25b50c9f4`; the SHA-256 is recorded on the first
  approved download). The server extracts only the nine files `metadata.json`, `char_def.bin`, `matrix.mtx`,
  `dict.trie`, `dict.vals`, `dict.valsidx`, `unk.bin`, `dict.wordsidx`, `dict.words` (about 44.5 MB), each with a
  pinned size and SHA-256, and refuses any other member, a link or a path with `..`. The wasm is built **without** the
  `naist-jdic` feature and gets the dictionary as bytes (task S2). So we never host a modified dictionary, the wasm
  code stays about 1.4 MB, and the dictionary is a separate file that is cached on its own.
- **onnxruntime wasm.** The Dockerfile's `web` stage copies
  `node_modules/onnxruntime-web/dist/ort-wasm-simd-threaded.wasm` (14.8 MB at 1.31.1) and the package's `LICENSE`
  to `/opt/qinqin/speech-runtime/ort/`. A test in `scripts/dockerfile.test.mjs` checks that the copied version is the
  one in `apps/web/package-lock.json`. The JS glue is bundled into the worker chunk, so no script is loaded from a URL
  at runtime, and the worker passes the wasm bytes through `ort.env.wasm.wasmBinary`. The wasm cannot go into the web
  build: `bundleSize.test.ts` caps the build at 20 MB, and the build is embedded into the Go binary.
- **The package and its files.** The `speech.<packId>` package is small:
  - `manifest.json`, `NOTICE.md`, `LICENSES/<packId>/…`;
  - `data.sqlite` with three tables: `speech_files(name, role, bytes, sha256, chunk_bytes, chunks_json, gzip)`,
    `speech_voices(id, label, gender, file)` and `speech_config(key, value)` (keys: `language`, `engine`
    = `kokoro`, `model_inputs`, `sample_rate` = 24000, `ort_version`, `g2p_abi`, `max_tokens` = 510).

  It also lists the runtime files (role `ort-wasm`, `g2p-wasm`), so their hashes are part of its content hash. The
  files themselves are served by `GET /api/speech/files/{sha256}/{chunk}` (4 MiB chunks, `Cache-Control: private,
  max-age=31536000, immutable`, `ETag` = the chunk's SHA-256). For the files marked `gzip` (the dictionary and the
  wasm files) the server stores a precompressed chunk and sends `Content-Encoding: gzip` when the client accepts it.
  The client checks the decoded chunk against its SHA-256 with WebCrypto, one chunk at a time: low memory, resumable,
  the same scheme as #455's offline chunks. A client keeps a file whose SHA-256 did not change, so a new revision (an
  onnxruntime update, say) downloads only the changed files.
- **Not backed up.** `<data>/speech` is left out of server backups. All of it can be fetched again. A restored server
  whose files are missing marks the pack "Files missing: reinstall" and **never fetches on its own**: an outbound fetch
  happens only when an administrator asks for it.
- **Turning fetching off.** `QINQIN_PACK_FETCH=off` (read in `internal/config`) hides **Available to install**. The
  CLI's `qinqin packs fetch` and `qinqin seed --packs <dir>` still work for servers without internet.

### D2. Per-device opt-in

- **Where.** Settings → Audio gets a section "Natural voice on this device", component
  `lib/settings/NaturalVoiceSettings.svelte`.
- **One row per language** that has an installed speech pack and is a language of the person's workspaces. Each row
  shows:
  - "Natural voice for comparisons (Japanese) · downloads 148 MB". The size is computed from the package's file list,
    counting only the files not yet cached.
  - **Download**, then a progress bar (MB of MB) with **Cancel**, then "Ready · 148 MB on this device" with **Remove**.
  - A voice choice: Female (`jf_alpha` / `zf_001`, the default) or Male (`jm_kumo` / `zm_010`), with a sample button
    that speaks the language's sample word once it is downloaded.
  - A licence line linking to the Sources page.
- **Storage.** Cache Storage `qinqin-speech-v1`, one entry per chunk, keyed `/speech/<sha256>/<chunk>`, plus a record
  of the installed packages under the client rule. `navigator.storage.persist()` is asked once, on the first
  download, as #455 does.
- **Offline.** Once downloaded it works offline: the worker reads only from the cache.
- **Sign-out** keeps the speech files for the same server instance: they hold nothing personal, as with #455's ruling
  for server-wide dictionaries. "Clear offline data", or a different `instanceId`, deletes them.
- **Data saver.** On a metered or save-data connection (`lib/offline/catalogue.ts`'s existing test) the Download
  button first asks "This downloads 148 MB on a metered connection. Download anyway?". Updates of an installed voice
  (a new revision) never run on their own on such a connection: the row then shows "Update available (12 MB)".
- **When the row is not shown.**
  - In the Android app the section is not shown: the phone's own voice already gives audio (#519), and a WebView with
    700 MB of RSS is not acceptable.
  - In a browser that reports `navigator.deviceMemory < 4` the row is disabled with "Needs a device with more memory".
  - Where the browser does not say (Safari, Firefox) a note says "Uses about 1 GB of memory while it speaks".
  - Without wasm SIMD or module workers: "This browser can't run it".
- **i18n.** en, de and ja drafted in `messages/*.json` with notes in `notes.json`, and the German and Japanese drafts
  listed in `docs/i18n/de/REVIEW.md` and `docs/i18n/ja/REVIEW.md`.

### D3. The integration point

- **Order of sources.** `modelSources` becomes: clip, else AI voice, else Android device audio, else **engine**, else
  none. A clip is still the model alone. The engine counts when its setting is on for the device, the language's
  package is downloaded and valid, the text is not empty, and the language is `ja` or `zh`.
- **Label.** en "Model · natural voice", de "Vorlage · Sprachmodell", ja "お手本・音声モデル" (key
  `study.speaking.slide.modelEngine`).
- **What you see is what you hear.** When the engine gives the model's wave, **Play the model plays the same WAV**
  (the session keeps one LRU, keyed by language, voice, text and reading) instead of the device voice. On a phone the
  Android order is kept: there, device audio comes before the engine, and the engine is not offered in the app at all.
- **Readings.** The engine takes the **reading the card already has** (the entry's pinyin or kana): the dictionary
  reading is right for 今日/きょう and for polyphones such as 银行/yínháng. It falls back to its own G2P only for text
  without a reading:
  - Japanese: jpreprocess.
  - Chinese: the device's offline `lexicon.zh` (#455, longest match) when it is downloaded; otherwise the engine gives
    nothing for that text and the next source applies.

  `CardAudio` therefore gains an optional `reading` field.
- **Size limit.** At most 400 tokens (Kokoro's limit is 510). Longer text gets no engine audio (`too-long`).

### D4. Memory and Android

- **Measured in the spike:** 650–850 MB RSS in Node, real-time factor about 1–1.4 on a desktop.
- **Not in the Android app:** the setting is not shown (D2), and the native synth stays the model source (#519).
- **In mobile browsers:** gated by `navigator.deviceMemory >= 4` where the browser reports it.
- **Freeing memory.** The worker is created on the first synthesis and terminated after 90 s without use, and at once
  when the page goes to the background (`visibilitychange`). Only one model is loaded at a time: switching language
  terminates the worker.
- **Load time.** The first synthesis after loading shows "Preparing the natural voice…" in the model row.

### D5. Licensing and documentation (all in phase F, except the licence texts that phase C needs)

| Component | Licence | Where it is credited |
| --- | --- | --- |
| Kokoro-82M v1.0 weights, voices, tokenizer (hexgrad; ONNX by onnx-community) | Apache-2.0 | pack `LICENSE` (Apache-2.0 text), `NOTICE.md`, Sources page, `docs/sources.md` |
| Kokoro-82M v1.1-zh weights, voices, tokenizer | Apache-2.0 | same; plus the model card's credit for LongMaoData (Chinese data) |
| Kokoro v1.0 training audio under CC BY: Koniwa (`tnc`, CC BY 3.0), SIWIS (CC BY 4.0) | CC BY (the model card's own credit) | `NOTICE.md` of `kokoro-ja`, Sources page |
| Synthetic training audio from closed TTS models (model card) | no licence of ours; provenance caveat | `docs/sources.md` states it and the owner's 2026-12-09 decision |
| jpreprocess 0.17.0 and its crates | BSD-3-Clause | G2P runtime: `wasm/g2p-ja/THIRD-PARTY.md`, generated from `cargo metadata`; image `/usr/share/licenses/qinqin-g2p/` |
| naist-jdic (jpreprocess build), NAIST | BSD-3-Clause style (the crate's `NOTICE.txt`) | pack `LICENSES/kokoro-ja/NAIST-JDIC-NOTICE.txt` (committed verbatim, embedded) |
| misaki (hexgrad): the ja cutlet path and the zh frontend's ZH_MAP | Apache-2.0 (cutlet originally MIT, Paul O'Leary McCann; zh_frontend adapted from PaddleSpeech, Apache-2.0) | file headers of `lib/speech/ja.ts` and `zh.ts`; `apps/web/static/MISAKI-APACHE-2.0.TXT`; Sources page "Speech front ends" |
| onnxruntime-web 1.31.x and its dependencies | MIT (flatbuffers and long Apache-2.0, protobufjs BSD-3-Clause, guid-typescript ISC, platform MIT) | `check-licences.mjs npm`; bundle notices; `/opt/qinqin/speech-runtime/ort/LICENSE` |
| Rust crate tree of `wasm/g2p-ja` | MIT / Apache-2.0 / Unicode-3.0 / Unlicense / BSL-1.0 / BSD-3-Clause | new `check-licences.mjs cargo` mode; `Unicode-3.0` and `BSL-1.0` added to `ALLOWED` only if a crate needs them alone (not as an `OR`) |

- **Left out on purpose:**
  - misaki's `ja_words.txt` (only affects word spacing; its provenance is not stated).
  - pypinyin's and phrase-pinyin-data's phrase tables (MIT on the repository, but scraped from zdic.net and taken
    from CC-CEDICT, so the provenance is unclear).
  - sherpa's `lexicon-zh.txt` (provenance unknown).
- **Documentation to update:**
  - `LICENSING.md`: a section "Speech packs (Kokoro): Apache-2.0" and the Dependencies line for Rust crates.
  - `docs/sources.md`: replace the **Kokoro-82M "REJECT for v1"** row in "Audio" with the new ruling, and add a
    section "Speech packs".
  - The Sources page, `docs/releases/NEXT.md`, the wiki and `docs/ROADMAP.md`.

### D6. Tests (summary; each task names its own)

- **Go:** the recipe table (every file pinned, HTTPS, sizes and hashes in the right form, licence texts present); the
  downloader against `httptest` (size and hash mismatch, a redirect to a private address refused, a tarball with
  `..`, a symlink or an extra member refused, cancel, a full disk); the speech manifest; import into the
  content-addressed store; the package build (schema, deterministic content hash, runtime files listed); the chunk
  route (401, read token allowed, 404 for an unknown or unreferenced hash, gzip negotiation, ETag); admin routes and
  their authz; the CSP of the worker script; reconcile with missing files.
- **Web:**
  - G2P: Japanese readings of the spike's five sentences and edge cases; zh sandhi and token mapping; token ids and
    style choice.
  - The NaN guard (all-NaN, then retry with a trailing `.`, then give up; near-silence).
  - The worker protocol with a mocked ORT; the store with fake caches (resume, a bad chunk, remove, the instance
    reset); the settings view model; the source order; the label.
  - The licence-text equality tests in `tests/repo/thirdPartyLicenses.test.ts`.
- **Rust:** `cargo test` with the dictionary loaded from bytes, giving the same NJD output as the bundled build for the
  fixture sentences.
- **End to end:** only a **fake engine** (a tiny worker that returns a fixed 0.5 s sine): no model in CI.
- **Repository:** `check-sources`, `check-licences` (npm, go, cargo), `dockerfile.test.mjs`, `bundleSize.test.ts`
  (the build stays under 20 MB with onnxruntime-web's JS in it).

### D7. Contracts

- A new folder `docs/contracts/speech/`.
- Changes to `docs/contracts/packages/` (type `speech`, catalogue `idPattern`, `schemas.json`, `manifest.json`,
  `pack-types.json`).
- `docs/contracts/audio/ai-voice.json` `order` gains the `engine` step.
- `auth/errors.json` gets `speech_file_not_found` 404 and `pack_fetch_failed` 502.
- One CHANGELOG entry and one ContractVersion bump in A1. Later tasks that change a fixture add to the same entry
  before the branch merges, never a second bump on the branch.

---

## Pinned upstream inputs

Values checked on 2026-12-09 against the Hugging Face API (LFS SHA-256s) and the spike's local copies (the SHA-256s of
the local `model_q8f16.onnx`, `jf_alpha.bin` and `jm_kumo.bin` match the LFS values). Rows marked "first fetch" get
their SHA-256 written into `recipes.json` on the first approved download (task C5), as Kanji alive did.

| Pack | File | URL (prefix `https://huggingface.co/`) | Bytes | SHA-256 |
| --- | --- | --- | --- | --- |
| kokoro-ja | model | `onnx-community/Kokoro-82M-v1.0-ONNX/resolve/1939ad2a8e416c0acfeecc08a694d14ef25f2231/onnx/model_q8f16.onnx` | 86,033,585 | `04c658aec1b6008857c2ad10f8c589d4180d0ec427e7e6118ceb487e215c3cd0` |
| kokoro-ja | model (S1 alternative) | `…/onnx/model_quantized.onnx` | 92,361,116 | `fbae9257e1e05ffc727e951ef9b9c98418e6d79f1c9b6b13bd59f5c9028a1478` |
| kokoro-ja | voice jf_alpha | `…/voices/jf_alpha.bin` | 522,240 | `56b479360aad9f367aeb8cef908f9201cf48b4555e488c5f4590c9dfcd978bb6` |
| kokoro-ja | voice jm_kumo | `…/voices/jm_kumo.bin` | 522,240 | `09e959d239724c734d65661f06f14cdabcddfd476bfaaad905a937099ae9e64f` |
| kokoro-ja | tokenizer | `…/tokenizer.json` | 3,497 | `77a02c8e164413299b4b4c403b14f8e0e1c1b727db4d46a09d6327b861060a34` (spike copy; confirm at the pinned commit on first fetch) |
| kokoro-ja | G2P dictionary | `https://github.com/jpreprocess/jpreprocess/releases/download/v0.17.0/naist-jdic-jpreprocess.tar.gz` | about 15.7 MB | first fetch; plus the nine member files' sizes and SHA-256s |
| kokoro-zh | model | `onnx-community/Kokoro-82M-v1.1-zh-ONNX/resolve/6cc0f0d2ebe369a68b0df87c2b65c1af8c0ac3e3/onnx/model_quantized.onnx` | 127,356,597 | `a39469be791eeaa3089c1ed5e58b8731d1f2462ea0e7dae2bc44388e58f973d8` |
| kokoro-zh | model (S1 fallback) | `…/onnx/model_fp16.onnx` | 163,630,554 | `d59cb626c885c91acb7ecf7250f26f9915ad0af99b770572000d90b598c3dfbc` |
| kokoro-zh | voice zf_001 | `…/voices/zf_001.bin` | 522,240 | `0a89ec12bb93fb9c74077924daf02568baad64e1f869389f5aaee01a386035f8` |
| kokoro-zh | voice zm_010 | `…/voices/zm_010.bin` | 522,240 | `73b088f7e0dc47adca4d6a642ee68843df90ff56ec2800c29d96609989d6de0a` |
| kokoro-zh | tokenizer | `…/tokenizer.json` | 4,944 | first fetch (git blob `247f772cbeee4f318601334cccf0c15b92914bfc`) |

**Licence texts committed under `server/internal/fetchpack/licences/`** (verbatim copies, compared byte for byte with
their sources by a test that runs on the maintainer's machine and writes nothing):

- Apache-2.0 from the Apache Software Foundation;
- jpreprocess `LICENSE` at tag v0.17.0;
- `crates/jpreprocess-naist-jdic/NOTICE.txt` at v0.17.0 (also in the cargo registry's
  `jpreprocess-naist-jdic-0.17.0/NOTICE.txt`);
- the Kokoro credits written as `ATTRIBUTION.md`: model cards quoted, with Koniwa CC BY 3.0, SIWIS CC BY 4.0 and
  LongMaoData.

**Approximate sizes a learner downloads** (the UI computes the real figure):

- Japanese: model 86 MB, voices 1 MB, dictionary 44.5 MB (about 16 MB over gzip), onnxruntime wasm 14.8 MB (about 4 MB
  over gzip), G2P wasm 1.4 MB. About **148 MB** on the device, about **108 MB** transferred.
- Chinese: model 127 MB, voices 1 MB, onnxruntime wasm 14.8 MB. About **143 MB** on the device, about **132 MB**
  transferred.

## Downloads that need approval (owner, one by one)

| Id | What | Source | Size | Needed by |
| --- | --- | --- | --- | --- |
| DL1 | `model_quantized.onnx` of Kokoro v1.0 (ja alternative) | onnx-community/Kokoro-82M-v1.0-ONNX @1939ad2a | 92.4 MB | S1 (NaN comparison). `model_q8f16.onnx` and both ja voices are already in the spike's downloads |
| DL2 | `model_quantized.onnx`, `tokenizer.json`, `voices/zf_001.bin`, `voices/zm_010.bin` of v1.1-zh | onnx-community/Kokoro-82M-v1.1-zh-ONNX @6cc0f0d2 | 127.4 MB + 1 MB + 5 KB | S1 |
| DL3 | `model_fp16.onnx` of v1.1-zh, **only if** DL2's model fails S1 | same | 163.6 MB | S1 (conditional) |
| DL4 | `naist-jdic-jpreprocess.tar.gz` | GitHub jpreprocess release v0.17.0 | 15.7 MB | S2, C5 (recording its SHA-256), the CI cache of B2 |
| DL5 | `tokenizer.json` of v1.0 at the pinned commit (the hash check) | onnx-community/Kokoro-82M-v1.0-ONNX @1939ad2a | 3.5 KB | C5 |
| DL6 | crates.io sources for `wasm/g2p-ja` (`cargo fetch --locked`; mostly in the local cargo registry already) | crates.io | about 30 MB | B1 |
| DL7 | `onnxruntime-web` npm package (the version in the spike: 1.31.1) | registry.npmjs.org | about 80 MB unpacked | D5 (`npm install`) |
| DL8 | A Rust Docker base image (`rust:<ver>-alpine`, pinned by digest) | Docker Hub | about 300 MB | B3 (local `docker build`; CI pulls it itself) |
| DL9 | A full image build fetching the real packs on a scratch server (the real-app check) | DL1/DL2/DL4 sources again, from the server | about 230 MB | F4 |

CI downloads only DL4 (cached by its SHA-256, the Rust job), DL6 (cargo cache), DL7 (npm cache) and DL8 (the Docker
build). No model file is ever downloaded in CI.

---

## Gates

- **Go** (under the lock, proxies unset, the packages touched):
  `cd <wt>/server && flock /tmp/qinqin-go.lock env -u HTTPS_PROXY -u HTTP_PROXY -u https_proxy -u http_proxy -u NO_PROXY -u no_proxy GOTOOLCHAIN=auto GOFLAGS=-buildvcs=false sh -c 'gofmt -l . ; go vet <pkgs> && go test -count=1 -p 2 -timeout 30m <pkgs>'`.
  `gofmt -l` prints nothing. Run `-race` on `./internal/fetchpack` and `./internal/speech`. Run one full `./...`
  before the last commit of phase C.
- **Web:** `npm --prefix <wt>/apps/web ci` once. Per web task, `run check`, `test` and `run build`; read the exit
  codes, never `| tail`. For targeted runs: `cd apps/web && npx vitest run <paths>`. Run the full vitest with Node 26
  (`PATH=/home/user/qq-tools/node-v26.13.1-linux-x64/bin:$PATH`) before the last commit of a phase.
- **Rust [RUST]:** `cd <wt>/wasm/g2p-ja && cargo fmt --check && cargo clippy --locked -- -D warnings && cargo test --locked && cargo build --locked --release --target wasm32-unknown-unknown`.
- **Routes:** after every route change run `UPDATE_ROUTES_FIXTURE=1` for the route-walk and PWA fixture tests, make
  a deliberate classify decision, run `node scripts/gen-api-docs.mjs`, and check that `--check` exits 0. Routes are
  rows in an `area_*.go` file with declared access (#417). Handlers read the caller with `userOf(r)`. The maintenance
  class goes in `maintenance_routes.go`, plus the authz matrix and `access_order_test.go`.
- **Repository:** `node scripts/check-sources.mjs`, `node --test scripts/*.test.mjs`, and
  `node scripts/check-licences.mjs npm apps/web/package-lock.json` (and `cargo` after B2) all exit 0.
- **No local browser automation.** Playwright runs only in CI (`android-emulator`/`build` workflows), with the fake
  engine.
- **Commits:** one per task, explicit `git add <paths>`, a conventional message (`feat(speech): …`) with no
  attribution lines. Never push, merge (except the planned `develop` merge before phase E, done locally), tag, write to
  GitHub, or use `git stash`. `git status` is clean after each task.

## Global constraints

- **No model, voice, tokenizer, dictionary or built wasm file is ever committed.** `.gitignore` gains `/plugins/data-speech/`
  and `/wasm/g2p-ja/target/`, and `.dockerignore` gains `plugins/data-speech`. A history scan in F4 must print nothing:
  `git log --all --name-only --format= | grep -Ei '\.(onnx|wasm)$|voices/.*\.bin$|naist-jdic'`.
- **Test fixtures are text only.** NJD lines and phoneme strings are committed under
  `docs/contracts/speech/`: a few lines derived from naist-jdic output (BSD-3-Clause, credited in the fixture's
  README). Tokenizer subsets are hand-written. Tests make fake voices (`Float32Array` with a known pattern) and fake
  ORT sessions.
- **The browser talks only to its own server.** `connect-src 'self'` stays. Every speech byte comes from
  `/api/packages/…` and `/api/speech/files/…`. The worker loads nothing by URL except its own chunk.
- **Pack id pattern:** `speech` is added to the catalogue `idPattern` and the `pack-types.json` order (appended last,
  record 0008). Manifest: `type: speech`, `format: kokoro-onnx-1`, `language` (one of `ja`, `zh`), `files` (name →
  role). The roles are `model`, `voice`, `tokenizer`, `g2p-dict`, `licence`.
- **Speech files are server-wide data:** no user id anywhere, no per-user rows. Downloads are signed-in only (read
  tokens allowed, as packages).
- **The engine never sends text anywhere.** Synthesis is on the device: the privacy line in Say it stays true, and its
  wording is checked in E1.

## Review focus (strongest model; must-fix findings block)

1. **Licensing:**
   - every fetched file is pinned by commit or tag, size and SHA-256;
   - every pack carries LICENSE, NOTICE and ATTRIBUTION;
   - nothing GPL is fetched or extracted (the sherpa tarball is never touched);
   - `check-sources` and `check-licences` (npm, go, cargo) pass;
   - the Sources page and `docs/sources.md` agree.
2. **Fetching safety:**
   - netguard on every hop, HTTPS only;
   - the pinned size caps the reader before hashing;
   - tar extraction accepts only the pinned member names, refuses links and `..`, and caps each member;
   - a stage is never visible half-written (`.tmp` plus rename);
   - cancel and errors clean up;
   - only one fetch at a time per server;
   - nothing is fetched without an administrator's action.
3. **Files and routes:**
   - `{sha256}` and `{chunk}` are validated (`^[0-9a-f]{64}$`, `0 ≤ chunk < chunks`), and the path is built only from
     them;
   - only hashes referenced by a live speech pack are served;
   - gzip only when `Accept-Encoding` allows it, with `Vary`;
   - immutable caching is right, because content addressing makes it safe.
4. **Browser memory and lifetime:**
   - one model at a time;
   - the worker ends when idle or hidden;
   - chunks are checked one at a time (no whole-file hash in memory);
   - the ORT version is checked against the package's `ort_version`, and a mismatch disables the engine with
     "Reload to update" instead of crashing.
5. **CSP:** `'wasm-unsafe-eval'` only where open question 2 says; Trusted Types unchanged; no `blob:` worker; tests on
   both the page and the worker policy.
6. **UX truthfulness:**
   - the label names the natural voice;
   - Play the model plays the wave's audio;
   - the size shown is what is downloaded;
   - a NaN or silent output never shows a flat "model" wave (it falls through to the next source);
   - nothing downloads on its own on a metered connection.

---

## Phase S — spikes that settle the last facts (run first; no product code)

### Task S0: Keep the spike's sources

**Files:** ledger only (gitignored): `<wt>/.superpowers/sdd/2026-12-09-kokoro-speech/spike/`.

- [ ] Copy `spike/jpp-wasm/{Cargo.toml,Cargo.lock,src/}`, `spike/node/*.mjs` and `samples/index.txt` from the
  scratchpad path above into the ledger folder. Record which files phase B and D start from.
- [ ] Acceptance: the copies exist. Nothing is committed.

### Task S1: Model choice and the NaN rate [DOWNLOAD DL1, DL2, (DL3)]

**Files:** ledger only (scripts in the ledger, outputs in the scratchpad).

- [ ] Write `probe.mjs`, extending `nan_probe.mjs`: it runs a list of phoneme strings through a model with
  onnxruntime-web 1.31.1, wasm, `numThreads = 1`, and counts the outputs that are all non-finite, partly non-finite or
  near silent (RMS < 1e-4).
  - The ja list: the spike's five sentences, plus the phonemes of 200 words and 50 sentences of the Starter ja lists
    (`server/internal/starter/sets`), made with the spike's G2P.
  - The zh list: 200 Starter zh words and 50 sentences, turned into tokens by hand-checked mapping from the spike's
    `zh_run.log`, plus `misaki` rules applied by hand to 10 sandhi cases.
- [ ] Ja: compare `model_q8f16.onnx` and `model_quantized.onnx` with both voices. Record per model the number of NaN
  outputs, and whether retrying with a trailing `.` (and a second retry with `…`) recovers each one. Record the
  real-time factor and the peak RSS.
- [ ] Zh: load the official `model_quantized.onnx`. Record the input names, and check them against the
  `tokenizer.json` vocab (must equal sherpa's `tokens.txt` mapping for the spike's tokens). Generate the spike's five
  sentences with `zf_001` and `zm_010`, and compare by ear with `samples/zh_*` (sherpa int8). Count NaN/silence over
  the list.
- [ ] Decision rule:
  1. Take the smallest model that has zero unrecoverable failures (NaN after both retries) on the list, and whose
     recoverable-failure rate is at most 2 %.
  2. If none qualifies, take the smallest model with no NaN at all.
  3. For zh, if `model_quantized` fails the rule, request DL3 and test `model_fp16`.
- [ ] Acceptance: the ledger records the chosen file per language with its numbers, and the "Pinned upstream inputs"
  table is corrected in the plan (amend this plan file in the S1 commit:
  `docs(plan): kokoro speech — S1 model choice`).

### Task S2: The dictionary from bytes [RUST] [DOWNLOAD DL4]

**Files:** ledger only.

- [ ] In a copy of `spike/jpp-wasm`:
  - drop the `naist-jdic` feature;
  - add `lindera-dictionary = "=7.0.0"`;
  - build `lindera_dictionary::dictionary::Dictionary` from nine byte slices, as
    `jpreprocess-naist-jdic-0.17.0/src/lindera.rs` does;
  - pass it to `JPreprocess::with_dictionaries(dict, None)`.
- [ ] Native test: for the spike's five sentences plus 今日は, 行った, 一日中, 東京タワー, 二〇二六年, ＡＢＣ and
  ｶﾀｶﾅ, the `run_frontend` output equals the bundled-feature build's output.
- [ ] Unpack DL4. List its members and sizes, and check that the nine files equal the bundled build's
  `OUT_DIR/naist-jdic/*` byte for byte. Record every SHA-256.
- [ ] Measure the wasm size without the dictionary, and the peak memory when loading it from bytes in Node.
- [ ] Acceptance: the outputs are equal, and the ledger has the nine names, sizes and SHA-256s, the tarball's SHA-256
  and the wasm size.

---

## Phase A — contracts

### Task A1: Speech contracts and package type fixtures

**Files:**

- Create `docs/contracts/speech/`:
  - `README.md`;
  - `order.json`;
  - `worker.json`;
  - `g2p-abi.json`;
  - `ja-g2p.json`;
  - `zh-g2p.json`;
  - `kokoro.json`;
  - `files.json`;
  - `fetch.json`.
- Modify `docs/contracts/packages/`: `README.md`, `catalogue.json`, `manifest.json`, `schemas.json`,
  `pack-types.json`.
- Modify `docs/contracts/audio/ai-voice.json` (`order`), `docs/contracts/auth/errors.json`,
  `docs/contracts/CHANGELOG.md` and `server/internal/api/version.go` (ContractVersion +1).

- [ ] `order.json`: cases `{clip, ai, deviceAudio, engine} → sources` covering:
  - a clip alone;
  - AI then engine;
  - Android device then engine (engine never offered in the app, but the order rule is total);
  - engine alone;
  - none;
  - the engine for `es` → not offered.

  Plus `play` cases: what Play the model plays for each wave source (`engine` → the same blob).
- [ ] `worker.json`: messages and replies.
  - Messages: `init {lang, voice, files:{name→sha256}}`, `speak {id, text, reading?, speed}`, `dispose`.
  - Replies: `ready {ortVersion}`, `audio {id, sampleRate: 24000, samples}`,
    `failed {id, reason: nan|silent|too-long|no-reading|unsupported|version|error}`, `progress {phase}`.
  - Valid and invalid examples.
- [ ] `g2p-abi.json`: ABI version 1. The exports, with their C types:
  - `qq_g2p_abi() -> u32`;
  - `qq_alloc(len) -> ptr`, `qq_free(ptr, len)`;
  - `qq_dict_load(ptrs[9], lens[9]) -> i32` (0 = ok);
  - `qq_njd(text_ptr, text_len) -> ptr` to a length-prefixed UTF-8 buffer of `\n`-joined NJD lines;
  - `qq_last_error() -> ptr`.

  Also: the nine dictionary file names in the order they are passed, and the error codes.
- [ ] `ja-g2p.json`: the cases `{text, reading?, njd: [...], phonemes}`:
  - from the spike: 学校 → `ɡaʔkoː`; 先生 → `seɴseː`; ありがとうございます → `aɾʲiɡatoː ɡoʣaimasɨ`;
    今日はいい天気ですね。 → `kʲoː βa ii teŋkʲi desɨ ne.`; 日本語を勉強しています。 → `ɲihoŋɡo o beŋkʲoː ɕite imasɨ.`;
  - edge cases, written by deriving NJD with the S2 build: ん before m/p/b, k/g, n, and at the end (`ɴ`); っ before
    a consonant; ー; 「」 and （） quotes; ASCII inside; katakana loan words (ファイル, ヴァイオリン); devoiced ’ marks
    dropped; numbers (二〇二六年);
  - reading-path cases: 今日 with reading `きょう` → `kʲoː`; with reading `こんにち` → `koɲɲiʨi`? (derive it; record what
    the jpreprocess-on-reading path gives).
- [ ] `zh-g2p.json`: cases `{hanzi, pinyin, tokens}`:
  - the spike's sentences, taken from `zh_run.log`: 学校 `ㄒ月2ㄒ要4`, 老师 `ㄌㄠ3ㄕ十1`, 谢谢 `ㄒㄝ4ㄒㄝ5` (neutral
    tone from the reading, not sherpa's `4`), 今天天气很好。, 我在学习中文。;
  - third-tone sandhi: 你好 → `2 3`; 很好 → `2 3`; 展览馆 → `2 2 3`;
  - 一: 一个 → `yi2`, 一天 → `yi4`, 第一 → `yi1`;
  - 不: 不是 → `bu2`, 不好 → `bu4`;
  - neutral tone from the reading (`ma5`), erhua (`huàr`), ü (`lǜ`, `nǚ`), apostrophes (`Xī'ān`), a syllable with a
    zero initial;
  - punctuation mapping (，。？！、).

  Tokens are taken from misaki's `ZH_MAP` at its pinned commit (A1 pins it: the commit sha of
  `hexgrad/misaki` `misaki/zh_frontend.py` read that day). Tone digits are appended per final.
- [ ] `kokoro.json`:
  - tokenisation (`[0, …ids, 0]`; a character not in the vocab is dropped and reported);
  - style row = voice[`min(n, 509)` × 256 … +256] where n = the number of ids without the two pads;
  - the 400-token cap;
  - NaN guard cases: all-NaN, then retry with phonemes + `.`; a second all-NaN, then `failed nan`; RMS < 1e-4, then
    retry once, then `failed silent`; partly non-finite (≤ 1 % of samples), then those samples zeroed and `audio`;
  - WAV encoding (16-bit PCM, 24 kHz, mono; header bytes for a 4-sample input).
- [ ] `files.json`:
  - the `speech_files` row shape;
  - chunking: 4 MiB; the last chunk may be shorter; `chunks_json` = ordered SHA-256s; the file's SHA-256 =
    SHA-256 over the whole file;
  - the route `GET /api/speech/files/{sha256}/{chunk}` with its status cases (200, 304 with `If-None-Match`, 401,
    404 `speech_file_not_found`, gzip on and off);
  - the client rule for keeping files across revisions (keep a file whose sha256 is unchanged).
- [ ] `fetch.json`: the recipe shape and the admin route cases:
  - `GET /api/admin/packs/available` → rows `{id, type, language, name, bytes, licence, attribution, installed, state}`;
  - `POST /api/admin/packs/available/{id}` `{license}` → 202, 409 when the licence differs, 409 `fetch_busy`,
    403 when fetching is off;
  - `GET …/{id}` → progress `{state: idle|fetching|verifying|installing|done|failed, done, total, error?}`;
  - `DELETE …/{id}` → cancel.
- [ ] `packages/`:
  - type `speech`: `requires: []`, `optional: true`, `languages: [<lang>]`;
  - `idPattern` gains `speech`;
  - `schemas.json` gets the format 1 statements of `speech_files`, `speech_voices` and `speech_config`, with row
    orders;
  - `manifest.json`: a valid speech manifest, and invalid ones (unknown role, a missing model, two models,
    language `es`);
  - `pack-types.json`: `speech` appended last (`one`, `uploadable: false`, `package: "speech"`,
    `requiresLexicon: false`, `optionalPackage: true`).
- [ ] `ai-voice.json` `order`: `engine` inserted after the device-audio step, with its condition text.
- [ ] CHANGELOG entry "## Natural voice: speech packs (contract N)". Bump `ContractVersion`.
  `handlers_version_test.go` must pass.
- [ ] Tests: the existing contract decoders still pass (the Go packages contract test, and the web's
  `packTypes.contract.test.ts`, which now fail until C1/D6 know `speech`: mark the new type in those tests' known
  lists in this commit, so CI stays green).
- [ ] Commit `docs(contracts): speech packs, natural voice order and engine fixtures`.
- [ ] Acceptance: the fixtures parse, the CHANGELOG matches the version, `node scripts/gen-api-docs.mjs --check`
  exits 0 (no route yet).

---

## Phase B — the Japanese G2P runtime

### Task B1: `wasm/g2p-ja` crate [RUST] [DOWNLOAD DL6]

**Files:** create:

- `wasm/g2p-ja/Cargo.toml`, `Cargo.lock`, `rust-toolchain.toml` (an exact stable version);
- `src/lib.rs`, `src/abi.rs`, `tests/fixtures.rs`;
- `README.md`, `THIRD-PARTY.md` (generated, see B2);
- `LICENSE` (MIT, the project's);
- `.gitignore` (`target/`).

Also modify `docs/wiki/Project-layout.md`.

- [ ] Start from S2's crate. The crate type is `cdylib`. Dependencies: `jpreprocess = { version = "=0.17.0",
  default-features = false }` and `lindera-dictionary = "=7.0.0"`, with no `naist-jdic` feature and no wasm-bindgen.
- [ ] Implement ABI 1 exactly as in `docs/contracts/speech/g2p-abi.json`. No panic crosses the ABI (`panic = "abort"`
  in release; `catch_unwind` is not available, so validate every input and return error codes). The output buffer is
  length-prefixed (u32 LE) and freed by the caller with `qq_free`.
- [ ] Tests (native target): the fixtures in `ja-g2p.json`, `njd` field. The test reads the dictionary from the
  directory in `QQ_NAIST_JDIC_DIR`; when it is unset the test is skipped, with a message saying so. Also: invalid
  UTF-8 gives an error code; empty text gives an empty output; a 10,000-character input works.
- [ ] Build `--release --target wasm32-unknown-unknown` with `RUSTFLAGS="--remap-path-prefix=$PWD=/src"`. Check that
  the size is ≤ 2 MB, and record it.
- [ ] Commit `feat(speech): Japanese G2P wasm crate (jpreprocess, dictionary from bytes)`.
- [ ] Acceptance: the gates pass, the size is recorded, and no `target/` is tracked.

### Task B2: CI workflow, reproducibility, cargo licence check [RUST]

**Files:**

- Create `.github/workflows/speech-runtime.yml`.
- Modify `scripts/check-licences.mjs` (+ `.test.mjs`: a new `cargo <metadata.json>` mode, reading `license` SPDX
  expressions of every package in `cargo metadata --format-version 1 --locked` output, except the root),
  `scripts/workflows.test.mjs` (if it enumerates workflows), `LICENSING.md` ("Dependencies": Rust crates of the G2P
  runtime).
- Add a script to generate `wasm/g2p-ja/THIRD-PARTY.md`: `scripts/g2p-third-party.mjs`, which reads the metadata and
  the registry `LICENSE*` files.

- [ ] The workflow runs on PRs touching `wasm/**`, the workflow file, the Dockerfile or `scripts/check-licences.mjs`,
  and weekly. Steps:
  1. Install the toolchain from `rust-toolchain.toml`.
  2. `cargo fetch --locked`.
  3. Fetch DL4 with `curl` into `$RUNNER_TEMP` and check its SHA-256 against the value in
     `server/internal/fetchpack/recipes.json`, read with `jq` (one source of truth).
  4. `cargo test --locked` with `QQ_NAIST_JDIC_DIR`.
  5. Build the wasm twice in two clean `CARGO_TARGET_DIR`s and compare the SHA-256s (they must be equal).
  6. `cargo metadata | node scripts/check-licences.mjs cargo -`.
  7. `node scripts/g2p-third-party.mjs --check` (the committed `THIRD-PARTY.md` is current).

  Cache: the cargo registry, and DL4 by its hash.
- [ ] `check-licences.mjs` tests:
  - `MIT OR Apache-2.0` → ok; `Unicode-3.0` alone → fails until added to `ALLOWED`;
  - a missing licence → fails;
  - add `Unicode-3.0` / `BSL-1.0` to `ALLOWED` **only** if the real tree needs one alone, with a line in
    `LICENSING.md`.
- [ ] Commit `ci(speech): build the G2P wasm reproducibly and check crate licences`.
- [ ] Acceptance: `node --test scripts/check-licences.test.mjs` passes, and the workflow YAML passes the workflows
  test. The first real run happens on the PR.

### Task B3: Docker stages and the speech runtime directory [DOWNLOAD DL8]

**Files:** modify:

- `Dockerfile`: a new stage `g2p` `FROM rust:<ver>-alpine@sha256:<digest>`, then `COPY wasm/g2p-ja`, then
  `cargo build --locked --release --target wasm32-unknown-unknown`, then copy the output to `/out/g2p-ja.wasm` plus
  `THIRD-PARTY.md`, the crate `LICENSE` and the jpreprocess licence. The `web` stage copies the ORT wasm and its
  LICENSE to `/out-speech/ort/`. The final stage copies both into `/opt/qinqin/speech-runtime/` when
  `WITH_SPEECH=1` (default per open question 3); `WITH_SPEECH=0` leaves an empty directory.
- `scripts/dockerfile.test.mjs`, `.dockerignore`, `Makefile` (target `speech-runtime`: builds the wasm with the local
  toolchain and copies the ORT wasm from `apps/web/node_modules` into `plugins/data-speech/runtime/`), `.gitignore`.

- [ ] Tests in `dockerfile.test.mjs`:
  - the `g2p` base image is pinned by digest;
  - `--locked` is present;
  - `WITH_SPEECH` exists and defaults per the decision;
  - the ORT file copied is `ort-wasm-simd-threaded.wasm` from the web stage;
  - the final stage never copies `plugins/data-speech`.
- [ ] Locally: `docker build --build-arg WITH_SPEECH=0 .` and `docker build .`. Then
  `docker run --rm --entrypoint ls <img> /opt/qinqin/speech-runtime/{ort,g2p}` lists the files. Record the image size
  difference.
- [ ] Commit `build(docker): speech runtime (onnxruntime wasm, Japanese G2P wasm)`.
- [ ] Acceptance: both images build, the size difference is ≤ 20 MB, and the tests pass. (This task waits for
  D5's `onnxruntime-web` dependency: build D5's package change first, or run B3 after D5.)

---

## Phase C — server

### Task C1: Pack type `speech`, manifest, migration

**Files:**

- Modify `server/internal/pack/types.go` (row `speech` appended), `formats.go` (`kokoro-onnx-1`), `manifest.go`
  (speech fields and validation), plus tests.
- Create `server/internal/pack/manifest_speech_test.go` and `server/internal/db/migrations/NNN_speech.sql` (with
  `migrate_NNN_test.go`).
- Modify `docs/architecture/0008-pack-types.md` ("Touched by" + the `speech` sentence).

- [ ] Migration:
  - `speech_packs` (`id` PK, `name`, `version`, `language`, `license`, `attribution`, `notice`, `created_at`,
    `updated_at`, `deleted_at`, `state` `ready|files-missing`, `license_files`), like `audio_packs`;
  - `speech_files` (`pack_id`, `name`, `role`, `sha256`, `bytes`, `chunk_bytes`, `chunks_json`, `gzip` INTEGER),
    PK (`pack_id`, `name`);
  - an index on `sha256`.
- [ ] Manifest validation, test-first from `packages/manifest.json`:
  - exactly one `model`, at least one `voice`, exactly one `tokenizer`;
  - `g2p-dict` only for `ja`, and then exactly the nine names;
  - `language` ∈ {ja, zh};
  - file names `^[a-z0-9_./-]+$` without `..`;
  - `uploadable: false` (an upload gives 422 `pack_type_unsupported` with "install it from Available to install").
- [ ] The pack-types contract test and the web `packTypes.contract.test.ts` know `speech`.
- [ ] Commit `feat(speech): speech pack type, manifest and tables`.

### Task C2: Import into the content-addressed speech store

**Files:** create `server/internal/speech/{import.go,store.go,uninstall.go,doc.go}` with tests. Modify
`server/internal/packs/packs.go` (+ `packs_speech_test.go`): `WithSpeechStore`, type order, Import/Uninstall
wiring, `List`/`Find`.

- [ ] `speech.Import(ctx, db, pack, storeDir, runtimeDir)`, in one transaction per pack:
  - copy each file into `<store>/<sha[:2]>/<sha>` (hash while copying, verify against the manifest's `sha256` when
    present);
  - compute the 4 MiB chunk hashes;
  - for the roles `g2p-dict` and the runtime files, write gzip chunks `<sha>.<i>.gz`;
  - record the rows.

  The garbage collection after the commit uses the audio store's reference-count rule (a blob that another pack still
  uses stays).
- [ ] Runtime files: the import also registers `ort-wasm` (and `g2p-wasm` for ja) from `runtimeDir` as files of the
  pack (roles `ort-wasm`, `g2p-wasm`). When a runtime file is missing, the import fails with
  `ErrSpeechRuntimeMissing` ("this server build has no speech runtime; rebuild with WITH_SPEECH=1 or run make
  speech-runtime"). At start, when the runtime's hashes changed (the image was upgraded), the reconcile re-imports
  the runtime rows of every installed speech pack (C7).
- [ ] Tests (temp DB and dirs, tiny fake files):
  - a 9 MiB file gives chunks 4+4+1 MiB with the right hashes;
  - the same file in two packs is one blob; uninstalling one keeps it;
  - a hash mismatch → error and nothing written;
  - gzip chunks decode to the raw chunk;
  - a missing runtime → `ErrSpeechRuntimeMissing`;
  - re-import with a changed voice deletes the old blob;
  - `-race`.
- [ ] Commit `feat(speech): import speech packs into a content-addressed store`.

### Task C3: The `speech` data package

**Files:** modify `server/internal/datapkg` (a writer for `speech`, the registry, the package type list) with tests;
the packages contract test.

- [ ] Writer: `data.sqlite` as in `schemas.json`. `speech_config` gets `ort_version`, read from
  `<runtime>/ort/VERSION` (written by B3 from the package-lock), and `g2p_abi` = 1. `speech_voices` gets the labels
  (Female/Male are client i18n keys; the table stores `gender`). `NOTICE.md` and `LICENSES/` as for every package.
  `optional: true`.
- [ ] Tests:
  - the content hash is deterministic;
  - a changed runtime file → a new revision; an unchanged rebuild → none;
  - the schema matches `schemas.json`;
  - the catalogue row is `optional: true`, `languages` `[ja]`;
  - the verification steps of `packages/README.md` pass on the built file.
- [ ] Commit `feat(speech): build speech data packages`.

### Task C4: Chunk route

**Files:** create `server/internal/api/area_speech.go`, `handlers_speech.go`, `handlers_speech_test.go`. Modify the
authz matrix, `maintenance_routes.go`, the route fixtures and `docs/wiki/API-Routes.md` (generated).

- [ ] `GET /api/speech/files/{sha256}/{chunk}`:
  - access `accUser`, read tokens allowed, maintenance class `allow` (read-only);
  - validate both segments; 404 `speech_file_not_found` unless the hash belongs to a live speech pack and
    `chunk < chunks`;
  - serve the stored chunk (`http.ServeContent` over a section reader) with `ETag: "<chunk sha256>"`,
    `Cache-Control: private, max-age=31536000, immutable`, `X-Content-Type-Options: nosniff`,
    `Content-Type: application/octet-stream`;
  - when the file is `gzip` and `Accept-Encoding` contains `gzip`, send the `.gz` with `Content-Encoding: gzip` and
    `Vary: Accept-Encoding`;
  - 304 on a matching `If-None-Match`.
- [ ] Tests:
  - 401 without a session; 200 with a read token;
  - uppercase hex, `..`, a chunk out of range, an unreferenced hash or a deleted pack → 404;
  - ETag and 304; gzip on and off (body decodes to the same bytes);
  - two users get the same bytes (server-wide data);
  - the route walk and the authz matrix pass.
- [ ] Commit `feat(api): serve speech file chunks`.

### Task C5: `fetchpack`: recipes and the downloader [DOWNLOAD DL4, DL5 for pinning]

**Files:** create:

- `server/internal/fetchpack/{recipes.json,recipes.go,fetch.go,tar.go,stage.go,doc.go}` with tests;
- `server/internal/fetchpack/licences/{APACHE-2.0.txt,JPREPROCESS-LICENSE.txt,NAIST-JDIC-NOTICE.txt,KOKORO-ATTRIBUTION.md}`.

- [ ] `recipes.json`: the two recipes of "Pinned upstream inputs", after S1's choice. Each recipe gives:
  - `{id, type: speech, language, name, version, license: "Apache-2.0" (ja: "Apache-2.0 AND BSD-3-Clause"), attribution, notice}`;
  - `files: [{name, role, url, bytes, sha256}]`;
  - `archives: [{url, bytes, sha256, members: [{member, name, role, bytes, sha256}]}]`;
  - `licenceFiles: [embedded names]`.

  The values marked "first fetch" are recorded here by running `go run ./cmd/qinqin packs fetch kokoro-ja --print-hashes`
  on the approved download (it prints the hashes and refuses to install while a value is empty).
- [ ] `fetch.go`:
  - an `http.Client` with `netguard.DialContext` (public addresses only), `CheckRedirect` (HTTPS, at most 5 hops),
    a timeout per file scaled by size, and the User-Agent `qinqin-pack-fetch`;
  - stream to `<stage>/<name>.tmp` through `io.LimitReader(bytes+1)` and a SHA-256 hasher;
  - fail on a size or hash mismatch; rename when done;
  - progress callback `(done, total int64)`; cancel through the context;
  - one fetch at a time (a package mutex → `ErrBusy`).
- [ ] `tar.go`: gzip and tar reading of the archive; regular files only; the member names must be in the recipe;
  `..`, absolute paths and links are refused; each member is capped at its pinned size and checked against its
  SHA-256; a missing member fails.
- [ ] `stage.go`: write `manifest.json` (type `speech`, format `kokoro-onnx-1`, files and roles, licence fields),
  copy the embedded licence files, then call `packs.Import` with the speech store (C2). Clean the stage on every exit.
- [ ] Tests (`httptest.NewTLSServer`, with netguard's test policy allowing loopback only in tests):
  - the happy path with tiny fake files;
  - wrong size (short, long), wrong hash;
  - an HTTP redirect, an HTTPS → private-address redirect (refused), too many redirects;
  - a tarball with `../x`, a symlink, an extra member or a missing member;
  - cancel mid-file (the stage is removed);
  - two concurrent fetches → `ErrBusy`;
  - a recipe test: every URL is `https://huggingface.co/<org>/<repo>/resolve/<40-hex>/…` or
    `https://github.com/jpreprocess/jpreprocess/releases/download/v0.17.0/…`, every sha256 is 64 hex (not empty
    after the first-fetch step), the sizes are > 0, the licence files exist and are non-empty, and no URL contains
    `sherpa` or `espeak`.
- [ ] A licence-text test: `APACHE-2.0.txt` equals the Apache-2.0 text vendored elsewhere in the repository
  (`apps/web/static/TESSERACT-APACHE-2.0.TXT`), byte for byte, or the difference is documented.
- [ ] Commit `feat(fetchpack): pinned, checksummed pack fetching with the Kokoro recipes`.

### Task C6: Admin routes and the CLI

**Files:**

- Create `server/internal/api/area_admin_fetch.go`, `handlers_admin_fetch.go` with tests.
- Modify `server/cmd/qinqin/` (subcommand `packs fetch <id> [--out <dir>] [--print-hashes]`; `seed` accepts the
  output folder), `docs/wiki/API-Reference.md`, the generated docs and the route fixtures.

- [ ] The routes of `fetch.json`. Admin session only (no access tokens), as the pack upload routes. `POST` compares
  the licence string with the recipe's (409 on a mismatch, as uploads do), then starts the fetch in the background
  and answers 202. Progress is kept in memory per recipe id. `DELETE` cancels. When `QINQIN_PACK_FETCH=off`, the
  list answers `{enabled: false, packs: []}` and `POST` answers 403 `pack_fetch_disabled`.
- [ ] CLI: `qinqin packs fetch kokoro-ja --out plugins/data-speech/kokoro-ja` writes the pack folder (the same code as
  `stage.go`, without the import) for servers without internet. Then `qinqin seed --packs …,plugins/data-speech`.
- [ ] Tests:
  - a non-admin → 403; an access token → 401/403 per the access matrix;
  - a licence mismatch → 409; a busy server → 409 `fetch_busy`; fetching off → 403;
  - progress goes through the states with a fake fetcher;
  - the CLI writes a folder that `seed` imports (fake recipe, httptest).
- [ ] Commit `feat(api): install speech packs from the pinned list (admin) and qinqin packs fetch`.

### Task C7: Configuration, reconcile, backup, CSP for the speech worker

**Files:** modify:

- `server/internal/config` (`QINQIN_PACK_FETCH` on/off, default on; `QINQIN_SPEECH_RUNTIME_DIR`, default
  `/opt/qinqin/speech-runtime`) and `config.Reference`;
- `docs/wiki/Admin-environment-variables.md`;
- `server/internal/backup` (exclude `<data>/speech`);
- the startup reconcile (runtime hashes changed → re-register the runtime rows and rebuild the packages; blob
  missing → `state = files-missing`, the package becomes a tombstone, the admin list shows "Files missing:
  reinstall");
- `server/internal/secheaders` and `server/internal/webdist` (open question 2: the worker policy).

- [ ] CSP: `webdist` finds the built speech worker's file name (`_app/immutable/workers/speech.worker-*.js`, from the
  Vite manifest). The static handler sends `AppPolicy` with `'wasm-unsafe-eval'` added to `script-src` **only** for
  that path. Tests: index.html and another worker have no `wasm-unsafe-eval`; the speech worker has it; the
  Trusted Types directives are unchanged.
- [ ] Reconcile tests:
  - the runtime file changes → new rows and a package revision;
  - a deleted blob → `files-missing`, and no outbound request (assert the fetcher is never called);
  - the backup's file list has no `speech/`.
- [ ] Commit `feat(speech): runtime reconcile, backup exclusion, worker CSP and settings`.

---

## Phase D — the engine in the web app

### Task D1: Japanese front end (TS)

**Files:** create `apps/web/src/lib/speech/ja.ts`, `ja.test.ts`, `ja.contract.test.ts`; add
`apps/web/static/MISAKI-APACHE-2.0.TXT` (copied byte for byte from misaki's `LICENSE` at the pinned commit) and its
test in `tests/repo/thirdPartyLicenses.test.ts`.

- [ ] Port `spike/node/ja_g2p.mjs` to TS (`njdToKokoro(njd: string[]): {phonemes, words}`), without `ja_words.txt`
  grouping. The header credits misaki (Apache-2.0), cutlet (MIT, Paul O'Leary McCann) and jpreprocess/naist-jdic.
  Reuse the app's kana folding (`lib/lang` / existing `toHiragana`) instead of the spike's `kata2hira`.
- [ ] `jaPhonemes(input: {text, reading?}, njd: (s: string) => string[]): string | null`:
  1. With a reading, take the NJD of the text. If the folded `read` fields joined equal the folded reading, use that
     pronunciation.
  2. Otherwise take the NJD of the reading itself.
  3. Without a reading, use the NJD of the text.
  4. If the result is empty, return null.
- [ ] Tests: every case of `ja-g2p.json` (NJD lines from the fixture, no wasm), plus property tests: the output
  contains only Kokoro v1.0 vocab characters (the hand-written vocab subset fixture), and no double spaces.
- [ ] Commit `feat(speech): Japanese phonemes for Kokoro (misaki cutlet port)`.

### Task D2: Chinese front end (TS)

**Files:** create `apps/web/src/lib/speech/zh.ts`, `zh.test.ts`, `zh.contract.test.ts`.

- [ ] `zhTokens(input: {hanzi, pinyin}): string | null`:
  1. `parsePinyin` (from `#lib/exercises/tones.ts`), then align with the hanzi (`tonePadLabels`), then
     `spokenTones` (from `#lib/exercises/toneSandhi.ts`: third tone, 一, 不).
  2. Keep the neutral tone from the reading (tone 5).
  3. Split each syllable into initial and final as misaki/paddlespeech do (`i` → `ii`/`iii` after z/c/s and
     zh/ch/sh/r; ü handling; zero-initial y/w rewriting as in pypinyin's `INITIALS`/`FINALS_TONE3` styles).
  4. Erhua: `r` appended to the final as `R`.
  5. Map through `ZH_MAP` (copied from misaki `zh_frontend.py` at the pinned commit, with the header crediting
     hexgrad (Apache-2.0) and PaddlePaddle Authors (Apache-2.0)), then append the tone digit.
  6. Punctuation through misaki's `map_punctuation` table.
  7. Unknown symbols → null (never `❓`).
- [ ] `zhReading(hanzi, lookup)`: when no pinyin was given, segment by the longest match against the device's offline
  `lexicon.zh` (`lib/offline/longestMatch.ts`) and take each word's first reading. Return null when a character has
  no reading, or when there is no offline lexicon.
- [ ] Tests: every case of `zh-g2p.json`; the sandhi cases agree with `spokenTones`' own tests; null for Latin
  letters in the pinyin; the `zhReading` cases with a fake lookup.
- [ ] Commit `feat(speech): Chinese tokens for Kokoro v1.1-zh (pinyin, tone sandhi, misaki ZH_MAP)`.

### Task D3: Kokoro tokenisation, style, NaN guard, WAV

**Files:** create `apps/web/src/lib/speech/kokoro.ts`, `kokoro.test.ts`, `kokoro.contract.test.ts`, `wav.ts`,
`wav.test.ts`.

- [ ] Write pure functions:
  - `vocabFrom(tokenizerJson)`;
  - `tokenIds(phonemes, vocab) → {ids, dropped}`;
  - `styleRow(voice: Float32Array, n) → Float32Array(256)`;
  - `guardOutput(samples) → {kind: ok|nan|silent, samples}`, which zeroes up to 1 % non-finite samples;
  - `synthesizeGuarded(run, phonemes)`, which retries once with `phonemes + '.'` for nan or silent.
  - `encodeWav(samples, 24000) → Blob`.
- [ ] Tests: every case of `kokoro.json`, including the all-NaN-then-ok retry with a fake `run`, and the
  all-NaN-twice → `nan` case.
- [ ] Commit `feat(speech): Kokoro token ids, voice style, NaN guard and WAV`.

### Task D4: G2P wasm loader

**Files:** create `apps/web/src/lib/speech/g2pWasm.ts` and `g2pWasm.test.ts`.

- [ ] `loadG2p(wasmBytes, dictFiles: Uint8Array[9]) → {njd(text): string[]}`. It instantiates with
  `WebAssembly.instantiate`, checks that `qq_g2p_abi() === 1` (otherwise it throws `version`), copies the nine
  buffers in with `qq_alloc`, then calls `qq_dict_load`, and reads the length-prefixed results.
- [ ] Tests use a **hand-written tiny wasm module** (WAT compiled at test time with `wabt`?). No: no new devDependency.
  Instead, a fake `WebAssembly.Instance`-shaped object with `exports` and a `memory` built in JS. Cover ABI mismatch,
  an error code, buffer decoding and freeing.
- [ ] Commit `feat(speech): load the Japanese G2P wasm (ABI 1)`.

### Task D5: The speech worker [DOWNLOAD DL7]

**Files:**

- Create `apps/web/src/lib/speech/speech.worker.ts`, `workerCore.ts`, `workerCore.test.ts`, `engine.ts`,
  `engine.test.ts`.
- Modify `apps/web/package.json` and `package-lock.json` (`onnxruntime-web` pinned exactly, in `dependencies`),
  `vite.config.ts` (the worker format is `es`; the ORT `.wasm` is excluded from the emitted assets, with a test
  asserting the build has no `*.wasm`), `tests/repo/bundleSize.test.ts` (no `.wasm` in the build; the build stays
  < 20 MB).

- [ ] `workerCore.ts` (testable without a Worker) implements `worker.json`:
  - `init` reads the files from `qinqin-speech-v1` (through `store.ts` D6's reader) and checks that
    `ort.env.versions.web === ort_version`, else `failed version`;
  - it sets `ort.env.wasm.wasmBinary` to the ORT bytes, with `numThreads = 1` and `proxy = false`;
  - it creates the session from the model bytes, the vocab from the tokenizer, the voices, and (ja) the G2P from
    D4;
  - `speak`: G2P (D1/D2) → tokens (D3) → the cap check → the guarded run → `audio` with the samples transferred;
  - `dispose` releases the session.

  `speech.worker.ts` only wires `onmessage` to the core.
- [ ] `engine.ts` (page side):
  - `createEngine({lang, voice})` creates the Worker on the first `speak`;
  - it terminates it after 90 s idle and on `visibilitychange` → hidden;
  - `speak({text, reading}) → Promise<Blob | null>` uses a per-session LRU (20 entries, key
    `lang|voice|text|reading`);
  - it reports `preparing` for the UI;
  - it never rejects (null on any failure).
- [ ] Tests:
  - `workerCore` with a mocked `ort` (`InferenceSession.create` returns a fake whose `run` gives NaN the first time):
    the retry path, the version mismatch, too-long, no-reading (zh without pinyin and without a lexicon);
  - `engine` with a fake Worker: the LRU hit sends no second message, the idle timer and hidden terminate, a
    language switch disposes.
- [ ] Commit `feat(speech): onnxruntime-web worker and the page-side engine`.

### Task D6: The speech store (download, verify, cache, remove)

**Files:** create `apps/web/src/lib/speech/store.ts`, `store.test.ts`, `speechState.svelte.ts`,
`speechState.test.ts`, `apps/web/src/lib/api/speech.ts` with `speech.contract.test.ts` (#419's rule: `Wire<T>`
against `files.json`). Modify `apps/web/src/lib/packages/` (know type `speech`), `lib/settings/packTypes` and the
clear-offline-data and instance-reset paths.

- [ ] The package itself goes through the existing `PackageStore` and client rule. Download asks first (optional).
  Then read `data.sqlite` read-only with the existing reader (`lib/packages/sqlite.ts`) to get the files.
- [ ] Files:
  - for every file not yet cached, fetch each chunk from `/api/speech/files/{sha}/{i}`, check the SHA-256 with
    WebCrypto, and put it under `/speech/<sha>/<i>`;
  - keep a resume point per file;
  - cancel stops at the next chunk and deletes the partial file;
  - Remove deletes the files no other installed speech package lists, plus the package;
  - progress is in bytes;
  - only one download at a time;
  - on a metered connection (`lib/offline/catalogue.ts`), ask first; an update never runs on its own on one.
- [ ] `speechState.svelte.ts`: per language, `{state: unavailable|available|downloading|ready|update|error,
  bytesNeeded, bytesDone, voice}`. `unavailable` comes with its reason: no pack on the server, the Android app, low
  memory, no wasm SIMD, no module worker, or no Cache Storage. The device choices (on/off, voice) are kept in
  `localStorage` under `qinqin.speech.v1`, which is per device and holds nothing personal.
- [ ] Tests (fake caches and fetch):
  - resume after an interrupted chunk;
  - a bad chunk hash → retry once, then error, and nothing used;
  - a new revision whose model hash is unchanged → only the changed file is fetched;
  - remove keeps a file shared with another language (the ORT wasm);
  - an instance reset deletes all; sign-out keeps them;
  - metered → asks;
  - each `unavailable` reason.
- [ ] Commit `feat(speech): download, verify and keep speech files on the device`.

### Task D7: Settings → Audio: Natural voice on this device

**Files:** create `apps/web/src/lib/settings/NaturalVoiceSettings.svelte`, `.dom.test.ts` and
`naturalVoiceView.ts`/`.test.ts`. Modify `routes/settings/+page.svelte` (render it below `AudioSettings`),
`lib/i18n/messages/{en,de,ja,notes}.json`, `docs/i18n/de/REVIEW.md`, `docs/i18n/ja/REVIEW.md`.

- [ ] The rows of D2: the size, Download, progress with Cancel, Ready with Remove, Update available, the voice choice,
  the sample, the memory note, the licence link to `/sources#sources-speech`. Use the existing `Section`, `Button`,
  progress and confirm-sheet components (the redesign's States pattern). No colours or sizes outside the tokens
  (the lint in `lib/ui/lint/`).
- [ ] Key texts:
  - en "Natural voice on this device", "Natural voice for comparisons ({language})", "Downloads {size}",
    "Ready · {size} on this device", "Remove", "Update available ({size})", "Female voice", "Male voice", "Play a
    sample", "Needs a device with more memory", "This browser can't run it", "Uses about 1 GB of memory while it
    speaks", "This downloads {size} on a metered connection. Download anyway?";
  - de and ja drafts, noted in REVIEW.md as drafts.
- [ ] Tests:
  - the view model for every state;
  - the dom test: Download, then progress, then Cancel; Remove asks first; not shown in the Android app (the
    `nativeSpeech()` seam); no row for a language without a pack.
- [ ] Screenshots: a new baseline for the section is rendered by CI (`render-screenshots.yml`, qinqin Night). No
  existing baseline is regenerated (#402 rule).
- [ ] Commit `feat(settings): download the natural voice on this device`.

### Task D8: Server admin → Packs → Available to install

**Files:** modify `apps/web/src/lib/settings/PackManager.svelte` (+ dom tests), `lib/api/admin*.ts` (+ a contract
test against `fetch.json`), and the i18n files with their notes and REVIEW.md.

- [ ] A section listing the recipes with name, language, size, licence and attribution as stated, and Install. It
  then shows the licence check box (as uploads do), progress with Cancel, and "Installed". The **Speech** tab of the
  installed list shows the packs, with "Files missing: reinstall" when that applies. When fetching is off, the
  section explains `QINQIN_PACK_FETCH`. When the runtime is missing, it explains `WITH_SPEECH`.
- [ ] Tests: the check box gates Install; the progress states; the error texts (busy, licence mismatch, fetch
  failed); the disabled state.
- [ ] Commit `feat(admin): install speech packs from the pinned list`.

---

## Phase E — integration into Say it (starts only after #519 is merged into `develop`)

### Task E0: Merge `develop`

- [ ] `git fetch origin && git merge --no-ff origin/develop`. Resolve conflicts keeping both sides' intent. Re-run
  the web and Go gates. Record the merge commit.
- [ ] Re-read the merged `lib/speaking/modelSource.ts`, `SpeakPanel.svelte`, `SlideCompare.svelte`,
  `lib/audio/cue.ts` and the session's play path. Adjust E1–E3's file lists to the merged names, and record the
  adjustments in the ledger.

### Task E1: The `engine` model source and its label

**Files:** modify `apps/web/src/lib/speaking/modelSource.ts` (+ `modelSource.test.ts`, a contract test against
`speech/order.json`), `lib/audio/cue.ts` (`CardAudio.reading?`, filled from the entry's first pinyin/kana reading),
`SlideCompare.svelte` (label), `SpeakPanel.svelte` (the "preparing" state; the privacy line unchanged), the i18n files,
`lib/features/flashcards/cards/speaking.ts` (`voiceAudio` true when the engine can give audio),
`docs/contracts/cards/speaking.json` (cases).

- [ ] `ModelSource` gains `'engine'`. `modelSources`: clip, else ai, device, engine, in that order.
  `ModelLoaderDeps.engine?: {available(lang): boolean; speak(text, lang, reading?): Promise<Blob | null>}`, with
  the session's engine as the default. `modelLoader` returns a loader when the engine is available even if nothing
  else is.
- [ ] Label key `study.speaking.slide.modelEngine`: en "Model · natural voice", de "Vorlage · Sprachmodell",
  ja "お手本・音声モデル".
- [ ] Tests:
  - every `order.json` case;
  - an engine failure (null) → no wave, with today's note;
  - an AI voice failure falls through to the engine;
  - `es` never uses the engine;
  - the label renders for `engine`.
- [ ] Commit `feat(speaking): the natural voice gives the model's wave in a browser`.

### Task E2: Play the model plays the engine's audio

**Files:** modify the session's play path (`sessionController.svelte.ts` / `SessionCard.svelte` / `lib/audio/player.ts`,
whichever #519 left as the owner of "Play the model"), with tests.

- [ ] When the model wave's source is `engine`, or no clip/AI/device audio exists and the engine is available, Play
  the model plays the engine blob from the same LRU (one synthesis serves both). It never also starts Web Speech. On
  an engine failure the play falls back to the device voice, as today.
- [ ] Tests: one `speak` call serves both the wave and the play (spy); the fallback to the device voice on null; no
  overlap when pressed twice (the existing player rule).
- [ ] Commit `feat(speaking): Play the model plays the natural voice you see`.

### Task E3 (only if open question 1 is answered yes): every play button in a plain browser

**Files:** `lib/audio/player.ts` and `voice.ts` (an engine step before Web Speech), `AudioSettings.svelte` (the
switch "Use it for all play buttons", default on, per device), the i18n files, tests.

- [ ] Order for a play: clip, AI voice, Android device voice (app), engine (browser, when downloaded and the switch is
  on), Web Speech. A spinner shows while synthesizing; after 4 s without audio it falls back to Web Speech.
- [ ] Tests: the order; the fallback after the timeout; the switch off means Web Speech as today.
- [ ] Commit `feat(audio): the natural voice reads play buttons in the browser`.

---

## Phase F — licences, docs, end-to-end, real-app check

### Task F1: Licensing documents, Sources page, licence lint

**Files:** modify `LICENSING.md`, `docs/sources.md`, `scripts/check-sources.mjs` (+ test: `FETCHED_PACKS` += `kokoro-ja`,
`kokoro-zh`; optionally a rule that `docs/sources.md`'s "Speech packs" section names each recipe's commit sha, read
from `server/internal/fetchpack/recipes.json`), `apps/web/src/routes/sources/+page.svelte` and
`lib/sources/sections.ts` (a "Speech" section while a speech pack is installed, from `/api/packages` sources and the
recipes' credits, plus a "Speech front ends" core credit: misaki, cutlet, jpreprocess, naist-jdic, onnxruntime-web),
`page.dom.test.ts`, the i18n files.

- [ ] `docs/sources.md`:
  - replace the "Kokoro-82M … REJECT for v1" row with a **USE (owner decision 2026-12-09)** row and a pointer to the
    new section;
  - the new section "Speech packs (natural voice)" has the table of the "Pinned upstream inputs", the licence evidence
    (model cards quoted, with their dates), the CC BY training-data credits, the synthetic-data caveat, the rejected
    alternatives (sherpa repack: GPL espeak-ng-data in its tarball and unknown `lexicon-zh.txt` provenance;
    phrase-pinyin-data: zdic-scraped and CC-CEDICT-derived; `ja_words.txt`: provenance not stated; Piper and XTTS as
    already listed), and where the runtime is built.
- [ ] `LICENSING.md`: "### Speech packs (Kokoro): Apache-2.0", and the Rust line in "Dependencies".
- [ ] Commit `docs(licensing): speech packs, front ends and runtime credited`.

### Task F2: Wiki, NEXT.md, roadmap, architecture record

**Files:**

- Modify `docs/wiki/`: `Admin-data-packs.md` (a "Fetched by the server" row and the Available to install section),
  `Admin-environment-variables.md` (C7), `Admin-deploying.md` (`WITH_SPEECH`), `Admin-backup-and-recovery.md`
  (`speech/` excluded), `Data-and-licences.md`, `Settings-tour.md`, `Flashcards-study-sessions.md` (Say it's model
  sources), `Install-and-offline.md` (works offline once downloaded; kept on sign-out), `Android.md` (not offered in
  the app, and why), `Project-layout.md` (`wasm/`).
- Modify `docs/releases/NEXT.md` (an "Added" entry: what it does, sizes, admin step, contract N),
  `docs/ROADMAP.md`.
- Create `docs/architecture/0012-in-browser-speech-engine.md` (the next free number; currently 0011 is the last):
  the context, the decisions D1–D4, and the consequences.
- Modify `apps/web/tests/repo/wikiDocs.test.ts` / `architectureDocs.test.ts` if they enumerate pages.

- [ ] Commit `docs: natural voice (speech packs) in the wiki, release notes and an architecture record`.

### Task F3: End-to-end with a fake engine

**Files:** create `apps/web/e2e/tests/natural-voice.spec.ts` and `apps/web/e2e/fixtures/fake-speech/` (a fake
recipe served by a test-only server hook: two tiny files, a fake "model" and a fake voice, whose worker core is
swapped through a build-time test flag for a stub returning a 0.5 s 220 Hz sine); `e2e/support` seams.

- [ ] Scenario (CI only):
  1. The admin installs the fake pack from Available to install (the test hook's recipe points at the test server).
  2. The learner opens Settings → Audio → Download.
  3. Progress, then Ready.
  4. A ja speaking card without a clip: record a take with the fake microphone, see the model row labelled "Model ·
     natural voice", and Play the model plays the blob (audio element event).
  5. Remove, then the row says Download again.
  6. Offline (context offline), it still speaks after the download.
- [ ] The test hook is in `testHooks` (`s.test`), never in production routes (route walk asserts).
- [ ] Commit `test(e2e): natural voice with a fake engine`.

### Task F4: Real-app check and the history scan [DOWNLOAD DL9]

- [ ] On a scratch data directory (never the live one), build the image with `WITH_SPEECH=1` and serve it on a free
  127.0.0.1 port. As admin, install `kokoro-ja` and `kokoro-zh` from Available to install. The ledger records the
  fetch times, the sizes on disk and the package sizes.
- [ ] The owner checks it on their own desktop browser and phone browser (no local Playwright, per the standing rule):
  the download sizes match the UI, a word and a sentence per language sound right and show the wave, Play the model
  equals the wave, offline works, and Remove frees the space (`navigator.storage.estimate()` before and after,
  noted).
- [ ] The history scan (each prints nothing):
  - `git ls-files plugins/data-speech wasm/g2p-ja/target`;
  - `git log --all --name-only --format= | grep -Ei '\.(onnx|wasm)$|voices/.*\.bin$|naist-jdic.*\.tar'`.
- [ ] Commit `docs: natural voice real-app check notes` (ledger excerpts into the PR description draft, not the repo).

---

## Task order and parallelism

S0 → S1 ∥ S2 → A1 → (B1 → B2) ∥ C1 → C2 → C3 → C4 ∥ C5 → C6 → C7. D1 ∥ D2 ∥ D3 ∥ D4 can start after A1. D5 needs D1–D4
and DL7. B3 needs D5's dependency. D6 needs C3/C4's contracts (it can run against fakes after A1). D7 and D8 come after
D6/C6. E0–E3 come only after #519 merges. F1 and F2 can run any time after C5. F3 comes after D7, D8 and E2. F4 is last.

## Risks and notes for the owner

- **Quality.** `docs/sources.md` graded Kokoro's Mandarin voices D and its Japanese voices C. The owner's decision of
  2026-12-09 accepts them for the comparison wave. S1 records listening notes; if a voice sounds wrong for single
  words, the voice choice in D7 lets the learner switch.
- **The synthetic training audio** (model card) is a provenance caveat, not a licence term on us. It is documented,
  not hidden.
- **Browser memory.** The engine is never offered in the Android app, and is gated by memory in browsers. iOS Safari
  may still drop the tab on a 2 GB device: the memory note says so.
- **onnxruntime version drift.** Because the runtime comes from the same build as the web bundle, a mismatch can
  happen only for a stale cached web app. It is caught and shown as "Reload to update".
- **The q8f16 NaN bug.** The guard and retry handle it; S1 decides whether `model_quantized` (6 MB more) is the safer
  default.
