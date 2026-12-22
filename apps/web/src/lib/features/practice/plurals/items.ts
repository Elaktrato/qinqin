// The items of the plural drill (drill id `plurals`, #746; docs/contracts/drills/README.md, "Grammar drills"): the
// Portuguese nouns of the learner's studied cards whose plural is not their singular and -s (cão → cães, papel →
// papéis, homem → homens, mulher → mulheres, mês → meses), and every noun in -ão (mão → mãos: the learner has to know
// which of -ões, -ães and -ãos it takes), in the order of their first review. The plural is the first one pt-words'
// `grammar` attr lists. A noun without a plural, a plural-only noun, a compound (a hyphen or a space), a name (a capital
// letter), an entry of Brazil or of another spelling and the words of the skip lists are not asked. The item is the
// noun's entry id.
//
// The choices are the plural and the wrong plurals the rules of the noun's ending give (-ão: -ões, -ães, -ãos; -m: -ns,
// -ms; -l: -is, -s, -es; -r, -z: -es, -s; -s, -x: unchanged, -es), never one with the letters of a listed plural (papeis
// beside papéis: accents are not what the drill asks), at most four, in an order fixed by the item.

import type { EntryBaseRow } from '#lib/api/types.ts';
import { wordGrammarOf } from '#lib/entry/wordGrammar.ts';
import type { DrillItem } from '../types';
import { stableOrder } from '../grammarData/drillData';
import { ptSkipped, taughtEntry, type PtDrillData } from '../grammarData/ptData';

export const PLURALS_DRILL = 'plurals';

/** At most this many choices, and at least two. */
const MAX_CHOICES = 4;
const MIN_CHOICES = 2;

export interface PluralItemData {
	written: string;
	/** Its first meaning, or ''. */
	gloss: string;
	/** The right plural. */
	answer: string;
	/** The plurals to choose from, in the order shown. */
	choices: string[];
}

/** A word's letters without accents, in lower case: two plurals that differ only in accents are one choice. */
const letters = (s: string): string =>
	s
		.normalize('NFD')
		.replace(/\p{Mn}/gu, '')
		.toLowerCase();

const COMPOUND = /[\s-]/u;
const NAME = /^\p{Lu}/u;

/** pluralCandidates: the plurals the rules of a singular's ending give, the likely ones first. */
export function pluralCandidates(s: string): string[] {
	if (s.endsWith('ão')) {
		const stem = s.slice(0, -2);
		return [`${stem}ões`, `${stem}ães`, `${stem}ãos`];
	}
	if (s.endsWith('m')) return [`${s.slice(0, -1)}ns`, `${s}s`];
	if (s.endsWith('il')) return [`${s.slice(0, -1)}s`, `${s.slice(0, -2)}eis`, `${s}s`];
	if (/[aeiouáéíóúâêô]l$/u.test(s)) return [`${s.slice(0, -1)}is`, `${s}s`, `${s}es`];
	if (/[rz]$/u.test(s)) return [`${s}es`, `${s}s`];
	if (/[sx]$/u.test(s)) return [s, `${s}es`];
	return [`${s}s`];
}

/** The item of one noun, or null when it is not asked. */
function nounItem(id: number, base: EntryBaseRow, data: PtDrillData): DrillItem<PluralItemData> | null {
	const g = wordGrammarOf(base.attrs);
	if (g === null || g.pos !== 'noun' || g.number === 'plural-only' || g.plural.length === 0) return null;
	const { written } = base;
	if (COMPOUND.test(written) || NAME.test(written) || !taughtEntry(base.attrs)) return null;
	if (ptSkipped(data, PLURALS_DRILL, written)) return null;
	const answer = g.plural[0];
	if (!written.endsWith('ão') && answer === `${written}s`) return null;
	const seen = new Set(g.plural.map(letters));
	const choices = [answer];
	for (const c of pluralCandidates(written)) {
		if (choices.length >= MAX_CHOICES) break;
		if (seen.has(letters(c))) continue;
		seen.add(letters(c));
		choices.push(c);
	}
	if (choices.length < MIN_CHOICES) return null;
	const key = String(id);
	return { key, data: { written, gloss: base.glosses?.[0] ?? '', answer, choices: stableOrder(choices, key) } };
}

/** pluralItems: the plural items of the nouns of `ids`, in that order. */
export function pluralItems(
	ids: readonly number[],
	bases: ReadonlyMap<number, EntryBaseRow>,
	data: PtDrillData
): DrillItem<PluralItemData>[] {
	const out: DrillItem<PluralItemData>[] = [];
	for (const id of ids) {
		const base = bases.get(id);
		if (base === undefined) continue;
		const item = nounItem(id, base, data);
		if (item !== null) out.push(item);
	}
	return out;
}

/** isRight: the pick is the plural. */
export function isRight(data: PluralItemData, picked: string): boolean {
	return data.answer === picked;
}
