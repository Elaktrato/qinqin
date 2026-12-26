#!/usr/bin/env node
// The agent step of the topic labels (#220), a maintainer step like the
// picture matcher: it needs the `claude` command line and is never part of a
// build or a test.
//
//   node scripts/topic-agents.mjs plan <zh|ja|ru|pt|es|ms|ko|lt|en|it|fr> [--list <levels.json>] [--ru <dir> --cache <dir>] [--pt <dir> --cache <dir>] [--es <dir>] [--it <dir>] [--fr <dir>] [--ms <dir>] [--ko <dir>] [--lt <dir>] [--en <dir>]
//       puts the words no batch has yet into new batches
//       scripts/topics/<lang>/batch-NN.json (items only); existing batches
//       are kept, so a changed list only adds work. Chinese: HSK 1-4 of plugins/data/hsk-words. Japanese:
//       ≈ N5-N3 of --list (default plugins/data/jlpt-words/levels.json). Russian (#723):
//       A1-B1 of ru-levels, then the other levels' words with an OpenMoji
//       picture, from --ru <dir> (a russianpacks build: ru-words,
//       openrussian-en, openrussian-de, ru-levels; none is in git) and
//       --cache <dir> (the pinned OpenMoji data and CLDR Russian names,
//       scripts/images/pins.json, downloaded there once). Portuguese (#747):
//       ≈ A1-≈ B1 of pt-levels, then the other levels' words with an OpenMoji
//       picture, each a written form keyed to the pt-words entry it resolves
//       to, from --pt <dir> (a portuguesepacks build with pt-words,
//       enwiktionary-pt-en and pt-levels; none is in git); --cache as for
//       Russian, with CLDR's pt and pt-PT names. Spanish (#207): ≈ A1-≈ B1
//       of es-levels, no pictures, each form keyed to the es-words entry it
//       resolves to, from --es <dir> (a spanishpacks build with es-words,
//       enwiktionary-es-en and es-levels, or the release packs unzipped
//       there; none is in git); no --cache. Malay (#210): A1-B1 of the
//       ms-levels placements, each keyed by its written form, the English
//       meanings from --ms <dir> (a malaypacks build; run ms needs it too).
//       Korean (#209): the beginner and intermediate entries of ko-words (the
//       Basic Korean Dictionary's own levels), each keyed by its entry key
//       (krdict:<id>) with its part of speech, semantic category and krdict
//       topic, the English meanings from krdict-en, from --ko <dir> (a
//       directory with the unpacked ko-words and krdict-en packs; run ko needs
//       it too). Their suggestion is mostly the tables' (ko-categories.tsv,
//       ko-krdict-topics.tsv): run ko suggest asks only for the words the
//       tables leave without a topic.
//       Lithuanian (#206): A1-B1 of the lt-levels placements, each keyed by
//       its lt-words entry key, the English meanings from --lt <dir> (a
//       lithuanianpacks build or the release packs unzipped there, with
//       enwiktionary-lt-en and lt-en-ai; run lt needs it too).
//       Italian: as Spanish, ≈ A1-≈ B1 of it-levels keyed to the it-words
//       entries, from --it <dir> (a romancepacks build for it, or the release
//       packs unzipped there, with it-words, enwiktionary-it-en and it-levels).
//       French: as Italian, ≈ A1-≈ B1 of fr-levels keyed to the fr-words
//       entries, from --fr <dir> (a romancepacks build for fr, or the release
//       packs unzipped there, as plugins/data after make data, with fr-words,
//       enwiktionary-fr-en and fr-levels).
//       English: A1-B1 of the en-levels placements, each keyed by the
//       en-words entry its form resolves to, the English definitions from
//       --en <dir> (an englishpacks build or the release packs unzipped there,
//       with en-words and enwiktionary-en-en; run en needs it too).
//   node scripts/topic-agents.mjs rekey <pt|es|it|fr> --pt <dir> | --es <dir> | --it <dir> | --fr <dir>
//       moves the Portuguese batch items to the keys of another pt-words
//       build (the entry each form's level row resolves to: its own key, else
//       the first entry of the form; an item stays where another item of its
//       form holds that key) and lists what changed: run
//       it on each new build before plan pt, then label the changed items
//       (Spanish, Italian and French the same, with an es-, it- or fr-words build).
//   node scripts/topic-agents.mjs prune <pt|es|it|fr> --pt <dir> --cache <dir> | --es <dir> | --it <dir> | --fr <dir>
//       drops the Portuguese batch items (and every stage's answers about them)
//       whose form the build's words no longer name (it left ≈ A1-≈ B1 and has
//       no picture), and lists them: run it with rekey, before plan pt.
//   node scripts/topic-agents.mjs run <zh|ja|ru|pt|es|ms|lt|en|it|fr> <suggest|a|b|c|d> [--list <levels.json>] [--ru <dir> --cache <dir>] [--jobs N] [--batches 1,3] [--answers <dir>]
//       asks the stage's agent (scripts/topics/reviewers.json) about every
//       batch and writes its answers into the batch file: `suggest` labels
//       the words, `a` and `b` are two teachers reviewing the suggestion
//       independently, `c` decides the words where a and b disagree, `d`
//       (the same teacher as c) checks every sense entry the decision kept.
//       Items an agent skipped are asked again (twice at most).
//       With --answers <dir> no agent is called (where `claude -p` cannot run, the
//       agents are run by hand): each batch's answers so far are read from
//       <dir>/answers/<stage>/<NNN>.out (and <NNN>-2.out, … for the retries) into
//       the batch file, and the prompt for the words still unanswered is written
//       to <dir>/prompts/<stage>/<NNN>[-k].md, which names the answer file it
//       wants; <dir>/prompts/<stage>/INDEX.tsv lists the open prompts. Run it
//       again once the answers exist.
//
// The prompts carry the dictionary senses (CC-CEDICT, JMdict; OpenRussian's
// English and German meanings) of each word; Portuguese and Spanish prompts carry
// the word and its part of speech (the teachers know the words; run pt and run es
// read only the batches);
// the batch files keep only the words and the answers. The decision rule is
// topics-lib.mjs `decide`; scripts/build-topic-labels.mjs makes the files.
import { spawn } from 'node:child_process';
import { existsSync, mkdirSync, readFileSync, readdirSync, writeFileSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { gunzipSync } from 'node:zlib';
import { openmojiConcepts, parseJMdict, parseTsv, svgLooksPlain } from './images-lib.mjs';
import { fetchPinned, zipExtract, zipList } from './images-io.mjs';
import { matchEntries } from './picture-match.mjs';
import { batchFiles, inputs, root } from './build-topic-labels.mjs';
import { GROUP_TOPICS_HEADER, cedictSenses, decide, exchangeFiles, groupRows, groupTopics, jaTargets, koSuggest, koTargets, ltTargets, enTargets, msTargets, overlayAnnotations, parseJsonLines, pictureTopics, ptPrune, ptRekey, ptTargets, ptWordInfo, readAnswers, ruTargets, senseRows, zhTargets } from './topics-lib.mjs';

const BATCH = 150;
const JA_LEVELS = ['≈ N5', '≈ N4', '≈ N3'];
const RU_LEVELS = ['A1', 'A2', 'B1'];
const PT_LEVELS = ['≈ A1', '≈ A2', '≈ B1'];
const ES_LEVELS = ['≈ A1', '≈ A2', '≈ B1'];
const IT_LEVELS = ['≈ A1', '≈ A2', '≈ B1'];
const FR_LEVELS = ['≈ A1', '≈ A2', '≈ B1'];
const MS_LEVELS = ['A1', 'A2', 'B1'];
const LT_LEVELS = ['A1', 'A2', 'B1'];
const EN_LEVELS = ['A1', 'A2', 'B1'];
// as scripts/build-picture-map.mjs: a concept names at most this many words of a language
const MAX_PER_CONCEPT = 12;

function opts(a) {
	const o = { list: '', ru: '', pt: '', es: '', ms: '', ko: '', lt: '', en: '', it: '', fr: '', cache: '', answers: '', jobs: 4, batches: null };
	for (let i = 0; i < a.length; i += 2) {
		if (a[i] === '--list') o.list = a[i + 1];
		else if (a[i] === '--ru') o.ru = a[i + 1];
		else if (a[i] === '--pt') o.pt = a[i + 1];
		else if (a[i] === '--es') o.es = a[i + 1];
		else if (a[i] === '--ms') o.ms = a[i + 1];
		else if (a[i] === '--ko') o.ko = a[i + 1];
		else if (a[i] === '--lt') o.lt = a[i + 1];
		else if (a[i] === '--en') o.en = a[i + 1];
		else if (a[i] === '--it') o.it = a[i + 1];
		else if (a[i] === '--fr') o.fr = a[i + 1];
		else if (a[i] === '--cache') o.cache = a[i + 1];
		else if (a[i] === '--answers') o.answers = resolve(a[i + 1]);
		else if (a[i] === '--jobs') o.jobs = Number(a[i + 1]);
		else if (a[i] === '--batches') o.batches = a[i + 1].split(',').map(Number);
		else throw new Error(`unknown option ${a[i]}`);
	}
	return o;
}

const jsonOf = (file) => JSON.parse(readFileSync(file, 'utf8'));
const entriesOfPack = (dir, file) => jsonOf(join(dir, file)).entries;

/** The pinned OpenMoji concepts with CLDR's names in one language (`cldr`: lang -> annotations), as build-picture-map.mjs makes them. */
async function concepts(o, cldr) {
	const pins = jsonOf(join(root, 'scripts/images/pins.json'));
	const om = JSON.parse((await fetchPinned(pins.openmoji.data, o.cache)).buf.toString('utf8'));
	const zip = (await fetchPinned(pins.openmoji.zip, o.cache)).file;
	const svgs = zipExtract(zip, join(o.cache, 'openmoji-svg'));
	const have = new Set(zipList(zip).filter((n) => n.endsWith('.svg')).map((n) => n.slice(0, -4)).filter((n) => svgLooksPlain(readFileSync(join(svgs, n + '.svg'), 'utf8'))));
	return { om, list: openmojiConcepts(om, cldr, have) };
}

/**
 * The Russian targets (#723). The pictures: the picture matcher (scripts/picture-match.mjs) run on the words of
 * ru-levels with OpenRussian's English meanings and CLDR's Russian emoji names, as build-picture-map.mjs runs it for
 * Chinese and Japanese, and each matched picture's OpenMoji group read through openmoji-topics.tsv. Nothing of it is
 * written: the pictures only choose words and give the agents a hint (no Russian picture mapping exists yet).
 */
async function ruTargetList(o) {
	if (!o.ru || !o.cache) throw new Error('Russian needs --ru <dir> (a russianpacks build with ru-levels) and --cache <dir>');
	const words = entriesOfPack(join(o.ru, 'ru-words'), 'dictionary.json');
	const senses = (pack) => new Map(entriesOfPack(join(o.ru, pack), 'glosses.json').map((g) => [g.key, g.senses]));
	const glosses = { en: senses('openrussian-en'), de: senses('openrussian-de') };
	const levels = jsonOf(join(o.ru, 'ru-levels', 'levels.json'));
	const pins = jsonOf(join(root, 'scripts/images/pins.json'));
	const { om, list } = await concepts(o, { ru: JSON.parse((await fetchPinned(pins.cldr.ru, o.cache)).buf.toString('utf8')).annotations.annotations });
	// every levelled word, once, as the server resolves its row (the first entry of the form)
	const first = new Map();
	for (const w of words) if (!first.has(w.written)) first.set(w.written, w);
	const pool = [];
	const seen = new Set();
	for (const level of levels.levels) {
		for (const e of level.entries) {
			const w = first.get(typeof e === 'string' ? e : e.form);
			if (!w || seen.has(w.key)) continue;
			seen.add(w.key);
			// OpenRussian writes a verb's meaning without "to" (кача́ть: rock, shake): the matcher reads "to" as the mark of
			// a verb, which matches verb pictures only, so a verb never takes a thing's picture (выноси́ть "bear")
			const verb = (w.pos ?? []).includes('verb');
			const senses = (glosses.en.get(w.key) ?? []).map((gs) => (verb ? gs.map((g) => (/^to\s/i.test(g) ? g : `to ${g}`)) : gs));
			pool.push({ target: w.key, forms: [w.written], senses, note: w.written, rank: pool.length });
		}
	}
	const rows = matchEntries(pool, list, 'ru', { maxPerConcept: MAX_PER_CONCEPT }).rows.map((r) => ({ ...r, language: 'ru', sense: String(r.sense) }));
	const table = parseTsv(readFileSync(join(root, 'scripts/topics/openmoji-topics.tsv'), 'utf8'), GROUP_TOPICS_HEADER);
	const picture = pictureTopics(rows, 'ru', groupRows(om, new Set(rows.map((r) => r.concept))), groupTopics(table, inputs().ids));
	return ruTargets(levels, words, glosses, picture, RU_LEVELS);
}

/** Portuguese: each levelled form's key, part of speech and English meanings, from a portuguesepacks build (--pt). */
function ptInfo(o) {
	if (!o.pt) throw new Error('Portuguese needs --pt <dir> (a portuguesepacks build with pt-words, enwiktionary-pt-en and pt-levels)');
	const words = entriesOfPack(join(o.pt, 'pt-words'), 'dictionary.json');
	const glosses = new Map(entriesOfPack(join(o.pt, 'enwiktionary-pt-en'), 'glosses.json').map((g) => [g.key, g.senses]));
	return ptWordInfo(words, glosses);
}

/**
 * The Portuguese targets (#747), the pictures found as for Russian: the picture matcher on the levelled forms with
 * their English meanings (a verb's with "to") and CLDR 49's names, pt-PT's over pt's (autocarro, not ônibus).
 */
async function ptTargetList(o) {
	if (!o.cache) throw new Error('Portuguese needs --cache <dir> (the pinned OpenMoji data and CLDR names)');
	const info = ptInfo(o);
	const levels = jsonOf(join(o.pt, 'pt-levels', 'levels.json'));
	const pins = jsonOf(join(root, 'scripts/images/pins.json'));
	const names = async (pin) => JSON.parse((await fetchPinned(pin, o.cache)).buf.toString('utf8')).annotations.annotations;
	const { om, list } = await concepts(o, { pt: overlayAnnotations(await names(pins.cldr.pt), await names(pins.cldr['pt-PT'])) });
	const pool = [];
	const seen = new Set();
	for (const level of levels.levels) {
		for (const e of level.entries) {
			const form = typeof e === 'string' ? e : e.form;
			const w = info.get(form);
			if (!w || seen.has(form)) continue;
			seen.add(form);
			const senses = w.senses.map((gs) => (w.pos === 'verb' ? gs.map((g) => (/^to\s/i.test(g) ? g : `to ${g}`)) : gs));
			pool.push({ target: form, forms: [form], senses, note: form, rank: pool.length });
		}
	}
	const rows = matchEntries(pool, list, 'pt', { maxPerConcept: MAX_PER_CONCEPT }).rows.map((r) => ({ ...r, language: 'pt', sense: String(r.sense) }));
	const table = parseTsv(readFileSync(join(root, 'scripts/topics/openmoji-topics.tsv'), 'utf8'), GROUP_TOPICS_HEADER);
	const picture = pictureTopics(rows, 'pt', groupRows(om, new Set(rows.map((r) => r.concept))), groupTopics(table, inputs().ids));
	return ptTargets(levels, info, picture, PT_LEVELS);
}

/** Spanish (#207): each levelled form's key, part of speech and English meanings, from a spanishpacks build (--es). */
function esInfo(o) {
	if (!o.es) throw new Error('Spanish needs --es <dir> (a spanishpacks build with es-words, enwiktionary-es-en and es-levels)');
	const words = entriesOfPack(join(o.es, 'es-words'), 'dictionary.json');
	const glosses = new Map(entriesOfPack(join(o.es, 'enwiktionary-es-en'), 'glosses.json').map((g) => [g.key, g.senses]));
	return ptWordInfo(words, glosses);
}

/** The Spanish targets (#207): ≈ A1-≈ B1 of es-levels, no pictures (no Spanish picture matching yet). */
const esTargetList = (o) => ptTargets(jsonOf(join(o.es, 'es-levels', 'levels.json')), esInfo(o), new Map(), ES_LEVELS);

/** Italian words as Spanish ones: the it-words entry each written form resolves to, with its English meanings. */
function itInfo(o) {
	if (!o.it) throw new Error('Italian needs --it <dir> (a romancepacks build with it-words, enwiktionary-it-en and it-levels)');
	const words = entriesOfPack(join(o.it, 'it-words'), 'dictionary.json');
	const glosses = new Map(entriesOfPack(join(o.it, 'enwiktionary-it-en'), 'glosses.json').map((g) => [g.key, g.senses]));
	return ptWordInfo(words, glosses);
}

/** French words as Italian ones: the fr-words entry each written form resolves to, with its English meanings. */
function frInfo(o) {
	if (!o.fr) throw new Error('French needs --fr <dir> (a romancepacks build with fr-words, enwiktionary-fr-en and fr-levels)');
	const words = entriesOfPack(join(o.fr, 'fr-words'), 'dictionary.json');
	const glosses = new Map(entriesOfPack(join(o.fr, 'enwiktionary-fr-en'), 'glosses.json').map((g) => [g.key, g.senses]));
	return ptWordInfo(words, glosses);
}

/** Each form of every level of a levels file -> its word (ptWordInfo): the entry the row's own key names, else the first
 * entry of the form (a form no entry has keeps the plain lookup). */
function rowInfo(levels, info) {
	const out = new Map(info);
	out.byKey = info.byKey;
	const seen = new Set();
	for (const level of levels.levels)
		for (const e of level.entries) {
			const row = typeof e === 'string' ? { form: e } : e;
			if (seen.has(row.form)) continue;
			seen.add(row.form);
			if (row.key && info.byKey.has(row.key)) out.set(row.form, info.byKey.get(row.key));
		}
	return out;
}

/** The Italian targets: ≈ A1-≈ B1 of it-levels, no pictures. */
const itTargetList = (o) => ptTargets(jsonOf(join(o.it, 'it-levels', 'levels.json')), itInfo(o), new Map(), IT_LEVELS);

/** The French targets: ≈ A1-≈ B1 of fr-levels, no pictures. */
const frTargetList = (o) => ptTargets(jsonOf(join(o.fr, 'fr-levels', 'levels.json')), frInfo(o), new Map(), FR_LEVELS);

/** Portuguese (and Spanish) words as the batches hold them: run pt needs no build (the prompts show the word and its part of speech). */
const ptBatchWords = (lang = 'pt') =>
	batchFiles(lang).flatMap((f) => JSON.parse(readFileSync(f, 'utf8')).items.map((it) => ({ key: it.key, form: it.form, pos: it.key.split('|')[1] ?? '', senses: [], picture: it.picture ?? [] })));

/**
 * The Malay targets (#210): the A1-B1 words of the ms-levels placements (server/tools/malaypacks/levels-placements.tsv,
 * in level and file order), each keyed by its written form (the Malay dictionaries' key), with its English meanings
 * from --ms <dir> (a malaypacks build with enwiktionary-ms-en and ms-en-ai; neither is in git). No picture hints.
 */
function msTargetList(o) {
	if (!o.ms) throw new Error('Malay needs --ms <dir> (a malaypacks build with enwiktionary-ms-en and ms-en-ai)');
	// a dictionary entry line is one sense; a word Wiktionary has takes no AI meanings
	const senses = new Map();
	for (const pack of ['enwiktionary-ms-en', 'ms-en-ai']) {
		const file = join(o.ms, pack, 'dictionary.json');
		if (!existsSync(file)) throw new Error(`${file}: missing`);
		const own = new Map();
		for (const e of jsonOf(file).entries) {
			if (senses.has(e.written)) continue;
			const gs = (e.glosses ?? []).map((g) => (pack === 'ms-en-ai' ? `(AI) ${g}` : g));
			own.set(e.written, [...(own.get(e.written) ?? []), ...gs]);
		}
		for (const [w, gs] of own) senses.set(w, gs);
	}
	const placements = readFileSync(join(root, 'server/tools/malaypacks/levels-placements.tsv'), 'utf8');
	return msTargets(placements, senses, MS_LEVELS);
}

/** The Korean targets (#209): koTargets on the ko-words and krdict-en packs of --ko <dir> (neither is in git). */
function koTargetList(o) {
	if (!o.ko) throw new Error('Korean needs --ko <dir> (the unpacked ko-words and krdict-en packs)');
	const glosses = new Map(entriesOfPack(join(o.ko, 'krdict-en'), 'glosses.json').map((g) => [g.key, g.senses]));
	return koTargets(entriesOfPack(join(o.ko, 'ko-words'), 'dictionary.json'), glosses);
}

/**
 * The Lithuanian targets (#206): the A1-B1 words of the lt-levels placements (server/tools/lithuanianpacks/
 * levels-placements.tsv, in level and file order), each keyed by its lt-words entry key, with its English meanings from
 * --lt <dir> (a lithuanianpacks build, or the release packs unzipped there, with enwiktionary-lt-en and lt-en-ai;
 * neither is in git). No picture hints.
 */
function ltTargetList(o) {
	if (!o.lt) throw new Error('Lithuanian needs --lt <dir> (a lithuanianpacks build with enwiktionary-lt-en and lt-en-ai)');
	// a sense is one numbered meaning; a word Wiktionary has takes no AI meanings
	const senses = new Map();
	for (const pack of ['enwiktionary-lt-en', 'lt-en-ai']) {
		const file = join(o.lt, pack, 'glosses.json');
		if (!existsSync(file)) throw new Error(`${file}: missing`);
		for (const e of jsonOf(file).entries) {
			if (senses.has(e.key) || !e.senses?.length) continue;
			senses.set(e.key, e.senses.map((gs) => (pack === 'lt-en-ai' ? `(AI) ${gs.join('; ')}` : gs.join('; '))));
		}
	}
	const placements = readFileSync(join(root, 'server/tools/lithuanianpacks/levels-placements.tsv'), 'utf8');
	return ltTargets(placements, senses, LT_LEVELS);
}

/**
 * The English targets: the A1-B1 words of the en-levels placements (server/tools/englishpacks/levels-placements.tsv,
 * in level and file order), each keyed by the en-words entry its form resolves to, with its English definitions from
 * --en <dir> (an englishpacks build, or the release packs unzipped there, with en-words and enwiktionary-en-en; neither
 * is in git). No picture hints.
 */
function enTargetList(o) {
	if (!o.en) throw new Error('English needs --en <dir> (an englishpacks build with en-words and enwiktionary-en-en)');
	const words = join(o.en, 'en-words', 'dictionary.json');
	const glosses = join(o.en, 'enwiktionary-en-en', 'glosses.json');
	for (const f of [words, glosses]) if (!existsSync(f)) throw new Error(`${f}: missing`);
	const senses = new Map(jsonOf(glosses).entries.filter((e) => e.senses?.length).map((e) => [e.key, e.senses.map((gs) => gs.join('; '))]));
	const placements = readFileSync(join(root, 'server/tools/englishpacks/levels-placements.tsv'), 'utf8');
	return enTargets(placements, jsonOf(words).entries, senses, EN_LEVELS);
}

async function targets(lang, o, cmd) {
	if (lang === 'ru') return ruTargetList(o);
	if (lang === 'ko') return koTargetList(o);
	if (lang === 'ms') return msTargetList(o);
	if (lang === 'lt') return ltTargetList(o);
	if (lang === 'en') return enTargetList(o);
	if (lang === 'pt') return cmd === 'plan' ? ptTargetList(o) : ptBatchWords();
	if (lang === 'es') return cmd === 'plan' ? esTargetList(o) : ptBatchWords('es');
	if (lang === 'it') return cmd === 'plan' ? itTargetList(o) : ptBatchWords('it');
	if (lang === 'fr') return cmd === 'plan' ? frTargetList(o) : ptBatchWords('fr');
	const list = o.list;
	const picture = inputs().picture(lang);
	if (lang === 'zh') {
		const levels = JSON.parse(readFileSync(join(root, 'plugins/data/hsk-words/levels.json'), 'utf8'));
		const senses = cedictSenses(gunzipSync(readFileSync(join(root, 'plugins/data/cedict/dictionary.txt.gz'))).toString('utf8'));
		return zhTargets(levels, senses, picture, 4);
	}
	const file = list || join(root, 'plugins/data/jlpt-words/levels.json');
	if (!existsSync(file)) throw new Error(`no Japanese word list: pass --list <levels.json> (a jlpt-words levels file)`);
	const jmdict = parseJMdict(gunzipSync(readFileSync(join(root, 'plugins/data/jmdict/jmdict.xml.gz'))).toString('utf8'));
	return jaTargets(JSON.parse(readFileSync(file, 'utf8')), jmdict, picture, JA_LEVELS);
}

const LANGUAGE = { zh: 'Mandarin Chinese', ja: 'Japanese', ru: 'Russian', pt: 'European Portuguese (the Portuguese of Portugal)', es: 'Spanish (the Spanish of Spain)', ms: 'Malay (Standard Malay of Malaysia)', ko: 'Korean (the standard Korean of South Korea)', lt: 'Lithuanian (Standard Lithuanian)', en: 'British English (taught to adults whose first language is German or Croatian)', it: 'Italian (standard Italian as taught in Italy)', fr: 'French (the standard French of France, taught to adults whose first language is English or German)' };

function topicBlock() {
	const list = JSON.parse(readFileSync(join(root, 'docs/contracts/topics/topics.json'), 'utf8')).topics;
	return list.map((t) => `- ${t.id}: ${t.scope}`).join('\n');
}

const senseList = (senses) => senses.map((s) => `${s.n})${s.reading ? ` [${s.reading}]` : ''} ${s.glosses.join('; ')}`).join('  ');
const sensesText = (w) => {
	// Russian: OpenRussian's English and German meanings (either may be missing)
	if (w.de) return `English: ${senseList(w.senses) || '-'}; German: ${senseList(w.de) || '-'}`;
	return senseList(w.senses) || '(no dictionary entry found)';
};
const labelText = (v) => (v ? `${v.t.join(', ')}${v.s ? Object.entries(v.s).map(([n, t]) => `; sense ${n}: ${t.join(', ')}`).join('') : ''}` : '-');
const wordLine = (w) =>
	w.lang === 'pt' || w.lang === 'es' || w.lang === 'it' || w.lang === 'fr'
		? `${w.i} | ${w.form} (${w.pos}) | picture: ${w.picture.join(', ') || '-'}`
		: w.lang === 'ms'
			? `${w.i} | ${w.form} | ${sensesText(w)}`
			: w.lang === 'ko' || w.lang === 'lt' || w.lang === 'en'
				? `${w.i} | ${w.form} (${w.pos}) | ${sensesText(w)}`
				: `${w.i} | ${w.form} | ${w.reading ?? ''}${w.pos ? ` (${w.pos})` : ''} | ${sensesText(w)} | picture: ${w.picture.join(', ') || '-'}`;

const RULES_COMMON = `Rules for labels:
- 1 to 3 topic ids per word, the best fit first: the theme a teacher would teach the word in.
- Every word gets at least one topic. Grammar words (particles, pronouns, question words, conjunctions, auxiliaries, degree and negation adverbs) are "function"; general adjectives "qualities"; general verbs "actions", "movement", "thinking" or "communication"; time words "time" or "calendar"; counters and units "measures".
- The word is labelled as a whole by "t", as the course means it: the listed reading and the meanings a learner at HSK 1-4 or JLPT N5-N3 meets. Only when one of those common senses belongs to a clearly different topic (for example "bank" of money and of a river), add "s": {"<sense number>": [topics]} for that sense. Senses that fit "t", rare senses and senses of another reading need no entry.
- Fewer, better topics: add a second or third topic only when a teacher would really teach the word in that unit too.
- "picture" is the topic of an emoji picture matched to the word; it can be wrong.
- Use only the topic ids listed.`;

// Russian labels are whole words (topics-lib.mjs senseRows): no "s"; the stress-marked form is the word
const RULES_RU = RULES_COMMON.replace(
	/- The word is labelled as a whole by "t"[^\n]*\n/,
	'- The word is labelled as a whole by "t", as the course means it: the stress-marked word (stress shown with an accent, ё always written) and the meanings a learner at A1-B1 (beginner to intermediate) meets. There are no sense entries: when two common meanings belong to clearly different topics (ключ: key and spring), give both topics in "t", the more common first. Rare, figurative and vulgar meanings do not choose a topic; common slang counts as a normal meaning.\n'
);
// Portuguese labels are whole words too (topics-lib.mjs senseRows), for the Portuguese of Portugal
const RULES_PT = RULES_COMMON.replace(
	/- The word is labelled as a whole by "t"[^\n]*\n/,
	'- The word is labelled as a whole by "t", as a course of European Portuguese (Portugal, the 1990 spelling as Portugal applies it) means it: the word with the part of speech given and the meanings a learner at A1-B1 (beginner to intermediate) meets in Portugal. There are no sense entries: when two common meanings belong to clearly different topics (banco: bank and bench), give both topics in "t", the more common first. Brazilian-only meanings, rare, figurative and vulgar meanings do not choose a topic; common slang counts as a normal meaning. A rude word still gets the topic of its plain meaning.\n'
);
// Spanish (#207): whole words, for the Spanish of Spain; Latin American words and meanings are labelled, not taught
const RULES_ES = RULES_COMMON.replace(
	/- The word is labelled as a whole by "t"[^\n]*\n/,
	'- The word is labelled as a whole by "t", as a course of the Spanish of Spain (vosotros, coche, ordenador, móvil) means it: the word with the part of speech given and the meanings a learner at A1-B1 (beginner to intermediate) meets in Spain. There are no sense entries: when two common meanings belong to clearly different topics (banco: bank and bench), give both topics in "t", the more common first. Latin American-only meanings, rare, figurative and vulgar meanings do not choose a topic; common slang counts as a normal meaning. A rude word still gets the topic of its plain meaning.\n'
);
// Malay labels are whole words too (topics-lib.mjs senseRows), for the Malay of Malaysia
const RULES_MS = RULES_COMMON.replace(
	/- The word is labelled as a whole by "t"[^\n]*\n/,
	'- The word is labelled as a whole by "t", as a course of Standard Malay of Malaysia means it: the word and the meanings a learner at A1-B1 (beginner to intermediate) meets in Malaysia. There are no sense entries: when two common meanings belong to clearly different topics (buku: book and knuckle; bulan: moon and month), give both topics in "t", the more common first. Indonesian-only, rare, figurative and vulgar meanings do not choose a topic; common colloquial words count as normal. An affixed word (pekerjaan, berjalan) is labelled by its own meaning, not its root\'s.\n'
).replace(/- "picture" is the topic of an emoji picture[^\n]*\n/, '');
// Korean labels are whole words too (topics-lib.mjs senseRows): one Basic Korean Dictionary entry each
const RULES_KO = RULES_COMMON.replace(
	/- The word is labelled as a whole by "t"[^\n]*\n/,
	'- The word is one entry of the Basic Korean Dictionary (a homograph is another entry), labelled as a whole by "t", as a course of Korean means it: the word with the part of speech given and the meanings a learner at beginner to intermediate level meets in South Korea. There are no sense entries: when two common meanings belong to clearly different topics, give both topics in "t", the more common first. Rare, figurative and vulgar meanings do not choose a topic. A -하다 verb or a derived word is labelled by its own meaning; affixes, endings and auxiliary verbs are "function" unless their meaning clearly belongs to a theme; an idiom (phrase) by what it means, not by its literal words.\n'
).replace(/- "picture" is the topic of an emoji picture[^\n]*\n/, '');
// Lithuanian (#206): whole words, keyed by the lt-words entry (homographs apart)
const RULES_LT = RULES_COMMON.replace(
	/- The word is labelled as a whole by "t"[^\n]*\n/,
	'- The word is labelled as a whole by "t", as a course of Standard Lithuanian means it: the word with the part of speech given and the meanings a learner at A1-B1 (beginner to intermediate) meets in Lithuania. There are no sense entries: when two common meanings belong to clearly different topics (kasa: cash desk and braid; laukas: field and outdoors), give both topics in "t", the more common first. Rare, dialect, figurative and vulgar meanings do not choose a topic. A derived word (darbininkas, mokykla) is labelled by its own meaning, not its root\'s.\n'
).replace(/- "picture" is the topic of an emoji picture[^\n]*\n/, '');
// English: whole words, keyed by the en-words entry; British English taught, American words labelled
const RULES_EN = RULES_COMMON.replace(
	/- The word is labelled as a whole by "t"[^\n]*\n/,
	'- The word is labelled as a whole by "t", as a course of British English means it: the word with the part of speech given and the meanings a learner at A1-B1 (beginner to intermediate) meets in Britain. There are no sense entries: when two common meanings belong to clearly different topics (bank: money and river; flat: an apartment and level), give both topics in "t", the more common first. Rare, dated, regional, figurative and vulgar meanings do not choose a topic, even when the dictionary lists them first; common informal words count as normal. A phrasal or derived word (get up, teacher) is labelled by its own meaning.\n'
).replace(/- "picture" is the topic of an emoji picture[^\n]*\n/, '');
// Italian: whole words, for standard Italian; regional words and meanings are labelled, not taught
const RULES_IT = RULES_COMMON.replace(
	/- The word is labelled as a whole by "t"[^\n]*\n/,
	'- The word is labelled as a whole by "t", as a course of standard Italian (as taught in Italy) means it: the word with the part of speech given and the meanings a learner at A1-B1 (beginner to intermediate) meets in Italy. There are no sense entries: when two common meanings belong to clearly different topics (pianta: plant and map; riso: rice and laughter), give both topics in "t", the more common first. Regional, rare, dated, figurative and vulgar meanings do not choose a topic; common colloquial words count as normal. A rude word still gets the topic of its plain meaning.\n'
).replace(/- "picture" is the topic of an emoji picture[^\n]*\n/, '');
// French: whole words, for the standard French of France; Belgian, Swiss, Canadian and African meanings are labelled, not taught
const RULES_FR = RULES_COMMON.replace(
	/- The word is labelled as a whole by "t"[^\n]*\n/,
	'- The word is labelled as a whole by "t", as a course of the standard French of France means it: the word with the part of speech given and the meanings a learner at A1-B1 (beginner to intermediate) meets in France. There are no sense entries: when two common meanings belong to clearly different topics (livre: book and pound; glace: ice cream and mirror), give both topics in "t", the more common first. Belgian, Swiss, Quebec and other regional meanings, rare, dated, literary, figurative and vulgar meanings do not choose a topic; common informal words (le boulot, la bagnole) count as normal. A rude word still gets the topic of its plain meaning.\n'
).replace(/- "picture" is the topic of an emoji picture[^\n]*\n/, '');
const rules = (lang) =>
	lang === 'fr' ? RULES_FR : lang === 'it' ? RULES_IT : lang === 'ru' ? RULES_RU : lang === 'pt' ? RULES_PT : lang === 'es' ? RULES_ES : lang === 'ms' ? RULES_MS : lang === 'ko' ? RULES_KO : lang === 'lt' ? RULES_LT : lang === 'en' ? RULES_EN : RULES_COMMON;

function prompt(lang, stage, role, words, batch) {
	const head = `You are ${role[0].toLowerCase()}${role.slice(1)}\n\nA language-learning app for ${LANGUAGE[lang]} fills its course units by theme. Each word gets topics from this fixed list (id: what belongs to it):\n\n${topicBlock()}\n\n${rules(lang)}\n\n`;
	const fmt = lang === 'ru'
		? 'Each word line is: number | word | stress-marked word (part of speech) | its English and German dictionary meanings (numbered) | picture topic.'
		: lang === 'pt' || lang === 'es' || lang === 'it' || lang === 'fr'
			? 'Each word line is: number | word (part of speech) | picture topic.'
			: lang === 'ms'
				? 'Each word line is: number | word | its English dictionary meanings (numbered; meanings marked AI were written by an AI model).'
				: lang === 'ko'
					? 'Each word line is: number | word (part of speech) | its English dictionary meanings (numbered).'
					: lang === 'lt' || lang === 'en'
						? 'Each word line is: number | word (part of speech) | its English dictionary meanings (numbered; meanings marked AI were written by an AI model).'
						: 'Each word line is: number | word | reading | dictionary senses (numbered) | picture topic.';
	// Russian labels have no sense entries (topics-lib.mjs senseRows)
	const s = senseRows(lang) ? ', "s": {...} (only if needed)' : '';
	if (stage === 'suggest') {
		const form = senseRows(lang) ? '{"i": <number>, "t": ["topic", ...]} or {"i": <number>, "t": [...], "s": {"2": ["topic"]}}' : '{"i": <number>, "t": ["topic", ...]}';
		return `${head}Label these words. ${fmt}\n\n${words.map(wordLine).join('\n')}\n\nAnswer with one JSON object per line and nothing else, one line per word, in the same order: ${form}.`;
	}
	const sug = readAnswers(batch.suggest, ids(), { senses: senseRows(lang) });
	if (stage === 'a' || stage === 'b') {
		return `${head}As an experienced teacher, review the proposed labels critically; do not approve a label only because it is not wrong. For each word, think of the themed unit of a beginner or intermediate course you would teach it in, then check: is the first topic that unit? Is a topic missing that a teacher would expect? Is a topic there that would put the word into a unit where it does not belong (a loose association, a rare sense, a sense of another reading)? ${senseRows(lang) ? 'Is a sense entry needed, or one there that should go? ' : ''}Correct anything you would correct in a colleague's syllabus. ${fmt} The proposal follows "=>".\n\n${words.map((w) => `${wordLine(w)} => ${labelText(sug.get(w.i))}`).join('\n')}\n\nAnswer with one JSON object per line and nothing else, one line per word, in the same order: {"i": <number>, "v": "ok"} when the proposal is right, else {"i": <number>, "v": "change", "t": [...]${s}, "n": "<short reason in English>"} with the complete corrected labels.`;
	}
	if (stage === 'd') {
		return `${head}Check the sense entries of these words. Each word has its labels "t" and one or more sense entries that send one sense of the word into another unit too. Keep a sense entry only when that sense is common for a learner at this level AND a teacher would really teach the word in that unit for that sense. Drop it when the sense is rare, figurative, archaic, belongs to another reading, or already fits "t". ${fmt} The labels follow "=>".\n\n${words.map((w) => `${wordLine(w)} => ${labelText(w.decided)}`).join('\n')}\n\nAnswer with one JSON object per line and nothing else, one line per word: {"i": <number>, "keep": [<sense numbers to keep>], "n": "<short reason in English>"} (an empty list drops them all).`;
	}
	const a = readAnswers(batch.a, ids(), { senses: senseRows(lang) });
	const b = readAnswers(batch.b, ids(), { senses: senseRows(lang) });
	const show = (x) => (x?.ok ? 'agrees with the proposal' : `${labelText(x)}${x?.n ? ` (reason: ${x.n})` : ''}`);
	return `${head}Two teachers reviewed the proposed labels of these words and disagree. As the head of the curriculum, decide each word's labels. ${fmt}\n\n${words.map((w) => `${wordLine(w)}\n   proposal: ${labelText(sug.get(w.i))}\n   teacher A: ${show(a.get(w.i))}\n   teacher B: ${show(b.get(w.i))}`).join('\n')}\n\nAnswer with one JSON object per line and nothing else, one line per word: {"i": <number>, "t": [...]${s}, "n": "<short reason in English>"}.`;
}

/** Which listed word a batch item is: the form (Chinese, one item per form), the form and reading (Japanese), or the
 * ru-words entry (Russian, one item per entry). */
const identity = (lang, w) =>
	lang === 'zh' || lang === 'pt' || lang === 'es' || lang === 'it' || lang === 'fr' || lang === 'ms' ? w.form : lang === 'ru' || lang === 'ko' || lang === 'lt' || lang === 'en' ? w.key : `${w.form}\t${w.reading ?? ''}`;

let idList;
const ids = () => (idList ??= inputs().ids);

function ask(text) {
	return new Promise((ok, fail) => {
		const p = spawn('claude', ['-p', '--effort', 'high', '--tools', '', '--no-session-persistence', '--output-format', 'text'], { stdio: ['pipe', 'pipe', 'pipe'] });
		let out = '';
		let err = '';
		p.stdout.on('data', (d) => (out += d));
		p.stderr.on('data', (d) => (err += d));
		p.on('close', (code) => (code === 0 ? ok(out) : fail(new Error(`claude exited ${code}: ${err.slice(0, 500)}`))));
		p.stdin.end(text);
	});
}

/** The items of a batch this stage still has to answer. */
function pending(lang, stage, batch) {
	const have = new Set((batch[stage] ?? []).map((x) => x.i));
	if (stage === 'suggest' || stage === 'a' || stage === 'b') return batch.items.filter((it) => !have.has(it.i));
	const opt = { senses: senseRows(lang) };
	const sug = readAnswers(batch.suggest, ids(), opt);
	const a = readAnswers(batch.a, ids(), opt);
	const b = readAnswers(batch.b, ids(), opt);
	const c = readAnswers(batch.c ?? [], ids(), opt);
	const decided = (it) => decide(sug.get(it.i), { a: a.get(it.i), b: b.get(it.i), c: stage === 'd' ? c.get(it.i) : undefined });
	if (stage === 'c') return batch.items.filter((it) => !have.has(it.i) && sug.has(it.i) && decided(it).review === 'disputed');
	return batch.items.filter((it) => !have.has(it.i) && sug.has(it.i) && decided(it).s).map((it) => ({ ...it, decided: decided(it) }));
}

/** The words of a batch this stage still has to answer, as the prompt shows them. */
function todoOf(lang, stage, file, byWord) {
	const raw = JSON.parse(readFileSync(file, 'utf8'));
	// a Korean batch holds only the labeller's own answers: the tables give the rest of the suggestion
	const batch = lang === 'ko' ? koSuggest(raw, inputs().koTopicOf) : raw;
	// a word the current list no longer has is left as it is
	const todo = pending(lang, stage, batch).filter((it) => byWord.has(identity(lang, it)));
	return { batch, todo, words: todo.map((it) => ({ ...byWord.get(identity(lang, it)), lang, i: it.i, decided: it.decided })) };
}

/** Writes an agent's answer for the words of `todo` into the batch file; returns how many it answered. */
function mergeAnswer(stage, file, todo, answer) {
	const want = new Set(todo.map((it) => it.i));
	const got = parseJsonLines(answer).filter((x) => want.has(x.i));
	const fresh = JSON.parse(readFileSync(file, 'utf8'));
	if (stage === 'd' && !fresh.reviewers.d) fresh.reviewers.d = fresh.reviewers.c;
	const known = new Set((fresh[stage] ?? []).map((x) => x.i));
	fresh[stage] = [...(fresh[stage] ?? []), ...got.filter((x) => !known.has(x.i) && (known.add(x.i), true))].sort((x, y) => x.i - y.i);
	writeFileSync(file, formatBatch(fresh));
	return got.length;
}

async function runBatch(lang, stage, file, byWord, role) {
	for (let attempt = 0; attempt < 3; attempt++) {
		const { batch, todo, words } = todoOf(lang, stage, file, byWord);
		if (!todo.length) return;
		const got = mergeAnswer(stage, file, todo, await ask(prompt(lang, stage, role, words, batch)));
		console.log(`${lang} ${stage} ${file.split('/').pop()}: ${got}/${todo.length} answered`);
	}
}

/**
 * One pass of a stage run by hand (--answers <dir>): the batch's answer files are read into it in the order they were
 * asked, then the prompt for the words still unanswered is written with the answer file it wants. Returns that prompt
 * ({prompt, answer, words}) or null when the batch is done.
 */
function exchangeBatch(lang, stage, file, byWord, role, dir) {
	const number = JSON.parse(readFileSync(file, 'utf8')).batch;
	const answerDir = join(dir, 'answers', stage);
	const x = exchangeFiles(dir, stage, number, existsSync(answerDir) ? readdirSync(answerDir) : []);
	for (const a of x.answers) {
		const { todo } = todoOf(lang, stage, file, byWord);
		if (!todo.length) break;
		const got = mergeAnswer(stage, file, todo, readFileSync(a, 'utf8'));
		console.log(`${lang} ${stage} ${file.split('/').pop()}: ${got}/${todo.length} answered by ${a.split('/').pop()}`);
	}
	const { batch, todo, words } = todoOf(lang, stage, file, byWord);
	if (!todo.length) return null;
	mkdirSync(dirname(x.prompt), { recursive: true });
	mkdirSync(answerDir, { recursive: true });
	const head = `Answer file: ${x.answer}\nRun the prompt below as it is, with no tools (as \`claude -p --effort high --tools ''\` would), and write the agent's reply unchanged to the answer file.\n----- prompt -----\n`;
	writeFileSync(x.prompt, head + prompt(lang, stage, role, words, batch));
	return { prompt: x.prompt, answer: x.answer, words: todo.length };
}

/** A batch file: the header as JSON, one item or answer per line. */
export function formatBatch(b) {
	const list = (xs) => `[\n${xs.map((x) => '  ' + JSON.stringify(x)).join(',\n')}\n ]`;
	const keys = ['items', 'suggest', 'a', 'b', 'c', 'd', 'round2'].filter((k) => b[k]);
	const head = { ...b };
	for (const k of keys) delete head[k];
	const top = JSON.stringify(head, null, 1).replace(/\n}$/, '');
	return `${top},\n${keys.map((k) => ` "${k}": ${list(b[k])}`).join(',\n')}\n}\n`;
}

async function main() {
	const [cmd, lang, ...rest] = process.argv.slice(2);
	if (!['zh', 'ja', 'ru', 'pt', 'es', 'ms', 'ko', 'lt', 'en', 'it', 'fr'].includes(lang)) throw new Error('usage: topic-agents.mjs plan|run|rekey|prune <zh|ja|ru|pt|es|ms|ko|lt|en|it|fr> ...');
	if (cmd === 'rekey') {
		const o = opts(rest);
		if (!(lang === 'pt' && o.pt) && !(lang === 'es' && o.es) && !(lang === 'it' && o.it) && !(lang === 'fr' && o.fr)) throw new Error('usage: topic-agents.mjs rekey pt --pt <portuguesepacks build> | rekey es --es <spanishpacks build> | rekey it --it <romancepacks build> | rekey fr --fr <romancepacks build>');
		// each form -> the entry its level row resolves to, the row's own key first (as plan keys them); an item whose key
		// the build still has stays (ptRekey)
		const words = lang === 'es' ? esInfo(o) : lang === 'it' ? itInfo(o) : lang === 'fr' ? frInfo(o) : ptInfo(o);
		const info = rowInfo(jsonOf(join(o[lang], `${lang}-levels`, 'levels.json')), words);
		const held = new Set(batchFiles(lang).flatMap((f) => JSON.parse(readFileSync(f, 'utf8')).items.map((it) => it.key)));
		for (const f of batchFiles(lang)) {
			const b = JSON.parse(readFileSync(f, 'utf8'));
			const r = ptRekey(b.items, info, held);
			for (const c of r.changed) console.log(`${f.split('/').pop()}: ${c.form} ${c.from} -> ${c.to}`);
			for (const m of r.missing) console.log(`${f.split('/').pop()}: ${m}: no ${lang}-words entry`);
			if (r.changed.length) writeFileSync(f, formatBatch({ ...b, items: r.items }));
		}
		return;
	}
	if (cmd === 'prune') {
		const o = opts(rest);
		if (!(lang === 'pt' && o.pt && o.cache) && !(lang === 'es' && o.es) && !(lang === 'it' && o.it) && !(lang === 'fr' && o.fr)) throw new Error('usage: topic-agents.mjs prune pt --pt <portuguesepacks build> --cache <dir> | prune es --es <spanishpacks build> | prune it --it <romancepacks build> | prune fr --fr <romancepacks build>');
		const keep = new Set((lang === 'es' ? esTargetList(o) : lang === 'it' ? itTargetList(o) : lang === 'fr' ? frTargetList(o) : await ptTargetList(o)).map((w) => w.form));
		for (const f of batchFiles(lang)) {
			const r = ptPrune(JSON.parse(readFileSync(f, 'utf8')), keep);
			if (!r.dropped.length) continue;
			console.log(`${f.split('/').pop()}: ${r.dropped.length} dropped: ${r.dropped.join(' ')}`);
			writeFileSync(f, formatBatch(r.batch));
		}
		return;
	}
	if (cmd === 'plan') {
		const o = opts(rest);
		const t = await targets(lang, o, cmd);
		const dir = join(root, 'scripts/topics', lang);
		mkdirSync(dir, { recursive: true });
		const reviewers = JSON.parse(readFileSync(join(root, 'scripts/topics/reviewers.json'), 'utf8'))[lang].reviewers;
		const id = (stage) => reviewers.filter((r) => r.stage === stage).map((r) => r.id);
		const [suggest] = id('suggest');
		const [a, b] = id('review');
		const [c] = id('adjudicate');
		// existing batches stay as they are: only words no batch has get new batches, numbered after the last
		const old = batchFiles(lang).map((f) => JSON.parse(readFileSync(f, 'utf8')));
		const have = new Set(old.flatMap((b) => b.items.map((it) => identity(lang, it))));
		const fresh = t.filter((w) => !have.has(identity(lang, w)));
		let i = Math.max(0, ...old.flatMap((b) => b.items.map((it) => it.i)));
		const first = Math.max(0, ...old.map((b) => b.batch));
		for (let n = 0; n * BATCH < fresh.length; n++) {
			const items = fresh.slice(n * BATCH, (n + 1) * BATCH).map((w) => {
				const it = { i: ++i, key: w.key, form: w.form };
				if (w.reading) it.reading = w.reading;
				// Portuguese: run pt reads the words from the batches, so the picture hint is kept with the item
				if (lang === 'pt' && w.picture.length) it.picture = w.picture;
				// Korean: what the tables read (koTopics)
				if (lang === 'ko') Object.assign(it, { pos: w.pos }, w.category ? { category: w.category } : {}, w.topic ? { topic: w.topic } : {});
				return it;
			});
			const number = first + n + 1;
			const file = join(dir, `batch-${String(number).padStart(2, '0')}.json`);
			writeFileSync(file, formatBatch({ language: lang, batch: number, reviewers: { suggest, a, b, c }, items }));
		}
		console.log(`${lang}: ${t.length} words, ${fresh.length} new in ${Math.ceil(fresh.length / BATCH)} new batches`);
		return;
	}
	if (cmd !== 'run') throw new Error(`unknown command ${cmd}`);
	const [stage, ...more] = rest;
	if (!['suggest', 'a', 'b', 'c', 'd'].includes(stage)) throw new Error('stage: suggest, a, b, c or d');
	const o = opts(more);
	const t = await targets(lang, o, cmd);
	const byWord = new Map(t.map((w) => [identity(lang, w), w]));
	const meta = JSON.parse(readFileSync(join(root, 'scripts/topics/reviewers.json'), 'utf8'))[lang].reviewers;
	const files = batchFiles(lang).filter((f) => !o.batches || o.batches.includes(Number(/batch-(\d+)/.exec(f)[1])));
	const roleOf = (f) => {
		const b = JSON.parse(readFileSync(f, 'utf8'));
		return meta.find((r) => r.id === (b.reviewers[stage] ?? b.reviewers.c)).role;
	};
	if (o.answers) {
		const open = [];
		for (const f of files) {
			const p = exchangeBatch(lang, stage, f, byWord, roleOf(f), o.answers);
			if (p) open.push(p);
		}
		const index = join(o.answers, 'prompts', stage, 'INDEX.tsv');
		mkdirSync(dirname(index), { recursive: true });
		writeFileSync(index, ['prompt\tanswer\twords', ...open.map((p) => `${p.prompt}\t${p.answer}\t${p.words}`)].join('\n') + '\n');
		console.log(`${lang} ${stage}: ${open.length} prompts open (${open.reduce((n, p) => n + p.words, 0)} words), listed in ${index}`);
		return;
	}
	let next = 0;
	const worker = async () => {
		while (next < files.length) {
			const f = files[next++];
			try {
				await runBatch(lang, stage, f, byWord, roleOf(f));
			} catch (e) {
				console.error(`${f}: ${e.message}`);
			}
		}
	};
	await Promise.all(Array.from({ length: o.jobs }, worker));
}

main().catch((e) => {
	console.error(e.message);
	process.exit(1);
});
