// The items of the adjective-ending drill (drill id `adjective-endings`; docs/contracts/drills/README.md, "Grammar
// drills"): one item per ending slot, `<determiner>:<case>:<gender>`, for the determiners `definite` (der, die, das),
// `indefinite` (ein, eine; meine in the plural, which ends like kein-) and `none`, the cases nominative, accusative and
// dative, and the genders m, f, n and pl (the plural). Every slot is a candidate from the start: the words are the
// German drill data's phrases (grammarData/de.json), not the learner's cards. A slot without a determiner in the
// singular takes a mass noun (starker Kaffee), every other slot a count noun, and the plural after meine only a phrase
// the data does not mark `possessive: false` (meine guten Freunde, not
// meine großen Städte). The phrase is the slot's next one at its
// answers so far, in an order fixed by the slot. The choices are the adjective's stem with -e, -en, -er, -es and -em.

import type { DrillAnswer } from '#lib/studycore/drills.ts';
import type { DrillItem } from '../types';
import { stableOrder } from '../grammarData/drillData';
import {
	GAP,
	type AdjectiveCase,
	type AdjectivePhrase,
	type GermanDrillData,
	type GermanGender
} from '../grammarData/german';
import { dativePlural } from '../grammarData/germanNouns';

export const ADJECTIVE_ENDINGS_DRILL = 'adjective-endings';

export const DETERMINERS = ['definite', 'indefinite', 'none'] as const;
export type Determiner = (typeof DETERMINERS)[number];
export type SlotGender = GermanGender | 'pl';
const SLOT_GENDERS: readonly SlotGender[] = ['m', 'f', 'n', 'pl'];

/** The endings offered, in the order shown. */
export const ENDINGS = ['e', 'en', 'er', 'es', 'em'] as const;

type Table = Readonly<Record<AdjectiveCase, Readonly<Record<SlotGender, string>>>>;

/** The adjective's ending after each determiner (weak after der, mixed after ein, strong with none). */
export const ENDING: Readonly<Record<Determiner, Table>> = {
	definite: {
		nominative: { m: 'e', f: 'e', n: 'e', pl: 'en' },
		accusative: { m: 'en', f: 'e', n: 'e', pl: 'en' },
		dative: { m: 'en', f: 'en', n: 'en', pl: 'en' }
	},
	indefinite: {
		nominative: { m: 'er', f: 'e', n: 'es', pl: 'en' },
		accusative: { m: 'en', f: 'e', n: 'es', pl: 'en' },
		dative: { m: 'en', f: 'en', n: 'en', pl: 'en' }
	},
	none: {
		nominative: { m: 'er', f: 'e', n: 'es', pl: 'e' },
		accusative: { m: 'en', f: 'e', n: 'es', pl: 'e' },
		dative: { m: 'em', f: 'er', n: 'em', pl: 'en' }
	}
};

/** The determiner's form ('' for none); the indefinite plural is meine (ein has no plural). */
export const DETERMINER: Readonly<Record<Determiner, Table>> = {
	definite: {
		nominative: { m: 'der', f: 'die', n: 'das', pl: 'die' },
		accusative: { m: 'den', f: 'die', n: 'das', pl: 'die' },
		dative: { m: 'dem', f: 'der', n: 'dem', pl: 'den' }
	},
	indefinite: {
		nominative: { m: 'ein', f: 'eine', n: 'ein', pl: 'meine' },
		accusative: { m: 'einen', f: 'eine', n: 'ein', pl: 'meine' },
		dative: { m: 'einem', f: 'einer', n: 'einem', pl: 'meinen' }
	},
	none: {
		nominative: { m: '', f: '', n: '', pl: '' },
		accusative: { m: '', f: '', n: '', pl: '' },
		dative: { m: '', f: '', n: '', pl: '' }
	}
};

/** The slots in the order they are introduced: nominative and accusative before the dative, der before ein. */
const SLOT_ORDER: readonly [Determiner, AdjectiveCase][] = [
	['definite', 'nominative'],
	['indefinite', 'nominative'],
	['definite', 'accusative'],
	['indefinite', 'accusative'],
	['none', 'nominative'],
	['none', 'accusative'],
	['definite', 'dative'],
	['indefinite', 'dative'],
	['none', 'dative']
];

export interface AdjectiveItemData {
	adjective: string;
	/** The noun with its nominative article (der Freund; die Freunde in the plural; der Kaffee). */
	noun: string;
	/** The frame's text before and after the phrase, and the phrase's determiner ('' for none) and noun form. */
	before: string;
	after: string;
	determiner: string;
	form: string;
	/** The right adjective form, and the forms offered in order. */
	answer: string;
	choices: string[];
}

const ARTICLE: Readonly<Record<GermanGender, string>> = { m: 'der', f: 'die', n: 'das' };

/** The phrases a slot can take: a mass noun for a singular without determiner, else a count noun of the gender. */
function phrasesOf(phrases: readonly AdjectivePhrase[], det: Determiner, gender: SlotGender): AdjectivePhrase[] {
	if (gender === 'pl') return phrases.filter((p) => !p.mass && (det !== 'indefinite' || p.possessive));
	return phrases.filter((p) => p.gender === gender && p.mass === (det === 'none'));
}

/** adjectiveItems: every ending slot, each at its next phrase. */
export function adjectiveItems(data: GermanDrillData, answers: readonly DrillAnswer[]): DrillItem<AdjectiveItemData>[] {
	const count = new Map<string, number>();
	for (const a of answers) if (a.drill === ADJECTIVE_ENDINGS_DRILL) count.set(a.item, (count.get(a.item) ?? 0) + 1);
	const out: DrillItem<AdjectiveItemData>[] = [];
	for (const [det, c] of SLOT_ORDER) {
		for (const gender of SLOT_GENDERS) {
			const key = `${det}:${c}:${gender}`;
			const options = phrasesOf(data.phrases, det, gender);
			if (options.length === 0) continue;
			const byName = new Map(options.map((p) => [`${p.adjective} ${p.noun}`, p]));
			const order = stableOrder([...byName.keys()], key);
			const phrase = byName.get(order[(count.get(key) ?? 0) % order.length]) as AdjectivePhrase;
			const plural = gender === 'pl';
			const frame = data.adjectiveFrames[c];
			const text = plural ? frame.plural : phrase.mass ? frame.mass : frame.singular;
			const [before, after] = text.split(GAP);
			const form = plural ? (c === 'dative' ? dativePlural(phrase.plural) : phrase.plural) : phrase.noun;
			out.push({
				key,
				data: {
					adjective: phrase.adjective,
					noun: plural ? `die ${phrase.plural}` : `${ARTICLE[phrase.gender]} ${phrase.noun}`,
					before,
					after,
					determiner: DETERMINER[det][c][gender],
					form,
					answer: `${phrase.stem}${ENDING[det][c][gender]}`,
					choices: ENDINGS.map((e) => phrase.stem + e)
				}
			});
		}
	}
	return out;
}

/** isRight: the form picked is the slot's. */
export const isRight = (data: AdjectiveItemData, picked: string): boolean => picked === data.answer;
