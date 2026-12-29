# syntax=docker/dockerfile:1@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183

# Every base image (and the frontend above) is pinned by digest, with its tag kept for reading (#327). Dependabot
# proposes the new digests weekly (.github/dependabot.yml); scripts/workflows.test.mjs keeps them pinned.

# Web: the SvelteKit SPA. adapter-static emits build/index.html plus hashed
# assets; the Go builder embeds that directory into the binary.
FROM node:26-alpine@sha256:5f34ae846dc28d3666d2929d94301a3cf79ca946c36f467525ee869dfb171e33 AS web
WORKDIR /src/apps/web
COPY apps/web/package.json apps/web/package-lock.json ./
RUN npm ci
# Stroke-order data: the hanzi-writer-strokes pack (Arphic Public License),
# built from the pinned hanzi-writer-data devDependency into /out/strokes and
# shipped as a seed root below, not inside the SPA or the binary (see
# docs/sources.md, "Stroke-order data"). The script checks the package's
# licence text against apps/web/static/ARPHICPL.TXT.
COPY scripts/prepare-strokes-pack.mjs /src/scripts/
COPY apps/web/static/ARPHICPL.TXT ./static/ARPHICPL.TXT
RUN node /src/scripts/prepare-strokes-pack.mjs --out /out/strokes/hanzi-writer-strokes
COPY apps/web/ ./
# The commit names the build (build-id.js): the context has no .git, so without it the app reports `nogit` as its
# version (problem reports, the service worker's cache name).
ARG COMMIT=
RUN QINQIN_COMMIT="${COMMIT}" npm run build

# Builder: Go >= 1.27.5 is required (server/go.mod). Pure Go, no CGO,
# so the binary is static.
FROM golang:1.27-alpine3.25@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /src
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
# Replace the committed placeholder with the real SPA build so
# //go:embed all:dist ships the UI inside the binary.
RUN rm -rf ./internal/webdist/dist
COPY --from=web /src/apps/web/build ./internal/webdist/dist
# Build metadata for GET /api/version (#154): the release without its v ("dev" for
# a build that is not a tag), the commit and the commit date (RFC 3339, UTC).
ARG VERSION=dev
ARG COMMIT=
ARG BUILD_DATE=
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags="-s -w -X 'main.version=${VERSION}' -X 'main.commit=${COMMIT}' -X 'main.buildDate=${BUILD_DATE}'" \
    -o /out/qinqin ./cmd/qinqin
# Licence texts of every Go module linked into the binary: go-licenses copies each module's LICENSE, NOTICE and COPYING
# files into /out/licenses/<module path>/, and the Go standard library's licence goes to /out/licenses/std/. The
# runtime stage ships them under /usr/share/licenses/qinqin-go (LICENSING.md, "Dependencies"). The tool is
# installed by exact version (the same as the security workflow's licence check) through the module proxy and checked
# against the checksum database; it reads only the module cache `go mod download` filled above. The build fails when
# a module's licence cannot be found or classified.
ARG GO_LICENSES_VERSION=v2.0.1
RUN GOBIN=/tmp/tools go install "github.com/google/go-licenses/v2@${GO_LICENSES_VERSION}" \
    && CGO_ENABLED=0 /tmp/tools/go-licenses save ./cmd/qinqin --ignore qinqin --save_path /out/licenses \
    && mkdir -p /out/licenses/std && cp "$(go env GOROOT)/LICENSE" /out/licenses/std/LICENSE \
    && rm -rf /tmp/tools

# Data: the remote packs (#421), the large bundled packs that are not in git (the dictionaries, the example sentences,
# the Jiten frequency list, the pitch accents and the KanjiVG parts). plugins/data/remote-packs.tsv pins each as a zip
# on a `data-*` release by size and SHA-256; server/tools/datapacks downloads them, refuses any zip that differs from
# its pin and unpacks them into /out/packs, which the runtime stage puts beside the committed packs, so the image still
# seeds offline. The tool imports nothing outside Go's standard library and qinqin's internal/seedchoice (itself
# standard library only), so no module is downloaded. About 43 MB.
# --build-arg DATA_LANGUAGES=zh,ja (study languages) and DATA_MEANINGS=de (meaning languages besides English) download
# only those languages' packs, and the image then installs exactly those at its first start (QINQIN_DATA_LANGUAGES
# and QINQIN_DATA_MEANINGS below), without asking the first administrator. Empty (the default): every pack, and the
# first administrator picks the languages in Setup.
FROM golang:1.27-alpine3.25@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS data
ARG DATA_LANGUAGES=
ARG DATA_MEANINGS=
WORKDIR /src/server
COPY server/go.mod server/go.sum ./
COPY server/tools/datapacks ./tools/datapacks
COPY server/internal/seedchoice ./internal/seedchoice
COPY plugins/data/remote-packs.tsv /src/plugins/data/remote-packs.tsv
RUN go run ./tools/datapacks fetch --root /src --packs /out/packs --languages "$DATA_LANGUAGES" --meanings "$DATA_MEANINGS" \
    && rm -rf /out/packs/.fetched

# Audio: the Kanji alive example-word pack (CC BY 4.0, about 69 MB), fetched
# and built here rather than committed (see docs/sources.md, "Audio").
# --build-arg WITH_AUDIO=0 skips the download; /out then stays empty, so the
# runtime stage always has an /opt/qinqin/audio root for `qinqin seed`.
FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e AS audio
ARG WITH_AUDIO=1
# Optional overrides of the pins in scripts/fetch-audio-kanjialive.sh (empty =
# the script's own value); a new upstream snapshot needs them, or a mirror.
ARG KANJIALIVE_COMMIT=
ARG KANJIALIVE_CSV_SHA256=
ARG KANJIALIVE_LICENSE_SHA256=
ARG KANJIALIVE_ZIP_SHA256=
ARG KANJIALIVE_ZIP_BYTES=
ARG KANJIALIVE_EXPECTED_CLIPS=
ARG KANJIALIVE_SNAPSHOT=
ARG KANJIALIVE_ZIP_URL=
RUN apk add --no-cache curl unzip nodejs
COPY scripts/fetch-audio-kanjialive.sh scripts/prepare-audio-kanjialive.mjs /src/scripts/
RUN mkdir -p /out && if [ "$WITH_AUDIO" = "1" ]; then sh /src/scripts/fetch-audio-kanjialive.sh /out; fi

# Pictures: the images packs images-openmoji and images-mulberry (CC BY-SA 4.0,
# about 1.7 MB and 4.6 MB of SVG), built here from the pinned upstream releases
# (scripts/images/pins.json, every file checked by SHA-256) and the committed
# word mappings (scripts/images/<pack>/map.tsv); only the pictures a mapping uses
# are kept. They are shipped as separate packs next to the binary, never compiled
# into it or into the web build (docs/sources.md, "Pictures"). --build-arg
# WITH_IMAGES=0 skips the download; /out then stays empty.
FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e AS images
ARG WITH_IMAGES=1
RUN apk add --no-cache unzip nodejs ca-certificates
COPY scripts/images-lib.mjs scripts/images-io.mjs scripts/prepare-images-pack.mjs /src/scripts/
COPY scripts/images /src/scripts/images
RUN mkdir -p /out && if [ "$WITH_IMAGES" = "1" ]; then \
      for p in openmoji mulberry; do node /src/scripts/prepare-images-pack.mjs --pack "$p" --out "/out/images-$p" --cache /tmp/images-cache || exit 1; done; \
    fi

# Japanese stroke order: the kanjivg-strokes pack (KanjiVG, CC BY-SA 3.0), built here
# from the pinned KanjiVG checkout (tag r20260714; the commit and the licence text are
# checked by scripts/fetch-kanjivg-strokes.sh). The pack is an adaptation of KanjiVG and
# is shipped as a separate data pack next to the binary, never compiled into it or into
# the web build (docs/sources.md, "Stroke-order data"). --build-arg WITH_KANJIVG=0 skips
# the download; /out then stays empty.
FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e AS kanjivg
ARG WITH_KANJIVG=1
RUN apk add --no-cache bash git nodejs ca-certificates
COPY scripts/fetch-kanjivg-strokes.sh scripts/prepare-kanjivg-strokes.mjs /src/scripts/
COPY plugins/data/UPSTREAM.sha256 /src/plugins/data/UPSTREAM.sha256
RUN mkdir -p /out && if [ "$WITH_KANJIVG" = "1" ]; then bash /src/scripts/fetch-kanjivg-strokes.sh /out; fi

# Vertical Japanese OCR (#152): Alpine packages no jpn_vert, so this stage
# fetches it (3.0 MB, Apache-2.0) from tessdata at the tag Alpine builds its
# other models from, pinned by commit and SHA-256 (scripts/fetch-tessdata-vert.sh).
# It follows WITH_OCR: with WITH_OCR=0 nothing is downloaded and /out stays empty.
FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e AS tessdata
ARG WITH_OCR=1
RUN apk add --no-cache curl ca-certificates
COPY scripts/fetch-tessdata-vert.sh /src/scripts/
RUN mkdir -p /out && if [ "$WITH_OCR" = "1" ]; then sh /src/scripts/fetch-tessdata-vert.sh /out; fi

# Speech engine (the natural voice): the qinqin-speech sidecar (speech-engine/, AGPL-3.0-or-later), built on the runtime's own pinned
# Alpine with Alpine's Rust 1.100.1 and checked against Alpine's ONNX Runtime 1.30 headers (onnxruntime-dev). The
# binary links no ONNX Runtime: it loads the runtime package's libonnxruntime.so.1 when it starts, and the `ort` crate
# is built without its download-binaries feature (no prebuilt library is fetched; speech-engine/tests/features.rs).
# Crates come from crates.io as Cargo.lock pins them (--locked). /out/licenses gets the sidecar's licence,
# THIRD-PARTY.md (every crate with its licence text, scripts/speech-third-party.mjs) and, in alpine/, the licence texts
# of Alpine's onnxruntime and the libraries it pulls in (Alpine's packages install none; committed in
# speech-engine/licences/alpine, utf8_range's MIT text among them; abseil-cpp's is the Apache-2.0 text; the notices of
# the code protobuf bundles also come from Alpine's own `protoc --notices`). --build-arg WITH_SPEECH=0 skips the build; /out then
# stays empty.
FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e AS speech
ARG WITH_SPEECH=1
WORKDIR /src/speech-engine
COPY speech-engine/ ./
COPY server/internal/fetchpack/licences/APACHE-2.0.txt /src/licences/APACHE-2.0.txt
RUN mkdir -p /out && if [ "$WITH_SPEECH" = "1" ]; then \
      apk add --no-cache rust cargo onnxruntime-dev \
      && { rustc --version | grep -q '^rustc 1\.100\.1 ' || { echo "expected Alpine's rustc 1.100.1, got: $(rustc --version)"; exit 1; }; } \
      && cargo build --locked --release \
      && install -D -m 0755 target/release/qinqin-speech /out/qinqin-speech \
      && { /out/qinqin-speech --version | grep -q '"ortVersion":"1\.30\.' || { echo "ONNX Runtime 1.30 did not load"; exit 1; }; } \
      && mkdir -p /out/licenses && cp LICENSE THIRD-PARTY.md /out/licenses/ \
      && cp -R licences/alpine /out/licenses/alpine \
      && cp /src/licences/APACHE-2.0.txt /out/licenses/alpine/abseil-cpp-LICENSE.txt \
      && protoc --notices > /out/licenses/alpine/protobuf-NOTICES.txt; \
    fi

# Runtime: alpine, not scratch — the compose healthcheck needs busybox wget.
FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e
# The runtime takes the Alpine security fixes released since the pinned base digest was built (#327); the
# digest itself moves through Dependabot.
RUN apk upgrade --no-cache
# Offline OCR for the journal's photo import: Tesseract 5 and the models for
# Chinese (simplified and traditional), Japanese and English. The tesseract
# package does not pull `eng`, so it is listed for Latin-script workspaces.
# All of these packages are Apache-2.0 (Leptonica, which Tesseract links, is
# BSD-2-Clause); they are credited on the Sources page through the journal
# plugin. Unpinned on purpose: apk pins break whenever the repository moves on.
# The server also runs without them, offline reading is then unavailable.
# The vertical Japanese model jpn_vert comes from the tessdata stage and goes
# into the directory tesseract reads its models from (the build fails unless
# tesseract then lists it); its licence goes to /usr/share/licenses.
# They add about 196 MB; build with --build-arg WITH_OCR=0 to leave them out.
# The stage's files are bind-mounted (BuildKit), so no layer keeps a second copy.
ARG WITH_OCR=1
RUN --mount=type=bind,from=tessdata,source=/out,target=/tmp/tessdata-vert \
    if [ "$WITH_OCR" = "1" ]; then \
      apk add --no-cache tesseract-ocr tesseract-ocr-data-eng tesseract-ocr-data-chi_sim tesseract-ocr-data-chi_tra tesseract-ocr-data-jpn \
      && dir=$(tesseract --list-langs 2>&1 | sed -n 's/^List of available languages in "\(.*\)".*/\1/p') \
      && [ -n "$dir" ] && [ -d "$dir" ] \
      && cp /tmp/tessdata-vert/jpn_vert.traineddata "$dir/" \
      && mkdir -p /usr/share/licenses/tessdata-jpn_vert && cp /tmp/tessdata-vert/LICENSE /usr/share/licenses/tessdata-jpn_vert/ \
      && tesseract --list-langs 2>&1 | grep -qx jpn_vert \
      && chmod 0711 "$(command -v tesseract)"; \
    fi
# The speech engine for the natural voice (Kokoro and Piper speech packs): Alpine's onnxruntime (MIT; with abseil-cpp,
# Apache-2.0, protobuf and re2, BSD-3-Clause; libgcc, libstdc++ and icu come with Tesseract already), Alpine's
# espeak-ng for the Piper voices' phonemes (GPL-3.0-or-later, with pcaudiolib, GPL-3.0-or-later, and alsa-lib,
# LGPL-2.1-or-later; allowed since the code is AGPL, ADR 0012; it never plays sound) and the
# qinqin-speech binary from the speech stage, where the server looks for it (QINQIN_SPEECH_ENGINE's default), with its
# licence texts in /usr/share/licenses/qinqin-speech. It is inert until an administrator installs a speech pack and
# turns the voice on: no process runs and no port opens. About 58 MB with the OCR packages (69 MB without), and about
# 20 MB more for espeak-ng and its data; CI's image scan (security.yml) covers it, since that build keeps this default.
# --build-arg WITH_SPEECH=0 leaves it out, and the natural voice is then hidden. No voice is in the image: an
# administrator fetches each pack. Unpinned packages, as with Tesseract above.
ARG WITH_SPEECH=1
RUN --mount=type=bind,from=speech,source=/out,target=/tmp/speech \
    if [ "$WITH_SPEECH" = "1" ]; then \
      apk add --no-cache onnxruntime espeak-ng \
      && install -D -m 0711 /tmp/speech/qinqin-speech /usr/libexec/qinqin/qinqin-speech \
      && mkdir -p /usr/share/licenses/qinqin-speech && cp -R /tmp/speech/licenses/. /usr/share/licenses/qinqin-speech/ \
      && /usr/libexec/qinqin/qinqin-speech --version | grep -q '"ortVersion":"1\.30\.' \
      && /usr/libexec/qinqin/qinqin-speech --version | grep -q '"espeak":"1\.52\.'; \
    fi
COPY --from=build /out/qinqin /usr/local/bin/qinqin
COPY --from=build /out/licenses /usr/share/licenses/qinqin-go
# The bundled seed packs, the committed ones from plugins/data and the remote packs from the data stage (#421)
# (CC-CEDICT, Unihan, JMdict, KANJIDIC2, the Jiten
# frequency list, the HSK 3.0 character and word level lists, the
# approximate JLPT kanji level list, the KanjiVG component index
# (kanjivg-components, CC BY-SA 3.0, about 190 KB), the UniDic pitch accents
# (unidic-pitch, BSD 3-clause, about 1.4 MB), the Chinese and
# Japanese grammar packs zh-grammar (English, with zh-grammar-de in German, zh-grammar-hr in Croatian, zh-grammar-ja in Japanese and zh-grammar-ko in Korean) and ja-grammar (English, with ja-grammar-de in German, ja-grammar-hr in Croatian, ja-grammar-zh in Chinese and ja-grammar-ko in Korean), the German grammar de-grammar-hr (Croatian) and de-grammar-en (English), the Russian grammar ru-grammar (English) and ru-grammar-de (German), the European Portuguese grammar pt-grammar (English) and pt-grammar-de (German), the Spanish grammar es-grammar (English) and es-grammar-de (German), the Malay and Lithuanian grammar ms-grammar and lt-grammar (English), the English grammar en-grammar-de (German) and en-grammar-hr (Croatian), the Italian grammar it-grammar (English) and it-grammar-de (German), the French grammar fr-grammar (English) and fr-grammar-de (German), the Korean grammar ko-grammar (English), ko-grammar-de (German), ko-grammar-hr (Croatian), ko-grammar-ja (Japanese) and ko-grammar-zh (Chinese), the courses zh-course, ja-course, ja-keigo, ja-travel, zh-travel, es-travel, de-travel, ko-travel, pt-travel, ru-travel, lt-travel, ms-travel, ja-culture, zh-culture, es-culture, de-culture, ko-culture, pt-culture, ru-culture, lt-culture, ms-culture, zh-business, de-work, pt-paperwork, ja-yakuwarigo, ja-goroawase, ru-course, de-course, pt-course, es-course, lt-course, ko-course, it-course and fr-course,
# the Latin reading fonts atkinson-hyperlegible and opendyslexic (about 540 KB), the Cyrillic fonts pt-sans,
# pt-serif and marck-script (about 740 KB, #713) and the IPA font noto-sans-ipa (about 230 KB, #739; serve installs
# all six when absent)), so a fresh stack installs them
# offline: the first administrator picks the languages in Setup and the server installs their packs
# (QINQIN_SEED_LANGUAGES decides without asking; QINQIN_AUTO_SEED=0 turns that off); a refresh after
# an image update comes from
#   docker compose exec qinqin qinqin seed
# The samples in plugins/samples (dictionaries and level packs) are not
# shipped. Packs on the
# host (plugins/data-local) are not in the image: mount them as a volume and
# name both roots, e.g. --packs /opt/qinqin/packs,/opt/qinqin/local. That is
# how the optional JLPT vocabulary pack (not bundled, licence chain
# unverified) is installed.
COPY plugins/data /opt/qinqin/packs
# The remote packs (#421), downloaded and checked in the data stage, into the same root.
COPY --from=data /out/packs /opt/qinqin/packs
# The Kanji alive audio pack, when built with WITH_AUDIO=1 (the default); an
# empty directory otherwise.
COPY --from=audio /out /opt/qinqin/audio
# The stroke-order data pack (about 13 MB). `qinqin seed` and the first-start
# auto-seed install it with the others; `serve` also installs it by itself at
# start when no strokes pack is
# installed (an upgrade from v0.3 keeps its stroke animations), unless an
# administrator uninstalled one.
COPY --from=web /out/strokes /opt/qinqin/strokes
# The pictures packs (CC BY-SA 4.0), when built with WITH_IMAGES=1 (the default).
COPY --from=images /out /opt/qinqin/images
# The Japanese stroke-order pack (CC BY-SA 3.0, about 7 MB), when built with WITH_KANJIVG=1
# (the default); its own root, after the Hanzi Writer pack.
COPY --from=kanjivg /out /opt/qinqin/kanjivg
# The server's user (#574). The container starts as root only so that the binary can hand the data directory (and
# a local backup directory and the host agent's shared directory) to this user where root still owns them, an install
# from before #574; then every command drops to it for good before it does anything else
# (server/cmd/qinqin/runas.go). A container started as another user (`user:`) is left as it is; an empty
# QINQIN_RUN_AS keeps root (rootless Docker and Podman want that: their root is the host user). /data belongs to the user already, so a new volume starts out right.
# The helpers' user: before the drop, `serve` starts a launcher as this user, which runs Tesseract and the speech
# engine for the server (server/cmd/qinqin/helper.go), so a photo or a text that exploits one lands where /data and the
# server's process are out of reach; the speech engine gets its pack's files as descriptors the server opened. The
# tesseract and qinqin-speech binaries are 0711 (above): a process running a binary its user cannot read is not
# dumpable, so one run cannot attach to another. An empty QINQIN_HELPER_AS runs the helpers as the server's user.
RUN addgroup -S -g 10001 qinqin \
    && adduser -S -D -H -u 10001 -G qinqin -h /data -s /sbin/nologin qinqin \
    && addgroup -S -g 10002 qinqin-helper \
    && adduser -S -D -H -u 10002 -G qinqin-helper -h / -s /sbin/nologin qinqin-helper \
    && mkdir -p /data && chown 10001:10001 /data && chmod 0700 /data
ENV QINQIN_RUN_AS=10001:10001 QINQIN_HELPER_AS=10002:10002
# Forwarded client addresses are not believed unless set (#424): the same default
# as docker-compose.yml, also for `docker run` and other orchestrators.
ENV QINQIN_TRUSTED_PROXIES=none
ENV QINQIN_DATA=/data QINQIN_PACKS=/opt/qinqin/packs,/opt/qinqin/audio,/opt/qinqin/strokes,/opt/qinqin/images,/opt/qinqin/kanjivg
# The languages the image was built with (DATA_LANGUAGES, DATA_MEANINGS above; empty: every language, and the first
# administrator picks them in Setup). They stand in for QINQIN_SEED_LANGUAGES and QINQIN_SEED_MEANINGS while those are
# empty (the compose file passes them empty when unset).
ARG DATA_LANGUAGES=
ARG DATA_MEANINGS=
ENV QINQIN_DATA_LANGUAGES=$DATA_LANGUAGES QINQIN_DATA_MEANINGS=$DATA_MEANINGS
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["qinqin"]
CMD ["serve"]
