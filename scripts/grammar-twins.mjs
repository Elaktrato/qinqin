// Grammar twins: packs that explain the lessons of another grammar pack in one more language, under the same lesson
// ids and with the same examples in the language taught (only the explanation, the translations and the level names
// change). A twin needs no entry in PACKS: its directory holds authored/twin.json, which names the PACKS entry it
// translates and the members that differ:
//
//   {
//     "of": "ru",                                      // the PACKS key of the pack it translates
//     "heading": "# Russian grammar explained in Croatian — coverage",
//     "source": "Russian grammar explained in Croatian, for Croatian speakers. ...",
//     "levels": { "a1": "Razina A1 · Prvi koraci", ... } // a name for every level of that pack
//   }
//
// and is built with `node scripts/build-grammar-pack.mjs --pack <directory>` (ru-grammar-hr) after the pack it
// translates. The twin keeps the source's level ids, rows and content rules and adds twin and sameExamples, so the
// build fails when an example, a key word, a tag or a level differs from the source's lessons.json.
import { readFile } from 'node:fs/promises';
import { join } from 'node:path';

export const TWIN_FILE = 'twin.json';

// A twin's directory: the source's language, "-grammar-" and the explanation language (ru-grammar-hr).
const TWIN_DIR = /^[a-z]{2,3}-grammar-[a-z]{2,3}$/;

/**
 * twinPack returns the pack description of the twin in plugins/data/<dir> (null when dir has no authored/twin.json),
 * built from the PACKS entry it names. It fails on a twin.json that names no pack, a translation of a translation, or
 * a level list that does not name every level of the source.
 */
export async function twinPack(packs, dataDir, dir, fail) {
	if (!TWIN_DIR.test(dir)) return null;
	let raw;
	try {
		raw = await readFile(join(dataDir, dir, 'authored', TWIN_FILE), 'utf8');
	} catch (err) {
		if (err.code === 'ENOENT') return null;
		throw err;
	}
	let spec;
	try {
		spec = JSON.parse(raw);
	} catch (err) {
		fail(`${dir}/authored/${TWIN_FILE}: not valid JSON: ${err.message}`);
	}
	const of = packs[spec?.of];
	if (!of) fail(`${dir}/authored/${TWIN_FILE}: "of" ${JSON.stringify(spec?.of)} is not a pack (${Object.keys(packs).join(', ')})`);
	if (of.twin) fail(`${dir}/authored/${TWIN_FILE}: ${of.dir} translates ${of.twin}; name the pack it translates`);
	for (const key of ['heading', 'source']) {
		if (typeof spec[key] !== 'string' || spec[key].trim() === '') fail(`${dir}/authored/${TWIN_FILE}: "${key}" is required`);
	}
	const names = spec.levels ?? {};
	const levels = of.levels.map((lv) => {
		const name = names[lv.id];
		if (typeof name !== 'string' || name.trim() === '') fail(`${dir}/authored/${TWIN_FILE}: levels.${lv.id} is required`);
		return { ...lv, name };
	});
	const extra = Object.keys(names).filter((id) => !of.levels.some((lv) => lv.id === id));
	if (extra.length) fail(`${dir}/authored/${TWIN_FILE}: ${extra.join(', ')} is not a level of ${of.dir}`);
	return { ...of, dir, levels, heading: spec.heading, source: spec.source, twin: of.dir, sameExamples: true };
}
