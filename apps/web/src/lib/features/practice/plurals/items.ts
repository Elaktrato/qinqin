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
//
// Spanish (#207, Spanish plan S6) asks the nouns ending in a consonant whose plural changes a letter or an accent:
// -z (luz, luces), an accented last syllable before -n (canción, canciones), an unaccented -n of a word stressed on
// its next-to-last syllable (examen, exámenes) and a written accent kept before the ending (árbol, árboles). The
// wrong choices are the plurals made by adding -es to the word as written and with its accents dropped (luzes;
// canciónes; examenes; arboles); the plain -s form (luzs, cancións, examens, árbols) only when the question would
// otherwise have fewer than three choices (Spanish teachers' round 1). A noun whose plural is one of them anyway
// (ciudad, ciudades; tren, trenes) gives too few choices and is not asked. A feminine noun that takes el (el hambre)
// is not asked.

import type { EntryBaseRow } from '#lib/api/types.ts';
import { wordGrammarOf } from '#lib/entry/wordGrammar.ts';
import { stableOrder } from '../grammarData/drillData';
import {
	drillGloss,
	romanceKey,
	romanceSkipped,
	takesMasculineArticle,
	type RomanceDrillData,
	type RomanceGender
} from '../grammarData/romance';
import type { GermanGender } from '../grammarData/german';
import type { DrillItem } from '../types';

export const PLURALS_DRILL = 'plurals';

/** A question needs at least this many different forms, and shows at most this many. */
const MIN_CHOICES = 3;
const MAX_CHOICES = 4;

export interface PluralItemData {
	written: string;
	/** The noun's gender (German has a neuter too). */
	gender: RomanceGender | GermanGender;
	/** The study language's primary subtag (pt, es, de): the question's lang. */
	language: string;
	gloss: string;
	/** The singular and plural article of the noun's gender (o, os; el, los; der, die). */
	article: string;
	pluralArticle: string;
	/** The right plural. */
	answer: string;
	/** The plurals to choose from, in the order shown. */
	choices: string[];
}

/**
 * pluralCandidates: the plurals a learner may make of a Portuguese word with one of the asked endings, the right one
 * among them; null: another ending.
 */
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

/** The acute accents of Spanish vowels, and the vowel without. */
const UNACCENTED: Readonly<Record<string, string>> = { á: 'a', é: 'e', í: 'i', ó: 'o', ú: 'u' };
const dropAccents = (w: string): string => w.replace(/[áéíóú]/gu, (c) => UNACCENTED[c] ?? c);

/** A language's plural candidates: the likely errors, and the forms offered only to make up the fewest choices. */
interface Candidates {
	errors: string[];
	fillers: string[];
}

/**
 * esPluralCandidates: the plurals a learner may make of a Spanish word that ends in a consonant (by adding -es, with
 * and without its accents; -z as -ces too), and its plain -s plural (luzs, cancións), offered only when fewer than
 * three choices are left without it (Spanish teachers' round 1: at most one such form); null for a word ending in a
 * vowel, -s or -x (a vowel's plural is just -s; lunes, tórax do not change). The right plural need not be among them:
 * the drill takes it from the dictionary.
 */
export function esPluralCandidates(word: string): Candidates | null {
	const w = word.normalize('NFC');
	const lower = w.toLowerCase();
	if (!/[bcdfghjklmnñpqrtvwyz]$/u.test(lower)) return null;
	const plain = dropAccents(w);
	if (lower.endsWith('z')) {
		const stem = w.slice(0, -1);
		return { errors: [`${stem}ces`, `${dropAccents(stem)}ces`, `${w}es`], fillers: [`${w}s`] };
	}
	return { errors: [`${w}es`, `${plain}es`], fillers: [`${w}s`] };
}

/** candidatesOf: the plural candidates of a word in a drill language. */
function candidatesOf(language: string, word: string): Candidates | null {
	if (language === 'es') return esPluralCandidates(word);
	const errors = pluralCandidates(word);
	return errors === null ? null : { errors, fillers: [] };
}

/** pluralItems: the nouns of `ids` (in that order) with one asked ending and one plural. */
export function pluralItems(
	ids: readonly number[],
	bases: ReadonlyMap<number, EntryBaseRow>,
	data: Pick<RomanceDrillData, 'language' | 'skip' | 'articles' | 'stressedAArticle'>
): DrillItem<PluralItemData>[] {
	const out: DrillItem<PluralItemData>[] = [];
	for (const id of ids) {
		const base = bases.get(id);
		if (base === undefined || /[\s-]/u.test(base.written)) continue;
		const g = wordGrammarOf(base.attrs);
		if (g === null || g.pos !== 'noun' || g.plural.length !== 1) continue;
		const gender = g.gender;
		if (gender !== 'm' && gender !== 'f') continue;
		if (romanceSkipped(data, PLURALS_DRILL, base.written, g.plural[0])) continue;
		if (takesMasculineArticle(data, gender, base)) continue;
		const candidates = candidatesOf(data.language, base.written);
		if (candidates === null) continue;
		const answer = g.plural[0].normalize('NFC');
		const own = new Set([base.written, ...g.plural, ...g.feminine, ...g.femininePlural].map(romanceKey));
		const choices = [answer];
		const seen = new Set([romanceKey(answer)]);
		const offer = (list: readonly string[], upTo: number) => {
			for (const c of list) {
				if (choices.length >= upTo) break;
				if (seen.has(romanceKey(c)) || own.has(romanceKey(c))) continue;
				seen.add(romanceKey(c));
				choices.push(c);
			}
		};
		offer(candidates.errors, MAX_CHOICES);
		offer(candidates.fillers, MIN_CHOICES);
		if (choices.length < MIN_CHOICES) continue;
		const key = String(id);
		const articles = data.articles[gender];
		out.push({
			key,
			data: {
				written: base.written,
				gender,
				language: data.language,
				gloss: drillGloss(data.language, base.glosses),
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
	return romanceKey(data.answer) === romanceKey(picked);
}
