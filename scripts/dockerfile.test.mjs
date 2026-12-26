// Every path the Dockerfile copies from the build context exists in the repository, so a
// removed or moved folder fails here on every branch instead of only in the image job on
// main (v0.6.0: the plugin manifests #199 removed were still copied):
// node --test scripts/dockerfile.test.mjs
import assert from 'node:assert/strict';
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');

/**
 * contextSources lists the build-context sources of every COPY and ADD in a Dockerfile.
 * Copies from another stage (--from=) and URLs are skipped; the last argument is the
 * destination. Continuation lines and comments are handled; JSON (exec) form is read too.
 */
export function contextSources(dockerfile) {
	const lines = dockerfile.replace(/\\\r?\n/g, ' ').split(/\r?\n/);
	const out = [];
	for (const raw of lines) {
		const line = raw.trim();
		const m = /^(COPY|ADD)\s+(.*)$/i.exec(line);
		if (!m) continue;
		let args;
		const rest = m[2].trim();
		const flags = [];
		let body = rest;
		while (body.startsWith('--')) {
			const sp = body.search(/\s/);
			flags.push(body.slice(0, sp));
			body = body.slice(sp).trim();
		}
		if (flags.some((f) => f.startsWith('--from='))) continue;
		if (body.startsWith('[')) args = JSON.parse(body);
		else args = body.split(/\s+/);
		for (const src of args.slice(0, -1)) {
			if (/^https?:\/\//.test(src)) continue;
			out.push(src);
		}
	}
	return out;
}

test('contextSources reads sources, skipping stage copies, URLs and the destination', () => {
	const df = [
		'FROM node AS web',
		'COPY apps/web/package.json apps/web/package-lock.json ./',
		'COPY --from=web /src/build ./dist',
		'COPY --chown=1:1 a \\',
		'  b /dest/',
		'ADD https://example.org/x.tgz /x',
		'COPY ["c d", "/e"]',
		'# COPY commented/out /nowhere'
	].join('\n');
	assert.deepEqual(contextSources(df), ['apps/web/package.json', 'apps/web/package-lock.json', 'a', 'b', 'c d']);
});

test('every Dockerfile COPY source exists in the repository', () => {
	const sources = contextSources(readFileSync(join(root, 'Dockerfile'), 'utf8'));
	assert.ok(sources.length > 0, 'the Dockerfile copies something');
	const missing = sources.filter((s) => !existsSync(join(root, s)));
	assert.deepEqual(missing, [], `Dockerfile COPY sources missing from the repository: ${missing.join(', ')}`);
});

test('the image takes its build metadata from build args (#154)', () => {
	const df = readFileSync(join(root, 'Dockerfile'), 'utf8');
	for (const [arg, def] of [['VERSION', 'dev'], ['COMMIT', ''], ['BUILD_DATE', '']]) {
		assert.match(df, new RegExp(`^ARG ${arg}=${def}$`, 'm'), `ARG ${arg}=${def}`);
	}
	for (const [flag, arg] of [['version', 'VERSION'], ['commit', 'COMMIT'], ['buildDate', 'BUILD_DATE']]) {
		assert.ok(df.includes(`-X 'main.${flag}=\${${arg}}'`), `ldflags set main.${flag}`);
	}
	const wf = readFileSync(join(root, '.github/workflows/build.yml'), 'utf8');
	assert.match(wf, /VERSION=\$\{\{ steps\.build\.outputs\.version \}\}/);
	assert.match(wf, /COMMIT=\$\{\{ github\.sha \}\}/);
	assert.match(wf, /BUILD_DATE=\$\{\{ steps\.build\.outputs\.date \}\}/);
	// A build that is not a tag reports "dev".
	assert.match(wf, /version=dev\n\s+case "\$REF" in refs\/tags\/v\*\) version="\$\{REF_NAME#v\}"/);
	// ...and a v* tag that is not semver fails the job instead of reporting dev.
	assert.match(wf, /is not semver/);
});

// The pictures are CC BY-SA 4.0 and stay separate packs (#216): built in their own stage,
// copied into the runtime image as data, never into the Go build (go:embed) or the web build.
test('the pictures stay out of the binary and the web build (#216)', () => {
	const df = readFileSync(join(root, 'Dockerfile'), 'utf8');
	const stage = (name) => {
		const parts = df.split(/^FROM /m).filter((p) => new RegExp(`^\\S+ AS ${name}\\b`).test(p));
		assert.equal(parts.length, 1, `stage ${name} exists`);
		return parts[0];
	};
	assert.match(stage('images'), /prepare-images-pack\.mjs/);
	for (const name of ['web', 'build']) assert.doesNotMatch(stage(name), /images|openmoji|mulberry/i, `the ${name} stage takes no pictures`);
	assert.match(df, /^COPY --from=images \/out \/opt\/qinqin\/images$/m);
	assert.match(df, /QINQIN_PACKS=[^\n]*\/opt\/qinqin\/images/);
	// no Go source embeds a picture or the images directory
	const goSources = readdirSync(join(root, 'server'), { recursive: true }).filter((f) => String(f).endsWith('.go') && !String(f).endsWith('_test.go'));
	const embeds = goSources.flatMap((f) =>
		readFileSync(join(root, 'server', String(f)), 'utf8')
			.split('\n')
			.filter((l) => /^\s*\/\/go:embed/.test(l) && /svg|image|openmoji|mulberry/i.test(l))
	);
	assert.deepEqual(embeds, [], 'no go:embed of a picture');
});

// Vertical Japanese OCR (#152): jpn_vert is fetched in its own stage, pinned, follows WITH_OCR
// (3.0 MB, under the owner's 20 MB line for a build argument of its own) and must be listed by
// tesseract in the runtime image.
test('the image installs the vertical Japanese model with the OCR (#152)', () => {
	const df = readFileSync(join(root, 'Dockerfile'), 'utf8');
	const parts = df.split(/^FROM /m).filter((p) => /^\S+ AS tessdata\b/.test(p));
	assert.equal(parts.length, 1, 'stage tessdata exists');
	assert.match(parts[0], /^ARG WITH_OCR=1$/m);
	assert.match(parts[0], /if \[ "\$WITH_OCR" = "1" \]; then sh \/src\/scripts\/fetch-tessdata-vert\.sh \/out; fi/);
	assert.match(df, /--mount=type=bind,from=tessdata,source=\/out,target=\/tmp\/tessdata-vert/);
	assert.match(df, /tesseract --list-langs 2>&1 \| grep -qx jpn_vert/);
	assert.doesNotMatch(df, /ARG WITH_OCR_VERT/, 'no build argument of its own under 20 MB');
	const script = readFileSync(join(root, 'scripts/fetch-tessdata-vert.sh'), 'utf8');
	assert.match(script, /COMMIT=\$\{TESSDATA_COMMIT:-[0-9a-f]{40}\}/);
	assert.match(script, /VERT_SHA256=\$\{TESSDATA_VERT_SHA256:-[0-9a-f]{64}\}/);
	assert.match(script, /LICENSE_SHA256=\$\{TESSDATA_LICENSE_SHA256:-[0-9a-f]{64}\}/);
	const wf = readFileSync(join(root, '.github/workflows/build.yml'), 'utf8');
	assert.match(wf, /apt-get install -y tesseract-ocr tesseract-ocr-jpn tesseract-ocr-jpn-vert tesseract-ocr-chi-sim tesseract-ocr-chi-tra/);
});

// The image carries the licence texts of the Go modules in the binary: go-licenses, installed by
// exact version (the security workflow's), saves them in the build stage, and the runtime stage
// copies them to /usr/share/licenses/qinqin-go with the Go standard library's licence.
test('the image ships the Go dependency licence texts', () => {
	const df = readFileSync(join(root, 'Dockerfile'), 'utf8');
	const build = df.split(/^FROM /m).filter((p) => /^\S+ AS build\b/.test(p));
	assert.equal(build.length, 1, 'stage build exists');
	const pin = /^ARG GO_LICENSES_VERSION=(v\d+\.\d+\.\d+)$/m.exec(build[0]);
	assert.ok(pin, 'go-licenses pinned to an exact version');
	const wf = readFileSync(join(root, '.github/workflows/security.yml'), 'utf8');
	assert.equal(/GO_LICENSES_VERSION: (\S+)/.exec(wf)?.[1], pin[1], 'the same version as the security workflow');
	assert.match(build[0], /go install "github\.com\/google\/go-licenses\/v2@\$\{GO_LICENSES_VERSION\}"/);
	assert.match(build[0], /go-licenses save \.\/cmd\/qinqin --ignore qinqin --save_path \/out\/licenses/);
	assert.match(build[0], /cp "\$\(go env GOROOT\)\/LICENSE" \/out\/licenses\/std\/LICENSE/);
	assert.match(df, /^COPY --from=build \/out\/licenses \/usr\/share\/licenses\/qinqin-go$/m);
	assert.match(readFileSync(join(root, 'LICENSING.md'), 'utf8'), /\/usr\/share\/licenses\/qinqin-go\//);
});

// The natural voice's speech engine (Kokoro and Piper speech packs): the qinqin-speech sidecar, built in its own stage on the
// runtime's pinned Alpine with Alpine's Rust (no rust:* image; owner, option a), from Cargo.lock, and installed with
// Alpine's onnxruntime where the server looks for it. WITH_SPEECH is on by default, gated by CI's image scan, which
// must build with the default. The Go build stays pure Go, the ort crate never downloads a prebuilt library, and no
// speech pack goes into the image.
test('the image builds the speech engine in its own stage and installs it with WITH_SPEECH (Kokoro)', () => {
	const df = readFileSync(join(root, 'Dockerfile'), 'utf8');
	const stages = df.split(/^FROM /m).slice(1);
	const speech = stages.filter((p) => /^\S+ AS speech\b/.test(p));
	assert.equal(speech.length, 1, 'stage speech exists');
	const runtime = stages.at(-1);
	const base = (p) => p.split(/\s/)[0];
	assert.match(base(runtime), /^alpine:3\.25@sha256:[0-9a-f]{64}$/);
	assert.equal(base(speech[0]), base(runtime), 'the speech stage uses the runtime base, pinned by the same digest');
	assert.doesNotMatch(df, /^FROM rust:/m, 'no rust image');
	assert.match(speech[0], /^ARG WITH_SPEECH=1$/m);
	assert.match(speech[0], /apk add --no-cache rust cargo onnxruntime-dev/);
	assert.match(speech[0], /rustc --version \| grep -q '\^rustc 1\\\.100\\\.1 '/);
	assert.match(speech[0], /cargo build --locked --release/);
	assert.doesNotMatch(df, /cargo (build|install|fetch)(?![^\n]*--locked)/, 'every cargo build is --locked');
	assert.match(speech[0], /"ortVersion":"1\\\.30\\\./);
	assert.match(speech[0], /cp LICENSE THIRD-PARTY\.md \/out\/licenses\//);
	assert.match(speech[0], /cp -R licences\/alpine \/out\/licenses\/alpine/);
	assert.match(speech[0], /cp \/src\/licences\/APACHE-2\.0\.txt \/out\/licenses\/alpine\/abseil-cpp-LICENSE\.txt/);
	assert.match(speech[0], /protoc --notices > \/out\/licenses\/alpine\/protobuf-NOTICES\.txt/);
	// The runtime installs onnxruntime and the binary only with WITH_SPEECH=1, from a bind mount (no layer keeps a copy).
	assert.match(runtime, /^ARG WITH_SPEECH=1$/m);
	const install = /RUN --mount=type=bind,from=speech,source=\/out,target=\/tmp\/speech \\\n\s+if \[ "\$WITH_SPEECH" = "1" \]; then \\\n([\s\S]*?)\n\s+fi\n/.exec(runtime);
	assert.ok(install, 'the speech install is conditional on WITH_SPEECH');
	assert.match(install[1], /apk add --no-cache onnxruntime espeak-ng \\/);
	assert.match(install[1], /grep -q '"espeak":"1\\\.52\\\.'/, 'the image checks that the engine loads espeak-ng');
	// 0711: it runs as the helpers' user (#622), and an unreadable binary keeps one run from attaching to another.
	assert.match(install[1], /install -D -m 0711 \/tmp\/speech\/qinqin-speech \/usr\/libexec\/qinqin\/qinqin-speech/);
	assert.match(install[1], /cp -R \/tmp\/speech\/licenses\/\. \/usr\/share\/licenses\/qinqin-speech\//);
	const outside = runtime.replace(install[0], '').replace(/^#.*\n/gm, '');
	assert.doesNotMatch(outside, /onnxruntime|espeak|qinqin-speech/, 'nothing of the engine outside the WITH_SPEECH branch');
	// The server's default engine path is where the image installs it.
	const config = readFileSync(join(root, 'server/internal/config/speech.go'), 'utf8');
	assert.match(config, /DefaultSpeechEngine\s+= "\/usr\/libexec\/qinqin\/qinqin-speech"/);
	// The Go build stays static and pure Go.
	const build = stages.filter((p) => /^\S+ AS build\b/.test(p));
	assert.match(build[0], /RUN CGO_ENABLED=0 go build/);
	assert.doesNotMatch(build[0], /onnxruntime|speech/);
	// ort without download-binaries: never named in the Dockerfile, and the crate turns its default features off.
	const code = (text) => text.replace(/^\s*#.*$/gm, '');
	assert.doesNotMatch(code(df), /download-binaries/);
	const cargo = code(readFileSync(join(root, 'speech-engine/Cargo.toml'), 'utf8'));
	assert.match(cargo, /^ort = \{[^\n}]*default-features = false[^\n}]*\}/m);
	assert.doesNotMatch(cargo, /download-binaries/);
	// No speech pack (models, voices, the dictionary) and no build output reaches the image.
	assert.doesNotMatch(code(df), /data-speech/);
	const ignore = readFileSync(join(root, '.dockerignore'), 'utf8').split('\n');
	for (const p of ['plugins/data-speech', 'speech-engine/target']) assert.ok(ignore.includes(p), `.dockerignore lists ${p}`);
	const gitignore = readFileSync(join(root, '.gitignore'), 'utf8').split('\n');
	for (const p of ['/plugins/data-speech/', '/speech-engine/target/']) assert.ok(gitignore.includes(p), `.gitignore lists ${p}`);
	// CI's image scan builds with the default, so it scans the engine (open question 2's gate).
	const sec = readFileSync(join(root, '.github/workflows/security.yml'), 'utf8');
	const scanBuild = /- name: Build the image \(software only\)\n\s+run: >-\n([\s\S]*?)-t qinqin:scan \./.exec(sec);
	assert.ok(scanBuild, 'security.yml builds the image it scans');
	assert.doesNotMatch(scanBuild[1], /WITH_SPEECH/, 'the scanned image keeps the WITH_SPEECH default');
});

// #574: the image starts as root only to hand old data to its own user, and the binary drops to that user
// (server/cmd/qinqin/runas.go). The user, its uid and QINQIN_RUN_AS must agree, and /data must belong to it so a
// new volume starts out right.
test('the image names an unprivileged user the server drops to, and /data belongs to it', () => {
	const df = readFileSync(join(root, 'Dockerfile'), 'utf8');
	assert.match(df, /addgroup -S -g 10001 qinqin/);
	assert.match(df, /adduser -S -D -H -u 10001 -G qinqin /);
	assert.match(df, /chown 10001:10001 \/data && chmod 0700 \/data/);
	assert.match(df, /^ENV QINQIN_RUN_AS=10001:10001 QINQIN_HELPER_AS=10002:10002$/m);
	// The helpers' user (Tesseract, the speech engine), apart from the server's and without /data.
	assert.match(df, /addgroup -S -g 10002 qinqin-helper/);
	assert.match(df, /adduser -S -D -H -u 10002 -G qinqin-helper -h \/ /);
	assert.match(df, /chmod 0711 "\$\(command -v tesseract\)"/, 'an unreadable binary keeps one run from attaching to another');
	assert.doesNotMatch(df, /^USER /m, 'a USER would start the container without the root it needs to hand old data over');
	const env = /ENV QINQIN_RUN_AS=.*\n(?:.*\n)*?VOLUME \/data/.exec(df);
	assert.ok(env, 'QINQIN_RUN_AS is set before the volume is declared');
});
