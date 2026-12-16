#!/usr/bin/env node
// Builds the browser add-on (#58) from apps/extension and the web code it imports, with apps/web's own toolchain
// (Vite and the Svelte plugin from apps/web/node_modules: run `npm --prefix apps/web ci` first). Writes, under the
// output directory (default apps/extension/dist):
//
//   chromium/ and firefox/        the unpacked add-on (load these with "Load unpacked" / "Load Temporary Add-on")
//   qinqin-addon-chromium-<v>.zip and qinqin-addon-firefox-<v>.zip
//   SHA256SUMS                    sha256sum format, one line per zip
//
// The zips are deterministic (sorted entries, fixed timestamps, deflated by Node's zlib): one commit built with one
// toolchain gives byte-identical zips.
// Usage: node scripts/build-extension.mjs [--out DIR] [--version X.Y.Z[-pre]]
// The version defaults to apps/web/package.json's. A pre-release (0.9.0-rc.1) keeps its numbers in the manifest's
// `version` (browsers take numbers only) and the whole in `version_name` and the zip names.

import { createHash } from 'node:crypto';
import {
	cpSync,
	existsSync,
	lstatSync,
	mkdirSync,
	readFileSync,
	readdirSync,
	rmSync,
	statSync,
	symlinkSync,
	writeFileSync
} from 'node:fs';
import { createRequire } from 'node:module';
import { dirname, join, relative, resolve, sep } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { constants, crc32, deflateRawSync } from 'node:zlib';
import { cataloguePlugin } from '../apps/web/scripts/catalogue.mjs';

const here = dirname(fileURLToPath(import.meta.url));
export const repoRoot = resolve(here, '..');
const extRoot = join(repoRoot, 'apps', 'extension');
const webRoot = join(repoRoot, 'apps', 'web');

export const BROWSERS = ['chromium', 'firefox'];

/** manifestVersion: the numbers of a release version (`0.9.0-rc.1` → `0.9.0`), the form a manifest's `version` takes. */
export function manifestVersion(version) {
	const m = /^(\d+\.\d+\.\d+)(-[0-9A-Za-z.-]+)?$/.exec(version);
	if (!m) throw new Error(`a release version is MAJOR.MINOR.PATCH[-pre], not ${version}`);
	return m[1];
}

/**
 * manifestFor turns the template (apps/extension/manifest.json: shared members plus a `chromium` and a `firefox`
 * member) into one browser's manifest with the given release version.
 */
export function manifestFor(template, browser, version) {
	if (!BROWSERS.includes(browser)) throw new Error(`unknown browser ${browser}`);
	const numbers = manifestVersion(version);
	const { chromium, firefox, ...shared } = template;
	return {
		...shared,
		version: numbers,
		...(numbers === version ? {} : { version_name: version }),
		...(browser === 'chromium' ? chromium : firefox)
	};
}

/** chromiumId: the extension id Chromium derives from a manifest `key` (base64 SPKI): sha256, first 16 bytes, a-p. */
export function chromiumId(key) {
	const hex = createHash('sha256').update(Buffer.from(key, 'base64')).digest('hex').slice(0, 32);
	return [...hex].map((c) => String.fromCharCode(97 + parseInt(c, 16))).join('');
}

// 1980-01-01 00:00 in DOS time: the earliest a zip can say, the same for every build.
const DOS_TIME = 0;
const DOS_DATE = (0 << 9) | (1 << 5) | 1;

/**
 * zipFiles writes a zip of `files` ([{name, data}], names with '/'): entries sorted by name, the fixed DOS time above,
 * each deflated (level 9) unless that would not make it smaller (then stored).
 */
export function zipFiles(files) {
	const sorted = [...files].sort((a, b) => (a.name < b.name ? -1 : a.name > b.name ? 1 : 0));
	const locals = [];
	const centrals = [];
	let offset = 0;
	for (const { name, data } of sorted) {
		const nameBytes = Buffer.from(name, 'utf8');
		const crc = crc32(data) >>> 0;
		const deflated = deflateRawSync(data, { level: constants.Z_BEST_COMPRESSION });
		const method = deflated.length < data.length ? 8 : 0;
		const body = method === 8 ? deflated : data;
		const local = Buffer.alloc(30);
		local.writeUInt32LE(0x04034b50, 0);
		local.writeUInt16LE(20, 4); // version needed
		local.writeUInt16LE(0x0800, 6); // UTF-8 names
		local.writeUInt16LE(method, 8);
		local.writeUInt16LE(DOS_TIME, 10);
		local.writeUInt16LE(DOS_DATE, 12);
		local.writeUInt32LE(crc, 14);
		local.writeUInt32LE(body.length, 18);
		local.writeUInt32LE(data.length, 22);
		local.writeUInt16LE(nameBytes.length, 26);
		local.writeUInt16LE(0, 28);
		locals.push(local, nameBytes, body);
		const central = Buffer.alloc(46);
		central.writeUInt32LE(0x02014b50, 0);
		central.writeUInt16LE(20, 4); // made by
		central.writeUInt16LE(20, 6);
		central.writeUInt16LE(0x0800, 8);
		central.writeUInt16LE(method, 10);
		central.writeUInt16LE(DOS_TIME, 12);
		central.writeUInt16LE(DOS_DATE, 14);
		central.writeUInt32LE(crc, 16);
		central.writeUInt32LE(body.length, 20);
		central.writeUInt32LE(data.length, 24);
		central.writeUInt16LE(nameBytes.length, 28);
		central.writeUInt32LE(offset, 42);
		centrals.push(central, nameBytes);
		offset += 30 + nameBytes.length + body.length;
	}
	const centralSize = centrals.reduce((n, b) => n + b.length, 0);
	const end = Buffer.alloc(22);
	end.writeUInt32LE(0x06054b50, 0);
	end.writeUInt16LE(sorted.length, 8);
	end.writeUInt16LE(sorted.length, 10);
	end.writeUInt32LE(centralSize, 12);
	end.writeUInt32LE(offset, 16);
	return Buffer.concat([...locals, ...centrals, end]);
}

/** filesOf: every file under `dir` as {name (relative, '/'), data}. */
export function filesOf(dir) {
	const out = [];
	const walk = (d) => {
		for (const name of readdirSync(d).sort()) {
			const p = join(d, name);
			if (statSync(p).isDirectory()) walk(p);
			else out.push({ name: relative(dir, p).split(sep).join('/'), data: readFileSync(p) });
		}
	};
	walk(dir);
	return out;
}

function sha256(data) {
	return createHash('sha256').update(data).digest('hex');
}

/** The Vite and Svelte plugin of apps/web (the add-on has no toolchain of its own). */
async function webToolchain() {
	const require = createRequire(join(webRoot, 'package.json'));
	let vitePath;
	let sveltePath;
	try {
		vitePath = require.resolve('vite');
		sveltePath = require.resolve('@sveltejs/vite-plugin-svelte');
	} catch {
		throw new Error('apps/web/node_modules is missing: run `npm --prefix apps/web ci` first');
	}
	// Bare imports resolve from Vite's root (the Svelte plugin dedupes `svelte` there): apps/extension/node_modules
	// is a link to apps/web/node_modules (git-ignored), so both trees resolve the same packages.
	const link = join(extRoot, 'node_modules');
	let linked = false;
	try {
		linked = lstatSync(link).isSymbolicLink();
	} catch {
		symlinkSync(join('..', 'web', 'node_modules'), link, 'dir');
		linked = true;
	}
	if (!linked) throw new Error(`${link} exists and is not a link to apps/web/node_modules`);
	const vite = await import(pathToFileURL(vitePath).href);
	const { svelte } = await import(pathToFileURL(sveltePath).href);
	return { vite, svelte };
}

function common(svelte) {
	return {
		configFile: false,
		root: extRoot,
		base: './',
		logLevel: 'warn',
		mode: 'production',
		resolve: {
			alias: {
				// The add-on's own files have no package.json with the `#lib` subpath import of apps/web.
				'#lib': join(webRoot, 'src', 'lib'),
				// The web modules the pages bundle may import SvelteKit's; the add-on has no routes (src/kit/).
				'$app/navigation': join(extRoot, 'src', 'kit', 'navigation.ts'),
				'$app/state': join(extRoot, 'src', 'kit', 'state.ts')
			}
		},
		// The catalogues as one object each, with the count of English keys they lack (#592), as in the web build.
		plugins: [cataloguePlugin(), svelte({ configFile: false })],
		server: { fs: { allow: [repoRoot] } }
	};
}

/**
 * The add-on's public entry point (#406, lib/features/reader/addon/index.ts): only re-exports, so it is marked free of
 * side effects and each script and page takes only the modules behind the names it imports (the content script never
 * bundles the popup's components).
 */
export const ADDON_ENTRY = join(webRoot, 'src', 'lib', 'features', 'reader', 'addon', 'index.ts');
// The catalogues are plain data (one object literal each, cataloguePlugin), so they are free of side effects too: the
// eager English import of lib/i18n/index.ts, unused in a build, is dropped and English stays a lazy chunk (#592).
const MESSAGES = join(webRoot, 'src', 'lib', 'i18n', 'messages') + sep;
const treeshake = { moduleSideEffects: (id) => resolve(id) !== ADDON_ENTRY && !resolve(id).startsWith(MESSAGES) };

/** The names a build writes under its output directory (and nothing else is removed there). */
const OUTPUTS = /^(chromium|firefox|\.stage|SHA256SUMS|qinqin-addon-(chromium|firefox)-.+\.zip)$/;

/**
 * clearOutputs removes what an earlier build wrote under `out` (OUTPUTS) and keeps everything else, so a mistyped
 * --out deletes nothing of its own. The repository root and the folders above it are refused outright.
 */
export function clearOutputs(out) {
	const dir = resolve(out);
	const rel = relative(dir, repoRoot);
	if (rel === '' || !rel.startsWith('..'))
		throw new Error(`refusing --out ${dir}: it is the repository or a folder above it`);
	if (!existsSync(dir)) return;
	for (const name of readdirSync(dir)) {
		if (OUTPUTS.test(name)) rmSync(join(dir, name), { recursive: true, force: true });
	}
}

/** build runs the Vite builds and writes the per-browser folders, the zips and SHA256SUMS. Returns their paths. */
export async function build({ out = join(extRoot, 'dist'), version } = {}) {
	const v = version ?? JSON.parse(readFileSync(join(webRoot, 'package.json'), 'utf8')).version;
	const template = JSON.parse(readFileSync(join(extRoot, 'manifest.json'), 'utf8'));
	const { vite, svelte } = await webToolchain();
	const stage = join(out, '.stage');
	clearOutputs(out);
	mkdirSync(stage, { recursive: true });
	// The frame, options and toolbar panel pages (ES modules, hashed assets under assets/).
	await vite.build({
		...common(svelte),
		build: {
			outDir: stage,
			emptyOutDir: false,
			target: 'es2022',
			modulePreload: false,
			rolldownOptions: {
				input: {
					frame: join(extRoot, 'frame.html'),
					options: join(extRoot, 'options.html'),
					popup: join(extRoot, 'popup.html')
				},
				treeshake,
				output: {
					assetFileNames: 'assets/[hash][extname]',
					chunkFileNames: 'assets/[hash].js',
					entryFileNames: 'assets/[name]-[hash].js'
				}
			}
		}
	});
	// The content script and the background: one classic script each (a content script cannot be a module, and
	// Firefox's background scripts are classic too), no CSS.
	for (const name of ['content', 'background']) {
		await vite.build({
			...common(svelte),
			build: {
				outDir: stage,
				emptyOutDir: false,
				target: 'es2022',
				cssCodeSplit: false,
				lib: {
					entry: join(extRoot, 'src', `${name}.ts`),
					formats: ['iife'],
					name: 'qinqinAddon',
					fileName: () => `${name}.js`
				},
				// An IIFE library build is one chunk (Vite 8 sets rolldown's codeSplitting: false for it).
				rolldownOptions: { treeshake }
			}
		});
	}
	cpSync(join(webRoot, 'static', 'icons', 'icon-192.png'), join(stage, 'icon-192.png'));
	cpSync(join(webRoot, 'static', 'QINQIN-LICENSE.TXT'), join(stage, 'LICENSE.txt'));
	// The notices the web app ships (its font, icons and libraries; the bundle carries some of them): all of them.
	mkdirSync(join(stage, 'licenses'));
	for (const name of readdirSync(join(webRoot, 'static'))
		.filter((n) => n.endsWith('.TXT'))
		.sort()) {
		cpSync(join(webRoot, 'static', name), join(stage, 'licenses', name));
	}
	const sums = [];
	const results = {};
	for (const browser of BROWSERS) {
		const dir = join(out, browser);
		cpSync(stage, dir, { recursive: true });
		writeFileSync(join(dir, 'manifest.json'), `${JSON.stringify(manifestFor(template, browser, v), null, '\t')}\n`);
		const zipName = `qinqin-addon-${browser}-${v}.zip`;
		const zip = zipFiles(filesOf(dir));
		writeFileSync(join(out, zipName), zip);
		sums.push(`${sha256(zip)}  ${zipName}`);
		results[browser] = { dir, zip: join(out, zipName) };
	}
	rmSync(stage, { recursive: true, force: true });
	writeFileSync(join(out, 'SHA256SUMS'), `${sums.join('\n')}\n`);
	return { out, version: v, ...results, id: chromiumId(template.chromium.key) };
}

function args(argv) {
	const opts = {};
	for (let i = 0; i < argv.length; i++) {
		if (argv[i] === '--out') opts.out = resolve(argv[++i]);
		else if (argv[i] === '--version') opts.version = argv[++i];
		else throw new Error(`unknown argument ${argv[i]}`);
	}
	return opts;
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
	const done = await build(args(process.argv.slice(2)));
	if (!existsSync(done.chromium.zip)) throw new Error('no zip written');
	console.log(`add-on ${done.version} (Chromium id ${done.id}) in ${done.out}`);
}
