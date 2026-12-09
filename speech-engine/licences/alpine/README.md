# Licence texts of Alpine's ONNX Runtime packages

The image installs Alpine's `onnxruntime` package for the speech engine (`WITH_SPEECH=1`). Alpine's packages install no
licence files and Alpine 3.25 has no `-doc` package for these, so the texts are committed here and the Dockerfile's
`speech` stage copies this directory to `/usr/share/licenses/qinqin-speech/alpine/` in the image.

| Package (Alpine 3.25) | Licence | File |
| --- | --- | --- |
| `onnxruntime` 1.30.0 | MIT | `onnxruntime-LICENSE.txt` |
| `abseil-cpp` 20260817.0 (the `abseil-cpp-*` libraries) | Apache-2.0 | `abseil-cpp-LICENSE.txt`, the Apache-2.0 text, copied at build time from `server/internal/fetchpack/licences/APACHE-2.0.txt` |
| `protobuf` 31.1 (`libprotobuf-lite`, `libprotobuf`, `libprotoc`, `protoc`) | BSD-3-Clause | `protobuf-LICENSE.txt`; and `protobuf-NOTICES.txt`, written at build time by Alpine's `protoc --notices`: the licences of the code protobuf bundles or uses (Abseil, Apache-2.0; utf8_range, MIT; zlib; rules_cc and Bazel, Apache-2.0) |
| `re2` 2025.11.05 | BSD-3-Clause | `re2-LICENSE.txt` |

libgcc, libstdc++ and icu, which `onnxruntime` also needs, are in the image already through Tesseract.

**Pending (2026-12-09):** `onnxruntime-LICENSE.txt`, `protobuf-LICENSE.txt` and `re2-LICENSE.txt` are not committed
yet. There is no local copy and no Alpine package carries them, so they wait for a download the owner approves.

Each text is the project's own `LICENSE` file at the packaged version, verbatim. `node scripts/speech-third-party.mjs
--check` fails while one listed in `ALPINE_TEXTS` there is missing.
