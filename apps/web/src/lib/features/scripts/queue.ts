// What to ask next and how to ask it: pure, with the random source passed in (tests pass a seeded one).

import { composeSyllable, FINALS, INITIALS, MEDIALS, romanSyllable } from './hangul';
import { clusterKeys } from '#lib/languages/hangulInput.ts';
import { stripStress } from '#lib/languages/stress.ts';
import { isDue, type ItemState } from './progress';
import {
	canForms,
	canWrite,
	type Mode,
	type Question,
	type ScriptItem,
	type ScriptRule,
	type ScriptSyllable,
	type ScriptSystem,
	type ScriptWord
} from './types';

export type Rng = () => number;

export const ROUND_SIZE = 10;
/** At most this many items never seen before in one round. */
export const NEW_PER_ROUND = 5;
const OPTIONS = 4;

/** mulberry32: a small seeded random source for tests. */
export function seeded(seed: number): Rng {
	let a = seed >>> 0;
	return () => {
		a = (a + 0x6d2b79f5) >>> 0;
		let t = a;
		t = Math.imul(t ^ (t >>> 15), t | 1);
		t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
		return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
	};
}

/** shuffle returns a shuffled copy (Fisher–Yates). */
export function shuffle<T>(list: readonly T[], rng: Rng): T[] {
	const out = [...list];
	for (let i = out.length - 1; i > 0; i--) {
		const j = Math.floor(rng() * (i + 1));
		[out[i], out[j]] = [out[j], out[i]];
	}
	return out;
}

/**
 * pickIds chooses what a round asks, from ids in their learning order: the due ones first (the longest
 * overdue first), then new ones (at most `newLimit`, in order), then the weakest of the rest. The result is
 * shuffled so new items are not always last.
 */
export function pickIds(
	ids: readonly string[],
	map: ReadonlyMap<string, ItemState>,
	now: number,
	count: number,
	newLimit: number,
	rng: Rng
): string[] {
	const due = ids.filter((id) => isDue(map.get(id), now)).sort((a, b) => map.get(a)!.dueAt - map.get(b)!.dueAt);
	const unseen = ids.filter((id) => !map.has(id));
	const newN = Math.min(newLimit, unseen.length, count);
	const chosen = [...due.slice(0, count - newN), ...unseen.slice(0, newN)];
	if (chosen.length < count) {
		const taken = new Set(chosen);
		const rest = ids
			.filter((id) => map.has(id) && !taken.has(id))
			.sort((a, b) => map.get(a)!.box - map.get(b)!.box || map.get(a)!.lastAt - map.get(b)!.lastAt);
		for (const id of rest) if (chosen.length < count) chosen.push(id);
	}
	if (chosen.length < count) {
		const taken = new Set(chosen);
		for (const id of unseen) if (chosen.length < count && !taken.has(id)) chosen.push(id);
	}
	return shuffle(chosen, rng);
}

/** shows is the text a chart cell and a prompt show for an item: upper and lower case together for a cased letter. */
export function shows(item: ScriptItem): string {
	return item.lower === undefined ? item.glyph : `${item.glyph} ${item.lower}`;
}

function confusable(a: ScriptItem, b: ScriptItem): boolean {
	return a.id === b.id || a.roman === b.roman || a.sounds.some((s) => b.sounds.includes(s));
}

/** Chart groups that are not letters (bopomofo's tone marks, #569): asked only among themselves. */
const MARK_GROUPS: readonly string[] = ['tone'];

/**
 * distractors: items that cannot be mistaken for the answer by their sound, preferring the same chart group
 * (the ones a learner mixes up). No two share a sound with each other either. A mark (a tone) is never a distractor
 * for a letter, nor a letter for a mark.
 */
export function distractors(answer: ScriptItem, pool: readonly ScriptItem[], n: number, rng: Rng): ScriptItem[] {
	const mark = MARK_GROUPS.includes(answer.group);
	const ok = pool.filter((p) => !confusable(answer, p) && MARK_GROUPS.includes(p.group) === mark);
	const same = shuffle(
		ok.filter((p) => p.group === answer.group),
		rng
	);
	const other = shuffle(
		ok.filter((p) => p.group !== answer.group),
		rng
	);
	const out: ScriptItem[] = [];
	for (const p of [...same, ...other]) {
		if (out.length >= n) break;
		if (!out.some((q) => confusable(p, q))) out.push(p);
	}
	return out;
}

/** itemQuestion asks about one chart item in a recognise, recall or type round. */
export function itemQuestion(
	system: ScriptSystem,
	mode: Exclude<Mode, 'read' | 'forms'>,
	item: ScriptItem,
	rng: Rng
): Question {
	const base = { mode, system: system.id, itemId: item.id };
	if (mode === 'recognise') {
		const options = shuffle([item, ...distractors(item, system.items, OPTIONS - 1, rng)], rng).map((i) => i.roman);
		return { ...base, prompt: shows(item), speak: item.sound, options, answer: item.roman, accepts: [item.roman] };
	}
	if (mode === 'recall') {
		const options = shuffle([item, ...distractors(item, system.items, OPTIONS - 1, rng)], rng).map(shows);
		return { ...base, prompt: item.roman, speak: item.sound, options, answer: shows(item), accepts: [shows(item)] };
	}
	if (mode === 'write') {
		// Drawn, so one glyph: the sound is the prompt, the glyph the only answer (じ and ぢ are told apart by their strokes).
		return {
			...base,
			prompt: item.roman,
			speak: item.sound,
			options: [],
			answer: item.glyph,
			accepts: [item.glyph]
		};
	}
	// Every glyph of the system that reads the same (じ and ぢ are both "ji") is a right answer to the prompt.
	const twins = system.items.filter((i) => i.id !== item.id && i.roman === item.roman);
	const accepts = [item, ...twins].flatMap((i) => (i.lower === undefined ? [i.glyph] : [i.glyph, i.lower]));
	// An input method may not write a tone mark without a syllable before it: its key counts too (#569).
	if (MARK_GROUPS.includes(item.group) && item.key !== undefined) accepts.push(item.key);
	// A final cluster on its own: the on-screen 2-set keys leave its two consonants apart (ㄱ ㅅ for ㄳ), so they count.
	const keys = item.group === 'cluster' ? clusterKeys(item.glyph) : null;
	if (keys !== null) accepts.push(keys);
	return {
		...base,
		prompt: item.roman,
		speak: item.sound,
		options: [],
		answer: item.lower ?? item.glyph,
		accepts,
		...(item.key === undefined ? {} : { key: item.key }),
		// A system with a phonetic layout (Cyrillic) names that key too, or null where phonetic layouts disagree.
		...(system.items.some((i) => i.phonetic !== undefined) ? { phonetic: item.phonetic ?? null } : {})
	};
}

/** formId: the progress key of a letter's italic form (`cyrillic:italic:т`), apart from the letter's own. */
export function formId(system: ScriptSystem, item: ScriptItem): string {
	return `${system.id}:italic:${item.lower ?? item.glyph}`;
}

/**
 * formQuestion (#711): a letter's italic or handwritten form, lower case, to its upright letter among four. The
 * letters that form is mistaken for (italic т for м) come first among the wrong ones, then letters of the same group.
 * Half the questions draw it in the handwriting face (#713), which has no stress mark: its text never carries one.
 */
export function formQuestion(system: ScriptSystem, item: ScriptItem, rng: Rng): Question {
	const upright = (i: ScriptItem) => i.lower ?? i.glyph;
	const answer = upright(item);
	const face = rng() < 0.5 ? 'hand' : 'italic';
	const like = (item.italicLike ?? []).filter((l) => l !== answer);
	const options: string[] = [];
	for (const l of like) if (options.length < OPTIONS - 1 && !options.includes(l)) options.push(l);
	for (const d of distractors(item, system.items, OPTIONS - 1, rng)) {
		if (options.length >= OPTIONS - 1) break;
		if (!options.includes(upright(d))) options.push(upright(d));
	}
	return {
		mode: 'forms',
		system: system.id,
		itemId: formId(system, item),
		prompt: stripStress(answer),
		speak: item.sound,
		options: shuffle([answer, ...options], rng),
		answer,
		accepts: [answer],
		...(item.italic === undefined ? {} : { note: item.italic }),
		face
	};
}

/** The progress id of a practice word: `<system>:word:<text>`. */
export function wordId(system: ScriptSystem, word: ScriptWord): string {
	return `${system.id}:word:${word.text}`;
}

/** The pronunciation of a word as the trainer shows it: in brackets, in the script (`[으막]`). */
export const bracketed = (pron: string): string => `[${pron}]`;

/**
 * pronQuestion (Korean plan K10): read a word whose sound differs from its spelling (음악), choose how it is said among
 * its pronunciation and the data's misreadings (the spelling read letter by letter, a near miss), all in brackets.
 * `rule` is the rule's text to show once, the first time a word of that rule comes up.
 */
export function pronQuestion(system: ScriptSystem, word: ScriptWord, rng: Rng, rule?: ScriptRule): Question {
	const answer = bracketed(word.pron ?? word.text);
	const options = [...new Set([answer, ...(word.misread ?? []).map(bracketed)])].slice(0, OPTIONS);
	return {
		mode: 'read',
		system: system.id,
		itemId: wordId(system, word),
		prompt: word.shown,
		speak: word.sound,
		options: shuffle(options, rng),
		answer,
		accepts: [answer],
		gloss: word.gloss,
		scriptChoices: true,
		...(rule !== undefined ? { note: rule.text } : word.note === undefined ? {} : { note: word.note })
	};
}

/** wordQuestion: read a short word, choose its sound among other words' sounds. */
export function wordQuestion(system: ScriptSystem, word: ScriptWord, rng: Rng): Question {
	const others = shuffle(
		system.words.filter((w) => w.roman !== word.roman && w.rule === undefined),
		rng
	);
	// Prefer the same length (the same number of letters in the reading), so the options look alike.
	const near = others.filter((w) => w.roman.length === word.roman.length);
	const options: string[] = [];
	for (const w of [...near, ...others]) {
		if (options.length >= OPTIONS - 1) break;
		if (!options.includes(w.roman)) options.push(w.roman);
	}
	return {
		mode: 'read',
		system: system.id,
		itemId: wordId(system, word),
		prompt: word.shown,
		speak: word.sound,
		options: shuffle([word.roman, ...options], rng),
		answer: word.roman,
		accepts: [word.roman],
		gloss: word.gloss,
		...(word.note === undefined ? {} : { note: word.note })
	};
}

/**
 * pairQuestion (#711): read a syllable of the data's list (Cyrillic ма, мя). Its partner of the other kind (мя for
 * ма) is always among the options, so the learner tells hard from soft; the rest share its consonant where they can.
 */
export function pairQuestion(system: ScriptSystem, syllable: ScriptSyllable, rng: Rng): Question {
	const partner = system.syllables.find((y) => y.text === syllable.pair);
	const others = shuffle(
		system.syllables.filter((y) => y.text !== syllable.text && y.text !== syllable.pair),
		rng
	);
	const consonant = [...syllable.text][0];
	const options: string[] = partner === undefined ? [] : [partner.roman];
	for (const y of [...others.filter((o) => [...o.text][0] === consonant), ...others]) {
		if (options.length >= OPTIONS - 1) break;
		if (y.roman !== syllable.roman && !options.includes(y.roman)) options.push(y.roman);
	}
	return {
		mode: 'read',
		system: system.id,
		itemId: `${system.id}:syllable:${syllable.text}`,
		prompt: syllable.text,
		speak: syllable.text,
		options: shuffle([syllable.roman, ...options], rng),
		answer: syllable.roman,
		accepts: [syllable.roman]
	};
}

const COMMON_FINALS = [...'ㄱㄴㄹㅁㅂㅇ'];
const FIRST_INITIALS = [...'ㄱㄴㅁㅇ'];
const FIRST_MEDIALS = [...'ㅏㅣㅗㅜ'];

/** A random syllable block from the jamo the learner has seen (the first four of each kind when too few). */
function randomSyllable(seen: ReadonlySet<string>, rng: Rng): string {
	const pick = <T>(list: readonly T[]): T => list[Math.floor(rng() * list.length)];
	const known = (list: readonly string[], first: readonly string[]) => {
		const k = list.filter((j) => seen.has(`hangul:${j}`));
		return k.length >= 3 ? k : first;
	};
	const initial = pick(known(INITIALS, FIRST_INITIALS));
	const medial = pick(known(MEDIALS, FIRST_MEDIALS));
	const finals = known(FINALS, COMMON_FINALS).filter((f) => COMMON_FINALS.includes(f));
	const final = rng() < 0.5 || finals.length === 0 ? null : pick(finals);
	return composeSyllable(initial, medial, final);
}

/** syllableQuestion: read one Hangul block built from jamo the learner knows. */
export function syllableQuestion(system: ScriptSystem, seen: ReadonlySet<string>, rng: Rng): Question {
	const text = randomSyllable(seen, rng);
	const answer = romanSyllable(text)!;
	const options = new Set<string>([answer]);
	for (let guard = 0; options.size < OPTIONS && guard < 50; guard++) {
		const r = romanSyllable(randomSyllable(seen, rng));
		if (r !== null) options.add(r);
	}
	return {
		mode: 'read',
		system: system.id,
		itemId: `${system.id}:syllable:${text}`,
		prompt: text,
		speak: text,
		options: shuffle([...options], rng),
		answer,
		accepts: [answer]
	};
}

/** The question ids a read round may count for the word list: the words in the chart's order. */
export function readIds(system: ScriptSystem): string[] {
	return system.words.map((w) => wordId(system, w));
}

/**
 * buildRound: the questions of one round. Recognise, recall, type and write ask chart items; forms asks the italic
 * forms of the letters whose italic differs; read asks example words (and, for Hangul, half of it blocks built from
 * the learner's jamo; for Cyrillic, four of ten hard and soft syllables).
 */
export function buildRound(
	system: ScriptSystem,
	mode: Mode,
	map: ReadonlyMap<string, ItemState>,
	now: number,
	rng: Rng,
	size = ROUND_SIZE
): Question[] {
	if (mode === 'write') {
		// Only a system with stroke data, and only single glyphs (a digraph such as きゃ is two pads; it is practised in the other modes).
		if (!canWrite(system.id)) return [];
		const writable = system.items.filter((i) => [...i.glyph].length === 1);
		const ids = pickIds(
			writable.map((i) => i.id),
			map,
			now,
			size,
			NEW_PER_ROUND,
			rng
		);
		return ids.map((id) =>
			itemQuestion(
				system,
				mode,
				writable.find((i) => i.id === id)!,
				rng
			)
		);
	}
	if (mode === 'forms') {
		// Only the letters whose italic form differs from the upright one.
		if (!canForms(system)) return [];
		const letters = system.items.filter((i) => i.italic !== undefined);
		const ids = pickIds(
			letters.map((i) => formId(system, i)),
			map,
			now,
			size,
			NEW_PER_ROUND,
			rng
		);
		return ids.map((id) =>
			formQuestion(
				system,
				letters.find((i) => formId(system, i) === id)!,
				rng
			)
		);
	}
	if (mode !== 'read') {
		const ids = pickIds(
			system.items.map((i) => i.id),
			map,
			now,
			size,
			NEW_PER_ROUND,
			rng
		);
		return ids.map((id) =>
			itemQuestion(
				system,
				mode,
				system.items.find((i) => i.id === id)!,
				rng
			)
		);
	}
	const blocks = system.id === 'hangul' ? Math.floor(size / 2) : 0;
	// A system with a syllable list (Cyrillic hard and soft pairs) asks four of them among the words.
	const pairs = system.syllables.length > 0 ? Math.floor((size * 2) / 5) : 0;
	const pairIds = pickIds(
		system.syllables.map((y) => `${system.id}:syllable:${y.text}`),
		map,
		now,
		pairs,
		NEW_PER_ROUND,
		rng
	);
	const pairQuestions = pairIds.map((id) =>
		pairQuestion(
			system,
			system.syllables.find((y) => `${system.id}:syllable:${y.text}` === id)!,
			rng
		)
	);
	const wordIds = pickIds(readIds(system), map, now, size - blocks - pairQuestions.length, NEW_PER_ROUND, rng);
	// A word of a reading rule (a sound change) asks how it is said; the rule's text comes with the first word of it.
	const met = new Set(
		system.words.filter((w) => w.rule !== undefined && map.has(wordId(system, w))).map((w) => w.rule)
	);
	const words = wordIds.map((id) => {
		const word = system.words.find((w) => wordId(system, w) === id)!;
		if (word.rule === undefined || word.pron === undefined) return wordQuestion(system, word, rng);
		const first = !met.has(word.rule);
		met.add(word.rule);
		return pronQuestion(system, word, rng, first ? system.rules.find((r) => r.id === word.rule) : undefined);
	});
	const seen = new Set([...map.keys()].filter((k) => !k.includes(':word:') && !k.includes(':syllable:')));
	const syllables = Array.from({ length: blocks }, () => syllableQuestion(system, seen, rng));
	return shuffle([...words, ...syllables, ...pairQuestions], rng);
}
