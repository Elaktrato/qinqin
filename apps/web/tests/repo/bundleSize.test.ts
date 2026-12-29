// Stroke-order data is a package served by the server (/hanzi/...), not part of
// the web bundle (v0.4.0 prep, item 5). These checks keep it out.
import { catalogueFiles, incompleteLanguages } from '../../scripts/sw-catalogues.mjs';
import { existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, statSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { basename, join } from 'node:path';
import { describe, expect, it } from 'vitest';

const web = join(__dirname, '..', '..');
const pkg = JSON.parse(readFileSync(join(web, 'package.json'), 'utf8')) as {
	scripts: Record<string, string>;
	dependencies: Record<string, string>;
	devDependencies: Record<string, string>;
};

describe('stroke data is not bundled', () => {
	it('static/hanzi does not exist and no script writes it', () => {
		expect(existsSync(join(web, 'static', 'hanzi'))).toBe(false);
		expect(existsSync(join(web, 'scripts', 'prepare-hanzi-data.mjs'))).toBe(false);
		for (const [name, cmd] of Object.entries(pkg.scripts)) expect(cmd, name).not.toMatch(/hanzi/);
		expect(pkg.scripts.predev).toBeUndefined();
		expect(pkg.scripts.prebuild).toBeUndefined();
	});
	it('hanzi-writer-data is a dev dependency only (the stroke index test reads it)', () => {
		expect(pkg.dependencies['hanzi-writer-data']).toBeUndefined();
		expect(pkg.devDependencies['hanzi-writer-data']).toBeDefined();
	});
	it('the vite config (which holds the SvelteKit options since Kit 3) knows no per-character assets', () => {
		expect(existsSync(join(web, 'svelte.config.js'))).toBe(false);
		expect(readFileSync(join(web, 'vite.config.ts'), 'utf8')).not.toMatch(/hanzi\//);
		expect(readFileSync(join(web, 'vite.config.ts'), 'utf8')).toContain("'/hanzi': 'http://127.0.0.1:8080'");
	});
	// Runs over the output of `npm run build` (skipped when there is none).
	const build = join(web, 'build');
	// The precompressed copies (name.br and name.gz beside name, written by precompress in vite.config.ts) are not
	// counted: they are what is sent, not more to ship. A .br or .gz file with no file of its stem beside it counts.
	it.skipIf(!existsSync(build))('the build output has no hanzi directory and stays small', () => {
		expect(existsSync(join(build, 'hanzi'))).toBe(false);
		const isCopy = (dir: string, name: string): boolean => {
			const stem = name.replace(/\.(br|gz)$/, '');
			return stem !== name && stem !== '' && existsSync(join(dir, stem)) && statSync(join(dir, stem)).isFile();
		};
		const size = (dir: string): number =>
			readdirSync(dir, { withFileTypes: true }).reduce(
				(n, e) =>
					n +
					(e.isDirectory()
						? size(join(dir, e.name))
						: isCopy(dir, e.name)
							? 0
							: statSync(join(dir, e.name)).size),
				0
			);
		// 24 MiB since the French, Italian, Portuguese and Russian interface: each interface language is its own
		// catalogue chunk of 0.8 to 1.1 MB, loaded only by a person who uses that language, and the four together took
		// the build just past 20 MiB.
		expect(size(build)).toBeLessThan(24 * 1024 * 1024);
	});
	// The Go server sends these copies when the browser accepts them (server/internal/webdist/files.go).
	it.skipIf(!existsSync(build))('the entry document, the worker and the scripts have br and gz copies', () => {
		const immutable = join(build, '_app', 'immutable', 'entry');
		const entry = readdirSync(immutable).find((n) => n.endsWith('.js'));
		for (const name of ['index.html', 'service-worker.js', join('_app', 'immutable', 'entry', entry ?? 'none')]) {
			expect(existsSync(join(build, `${name}.br`)), `${name}.br`).toBe(true);
			expect(existsSync(join(build, `${name}.gz`)), `${name}.gz`).toBe(true);
		}
	});
	// go:embed rejects some non-Latin file names, so no built file may be named after source text. SvelteKit names
	// the assets itself ([name].[hash]; a Vite assetFileNames is overridden), so this checks the output (#428).
	it.skipIf(!existsSync(build))('every built file name is printable ASCII', () => {
		const names = (dir: string): string[] =>
			readdirSync(dir, { withFileTypes: true }).flatMap((e) =>
				e.isDirectory() ? [e.name, ...names(join(dir, e.name))] : [e.name]
			);
		expect(names(build).filter((n) => !/^[\x21-\x7e]+$/.test(n))).toEqual([]);
	});
});

describe('interface languages', () => {
	// English is a lazy chunk like every other language (#592): its texts are in exactly one script, which only a dynamic
	// import() reaches.
	const build = join(web, 'build');
	it.skipIf(!existsSync(build))('the English catalogue is one lazy chunk, outside the first load', () => {
		const english = JSON.parse(readFileSync(join(web, 'src', 'lib', 'i18n', 'messages', 'en', 'app.json'), 'utf8'))[
			'app.maintenance.updating'
		] as string;
		const scripts = (dir: string): string[] =>
			readdirSync(dir, { withFileTypes: true }).flatMap((e) =>
				e.isDirectory() ? scripts(join(dir, e.name)) : e.name.endsWith('.js') ? [join(dir, e.name)] : []
			);
		const holding = scripts(join(build, '_app', 'immutable')).filter((f) =>
			readFileSync(f, 'utf8').includes(english)
		);
		expect(holding).toHaveLength(1);
		expect(holding[0]).toContain(join('_app', 'immutable', 'chunks'));
		// A static import would make the bundler move English into a chunk the first load imports, still one file: so
		// every script that names the English chunk names it only in a dynamic import().
		const name = basename(holding[0]);
		const count = (text: string, part: string): number => text.split(part).length - 1;
		for (const f of scripts(join(build, '_app', 'immutable'))) {
			const text = readFileSync(f, 'utf8');
			expect(count(text, name), f).toBe(count(text, `import(\`./${name}\`)`));
		}
	});
});

describe('the service worker knows each catalogue chunk', () => {
	// The worker precaches only the catalogues of the languages a device uses (lib/pwa/sw/shellLanguages.ts), so its
	// build carries the chunk of each language (scripts/sw-catalogues.mjs); an empty map would precache them all.
	const build = join(web, 'build');
	it.skipIf(!existsSync(build))('names the chunk of every language', () => {
		const worker = readFileSync(join(build, 'service-worker.js'), 'utf8');
		const manifest = JSON.parse(
			readFileSync(join(web, '.svelte-kit', 'output', 'client', '.vite', 'manifest.json'), 'utf8')
		) as Record<string, { file?: string }>;
		const files = catalogueFiles(manifest);
		const langs = readdirSync(join(web, 'src', 'lib', 'i18n', 'messages')).filter((d) => d !== 'notes');
		expect(Object.keys(files).sort()).toEqual(langs.sort());
		for (const [lang, file] of Object.entries(files)) {
			expect(existsSync(join(build, file)), lang).toBe(true);
			// The map entry itself (`de:"/_app/…"`; a tag with a hyphen is a quoted key, `"zh-Hans":"/_app/…"`), not only
			// the path, which the precache list names anyway.
			const keys = [lang, `"${lang}"`];
			expect(
				keys.some((k) => worker.includes(`${k}:\`${file}\``) || worker.includes(`${k}:"${file}"`)),
				lang
			).toBe(true);
		}
	});
});

describe('incompleteLanguages', () => {
	it('names the languages whose catalogue lacks English keys', () => {
		const dir = mkdtempSync(join(tmpdir(), 'catalogues-'));
		for (const [lang, keys] of Object.entries({ en: ['a', 'b'], de: ['a', 'b'], ja: ['a'] })) {
			mkdirSync(join(dir, lang));
			writeFileSync(join(dir, lang, 'x.json'), JSON.stringify(Object.fromEntries(keys.map((k) => [k, k]))));
		}
		expect(incompleteLanguages(['en', 'de', 'ja'], dir)).toEqual(['ja']);
	});
});
