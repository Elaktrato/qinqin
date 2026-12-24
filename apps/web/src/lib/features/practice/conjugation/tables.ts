// The conjugation drill in a language with conjugation tables (docs/contracts/conjugation/tables.json): German,
// Spanish, Portuguese, Russian and Lithuanian verbs the learner studies, read from their entries' `conjugation` attr
// (lib/entry/inflection.ts). The family is a tense, the forms of a family its persons: an item is verb × tense
// (`<entryId>:<tense>`, as the Japanese `<entryId>:<family>`) and asks one person at a time, the next person with each
// answer of the item. A question gives the verb, the tense and the person's pronoun (tú ___) and takes the form
// typed; it is recognised first and after a wrong answer (which person is this form?), produced otherwise, as in
// Japanese. Typed answers are compared without case, with spaces collapsed, without a final full stop or exclamation
// mark, and without the stress marks of Russian (and ё as е) or the accent marks of Lithuanian; the letters' own marks
// (Spanish and Portuguese accents, ą, ė, ü) count.

import type { EntryBaseRow } from '#lib/api/types.ts';
import { foldedPersonsOf, parseConjugation, pronounsOf, type Person } from '#lib/entry/inflection.ts';
import { hangulJamo } from '#lib/languages/hangul.ts';
import { jamoKeys } from '#lib/languages/hangulInput.ts';
import { wordGrammarOf } from '#lib/entry/wordGrammar.ts';
import { foldYo, stripReading, wordStress } from '#lib/languages/stress.ts';
import type { DrillAnswer } from '#lib/studycore/drills.ts';
import type { DrillItem } from '../types';
import type { Rng, Verdict } from './check';
import { CONJUGATION_DRILL, itemKey, type ConjugationMode } from './items';

/** One verb of a table language with the forms of each tense the drill can ask. */
export interface TableWord {
	id: number;
	/** The dictionary form shown, stressed where the entry gives its stress (говори́ть). */
	written: string;
	/** Its first meaning ('' without one). */
	gloss: string;
	/** The study language's primary subtag (de, es, pt, ru, lt): the question's lang. */
	language: string;
	/**
	 * Family → its slots in order, each with its forms (the first the one shown): a table language's tense → its persons
	 * (Person), Korean's speech level → its tenses or a connecting form's ending (./korean.ts).
	 */
	tenses: Partial<Record<string, { person: string; forms: string[]; wrong?: string[] }[]>>;
	/** Families only ever typed: their slot labels give the form away (Korean's connecting forms name the ending). */
	produceOnly?: readonly string[];
}

export interface TableItemData {
	kind: 'table';
	word: TableWord;
	/** The family (a tense; Korean: a speech level or the connecting forms). */
	tense: string;
	/** The slot asked (a person; Korean: a tense or an ending). */
	person: string;
	mode: ConjugationMode;
}

const primary = (language: string) => language.trim().toLowerCase().split(/[-_]/)[0];

/**
 * foldTyped: what a typed answer and a form of `language` are compared as: NFC, lower case, white space collapsed, no
 * final . or ! (the German imperative's geh!), without the in-word marks the language's profile folds (Russian stress,
 * with ё as е; Lithuanian accents). Spanish and Portuguese accents are spelling and stay.
 */
export function foldTyped(language: string, text: string): string {
	// Korean: Hangul typed as separate letters (ㅁㅓㄱㅇㅓㅇㅛ, ㅇㅗㅏㅇㅛ) compares as the syllables it spells, a compound
	// vowel or final cluster as its two keys; spaces never count.
	if (primary(language) === 'ko') return jamoKeys(hangulJamo(text.normalize('NFC'))).replace(/[\s.!]+/gu, '');
	const stripped = stripReading(language, text.normalize('NFC'));
	return (primary(language) === 'ru' ? foldYo(stripped) : stripped)
		.toLowerCase()
		.replace(/[\u2019\u02bc]/gu, "'")
		.replace(/\s+/gu, ' ')
		.replace(/[\s.!。]+$/u, '')
		.trim();
}

/** checkTableTyped: whether a typed answer is the shown form, another form of the cell, or wrong. */
export function checkTableTyped(language: string, input: string, forms: readonly string[]): Verdict {
	const typed = foldTyped(language, input);
	if (typed === '') return 'wrong';
	const index = forms.findIndex((f) => foldTyped(language, f) === typed);
	return index < 0 ? 'wrong' : index === 0 ? 'canonical' : 'accepted';
}

/** tableWord: a studied entry as a verb of the drill, or null when it is not a verb with a table of the tenses. */
export function tableWord(
	id: number,
	base: EntryBaseRow,
	language: string,
	families: readonly string[],
	gloss: string
): TableWord | null {
	if (base.written.trim() === '') return null;
	const g = wordGrammarOf(base.attrs);
	if (g !== null && g.pos !== null && g.pos !== 'verb') return null;
	const table = parseConjugation(base.attrs.conjugation);
	if (table === null) return null;
	const folded = foldedPersonsOf(language);
	const tenses: TableWord['tenses'] = {};
	for (const { tense, rows } of table.tenses) {
		if (!families.includes(tense)) continue;
		const persons = rows.filter((r) => !folded.includes(r.person) && r.forms.length > 0);
		if (persons.length > 0) tenses[tense] = persons.map((r) => ({ person: r.person, forms: [...r.forms] }));
	}
	if (Object.keys(tenses).length === 0) return null;
	return {
		id,
		written: wordStress(base.written, base.readings) ?? base.written,
		gloss,
		language: primary(language),
		tenses
	};
}

/** The forms of a person of a tense; [] where the word has none. */
export function formsOf(word: TableWord, tense: string, person: string): string[] {
	return word.tenses[tense]?.find((r) => r.person === person)?.forms ?? [];
}

/** The persons whose forms hold `form` (by the typed comparison): the right answers when the form is shown. */
export function personsWith(word: TableWord, tense: string, form: string): string[] {
	const fold = (f: string) => foldTyped(word.language, f);
	const key = fold(form);
	return (word.tenses[tense] ?? []).filter((r) => r.forms.some((f) => fold(f) === key)).map((r) => r.person);
}

/** tableQuestionOf: the person and the direction of the next question of a verb × tense, from the item's answers. */
export function tableQuestionOf(
	word: TableWord,
	tense: string,
	answers: readonly DrillAnswer[]
): { person: string; mode: ConjugationMode } | null {
	const rows = word.tenses[tense] ?? [];
	if (rows.length === 0) return null;
	const key = itemKey(word.id, tense);
	const mine = answers.filter((a) => a.drill === CONJUGATION_DRILL && a.item === key);
	const person = rows[mine.length % rows.length].person;
	const last = mine.at(-1);
	// Recognising needs another person with another form to choose from.
	const canRecognise =
		!(word.produceOnly ?? []).includes(tense) &&
		personsWith(word, tense, formsOf(word, tense, person)[0]).length < rows.length;
	const mode: ConjugationMode = canRecognise && (last === undefined || last.grade === 1) ? 'recognise' : 'produce';
	return { person, mode };
}

/** tableItems: verb × switched-on tense, in the verbs' order, tenses in Settings order. */
export function tableItems(
	entryIds: readonly number[],
	words: ReadonlyMap<number, TableWord>,
	families: readonly string[],
	answers: readonly DrillAnswer[]
): DrillItem<TableItemData>[] {
	const out: DrillItem<TableItemData>[] = [];
	for (const id of entryIds) {
		const word = words.get(id);
		if (word === undefined) continue;
		for (const family of families) {
			const tense = family;
			const q = tableQuestionOf(word, tense, answers);
			if (q === null) continue;
			out.push({ key: itemKey(id, tense), data: { kind: 'table', word, tense, ...q } });
		}
	}
	return out;
}

function shuffled<T>(list: readonly T[], rng: Rng): T[] {
	const out = [...list];
	for (let i = out.length - 1; i > 0; i--) {
		const j = Math.floor(rng() * (i + 1));
		[out[i], out[j]] = [out[j], out[i]];
	}
	return out;
}

/** tableProduceChoices: the shown form of the person asked and of up to three other persons with another form. */
export function tableProduceChoices(word: TableWord, tense: string, person: string, rng: Rng): string[] {
	const right = formsOf(word, tense, person);
	if (right.length === 0) return [];
	const fold = (f: string) => foldTyped(word.language, f);
	const keys = new Set(right.map(fold));
	const rows = word.tenses[tense] ?? [];
	// The other persons' forms, then the learner's mistakes the slot lists (Korean: 덥어요 for 더워요).
	const candidates = [...rows.map((r) => r.forms[0]), ...(rows.find((r) => r.person === person)?.wrong ?? [])];
	const others: string[] = [];
	for (const f of candidates) {
		if (keys.has(fold(f))) continue;
		keys.add(fold(f));
		others.push(f);
	}
	return shuffled([right[0], ...shuffled(others, rng).slice(0, 3)], rng);
}

/**
 * tableRecogniseChoices: the persons to choose from when a form is shown: the person asked and up to three persons
 * whose forms do not hold it, so the asked person is the one right choice; `right` lists every person whose forms
 * hold it (German wir and sie gehen), the person asked first, for the answer's message.
 */
export function tableRecogniseChoices(
	word: TableWord,
	tense: string,
	person: string,
	rng: Rng
): { options: string[]; right: string[] } {
	const shown = formsOf(word, tense, person)[0];
	if (shown === undefined) return { options: [], right: [] };
	// The person asked first: the one right person among the options, the one the question marks as the answer.
	const right = [person, ...personsWith(word, tense, shown).filter((p) => p !== person)];
	const wrong = (word.tenses[tense] ?? []).map((r) => r.person).filter((p) => !right.includes(p));
	return { options: shuffled([person, ...shuffled(wrong, rng).slice(0, 3)], rng), right };
}

/** pronounOf: the pronoun the question puts before the gap (tú, он, aš); the person's id where the language has none. */
export function pronounOf(language: string, person: string): string {
	return pronounsOf(language)[person as Person] ?? person;
}
