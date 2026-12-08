#!/usr/bin/env node
// Convert the upstream JLPT and HSK 3.0 lists into qinqin level packs.
//
// Two modes. The JLPT kanji pack is bundled in the repository. (The JLPT
// word levels are the bundled pack jlpt-words, built by
// scripts/prepare-jlpt-words.mjs from the same OpenJLPT input; the former
// local-only --jlpt-vocab mode is gone.) The --hsk local mode (the
// ivankra/hsk30 files, whose data may be Ministry of Education copyright) is
// superseded by the bundled official HSK 3.0 packs hsk-words and hsk-chars,
// built with scripts/prepare-hsk-syllabus.mjs; it remains for local use only.
//
// Usage:
//   node scripts/prepare-level-packs.mjs <openjlpt-dir> [<packs-dir>]
//   node scripts/prepare-level-packs.mjs --calibrate <openjlpt-dir> [<packs-dir>]
//   node scripts/prepare-level-packs.mjs --hsk <hsk-dir> [<local-packs-dir>]
//
// JLPT mode: <openjlpt-dir> is a clone of OpenJLPT (CC BY-SA 4.0) at the
// pinned commit below, kept outside the repository and never committed (a
// maintainer step; nothing here touches the network, and nothing from the
// clone is executed, only its JSON files and LICENSE are read):
//
//   git clone https://github.com/evanclan/OpenJLPT /path/to/openjlpt
//   git -C /path/to/openjlpt checkout 0d1d3410bec90bd4098a7c72de820543cb4f707c
//
// It reads data/json/kanji/n5.json … n1.json (Jonathan Waller's JLPT kanji
// levels, CC BY, plus OpenJLPT's "supplementary" jōyō kanji),
// data/json/vocab/n5.json … n1.json (Waller's word levels, to check where a
// supplementary kanji was placed) and LICENSE, and the bundled KANJIDIC2
// (<packs-dir>/kanjidic2/kanjidic2.xml.gz and its LICENSE), and (re)writes
// the pack directory jlpt-kanji under <packs-dir> (default plugins/data):
// the approximate scheme "JLPT kanji (approximate)", Waller's levels, the
// supplementary kanji at the level of the easiest Waller word that uses
// them, and a level derived from KANJIDIC2 for every other kanji (see
// gapLevel and the calibration notes there). --calibrate prints the
// evaluation behind the gap-fill thresholds.
//
// HSK mode (optional, local use only, not bundled): <hsk-dir> must hold the
// three upstream files of ivankra/hsk30 at the pinned commit:
//
//   curl -fsSLo hsk30.csv             https://raw.githubusercontent.com/ivankra/hsk30/4ff9e3915ce87baaecd7ebe263085573a4ea3192/hsk30.csv
//   curl -fsSLo hsk30-chars.csv       https://raw.githubusercontent.com/ivankra/hsk30/4ff9e3915ce87baaecd7ebe263085573a4ea3192/hsk30-chars.csv
//   curl -fsSLo hsk30-LICENSE         https://raw.githubusercontent.com/ivankra/hsk30/4ff9e3915ce87baaecd7ebe263085573a4ea3192/LICENSE
//
// It (re)writes hsk30-chars and hsk30-words under <local-packs-dir>
// (default plugins/data-local, gitignored; created if missing). Seed them
// with: qinqin seed --packs plugins/data,plugins/data-local
//
// Each pack has manifest.json, levels.json, LICENSE (the upstream licence,
// verbatim) and ATTRIBUTION.md. The output depends only on the input files,
// so a re-run on the same inputs reproduces the packs byte for byte. Files
// that differ from the pinned SHA-256 sums are converted too, with a
// warning: ATTRIBUTION.md records the sums of the files actually used.
//
// Level order is easiest first, which is how the importer reads a pack (a
// character derived from words keeps the lowest level it appears in).
import { existsSync, readdirSync } from 'node:fs';
import { createHash } from 'node:crypto';
import { mkdir, readFile, rm, writeFile } from 'node:fs/promises';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { gunzipSync } from 'node:zlib';

/** The pinned OpenJLPT commit (v0.3.0); jlpt-words reads the same one. */
export const OPENJLPT_COMMIT = '0d1d3410bec90bd4098a7c72de820543cb4f707c';
const HSK30_COMMIT = '4ff9e3915ce87baaecd7ebe263085573a4ea3192';

/** The OpenJLPT files the level packs read, with their SHA-256 at OPENJLPT_COMMIT. */
export const OPENJLPT_SHA256 = {
	'data/json/kanji/n5.json': 'c81458831e5e2e807ce0bb81a5af971d493ac8a9243701005eb57fe353990fce',
	'data/json/kanji/n4.json': 'a034d51bea0ee6c9ee1cc48b1cc83d9602641b9f5d38d99a55f5136f447a58d8',
	'data/json/kanji/n3.json': 'c81669777f0ea37f848105babf8177ab36e968900307e5118b57e4156ed05fef',
	'data/json/kanji/n2.json': '2e3bd6f9a26d8794aad2dd770b094836bc6c478950202d631e5fb9233e26cc85',
	'data/json/kanji/n1.json': '1814dd4fd4b363854fb861f091c2ca408bac01c96dddb6e9b3a5e2566069a79e',
	'data/json/vocab/n5.json': 'cbb221c9a3a92108fcd02fb088d9afacc70bc8c96570d5730425de0a49dad5f3',
	'data/json/vocab/n4.json': 'b38512a6dc1e06a3615f377b3e58184c4a85b6f769c2e3f58f2a4ef0e1810927',
	'data/json/vocab/n3.json': '17ca6bcbba9d212c3c9d38c38cecc2adef0fd8718cb7157bb48dd9d3a1724948',
	'data/json/vocab/n2.json': '4c7053d1b61f71ca4004252cafdf89439c65531900e7bab6c53078802acf3c5b',
	'data/json/vocab/n1.json': '09325eb676ec26044e9019afb5ddd460a394a0d8cb51b0b34d30d03124c131ff',
	LICENSE: '28a9529c7d0bb4dc51f4bf5c116a3d16ef247a052f7591466768ddf563fd1cf5'
};

/** The credits every pack built from OpenJLPT carries (the OpenJLPT Ruling "credit both"). */
export const WALLER_CREDIT = "Jonathan Waller's JLPT Resources (tanos.co.uk), CC BY, https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/";
export const OPENJLPT_CREDIT = 'OpenJLPT (CC BY-SA 4.0), https://github.com/evanclan/OpenJLPT';

// The ivankra/hsk30 files (HSK mode), read from <hsk-dir>.
const PINNED_HSK_SHA256 = {
	'hsk30.csv': '8c2b73f74776240bcf154624730fc6fb2c42c254d5c5d0f88943878b8e575b9b',
	'hsk30-chars.csv': '8c5957108e6dafd120be10518a827a4d834ea3ce29acbfedeff1022cd7d05280',
	'hsk30-LICENSE': '9cd70c000ea23c899e71b2cbe7c28e18c60937f6e74d1b344d2923f6bddae44a'
};

// HSK 3.0 levels as the lists spell them, and the level names the packs use.
const HSK_LEVELS = ['1', '2', '3', '4', '5', '6', '7-9'];
const hskLevelName = (level) => (level === '7-9' ? 'HSK 7–9' : `HSK ${level}`);

// JLPT: the file numbers levels 5 (easiest) … 1.
const JLPT_LEVELS = ['5', '4', '3', '2', '1'];

const HSK30_CAVEAT = `the hsk30 README scopes its licence: "Code (\`*.ipynb\`)
is MIT licensed." Of the data it says: "Data (\`hsk30*.csv\`) is largely
derived from elkmovie/hsk30 and shawkynasr/HSK-official-Query-System repos,
both also under MIT license and claiming copyright -- of course, somewhat
questionably, as the original work they *copy* is PRC's government work
(notice on website: \`版权所有：中华人民共和国教育部\`). Depending on PRC law
specifics might be public domain." Per the same README, elkmovie/hsk30 is a
proof-read OCR of the Ministry of Education's scanned standard (hanzi only)
and shawkynasr/HSK-official-Query-System a copy of the HSK website's
(chinesetest.cn) database; these packs use only the hanzi and the levels.
The data is thus MIT-labelled upstream, the ministry's site claims copyright
in the original (版权所有, "all rights reserved"), and upstream suggests it
may be public domain: its copyright status is uncertain. qinqin
redistributes it under the MIT terms the upstream files state and claims
nothing beyond them.`;

// The manifest notices: the caveat the Sources page shows under each pack
// (plain text, paragraphs separated by a blank line, links written
// [text](https://...); the server rejects any other link and anything over
// 4,000 bytes).
export const JLPT_KANJI_NOTICE =
	'The JLPT kanji levels are approximate: the JLPT has published no official kanji lists since 2010. ' +
	"Most come from [Jonathan Waller's JLPT Resources](https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/) (CC BY), the community " +
	'lists most learning tools use, as cleaned up by [OpenJLPT](https://github.com/evanclan/OpenJLPT) (CC BY-SA 4.0). ' +
	"Kanji Waller's lists leave out take the level of the easiest word on his lists written with them when that " +
	'is N3 or harder (頃 and 謎 N3; a word met at N5 or N4 is met in kana). qinqin gives the remaining ones a level estimated from ' +
	'[KANJIDIC2](https://www.edrdg.org/wiki/index.php/KANJIDIC_Project) (CC BY-SA 4.0, EDRDG): its pre-2010 ' +
	'JLPT level where it has one, else the school grade. One correction is recorded after a teacher review: 暑 N4 ' +
	"(Waller's lists have N1).";

export const HSK30_NOTICE =
	"This instance's operator also installed older, locally generated HSK 3.0 lists, superseded by the " +
	'bundled official word and character lists. They come from [ivankra/hsk30](https://github.com/ivankra/hsk30) ' +
	'(code MIT, data labelled MIT), which derives them from copies of the 2021 Ministry of Education standard. ' +
	"The ministry's site claims copyright (版权所有：中华人民共和国教育部) and the hsk30 README suggests the " +
	'list may be public domain, so its copyright status is uncertain.';

const HAN = /^\p{Script=Han}$/u;

/** PackError is a malformed or missing input; main prints it and exits 1. */
export class PackError extends Error {}

function fail(message) {
	throw new PackError(message);
}

/** stripBOM drops a leading byte order mark. */
const stripBOM = (text) => (text.charCodeAt(0) === 0xfeff ? text.slice(1) : text);

/** parseCSV reads RFC 4180 CSV (quoted fields, "" escapes, LF or CRLF). */
export function parseCSV(text) {
	const rows = [];
	let row = [];
	let field = '';
	let quoted = false;
	for (let i = 0; i < text.length; i++) {
		const c = text[i];
		if (quoted) {
			if (c === '"') {
				if (text[i + 1] === '"') {
					field += '"';
					i++;
				} else {
					quoted = false;
				}
			} else {
				field += c;
			}
		} else if (c === '"') {
			quoted = true;
		} else if (c === ',') {
			row.push(field);
			field = '';
		} else if (c === '\n' || c === '\r') {
			if (c === '\r' && text[i + 1] === '\n') i++;
			row.push(field);
			rows.push(row);
			row = [];
			field = '';
		} else {
			field += c;
		}
	}
	if (quoted) fail('unterminated quoted field');
	if (field !== '' || row.length > 0) {
		row.push(field);
		rows.push(row);
	}
	return rows;
}

/**
 * records parses one CSV file into objects keyed by its header row; a
 * malformed or empty file fails with the file's name.
 */
export function records(text, file, required) {
	let rows;
	try {
		rows = parseCSV(stripBOM(text));
	} catch (err) {
		fail(`${file}: ${err.message}`);
	}
	if (rows.length === 0) fail(`${file}: empty file, want a header row`);
	const [header, ...body] = rows;
	for (const name of required) {
		if (!header.includes(name)) fail(`${file}: missing column ${name} (header: ${header.join(',')})`);
	}
	return body.map((cells, i) => {
		if (cells.length !== header.length) {
			fail(`${file}: row ${i + 2} has ${cells.length} fields, want ${header.length}`);
		}
		return Object.fromEntries(header.map((name, j) => [name, cells[j]]));
	});
}

function uniquePush(list, seen, value) {
	if (!seen.has(value)) {
		seen.add(value);
		list.push(value);
	}
}

/** jlptJSON parses one OpenJLPT level file (n5.json … n1.json): a JSON array. */
function jlptJSON(text, file) {
	let list;
	try {
		list = JSON.parse(stripBOM(text));
	} catch (err) {
		fail(`${file}: not JSON: ${err.message}`);
	}
	if (!Array.isArray(list)) fail(`${file}: want a JSON array`);
	return list;
}

/**
 * parseOpenJlptKanji reads OpenJLPT's data/json/kanji/n5.json … n1.json
 * (texts keyed n5 … n1): levels holds Jonathan Waller's kanji, N5 first, in
 * file order; supplementary maps each kanji OpenJLPT marks `supplementary`
 * (a jōyō kanji missing from Waller's lists, which OpenJLPT places itself)
 * to the level OpenJLPT gives it. Each record's level must match its file,
 * and a kanji may appear once.
 */
export function parseOpenJlptKanji(texts) {
	const seen = new Map();
	const supplementary = new Map();
	const levels = JLPT_LEVELS.map((n) => {
		const file = `kanji/n${n}.json`;
		if (texts[`n${n}`] === undefined) fail(`${file} is missing`);
		const entries = [];
		for (const k of jlptJSON(texts[`n${n}`], file)) {
			const ch = k?.character;
			if (typeof ch !== 'string' || !HAN.test(ch)) fail(`${file}: ${JSON.stringify(ch)} is not one Han character`);
			if (k.level !== `N${n}`) fail(`${file}: ${ch} has level ${k.level}, want N${n}`);
			if (seen.has(ch)) fail(`${file}: ${ch} is in ${seen.get(ch)} and N${n}`);
			seen.set(ch, `N${n}`);
			if (k.supplementary === true) supplementary.set(ch, `N${n}`);
			else entries.push(ch);
		}
		return { name: `N${n}`, entries };
	});
	return { levels, supplementary };
}

/**
 * parseOpenJlptVocab reads OpenJLPT's data/json/vocab/n5.json … n1.json
 * (texts keyed n5 … n1) into {word, reading, level, jmdictId} records, N5
 * first, in file order (jmdictId null when OpenJLPT has none).
 */
export function parseOpenJlptVocab(texts) {
	const out = [];
	for (const n of JLPT_LEVELS) {
		const file = `vocab/n${n}.json`;
		if (texts[`n${n}`] === undefined) fail(`${file} is missing`);
		for (const v of jlptJSON(texts[`n${n}`], file)) {
			const word = typeof v?.word === 'string' ? v.word.trim() : '';
			const reading = typeof v?.reading === 'string' ? v.reading.trim() : '';
			if (word === '') fail(`${file}: a record without a word`);
			if (reading === '') fail(`${file}: ${word} has no reading`);
			if (v.level !== `N${n}`) fail(`${file}: ${word} has level ${v.level}, want N${n}`);
			const id = v.jmdict_id;
			if (id !== undefined && id !== null && !Number.isInteger(id)) fail(`${file}: ${word} has a non-integer jmdict_id`);
			out.push({ word, reading, level: `N${n}`, jmdictId: id ?? null });
		}
	}
	return out;
}

/** WORD_ROUTE_EASIEST is the easiest level a kanji gets from a Waller word (the teacher review of 2026-11-30). */
export const WORD_ROUTE_EASIEST = 'N3';

/** KANJI_OVERRIDES are recorded level corrections, applied last: kanji → {level, reason}. */
export const KANJI_OVERRIDES = new Map([
	['暑', { level: 'N4', reason: 'grade 3 and on the old 4級 list, and 暑い is an N5 word; Waller/OpenJLPT have N1 (a data gap); teacher review 2026-11-30' }]
]);

/**
 * parseJMdictUk reads the JMdict sequence numbers of the entries with a sense
 * usually written in kana (misc uk).
 */
export function parseJMdictUk(xml) {
	const out = new Set();
	for (const chunk of xml.split('<entry>').slice(1)) {
		const body = chunk.slice(0, chunk.indexOf('</entry>'));
		const seq = Number(/<ent_seq>(\d+)<\/ent_seq>/.exec(body)?.[1]);
		if (seq && body.includes('<misc>&uk;</misc>')) out.add(seq);
	}
	return out;
}

/**
 * easiestWordLevel is the easiest level of a Waller word whose written form
 * uses the kanji, or null; a word whose JMdict entry (jmdict_id) is in `uk`
 * (usually written in kana: 大丈夫 aside, learners meet 貼る, 無くす, 凄い as
 * はる, なくす, すごい) does not count.
 */
export function easiestWordLevel(ch, vocab, uk = new Set()) {
	let best = null;
	for (const v of vocab) {
		if (!v.word.includes(ch) || (v.jmdictId !== null && uk.has(v.jmdictId))) continue;
		if (best === null || JLPT_LEVELS.indexOf(v.level.slice(1)) < JLPT_LEVELS.indexOf(best.slice(1))) best = v.level;
	}
	return best;
}

// The gap fill of the approximate JLPT kanji pack: kanji Waller's lists
// leave out (and that no Waller word places, see approxJlptLevels) get a
// level derived from three KANJIDIC2 fields, the old
// (pre-2010) four-level <jlpt>, the school <grade> (1–6 kyōiku, 8 the rest of
// the jōyō list, 9–10 jinmeiyō name kanji) and the newspaper <freq> rank
// (1 = most frequent of 2,500). The thresholds below were calibrated on
// 2026-11-14 against the reference set itself: the 2,211 kanji of
// kanjiapi.dev's jlpt.tsv (commit 76aa080), whose level is the target, and
// KANJIDIC2 2026-11-11. Split: a kanji whose code point is a multiple of 5
// is held out (449 kanji, 20.3%), the others train (1,762); each constant
// is the best fit on the training kanji alone, ties to the lowest value.
// That list holds exactly Waller's 2,211 kanji at Waller's levels (checked
// 2026-11-30 against OpenJLPT 0d1d341: the same kanji per level, in another
// order), so the reference set and every number below are unchanged with
// Waller's lists as the base.
// `node scripts/prepare-level-packs.mjs --calibrate <openjlpt-dir>` prints
// these numbers again.
//
// Old level 2 (739 kanji in KANJIDIC2, 733 of them in the reference list:
// N4 1, N3 339, N2 349, N1 44) splits by frequency: rank <= the cut → N3,
// else (or no rank) → N2. Best cut on the 587 training kanji: 521, agreeing
// on 386 (65.8%; always-N2 would get 281, 47.9%); held out 87 of 146
// (59.6%). (On all 733 the best cut would be 648, 478 = 65.2%; the 6
// old-level-2 kanji the gap fill places, 可 身 的 無 畑 坊, land the same
// under either.) The whole old-level mapping (4→N5, 3→N4, 2→cut, 1→N1)
// agrees with the reference on train 1,509/1,762 (85.6%: N5 62/62,
// N4 100/115, N3 156/297, N2 230/298, N1 961/990), held out 373/449 (83.1%:
// N5 17/17, N4 43/51, N3 28/70, N2 59/69, N1 226/242).
export const OLD2_N3_MAX_FREQ = 521;
//
// Jōyō kanji with no old level: level by school grade, the easiest level
// whose maximum grade the kanji's grade does not exceed, else N1 (grade 6
// and the secondary-school grade 8). Fitted on the 1,560 training jōyō
// kanji (grades 1–8) of the reference list, exhaustively over monotone
// grade cuts: train 989/1,560 (63.4%: N5 40/62, N4 49/115, N3 125/297,
// N2 63/298, N1 712/788), held out 253/404 (62.6%: N5 9/17, N4 24/51,
// N3 44/70, N2 10/69, N1 166/197). Frequency was tried and rejected: the
// best four frequency-rank cuts (37/67/590/827) reach train 61.2% but held
// out only 54.2%, frequency within grades 1–6 with grade 8 → N1 held out
// 57.4%, and for grade 8 (151 of the 157 kanji this rule places) no
// frequency cut beats "all N1" (train 632/761, held out 158/191). The
// frequency rank only keeps its guard: a jōyō kanji with neither an old
// level nor a frequency rank goes to N1.
//
// What these numbers do NOT say: every reference kanji has an old level,
// so the rule was fitted and scored on kanji it never places. It only
// places jōyō kanji WITHOUT an old level: 151 of its 157 are grade 8,
// mostly the 2010 jōyō additions (誰 頃 俺 闇 謎 鍵 …), all put at N1. Its
// accuracy on them is unmeasured (the reference set cannot measure it) and
// probably lower for the common ones. KANJIDIC2's <freq> is newspaper data
// from before 2010 and under-ranks them: 74 of the 151 have no rank, and the
// ranked ones have a median rank of 2,156 against 1,466 for the reference
// list's grade-8 kanji. A modern-corpus rank (the bundled Jiten word list)
// was tried in review and scored lower on the reference set (jōyō held out
// 55.2%; on grade 8 below all-N1), though it would put 誰 and 頃 at N3: an
// owner judgment, not a calibration result, so it is not used.
//
// Grade 6 → N1 is the fitted cut (reference grade-6 kanji: N1 88, N2 57,
// N3 43); it places no kanji today (every grade-6 kanji has an old level or
// is in the base list) and would matter only after a KANJIDIC2 refresh.
export const GRADE_LEVEL_MAX = [
	['N5', 1],
	['N4', 2],
	['N3', 4],
	['N2', 5]
];

const OLD_LEVEL_MAP = { 4: 'N5', 3: 'N4', 1: 'N1' };

/**
 * gapLevel is the level the approximate pack gives a kanji Waller does
 * not list, from its KANJIDIC2 fields {grade, freq, old} (null when absent),
 * or null when it stays out of the scheme: rule a, an old <jlpt> level
 * (4→N5, 3→N4, 1→N1; 2 → N3 at or below OLD2_N3_MAX_FREQ, else N2); rule b,
 * a jōyō grade 1–8 (GRADE_LEVEL_MAX; N1 without a frequency rank); rule c,
 * anything else (jinmeiyō, grade-less) is not listed.
 */
export function gapLevel({ grade, freq, old }) {
	if (old !== null) {
		if (old === 2) return freq !== null && freq <= OLD2_N3_MAX_FREQ ? 'N3' : 'N2';
		return OLD_LEVEL_MAP[old] ?? fail(`KANJIDIC2: unknown old JLPT level ${old}`);
	}
	if (grade === null || grade > 8) return null;
	if (freq === null) return 'N1';
	for (const [level, maxGrade] of GRADE_LEVEL_MAX) {
		if (grade <= maxGrade) return level;
	}
	return 'N1';
}

const KANJIDIC2_CHARACTER = /<character>([\s\S]*?)<\/character>/g;

function xmlInt(block, tag, literal) {
	const m = new RegExp(`<${tag}>([^<]*)</${tag}>`).exec(block);
	if (m === null) return null;
	if (!/^\d+$/.test(m[1])) fail(`KANJIDIC2: ${literal} has a non-numeric <${tag}> ${JSON.stringify(m[1])}`);
	return Number(m[1]);
}

/**
 * parseKanjidic2 reads the fields the gap fill uses from KANJIDIC2 XML: a
 * Map from each literal, in file order, to {grade, freq, old} (null when
 * the element is absent; old is the pre-2010 <jlpt> level).
 */
export function parseKanjidic2(xml) {
	const kanji = new Map();
	for (const [, block] of xml.matchAll(KANJIDIC2_CHARACTER)) {
		const m = /<literal>([^<]*)<\/literal>/.exec(block);
		if (m === null || !HAN.test(m[1])) fail(`KANJIDIC2: a <character> without one Han <literal> (${JSON.stringify(m?.[1])})`);
		const literal = m[1];
		if (kanji.has(literal)) fail(`KANJIDIC2: ${literal} appears twice`);
		kanji.set(literal, {
			grade: xmlInt(block, 'grade', literal),
			freq: xmlInt(block, 'freq', literal),
			old: xmlInt(block, 'jlpt', literal)
		});
	}
	if (kanji.size === 0) fail('KANJIDIC2: no <character> elements');
	return kanji;
}

/**
 * approxJlptLevels builds the approximate N5–N1 levels from Waller's lists
 * as OpenJLPT gives them ({levels, supplementary} of parseOpenJlptKanji and
 * the vocab of parseOpenJlptVocab) and KANJIDIC2: every Waller kanji at its
 * level, in file order; then, appended to their levels by frequency rank
 * (none last), then code point, each supplementary kanji at the level of the
 * easiest Waller word written with it (so the level comes from Waller, the
 * OpenJLPT Ruling), skipping words usually written in kana (uk: the JMdict
 * ids of parseJMdictUk), when that level is WORD_ROUTE_EASIEST or harder (a
 * word met at N5/N4 is met in kana; the teacher review of 2026-11-30); every
 * other kanji, these included when the route does not place them, as gapLevel
 * places it. Last, each recorded override moves its kanji to the
 * end of its level. added counts the kanji by rule: word (a Waller word
 * level), old (an old <jlpt> level), grade (the grade rule) and override.
 */
export function approxJlptLevels({ levels: waller, supplementary, vocab, uk = new Set() }, kanjidic, overrides = KANJI_OVERRIDES) {
	const levels = waller.map((level) => ({ name: level.name, entries: [...level.entries] }));
	const listed = new Set(levels.flatMap((level) => level.entries));
	const gap = new Map(levels.map((level) => [level.name, []]));
	const added = { word: 0, old: 0, grade: 0, override: 0 };
	const placed = new Set();
	const order = levels.map((level) => level.name);
	for (const ch of supplementary.keys()) {
		const level = listed.has(ch) ? null : easiestWordLevel(ch, vocab, uk);
		if (level === null || order.indexOf(level) < order.indexOf(WORD_ROUTE_EASIEST)) continue;
		gap.get(level).push({ ch, freq: kanjidic.get(ch)?.freq ?? Infinity });
		placed.add(ch);
		added.word++;
	}
	for (const [ch, info] of kanjidic) {
		if (listed.has(ch) || placed.has(ch)) continue;
		const level = gapLevel(info);
		if (level === null) continue;
		gap.get(level).push({ ch, freq: info.freq ?? Infinity });
		added[info.old !== null ? 'old' : 'grade']++;
	}
	for (const level of levels) {
		const extra = gap.get(level.name).sort((a, b) => a.freq - b.freq || a.ch.codePointAt(0) - b.ch.codePointAt(0));
		level.entries.push(...extra.map((e) => e.ch));
	}
	for (const [ch, o] of overrides) {
		const to = levels.find((level) => level.name === (typeof o === 'string' ? o : o.level));
		if (to === undefined) fail(`kanji override ${ch}: unknown level`);
		// An override moves a listed kanji; one the inputs do not list stays out.
		if (!levels.some((level) => level.entries.includes(ch))) continue;
		for (const level of levels) level.entries = level.entries.filter((e) => e !== ch);
		to.entries.push(ch);
		added.override++;
	}
	return { levels, added };
}

/** holdsOut is the calibration split: a code point that is a multiple of 5. */
const holdsOut = (ch) => ch.codePointAt(0) % 5 === 0;

/**
 * calibrate refits OLD2_N3_MAX_FREQ and GRADE_LEVEL_MAX on the training
 * part of the reference levels (Waller's lists; exhaustive search, ties to
 * the lowest value) and returns the report lines: the fitted values and the
 * agreement per level on the training and held-out kanji.
 */
export function calibrate(reference, kanjidic) {
	const ref = [];
	for (const level of reference) {
		for (const ch of level.entries) {
			const info = kanjidic.get(ch);
			if (info !== undefined) ref.push({ ch, level: level.name, ...info });
		}
	}
	const train = ref.filter((k) => !holdsOut(k.ch));
	const held = ref.filter((k) => holdsOut(k.ch));
	const score = (items, predict) => {
		const per = ['N5', 'N4', 'N3', 'N2', 'N1'].map((name) => {
			const of = items.filter((k) => k.level === name);
			return `${name} ${of.filter((k) => predict(k) === name).length}/${of.length}`;
		});
		const ok = items.filter((k) => predict(k) === k.level).length;
		const pct = items.length === 0 ? '–' : `${((100 * ok) / items.length).toFixed(1)}%`;
		return `${ok}/${items.length} (${pct}: ${per.join(', ')})`;
	};
	const best = (candidates, items, predictWith) => {
		let top;
		for (const c of candidates) {
			const ok = items.filter((k) => predictWith(c)(k) === k.level).length;
			if (top === undefined || ok > top.ok) top = { c, ok };
		}
		return top.c;
	};

	const old2 = (cut) => (k) => (k.freq !== null && k.freq <= cut ? 'N3' : 'N2');
	const cut = best(
		Array.from({ length: 2501 }, (_, i) => i),
		train.filter((k) => k.old === 2),
		old2
	);
	const oldRule = (k) => (k.old === 2 ? old2(cut)(k) : OLD_LEVEL_MAP[k.old] ?? null);

	const grades = [0, 1, 2, 3, 4, 5, 6, 8];
	const cuts = [];
	for (let a = 0; a < grades.length; a++)
		for (let b = a; b < grades.length; b++)
			for (let c = b; c < grades.length; c++)
				for (let d = c; d < grades.length; d++) cuts.push([grades[a], grades[b], grades[c], grades[d]]);
	const gradeRule = (max) => (k) => {
		if (k.freq === null) return 'N1';
		const i = max.findIndex((m) => k.grade <= m);
		return i === -1 ? 'N1' : ['N5', 'N4', 'N3', 'N2'][i];
	};
	const joyo = (k) => k.grade !== null && k.grade <= 8;
	const gradeMax = best(cuts, train.filter(joyo), gradeRule);

	return [
		`reference ${ref.length} kanji: train ${train.length}, held out ${held.length} (code point % 5 === 0)`,
		`old level 2 cut: ${cut} (constant ${OLD2_N3_MAX_FREQ})`,
		`  old 2 train   ${score(train.filter((k) => k.old === 2), old2(cut))}`,
		`  old 2 held    ${score(held.filter((k) => k.old === 2), old2(cut))}`,
		`  old map train ${score(train.filter((k) => k.old !== null), oldRule)}`,
		`  old map held  ${score(held.filter((k) => k.old !== null), oldRule)}`,
		`grade cuts N5..N2: ${gradeMax.join('/')} (constant ${GRADE_LEVEL_MAX.map(([, m]) => m).join('/')})`,
		`  jōyō train    ${score(train.filter(joyo), gradeRule(gradeMax))}`,
		`  jōyō held     ${score(held.filter(joyo), gradeRule(gradeMax))}`
	];
}

/** hskCharLevels reads hsk30-chars.csv, grouped by reading level. */
function hskCharLevels(text) {
	const rows = records(text, 'hsk30-chars.csv', ['Hanzi', 'Level']);
	const byLevel = new Map(HSK_LEVELS.map((level) => [level, []]));
	const seen = new Set();
	for (const row of rows) {
		const ch = row.Hanzi.trim();
		if (!HAN.test(ch)) fail(`hsk30-chars.csv: ${JSON.stringify(row.Hanzi)} is not one Han character`);
		if (!byLevel.has(row.Level)) fail(`hsk30-chars.csv: ${ch} has unknown level ${row.Level}`);
		if (seen.has(ch)) fail(`hsk30-chars.csv: ${ch} appears twice`);
		seen.add(ch);
		byLevel.get(row.Level).push(ch);
	}
	return {
		rows: rows.length,
		levels: HSK_LEVELS.map((level) => ({ name: hskLevelName(level), entries: byLevel.get(level) }))
	};
}

// A cleaned word form: Han characters, plus the Latin letters and digits
// of words such as 卡拉OK or T恤. The list's markup (｜ variants, （） examples,
// …, sense numbers 称1) never survives into a form.
const WORD_FORM = /^[\p{Script=Han}A-Za-z]+$/u;

/**
 * wordForms returns the simplified forms one hsk30.csv row lists: the
 * cleaned Variants (upstream's own list, without the entries it marks as
 * mere examples of a prefix or suffix) when present, else the Simplified
 * column as it is.
 */
function wordForms(row) {
	let forms;
	if (row.Variants.trim() !== '') {
		let variants;
		try {
			variants = JSON.parse(row.Variants);
		} catch (err) {
			fail(`hsk30.csv: ${row.ID}: Variants is not JSON: ${err.message}`);
		}
		forms = variants.filter((v) => !v.Example).map((v) => String(v.Simplified ?? '').trim());
	} else {
		forms = [row.Simplified.trim()];
	}
	for (const form of forms) {
		if (!WORD_FORM.test(form)) fail(`hsk30.csv: ${row.ID}: unexpected form ${JSON.stringify(form)}`);
	}
	if (forms.length === 0) fail(`hsk30.csv: ${row.ID}: no form`);
	return forms;
}

/**
 * hskWordLevels reads hsk30.csv, grouped by level, variants expanded. A
 * form keeps only the lowest level that lists it: the list repeats a word
 * for each sense or part of speech (好 at 1, 2 and 4), and an entry carries
 * one level of the scheme.
 */
export function hskWordLevels(text) {
	const rows = records(text, 'hsk30.csv', ['ID', 'Simplified', 'Level', 'Variants']);
	const byLevel = new Map(HSK_LEVELS.map((level) => [level, { entries: [], seen: new Set() }]));
	const ids = new Set();
	for (const row of rows) {
		if (ids.has(row.ID)) fail(`hsk30.csv: ${row.ID} appears twice`);
		ids.add(row.ID);
		const level = byLevel.get(row.Level);
		if (level === undefined) fail(`hsk30.csv: ${row.ID} has unknown level ${row.Level}`);
		for (const form of wordForms(row)) uniquePush(level.entries, level.seen, form);
	}
	const lower = new Set();
	let repeats = 0;
	const levels = HSK_LEVELS.map((level) => {
		const entries = byLevel.get(level).entries.filter((form) => {
			if (lower.has(form)) {
				repeats++;
				return false;
			}
			return true;
		});
		for (const form of entries) lower.add(form);
		return { name: hskLevelName(level), entries };
	});
	return { rows: rows.length, repeats, levels };
}

function sha256(buffer) {
	return createHash('sha256').update(buffer).digest('hex');
}

function json(value) {
	return `${JSON.stringify(value, null, 2)}\n`;
}

function levelsJSON(unit, levels) {
	// One level per block, one entry per line: diffs of a refreshed list
	// stay readable.
	return json({ unit, levels });
}

function countsLine(levels) {
	return levels.map((level) => `${level.name} ${level.entries.length}`).join(', ');
}

/** The marker file the standalone generators leave in a pack they wrote. */
export const GENERATED_MARKER = '.qinqin-generated';

/**
 * assertWritable refuses to replace an existing directory that was not
 * written by a generator (no marker file) or, unless allowLicense, that
 * holds a LICENSE file: an upstream licence text must never be wiped by a
 * mistyped --id or output directory. A missing or empty directory is fine.
 */
export function assertWritable(dir, { allowLicense }) {
	if (!existsSync(dir)) return;
	if (readdirSync(dir).length === 0) return;
	if (!existsSync(join(dir, GENERATED_MARKER))) {
		fail(`refusing to replace ${dir}: it was not written by a qinqin generator (no ${GENERATED_MARKER}); move or delete it yourself`);
	}
	if (!allowLicense && existsSync(join(dir, 'LICENSE'))) {
		fail(`refusing to replace ${dir}: it holds a LICENSE file, so it is not a local-only pack`);
	}
}

export async function writePack(dir, { manifest, unit, levels, license, attribution, extraFiles = {}, marker = false }) {
	await rm(dir, { recursive: true, force: true });
	await mkdir(dir, { recursive: true });
	if (marker) await writeFile(join(dir, GENERATED_MARKER), 'written by scripts/prepare-*-levels.mjs; safe to regenerate\n');
	await writeFile(join(dir, 'manifest.json'), json(manifest));
	await writeFile(join(dir, 'levels.json'), levelsJSON(unit, levels));
	// No licence text (a local-only pack) means no LICENSE file: none was granted.
	if (license !== undefined) await writeFile(join(dir, 'LICENSE'), license);
	await writeFile(join(dir, 'ATTRIBUTION.md'), attribution);
	for (const [name, content] of Object.entries(extraFiles)) await writeFile(join(dir, name), content);
}

function sumsBlock(sums, files) {
	return files.map((name) => `    ${sums[name]}  ${name}`).join('\n');
}

/**
 * readOpenJlpt reads the OpenJLPT files the level packs use (OPENJLPT_SHA256:
 * the kanji and vocabulary lists and LICENSE) from a clone of OpenJLPT,
 * warning when one differs from the pinned sum; a missing file fails before
 * anything is written. It returns the file contents and their sums, keyed by
 * their path in the clone.
 */
export async function readOpenJlpt(dir) {
	const files = {};
	const sums = {};
	for (const name of Object.keys(OPENJLPT_SHA256)) {
		try {
			files[name] = await readFile(join(dir, name));
		} catch (err) {
			fail(
				`read ${name} from ${dir} (${err.code ?? err.message}): the JLPT levels need a clone of OpenJLPT at commit ` +
					`${OPENJLPT_COMMIT} (https://github.com/evanclan/OpenJLPT; commands in scripts/prepare-level-packs.mjs)`
			);
		}
		sums[name] = sha256(files[name]);
		if (sums[name] !== OPENJLPT_SHA256[name]) {
			console.warn(`warning: OpenJLPT ${name} differs from the pinned file of commit ${OPENJLPT_COMMIT.slice(0, 7)} (sha256 ${sums[name]})`);
		}
	}
	const texts = (kind) => Object.fromEntries(JLPT_LEVELS.map((n) => [`n${n}`, files[`data/json/${kind}/n${n}.json`].toString('utf8')]));
	return { files, sums, kanjiTexts: texts('kanji'), vocabTexts: texts('vocab') };
}

/**
 * readJlptInputs reads the OpenJLPT lists (readOpenJlpt) and the bundled
 * KANJIDIC2 from <packs>/kanjidic2; a missing file fails before anything is
 * written.
 */
async function readJlptInputs(openjlpt, packs) {
	const { files, sums, kanjiTexts, vocabTexts } = await readOpenJlpt(openjlpt);
	const kanjidicDir = join(packs, 'kanjidic2');
	for (const name of ['kanjidic2.xml.gz', 'LICENSE']) {
		try {
			files[`kanjidic2/${name}`] = await readFile(join(kanjidicDir, name));
		} catch (err) {
			fail(
				`read ${name} from ${kanjidicDir} (${err.code ?? err.message}): the JLPT kanji gap fill needs the bundled ` +
					'KANJIDIC2 pack (plugins/data/kanjidic2, refreshed by scripts/fetch-seeds.sh)'
			);
		}
		sums[`kanjidic2/${name}`] = sha256(files[`kanjidic2/${name}`]);
	}
	let xml;
	try {
		xml = gunzipSync(files['kanjidic2/kanjidic2.xml.gz']).toString('utf8');
	} catch (err) {
		fail(`KANJIDIC2: ${join(kanjidicDir, 'kanjidic2.xml.gz')} is not gzip: ${err.message}`);
	}
	const created = /<date_of_creation>([^<]*)<\/date_of_creation>/.exec(xml)?.[1] ?? 'unknown date';
	const jmdictPath = join(packs, 'jmdict', 'jmdict.xml.gz');
	let jmdictXml;
	try {
		files['jmdict/jmdict.xml.gz'] = await readFile(jmdictPath);
		jmdictXml = gunzipSync(files['jmdict/jmdict.xml.gz']).toString('utf8');
	} catch (err) {
		fail(`read ${jmdictPath} (${err.code ?? err.message}): the JLPT kanji levels need the bundled JMdict (plugins/data/jmdict) to skip words usually written in kana`);
	}
	sums['jmdict/jmdict.xml.gz'] = sha256(files['jmdict/jmdict.xml.gz']);
	return {
		files,
		sums,
		waller: { ...parseOpenJlptKanji(kanjiTexts), vocab: parseOpenJlptVocab(vocabTexts), uk: parseJMdictUk(jmdictXml) },
		kanjidic: parseKanjidic2(xml),
		kanjidicDate: created
	};
}

function jlptDirs(args, usage) {
	const [openjlptArg, packsArg] = args;
	if (openjlptArg === undefined) fail(usage);
	const here = dirname(fileURLToPath(import.meta.url));
	return { openjlpt: resolve(openjlptArg), packs: resolve(packsArg ?? join(here, '..', 'plugins', 'data')) };
}

/** mainCalibrate prints the evaluation behind the gap-fill constants. */
async function mainCalibrate(args) {
	const { openjlpt, packs } = jlptDirs(args, 'usage: node scripts/prepare-level-packs.mjs --calibrate <openjlpt-dir> [<packs-dir>]');
	const { waller, kanjidic } = await readJlptInputs(openjlpt, packs);
	for (const line of calibrate(waller.levels, kanjidic)) console.log(line);
}

async function mainJlpt(args) {
	const { openjlpt, packs } = jlptDirs(args, 'usage: node scripts/prepare-level-packs.mjs <openjlpt-dir> [<packs-dir>]');
	const { files, sums, waller, kanjidic, kanjidicDate } = await readJlptInputs(openjlpt, packs);

	const base = waller.levels;
	const listed = new Set(base.flatMap((level) => level.entries));
	const { levels, added } = approxJlptLevels(waller, kanjidic);
	const perLevel = levels.map((level, i) => `${level.name} ${base[i].entries.length} + ${level.entries.length - base[i].entries.length}`).join(', ');
	const joyo = [...kanjidic].filter(([, k]) => k.grade !== null && k.grade <= 8);
	const joyoMissing = joyo.filter(([ch]) => !listed.has(ch)).length;
	const placed = new Set(levels.flatMap((level) => level.entries));
	const joyoLeft = joyo.filter(([ch]) => !placed.has(ch)).length;
	const nameKanji = base[base.length - 1].entries.filter((ch) => (kanjidic.get(ch)?.grade ?? 0) >= 9).length;
	const total = levels.reduce((n, level) => n + level.entries.length, 0);
	const viaWord = (ch) => ['N3', 'N2', 'N1'].includes(easiestWordLevel(ch, waller.vocab, waller.uk));
	const byGap = [...placed].filter((ch) => !listed.has(ch) && !KANJI_OVERRIDES.has(ch) && !(waller.supplementary.has(ch) && viaWord(ch)));
	const gapSupplementary = byGap.filter((ch) => waller.supplementary.has(ch)).length;
	const gradeEight = byGap.filter((ch) => kanjidic.get(ch)?.old === null && kanjidic.get(ch)?.grade === 8).length;

	const openjlptSource = `https://github.com/evanclan/OpenJLPT (commit ${OPENJLPT_COMMIT})`;
	await writePack(join(packs, 'jlpt-kanji'), {
		manifest: {
			id: 'jlpt-kanji',
			name: 'JLPT kanji (approximate)',
			version: `openjlpt@${OPENJLPT_COMMIT.slice(0, 7)}+kanjidic2@${kanjidicDate}`,
			type: 'levels',
			language: 'ja',
			license: 'CC BY-SA 4.0',
			attribution:
				'An approximation of the JLPT N5–N1 kanji levels (the JLPT publishes no official kanji list since 2010): ' +
				`levels from ${WALLER_CREDIT}, via ${OPENJLPT_CREDIT} (commit ${OPENJLPT_COMMIT.slice(0, 7)}); ` +
				"jōyō kanji Waller's lists omit at the level of the easiest Waller word using them; other kanji placed by qinqin " +
				'(scripts/prepare-level-packs.mjs) from KANJIDIC2 (CC BY-SA 4.0, © EDRDG) old JLPT level, school grade and frequency rank',
			notice: JLPT_KANJI_NOTICE,
			format: 'json'
		},
		unit: 'character',
		levels,
		license: files.LICENSE,
		extraFiles: { 'LICENSE-KANJIDIC2': files['kanjidic2/LICENSE'] },
		attribution: `# JLPT kanji levels (N5–N1), approximate

Kanji grouped by the current JLPT levels N5 (easiest) to N1. This is an
approximation: the Japan Foundation and JEES have published no official
kanji list since the 2010 revision of the test, so every N5–N1 kanji list is
an unofficial reconstruction. This pack follows the one most learning tools
use, Jonathan Waller's, and fills its gaps.

Levels: Jonathan Waller's JLPT Resources (tanos.co.uk),
https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/, licensed CC BY. Waller's site states
(snapshot of 2025-11-14,
https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/):
"Everything on this site (that I'm not selling), is licenced under Creative
Commons "BY". Basically this means... use anything here however you like
(commercial or non-commercial), but credit my site. (A link would be nice.)"
Every kanji on Waller's lists keeps Waller's level here.

Read from OpenJLPT, ${openjlptSource}, licensed CC BY-SA 4.0 (see
LICENSE in this directory, copied verbatim from the OpenJLPT repository):
\`data/json/kanji/n5.json\` … \`n1.json\` (Waller's kanji, and the jōyō kanji
Waller's lists omit, marked \`supplementary\`) and \`data/json/vocab/n5.json\`
… \`n1.json\` (Waller's word levels). OpenJLPT's NOTICE.md credits Waller's
lists for the level assignments.

Gap fill: KANJIDIC2 (dated ${kanjidicDate}), © Electronic Dictionary Research
and Development Group (EDRDG), https://www.edrdg.org/wiki/index.php/KANJIDIC_Project,
licensed under CC BY-SA 4.0 (EDRDG licence statement:
https://www.edrdg.org/edrdg/licence.html; see LICENSE-KANJIDIC2 in this
directory, copied from the bundled kanjidic2 pack).

This pack is shared under CC BY-SA 4.0 (ShareAlike from OpenJLPT and
KANJIDIC2). Whoever redistributes it keeps these credits (Waller's site with
a link, OpenJLPT, KANJIDIC2) and shares changes under CC BY-SA 4.0.

Compared with KANJIDIC2, Waller's lists leave ${joyoMissing} of the
${joyo.length} jōyō kanji in no level, among them the common 分, 誰 and 頃,
and Waller's N1 holds ${nameKanji} jinmeiyō (name) kanji such as 伊, 智, 弘 and 彦.
\`scripts/prepare-level-packs.mjs\` places each kanji Waller's lists omit,
in this order:

w. A kanji OpenJLPT marks \`supplementary\` (a jōyō kanji missing from
   Waller's lists, by OpenJLPT's count; 凄 is not jōyō) takes the level of
   the easiest word on Waller's lists written with it when that is
   ${WORD_ROUTE_EASIEST} or harder: a word met at N5 or N4 is met in kana, so such a kanji
   goes by the rules below (誰, 丈, 分). Words JMdict marks as usually written
   in kana (貼る, 無くす, 凄い) do not count. ${added.word} kanji
   (頃, 謎, 鍋 N3; 枕, 餅 N2). The other ${gapSupplementary} go by the rules below
   (OpenJLPT puts them at N1 or at their kana word's level).
a. A kanji with a pre-2010 four-level JLPT level in KANJIDIC2 (\`<jlpt>\`):
   4 → N5, 3 → N4, 1 → N1; 2 → N3 when its newspaper frequency rank
   (\`<freq>\`) is ${OLD2_N3_MAX_FREQ} or better, else (or with no rank) N2.
   ${added.old} kanji.
b. Else a jōyō kanji (\`<grade>\` 1–8), by school grade:
   ${GRADE_LEVEL_MAX.map(([level, max]) => `grade ≤ ${max} → ${level}`).join(', ')},
   higher grades (6, and 8 for the secondary-school jōyō kanji) → N1;
   with no frequency rank → N1. ${added.grade} kanji.
c. Anything else (jinmeiyō name kanji, kanji with no grade) is not listed.

The thresholds of a and b were calibrated against Waller's lists themselves
(their ${listed.size} kanji are the reference; 20% held out by code point); the
evaluation is recorded next to the constants in the script and reproduced by
\`node scripts/prepare-level-packs.mjs --calibrate <openjlpt-dir>\`. Every
reference kanji also has an old KANJIDIC2 level, so these are measurements
on kanji like the ones rule a places, not like the ones rule b places. On
the held-out kanji the old-level mapping agrees with Waller on about
four in five. The grade rule agrees on about three in five, but that was
measured on kanji that have an old level; rule b places only kanji without
one, ${gradeEight} of them grade 8 (mostly 2010 jōyō additions such as 闇
and 鍵 that no Waller word is written with), all at N1.
Treat a derived level as a rough guide. ${joyoLeft === 0 ? 'Every jōyō kanji now has a level.' : `${joyoLeft} jōyō kanji still have no level.`}

Recorded overrides (applied last, ${added.override}): ${[...KANJI_OVERRIDES].map(([ch, o]) => `${ch} → ${o.level} (${o.reason})`).join('; ')}.

Order: each level lists Waller's kanji in OpenJLPT's file order, then the
added kanji by frequency rank (none last), then code point. ${total} kanji;
levels (Waller + added): ${perLevel}.

Input files (SHA-256):

${sumsBlock(sums, [...Object.keys(OPENJLPT_SHA256).filter((n) => n.startsWith('data/json/kanji/') || n.startsWith('data/json/vocab/')), 'LICENSE', 'kanjidic2/kanjidic2.xml.gz', 'kanjidic2/LICENSE', 'jmdict/jmdict.xml.gz'])}
`
	});

	console.log(`jlpt-kanji: ${total} kanji; ${countsLine(levels)}`);
	console.log(`  Waller ${listed.size}; added ${added.word} by a Waller word level, ${added.old} by old JLPT level, ${added.grade} by grade, ${added.override} by override; per level (Waller + added): ${perLevel}`);
}

/**
 * mainHsk converts the optional, local-only HSK 3.0 packs. They are not
 * bundled in the repository (unclear licence, see HSK30_CAVEAT).
 */
async function mainHsk(args) {
	const [hskArg, localArg] = args;
	if (hskArg === undefined) {
		fail('usage: node scripts/prepare-level-packs.mjs --hsk <hsk-dir> [<local-packs-dir>]');
	}
	const here = dirname(fileURLToPath(import.meta.url));
	const upstream = resolve(hskArg);
	const packs = resolve(localArg ?? join(here, '..', 'plugins', 'data-local'));

	const files = {};
	const sums = {};
	const hskFiles = Object.keys(PINNED_HSK_SHA256);
	for (const name of hskFiles) {
		try {
			files[name] = await readFile(join(upstream, name));
		} catch {
			fail(
				`${name} is missing in ${upstream}. HSK 3.0 is not bundled; download hsk30.csv, hsk30-chars.csv ` +
					'and LICENSE (saved as hsk30-LICENSE) from https://github.com/ivankra/hsk30 first (commands in this ' +
					"script's header)"
			);
		}
		sums[name] = sha256(files[name]);
		if (sums[name] !== PINNED_HSK_SHA256[name]) {
			console.warn(`prepare-level-packs: warning: ${name} differs from the pinned upstream file (sha256 ${sums[name]})`);
		}
	}
	const text = (name) => stripBOM(files[name].toString('utf8'));
	const chars = hskCharLevels(text('hsk30-chars.csv'));
	const words = hskWordLevels(text('hsk30.csv'));

	const hsk30Source = `https://github.com/ivankra/hsk30 (commit ${HSK30_COMMIT})`;
	const hsk30Version = `hsk30@${HSK30_COMMIT.slice(0, 7)}`;
	const hskAttribution =
		'NOT BUNDLED, local use only. ' +
		'ivankra/hsk30 (LICENSE: MIT, © 2023 Ivan Krasilnikov, © 2021 Shawky, © 2021 Pleco Inc.), ' +
		'derived from elkmovie/hsk30 and shawkynasr/HSK-official-Query-System (MIT-labelled), ' +
		'copies of the PRC Ministry of Education HSK 3.0 standard (2021) and the HSK website; ' +
		'the ministry claims copyright in the original, so the status is uncertain (see ATTRIBUTION.md)';

		const hskCommon = `Source: ${hsk30Source}.

Licence: the hsk30 LICENSE file is the MIT licence (Copyright (c) 2023 Ivan
Krasilnikov, (c) 2021 Shawky, (c) 2021 Pleco Inc.); see LICENSE in this
directory for the full text, copied verbatim from the upstream repository.

Status: NOT BUNDLED with qinqin, local use only. This pack was generated
locally by the user and must not be committed or redistributed.

Provenance and caveat: ${HSK30_CAVEAT}

The underlying list is the HSK 3.0 standard in the PRC Ministry of
Education document the hsk30 README links (moe.gov.cn, March 2021). qinqin
is not affiliated with the HSK or its publishers, and these packs are not
an official release.`;

	await writePack(join(packs, 'hsk30-chars'), {
		manifest: {
			id: 'hsk30-chars',
			name: 'HSK 3.0 (characters)',
			version: hsk30Version,
			type: 'levels',
			language: 'zh',
			license: 'MIT',
			attribution: hskAttribution,
			notice: HSK30_NOTICE,
			format: 'json'
		},
		unit: 'character',
		levels: chars.levels,
		license: files['hsk30-LICENSE'],
		attribution: `# HSK 3.0 characters

The 3,000 characters of the HSK 3.0 standard, grouped by reading level
(HSK 1–6 and the combined 7–9 band), from \`hsk30-chars.csv\`.

${hskCommon}

Conversion (\`scripts/prepare-level-packs.mjs\`): the \`Level\` column (the
reading level: the level a character first appears at in the word list)
picks the level; \`WritingLevel\` and the other columns are not used. One
entry per character in file order. ${chars.rows} characters; levels:
${countsLine(chars.levels)}.

Input files (SHA-256):

${sumsBlock(sums, hskFiles)}
`
	});

	const formCount = words.levels.reduce((sum, level) => sum + level.entries.length, 0);
	await writePack(join(packs, 'hsk30-words'), {
		manifest: {
			id: 'hsk30-words',
			name: 'HSK 3.0 (words)',
			version: hsk30Version,
			type: 'levels',
			language: 'zh',
			license: 'MIT',
			attribution: hskAttribution,
			notice: HSK30_NOTICE,
			format: 'json'
		},
		unit: 'word',
		levels: words.levels,
		license: files['hsk30-LICENSE'],
		attribution: `# HSK 3.0 words

The 11,092 words of the HSK 3.0 standard, levels HSK 1–6 and the combined
7–9 band, in simplified characters, from \`hsk30.csv\`.

${hskCommon}

Conversion (\`scripts/prepare-level-packs.mjs\`): the \`Level\` column picks
the level. A row with a \`Variants\` list contributes each listed simplified
variant (爸爸 and 爸; 有点儿 and 有一点儿; 称 for 称1) except the ones upstream
marks as mere examples of a prefix or suffix (第二 for 第); any other row
contributes its \`Simplified\` form. A form keeps only the lowest level that
lists it, once: the list repeats a word per sense or part of speech (好 at
HSK 1, 2 and 4), and an entry carries one level of the scheme (${words.repeats}
repeats dropped). ${words.rows} rows give ${formCount} forms; levels:
${countsLine(words.levels)}.

Input files (SHA-256):

${sumsBlock(sums, hskFiles)}
`
	});

	console.log(`hsk30-chars: ${chars.rows} characters; ${countsLine(chars.levels)}`);
	console.log(`hsk30-words: ${words.rows} rows, ${formCount} forms; ${countsLine(words.levels)}`);
	console.log(`written to ${packs} (not bundled, local use only)`);
}

async function main() {
	const args = process.argv.slice(2);
	if (args[0] === '--hsk') return mainHsk(args.slice(1));
	if (args[0] === '--calibrate') return mainCalibrate(args.slice(1));
	return mainJlpt(args);
}

// Run only as a script: the tests import the parsing helpers.
if (process.argv[1] !== undefined && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) {
	try {
		await main();
	} catch (err) {
		if (!(err instanceof PackError)) throw err;
		console.error(`prepare-level-packs: ${err.message}`);
		process.exit(1);
	}
}
