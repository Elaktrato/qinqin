# qinqin-speech

The speech sidecar of the qinqin server: a small Rust program the Go server starts on demand to make the **natural
voice** (Kokoro-82M for Japanese and Chinese, Piper voices for German, English, Spanish, European Portuguese and
Russian) and to analyse Japanese text and read the Piper languages' text into phonemes. It talks only over its stdin and stdout. The protocol, its caps and
its error codes are the contract [`docs/contracts/speech/engine.json`](../docs/contracts/speech/engine.json); the
feature as a whole is [`docs/contracts/speech/README.md`](../docs/contracts/speech/README.md).

- **`njd`**: [jpreprocess](https://github.com/jpreprocess/jpreprocess) 0.17.0 with the naist-jdic dictionary of the
  `kokoro-ja` pack, read from the pack's directory (memory-mapped). The answer is the NJD lines; the Go server turns
  them into phonemes.
- **`synth`**: runs the loaded ONNX model (Kokoro, or a Piper voice with `scales`) on token ids and answers the float32 samples. ONNX Runtime is **not** linked
  or downloaded at build time: the [`ort`](https://github.com/pykeio/ort) crate (`load-dynamic`, `api-30`, no
  default features, so no `download-binaries`) loads the system library at run time, by default Alpine's
  `/usr/lib/libonnxruntime.so.1` (package `onnxruntime` 1.30). The session uses graph optimisation level 3, never
  ONNX Runtime's default `All` (which crashes on one Kokoro model with Alpine's 1.30).
- **`phonemize`**: [espeak-ng](https://github.com/espeak-ng/espeak-ng)'s text-to-phonemes (IPA), clause by clause,
  with each clause's punctuation mark and whether it ends a sentence; the Go server turns the phonemes into a Piper
  voice's ids (`server/internal/speech/piper`). The library is the system's `libespeak-ng.so.1` (Alpine's `espeak-ng`
  1.52), loaded by its soname at run time, never linked; `espeak_TextToPhonemesWithTerminator` is used where the
  library has it (Alpine patches it in), else `espeak_TextToPhonemes` with the mark read from the clause.
- **`load` with `vits`** and **`synth` with `scales`**: a Piper VITS voice (one speaker; inputs `input`,
  `input_lengths`, `scales`) on phoneme ids.

## The boundary

- No socket, no async runtime, no network code. stdin/stdout is the only channel.
- The only environment variable it reads is `ORT_DYLIB_PATH` (the server starts it with an otherwise empty
  environment; espeak-ng reads its data from its compiled-in path).
- It opens only the absolute paths a `load` names (no `..` segment). The server opens the pack's files itself and
  hands them over from fd 3 on, naming them `/proc/self/fd/N`, so the engine can run as the helpers' user (uid 10002,
  #622), which cannot enter the data directory.
- One model and one dictionary at a time: a second `load` replaces the first, and a failed load leaves nothing
  loaded. A `load` with only `dict` loads the dictionary alone, for `njd` without a model.
- Every bad input gets an error frame (the release build also aborts rather than unwinding on a panic). The process
  ends only at end of input (exit 0), when the input ends inside a frame (exit 1, no answer), or after a header above
  64 KiB or a stated request payload above 32 MiB (an error frame, then exit 2: the stream cannot be resynchronised).
- Error messages name the file's role (model, voice, dictionary), never a path, file contents or the text. ONNX
  Runtime's own error detail goes to stderr only.

```sh
qinqin-speech --version   # the hello answer as one JSON line, e.g.
# {"type":"hello","protocol":2,"ortVersion":"1.30.0","jpreprocess":"0.17.0","espeak":"1.52.0"}
```

`ortVersion` is `null` when ONNX Runtime cannot be loaded; the server then hides the natural voice. `espeak` is `null`
when espeak-ng cannot be loaded; the server then hides the Piper languages (German, English, Spanish, Portuguese,
Russian).

## Build

The image builds it in the Dockerfile's `speech` stage, on the runtime's own base `alpine:3.25`, with Alpine's Rust
packages (`rust`, `cargo` 1.100.1) and `onnxruntime-dev`, and installs it as `/usr/libexec/qinqin/qinqin-speech` next to
Alpine's `onnxruntime` and `espeak-ng` (`--build-arg WITH_SPEECH=0` leaves them out). Without Docker you need Rust
1.100.1 (`rust-toolchain.toml` pins it for rustup), a system ONNX Runtime 1.30 or newer and, for the Piper voices,
espeak-ng 1.52 (`libespeak-ng.so.1`):

```sh
cargo build --locked --release     # target/release/qinqin-speech; `make speech-engine` from the repository root
```

`.cargo/config.toml` turns off `crt-static`: a statically linked musl binary cannot load a shared library.

## Tests

```sh
cargo fmt --check
cargo clippy --locked --all-targets -- -D warnings
cargo test --locked
```

- `tests/protocol.rs` runs the built binary against `engine.json`: the valid and invalid frames, the refused
  requests, end of input, a header of exactly 64 KiB, a load that cannot read its files.
- `tests/njd.rs` checks that every case of [`ja-g2p.json`](../docs/contracts/speech/ja-g2p.json) gives its recorded
  NJD lines. It needs the unpacked `naist-jdic` directory in `QQ_NAIST_JDIC_DIR` and is skipped (with a message)
  without it.
- `synth_with_a_real_model` (in `tests/protocol.rs`) needs `QQ_KOKORO_DIR`: a directory with `model_quantized.onnx`
  and `voices/` holding the pack's two voice files (the first two `.bin` names are used as female and male). It is
  skipped without it.
- `phonemize_reads_clauses_with_espeak` checks espeak-ng's clauses against `engine.json`'s phonemize messages when
  the library loads (the `speech-engine` workflow installs it and fails unless hello reports it), and the
  `no_phonemizer` answer when it does not. `synth_with_a_real_piper_voice` needs `QQ_PIPER_MODEL`, the path of a
  Piper voice's `.onnx` (for example `de_DE-thorsten-medium.onnx` from the pack); it is skipped without it.
- `tests/features.rs` checks with `cargo tree -e features` that no crate enables `download-binaries`.

The tests read the fixtures from `../docs/contracts/speech/`, so they run in a checkout of the whole repository.

## Licence

AGPL-3.0-or-later, like the rest of qinqin's code (this directory's `LICENSE`). The crates, their licences and their licence texts are in
[`THIRD-PARTY.md`](THIRD-PARTY.md), generated from `Cargo.lock` by `node scripts/speech-third-party.mjs` (`--check` fails
when it is stale). Their licences are checked against `LICENSING.md` by
`cargo metadata --locked --format-version 1 | node scripts/check-licences.mjs cargo -`. Both run in the
`speech-engine` workflow. jpreprocess and naist-jdic are BSD-3-Clause; ONNX Runtime is MIT; `ort` is MIT OR
Apache-2.0. A crate whose published package has no licence file gets a committed text (`COMMITTED_TEXTS` in the
script); `--check` also fails while one is missing. The image ships `LICENSE`, `THIRD-PARTY.md` and the licence texts
of Alpine's ONNX Runtime and espeak-ng packages in `/usr/share/licenses/qinqin-speech/`. espeak-ng is
GPL-3.0-or-later, which the engine's AGPL-3.0-or-later allows (ADR 0012).

With rustup, `rust-toolchain.toml` makes cargo inside this directory install the pinned toolchain and its components
(rustfmt, clippy) if they are missing, which downloads them. Set `RUSTUP_TOOLCHAIN` to an installed toolchain to avoid
that.
