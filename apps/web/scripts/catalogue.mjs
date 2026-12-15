// The interface catalogue on disk (#477): `src/lib/i18n/messages/<lang>/` holds one file per key area (`admin.json`
// holds the `admin.*` keys, fully qualified), `messages/notes/` the translator notes the same way. The app sees one
// flat catalogue per language: `messages/<lang>/index.ts` merges the area files, and in a build `cataloguePlugin`
// below writes that merge as one object, so a language's chunk is its catalogue alone (as when it was one file).
// Node tools and tests read a catalogue with `readCatalogue` / `readLanguage`.
import { readdirSync, readFileSync, statSync } from 'node:fs';
import { dirname, join } from 'node:path';

/** The web app's catalogue folder (`apps/web/src/lib/i18n/messages`). */
export const MESSAGES_DIR = join(import.meta.dirname, '..', 'src', 'lib', 'i18n', 'messages');

const areaFiles = (dir) =>
	readdirSync(dir)
		.filter((f) => f.endsWith('.json'))
		.sort()
		.map((f) => join(dir, f));

/**
 * The flat catalogue at `path`, keys sorted: a folder merges every `*.json` in it (a language's or the notes' area
 * files); a single `.json` file is read as it is.
 */
export function readCatalogue(path) {
	const parts = (statSync(path).isDirectory() ? areaFiles(path) : [path]).map((f) =>
		JSON.parse(readFileSync(f, 'utf8'))
	);
	const merged = Object.assign({}, ...parts);
	return Object.fromEntries(
		Object.keys(merged)
			.sort()
			.map((k) => [k, merged[k]])
	);
}

/** The catalogue of `lang` (or `notes`) in the web app's catalogue folder. */
export function readLanguage(lang) {
	return readCatalogue(join(MESSAGES_DIR, lang));
}

const INDEX = /[/\\]src[/\\]lib[/\\]i18n[/\\]messages[/\\][^/\\]+[/\\]index\.ts$/;

/**
 * Vite, build only: a language's `messages/<lang>/index.ts` becomes the module `export default {…}` of its area files
 * merged, one object literal (catalogue.test.ts holds it equal to what index.ts merges). Without it each area file is
 * its own module and the merge runs in the browser, which made every language's chunk larger than the single file was
 * and kept the English catalogue in a worker that never reads it (a spread is not provably free of side effects).
 */
export function cataloguePlugin() {
	return {
		name: 'qinqin-catalogue',
		apply: 'build',
		enforce: 'pre',
		load(id) {
			const file = id.split('?')[0];
			if (!INDEX.test(file)) return null;
			const dir = dirname(file);
			// `missing` counts against English too.
			for (const f of [...areaFiles(dir), ...areaFiles(join(dirname(dir), 'en'))]) this.addWatchFile(f);
			return catalogueModule(dir);
		}
	};
}

/**
 * The module source `cataloguePlugin` gives the `index.ts` of the catalogue folder `dir`: the catalogue, and how many
 * keys of the English catalogue beside it it lacks (`missing`; 0 for English). The app loads English for a language
 * only when that count is not 0 (#592: the per-key fallback, src/lib/i18n/index.ts).
 */
export function catalogueModule(dir) {
	const catalogue = readCatalogue(dir);
	const english = readCatalogue(join(dirname(dir), 'en'));
	const missing = Object.keys(english).filter((k) => !(k in catalogue)).length;
	return `export default ${JSON.stringify(catalogue)};\nexport const missing = ${missing};\n`;
}
