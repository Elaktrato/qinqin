// The items of the plural drill (drill id `plurals`, #746; docs/contracts/drills/README.md, "Grammar drills"): the
// European Portuguese nouns of the learner's studied cards whose plural is not just an -s, the endings the plan names:
// -ão (cães, mãos, lições), -l (animais, papéis, fáceis, barris) and -m (homens, jardins). A noun needs one gender,
// masculine or feminine (the frame's article), exactly one plural in pt-words' `grammar` attr (vulcão's two plurals
// would make a wrong button right) and no space or hyphen; the drill data's skip lists leave words out. The item is the
// noun's entry id.
//
// The choices are the right plural and the plurals a learner makes up by the other rules of its ending (cão: cões,
// cãos; papel: papeis, papeles, papels; homem: homems, homemes), never one of its own listed forms, in an order fixed
// by the item.

import type { EntryBaseRow } from '#lib/api/types.ts';
import { wordGrammarOf } from '#lib/entry/wordGrammar.ts';
import { stableOrder } from '../grammarData/drillData';
import { ptKey, ptSkipped, type PtDrillData, type PtGender } from '../grammarData/portuguese';
import type { DrillItem } from '../types';

export const PLURALS_DRILL = 'plurals';

/** A question needs at least this many different forms, and shows at most this many. */
const MIN_CHOICES = 3;
const MAX_CHOICES = 4;

export interface PluralItemData {
	written: string;
	gender: PtGender;
	gloss: string;
	/** The singular and plural article of the noun's gender (o, os). */
	article: string;
	pluralArticle: string;
	/** The right plural. */
	answer: string;
	/** The plurals to choose from, in the order shown. */
	choices: string[];
}

/** The plurals a learner may make of a word with one of the asked endings, the right one among them; null: another ending. */
export function pluralCandidates(word: string): string[] | null {
	const w = word.normalize('NFC');
	const lower = w.toLowerCase();
	if (lower.endsWith('ão')) {
		const stem = w.slice(0, -2);
		return [`${stem}ões`, `${stem}ães`, `${stem}ãos`];
	}
	if (lower.endsWith('m')) {
		const stem = w.slice(0, -1);
		return [`${stem}ns`, `${w}s`, `${w}es`];
	}
	const l = /([aeiouáéíóú])l$/u.exec(lower);
	if (l === null) return null;
	const stem = w.slice(0, -2);
	const naive = [`${w}es`, `${w}s`];
	// A word with a written accent before the ending (nível, álcool) is stressed there: no second accent (nívéis).
	const accented = /[áéíóúâêôãõ]/u.test(stem);
	switch (l[1]) {
		case 'a':
			return [`${stem}ais`, ...naive];
		case 'e':
			return accented ? [`${stem}eis`, ...naive] : [`${stem}éis`, `${stem}eis`, ...naive];
		case 'o':
			return accented ? [`${stem}ois`, ...naive] : [`${stem}óis`, `${stem}ois`, ...naive];
		case 'u':
			return [`${stem}uis`, ...naive];
		case 'i':
			return [`${stem}is`, `${stem}eis`, ...naive];
		default:
			// An accented vowel before the l (fácil's í is unstressed; a stressed one is written: réptil): -eis and -is.
			return [`${stem}${l[1]}is`, `${stem}eis`, `${stem}is`, ...naive];
	}
}

/** pluralItems: the nouns of `ids` (in that order) with one asked ending and one plural. */
export function pluralItems(
	ids: readonly number[],
	bases: ReadonlyMap<number, EntryBaseRow>,
	data: Pick<PtDrillData, 'skip' | 'articles'>
): DrillItem<PluralItemData>[] {
	const out: DrillItem<PluralItemData>[] = [];
	for (const id of ids) {
		const base = bases.get(id);
		if (base === undefined || /[\s-]/u.test(base.written)) continue;
		const g = wordGrammarOf(base.attrs);
		if (g === null || g.pos !== 'noun' || g.plural.length !== 1) continue;
		const gender = g.gender;
		if (gender !== 'm' && gender !== 'f') continue;
		if (ptSkipped(data, PLURALS_DRILL, base.written, g.plural[0])) continue;
		const candidates = pluralCandidates(base.written);
		if (candidates === null) continue;
		const answer = g.plural[0].normalize('NFC');
		const own = new Set([base.written, ...g.plural, ...g.feminine, ...g.femininePlural].map(ptKey));
		const choices = [answer];
		const seen = new Set([ptKey(answer)]);
		for (const c of candidates) {
			if (choices.length >= MAX_CHOICES) break;
			if (seen.has(ptKey(c)) || own.has(ptKey(c))) continue;
			seen.add(ptKey(c));
			choices.push(c);
		}
		if (choices.length < MIN_CHOICES) continue;
		const key = String(id);
		const articles = data.articles[gender];
		out.push({
			key,
			data: {
				written: base.written,
				gender,
				gloss: base.glosses?.[0] ?? '',
				article: articles.singular,
				pluralArticle: articles.plural,
				answer,
				choices: stableOrder(choices, key)
			}
		});
	}
	return out;
}

/** isRight: the pick is the plural (by its letters and accents). */
export function isRight(data: PluralItemData, picked: string): boolean {
	return ptKey(data.answer) === ptKey(picked);
}
