#!/usr/bin/env node
// Build plugins/data/ja-sentences-openjlpt and plugins/data/ja-glosses-openjlpt
// from OpenJLPT's vocabulary (https://github.com/evanclan/OpenJLPT, CC BY-SA
// 4.0) at the commit scripts/prepare-level-packs.mjs pins (#373,
// docs/superpowers/plans/2026-12-01-373-openjlpt-more.md):
//
//   - ja-sentences-openjlpt (type sentences): the Tatoeba example sentences
//     OpenJLPT gives each word (up to two; CC BY 2.0 FR), filed under the word
//     by its form and reading, each with its Tatoeba id, and the kana reading
//     from OpenJLPT's furigana ({漢字|かな}) only where OpenJLPT gives one;
//   - ja-glosses-openjlpt (type dictionary, format glosses-json): Jonathan
//     Waller's English glosses (CC BY, credit tanos.co.uk) as OpenJLPT gives
//     them, most important first, the short meaning of the word.
//
// Usage:
//
//   node scripts/build-openjlpt-words.mjs --openjlpt <dir> [--check] [--out <dir>]
//
// --openjlpt is a checkout of OpenJLPT at OPENJLPT_COMMIT (never committed);
// only data/json/vocab/n5..n1.json and LICENSE are read, as data, and each
// must have its pinned SHA-256 (OPENJLPT_SHA256). Romaji is never read. The
// bundled plugins/data/jmdict names the JMdict word each line is filed under
// (fileUnder), as scripts/prepare-jlpt-words.mjs matches Waller's words.
// scripts/openjlpt-words/skip.tsv lists the sentences the teacher review
// leaves out; scripts/openjlpt-words/glosses.tsv the short meanings the review
// of #383 corrects or leaves out. --out (default plugins/data) is where the two pack directories go. --check
// builds in memory and fails when a committed file differs.
import { createHash } from 'node:crypto';
import { mkdir, readFile, writeFile } from 'node:fs/promises';
import { join, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

import { gunzipSync } from 'node:zlib';

import { readingFromFurigana } from './build-openjlpt-grammar.mjs';
import { findEntry, idReadingFits, jmdictIndex, listEntry, parseJMdict } from './prepare-jlpt-words.mjs';
import { OPENJLPT_COMMIT, OPENJLPT_SHA256 } from './prepare-level-packs.mjs';

export class WordsError extends Error {}

function fail(message) {
	throw new WordsError(message);
}

export const SENTENCES_PACK = 'ja-sentences-openjlpt';
export const GLOSSES_PACK = 'ja-glosses-openjlpt';
const LEVELS = ['N5', 'N4', 'N3', 'N2', 'N1'];

// The server's limits for a sentence and a gloss line (sentences.go, dict/glosses.go).
const MAX_SENTENCE = 500;
const MAX_GLOSS = 300;
const MAX_GLOSSES = 20;
const CONTROL = /[\u0000-\u001f\u007f-\u009f]/;

const runes = (s) => Array.from(s).length;

function text(at, s, max) {
	if (typeof s !== 'string' || s.trim() === '') fail(`${at}: is required`);
	if (CONTROL.test(s)) fail(`${at}: contains a control character`);
	if (runes(s) > max) fail(`${at}: ${runes(s)} characters, at most ${max}`);
	return s.trim();
}

function head(v, file) {
	if (v === null || typeof v !== 'object' || Array.isArray(v)) fail(`${file}: a word must be an object`);
	const word = text(`${file}: word ${JSON.stringify(v.id)}`, v.word, 100);
	const reading = text(`${file}: ${word}.reading`, v.reading, 100);
	return { word, reading };
}

/**
 * sentenceGroup is the word's group of sentences.json: its form, its reading
 * (the import resolves by both) and its examples in OpenJLPT's order, each
 * with its Tatoeba id, its sentence and translation, and the kana reading of
 * OpenJLPT's furigana where OpenJLPT gives one that fits the sentence
 * (readingFromFurigana); null for a word without examples.
 */
export function sentenceGroup(v, file) {
	const { word, reading } = head(v, file);
	if (v.examples === undefined || v.examples === null) return null;
	if (!Array.isArray(v.examples)) fail(`${file}: ${word}.examples: want a list`);
	if (v.examples.length === 0) return null;
	const sentences = v.examples.map((e, i) => {
		const at = `${file}: ${word}.examples[${i}]`;
		if (e === null || typeof e !== 'object') fail(`${at}: must be an object`);
		if (!Number.isInteger(e.tatoeba_id) || e.tatoeba_id < 1) fail(`${at}: tatoeba_id is required`);
		const hanzi = text(`${at}.ja`, e.ja, MAX_SENTENCE);
		const translation = text(`${at}.en`, e.en, MAX_SENTENCE);
		const s = { id: e.tatoeba_id, hanzi };
		const pinyin = e.furigana === undefined ? '' : readingFromFurigana(e.furigana, hanzi);
		if (pinyin !== '') s.pinyin = pinyin;
		s.translation = translation;
		return s;
	});
	return { word, reading, sentences };
}

/**
 * fileUnder is the form and reading a word's group and gloss line name, so the
 * import (lexicon BestWordReading) resolves them to the JMdict word OpenJLPT
 * means: the entry OpenJLPT's jmdict_id names when it has the word's reading
 * (idReadingFits), else the one its form and reading name (findEntry, as
 * jlpt-words matches Waller's words), written as jlpt-words writes it
 * (listEntry: OpenJLPT's kana あびる is JMdict's 浴びる). Without a match, or
 * without a JMdict index, OpenJLPT's own form and reading. `by` says which.
 */
export function fileUnder(v, index) {
	const own = { word: v.word.trim(), reading: v.reading.trim() };
	if (!index) return { ...own, by: 'none' };
	let entry = Number.isInteger(v.jmdict_id) ? index.bySeq.get(v.jmdict_id) : undefined;
	let by = 'id';
	if (!entry || !idReadingFits(entry, own.reading)) {
		entry = findEntry(own.word, own.word === own.reading ? '' : own.reading, index).entry ?? undefined;
		by = 'form';
	}
	if (!entry) return { ...own, by: 'none' };
	const item = listEntry(entry, index);
	return typeof item === 'string' ? { word: item, reading: item, by } : { word: item.form, reading: item.reading, by };
}

/** glossLine is the word's line of glosses.json: Waller's meanings, most important first (shortMeanings). */
export function glossLine(v, file) {
	const { word, reading } = head(v, file);
	if (!Array.isArray(v.meanings) || v.meanings.length < 1 || v.meanings.length > MAX_GLOSSES) {
		fail(`${file}: ${word}.meanings: want 1 to ${MAX_GLOSSES}`);
	}
	const glosses = shortMeanings(v.meanings.map((m, i) => text(`${file}: ${word}.meanings[${i}]`, m, MAX_GLOSS)));
	if (glosses.length === 0) fail(`${file}: ${word}.meanings: nothing left after tidying`);
	return { word, reading, glosses };
}

/** How many of Waller's meanings a short meaning keeps (#383): a card line, not the dictionary (JMdict is a tap away). */
export const MAX_SHORT = 5;

/**
 * tidyGloss rewrites Waller's notation for a learner (#383): "(abbreviation) Friday" is "Friday" (the abbreviation
 * note says only that 金曜 is short for 金曜日), the idiom mark "id" goes, and "(neg)" says what it means.
 */
export function tidyGloss(g) {
	return g
		.replace(/^\(abbreviation\)\s*/u, '')
		.replace(/\s*\(abbreviation\)$/u, '')
		.replace(/,\s*id\)/gu, ')')
		.replace(/\s*\(id\)/gu, '')
		.replace(/\(neg\)/gu, '(with a negative)')
		.trim();
}

/** shortMeanings: the meanings tidied (tidyGloss), each once (case aside), at most MAX_SHORT, in Waller's order. */
export function shortMeanings(glosses) {
	const out = [];
	const seen = new Set();
	for (const g of glosses.map(tidyGloss)) {
		const key = g.toLowerCase();
		if (g === '' || seen.has(key)) continue;
		seen.add(key);
		out.push(g);
	}
	return out.slice(0, MAX_SHORT);
}

/**
 * parseGlossFixes reads scripts/openjlpt-words/glosses.tsv: the short meanings a review found wrong or misleading
 * (#383), by the word and reading the line is filed under, each with qinqin's own meanings (" | " between them) or
 * "-" to leave the word without a short meaning (its card shows JMdict), and why. Returns key -> {word, reading,
 * glosses (null to drop), why}.
 */
export function parseGlossFixes(tsv) {
	const out = new Map();
	tsv.split('\n').forEach((line, i) => {
		if (line.trim() === '' || line.startsWith('#')) return;
		const cols = line.split('\t').map((c) => c.trim());
		if (cols.length !== 4 || cols.some((c) => c === '')) fail(`glosses.tsv line ${i + 1}: want <word>\t<reading>\t<meanings | …, or ->\t<why>`);
		const [word, reading, meanings, why] = cols;
		const key = `${word}\u0000${reading}`;
		if (out.has(key)) fail(`glosses.tsv line ${i + 1}: ${word} ${reading} is listed twice`);
		let glosses = null;
		if (meanings !== '-') {
			glosses = meanings.split(' | ').map((g, j) => text(`glosses.tsv line ${i + 1} meaning ${j + 1}`, g, MAX_GLOSS));
			if (glosses.length > MAX_SHORT) fail(`glosses.tsv line ${i + 1}: ${glosses.length} meanings, at most ${MAX_SHORT}`);
		}
		out.set(key, { word, reading, glosses, why });
	});
	return out;
}

/**
 * parseSkip reads scripts/openjlpt-words/skip.tsv: the sentences qinqin's
 * teacher review leaves out (tatoeba id, the word it is filed under, why), as
 * id -> {word, why}. Leaving a sentence out changes no text.
 */
export function parseSkip(tsv) {
	const out = new Map();
	tsv.split('\n').forEach((line, i) => {
		if (line.trim() === '' || line.startsWith('#')) return;
		const cols = line.split('\t');
		const id = Number(cols[0]);
		if (cols.length !== 3 || !Number.isInteger(id) || id < 1 || cols[1].trim() === '' || cols[2].trim() === '') {
			fail(`skip.tsv line ${i + 1}: want <tatoeba id>\t<word>\t<why>`);
		}
		if (out.has(id)) fail(`skip.tsv line ${i + 1}: ${id} is listed twice`);
		out.set(id, { word: cols[1].trim(), why: cols[2].trim() });
	});
	return out;
}

/** fixesTagOf: the first 7 hex digits of the SHA-256 of the corrections, one `word\treading\tmeanings` line each. */
export function fixesTagOf(fixes) {
	const text = [...fixes.values()].map((f) => `${f.word}\t${f.reading}\t${f.glosses === null ? '-' : f.glosses.join(' | ')}\n`).join('');
	return sha256(Buffer.from(text, 'utf8')).slice(0, 7);
}

function sha256(buf) {
	return createHash('sha256').update(buf).digest('hex');
}

const WALLER = "Jonathan Waller's JLPT Resources (tanos.co.uk, https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/), CC BY";
const OPENJLPT = 'OpenJLPT (https://github.com/evanclan/OpenJLPT), OpenJLPT contributors, CC BY-SA 4.0';

export function sentencesManifest(commit, release) {
	const short = commit.slice(0, 7);
	return {
		id: SENTENCES_PACK,
		name: 'Word example sentences (OpenJLPT, Tatoeba)',
		version: `openjlpt@${short}`,
		type: 'sentences',
		language: 'ja',
		format: 'json',
		license: 'CC BY-SA 4.0 (OpenJLPT: the choice of sentences and the furigana readings); sentences CC BY 2.0 FR (Tatoeba)',
		attribution: `Example sentences from Tatoeba (https://tatoeba.org) and its contributors, CC BY 2.0 FR, each credited with its Tatoeba id and page; chosen for each JLPT word, with furigana readings, by ${OPENJLPT}, release ${release} (commit ${short}). Converted for qinqin.`,
		notice:
			`Example sentences for JLPT words from [OpenJLPT](https://github.com/evanclan/OpenJLPT) (release ${release}, commit ${short}), released under [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/); this pack is shared under the same licence. The sentences and their English translations come from [Tatoeba](https://tatoeba.org) (the Tanaka Corpus) and are written by Tatoeba's contributors under [CC BY 2.0 FR](https://creativecommons.org/licenses/by/2.0/fr/). Each sentence shows its Tatoeba id, linked to its page on Tatoeba, which names its contributor.\n\n` +
			`OpenJLPT chose up to two sentences per word and gave furigana where every reading was certain; qinqin shows that reading and leaves the others to its own readings. qinqin files each sentence under the dictionary word with the same form and reading. Not reviewed by a native speaker for qinqin.`
	};
}

/**
 * glossesManifest: the pack's manifest. fixesTag names the reviewed corrections (#383, the first 7 hex digits of
 * glosses.tsv's lines as read), so a change of them is a new version that reaches installed servers ('' without).
 */
export function glossesManifest(commit, release, fixesTag = '') {
	const short = commit.slice(0, 7);
	return {
		id: GLOSSES_PACK,
		name: 'Short meanings (JLPT words, Waller via OpenJLPT)',
		version: `openjlpt@${short}${fixesTag ? `+fixes@${fixesTag}` : ''}`,
		type: 'dictionary',
		language: 'ja',
		format: 'glosses-json',
		license: 'CC-BY-SA-4.0',
		attribution: `Short English meanings of JLPT words from ${WALLER}, as read from ${OPENJLPT}, release ${release} (commit ${short}), which repaired some from JMdict (EDRDG, CC BY-SA 4.0). Converted for qinqin${fixesTag ? ', with its notation tidied and some meanings corrected after review (qinqin contributors, CC BY-SA 4.0)' : ''}.`,
		notice:
			`Short English meanings of the words on Jonathan Waller's JLPT lists ([tanos.co.uk](https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/), CC BY: "use anything here however you like … but credit my site"), as [OpenJLPT](https://github.com/evanclan/OpenJLPT) (release ${release}, commit ${short}) gives them under [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/), most important first; OpenJLPT repaired some from [JMdict](https://www.edrdg.org/) (EDRDG, CC BY-SA 4.0). This pack is shared under CC BY-SA 4.0.${fixesTag ? ' qinqin tidied the notation for cards and corrected meanings a review found wrong or misleading, following JMdict.' : ''}\n\n` +
			`qinqin adds them to the dictionary word with the same form and reading and shows them first on cards and in the lookup popup, with the other dictionaries' meanings behind "more"; the entry page shows every dictionary in full. Hide this dictionary in a workspace's settings to see the full meanings in the popup again.`
	};
}

function attribution({ title, lines, sums, commit, release, counts }) {
	return [
		`# ${title}`,
		'',
		...lines,
		'',
		`Source: OpenJLPT ${release}, https://github.com/evanclan/OpenJLPT, commit ${commit}, files and SHA-256:`,
		'',
		...Object.entries(sums).map(([name, sum]) => `- \`${name}\`: ${sum}`),
		'',
		`Contents: ${counts}`,
		'',
		'Built by `node scripts/build-openjlpt-words.mjs --openjlpt <dir>` (a re-run on the same input gives the same bytes;',
		'`--check` compares); never edited by hand. See `docs/sources.md` and `LICENSING.md`.',
		''
	].join('\n');
}

const json = (v) => `${JSON.stringify(v, null, 2)}\n`;
const lines = (key, list) => `{"${key}":[\n${list.map((x) => JSON.stringify(x)).join(',\n')}\n]}\n`;

/**
 * buildPacks reads the pinned vocabulary files, checks them, and writes (or
 * with check compares) the two packs under outDir. Every word of OpenJLPT
 * counts in perLevel (its meta.json counts); a word whose form and reading an
 * easier level already listed adds its unseen sentences to that group and no
 * second gloss line (repeats).
 */
export async function buildPacks({ openjlptDir, outDir, pins = OPENJLPT_SHA256, commit = OPENJLPT_COMMIT, release = '0.3.0', skip = new Map(), fixes = new Map(), jmdict = null, jmdictNote = '', check = false }) {
	const sums = {};
	const read = async (rel) => {
		const buf = await readFile(join(openjlptDir, ...rel.split('/')));
		const want = pins[rel];
		if (sha256(buf) !== want) fail(`${rel}: SHA-256 ${sha256(buf)} is not the pin's ${want} (update OPENJLPT_SHA256 deliberately)`);
		sums[rel] = want;
		return buf;
	};
	const perLevel = {};
	const groups = new Map();
	const glossLines = new Map();
	let words = 0;
	let withExamples = 0;
	let repeats = 0;
	const left = new Set();
	const filed = { id: 0, form: 0, none: 0 };
	for (const level of LEVELS) {
		const rel = `data/json/vocab/${level.toLowerCase()}.json`;
		const file = `${level.toLowerCase()}.json`;
		let list;
		try {
			list = JSON.parse((await read(rel)).toString('utf8'));
		} catch (err) {
			if (err instanceof WordsError) throw err;
			fail(`${rel}: not valid JSON: ${err.message}`);
		}
		if (!Array.isArray(list)) fail(`${rel}: want a list of words`);
		perLevel[level] = list.length;
		for (const v of list) {
			if (v?.level !== level) fail(`${file}: ${JSON.stringify(v?.word)} says level ${JSON.stringify(v?.level)}`);
			words++;
			const g = sentenceGroup(v, file);
			const line = glossLine(v, file);
			const key = `${line.word}\u0000${line.reading}`;
			const at = fileUnder(v, jmdict);
			filed[at.by]++;
			line.word = at.word;
			line.reading = at.reading;
			if (g !== null) {
				g.word = at.word;
				g.reading = at.reading;
			}
			// One short meaning per word and reading as filed (#383): two OpenJLPT words filed under one JMdict word
			// (未だ いまだ under 未だ まだ, 開ける "to dawn" under 開ける) keep the easier level's line.
			const lineKey = `${line.word}\u0000${line.reading}`;
			if (glossLines.has(lineKey)) repeats++;
			else glossLines.set(lineKey, line);
			if (g === null) continue;
			withExamples++;
			g.sentences = g.sentences.filter((x) => {
				const out = skip.get(x.id);
				if (out === undefined || out.word !== v.word.trim()) return true;
				left.add(x.id);
				return false;
			});
			if (g.sentences.length === 0) continue;
			const have = groups.get(key);
			if (!have) {
				groups.set(key, g);
				continue;
			}
			for (const s of g.sentences) if (!have.sentences.some((x) => x.id === s.id)) have.sentences.push(s);
		}
	}
	const license = await read('LICENSE');
	for (const [id, { word }] of skip) if (!left.has(id)) fail(`skip.tsv: ${id} is not a sentence of ${word} (any more)`);
	let fixed = 0;
	let dropped = 0;
	for (const [key, fix] of fixes) {
		const line = glossLines.get(key);
		if (!line) fail(`glosses.tsv: ${fix.word} ${fix.reading} has no short meaning (any more)`);
		if (fix.glosses === null) {
			glossLines.delete(key);
			dropped++;
		} else {
			line.glosses = fix.glosses;
			fixed++;
		}
	}

	const sentenceGroups = [...groups.values()];
	const sentences = sentenceGroups.reduce((n, g) => n + g.sentences.length, 0);
	const withReading = sentenceGroups.reduce((n, g) => n + g.sentences.filter((s) => s.pinyin !== undefined).length, 0);
	const result = { perLevel, words, withExamples, groups: sentenceGroups.length, sentences, withReading, glosses: glossLines.size, repeats, skipped: left.size, fixed, dropped, filed };
	const levelCounts = LEVELS.map((l) => `${l} ${perLevel[l]}`).join(', ');
	const short = commit.slice(0, 7);

	const files = {
		[SENTENCES_PACK]: {
			'manifest.json': json(sentencesManifest(commit, release)),
			'sentences.json': lines('entries', sentenceGroups),
			LICENSE: license,
			'LICENSE-TATOEBA':
				'The sentences and their English translations in sentences.json come from Tatoeba (https://tatoeba.org) and are\n' +
				"licensed by their contributors under the Creative Commons Attribution 2.0 France licence (CC BY 2.0 FR). As that\n" +
				"licence allows (section 4a), this file gives its Uniform Resource Identifier instead of a copy:\n\n" +
				'    https://creativecommons.org/licenses/by/2.0/fr/legalcode\n\n' +
				'Each sentence carries its Tatoeba id ("id" in sentences.json); its page, which names its contributor, is\n' +
				'https://tatoeba.org/sentences/show/<id>, and qinqin shows the id, linked to that page, with the sentence.\n\n' +
				'The choice of sentences and the readings ("pinyin", from OpenJLPT\'s furigana) are OpenJLPT\'s, CC BY-SA 4.0; its\n' +
				'legal code is LICENSE.\n',
			'ATTRIBUTION.md': attribution({
				title: 'Word example sentences (OpenJLPT, Tatoeba)',
				lines: [
					'Example sentences for the words on the JLPT lists, as OpenJLPT gives them (up to two per word).',
					'',
					'- Sentences and translations: Tatoeba (https://tatoeba.org), the Tanaka Corpus, by Tatoeba\'s contributors, CC BY 2.0 FR',
					'  (https://creativecommons.org/licenses/by/2.0/fr/; `LICENSE-TATOEBA`). Each sentence keeps its Tatoeba id (`id`),',
					'  and qinqin shows it as "Tatoeba #<id>" linked to https://tatoeba.org/sentences/show/<id>, the page that names its',
					'  contributor. OpenJLPT gives no owner and no translation id, so none is shown.',
					`- Choice of sentences and furigana readings: ${OPENJLPT} (\`LICENSE\`). The reading (\`pinyin\`) is OpenJLPT's`,
					'  furigana with the ruby notation removed, kept only where OpenJLPT gives furigana and its base text is the sentence;',
					'  romaji is not used.',
					"- Changes: converted to qinqin's sentences pack format; each group names the JMdict word OpenJLPT means (by its",
					`  jmdict_id, else its form and reading) by the form and reading qinqin's import resolves to it${jmdictNote}, and qinqin`,
					`  files its sentences under that word. Nothing of the text is changed; ${left.size} sentences a`,
					'  teacher review found wrong or unsuitable for learners are left out (`scripts/openjlpt-words/skip.tsv`).',
					'- Licence of this pack: CC BY-SA 4.0 (ShareAlike from OpenJLPT); the sentences themselves stay CC BY 2.0 FR.'
				],
				sums: { 'data/json/vocab/n5.json': sums['data/json/vocab/n5.json'], 'data/json/vocab/n4.json': sums['data/json/vocab/n4.json'], 'data/json/vocab/n3.json': sums['data/json/vocab/n3.json'], 'data/json/vocab/n2.json': sums['data/json/vocab/n2.json'], 'data/json/vocab/n1.json': sums['data/json/vocab/n1.json'], LICENSE: sums.LICENSE },
				commit,
				release,
				counts: `${sentences} sentences (${withReading} with a reading) under ${sentenceGroups.length} words, ${left.size} left out; OpenJLPT lists ${words} words (${levelCounts}), ${withExamples} with examples.`
			})
		},
		[GLOSSES_PACK]: {
			'manifest.json': json(glossesManifest(commit, release, fixes.size > 0 ? fixesTagOf(fixes) : '')),
			'glosses.json': lines('entries', [...glossLines.values()]),
			LICENSE: license,
			'ATTRIBUTION.md': attribution({
				title: 'Short meanings (JLPT words, Waller via OpenJLPT)',
				lines: [
					"Short English meanings of the words on Jonathan Waller's JLPT lists, most important first.",
					'',
					`- Meanings: ${WALLER}. Waller's site states (snapshot of 2025-11-14,`,
					'  https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/): "Everything on this site (that I\'m not',
					'  selling), is licenced under Creative Commons "BY". Basically this means... use anything here however you like',
					'  (commercial or non-commercial), but credit my site. (A link would be nice.)"',
					`- Read from ${OPENJLPT} (\`LICENSE\`), which cleaned Waller's lists up and repaired truncated glosses from JMdict`,
					'  (EDRDG, https://www.edrdg.org/, CC BY-SA 4.0).',
					"- Changes: converted to qinqin's glosses-json format (word, reading, glosses). Each line names the JMdict word",
					`  OpenJLPT means (by its jmdict_id, else its form and reading)${jmdictNote}; qinqin adds it as one sense to that`,
					`  word, one line per word and reading (the easiest level's). Waller's notation is tidied ("(abbreviation)" and the`,
					`  idiom mark "id" dropped, "(neg)" spelled out), a meaning given twice is kept once, and at most ${MAX_SHORT} are kept.`,
					`  ${fixed} lines a review found wrong or misleading carry qinqin's own meanings instead, and ${dropped} are left out`,
					'  (`scripts/openjlpt-words/glosses.tsv`, CC BY-SA 4.0 with this pack).',
					'- Licence of this pack: CC BY-SA 4.0 (ShareAlike from OpenJLPT); credit tanos.co.uk and OpenJLPT.'
				],
				sums: { 'data/json/vocab/n5.json': sums['data/json/vocab/n5.json'], 'data/json/vocab/n4.json': sums['data/json/vocab/n4.json'], 'data/json/vocab/n3.json': sums['data/json/vocab/n3.json'], 'data/json/vocab/n2.json': sums['data/json/vocab/n2.json'], 'data/json/vocab/n1.json': sums['data/json/vocab/n1.json'], LICENSE: sums.LICENSE },
				commit,
				release,
				counts: `${glossLines.size} words (${repeats} repeats of an easier level's word left out, ${fixed} meanings corrected, ${dropped} left out after review); OpenJLPT lists ${words} words (${levelCounts}).`
			})
		}
	};
	for (const [pack, packFiles] of Object.entries(files)) {
		const dir = join(outDir, pack);
		if (!check) await mkdir(dir, { recursive: true });
		for (const [name, content] of Object.entries(packFiles)) {
			const want = Buffer.isBuffer(content) ? content : Buffer.from(content, 'utf8');
			if (check) {
				let have = Buffer.alloc(0);
				try {
					have = await readFile(join(dir, name));
				} catch {
					// missing counts as stale
				}
				if (!have.equals(want)) fail(`${pack}/${name} is stale: run node scripts/build-openjlpt-words.mjs --openjlpt <dir> (openjlpt@${short})`);
			} else {
				await writeFile(join(dir, name), want);
			}
		}
	}
	return result;
}

async function main(argv) {
	const args = [...argv];
	const flag = (name) => {
		const i = args.indexOf(name);
		if (i < 0) return '';
		const value = args[i + 1] ?? '';
		if (!value || value.startsWith('--')) fail(`${name} needs a value`);
		args.splice(i, 2);
		return value;
	};
	const openjlpt = flag('--openjlpt');
	const out = flag('--out');
	const check = args.includes('--check');
	if (!openjlpt || args.some((a) => a !== '--check')) fail('usage: node scripts/build-openjlpt-words.mjs --openjlpt <dir> [--check] [--out <dir>]');
	const root = fileURLToPath(new URL('..', import.meta.url));
	const outDir = out ? resolve(out) : join(root, 'plugins', 'data');
	const skip = parseSkip(await readFile(join(root, 'scripts', 'openjlpt-words', 'skip.tsv'), 'utf8'));
	const fixes = parseGlossFixes(await readFile(join(root, 'scripts', 'openjlpt-words', 'glosses.tsv'), 'utf8'));
	const jmdictDir = join(root, 'plugins', 'data', 'jmdict');
	const gz = await readFile(join(jmdictDir, 'jmdict.xml.gz'));
	const version = JSON.parse(await readFile(join(jmdictDir, 'manifest.json'), 'utf8')).version;
	const jmdict = jmdictIndex(parseJMdict(gunzipSync(gz).toString('utf8')));
	const jmdictNote = ` (JMdict ${version}, EDRDG, CC BY-SA 4.0, plugins/data/jmdict/jmdict.xml.gz SHA-256 ${sha256(gz)})`;
	const r = await buildPacks({ openjlptDir: resolve(openjlpt), outDir, skip, fixes, jmdict, jmdictNote, check });
	const levels = Object.entries(r.perLevel).map(([k, v]) => `${k} ${v}`).join(', ');
	console.log(`${r.words} words (${levels}), ${r.withExamples} with examples`);
	console.log(`${SENTENCES_PACK}: ${r.sentences} sentences (${r.withReading} with a reading) under ${r.groups} words, ${r.skipped} left out (skip.tsv)`);
	console.log(`${GLOSSES_PACK}: ${r.glosses} words (${r.repeats} repeats left out, ${r.fixed} corrected, ${r.dropped} left out by glosses.tsv)`);
	console.log(`filed under JMdict words: ${r.filed.id} by jmdict_id, ${r.filed.form} by form and reading, ${r.filed.none} as OpenJLPT writes them`);
	console.log(check ? `${outDir} is current` : `wrote ${outDir}`);
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? '').href) {
	main(process.argv.slice(2)).catch((err) => {
		console.error(err instanceof WordsError ? `build-openjlpt-words: ${err.message}` : err);
		process.exit(1);
	});
}
