#!/usr/bin/env node
// Build and check an exam pack (#659): merge the authored question files under <pack>/authored (one <type>.json
// per question type, each a list of items) with the pack's paper.json into the shipped exam.json, which the server
// imports (internal/exampacks, docs/contracts/exam-packs/README.md).
//
// Usage:
//
//   node scripts/build-exam-pack.mjs [--pack <dir>] [--validate | --check]
//
// --pack is the pack folder (default plugins/data/ja-exam-n1). Without a mode the authored files are checked and
// exam.json is written. --validate checks the authored files only and writes nothing: the command to run after
// every change to authored/. --check also requires exam.json to be up to date (the repository test). Each prints,
// per question type, how many items and questions there are and how many one full exam draws.
//
// The rules (the same as Go's exampacks.CheckItem; docs/contracts/exam-packs/items.json holds cases both run):
// every item's id is <level>-<type>-NNNN, unique; as many different choices as the paper's `choices` (4, or 3;
// sentence-order always 4) and the right one's index; an English explanation; at most one of tests.word {form,
// reading?} and tests.grammar "<pack>:<lesson>" (the lesson must exist in plugins/data/<pack>/lessons.json). Per
// question type, the stem underlines one part (__…__), holds one gap （　）, a pinyin gap （yě）, or four blanks ＿＿＿
// with one ＿★＿ and the parts' order; text items have a passage and their questions, numbered <item id>-1, -2, …;
// text-grammar and cloze texts mark their blanks [1], [2], … in the questions' order; bank items have 3 to 7 options
// and questions answering with a different option each (paragraph-order: one question per option, the places in
// turn, the bank not already in order, stems may be empty); write-character questions have `accept` instead of choices.
// No member may be null. The full rules: docs/contracts/exam-packs/README.md.
import { existsSync, readFileSync, readdirSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

export class PackError extends Error {}

// The question types in exam order: section and shape (internal/exampacks/format.go holds the same list).
export const TYPES = [
	{ id: 'kanji-reading', section: 'vocab', shape: 'underline' },
	{ id: 'orthography', section: 'vocab', shape: 'underline' },
	{ id: 'word-formation', section: 'vocab', shape: 'gap' },
	{ id: 'context', section: 'vocab', shape: 'gap' },
	{ id: 'paraphrase', section: 'vocab', shape: 'underline' },
	{ id: 'usage', section: 'vocab', shape: 'word' },
	{ id: 'grammar-form', section: 'grammar', shape: 'gap' },
	{ id: 'sentence-order', section: 'grammar', shape: 'order' },
	{ id: 'text-grammar', section: 'grammar', shape: 'blanks', minTexts: 1 },
	{ id: 'short-text', section: 'reading', shape: 'text', minTexts: 1 },
	{ id: 'medium-text', section: 'reading', shape: 'text', minTexts: 1 },
	{ id: 'long-text', section: 'reading', shape: 'text', minTexts: 1 },
	{ id: 'compare-texts', section: 'reading', shape: 'text', minTexts: 2 },
	{ id: 'opinion-text', section: 'reading', shape: 'text', minTexts: 1 },
	{ id: 'info-search', section: 'reading', shape: 'text', minTexts: 1 },
	{ id: 'match-reply', section: 'reading', shape: 'bank' },
	{ id: 'word-bank', section: 'reading', shape: 'bank-gap' },
	{ id: 'passage-sentences', section: 'reading', shape: 'bank-blanks', minTexts: 1 },
	{ id: 'cloze', section: 'reading', shape: 'blanks', minTexts: 1 },
	{ id: 'paragraph-order', section: 'reading', shape: 'bank-order' },
	{ id: 'match-texts', section: 'reading', shape: 'bank' },
	{ id: 'write-character', section: 'writing', shape: 'pinyin' },
	// The TOPIK types (reading only; the paper sets their order).
	{ id: 'topic', section: 'reading', shape: 'text', minTexts: 1 },
	{ id: 'blank', section: 'reading', shape: 'gap' },
	{ id: 'similar-meaning', section: 'reading', shape: 'underline' },
	{ id: 'main-idea', section: 'reading', shape: 'text', minTexts: 1 },
	{ id: 'sentence-sequence', section: 'reading', shape: 'text', minTexts: 1 },
	{ id: 'insert-sentence', section: 'reading', shape: 'text', minTexts: 1 },
	{ id: 'headline', section: 'reading', shape: 'text', minTexts: 1 },
	{ id: 'cloze-long', section: 'reading', shape: 'blanks', minTexts: 1 }
];
const isBank = (type) => ['bank', 'bank-gap', 'bank-blanks', 'bank-order'].includes(type.shape);

const LIMITS = {
	stem: 2000,
	choice: 1000,
	explanation: 4000,
	text: 16000,
	label: 200,
	field: 200,
	questions: 10,
	texts: 4,
	bank: [3, 7],
	accept: 4
};
const bytes = (s) => Buffer.byteLength(s, 'utf8');
const isObject = (v) => v !== null && typeof v === 'object' && !Array.isArray(v);
const textLang = /^[a-z]{2,3}(-[A-Za-z0-9]{2,8})?$/;
const grammarRef = /^[a-z0-9][a-z0-9-]{0,63}:[a-z0-9][a-z0-9-]{0,127}$/;
const ITEM_KEYS = [
	'id',
	'section',
	'type',
	'stem',
	'choices',
	'answer',
	'order',
	'accept',
	'explanation',
	'tests',
	'passage',
	'bank',
	'questions'
];
const QUESTION_KEYS = ['id', 'stem', 'choices', 'answer', 'order', 'accept', 'explanation', 'tests'];
const PINYIN_GAP = /（[A-Za-zÜüĀāÁáǍǎÀàĒēÉéĚěÈèĪīÍíǏǐÌìŌōÓóǑǒÒòŪūÚúǓǔÙùǕǖǗǘǙǚǛǜ ]+）/g;

function fail(message) {
	throw new PackError(message);
}

function onlyKeys(obj, keys, where) {
	for (const k of Object.keys(obj)) if (!keys.includes(k)) fail(`${where}: unknown field "${k}"`);
}

function checkTexts(m, max, where) {
	if (!isObject(m)) fail(`${where}: want an object of texts per language, such as {"en": "…"}`);
	for (const [k, v] of Object.entries(m)) {
		if (!textLang.test(k)) fail(`${where}: unknown language "${k}"`);
		if (typeof v !== 'string' || v.trim() === '' || bytes(v) > max)
			fail(`${where}.${k}: empty or longer than ${max} bytes`);
	}
}

const count = (re, s) => (s.match(re) ?? []).length;

function checkOptions(options, what, where) {
	const seen = new Set();
	options.forEach((c, i) => {
		if (typeof c !== 'string' || c.trim() === '' || bytes(c.trim()) > LIMITS.choice)
			fail(`${where}: ${what} ${i + 1} is empty or longer than ${LIMITS.choice} bytes`);
		if (seen.has(c.trim())) fail(`${where}: ${what} "${c}" twice`);
		seen.add(c.trim());
	});
}

/**
 * checkQuestion checks one question (a single item's fields, or one question of a text or bank item) of a question
 * type; bank is the bank item's options, choices how many choices the paper's questions offer.
 */
function checkQuestion(q, type, where, grammarLessons, choices, bank) {
	if (q.stem !== undefined && typeof q.stem !== 'string') fail(`${where}: stem must be text`);
	const stem = (q.stem ?? '').trim();
	if (bytes(q.stem ?? '') > LIMITS.stem) fail(`${where}: stem longer than ${LIMITS.stem} bytes`);
	if (stem === '' && !['blanks', 'bank-blanks', 'bank-order'].includes(type.shape)) fail(`${where}: no stem`);
	if (type.shape === 'underline') {
		const n = count(/__([^_]+?)__/g, stem);
		if (n !== 1) fail(`${where}: the stem underlines ${n} parts with __…__, want 1`);
	}
	if (type.shape === 'gap' || type.shape === 'bank-gap') {
		const n = count(/（[ 　]*）/g, stem);
		if (n !== 1) fail(`${where}: the stem holds ${n} gaps （　）, want 1`);
	}
	if (type.shape === 'order') {
		const blanks = stem.match(/＿＿＿|＿★＿/g) ?? [];
		const stars = blanks.filter((b) => b === '＿★＿').length;
		if (stars > 1) fail(`${where}: two ★ blanks`);
		if (blanks.length !== 4 || stars !== 1)
			fail(`${where}: the stem holds ${blanks.length} blanks ＿＿＿ / ＿★＿, want 4 with one ★`);
		const o = q.order;
		if (
			!Array.isArray(o) ||
			o.length !== 4 ||
			new Set(o).size !== 4 ||
			!o.every((n) => Number.isInteger(n) && n >= 0 && n <= 3)
		)
			fail(`${where}: order ${JSON.stringify(o)} is not the four choice numbers 0–3, each once`);
		const star = blanks.indexOf('＿★＿');
		if (Number.isInteger(q.answer) && q.answer !== o[star])
			fail(`${where}: answer ${q.answer}, but order puts choice ${o[star]} in the ★ blank`);
	} else if (q.order !== undefined) fail(`${where}: order belongs to sentence-order questions only`);
	if (type.shape !== 'pinyin' && q.accept !== undefined)
		fail(`${where}: accept belongs to write-character questions only`);
	if (type.shape === 'pinyin') {
		const n = count(PINYIN_GAP, stem);
		if (n !== 1) fail(`${where}: the stem holds ${n} gaps with pinyin （…）, want 1`);
		if (q.choices !== undefined || q.answer !== undefined)
			fail(`${where}: a write-character question has no choices or answer, but accept`);
		if (!Array.isArray(q.accept) || q.accept.length === 0 || q.accept.length > LIMITS.accept)
			fail(`${where}: ${q.accept?.length ?? 0} accepted answers, want 1 to ${LIMITS.accept}`);
		q.accept.forEach((a, i) => {
			if (typeof a !== 'string' || a === '' || a.trim() !== a || bytes(a) > LIMITS.field)
				fail(
					`${where}: accepted answer ${i + 1} is empty, has spaces around it or is longer than ${LIMITS.field} bytes`
				);
		});
	} else if (isBank(type)) {
		if (q.choices !== undefined) fail(`${where}: a bank question has no choices: it chooses from the bank`);
		if (!Number.isInteger(q.answer) || q.answer < 0 || q.answer >= bank.length)
			fail(`${where}: answer is not a bank option, 0 to ${bank.length - 1}`);
	} else {
		const want = type.shape === 'order' ? 4 : choices;
		if (!Array.isArray(q.choices) || q.choices.length !== want)
			fail(`${where}: ${q.choices?.length ?? 0} choices, want ${want}`);
		checkOptions(q.choices, 'choice', where);
		if (!Number.isInteger(q.answer) || q.answer < 0 || q.answer >= q.choices.length)
			fail(`${where}: answer is not a choice, 0 to ${q.choices.length - 1}`);
	}
	if (!isObject(q.explanation) || typeof q.explanation.en !== 'string' || q.explanation.en === '')
		fail(`${where}: no explanation in en`);
	checkTexts(q.explanation, LIMITS.explanation, `${where}: explanation`);
	if (q.tests !== undefined) {
		const t = q.tests;
		if (!isObject(t)) fail(`${where}: tests must be an object`);
		onlyKeys(t, ['word', 'grammar'], `${where}: tests`);
		if (t.word !== undefined && t.grammar !== undefined)
			fail(`${where}: tests names a word and a grammar lesson: one at most`);
		if (t.word !== undefined) {
			if (!isObject(t.word)) fail(`${where}: tests.word must be {"form", "reading"}`);
			onlyKeys(t.word, ['form', 'reading'], `${where}: tests.word`);
			const { form, reading } = t.word;
			if (typeof form !== 'string' || form.trim() === '' || bytes(form) > LIMITS.field)
				fail(`${where}: tests.word needs a form of at most ${LIMITS.field} bytes`);
			if (reading !== undefined && (typeof reading !== 'string' || bytes(reading) > LIMITS.field))
				fail(`${where}: tests.word.reading must be text of at most ${LIMITS.field} bytes`);
		} else if (t.grammar !== undefined) {
			if (typeof t.grammar !== 'string' || !grammarRef.test(t.grammar))
				fail(`${where}: tests.grammar ${JSON.stringify(t.grammar)} is not <pack>:<lesson>`);
			if (grammarLessons) {
				const [pack, lesson] = t.grammar.split(':');
				const lessons = grammarLessons(pack);
				if (lessons === null)
					fail(`${where}: tests.grammar names the pack ${pack}, which is not in plugins/data`);
				if (!lessons.has(lesson)) fail(`${where}: tests.grammar: ${pack} has no lesson ${lesson}`);
			}
		} else fail(`${where}: tests is empty: leave it out`);
	}
}

/**
 * checkItem checks one item of a pack of the level by the rules of its question type; grammarLessons(pack), when
 * given, returns the lesson ids of a grammar pack (null: no such pack), so tests.grammar is checked against it;
 * choices is how many choices the paper's questions offer (3 or 4).
 */
export function checkItem(item, level, grammarLessons = null, choices = 4) {
	if (!isObject(item)) fail('an item must be an object');
	const where = `item ${item.id ?? '(no id)'}`;
	onlyKeys(item, ITEM_KEYS, where);
	const type = TYPES.find((t) => t.id === item.type);
	if (!type) fail(`${where}: unknown type ${JSON.stringify(item.type)}`);
	if (item.section !== type.section)
		fail(`${where}: section ${JSON.stringify(item.section)}, a ${type.id} item is in ${type.section}`);
	const idRe = new RegExp(`^${level}-${type.id}-[0-9]{4,6}$`);
	if (typeof item.id !== 'string' || !idRe.test(item.id)) fail(`${where}: id, want ${level}-${type.id}-0001 and on`);
	const isText = type.shape === 'blanks' || type.shape === 'text';
	if (!isText && !isBank(type)) {
		if (item.passage !== undefined || item.bank !== undefined || item.questions !== undefined)
			fail(`${where}: a ${type.id} item is one question: no passage, bank or questions`);
		checkQuestion(item, type, where, grammarLessons, choices);
		return;
	}
	for (const k of ['stem', 'choices', 'answer', 'order', 'accept', 'explanation', 'tests'])
		if (item[k] !== undefined)
			fail(`${where}: a ${type.id} item holds questions: its question fields go in questions`);
	if (isBank(type)) {
		checkBankItem(item, type, where, grammarLessons, choices);
		return;
	}
	if (item.bank !== undefined) fail(`${where}: a ${type.id} item has no bank`);
	const texts = checkPassage(item, type, where);
	const qs = item.questions;
	if (!Array.isArray(qs) || qs.length === 0 || qs.length > LIMITS.questions)
		fail(`${where}: ${qs?.length ?? 0} questions, want 1 to ${LIMITS.questions}`);
	if (type.shape === 'blanks') checkBlanks(texts, qs, where);
	qs.forEach((q, i) => {
		if (!isObject(q)) fail(`${where}: question ${i + 1} must be an object`);
		onlyKeys(q, QUESTION_KEYS, `${where}: question ${i + 1}`);
		if (q.id !== `${item.id}-${i + 1}`)
			fail(`${where}: question ${i + 1}: id ${JSON.stringify(q.id)}, want ${item.id}-${i + 1}`);
		checkQuestion(q, type, `question ${q.id}`, grammarLessons, choices);
	});
}

/** checkPassage checks an item's passage (its texts, labelled when there are several) and returns the texts. */
function checkPassage(item, type, where) {
	const p = item.passage;
	if (!isObject(p)) fail(`${where}: no passage`);
	onlyKeys(p, ['texts'], `${where}: passage`);
	const texts = p.texts;
	if (!Array.isArray(texts) || texts.length < type.minTexts || texts.length > LIMITS.texts)
		fail(`${where}: ${texts?.length ?? 0} texts, a ${type.id} passage holds ${type.minTexts} to ${LIMITS.texts}`);
	const labels = new Set();
	texts.forEach((t, i) => {
		if (!isObject(t)) fail(`${where}: text ${i + 1} must be {"label", "text"}`);
		onlyKeys(t, ['label', 'text'], `${where}: text ${i + 1}`);
		if (typeof t.text !== 'string' || t.text.trim() === '' || bytes(t.text) > LIMITS.text)
			fail(`${where}: text ${i + 1} is empty or longer than ${LIMITS.text} bytes`);
		if (t.label !== undefined && (typeof t.label !== 'string' || bytes(t.label) > LIMITS.label))
			fail(`${where}: text ${i + 1}: label must be text of at most ${LIMITS.label} bytes`);
		if (texts.length > 1) {
			if (!t.label || t.label.trim() === '' || labels.has(t.label))
				fail(`${where}: text ${i + 1}: several texts each need their own label`);
			labels.add(t.label);
		}
	});
	return texts;
}

/** checkBlanks: the texts number their blanks [1], [2], … in order, one per question. */
function checkBlanks(texts, qs, where) {
	const nums = texts.flatMap((t) => [...t.text.matchAll(/\[(\d+)\]/g)].map((m) => Number(m[1])));
	if (nums.length !== qs.length)
		fail(`${where}: ${nums.length} blanks [n] in the text, ${qs.length} questions: one question per blank`);
	if (nums.some((n, i) => n !== i + 1))
		fail(`${where}: the blanks are numbered ${JSON.stringify(nums)}, want [1], [2], … in order`);
}

/**
 * checkBankItem checks a bank item: 3 to 7 different options and 1 to 10 questions, each with its own option; a
 * passage-sentences item also has a text whose blanks [1], [2], … the questions fill in order; a paragraph-order
 * item has one question per option, the places in turn, and its bank is not already in the right order.
 */
function checkBankItem(item, type, where, grammarLessons, choices) {
	const texts = type.shape === 'bank-blanks' ? checkPassage(item, type, where) : null;
	if (texts === null && item.passage !== undefined) fail(`${where}: a ${type.id} item has no passage`);
	const bank = item.bank;
	const [min, max] = LIMITS.bank;
	if (!Array.isArray(bank) || bank.length < min || bank.length > max)
		fail(`${where}: ${bank?.length ?? 0} bank options, want ${min} to ${max}`);
	checkOptions(bank, 'bank option', where);
	const qs = item.questions;
	if (!Array.isArray(qs) || qs.length === 0 || qs.length > LIMITS.questions || qs.length > bank.length)
		fail(
			`${where}: ${qs?.length ?? 0} questions, want 1 to ${LIMITS.questions} and no more than the bank's options`
		);
	if (texts !== null) checkBlanks(texts, qs, where);
	if (type.shape === 'bank-order' && qs.length !== bank.length)
		fail(`${where}: ${qs.length} questions for ${bank.length} bank options: one place per option`);
	const used = new Set();
	qs.forEach((q, i) => {
		if (!isObject(q)) fail(`${where}: question ${i + 1} must be an object`);
		onlyKeys(q, QUESTION_KEYS, `${where}: question ${i + 1}`);
		if (q.id !== `${item.id}-${i + 1}`)
			fail(`${where}: question ${i + 1}: id ${JSON.stringify(q.id)}, want ${item.id}-${i + 1}`);
		checkQuestion(q, type, `question ${q.id}`, grammarLessons, choices, bank);
		if (used.has(q.answer)) fail(`question ${q.id}: bank option ${q.answer + 1} is the answer of two questions`);
		used.add(q.answer);
	});
	if (type.shape === 'bank-order' && qs.every((q, i) => q.answer === i))
		fail(`${where}: the bank is already in the right order`);
}

const RUBY = /\{([^{}|]*)\|([^{}|]*)\}/g;
const RUBY_READING = /^[a-zA-ZāáǎàēéěèīíǐìōóǒòūúǔùǖǘǚǜüĀÁǍÀĒÉĚÈĪÍǏÌŌÓǑÒŪÚǓÙǕǗǙǛÜ' ]+$/;
const HAN = /\p{Script=Han}/u;

/**
 * checkPinyin checks an item's words against the paper (README, "Pinyin"): with pinyin, every Han character of a
 * stem, choice, bank option, text or label stands in a {word|reading} group; without, no group at all.
 */
export function checkPinyin(item, pinyin) {
	const strings = [
		item.stem,
		...(item.choices ?? []),
		...(item.bank ?? []),
		...(item.passage?.texts ?? []).flatMap((t) => [t.label, t.text]),
		...(item.questions ?? []).flatMap((q) => [q.stem, ...(q.choices ?? [])])
	].filter((s) => typeof s === 'string');
	for (const s of strings) {
		const where = `item ${item.id}: ${JSON.stringify(s)}`;
		const groups = [...s.matchAll(RUBY)];
		if (!pinyin) {
			if (groups.length > 0) fail(`${where}: a {word|reading} group on a paper without pinyin`);
			continue;
		}
		for (const [g, word, reading] of groups) {
			if (word === '' || [...word].length > 16 || ![...word].every((c) => HAN.test(c)))
				fail(`${where}: group ${g}: the word is 1 to 16 Han characters`);
			if (bytes(reading) > 96 || !RUBY_READING.test(reading))
				fail(`${where}: group ${g}: the reading is pinyin of at most 96 bytes`);
		}
		for (const c of s.replace(RUBY, '')) {
			if (c === '{' || c === '}') fail(`${where}: a brace outside a {word|reading} group`);
			if (HAN.test(c)) fail(`${where}: ${c} has no pinyin: write it inside a {word|reading} group`);
		}
	}
}

/** checkPaper checks paper.json: the level, the minutes and the question types in exam order. */
export function checkPaper(paper, language) {
	if (!isObject(paper)) fail('paper.json: want an object');
	onlyKeys(paper, ['level', 'scoring', 'choices', 'pinyin', 'minutes', 'shortMinutes', 'types'], 'paper.json');
	if (paper.scoring !== undefined && !['jlpt', 'hsk', 'cefr', 'topik'].includes(paper.scoring))
		fail('paper.json: scoring is jlpt, hsk, cefr or topik');
	if (paper.choices !== undefined && paper.choices !== 3 && paper.choices !== 4)
		fail('paper.json: choices is 3 or 4');
	if (paper.pinyin !== undefined && typeof paper.pinyin !== 'boolean') fail('paper.json: pinyin is true or false');
	if (paper.pinyin === true && paper.scoring !== 'hsk') fail('paper.json: pinyin belongs to an hsk paper');
	if (typeof paper.level !== 'string' || !/^[a-z0-9]{1,8}$/.test(paper.level))
		fail('paper.json: level is not 1 to 8 of a-z and 0-9');
	const { minutes, shortMinutes } = paper;
	if (
		!Number.isInteger(minutes) ||
		minutes < 1 ||
		minutes > 300 ||
		!Number.isInteger(shortMinutes) ||
		shortMinutes < 1 ||
		shortMinutes > minutes
	)
		fail('paper.json: minutes 1 to 300, shortMinutes no more');
	if (!Array.isArray(paper.types) || paper.types.length === 0) fail('paper.json: no question types');
	const seen = new Set();
	const order = ['vocab', 'grammar', 'reading', 'writing'];
	const scoring = paper.scoring ?? 'jlpt';
	let last = 0;
	for (const pt of paper.types) {
		onlyKeys(pt, ['type', 'items', 'short', 'instruction'], `paper.json: ${pt.type}`);
		const t = TYPES.find((x) => x.id === pt.type);
		if (t === undefined) fail(`paper.json: unknown question type ${JSON.stringify(pt.type)}`);
		// The HSK scores reading and writing, the JLPT language knowledge and reading, a CEFR paper vocabulary, grammar
		// and reading, the TOPIK practice exam reading only (its writing is free writing): no other section is scored.
		const hskSection = t.section === 'reading' || t.section === 'writing';
		if (
			(scoring === 'hsk' && !hskSection) ||
			(scoring !== 'hsk' && t.section === 'writing') ||
			(scoring === 'topik' && t.section !== 'reading')
		)
			fail(`paper.json: ${pt.type}: a ${scoring} paper has no ${t.section} section`);
		if (order.indexOf(t.section) < last)
			fail(`paper.json: ${pt.type}: the ${t.section} section comes before the ones above it`);
		last = order.indexOf(t.section);
		if (seen.has(pt.type)) fail(`paper.json: ${pt.type}: twice`);
		seen.add(pt.type);
		if (
			!Number.isInteger(pt.items) ||
			pt.items < 1 ||
			pt.items > 100 ||
			!Number.isInteger(pt.short) ||
			pt.short < 0 ||
			pt.short > pt.items
		)
			fail(`paper.json: ${pt.type}: items 1 to 100, short 0 to items`);
		if (!isObject(pt.instruction) || !pt.instruction[language])
			fail(`paper.json: ${pt.type}: no instruction in ${language}`);
		checkTexts(pt.instruction, 1000, `paper.json: ${pt.type}: instruction`);
	}
}

/** grammarIndex returns grammarLessons(pack) over the grammar packs of plugins/data under root. */
export function grammarIndex(root) {
	const cache = new Map();
	return (pack) => {
		if (!cache.has(pack)) {
			const file = join(root, 'plugins/data', pack, 'lessons.json');
			cache.set(
				pack,
				existsSync(file) ? new Set(JSON.parse(readFileSync(file, 'utf8')).lessons.map((l) => l.id)) : null
			);
		}
		return cache.get(pack);
	};
}

/**
 * buildExam reads a pack folder (manifest.json, paper.json, authored/<type>.json) and returns the exam.json text,
 * the per-type report lines and the warnings. Errors are PackError, each naming its file and item.
 */
export function buildExam(dir, grammarLessons = null) {
	const read = (name) => {
		try {
			return JSON.parse(readFileSync(join(dir, name), 'utf8'));
		} catch (e) {
			fail(`${name}: ${e.message}`);
		}
	};
	const manifest = read('manifest.json');
	const paper = read('paper.json');
	checkPaper(paper, manifest.language);
	const authored = join(dir, 'authored');
	const files = existsSync(authored)
		? readdirSync(authored)
				.filter((n) => n.endsWith('.json'))
				.sort()
		: [];
	const byType = new Map(TYPES.map((t) => [t.id, []]));
	const ids = new Set();
	const stems = new Map();
	const warnings = [];
	for (const name of files) {
		const type = name.slice(0, -'.json'.length);
		if (!byType.has(type)) fail(`authored/${name}: not a question type (${TYPES.map((t) => t.id).join(', ')})`);
		const list = read(join('authored', name));
		if (!Array.isArray(list)) fail(`authored/${name}: want a list of items`);
		for (const item of list) {
			try {
				checkItem(item, paper.level, grammarLessons, paper.choices ?? 4);
				checkPinyin(item, paper.pinyin === true);
				if (item.type !== type) fail(`item ${item.id}: a ${item.type} item in ${name}`);
			} catch (e) {
				if (e instanceof PackError) fail(`authored/${name}: ${e.message}`);
				throw e;
			}
			const qs = item.questions ?? [item];
			for (const id of [item.id, ...(item.questions ? qs.map((q) => q.id) : [])]) {
				if (ids.has(id)) fail(`authored/${name}: id ${id} twice`);
				ids.add(id);
			}
			for (const q of qs) {
				const key = `${type}\u0000${(q.stem ?? '').trim()}\u0000${(item.passage?.texts ?? []).map((t) => t.text).join('\u0000')}\u0000${(item.bank ?? []).join('\u0000')}`;
				if (q.stem && stems.has(key)) warnings.push(`${q.id}: the same stem as ${stems.get(key)}`);
				else stems.set(key, q.id);
			}
			byType.get(type).push(item);
		}
	}
	// The paper's types in its order, then any other type with authored items.
	const order = [
		...paper.types.map((pt) => TYPES.find((t) => t.id === pt.type)),
		...TYPES.filter((t) => !paper.types.some((pt) => pt.type === t.id) && byType.get(t.id).length > 0)
	];
	const items = order.flatMap((t) => byType.get(t.id));
	const report = order.map((t) => {
		const list = byType.get(t.id);
		const pt = paper.types.find((p) => p.type === t.id);
		const questions = list.reduce((n, it) => n + (it.questions?.length ?? 1), 0);
		const need = pt ? pt.items : 0;
		return `${t.id.padEnd(15)} ${String(list.length).padStart(5)} items ${String(questions).padStart(5)} questions  (a full exam draws ${need}${list.length < need ? ': too few' : ''})`;
	});
	const exam = {
		version: 1,
		language: manifest.language,
		level: paper.level,
		paper: {
			...(paper.scoring !== undefined ? { scoring: paper.scoring } : {}),
			...(paper.choices !== undefined ? { choices: paper.choices } : {}),
			...(paper.pinyin !== undefined ? { pinyin: paper.pinyin } : {}),
			minutes: paper.minutes,
			shortMinutes: paper.shortMinutes,
			types: paper.types
		},
		items
	};
	return { text: `${JSON.stringify(exam, null, '\t')}\n`, report, warnings };
}

async function main(argv) {
	const root = fileURLToPath(new URL('..', import.meta.url));
	let dir = join(root, 'plugins/data/ja-exam-n1');
	let check = false;
	let validate = false;
	for (let i = 0; i < argv.length; i++) {
		if (argv[i] === '--check') check = true;
		else if (argv[i] === '--validate') validate = true;
		else if (argv[i] === '--pack') dir = resolve(argv[++i]);
		else fail(`unknown argument ${argv[i]}; usage: build-exam-pack.mjs [--pack <dir>] [--validate | --check]`);
	}
	const { text, report, warnings } = buildExam(dir, grammarIndex(root));
	console.log(report.join('\n'));
	for (const w of warnings) console.log(`note: ${w}`);
	const out = join(dir, 'exam.json');
	if (validate) {
		console.log('ok: the authored files pass');
		return;
	}
	if (check) {
		const current = existsSync(out) ? readFileSync(out, 'utf8') : '';
		if (current !== text) fail('exam.json is out of date: run node scripts/build-exam-pack.mjs (without --check)');
		console.log('ok: the authored files pass and exam.json is up to date');
		return;
	}
	writeFileSync(out, text);
	console.log(`wrote ${out}`);
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? '').href) {
	main(process.argv.slice(2)).catch((err) => {
		console.error(err instanceof PackError ? `error: ${err.message}` : err);
		process.exit(1);
	});
}
