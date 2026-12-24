# Licence texts of Alpine's ONNX Runtime and espeak-ng packages

The image installs Alpine's `onnxruntime` and `espeak-ng` packages for the speech engine (`WITH_SPEECH=1`). Alpine's packages install no
licence files and Alpine 3.25 has no `-doc` package for these, so the texts are committed here and the Dockerfile's
`speech` stage copies this directory to `/usr/share/licenses/qinqin-speech/alpine/` in the image.

| Package (Alpine 3.25) | Licence | File |
| --- | --- | --- |
| `onnxruntime` 1.30.0 | MIT | `onnxruntime-LICENSE.txt` |
| `abseil-cpp` 20260817.0 (the `abseil-cpp-*` libraries) | Apache-2.0 | `abseil-cpp-LICENSE.txt`, the Apache-2.0 text, copied at build time from `server/internal/fetchpack/licences/APACHE-2.0.txt` |
| `protobuf` 31.1 (`libprotobuf-lite`, `libprotobuf`, `libprotoc`, `protoc`) | BSD-3-Clause | `protobuf-LICENSE.txt`; and `protobuf-NOTICES.txt`, written at build time by Alpine's `protoc --notices`: the licences of the code protobuf bundles or uses (Abseil, Apache-2.0; utf8_range, MIT; zlib; rules_cc and Bazel, Apache-2.0) |
| utf8_range (code inside `libprotobuf` 31.1, by Yibo Cai and Google) | MIT | `utf8_range-LICENSE.txt` (also among the notices in `protobuf-NOTICES.txt`) |
| `re2` 2025.11.05 | BSD-3-Clause | `re2-LICENSE.txt` |
| `espeak-ng` 1.52.0 (`libespeak-ng.so.1` and its `espeak-ng-data`; the Piper voices' phonemes) | GPL-3.0-or-later | `espeak-ng-COPYING.txt`; and the texts of the parts it names: `espeak-ng-COPYING.APACHE.txt`, `espeak-ng-COPYING.UCD.txt` (Unicode data in ucd-tools), `espeak-ng-COPYING.BSD2.txt` |
| `pcaudiolib` 1.3 (`libpcaudio`, which `espeak-ng` links) | GPL-3.0-or-later | `pcaudiolib-COPYING.txt` |
| `alsa-lib` 1.2.16.1 (`libasound`, which `pcaudiolib` links) | LGPL-2.1-or-later | `alsa-lib-COPYING.txt` |

The engine is AGPL-3.0-or-later (since PR 964), so loading the GPL-3.0-or-later `libespeak-ng` is allowed
(ADR 0012). It never plays sound: `pcaudiolib` and `alsa-lib` are only linked by the library.

libgcc, libstdc++ and icu, which `onnxruntime` also needs, are in the image already through Tesseract.

Each committed text is the project's own `LICENSE` file at the packaged version, verbatim (owner-approved download,
2026-12-09):

- `onnxruntime-LICENSE.txt`: <https://raw.githubusercontent.com/microsoft/onnxruntime/v1.30.0/LICENSE>
- `protobuf-LICENSE.txt`: <https://raw.githubusercontent.com/protocolbuffers/protobuf/v31.1/LICENSE>
- `re2-LICENSE.txt`: <https://raw.githubusercontent.com/google/re2/2025-11-05/LICENSE>
- `utf8_range-LICENSE.txt`: <https://raw.githubusercontent.com/protocolbuffers/protobuf/v31.1/third_party/utf8_range/LICENSE>
  (protobuf's bundled copy at the packaged version)
- `espeak-ng-COPYING*.txt`: <https://raw.githubusercontent.com/espeak-ng/espeak-ng/1.52.0/COPYING> and `COPYING.APACHE`,
  `COPYING.UCD`, `COPYING.BSD2` beside it (2026-12-24)
- `pcaudiolib-COPYING.txt`: <https://raw.githubusercontent.com/espeak-ng/pcaudiolib/1.3/COPYING>
- `alsa-lib-COPYING.txt`: <https://raw.githubusercontent.com/alsa-project/alsa-lib/v1.2.16.1/COPYING>

`scripts/speech-third-party.test.mjs` pins each file's SHA-256, and `node scripts/speech-third-party.mjs --check`
fails while one listed in `ALPINE_TEXTS` there is missing.
