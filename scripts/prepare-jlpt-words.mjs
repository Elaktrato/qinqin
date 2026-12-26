#!/usr/bin/env node
// Build the approximate JLPT word list, the bundled levels pack jlpt-words
// (≈ N5 … ≈ N1): Jonathan Waller's word levels where he lists a word, and
// qinqin's estimate for the rest (#219; OpenJLPT plan 2026-11-30).
//
// Usage:
//   node scripts/prepare-jlpt-words.mjs --openjlpt <dir> [--packs <dir>] [--lists <dir>] [--out <dir>]
//   node scripts/prepare-jlpt-words.mjs --calibrate [--openjlpt <dir>] [--packs <dir>] [--lists <dir>]
//
// Inputs bundled under <packs> (default plugins/data); nothing here touches
// the network:
//   jiten-frequency/freq.csv.gz  Jiten word frequency ranks (CC BY-SA 4.0)
//   jmdict/jmdict.xml.gz         JMdict (CC BY-SA 4.0, EDRDG)
//   jlpt-kanji/levels.json       the approximate JLPT kanji levels
//                                (Waller's levels via OpenJLPT + KANJIDIC2, CC BY-SA 4.0)
//   joyo-grades/levels.json      the jōyō kanji (KANJIDIC2, CC BY-SA 4.0)
// with their LICENSE files and manifest versions, and the project lists in
// <lists> (default scripts/jlpt-words: core.tsv, grammar.tsv, anchors.tsv,
// CC BY-SA 4.0). And, outside the repository, a clone of OpenJLPT (CC BY-SA
// 4.0) at the commit scripts/prepare-level-packs.mjs pins (--openjlpt <dir>;
// only data/json/vocab/n5.json … n1.json and LICENSE are read, nothing is
// executed). It (re)writes <out>/jlpt-words (default <out> = <packs>); the
// pack is only written with --openjlpt.
//
// No official JLPT vocabulary list has been published since 2010. The
// levels, in this order:
//   - the core list scripts/jlpt-words/core.tsv (N5/N4 textbook words,
//     written for qinqin, CC BY-SA 4.0) sets its words' level directly;
//   - a word on Waller's lists (openjlptLevels: matched by OpenJLPT's
//     jmdict_id, else by form and reading; unmatched and ambiguous words go
//     to UNMATCHED.tsv, never guessed) keeps Waller's level;
//   - every other word gets the estimate (levelFor; the #219 teacher review
//     set its rules):
//   - one Jiten rank is one word, matched to the JMdict entry that has most
//     of its rows as a written form with that reading (matchRank); ranks no
//     entry matches go to UNMATCHED.tsv, never guessed;
//   - grammar pieces, set phrases, written numbers, noise and one-kana
//     fragments are left out (dropReason, scripts/jlpt-words/grammar.tsv);
//   - the Jiten rank level is the primary signal (thresholds R5 < … < R1;
//     beyond R1 a word is out unless JMdict counts it among its 6,000 most
//     frequent newspaper words);
//   - harder kanji (jlpt-kanji) raise a word by one level at most, and not
//     at all when JMdict gives it a priority tag; kana, usually-kana, ateji
//     and non-jōyō spellings count as kana words;
//   - JMdict priority tags lift a word (priorityLift); slang, colloquial
//     words and interjections go no easier than ≈ N3.
// scripts/jlpt-words/anchors.tsv lists words with the hardest level they may
// get: a regression check of the estimate, reported by the CLI and asserted
// by the tests (on the estimate alone, without OpenJLPT).
//
// --calibrate prints the cumulative fit of the cuts and, with --openjlpt,
// the cuts fitted on 80 % of Waller's words (calibrateWithBase) with the
// per-level agreement on the training and the held-out words, for those cuts
// and for the shipped ones (THRESHOLDS, SHIPPED_CUTS).
//
// The output depends only on the input files: a re-run reproduces the pack
// byte for byte.
import { createHash } from 'node:crypto';
import { readFile, writeFile } from 'node:fs/promises';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { gunzipSync } from 'node:zlib';
import { levelsJSON } from './prepare-hsk-syllabus.mjs';
import {
	OPENJLPT_COMMIT,
	OPENJLPT_CREDIT,
	OPENJLPT_SHA256,
	PackError,
	WALLER_CREDIT,
	parseOpenJlptVocab,
	readOpenJlpt,
	records,
	writePack
} from './prepare-level-packs.mjs';

/** The level names, easiest first: "≈" says they are an estimate. */
export const LEVEL_NAMES = ['≈ N5', '≈ N4', '≈ N3', '≈ N2', '≈ N1'];
const KEYS = ['R5', 'R4', 'R3', 'R2', 'R1'];

/**
 * TARGET_CUMULATIVE are the commonly cited cumulative sizes of the JLPT
 * vocabulary (about 800 words at N5, 1,500 up to N4, 3,700 up to N3, 6,000
 * up to N2 and 10,000 up to N1): sizes, not a list, and the only outside
 * information the estimate uses.
 */
export const TARGET_CUMULATIVE = [800, 1500, 3700, 6000, 10000];

/**
 * THRESHOLDS are the Jiten rank cuts (rank ≤ R5 → ≈ N5, … ≤ R1 → ≈ N1) of
 * the estimate, which places the words neither on Waller's lists nor in the
 * core. R5–R2 are fitted to agree with Waller's levels (calibrateWithBase);
 * R1 is fitted so the whole list, Waller's words included, holds the
 * commonly cited 10,000 words (fitR1). `--calibrate --openjlpt <dir>` prints
 * the fits and the checks again.
 *
 * Fitted 2026-11-30 on jiten-frequency 2026-11-12, JMdict 2026-11-11,
 * jlpt-kanji openjlpt@0d1d341+kanjidic2@2026-11-11, OpenJLPT 0d1d341 and the
 * project lists (core 632 words, floor 649, junk 143). Exact agreement of the
 * estimate (the core switched off; a word it leaves out counts as ≈ N1) with
 * Waller's level, on the 7,494 Waller words Jiten ranks, split by JMdict
 * sequence number (holdsOut): 5,989 train, 1,505 held out.
 *   - These cuts: train 2,699 (45.1 %), held out 665 (44.2 %: ≈ N5 5/140,
 *     ≈ N4 41/133, ≈ N3 206/356, ≈ N2 57/319, ≈ N1 356/557).
 *   - The cumulative fit shipped before (R5 1407, R4 2432, R3 5180, R2 7928,
 *     R1 10466): train 2,461 (41.1 %), held out 631 (41.9 %: ≈ N5 5/140,
 *     ≈ N4 69/133, ≈ N3 217/356, ≈ N2 58/319, ≈ N1 282/557).
 * The held-out agreement is better, so these cuts ship (the OpenJLPT plan's
 * Ruling); they are tighter, so a word Waller does not list goes harder (his
 * lists hold the common words). Both agreements are low below ≈ N1: outside
 * the core the estimate places nothing at ≈ N5 but function words
 * (NONCORE_FLOOR), and a media frequency rank is a weak signal for the JLPT
 * levels. Waller's words keep his level, so the cuts only place the words he
 * does not list (2,280 in the pack). R1 is not searched: searched, it runs to
 * the end of the frequency list (every word Jiten ranks would be in).
 * Checks of the estimate alone (no ground truth exists; see the #219 and #350
 * plans), reported by --calibrate and asserted by the tests: anchors
 * (scripts/jlpt-words/anchors.tsv) 106 of 106; core words placed by the rules
 * alone 327 of 629 (52.0 %) within one level (72.9 % with the previous cuts). The 2026-11-30 teacher review
 * (the hard-kanji bump skips any word usually written in kana) left the held-out agreement unchanged, so the
 * cuts were not refitted.
 */
export const THRESHOLDS = { R5: 896, R4: 1073, R3: 2739, R2: 3881, R1: 6087 };

/** SHIPPED_CUTS names the fit THRESHOLDS comes from: 'cumulative' (fitThresholds) or 'base' (calibrateWithBase). */
export const SHIPPED_CUTS = 'base';

/** The credit of the lists the project writes. */
const PROJECT_CREDIT = 'qinqin contributors, CC BY-SA 4.0';

export const JLPT_WORDS_NOTICE =
	'The JLPT word levels are approximate: no official JLPT vocabulary list has been published since 2010. ' +
	"About 7,700 words take their level from [Jonathan Waller's JLPT Resources](https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/) " +
	'(CC BY), the community lists most learning tools use, as cleaned up by ' +
	'[OpenJLPT](https://github.com/evanclan/OpenJLPT) (CC BY-SA 4.0). About 630 basic textbook words have their ' +
	'≈ N5 or ≈ N4 level set directly, from a list written for qinqin (CC BY-SA 4.0) and reviewed by agents; it ' +
	'overrides Waller where the reviewers placed a basic word easier or harder, and a short list of corrections from a ' +
	'teacher review comes first (counters such as 枚 and 回 at ≈ N5, 自信 at ≈ N3). The other words are an estimate ' +
	"qinqin computes from data it already bundles: a word's level comes mainly from how often it is used " +
	'([Jiten](https://jiten.moe/frequency-dictionaries) frequency ranks, CC BY-SA 4.0, with the rank cuts fitted ' +
	"to agree with Waller's levels). A word JMdict marks as basic and common goes one or two levels easier, to " +
	'≈ N3 at most. Hard kanji (from the JLPT kanji list) make a word one level harder at most, and only when ' +
	'JMdict does not mark it as common. Estimated words are ≈ N4 or harder, except particles and other function ' +
	'words; slang, rude and derogatory words, violence, fantasy and other words the reviewers found too advanced ' +
	'for beginners are ≈ N3 or harder, and entries that are no vocabulary are left out (lists reviewed by agents). ' +
	'The words and readings are ' +
	'[JMdict](https://www.edrdg.org/wiki/index.php/JMdict-EDICT_Dictionary_Project) entries (CC BY-SA 4.0, ' +
	'EDRDG). About 10,000 words in all, as commonly cited for N1; a word can be a level off. The list is CC BY-SA 4.0.';

const HAN = /\p{Script=Han}/u;
const ITERATION_MARK = '々';

function fail(message) {
	throw new PackError(message);
}

// ---- parsing

/**
 * parseJiten reads freq.csv (term,reading,rank) into one group per rank,
 * ranks ascending, rows in file order: one rank is one word.
 */
export function parseJiten(text) {
	const rows = records(text, 'freq.csv', ['term', 'reading', 'rank']);
	const byRank = new Map();
	for (const row of rows) {
		const rank = Number(row.rank);
		if (!Number.isInteger(rank) || rank < 1) fail(`freq.csv: rank ${JSON.stringify(row.rank)} of ${row.term} is not a positive integer`);
		if (!byRank.has(rank)) byRank.set(rank, []);
		byRank.get(rank).push({ term: row.term.trim(), reading: row.reading.trim() });
	}
	return [...byRank.keys()].sort((a, b) => a - b).map((rank) => ({ rank, rows: byRank.get(rank) }));
}

const xmlText = (s) =>
	s
		.replace(/&lt;/g, '<')
		.replace(/&gt;/g, '>')
		.replace(/&quot;/g, '"')
		.replace(/&apos;/g, "'")
		.replace(/&amp;/g, '&')
		.trim();
const tags = (body, tag) => [...body.matchAll(new RegExp(`<${tag}>([^<]*)</${tag}>`, 'g'))].map((m) => xmlText(m[1]));
const entities = (body, tag) => [...body.matchAll(new RegExp(`<${tag}>&([^;<]+);</${tag}>`, 'g'))].map((m) => m[1]);

/**
 * parseJMdict reads JMdict XML into entries: seq, kebs [{text, inf}], rebs
 * [{text, inf, restr, nokanji}], uk (the first sense is tagged "usually
 * written using kana alone"), pri (the number of priority tags, used to
 * break ties), tags (the priority tags: news1, ichi1, nf07 …), misc and pos
 * (the sense tags and parts of speech of all senses), firstMisc and firstPos
 * (those of the first sense, the word's main use) and expOnly (every sense
 * is an expression, `exp`).
 */
export function parseJMdict(xml) {
	const out = [];
	for (const chunk of xml.split('<entry>').slice(1)) {
		const body = chunk.slice(0, chunk.indexOf('</entry>'));
		const seq = Number(/<ent_seq>(\d+)<\/ent_seq>/.exec(body)?.[1]);
		if (!seq) continue;
		const kebs = [...body.matchAll(/<k_ele>([\s\S]*?)<\/k_ele>/g)]
			.map((m) => ({ text: tags(m[1], 'keb')[0] ?? '', inf: entities(m[1], 'ke_inf') }))
			.filter((k) => k.text !== '');
		const rebs = [...body.matchAll(/<r_ele>([\s\S]*?)<\/r_ele>/g)]
			.map((m) => ({
				text: tags(m[1], 'reb')[0] ?? '',
				inf: entities(m[1], 're_inf'),
				restr: tags(m[1], 're_restr'),
				nokanji: m[1].includes('<re_nokanji')
			}))
			.filter((r) => r.text !== '');
		if (rebs.length === 0) continue;
		const senses = [...body.matchAll(/<sense>([\s\S]*?)<\/sense>/g)].map((m) => m[1]);
		const uk = entities(senses[0] ?? '', 'misc').includes('uk');
		const pri = (body.match(/<(ke|re)_pri>/g) ?? []).length;
		// A sense without <pos> has the part of speech of the sense before it.
		let pos = [];
		let expOnly = senses.length > 0;
		for (const sense of senses) {
			const own = entities(sense, 'pos');
			if (own.length > 0) pos = own;
			if (pos.length === 0 || pos.some((p) => p !== 'exp')) expOnly = false;
		}
		const misc = new Set(senses.flatMap((sense) => entities(sense, 'misc')));
		const posSet = new Set();
		let last = [];
		for (const sense of senses) {
			const own = entities(sense, 'pos');
			if (own.length > 0) last = own;
			last.forEach((p) => posSet.add(p));
		}
		const priTags = new Set([...body.matchAll(/<(?:ke|re)_pri>([^<]+)<\/(?:ke|re)_pri>/g)].map((m) => m[1]));
		const firstMisc = new Set(entities(senses[0] ?? '', 'misc'));
		const firstPos = new Set(entities(senses[0] ?? '', 'pos'));
		out.push({ seq, kebs, rebs, uk, pri, expOnly, tags: priTags, misc, pos: posSet, firstMisc, firstPos });
	}
	return out;
}

/** readsAs reports whether reading r applies to kanji form keb. */
const readsAs = (r, keb) => !r.nokanji && (r.restr.length === 0 || r.restr.includes(keb));

/**
 * jmdictIndex indexes the entries by "form\treading" (every kanji form with
 * every reading that applies to it), by kana ("\treading": every reading),
 * by sequence number and by written form (byForm: every kanji form).
 */
export function jmdictIndex(entries) {
	const byKey = new Map();
	const bySeq = new Map();
	const byForm = new Map();
	const add = (key, e) => {
		const list = byKey.get(key);
		if (!list) byKey.set(key, [e]);
		else if (!list.includes(e)) list.push(e);
	};
	for (const e of entries) {
		bySeq.set(e.seq, e);
		for (const k of e.kebs) {
			if (!byForm.has(k.text)) byForm.set(k.text, []);
			byForm.get(k.text).push(e);
		}
		for (const r of e.rebs) {
			add(`\t${r.text}`, e);
			for (const k of e.kebs) if (readsAs(r, k.text)) add(`${k.text}\t${r.text}`, e);
		}
	}
	return { byKey, bySeq, byForm };
}

/**
 * kanaWritten: a word read and written in kana: no kanji form but
 * search-only ones (the particle の, searchable as 乃 or 之), or usually kana.
 */
const kanaWritten = (e) => e.uk || !e.kebs.some((k) => !k.inf.includes('sK'));

/**
 * candidates returns the entries one row names: a row with a reading by its
 * form and reading, a kana row (no reading) by its kana.
 */
function candidates(row, index) {
	return index.byKey.get(row.reading ? `${row.term}\t${row.reading}` : `\t${row.term}`) ?? [];
}

/**
 * pick chooses among scored candidates: most rows first, then kana-written
 * entries, then more priority tags, then the lowest sequence number.
 * ambiguous when the best two tie on the number of rows.
 */
function pick(scores) {
	const ranked = [...scores.entries()].sort(
		([a, sa], [b, sb]) => sb - sa || Number(kanaWritten(b)) - Number(kanaWritten(a)) || b.pri - a.pri || a.seq - b.seq
	);
	if (ranked.length === 0) return { entry: null, ambiguous: false };
	return { entry: ranked[0][0], ambiguous: ranked.length > 1 && ranked[1][1] === ranked[0][1] };
}

/** matchRank matches the rows of one Jiten rank to one JMdict entry. */
export function matchRank(rows, index) {
	const scores = new Map();
	for (const row of rows) for (const e of candidates(row, index)) scores.set(e, (scores.get(e) ?? 0) + 1);
	return pick(scores);
}

/**
 * matchWords matches every Jiten rank: words [{rank, entry}] (an entry
 * matched by several ranks keeps its best rank), unmatched [{rank, rows}]
 * and the counts of ambiguous matches and repeated entries.
 */
export function matchWords(jiten, index) {
	const words = [];
	const unmatched = [];
	const seen = new Set();
	let ambiguous = 0;
	let repeats = 0;
	for (const { rank, rows } of jiten) {
		const m = matchRank(rows, index);
		if (!m.entry) {
			unmatched.push({ rank, rows });
			continue;
		}
		if (m.ambiguous) ambiguous++;
		if (seen.has(m.entry.seq)) {
			repeats++;
			continue;
		}
		seen.add(m.entry.seq);
		words.push({ rank, entry: m.entry });
	}
	return { words, unmatched, ambiguous, repeats };
}

const OFF_FORM = new Set(['sK', 'iK', 'oK', 'rK']);
const OFF_READING = new Set(['sk', 'ik', 'ok', 'rk']);

/** headForm is the entry's written form: its first kanji form that is not search-only, irregular, outdated or rare. */
function headForm(e) {
	return (e.kebs.find((k) => !k.inf.some((i) => OFF_FORM.has(i))) ?? e.kebs.find((k) => !k.inf.includes('sK')) ?? e.kebs[0])?.text;
}

/**
 * wordEntry is the word's levels.json entry: {form, reading} for a word
 * with a kanji form (the importer matches both), its kana for a kana-only
 * word.
 */
export function wordEntry(e) {
	const form = headForm(e);
	if (form === undefined) return e.rebs[0].text;
	const fits = e.rebs.filter((r) => readsAs(r, form));
	const reading = (fits.find((r) => !r.inf.some((i) => OFF_READING.has(i))) ?? fits[0] ?? e.rebs[0]).text;
	return { form, reading };
}

/**
 * importerScore approximates how the server's level import ranks the
 * entries that share a written form and reading (lexicon BestWordReading:
 * usually-kana entries with a priority first, then the priority score,
 * then the entry id): [uk with a priority, the best score of its priority
 * tags (tier 1 60, tier 2 30, nf01–nf24 100–77, nf25–nf48 53–30)].
 */
function importerScore(e) {
	let score = 0;
	for (const t of e.tags) {
		if (['news1', 'ichi1', 'spec1', 'gai1'].includes(t)) score = Math.max(score, 60);
		else if (['news2', 'ichi2', 'spec2', 'gai2'].includes(t)) score = Math.max(score, 30);
		else if (/^nf\d\d$/.test(t)) {
			const n = Number(t.slice(2));
			score = Math.max(score, n <= 24 ? 101 - n : 78 - n);
		}
	}
	return [Number(e.uk && score > 0), score];
}

/** importerPick is the entry the level import resolves form + reading to, among the JMdict entries (see importerScore). */
function importerPick(form, reading, index) {
	const found = (index.byForm?.get(form) ?? []).filter((e) => e.rebs.some((r) => r.text === reading));
	const searchOnly = (e) => Number(e.kebs.some((k) => k.text === form && k.inf.includes('sK')));
	return [...found].sort((a, b) => {
		const [x, y] = [importerScore(a), importerScore(b)];
		return searchOnly(a) - searchOnly(b) || y[0] - x[0] || y[1] - x[1] || a.seq - b.seq;
	})[0];
}

/**
 * listEntry is the word's levels.json entry (#350): wordEntry, unless the
 * import would resolve that form and reading to another entry that also has
 * them (駆ける/かける is a form of 翔る too, which ranks first): then the first
 * other usual written form, with a reading that applies to it, that the
 * import resolves to this entry (駈ける); without one, wordEntry all the same.
 */
export function listEntry(e, index) {
	const item = wordEntry(e);
	if (typeof item === 'string' || !index?.byForm) return item;
	if (importerPick(item.form, item.reading, index) === e) return item;
	for (const k of e.kebs) {
		if (k.text === item.form || k.inf.some((i) => OFF_FORM.has(i))) continue;
		const r = e.rebs.find((r) => readsAs(r, k.text) && !r.inf.some((i) => OFF_READING.has(i)));
		if (r && importerPick(k.text, r.text, index) === e) return { form: k.text, reading: r.text };
	}
	return item;
}

/** kanjiLevelMap reads a jlpt-kanji levels.json: kanji → level index (0 = N5). */
export function kanjiLevelMap(levels) {
	const map = new Map();
	if (!Array.isArray(levels?.levels) || levels.levels.length !== LEVEL_NAMES.length) {
		fail(`jlpt-kanji levels.json: want ${LEVEL_NAMES.length} levels, N5 first`);
	}
	levels.levels.forEach((level, i) => {
		for (const ch of level.entries) if (!map.has(ch)) map.set(ch, i);
	});
	return map;
}

// ---- the rules

/**
 * kanjiLevel is the hardest jlpt-kanji level among the kanji of the word's
 * written form (a jōyō kanji without a JLPT level counts as N1, index 4; 々 is
 * ignored), or null for a word read as a kana word: kana-only or usually
 * kana (為る, する), an ateji spelling (綺麗), or one with a kanji outside
 * the jōyō set `joyo` (when given): its kanji say nothing about how hard the
 * word is to learn.
 */
export function kanjiLevel(e, kanji, joyo = null) {
	// Usually kana in any sense (お婆ちゃん): the kanji say nothing (teacher review 2026-11-30).
	if (kanaWritten(e) || e.misc?.has('uk')) return null;
	const head = e.kebs.find((k) => k.text === headForm(e));
	if (head?.inf.includes('ateji')) return null;
	let level = null;
	for (const ch of headForm(e)) {
		if (ch === ITERATION_MARK || !HAN.test(ch)) continue;
		if (joyo && !joyo.has(ch)) return null;
		level = Math.max(level ?? 0, kanji.get(ch) ?? LEVEL_NAMES.length - 1);
	}
	return level;
}

/** rankLevel is the level of a Jiten rank, or null beyond R1. */
export function rankLevel(rank, thresholds) {
	const i = KEYS.findIndex((key) => rank <= thresholds[key]);
	return i < 0 ? null : i;
}

/** nfOf is the entry's best newspaper frequency band (nf01 = the 500 most frequent words), Infinity without one. */
const nfOf = (e) => Math.min(Infinity, ...[...e.tags].filter((t) => /^nf\d\d$/.test(t)).map((t) => Number(t.slice(2))));

/**
 * LIFT_NF is the newspaper band (nf01 = the 500 most frequent newspaper
 * words) up to which a word on JMdict's basic list (ichi1) is placed one
 * level easier than its Jiten rank says (priorityLift); spec1 and gai1
 * (common loanwords: タクシー, レストラン) words are too.
 *
 * The #219 review asked for hard caps instead: nf01–nf06 → at most ≈ N4, and
 * news1 / ichi1 / spec1 / nf01–nf12 → at most ≈ N3. Measured on the bundled
 * data (2026-11-28) they cannot meet the commonly cited sizes: they cap about
 * 1,600 of the list's words at ≈ N4 and 6,300 at ≈ N3, against 1,500 and
 * 3,700 words up to those levels, and they fill ≈ N4 and ≈ N3 with newspaper
 * terms (首相, 知事, 民間, 癒着) while the rank cuts collapse (R3 = R4 = 739,
 * so 風呂 fell to ≈ N2). Tighter caps (ichi1 with nf01–nf03 → ≈ N4, ichi1
 * with nf04–nf12 → ≈ N3) still collapsed the cuts. A lift keeps the review's
 * intent (common daily-life words are easier than media frequency says)
 * and leaves the frequent words where the rank puts them; the core list sets
 * the basic N5/N4 words outright. Measured variants (core words placed by the
 * rules alone, within one level of their core level): this lift 87.8 %; one
 * level only 85.5 %; lifting into ≈ N5 too 87.8 % with ≈ N5 at 1,974 words;
 * no lift 58 %. The blind teacher spot check then showed lifted newspaper
 * words far too easy (急性, 麻薬 and 名目 at ≈ N3, both teachers N1): the lift
 * stops at ≈ N3 (LIFT_FROM) and needs the word to rank at ≈ N2 or harder.
 */
export const LIFT_NF = 12;
/** LIFT2_NF: up to this band a basic (ichi1) word is lifted two levels (今月, 図書館, 銀行). */
export const LIFT2_NF = 6;
/** LIFT_FROM: only a word the rank puts at ≈ N2 or harder is lifted, and no easier than ≈ N3. */
export const LIFT_FROM = 3;
/**
 * NONCORE_FLOOR: a word outside the core list goes no easier than ≈ N4, except
 * a kana function word (pronoun, conjunction, auxiliary: これ, でも). The blind teacher spot check of 2026-11-28 put the non-core words the
 * rank alone made ≈ N5 (先輩, 平気, 程度, 更に, 意外, 母親) mostly at N3: the
 * N5 vocabulary is the textbook core, and frequency in media does not make a
 * word N5.
 */
export const NONCORE_FLOOR = 1;
const FUNCTION_POS = ['pn', 'conj', 'aux', 'aux-v', 'aux-adj', 'cop'];
const functionWord = (e) => kanaWritten(e) && FUNCTION_POS.some((p) => e.firstPos.has(p));

/**
 * priorityLift is how many levels easier JMdict's priority tags place a
 * word: 2 for a word on JMdict's basic list (ichi1) within nf01–LIFT2_NF;
 * 1 within nf01–LIFT_NF, or tagged spec1 or gai1; else 0. It counters the
 * media skew of the Jiten ranks (銀行, 郵便局 and 切符 rank low there, slang
 * ranks high).
 */
export function priorityLift(e) {
	const basic = e.tags.has('ichi1') || e.tags.has('spec1') || e.tags.has('gai1');
	if (!basic) return 0;
	const nf = nfOf(e);
	if (e.tags.has('ichi1') && nf <= LIFT2_NF) return 2;
	return nf <= LIFT_NF || e.tags.has('spec1') || e.tags.has('gai1') ? 1 : 0;
}

/**
 * GRAMMAR_HEAD is the first kana of a grammar expression: an `exp`-only
 * entry read with a particle or the copula first (のだ, ですか, として,
 * にとって, だろう) is a grammar pattern, which the JLPT tests as grammar,
 * not vocabulary, unless JMdict writes it with a kanji first (初めまして,
 * 申し訳ありません, 何も, 構わない): then it is a word or a set phrase.
 */
const GRAMMAR_HEAD = /^[のにとでかがはもをへだなや]/u;
/** SET_PHRASE: an `exp`-only phrase of a word, a particle and a verb (言葉を失う, 口を出す, 役に立てる). */
const SET_PHRASE = /\p{Script=Han}[\p{Script=Hiragana}]*?(?:を|が|に(?=\p{Script=Han}))./u;
const DIGIT = /[0-9０-９]/u;
const NOISE = /(.)\1\1/u;
/** COUNTED: a numeral and a counter (十人, 一台, 一ヶ月, 三回): a counted amount, not a word to study. */
const COUNTED = /^[一二三四五六七八九十百千万何数]+(?:人|台|枚|本|匹|冊|個|回|階|歳|才|年|ヶ月|か月|カ月|ヵ月|月|日|時|分|秒|円|杯|軒|頭|羽|週間|時間|年間|日間|度|番|件|点|名|位|号|代|曲|話|発|歩|部|着|足)$/u;
/** BASIC_TAGS: JMdict's basic-list and common-word tags; an expression without one is not a vocabulary word. */
const BASIC_TAGS = ['ichi1', 'spec1', 'spec2', 'news1'];
/** CLIPPED: a kana word that starts with a small kana or ends in a small っ (っつ, ゲッ, あっ): a sound, not a word. */
const CLIPPED = /^[っッゃゅょぁぃぅぇぉャュョァィゥェォ]|[っッ]$/u;
const SMALL_KANA = /[ゃゅょぁぃぅぇぉゎャュョァィゥェォヮ]/gu;
const KANA = /^[\p{Script=Hiragana}\p{Script=Katakana}ー]+$/u;

/** ARCHAIC: the first-sense tags of a word left out as archaic (#350). */
const ARCHAIC = ['arch', 'obs'];

/** kanaText is the text a kana-written word is read as: its first reading. */
const kanaText = (e) => e.rebs[0].text;

/**
 * dropReason says why an entry is left out of the list, or null (#219
 * review): a grammar piece on the project's list (`grammar list`, the
 * curated scripts/jlpt-words/grammar.tsv), a grammar expression
 * (GRAMMAR_HEAD), a set phrase (SET_PHRASE), a written number or counted
 * amount (５分, 十人: `number`), a word on the reviewed junk list
 * (scripts/jlpt-words/junk.tsv: `junk list`), an archaic or obsolete main
 * sense (`archaic`), an expression JMdict does not count as common
 * (`expression`), a particle (`particle`), noise (repeated letters, あああ; a clipped sound, っつ, ゲッ) or a one-kana fragment
 * that is not a particle (げ, ちょ: `fragment`).
 */
export function dropReason(e, ctx) {
	if (ctx.junk?.has(e.seq)) return 'junk list';
	if (ctx.grammar?.has(e.seq)) return 'grammar list';
	// An archaic or obsolete main sense (寇する, ござる): a kana row of the
	// frequency list matched an old word; no learner studies it (#350).
	if (ARCHAIC.some((m) => e.firstMisc?.has(m))) return 'archaic';
	const kanjiFirst = e.kebs.some((k) => !k.inf.includes('sK') && HAN.test(k.text[0]));
	if (e.expOnly && GRAMMAR_HEAD.test(kanaText(e)) && !kanjiFirst) return 'grammar';
	const form = headForm(e) ?? kanaText(e);
	if (e.expOnly && SET_PHRASE.test(form)) return 'phrase';
	if (DIGIT.test(form) || COUNTED.test(form)) return 'number';
	// An expression JMdict does not count among its common words is an
	// inflected form or a loose phrase (死んでいる, どうしたん, もう無理), not a word.
	if (e.expOnly && !BASIC_TAGS.some((t) => e.tags.has(t))) return 'expression';
	// A particle (な, ね, よ) is grammar: the JLPT does not list it as vocabulary.
	if (kanaWritten(e) && e.firstPos.size > 0 && [...e.firstPos].every((p) => p === 'prt')) return 'particle';
	if (NOISE.test(kanaText(e)) || NOISE.test(form)) return 'noise';
	if (kanaWritten(e) && CLIPPED.test(kanaText(e))) return 'noise';
	const kana = kanaText(e);
	if (kanaWritten(e) && KANA.test(kana) && kana.replace(SMALL_KANA, '').length === 1 && !e.pos.has('prt')) return 'fragment';
	return null;
}

/**
 * REGISTER_MISC: a word whose main (first) sense is slang, vulgar,
 * derogatory (あいつ, やがる: #350) or colloquial goes no easier than ≈ N3
 * (#219 review), a function word too; so does an interjection
 * that is not on JMdict's basic lists (はい and ええ are ichi1, あっ and うわ are
 * not). Only the first sense counts: 行く and 手 have a colloquial sense too.
 */
const REGISTER_MISC = ['vulg', 'derog', 'sl', 'col', 'm-sl', 'net-sl'];
const registerFloor = (e) =>
	REGISTER_MISC.some((m) => e.firstMisc.has(m)) || (e.firstPos.has('int') && !e.tags.has('ichi1') && !e.tags.has('spec1'));

/**
 * prepareWord reads off an entry everything levelFor needs, once: its rank,
 * kanji level, priority lift, whether it has any priority tag (pri), is on
 * JMdict's basic list among its 6,000 most frequent newspaper words (news:
 * such a word gets in even beyond R1), takes the register floor, its level
 * on the reviewed floor list (min), why it is dropped, and its core level.
 */
export function prepareWord({ rank, entry }, ctx) {
	return {
		rank,
		entry,
		k: kanjiLevel(entry, ctx.kanji, ctx.joyo),
		lift: priorityLift(entry),
		pri: entry.tags.size > 0,
		news: nfOf(entry) <= LIFT_NF && entry.tags.has('ichi1'),
		floor: registerFloor(entry),
		min: ctx.floorList?.get(entry.seq) ?? null,
		fn: functionWord(entry),
		drop: dropReason(entry, ctx),
		core: ctx.core?.get(entry.seq) ?? null,
		override: ctx.override?.get(entry.seq) ?? null
	};
}

/**
 * levelFor places a prepared word (#219 review rules), or null when it is
 * not listed:
 *   1. a core word takes its core level, always (useCore: false switches the
 *      core off, to measure the estimate on it);
 *   2. a dropped word is out;
 *   3. the Jiten rank level is the primary signal; beyond R1 a word is out
 *      unless it is a `news` word (then it starts at ≈ N1);
 *   4. kanji harder than that raise it by ONE level at most, and not at all
 *      when JMdict gives the word any priority tag;
 *   5. JMdict's priority tags lift a word the rank puts at ≈ N2 or harder
 *      one or two levels easier, to ≈ N3 at most (priorityLift);
 *   6. outside the core, no easier than ≈ N4 except kana function words
 *      (NONCORE_FLOOR);
 *   7. slang, derogatory and colloquial words and interjections go no
 *      easier than ≈ N3;
 *   8. a word on the reviewed floor list (scripts/jlpt-words/floor.tsv:
 *      violence, fantasy, rough speech: 殺す, 魔法, お前) goes no easier than
 *      its level there (#350).
 */
export function levelFor(p, thresholds, { useCore = true } = {}) {
	if (useCore && p.core !== null) return p.core;
	if (p.drop) return null;
	let level = rankLevel(p.rank, thresholds);
	if (level === null) {
		if (!p.news) return null;
		level = LEVEL_NAMES.length - 1;
	}
	if (p.k !== null && p.k > level && !p.pri) level += 1;
	if (level >= LIFT_FROM) level = Math.max(LIFT_FROM - 1, level - p.lift);
	if (!p.fn) level = Math.max(level, NONCORE_FLOOR);
	if (p.floor) level = Math.max(level, 2);
	if (p.min !== null && p.min !== undefined) level = Math.max(level, p.min);
	return level;
}

const entryKey = (entry) => (typeof entry === 'string' ? entry : `${entry.form}\t${entry.reading}`);

/**
 * universe is every word the list may hold, prepared: the matched Jiten
 * ranks, then the core words and JMdict's top newspaper words Jiten does not
 * rank (rank Infinity), by sequence number.
 */
function universe(words, ctx, entries) {
	const ranked = new Set(words.map((w) => w.entry.seq));
	const out = words.map((w) => prepareWord(w, ctx));
	if (entries) {
		const extra = [];
		for (const e of entries.values()) {
			if (ranked.has(e.seq)) continue;
			if (ctx.core?.has(e.seq) || ctx.override?.has(e.seq) || ctx.base?.levelOf.has(e.seq) || (nfOf(e) <= LIFT_NF && e.tags.has('ichi1'))) extra.push(e);
		}
		extra.sort((a, b) => a.seq - b.seq);
		for (const e of extra) out.push(prepareWord({ rank: Infinity, entry: e }, ctx));
	}
	return out;
}

/**
 * placeWord is a prepared word's level and where it comes from: a reviewed
 * override (scripts/jlpt-words/overrides.tsv, teacher review 2026-11-30)
 * first, then the core list, then the base list (Waller), then the estimate
 * (levelFor; level null when it is not listed).
 */
function placeWord(p, thresholds, base) {
	if (p.override !== null && p.override !== undefined) return { level: p.override, src: 'override' };
	if (p.core !== null) return { level: p.core, src: 'core' };
	if (base?.levelOf.has(p.entry.seq)) return { level: base.levelOf.get(p.entry.seq), src: 'base' };
	return { level: levelFor(p, thresholds), src: 'estimate' };
}

/** classMatches reports whether a JMdict entry's parts of speech fall in a ja-lemma class (its tags or tag prefixes). */
function classMatches(e, name, classes) {
	const c = classes?.[name];
	if (!c || (!c.tags && !c.prefixes)) return false;
	return [...e.pos].some((p) => c.tags?.includes(p) || c.prefixes?.some((x) => p.startsWith(x)));
}

/**
 * deinflect undoes one rule of the ja-lemma table (plugins/data/ja-lemma/rules.json,
 * CC BY-SA 4.0, the server's own): every {text, out} a suffix rule turns text into,
 * out naming the class the result must have.
 */
export function deinflect(text, rules) {
	const out = [];
	for (const r of rules.rules ?? []) {
		if (!r.from || !text.endsWith(r.from) || text === r.from) continue;
		// Only the past and te-forms (疲れた, 頑張って): a stem rule would read the noun 思い as 思う.
		if (!r.in?.some((c) => c === 'ta' || c === 'te')) continue;
		const cand = text.slice(0, -r.from.length) + (r.to ?? '');
		if (cand !== '' && !out.some((o) => o.text === cand && o.out === r.out)) out.push({ text: cand, out: r.out });
	}
	return out;
}

const COMPOUND_PREFIXES = ['お', 'ご', '御'];
const OWN_SENSE_POS = new Set(['adv', 'adv-to', 'n', 'pn', 'conj', 'prt', 'adj-na', 'adj-no', 'n-adv', 'ctr', 'suf', 'pref']);
const COMPOUND_SUFFIXES = ['さん', 'ちゃん', 'でした', 'です', 'だ', 'に'];

/**
 * refineEstimates applies the teacher review's two rules (2026-11-30) to the
 * words the estimate places, using the listed words of every source:
 *   - an inflected form of a listed word (疲れた of 疲れる, 頑張って of 頑張る:
 *     deinflect gives a listed JMdict entry of the right class) is dropped;
 *   - a compound made of listed words takes the level of its hardest part:
 *     お/ご + a word (お部屋), a word + さん/ちゃん/に/です/でした/だ (久しぶりに), or
 *     two words, one of two letters or more (また今度, 日本人); its written form
 *     is tried, and the reading of a kana-written word. A split of two
 *     one-letter words is not tried (名目 is no 名 + 目), and the rule only makes
 *     a word easier (a harder part is mostly a misreading: ことに + なる).
 * Neither rule touches a word with a sense of its own (adverbs such as せめて,
 * nouns, conjunctions) for the first, and only the past and te-form rules of
 * the table are used (a stem rule reads the noun 思い as 思う).
 * It returns the placed words left, the dropped ones ({entry, lemma}) and the
 * compounds ({entry, level, parts}).
 */
export function refineEstimates({ placed, index, rules }) {
	const listedSeqs = new Set(placed.map((p) => p.entry.seq));
	const dropped = [];
	const kept = [];
	for (const p of placed) {
		let lemma = null;
		// A word with a sense of its own (せめて, 決まって adverbs; nouns, conjunctions) is no mere inflection.
		if (p.src === 'estimate' && ![...p.entry.pos].some((x) => OWN_SENSE_POS.has(x))) {
			const texts = [headForm(p.entry), kanaWritten(p.entry) ? kanaText(p.entry) : null].filter((t) => t);
			for (const t of texts) {
				for (const c of deinflect(t, rules)) {
					const found = [...(index.byForm?.get(c.text) ?? []), ...(index.byKey.get(`\t${c.text}`) ?? [])];
					if (found.some((e) => e !== p.entry && listedSeqs.has(e.seq) && classMatches(e, c.out, rules.classes))) {
						lemma = c.text;
						break;
					}
				}
				if (lemma) break;
			}
		}
		if (lemma) dropped.push({ entry: p.entry, lemma });
		else kept.push(p);
	}
	const listed = new Map();
	const add = (t, level) => {
		if (!listed.has(t) || level < listed.get(t)) listed.set(t, level);
	};
	// Written forms, the kana of kana-written words, and readings of three kana or more: short readings split 失礼 into しつ + れい.
	for (const p of kept) {
		for (const k of p.entry.kebs) if (!k.inf.includes('sK')) add(k.text, p.level);
		const kana = kanaWritten(p.entry) || p.entry.kebs.length === 0;
		for (const r of p.entry.rebs) if (!r.inf.some((i) => OFF_READING.has(i)) && (kana || [...r.text].length >= 3)) add(r.text, p.level);
	}
	const word = (t) => listed.has(t) && (HAN.test(t) || [...t].length >= 2);
	const split = (t) => {
		for (const pre of COMPOUND_PREFIXES) {
			const rest = t.slice(pre.length);
			if (t.startsWith(pre) && rest !== '' && word(rest)) return { parts: [pre, rest], level: listed.get(rest) };
		}
		for (const suf of COMPOUND_SUFFIXES) {
			const stem = t.slice(0, -suf.length);
			if (t.endsWith(suf) && stem !== '' && word(stem)) return { parts: [stem, suf], level: listed.get(stem) };
		}
		const chars = [...t];
		for (let i = 1; i < chars.length; i++) {
			const a = chars.slice(0, i).join('');
			const b = chars.slice(i).join('');
			if (Math.max(i, chars.length - i) < 2) continue; // 名目 is no 名 + 目
			if (word(a) && word(b)) return { parts: [a, b], level: Math.max(listed.get(a), listed.get(b)) };
		}
		return null;
	};
	const compounds = [];
	const out = kept.map((p) => {
		if (p.src !== 'estimate') return p;
		const texts = [headForm(p.entry), kanaWritten(p.entry) ? kanaText(p.entry) : null].filter((t) => t);
		for (const t of texts) {
			const c = split(t);
			// The reviewed lower bounds still hold (お前 is お + 前, but rough speech: floor.tsv ≈ N3).
			if (c) c.level = Math.max(c.level, p.min ?? 0, p.floor ? 2 : 0);
			// Only easier: a harder part is mostly a misreading (ことに + なる for ことになる).
			if (c && c.level < p.level) {
				compounds.push({ entry: p.entry, level: c.level, parts: c.parts, from: p.level });
				return { ...p, level: c.level, src: 'compound' };
			}
		}
		return p;
	});
	return { placed: out, dropped, compounds };
}

/**
 * buildLevels places the words (levelFor; a base-list level, when a base list
 * is given, between the core and the estimate). Each level lists its words by
 * rank (unranked words last, by sequence number); a levels.json entry two
 * entries share is listed once, at the easier level. With ctx.index, each
 * entry is named so the import resolves it to that entry (listEntry).
 */
export function buildLevels({ words, ctx, base = null, entries = null, prepared = null }) {
	const all = prepared ?? universe(words, { ...ctx, base }, entries);
	const placed = [];
	for (const p of all) {
		const { level, src } = placeWord(p, ctx.thresholds, base);
		if (level !== null) placed.push({ rank: p.rank, entry: p.entry, level, src, fromBase: src === 'base', core: src === 'core', min: p.min, floor: p.floor });
	}
	const refined = ctx.rules && ctx.index ? refineEstimates({ placed, index: ctx.index, rules: ctx.rules }) : null;
	if (refined) placed.splice(0, placed.length, ...refined.placed);
	placed.sort((a, b) => a.level - b.level || a.rank - b.rank || a.entry.seq - b.entry.seq);
	const levels = LEVEL_NAMES.map((name) => ({ name, entries: [] }));
	const keys = new Set();
	const kept = [];
	for (const p of placed) {
		const item = listEntry(p.entry, ctx.index);
		if (keys.has(entryKey(item))) continue;
		keys.add(entryKey(item));
		levels[p.level].entries.push(item);
		kept.push(p);
	}
	return { levels, placed: kept, fromBase: kept.filter((p) => p.fromBase).length, prepared: all, index: ctx.index, dropped: refined?.dropped ?? [], compounds: refined?.compounds ?? [] };
}

/**
 * cumulativeCounts counts the listed words at each level or easier; with a
 * base list as buildLevels places them: the core, then the base levels, then
 * the estimate.
 */
function cumulativeCounts(prepared, thresholds, base = null) {
	const per = [0, 0, 0, 0, 0];
	for (const p of prepared) {
		const { level } = placeWord(p, thresholds, base);
		if (level !== null) per[level]++;
	}
	let total = 0;
	return per.map((n) => (total += n));
}

/** listableRanks are the Jiten ranks of the words the rank cuts are fitted on: not dropped, not core, ranked. */
const listableRanks = (all) => all.filter((p) => !p.drop && p.core === null && p.rank !== Infinity).map((p) => p.rank).sort((a, b) => a - b);

/**
 * fitR1 is the smallest listable rank, from R2 on, at which the whole list
 * (with a base list, its words included) reaches `target` words; with the
 * cuts R5–R2 given. R1 decides only what is in: the core, the base words
 * and the newspaper words beyond it add to the list. null when the list
 * cannot reach the target.
 */
function fitR1(all, thresholds, target, base = null) {
	const ranks = listableRanks(all);
	if (ranks.length === 0) return null;
	const total = (cut) => cumulativeCounts(all, { ...thresholds, R1: cut }, base)[4];
	let a = Math.max(ranks.findIndex((r) => r >= thresholds.R2), 0);
	let b = ranks.length - 1;
	if (total(ranks[b]) < target) return null;
	while (a < b) {
		const mid = (a + b) >> 1;
		if (total(ranks[mid]) >= target) b = mid;
		else a = mid + 1;
	}
	return ranks[b];
}

/**
 * fitThresholds fits the rank cuts on the rank alone: each cut is the rank of
 * the target-th listable word (not dropped, not a core word, ranked by Jiten),
 * so ≈ N5 by frequency is the 800 most frequent listable words, and so on.
 * The review's rules then move words (the core, the lifts, the kanji raise,
 * the register floor), so the final sizes differ from the targets and are
 * reported (`cumulative`). Fitting the final sizes instead collapses the rank
 * bands (measured 2026-11-28: R5 = R4 = 646, and the core words placed by the
 * rules alone fall from 87.8 % to 64.5 % within one level). A target the data
 * cannot reach takes every word, and its level is named in `short`. R1 is
 * fitted on the placed total (fitR1); with a base list, on the whole list,
 * base words included (the cuts R5–R2 do not depend on it).
 */
export function fitThresholds({ words, ctx, base = null, targets = TARGET_CUMULATIVE, entries = null, prepared = null }) {
	const all = prepared ?? universe(words, { ...ctx, base }, entries);
	const ranks = listableRanks(all);
	const thresholds = {};
	const short = [];
	KEYS.forEach((key, i) => {
		if (ranks.length < targets[i]) short.push(LEVEL_NAMES[i]);
		thresholds[key] = ranks[Math.min(targets[i], ranks.length) - 1] ?? 0;
	});
	if (!short.includes(LEVEL_NAMES[4])) thresholds.R1 = fitR1(all, thresholds, targets[4], base) ?? thresholds.R1;
	const rankCumulative = KEYS.map((key) => ranks.filter((r) => r <= thresholds[key]).length);
	return { thresholds, rankCumulative, cumulative: cumulativeCounts(all, thresholds, base), short };
}

/**
 * consistency are the checks that stand in for an evaluation (no ground
 * truth exists): single-kanji words whose level equals their kanji's own JLPT
 * level, the core words as the estimate alone would place them (the core
 * switched off: exact, within one level, not listed), each JLPT kanji's
 * easiest word level against the kanji's own level, the cumulative sizes and
 * whether no level is empty, the share of JMdict-prioritised words per level
 * and `sample` evenly spaced words per level.
 */
export function consistency({ built, ctx, sample = 20 }) {
	const { placed, prepared } = built;
	const perLevel = LEVEL_NAMES.map(() => []);
	for (const p of placed) perLevel[p.level].push(p);
	let words = 0;
	let agree = 0;
	for (const p of placed) {
		const form = headForm(p.entry);
		if (kanaWritten(p.entry) || form === undefined || [...form].length !== 1 || !ctx.kanji.has(form)) continue;
		words++;
		if (ctx.kanji.get(form) === p.level) agree++;
	}
	const coreEstimate = { words: 0, exact: 0, withinOne: 0, unlisted: 0 };
	for (const p of prepared) {
		if (p.core === null) continue;
		coreEstimate.words++;
		const level = levelFor(p, ctx.thresholds, { useCore: false });
		if (level === null) coreEstimate.unlisted++;
		else if (level === p.core) coreEstimate.exact++;
		else if (Math.abs(level - p.core) === 1) coreEstimate.withinOne++;
	}
	const easiest = new Map();
	for (const p of placed) {
		if (kanaWritten(p.entry)) continue;
		for (const ch of new Set(headForm(p.entry))) {
			if (!ctx.kanji.has(ch)) continue;
			if (!easiest.has(ch) || p.level < easiest.get(ch)) easiest.set(ch, p.level);
		}
	}
	const kanjiEasiestWord = { kanji: easiest.size, same: 0, easier: 0, harder: 0 };
	for (const [ch, level] of easiest) {
		const d = level - ctx.kanji.get(ch);
		if (d === 0) kanjiEasiestWord.same++;
		else if (d < 0) kanjiEasiestWord.easier++;
		else kanjiEasiestWord.harder++;
	}
	const cumulative = [];
	let total = 0;
	for (const list of perLevel) cumulative.push((total += list.length));
	const display = (p) => {
		const item = wordEntry(p.entry);
		if (typeof item === 'string') return item;
		return kanaWritten(p.entry) ? item.reading : item.form;
	};
	return {
		singleKanji: { words, agree },
		coreEstimate,
		kanjiEasiestWord,
		cumulative,
		monotonic: perLevel.every((list) => list.length > 0),
		prioritised: perLevel.map((list) => (list.length === 0 ? 0 : list.filter((p) => p.entry.tags.size > 0).length / list.length)),
		samples: perLevel.map((list) => {
			const n = Math.min(sample, list.length);
			return Array.from({ length: n }, (_, i) => display(list[Math.floor((i * list.length) / n)]));
		})
	};
}

// ---- the project lists (scripts/jlpt-words)

const LEVEL_OF = { N5: 0, N4: 1, N3: 2, N2: 3, N1: 4 };

/** listRows reads a project TSV: lines without "#", split on tabs. */
const listRows = (text) =>
	text
		.split('\n')
		.map((l) => l.replace(/\r$/, ''))
		.filter((l) => l.trim() !== '' && !l.startsWith('#'))
		.map((l) => l.split('\t').map((c) => c.trim()));

/**
 * findEntry matches a form (and reading, when given) to one JMdict entry: a
 * form with a reading by both; a kana form as a reading, kana-written words
 * first. Several candidates resolve to the one clearly first (kana-written,
 * then more priority tags, then more tags in all), else ambiguous.
 */
export function findEntry(form, reading, index) {
	const found = index.byKey.get(reading ? `${form}\t${reading}` : `\t${form}`) ?? [];
	if (found.length === 0) return { entry: null };
	// A kana row names a kana-written word first (はい the reply, not 肺 the lung).
	const kanaRow = !reading;
	const rankOf = (e) => [kanaRow ? Number(kanaWritten(e)) : 0, e.tags.size, e.pri];
	const cmp = (a, b) => {
		const [x, y] = [rankOf(a), rankOf(b)];
		return y[0] - x[0] || y[1] - x[1] || y[2] - x[2] || a.seq - b.seq;
	};
	const sorted = [...found].sort(cmp);
	if (sorted.length > 1 && cmp(sorted[0], sorted[1]) === sorted[0].seq - sorted[1].seq) return { entry: null, ambiguous: true };
	return { entry: sorted[0] };
}

/**
 * parseCore reads core.tsv (level, form, reading; N5 or N4 only): levelOf
 * maps a JMdict sequence number to its level; unmatched and ambiguous name
 * the rows JMdict lacks or cannot tell apart (never guessed).
 */
export function parseCore(text, index) {
	const levelOf = new Map();
	const unmatched = [];
	const ambiguous = [];
	for (const [lv, form, reading = ''] of listRows(text)) {
		if (lv !== 'N5' && lv !== 'N4') fail(`core.tsv: level ${lv} of ${form}: the core holds N5 or N4 words`);
		const m = findEntry(form, reading, index);
		const name = reading ? `${form}/${reading}` : form;
		if (m.ambiguous) ambiguous.push(name);
		else if (!m.entry) unmatched.push(name);
		else if (!levelOf.has(m.entry.seq)) levelOf.set(m.entry.seq, LEVEL_OF[lv]);
	}
	return { levelOf, unmatched, ambiguous };
}

/** parseGrammar reads grammar.tsv (a form, optionally its reading): seqs are the JMdict entries to leave out. */
export function parseGrammar(text, index) {
	const seqs = new Set();
	const unmatched = [];
	for (const [form, reading = ''] of listRows(text)) {
		const found = index.byKey.get(reading ? `${form}\t${reading}` : `\t${form}`) ?? [];
		const exact = found.filter((e) => (reading ? true : kanaWritten(e)));
		if (exact.length === 0) unmatched.push(form);
		exact.forEach((e) => seqs.add(e.seq));
	}
	return { seqs, unmatched };
}

/**
 * parseFloor reads floor.tsv (form, reading, the easiest level allowed, N4
 * to N1, then a note): levelOf maps a JMdict sequence number to that level;
 * unmatched and ambiguous rows are reported, never guessed.
 */
export function parseFloor(text, index) {
	const levelOf = new Map();
	const unmatched = [];
	const ambiguous = [];
	for (const [form, reading = '', lv] of listRows(text)) {
		if (LEVEL_OF[lv] === undefined || lv === 'N5') fail(`floor.tsv: level ${lv} of ${form}: want N4, N3, N2 or N1`);
		const m = findEntry(form, reading, index);
		const name = reading ? `${form}/${reading}` : form;
		if (m.ambiguous) ambiguous.push(name);
		else if (!m.entry) unmatched.push(name);
		else levelOf.set(m.entry.seq, Math.max(levelOf.get(m.entry.seq) ?? 0, LEVEL_OF[lv]));
	}
	return { levelOf, unmatched, ambiguous };
}

/** parseJunk reads junk.tsv (form, reading, a note): seqs are the JMdict entries to leave out; unmatched and ambiguous rows are reported. */
/**
 * parseOverrides reads overrides.tsv (form, reading, level N5–N1, reason):
 * reviewed level corrections at any level, applied before every other source
 * (placeWord). Each reason names its review ("teacher review 2026-11-30").
 * levelOf maps a JMdict sequence number to its level; unmatched and ambiguous
 * rows are reported, never guessed.
 */
export function parseOverrides(text, index) {
	const levelOf = new Map();
	const unmatched = [];
	const ambiguous = [];
	for (const [form, reading = '', lv, reason = ''] of listRows(text)) {
		if (LEVEL_OF[lv] === undefined) fail(`overrides.tsv: level ${lv} of ${form}: want N5, N4, N3, N2 or N1`);
		if (!/teacher review \d{4}-\d{2}-\d{2}/.test(reason)) fail(`overrides.tsv: ${form}: the reason must name its teacher review (teacher review YYYY-MM-DD)`);
		const m = findEntry(form, reading, index);
		const name = reading ? `${form}/${reading}` : form;
		if (m.ambiguous) ambiguous.push(name);
		else if (!m.entry) unmatched.push(name);
		else levelOf.set(m.entry.seq, LEVEL_OF[lv]);
	}
	return { levelOf, unmatched, ambiguous };
}

export function parseJunk(text, index) {
	const seqs = new Set();
	const unmatched = [];
	const ambiguous = [];
	for (const [form, reading = ''] of listRows(text)) {
		const m = findEntry(form, reading, index);
		const name = reading ? `${form}/${reading}` : form;
		if (m.ambiguous) ambiguous.push(name);
		else if (!m.entry) unmatched.push(name);
		else seqs.add(m.entry.seq);
	}
	return { seqs, unmatched, ambiguous };
}

/**
 * parseAnchors reads anchors.tsv (form, reading, the hardest level allowed,
 * optionally the easiest: 殺す may be no easier than N3, #350). A hardest
 * level of OUT (max null) is a word that must not be listed (寇する).
 */
export function parseAnchors(text) {
	return listRows(text).map(([form, reading, max, min = '']) => {
		if (max !== 'OUT' && LEVEL_OF[max] === undefined) fail(`anchors.tsv: level ${max} of ${form}`);
		if (min !== '' && LEVEL_OF[min] === undefined) fail(`anchors.tsv: level ${min} of ${form}`);
		const a = { form, reading, max: max === 'OUT' ? null : LEVEL_OF[max], min: min === '' ? 0 : LEVEL_OF[min] };
		if (a.max !== null && a.min > a.max) fail(`anchors.tsv: ${form}: the easiest level ${min} is harder than ${max}`);
		return a;
	});
}

/**
 * checkAnchors looks up each anchor's level in the built list: misses are
 * anchors missing, listed when OUT, or outside their levels. An anchor whose
 * word keeps a Waller level is not checked (counted in waller).
 */
function checkAnchors(anchors, built, index) {
	const levelOfSeq = new Map(built.placed.map((p) => [p.entry.seq, p.level]));
	const fromBase = new Set(built.placed.filter((p) => p.fromBase || p.src === 'override').map((p) => p.entry.seq));
	const misses = [];
	let waller = 0;
	for (const a of anchors) {
		const m = findEntry(a.form, a.reading, index);
		// The anchors check the estimate: a word on Waller's lists keeps his level.
		if (m.entry && fromBase.has(m.entry.seq)) {
			waller++;
			continue;
		}
		const level = m.entry ? levelOfSeq.get(m.entry.seq) : undefined;
		const name = `${a.form}/${a.reading}`;
		if (a.max === null) {
			if (level !== undefined) misses.push(`${name}: ${LEVEL_NAMES[level]}, want not listed`);
		} else if (level === undefined || level > a.max || level < a.min) {
			misses.push(`${name}: ${level === undefined ? 'not listed' : LEVEL_NAMES[level]}, want ${a.min > 0 ? `${LEVEL_NAMES[a.min]} to ` : ''}${LEVEL_NAMES[a.max]}${a.min > 0 ? '' : ' or easier'}`);
		}
	}
	return { anchors: anchors.length - waller, held: anchors.length - waller - misses.length, misses, waller };
}

// ---- the base list: Waller's word levels, read from OpenJLPT

/** toHiragana folds katakana to hiragana (ナン → なん), to compare readings. */
const toHiragana = (s) => s.replace(/[ァ-ヶ]/gu, (c) => String.fromCharCode(c.codePointAt(0) - 0x60));

/**
 * idReadingFits reports whether the JMdict entry an OpenJLPT word names by
 * its jmdict_id has the word's reading (katakana and hiragana alike): as it
 * is, without a trailing する (OpenJLPT lists する verbs whole: コピーする is
 * JMdict's コピー), or, for an adverb, without a trailing と or に (ゆっくりと is
 * JMdict's ゆっくり). An id whose entry lacks the reading names another word
 * (しいんと, a sound word, carries the id of 死因 "cause of death"): the word
 * is then matched by form and reading instead.
 */
export function idReadingFits(e, reading) {
	const want = toHiragana(reading);
	const adverb = [...e.pos].some((p) => p.startsWith('adv'));
	return e.rebs.some((r) => {
		const have = toHiragana(r.text);
		if (have === want) return true;
		if (want.endsWith('する') && have === want.slice(0, -2)) return true;
		return adverb && /[とに]$/u.test(want) && have === want.slice(0, -1);
	});
}

/**
 * openjlptLevels matches Jonathan Waller's word lists, as OpenJLPT gives them
 * (parseOpenJlptVocab: {word, reading, level, jmdictId}), to JMdict entries:
 * by OpenJLPT's jmdict_id when that entry has the word's reading
 * (idReadingFits), else by form and reading (a kana word by its reading),
 * one entry or the one clearly first (findEntry); two equal candidates are
 * ambiguous and reported, never guessed; none is unmatched. A word keeps the
 * easiest level that lists it. levelOf maps a sequence number to its level
 * index; stats per level: words, byId, byForm, unmatched and ambiguous
 * (word/reading), repeats (an entry an easier or the same level already
 * holds: あっち after あちら, 速い after 早い).
 */
export function openjlptLevels(vocab, index) {
	const levelOf = new Map();
	const stats = LEVEL_NAMES.map((name) => ({ name, words: 0, byId: 0, byForm: 0, unmatched: [], ambiguous: [], repeats: 0 }));
	for (const v of vocab) {
		const i = LEVEL_OF[v.level];
		if (i === undefined) fail(`OpenJLPT: ${v.word} has level ${v.level}`);
		const s = stats[i];
		s.words++;
		let entry = v.jmdictId !== null ? index.bySeq.get(v.jmdictId) : undefined;
		if (entry && idReadingFits(entry, v.reading)) s.byId++;
		else {
			const m = findEntry(v.word, v.word === v.reading ? '' : v.reading, index);
			const name = `${v.word}/${v.reading}`;
			if (m.ambiguous) {
				s.ambiguous.push(name);
				continue;
			}
			if (!m.entry) {
				s.unmatched.push(name);
				continue;
			}
			entry = m.entry;
			s.byForm++;
		}
		if (levelOf.has(entry.seq)) s.repeats++;
		else levelOf.set(entry.seq, i);
	}
	return { levelOf, stats };
}

/**
 * holdsOut is the calibration split: the held-out 20 % are the words whose
 * JMdict sequence number, divided by ten, is a multiple of 5. (Most sequence
 * numbers end in 0, so "a multiple of 5" itself, the split the #219 plan
 * named, held out 99 % of the base words.)
 */
export const holdsOut = (seq) => Math.floor(seq / 10) % 5 === 0;

/**
 * agreement counts, per level of the base list, the words the estimate (the
 * core switched off) places at the same level. A word the estimate leaves out
 * counts as ≈ N1, its hardest level: the base keeps it in the list anyway, so
 * the question is only which level the estimate would give it, and R1 (what
 * is in) stays out of the score.
 */
function agreement(items, thresholds) {
	const perLevel = LEVEL_NAMES.map((name) => ({ name, words: 0, agree: 0 }));
	for (const p of items) {
		perLevel[p.level].words++;
		if ((levelFor(p, thresholds, { useCore: false }) ?? LEVEL_NAMES.length - 1) === p.level) perLevel[p.level].agree++;
	}
	const words = perLevel.reduce((n, l) => n + l.words, 0);
	const agree = perLevel.reduce((n, l) => n + l.agree, 0);
	return { words, agree, perLevel };
}

/**
 * calibrateWithBase fits the rank cuts R5–R2 on the base words Jiten ranks
 * that holdsOut keeps for training (80 %), maximising exact agreement of the
 * estimate (the core switched off) with the base levels by coordinate search
 * over a rank grid, starting from the cumulative fit. R1 is not searched: it
 * decides which words are in at all, not their level (searched, it runs to
 * the end of the frequency list: every word Jiten ranks would be in); it is
 * fitted last so the whole list, base words included, holds
 * TARGET_CUMULATIVE[4] words (fitR1). It reports the
 * agreement on the training and the held-out words per level, for the fitted
 * cuts and for the `shipped` ones.
 */
export function calibrateWithBase({ words, ctx, base, shipped = THRESHOLDS }) {
	const prepared = words.map((w) => prepareWord(w, ctx));
	const items = prepared.filter((p) => base.levelOf.has(p.entry.seq)).map((p) => ({ ...p, level: base.levelOf.get(p.entry.seq) }));
	const train = items.filter((p) => !holdsOut(p.entry.seq));
	const holdout = items.filter((p) => holdsOut(p.entry.seq));
	const sortedRanks = [...new Set(words.map((w) => w.rank))].sort((a, b) => a - b);
	const grid = [...new Set(Array.from({ length: 401 }, (_, i) => sortedRanks[Math.floor((i * (sortedRanks.length - 1)) / 400)]))].filter((x) => x !== undefined);
	let thresholds = { ...fitThresholds({ words, ctx, entries: ctx.index?.bySeq ?? null }).thresholds };
	let best = agreement(train, thresholds).agree;
	const searched = KEYS.slice(0, -1);
	for (let sweep = 0; sweep < 10; sweep++) {
		let improved = false;
		searched.forEach((key, i) => {
			const lo = i === 0 ? 0 : thresholds[KEYS[i - 1]];
			const hi = thresholds[KEYS[i + 1]];
			for (const cut of grid) {
				if (cut < lo || cut > hi || cut === thresholds[key]) continue;
				const trial = { ...thresholds, [key]: cut };
				const score = agreement(train, trial).agree;
				if (score > best) {
					best = score;
					thresholds = trial;
					improved = true;
				}
			}
		});
		if (!improved) break;
	}
	// R1 last: the whole list, base words included, holds TARGET_CUMULATIVE[4] words.
	const whole = universe(words, { ...ctx, base }, ctx.index?.bySeq ?? null);
	thresholds.R1 = fitR1(whole, thresholds, TARGET_CUMULATIVE[4], base) ?? thresholds.R1;
	return {
		thresholds,
		train: agreement(train, thresholds),
		holdout: agreement(holdout, thresholds),
		shipped: { train: agreement(train, shipped), holdout: agreement(holdout, shipped) }
	};
}

// ---- the CLI

function sha256(buffer) {
	return createHash('sha256').update(buffer).digest('hex');
}

async function readInput(path, hint) {
	try {
		return await readFile(path);
	} catch (err) {
		fail(`read ${path} (${err.code ?? err.message}): ${hint}`);
	}
}

/** readInputs reads the bundled packs and the project lists; a missing file fails before anything is written. */
async function readInputs(packs, lists) {
	const need = {
		jiten: ['jiten-frequency', 'freq.csv.gz', 'the Jiten frequency pack (plugins/data/jiten-frequency, scripts/fetch-jiten-frequency.sh)'],
		jmdict: ['jmdict', 'jmdict.xml.gz', 'the bundled JMdict (plugins/data/jmdict, scripts/fetch-seeds.sh)'],
		kanji: ['jlpt-kanji', 'levels.json', 'the JLPT kanji pack (plugins/data/jlpt-kanji, scripts/prepare-level-packs.mjs)']
	};
	const files = {};
	const versions = {};
	for (const [name, [dir, file, hint]] of Object.entries(need)) {
		files[name] = await readInput(join(packs, dir, file), `jlpt-words needs ${hint}`);
		files[`${name}License`] = await readInput(join(packs, dir, 'LICENSE'), `jlpt-words needs ${hint}`);
		const manifest = JSON.parse((await readInput(join(packs, dir, 'manifest.json'), `jlpt-words needs ${hint}`)).toString('utf8'));
		versions[name] = manifest.version;
	}
	const joyoHint = 'jlpt-words needs the jōyō kanji pack (plugins/data/joyo-grades, scripts/prepare-standard-levels.mjs)';
	const joyoLevels = JSON.parse((await readInput(join(packs, 'joyo-grades', 'levels.json'), joyoHint)).toString('utf8'));
	versions.joyo = JSON.parse((await readInput(join(packs, 'joyo-grades', 'manifest.json'), joyoHint)).toString('utf8')).version;
	const listText = {};
	for (const name of ['core.tsv', 'grammar.tsv', 'floor.tsv', 'junk.tsv', 'overrides.tsv', 'anchors.tsv']) {
		listText[name] = (await readInput(join(lists, name), `jlpt-words needs the project list ${name} (scripts/jlpt-words)`)).toString('utf8');
	}
	let jitenText;
	let jmdictText;
	try {
		jitenText = gunzipSync(files.jiten).toString('utf8');
		jmdictText = gunzipSync(files.jmdict).toString('utf8');
	} catch (err) {
		fail(`a bundled .gz input is not gzip: ${err.message}`);
	}
	return {
		files,
		versions,
		listText,
		jiten: parseJiten(jitenText),
		entries: parseJMdict(jmdictText),
		kanji: kanjiLevelMap(JSON.parse(files.kanji.toString('utf8'))),
		joyo: new Set(joyoLevels.levels.flatMap((l) => l.entries)),
		rules: JSON.parse(
			(await readInput(join(packs, 'ja-lemma', 'rules.json'), 'jlpt-words needs the bundled ja-lemma rules (plugins/data/ja-lemma) to drop inflected forms')).toString('utf8')
		)
	};
}

function parseArgs(argv) {
	const opts = { calibrate: false };
	const usage = 'usage: node scripts/prepare-jlpt-words.mjs [--calibrate] [--packs <dir>] [--lists <dir>] [--out <dir>] --openjlpt <dir>';
	for (let i = 0; i < argv.length; i++) {
		const a = argv[i];
		if (a === '--calibrate') opts.calibrate = true;
		else if (a === '--packs' || a === '--out' || a === '--openjlpt' || a === '--lists') {
			if (argv[i + 1] === undefined) fail(`${a} needs a directory`);
			opts[a.slice(2)] = resolve(argv[++i]);
		} else fail(`unknown argument ${a}; ${usage}`);
	}
	// The shipped pack takes Waller's levels from OpenJLPT: without it the
	// generator would quietly write the estimate alone.
	if (!opts.calibrate && opts.openjlpt === undefined) {
		fail(`--openjlpt <dir> is required to write the pack (a clone of OpenJLPT at ${OPENJLPT_COMMIT.slice(0, 7)}; see scripts/prepare-level-packs.mjs); ${usage}`);
	}
	const here = dirname(fileURLToPath(import.meta.url));
	opts.packs ??= resolve(join(here, '..', 'plugins', 'data'));
	opts.lists ??= resolve(join(here, 'jlpt-words'));
	opts.out ??= opts.packs;
	return opts;
}

const fmt = (n) => n.toLocaleString('en-US');
const pct = (a, b) => (b === 0 ? 'n/a' : `${((100 * a) / b).toFixed(1)}%`);
const countsLine = (levels) => levels.map((l) => `${l.name} ${fmt(l.entries.length)}`).join(', ');

/** dropCounts counts, per reason, the words within R1 the rules leave out. */
function dropCounts(prepared, thresholds) {
	const counts = {};
	for (const p of prepared) if (p.drop && p.core === null && p.rank <= thresholds.R1) counts[p.drop] = (counts[p.drop] ?? 0) + 1;
	return counts;
}

function reportLines({ matched, built, checks, thresholds, core, grammar, floor, junk, overrides, anchors }) {
	const lines = [];
	const drops = dropCounts(built.prepared, thresholds);
	lines.push(`thresholds: ${KEYS.map((k) => `${k} ${thresholds[k]}`).join(', ')}`);
	lines.push(`levels: ${countsLine(built.levels)}; cumulative ${checks.cumulative.join(' / ')} (targets ${TARGET_CUMULATIVE.join(' / ')})`);
	lines.push(`left out within R1: ${Object.entries(drops).sort().map(([k, n]) => `${k} ${n}`).join(', ')}`);
	lines.push(`matched ranks ${matched.words.length}, unmatched ${matched.unmatched.length} (within R1: ${matched.unmatched.filter((u) => u.rank <= thresholds.R1).length}), ambiguous ${matched.ambiguous}, repeated entries ${matched.repeats}`);
	lines.push(`core: ${core.levelOf.size} words, ${core.unmatched.length} unmatched, ${core.ambiguous.length} ambiguous`);
	if (core.unmatched.length || core.ambiguous.length) lines.push(`core misses: ${[...core.unmatched, ...core.ambiguous.map((a) => `${a} (ambiguous)`)].join(' ')}`);
	lines.push(`grammar list: ${grammar.seqs.size} entries${grammar.unmatched.length ? `; not in JMdict: ${grammar.unmatched.join(' ')}` : ''}`);
	for (const [name, list, size] of [['floor', floor, floor.levelOf.size], ['junk', junk, junk.seqs.size], ['override', overrides, overrides.levelOf.size]]) {
		lines.push(`${name} list: ${size} entries, ${list.unmatched.length} unmatched, ${list.ambiguous.length} ambiguous`);
		if (list.unmatched.length || list.ambiguous.length) lines.push(`${name} misses: ${[...list.unmatched, ...list.ambiguous.map((a) => `${a} (ambiguous)`)].join(' ')}`);
	}
	const homographs = built.placed.filter((p) => {
		const item = listEntry(p.entry, built.index);
		return typeof item !== 'string' && importerPick(item.form, item.reading, built.index) !== p.entry;
	});
	if (built.index) lines.push(`import homographs left: ${homographs.length}${homographs.length ? ` (${homographs.map((p) => entryKey(listEntry(p.entry, built.index)).replaceAll('\t', '/')).join(' ')})` : ''}`);
	const ce = checks.coreEstimate;
	lines.push(`core estimate: ${ce.words} words, ${ce.exact} exact, ${ce.exact + ce.withinOne} within one level (${pct(ce.exact + ce.withinOne, ce.words)}), ${ce.unlisted} not listed`);
	lines.push(`inflected forms of listed words dropped: ${built.dropped.length}${built.dropped.length ? ` (${built.dropped.slice(0, 30).map((d) => `${entryKey(wordEntry(d.entry)).replaceAll('\t', '/')}→${d.lemma}`).join(' ')}${built.dropped.length > 30 ? ' …' : ''})` : ''}`);
	lines.push(`compounds of listed words at their hardest part: ${built.compounds.length}${built.compounds.length ? ` (${built.compounds.slice(0, 30).map((c) => `${c.parts.join('+')} ${LEVEL_NAMES[c.from]}→${LEVEL_NAMES[c.level]}`).join(', ')}${built.compounds.length > 30 ? ' …' : ''})` : ''}`);
	lines.push(`anchors: ${anchors.held} of ${anchors.anchors} at or under their level${anchors.waller ? `; ${anchors.waller} more keep their Waller level or a reviewed override, not checked` : ''}`);
	for (const m of anchors.misses) lines.push(`anchor miss ${m}`);
	lines.push(`single-kanji agreement: ${checks.singleKanji.agree} of ${checks.singleKanji.words} (${pct(checks.singleKanji.agree, checks.singleKanji.words)})`);
	const ew = checks.kanjiEasiestWord;
	lines.push(`JLPT kanji by their easiest word: ${ew.kanji} kanji, ${ew.same} same level (${pct(ew.same, ew.kanji)}), ${ew.easier} easier, ${ew.harder} harder`);
	lines.push(`monotonic, no level empty: ${checks.monotonic}`);
	lines.push(`JMdict-prioritised share per level: ${checks.prioritised.map((s, i) => `${LEVEL_NAMES[i]} ${(100 * s).toFixed(1)}%`).join(', ')}`);
	checks.samples.forEach((s, i) => lines.push(`sample ${LEVEL_NAMES[i]}: ${s.join(' ')}`));
	return lines;
}

const cutsLine = (t) => KEYS.map((k) => `${k} ${t[k]}`).join(', ');
const agreementLine = (a) => `${a.agree} of ${a.words} (${pct(a.agree, a.words)}); ${a.perLevel.map((l) => `${l.name} ${l.agree}/${l.words} (${pct(l.agree, l.words)})`).join(', ')}`;
const baseStatsLine = (s) =>
	`Waller ${s.name}: ${s.words} words, ${s.byId + s.byForm} matched (${s.byId} by JMdict id, ${s.byForm} by form and reading), ${s.unmatched.length} unmatched, ${s.ambiguous.length} ambiguous, ${s.repeats} repeats`;

async function main() {
	const opts = parseArgs(process.argv.slice(2));
	const input = await readInputs(opts.packs, opts.lists);
	const index = jmdictIndex(input.entries);
	const matched = matchWords(input.jiten, index);
	const core = parseCore(input.listText['core.tsv'], index);
	const grammar = parseGrammar(input.listText['grammar.tsv'], index);
	const floor = parseFloor(input.listText['floor.tsv'], index);
	const junk = parseJunk(input.listText['junk.tsv'], index);
	const overrides = parseOverrides(input.listText['overrides.tsv'], index);
	const anchorList = parseAnchors(input.listText['anchors.tsv']);
	const openjlpt = opts.openjlpt ? await readOpenJlpt(opts.openjlpt) : null;
	const base = openjlpt ? openjlptLevels(parseOpenJlptVocab(openjlpt.vocabTexts), index) : null;
	const ctx = { kanji: input.kanji, joyo: input.joyo, core: core.levelOf, override: overrides.levelOf, grammar: grammar.seqs, floorList: floor.levelOf, junk: junk.seqs, index, rules: input.rules };
	const prepared = universe(matched.words, { ...ctx, base }, index.bySeq);

	if (opts.calibrate) {
		const fit = fitThresholds({ words: matched.words, ctx, prepared: universe(matched.words, ctx, index.bySeq) });
		console.log(`cumulative-fitted: ${cutsLine(fit.thresholds)}`);
		console.log(`  by rank ${fit.rankCumulative.join(' / ')}; placed ${fit.cumulative.join(' / ')}${fit.short.length ? `; short: ${fit.short.join(', ')}` : ''}`);
		if (base) {
			for (const s of base.stats) console.log(baseStatsLine(s));
			const cal = calibrateWithBase({ words: matched.words, ctx, base });
			console.log(`base-fitted: ${cutsLine(cal.thresholds)}`);
			console.log(`  train   ${agreementLine(cal.train)}`);
			console.log(`  holdout ${agreementLine(cal.holdout)}`);
			console.log(`shipped: ${cutsLine(THRESHOLDS)} (${SHIPPED_CUTS}-fitted)`);
			console.log(`  train   ${agreementLine(cal.shipped.train)}`);
			console.log(`  holdout ${agreementLine(cal.shipped.holdout)}`);
		} else {
			console.log(`shipped: ${cutsLine(THRESHOLDS)} (${SHIPPED_CUTS}-fitted)`);
		}
		// The checks of the pack the shipped cuts build (with the base list when given).
		const shipCtx = { ...ctx, thresholds: THRESHOLDS };
		const built = buildLevels({ words: matched.words, ctx: shipCtx, base, prepared });
		const checks = consistency({ built, ctx: shipCtx });
		for (const line of reportLines({ matched, built, checks, thresholds: THRESHOLDS, core, grammar, floor, junk, overrides, anchors: checkAnchors(anchorList, built, index) })) console.log(line);
		return;
	}

	const thresholds = THRESHOLDS;
	const runCtx = { ...ctx, thresholds };
	const built = buildLevels({ words: matched.words, ctx: runCtx, base, prepared });
	const checks = consistency({ built, ctx: runCtx });
	const anchors = checkAnchors(anchorList, built, index);
	const drops = dropCounts(built.prepared, thresholds);
	const total = built.levels.reduce((n, l) => n + l.entries.length, 0);
	const fromCore = built.placed.filter((p) => p.core).length;
	const baseInList = built.placed.filter((p) => base.levelOf.has(p.entry.seq)).length;
	const coreInBase = built.placed.filter((p) => p.core && base.levelOf.has(p.entry.seq)).length;
	const coreOverBase = built.placed.filter((p) => p.core && base.levelOf.has(p.entry.seq) && base.levelOf.get(p.entry.seq) !== p.level).length;
	const fromOverride = built.placed.filter((p) => p.src === 'override').length;
	const estimated = built.placed.filter((p) => p.src === 'estimate' || p.src === 'compound').length;
	const unmatchedWithin = matched.unmatched.filter((u) => u.rank <= thresholds.R1);
	const unmatchedRows = [
		...unmatchedWithin.map((u) => `jiten\t${u.rank}\t${u.rows.map((r) => (r.reading ? `${r.term}/${r.reading}` : r.term)).join(' ')}`),
		...base.stats.flatMap((s) => [...s.unmatched.map((w) => `waller\t${s.name.replace('≈ ', '')}\t${w}`), ...s.ambiguous.map((w) => `waller\t${s.name.replace('≈ ', '')}\t${w} (ambiguous)`)])
	];
	const unmatchedTSV = `source\tkey\tterms\n${unmatchedRows.map((r) => `${r}\n`).join('')}`;
	const v = input.versions;
	const listsSum = sha256(Buffer.from(['core.tsv', 'grammar.tsv', 'floor.tsv', 'junk.tsv', 'overrides.tsv'].map((n) => input.listText[n]).join(''))).slice(0, 7);
	const openjlptTag = `openjlpt@${OPENJLPT_COMMIT.slice(0, 7)}`;
	// jlpt-kanji is built from the same OpenJLPT commit and names it; name it here when it does not.
	const version = `jiten@${v.jiten}+jmdict@${v.jmdict}+${v.kanji}+lists@${listsSum}${v.kanji.includes(openjlptTag) ? '' : `+${openjlptTag}`}`;
	const ce = checks.coreEstimate;
	const ew = checks.kanjiEasiestWord;
	const baseMatched = base.stats.reduce((n, s) => n + s.byId + s.byForm, 0);
	const baseWords = base.stats.reduce((n, s) => n + s.words, 0);
	const extraFiles = { 'UNMATCHED.tsv': unmatchedTSV };

	await writePack(join(opts.out, 'jlpt-words'), {
		manifest: {
			id: 'jlpt-words',
			name: 'JLPT words (approximate)',
			version,
			type: 'levels',
			language: 'ja',
			license: 'CC BY-SA 4.0',
			attribution:
				'Approximate JLPT N5–N1 vocabulary levels (no official JLPT vocabulary list since 2010): ' +
				`the words on Waller's lists at their level, from ${WALLER_CREDIT}, via ${OPENJLPT_CREDIT} (commit ${OPENJLPT_COMMIT.slice(0, 7)}); ` +
				'the rest estimated by qinqin (scripts/prepare-jlpt-words.mjs) from the Jiten frequency list (CC BY-SA 4.0, © Jitensoft, https://jiten.moe), ' +
				'JMdict (CC BY-SA 4.0, © EDRDG, https://www.edrdg.org/), ' +
				`the approximate JLPT kanji levels (Waller via OpenJLPT; KANJIDIC2, CC BY-SA 4.0, © EDRDG) ` +
				`and a core list of N5/N4 words written for qinqin (${PROJECT_CREDIT}, https://github.com/Elaktrato/qinqin)`,
			notice: JLPT_WORDS_NOTICE,
			format: 'json'
		},
		unit: 'word',
		levels: built.levels,
		license: input.files.jmdictLicense,
		extraFiles,
		attribution: `# JLPT words (approximate), ≈ N5 to ≈ N1

Japanese words grouped by an approximate JLPT level, ≈ N5 (easiest) to ≈ N1.
No official JLPT vocabulary list has been published since 2010 (the Japan
Foundation and JEES stopped publishing the test's lists with the 2010
revision), so every N5–N1 word list is an unofficial approximation. This
pack takes the one most learning tools use, Jonathan Waller's, and
qinqin's estimate fills in the words it does not list.

Base levels: Jonathan Waller's JLPT Resources (tanos.co.uk),
https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/, licensed CC BY. Waller's site states
(snapshot of 2025-11-14,
https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/):
"Everything on this site (that I'm not selling), is licenced under Creative
Commons "BY". Basically this means... use anything here however you like
(commercial or non-commercial), but credit my site. (A link would be nice.)"
Read from OpenJLPT, https://github.com/evanclan/OpenJLPT (commit
${OPENJLPT_COMMIT}), licensed CC BY-SA 4.0: \`data/json/vocab/n5.json\` …
\`n1.json\` (Waller's words cleaned up and linked to JMdict; SHA-256 below).

The estimate uses four packs qinqin already bundles and five short lists
written for it:

- the Jiten frequency list (\`jiten-frequency\`, version ${v.jiten}),
  © Jitensoft, https://jiten.moe/frequency-dictionaries, CC BY-SA 4.0;
- JMdict (\`jmdict\`, version ${v.jmdict}), © Electronic Dictionary Research
  and Development Group (EDRDG),
  https://www.edrdg.org/wiki/index.php/JMdict-EDICT_Dictionary_Project,
  CC BY-SA 4.0 (EDRDG licence statement: https://www.edrdg.org/edrdg/licence.html);
- the approximate JLPT kanji levels (\`jlpt-kanji\`, version ${v.kanji}):
  Jonathan Waller's JLPT Resources (tanos.co.uk, https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/,
  CC BY) via OpenJLPT (https://github.com/evanclan/OpenJLPT, CC BY-SA 4.0),
  with gap fill from KANJIDIC2 (CC BY-SA 4.0, EDRDG);
- the jōyō kanji (\`joyo-grades\`, version ${v.joyo}, from KANJIDIC2, CC BY-SA 4.0, EDRDG);
- \`scripts/jlpt-words/core.tsv\` (${fmt(core.levelOf.size)} N5/N4 textbook words),
  \`grammar.tsv\` (grammar pieces left out), \`floor.tsv\` and \`junk.tsv\`
  (lower bounds and entries left out), written for qinqin:
  ${PROJECT_CREDIT}, https://github.com/Elaktrato/qinqin.

Licence: this pack adapts OpenJLPT, the Jiten ranks and JMdict and is
shared under CC BY-SA 4.0 (LICENSE is the legal code, copied from the
bundled jmdict pack; OpenJLPT's LICENSE is the same text). Whoever
redistributes it keeps these credits (Waller's site with a link, OpenJLPT,
Jiten, JMdict, qinqin) and shares changes under CC BY-SA 4.0.

Method:

1. Waller's words: each OpenJLPT word is matched to the JMdict entry its
   \`jmdict_id\` names when that entry has the word's reading (as it is,
   without a trailing する, or for an adverb without a trailing と or に),
   else by its written form and reading; two equal candidates are reported,
   never guessed. ${fmt(baseMatched)} of ${fmt(baseWords)} words match; per level: ${base.stats
		.map((s) => `${s.name.replace('≈ ', '')} ${fmt(s.byId + s.byForm)} of ${fmt(s.words)}`)
		.join(', ')}. The words
   that match no entry or two are listed in UNMATCHED.tsv (source
   \`waller\`). A word Waller lists twice (another spelling, a level apart)
   keeps the easier level. ${fmt(built.fromBase)} words keep their Waller level here.
0. \`scripts/jlpt-words/overrides.tsv\` (${fmt(overrides.levelOf.size)} rows, each with its reason; a
   teacher review of 2026-11-30) sets the level of ${fmt(fromOverride)} words before every other source:
   counters and suffixes Waller lists at N3/N1 (枚, 冊, 回, 歳 ≈ N5), family words
   (おばあちゃん ≈ N4), 自信 and 俺 ≈ N3, and register-specific estimates placed
   too easy (名目, 麻薬 ≈ N1).
2. The core list sets the level of its ${fmt(fromCore)} words directly, before
   Waller's level: ${fmt(coreInBase)} of them are on Waller's lists, ${fmt(coreOverBase)} at
   another level (the core's teacher review placed basic words such as 週, 円 and
   ジュース at ≈ N5, where Waller lists them at N3).
3. Every other word gets the estimate (${fmt(estimated)} words), as follows.
4. Words: one Jiten rank is matched to the JMdict entry that has most of
   its rows (every form and reading Jiten lists under the rank) as a written
   form with that reading, a kana row as a reading. Ties go to the
   kana-written entry, then the one with more priority tags, then the lower
   sequence number. ${fmt(matched.unmatched.length)} ranks match no entry; the ${fmt(unmatchedWithin.length)} within the cut
   below are listed in UNMATCHED.tsv (source \`jiten\`), never guessed. Words
   on JMdict's basic list (ichi1) among its 6,000 most frequent newspaper
   words (nf01–nf12) are in even when Jiten ranks them beyond the cut.
5. Left out (within the cut, unless on Waller's lists): grammar pieces on
   the project's list and grammar expressions (JMdict entries that are only
   expressions, start with a particle or the copula and have no form
   starting with a kanji: のだ, として), set phrases of a word, a particle and
   a verb (言葉を失う), written numbers (５分), noise (repeated letters,
   あああ; clipped sounds, っつ, ゲッ) and one-kana fragments that are not
   particles (${Object.entries(drops).sort().map(([k, n]) => `${k} ${fmt(n)}`).join(', ')}).
6. Frequency first: Jiten rank ≤ ${fmt(thresholds.R5)} → ≈ N5, ≤ ${fmt(thresholds.R4)} → ≈ N4, ≤ ${fmt(thresholds.R3)} → ≈ N3,
   ≤ ${fmt(thresholds.R2)} → ≈ N2, ≤ ${fmt(thresholds.R1)} → ≈ N1; beyond that a word is not listed (but see 4).
7. Kanji: when the hardest JLPT kanji level of the word's written form is
   harder, the word goes ONE level harder, never more, and not at all when
   JMdict gives it any priority tag. Kana-only and usually-kana words,
   ateji spellings (綺麗) and spellings with a kanji outside the jōyō set
   count as kana words.
8. JMdict's priority tags lift a word that rank puts at ≈ N2 or harder,
   to ≈ N3 at most: two levels for a word on JMdict's basic list (ichi1)
   among its 3,000 most frequent newspaper words (nf01–nf06), one level for
   one among the 6,000 most frequent (nf07–nf12), or tagged spec1 or gai1.
9. Outside the core list a word goes no easier than ≈ N4, except a kana
   function word (a pronoun, conjunction or auxiliary: これ, でも): ≈ N5 is
   the textbook core, and frequency in media does not make a word N5.
10. Slang, vulgar, derogatory and colloquial words and interjections not on
    JMdict's basic lists go no easier than ≈ N3; words whose main sense is
    archaic or obsolete are left out.
11. \`scripts/jlpt-words/floor.tsv\` (${fmt(floor.levelOf.size)} words) sets the easiest level of words
    a beginner course should not teach (rough speech, violence, fantasy, words
    too advanced for N5–N4), and \`junk.tsv\` (${fmt(junk.seqs.size)} entries) leaves out
    entries that are no vocabulary (a kana row matched the wrong word, bound
    readings, fragments, loose phrases); both from a review by agents acting
    as Japanese teachers (#350). Neither overrides a Waller level.
12. Then, on the estimated words (teacher review 2026-11-30): an inflected
    form of a listed word is dropped (${fmt(built.dropped.length)}: 疲れた, 頑張って; the past
    and te-form rules of the bundled ja-lemma table, and not for adverbs and
    nouns such as せめて), and a compound of listed words goes to its hardest
    part's level when that is easier (${fmt(built.compounds.length)}: お部屋, また今度, 久しぶりに;
    お/ご + a word, a word + さん/ちゃん/に/です/でした/だ, or two words one of
    which has two letters or more; the lower bounds of 10 and 11 still hold).

${SHIPPED_CUTS === 'base' ? `The rank cuts R5–R2 were fitted on 80 % of Waller's words to agree with
Waller's levels and checked on the other 20 % (held out by JMdict sequence
number); R1 is fitted so the whole list, Waller's words included, has
${fmt(TARGET_CUMULATIVE[4])} words, the commonly cited size of the JLPT vocabulary.` : `The rank cuts are fitted on the rank alone to the commonly cited cumulative
sizes of the JLPT vocabulary (${TARGET_CUMULATIVE.map(fmt).join(', ')} words up to N5 … N1;
sizes, not a list), the last one on the estimate's whole list; cuts fitted
to agree with Waller's levels did no better on held-out words (see
\`node scripts/prepare-jlpt-words.mjs --calibrate --openjlpt <dir>\`).`}
The rules above then move words, so the level sizes differ from the cited
sizes (see the level counts below). The checks of the estimate:

- the ${fmt(ce.words)} core words placed by the rules alone (the core switched off):
  ${fmt(ce.exact)} at their core level, ${fmt(ce.exact + ce.withinOne)} (${pct(ce.exact + ce.withinOne, ce.words)}) within one level, ${fmt(ce.unlisted)} not listed;
- ${fmt(anchors.held)} of ${fmt(anchors.anchors)} anchor words (scripts/jlpt-words/anchors.tsv) the estimate
  places are at or under their allowed level (${fmt(anchors.waller)} more keep their Waller level or a reviewed override);
- of the ${fmt(checks.singleKanji.words)} one-kanji words, ${fmt(checks.singleKanji.agree)} (${pct(checks.singleKanji.agree, checks.singleKanji.words)}) sit at their kanji's own level;
- of the ${fmt(ew.kanji)} JLPT kanji the words use, ${fmt(ew.same)} (${pct(ew.same, ew.kanji)}) first appear in a word
  at the kanji's own level, ${fmt(ew.easier)} in an easier one, ${fmt(ew.harder)} in a harder one;
- ${checks.monotonic ? 'no level is empty' : 'SOME LEVEL IS EMPTY'}.

A word can be a level off; treat a level as a rough guide. ${fmt(baseInList)} of the
listed words are on Waller's lists.

Each level lists its words by Jiten rank (unranked words last). Entries are
{"form", "reading"} for a word with a kanji form, its kana for a kana-only
word. ${fmt(total)} words; levels: ${countsLine(built.levels)}.

Input files from OpenJLPT (SHA-256):

${Object.keys(OPENJLPT_SHA256)
	.filter((n) => n.startsWith('data/json/vocab/') || n === 'LICENSE')
	.map((n) => `    ${openjlpt.sums[n]}  ${n}`)
	.join('\n')}
`
	});
	// One entry per line, like hsk-words: half the size, and a re-run diffs by word.
	await writeFile(join(opts.out, 'jlpt-words', 'levels.json'), levelsJSON(built.levels, 'word'));

	for (const line of reportLines({ matched, built, checks, thresholds, core, grammar, floor, junk, overrides, anchors })) console.log(line);
	for (const s of base.stats) console.log(`${baseStatsLine(s)}${s.unmatched.length || s.ambiguous.length ? `: ${[...s.unmatched, ...s.ambiguous.map((w) => `${w} (ambiguous)`)].join(' ')}` : ''}`);
	console.log(`Waller words in the list: ${built.fromBase} at their Waller level, ${coreInBase} in the core (${coreOverBase} of them at another level); overrides ${fromOverride}; estimated ${estimated}`);
	console.log(`jlpt-words: ${total} words written to ${join(opts.out, 'jlpt-words')}`);
}

if (process.argv[1] !== undefined && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) {
	try {
		await main();
	} catch (err) {
		if (!(err instanceof PackError)) throw err;
		console.error(`prepare-jlpt-words: ${err.message}`);
		process.exit(1);
	}
}
