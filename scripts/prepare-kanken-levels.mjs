#!/usr/bin/env node
// Generate the bundled Kanji Kentei (漢検) level pack, kanken-kanji, from the
// exam lists of the Rust crate `kanji` 2.0.0 (Colin Woodbury, MIT) and the
// bundled KANJIDIC2 (frequency order within a level):
//
//   curl -L https://crates.io/api/v1/crates/kanji/2.0.0/download | tar xz -C /tmp
//   node scripts/prepare-kanken-levels.mjs /tmp/kanji-2.0.0 [<packs-dir>]
//
// The crate ships no LICENSE file, only `license = "MIT"` and `authors` in
// Cargo.toml, so LICENSE-kanji-crate is the standard MIT text with that author.
//
// <packs-dir> defaults to plugins/data; it must hold kanjidic2 (`make data`).
// (Re)writes <packs-dir>/kanken-kanji. Deterministic: the same inputs give the
// same bytes.
import { createHash } from 'node:crypto';
import { readFile } from 'node:fs/promises';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { gunzipSync } from 'node:zlib';
import { PackError, assertWritable, parseKanjidic2, writePack } from './prepare-level-packs.mjs';

function fail(message) {
	throw new PackError(message);
}

/** The crate release the pack is built from, and the sha256 of its src/exam_lists.rs. */
export const CRATE_VERSION = '2.0.0';
export const EXAM_LISTS_SHA256 = 'f5718257f08991b88ab8fe28aec81567b7e9206b7095cfbd4c18ea642f18dec6';

/**
 * The twelve levels, easiest first: the crate's constant, the level name and
 * the number of kanji the crate lists (the 2020 counts of the Japan Kanji
 * Aptitude Testing Foundation for 10級 to 2級). 1級 is the crate's LEVEL_01
 * less the 396 kanji it also lists in 準1級 (each kanji sits in one level,
 * the easier one, as the crate's own `level_table` does).
 */
export const LEVELS = [
	['LEVEL_10', '10級', 80],
	['LEVEL_09', '9級', 160],
	['LEVEL_08', '8級', 200],
	['LEVEL_07', '7級', 202],
	['LEVEL_06', '6級', 193],
	['LEVEL_05', '5級', 191],
	['LEVEL_04', '4級', 313],
	['LEVEL_03', '3級', 284],
	['LEVEL_02_PRE', '準2級', 328],
	['LEVEL_02', '2級', 185],
	['LEVEL_01_PRE', '準1級', 1238],
	['LEVEL_01', '1級', 2928]
];

/**
 * The crate writes four jōyō kanji in their common form; the 2010 jōyō table
 * (and the bundled joyo-grades pack) uses the other. A level holding one form
 * also gets the other, so either spelling finds its level.
 */
export const JOYO_FORMS = new Map([
	['叱', '𠮟'],
	['剥', '剝'],
	['填', '塡'],
	['頬', '頰']
]);

export const KANKEN_NOTICE =
	'The Kanji Kentei (日本漢字能力検定, 漢検) levels 10級 to 1級 are the lists of the Rust crate ' +
	'[kanji 2.0.0](https://crates.io/crates/kanji/2.0.0) by Colin Woodbury (MIT), which follow the 2020 level tables ' +
	'of the Japan Kanji Aptitude Testing Foundation. 10級 to 5級 are the school grades 1 to 6, and 4級 to 2級 split the ' +
	'rest of the 2,136 jōyō kanji; both agree with KANJIDIC2. The crate calls its 準1級 and 1級 lists the official ' +
	'ones but names no source, and the Foundation publishes no free full list for them (about 3,000 kanji in all for ' +
	'準1級, about 6,000 for 1級), so treat those two levels as unverified. Each kanji is in one level: a kanji the crate ' +
	'lists in both 準1級 and 1級 is in 準1級, and an old form the crate writes as a compatibility ideograph is the same ' +
	'text as a kanji already listed, so it is not repeated. Within a level, kanji are ordered by newspaper ' +
	'frequency from [KANJIDIC2](https://www.edrdg.org/wiki/index.php/KANJIDIC_Project) (CC BY-SA 4.0, EDRDG), ' +
	'then by code point. This list is not endorsed by the Foundation.';

const CONST = /pub const (LEVEL_\w+): &str = "((?:[^"\\]|\\[\s\S])*)";/g;

/**
 * parseExamLists reads src/exam_lists.rs: every `pub const LEVEL_…: &str`
 * as an array of its characters (line continuations and whitespace dropped).
 */
export function parseExamLists(text) {
	const lists = new Map();
	for (const m of text.matchAll(CONST)) {
		const chars = [...m[2].replace(/\\\r?\n\s*/g, '')].filter((c) => !/\s/.test(c));
		if (chars.some((c) => c === '\\')) fail(`exam_lists.rs ${m[1]}: an escape other than a line continuation`);
		if (lists.has(m[1])) fail(`exam_lists.rs: ${m[1]} twice`);
		lists.set(m[1], chars);
	}
	return lists;
}

/**
 * kankenLevels turns parseExamLists output into the pack's levels, easiest
 * first: pinned counts checked, no kanji twice in a level, each kanji NFC
 * normalised (a CJK compatibility ideograph such as U+FA19 becomes 神, the
 * same text to Unicode) and counted in `merged`, a kanji of an easier level
 * dropped from a harder one, the jōyō table form added
 * beside the crate's form, a kanji KANJIDIC2 lacks (an old form such as 靑)
 * left out and returned in `missing`, and each level sorted by KANJIDIC2
 * frequency rank (none last), then code point. `kanjidic` is a
 * parseKanjidic2 map.
 */
export function kankenLevelsWithMissing(lists, kanjidic, levels = LEVELS) {
	const names = new Set(levels.map(([c]) => c));
	for (const c of lists.keys()) if (!names.has(c)) fail(`exam_lists.rs: unexpected constant ${c}`);
	const placed = new Set();
	const out = [];
	const missing = [];
	const merged = new Set();
	for (const [constant, name, count] of levels) {
		const chars = lists.get(constant);
		if (chars === undefined) fail(`exam_lists.rs: no ${constant}`);
		if (chars.length !== count) fail(`exam_lists.rs ${constant}: ${chars.length} kanji, want ${count}`);
		if (new Set(chars).size !== chars.length) fail(`exam_lists.rs ${constant}: a kanji listed twice`);
		const entries = [];
		for (const raw of chars) {
			const ch = raw.normalize('NFC');
			if (ch !== raw) merged.add(raw);
			for (const form of [ch, JOYO_FORMS.get(ch)]) {
				if (form === undefined || placed.has(form)) continue;
				placed.add(form);
				if (kanjidic.has(form)) entries.push(form);
				else missing.push(form);
			}
		}
		const rank = (ch) => kanjidic.get(ch)?.freq ?? Infinity;
		entries.sort((a, b) => {
			const fa = rank(a);
			const fb = rank(b);
			if (fa !== fb) return fa < fb ? -1 : 1;
			return a.codePointAt(0) - b.codePointAt(0);
		});
		if (entries.length > 0) out.push({ name, entries });
	}
	return { levels: out, missing, merged: [...merged] };
}

/** kankenLevels is kankenLevelsWithMissing's levels. */
export function kankenLevels(lists, kanjidic, levels = LEVELS) {
	return kankenLevelsWithMissing(lists, kanjidic, levels).levels;
}

function sha256(buf) {
	return createHash('sha256').update(buf).digest('hex');
}

async function read(path, what, hint) {
	try {
		return await readFile(path);
	} catch (err) {
		fail(`read ${what} (${path}): ${err.code ?? err.message}; ${hint}`);
	}
}

export const MIT_LICENSE = `MIT License

Copyright (c) Colin Woodbury <colin@fosskers.ca>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
`;

export async function generate(crateDir, packs) {
	const listsRaw = await read(join(crateDir, 'src', 'exam_lists.rs'), 'the kanji crate exam lists', `download the kanji ${CRATE_VERSION} crate first (commands at the top of this script)`);
	const sum = sha256(listsRaw);
	if (sum !== EXAM_LISTS_SHA256) {
		fail(`src/exam_lists.rs differs from the pinned file of kanji ${CRATE_VERSION} (sha256 ${sum}, want ${EXAM_LISTS_SHA256}); the attribution names that release, so update the pin and the commit together`);
	}
	const kdDir = join(packs, 'kanjidic2');
	const hint = 'this generator needs the kanjidic2 pack (make data)';
	const kdGz = await read(join(kdDir, 'kanjidic2.xml.gz'), 'KANJIDIC2', hint);
	const kdLicense = await read(join(kdDir, 'LICENSE'), 'KANJIDIC2 LICENSE', hint);
	let xml;
	try {
		xml = gunzipSync(kdGz).toString('utf8');
	} catch (err) {
		fail(`KANJIDIC2 is not gzip: ${err.message}`);
	}
	const dbVersion = /<database_version>([^<]+)<\/database_version>/.exec(xml)?.[1];
	if (dbVersion === undefined) fail('KANJIDIC2: no <database_version>');
	const { levels, missing, merged } = kankenLevelsWithMissing(parseExamLists(listsRaw.toString('utf8')), parseKanjidic2(xml));

	const dir = join(packs, 'kanken-kanji');
	assertWritable(dir, { allowLicense: true });
	await writePack(dir, {
		manifest: {
			id: 'kanken-kanji',
			name: 'Kanji Kentei (漢検) levels',
			version: `kanji-crate@${CRATE_VERSION}+kanjidic2@${dbVersion}`,
			type: 'levels',
			language: 'ja',
			license: 'CC BY-SA 4.0',
			attribution:
				`Kanji Kentei levels from the Rust crate kanji ${CRATE_VERSION} by Colin Woodbury (MIT), https://crates.io/crates/kanji; ` +
				'order within a level from KANJIDIC2 (CC BY-SA 4.0, © EDRDG), https://www.edrdg.org/wiki/index.php/KANJIDIC_Project; ' +
				'converted by qinqin; not endorsed by the Japan Kanji Aptitude Testing Foundation',
			notice: KANKEN_NOTICE,
			format: 'json'
		},
		unit: 'character',
		marker: true,
		levels,
		license: kdLicense,
		extraFiles: { 'LICENSE-kanji-crate': MIT_LICENSE },
		attribution: `# Kanji Kentei (漢検) levels

Kanji grouped by the levels of the Japan Kanji Aptitude Test (日本漢字能力検定,
漢検), easiest first: 10級, 9級, 8級, 7級, 6級, 5級, 4級, 3級, 準2級, 2級,
準1級, 1級. "漢検" and "日本漢字能力検定" are names of the Japan Kanji Aptitude
Testing Foundation (日本漢字能力検定協会), which does not endorse this list.

Levels: the \`LEVEL_10\` … \`LEVEL_01\` constants of \`src/exam_lists.rs\` in
the Rust crate kanji ${CRATE_VERSION}, https://crates.io/crates/kanji/${CRATE_VERSION}
(source https://github.com/fosskers/rs-kanji, commit
1cea0759f2be046d0d865687349a92766e6f451b), © Colin Woodbury, MIT licence
(the crate ships no licence file, only the SPDX tag \`MIT\` and the author in
its Cargo.toml; LICENSE-kanji-crate in this directory is the standard MIT
text with that author). They follow the Foundation's
2020 level tables: 10級 to 5級 are the kanji of school grades 1 to 6
(学年別漢字配当表 2020) and 4級 to 2級 the rest of the 2,136 jōyō kanji.
The crate calls its 準1級 and 1級 lists the Foundation's official listing
but names no source for them; the Foundation publishes no free full list
for those two levels, so they are unverified. A kanji the crate lists in both 準1級 and
1級 is kept in 準1級 only. Four jōyō kanji the crate writes in their common
form (叱 剥 填 頬) also appear in the jōyō table form (𠮟 剝 塡 頰).
The crate's 準1級 (and 1級, which repeats them) also lists ${merged.length} old forms (旧字体) as CJK
compatibility ideographs (U+F900 to U+FAFF, such as U+FA19 for 神); Unicode
normalisation (NFC) makes each the same text as a kanji the pack already
lists (in an easier level, or earlier in 準1級), so they are not repeated. Kanji KANJIDIC2 does not have are left out (${missing.length}: ${missing.map((c) => `${c} U+${c.codePointAt(0).toString(16).toUpperCase()}`).join(', ') || 'none'}).

Order within a level: newspaper frequency rank, then code point, from
KANJIDIC2 (database version ${dbVersion}), © Electronic Dictionary
Research and Development Group (EDRDG), licensed CC BY-SA 4.0,
https://www.edrdg.org/wiki/index.php/KANJIDIC_Project (licence:
https://www.edrdg.org/edrdg/licence.html; see LICENSE in this directory, a
copy of the KANJIDIC2 licence). This pack is shared under CC BY-SA 4.0
(ShareAlike from KANJIDIC2); the level lists themselves stay available
under the crate's MIT licence.

Generated by scripts/prepare-kanken-levels.mjs.
`
	});
	return { levels, missing, merged };
}

async function main() {
	const here = dirname(fileURLToPath(import.meta.url));
	const crateDir = process.argv[2];
	if (crateDir === undefined) fail('usage: node scripts/prepare-kanken-levels.mjs <kanji-crate-dir> [<packs-dir>]');
	const packs = resolve(process.argv[3] ?? join(here, '..', 'plugins', 'data'));
	const { levels, missing } = await generate(resolve(crateDir), packs);
	console.log(`kanken-kanji: ${levels.map((l) => `${l.name} ${l.entries.length}`).join(', ')}; not in KANJIDIC2: ${missing.join(' ') || 'none'}`);
}

// Run only as a script: the tests import the helpers.
if (process.argv[1] !== undefined && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) {
	main().catch((err) => {
		console.error(err instanceof PackError ? `error: ${err.message}` : err);
		process.exit(1);
	});
}
