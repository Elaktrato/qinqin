// The interface catalogues' files, for the service worker (v0.14): which built chunk holds which language's catalogue
// (`src/lib/i18n/messages/<lang>/index.ts`, one chunk each, scripts/catalogue.mjs). The worker precaches only the
// catalogues of the languages a device uses (src/lib/pwa/sw/shellLanguages.ts), so it must know them by language;
// the chunk names are hashes only. SvelteKit builds the worker after the client, in the same Vite run, into the
// client's output folder, so the client's Vite manifest is there to read.
import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { MESSAGES_DIR, readCatalogue } from './catalogue.mjs';

export const CATALOGUE_FILES_ID = 'virtual:qinqin-catalogue-files';
const RESOLVED = `\0${CATALOGUE_FILES_ID}`;
const CATALOGUE_ENTRY = /^src\/lib\/i18n\/messages\/([a-z]{2,3}(?:-[A-Za-z0-9]+)?)\/index\.ts$/;

/**
 * The catalogue chunk of each language in a Vite client manifest, as root-relative URLs: `{ de: '/_app/…/x.js' }`.
 * A manifest without catalogue entries gives `{}` (then the worker precaches every file, as before).
 */
export function catalogueFiles(manifest) {
	const out = {};
	for (const [src, entry] of Object.entries(manifest)) {
		const m = CATALOGUE_ENTRY.exec(src);
		if (m && typeof entry?.file === 'string') out[m[1]] = `/${entry.file}`;
	}
	return out;
}

/**
 * The languages of `langs` whose catalogue in `dir` lacks keys of the English one: the page loads English along with
 * them (src/lib/i18n/index.ts needsEnglish), so the worker must keep English too.
 */
export function incompleteLanguages(langs, dir = MESSAGES_DIR) {
	const english = Object.keys(readCatalogue(join(dir, 'en')));
	return langs.filter((lang) => {
		const own = readCatalogue(join(dir, lang));
		return lang !== 'en' && english.some((k) => !(k in own));
	});
}

/**
 * `import catalogues, { incomplete } from 'virtual:qinqin-catalogue-files'` in the service worker's build: the chunk of
 * each language, and the languages that need English as their fallback.
 */
export function swCataloguesPlugin() {
	return {
		name: 'qinqin-sw-catalogues',
		resolveId(id) {
			return id === CATALOGUE_FILES_ID ? RESOLVED : null;
		},
		load(id) {
			if (id !== RESOLVED) return null;
			const outDir = this.environment?.config?.build?.outDir ?? '';
			const path = join(outDir, '.vite', 'manifest.json');
			if (this.environment?.name !== 'serviceWorker' || !existsSync(path)) {
				// The dev server and any other build: no client manifest to read.
				return 'export default {};\nexport const incomplete = [];\n';
			}
			const files = catalogueFiles(JSON.parse(readFileSync(path, 'utf8')));
			if (Object.keys(files).length === 0) throw new Error(`sw-catalogues: no catalogue chunks in ${path}`);
			const incomplete = incompleteLanguages(Object.keys(files));
			return `export default ${JSON.stringify(files)};\nexport const incomplete = ${JSON.stringify(incomplete)};\n`;
		}
	};
}
