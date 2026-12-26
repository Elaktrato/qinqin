// The items of the gender drill (drill id `genders`, #722; docs/contracts/drills/README.md, "Grammar drills"): the
// nouns of the learner's studied cards whose entry's `grammar` attr (ru-words) gives one gender, masculine, feminine
// or neuter, in the order of their first review. A common-gender noun (сирота́), a plural-only noun (но́жницы, whose
// gender a learner never sees), a noun with no gender in the data and the words the drill data leaves out for both
// noun drills or for this one (numerals, приве́т, глава́) are not asked. The item is the noun's entry id.
//
// Portuguese (#746, plan P9) asks the same of its two genders through the definite article: o or a, from pt-words'
// `grammar` attr; the choices are the articles of its drill data and its skip lists leave words out. Spanish (#207,
// plan S6) asks el or la the same way, from es-words.

import type { EntryBaseRow } from '#lib/api/types.ts';
import { wordGrammarOf } from '#lib/entry/wordGrammar.ts';
import type { DrillItem } from '../types';
import { skipped, type DrillData } from '../grammarData/drillData';
import { drillGloss } from '../grammarData/romance';

export const GENDERS_DRILL = 'genders';

/** The three genders, in the order the drill offers them. */
export const GENDERS = ['m', 'f', 'n'] as const;
export type Gender = (typeof GENDERS)[number];

export interface GenderItemData {
	written: string;
	/** The stressed spelling (the `stress` reading), or '' without one. */
	stressed: string;
	gender: Gender;
	/** Its first meaning (for Spanish the first not archaic or of Latin America: drillGloss), or ''. */
	gloss: string;
	/** The study language's primary subtag (ru, pt, es): the question's lang and the gender names. */
	language: string;
	/** The genders offered, in order (Russian's three, Portuguese's and Spanish's two). */
	genders: Gender[];
	/**
	 * Each offered gender's article (Portuguese o, a; Spanish el, la; Italian il, la or un, un' by the noun's first sound),
	 * shown as its choice; empty: the gender's name.
	 */
	articles: Partial<Record<Gender, string>>;
}

/** How a language asks: its genders, their articles and the words it leaves out. */
export interface GenderOptions {
	language: string;
	genders: readonly Gender[];
	articles: Partial<Record<Gender, string>>;
	/** The articles of one noun, when they depend on it (Italian il or la, lo or la, un or un'); else `articles`. */
	articlesOf?: (written: string) => Partial<Record<Gender, string>>;
	/** Whether the word, or its entry of this gender, is left out (the entry: Spanish el agua by its IPA). */
	skipped: (written: string, gender: Gender, base: EntryBaseRow) => boolean;
}

/** russianGenders: Russian's options from its drill data (or none): three genders by name. */
export function russianGenders(data: Pick<DrillData, 'skip' | 'askOnly'>): GenderOptions {
	return { language: 'ru', genders: GENDERS, articles: {}, skipped: (w) => skipped(data, GENDERS_DRILL, w) };
}

/** stressOf: an entry's stressed spelling, or ''. */
export function stressOf(base: Pick<EntryBaseRow, 'readings'>): string {
	return base.readings.find((r) => r.type === 'stress')?.value ?? '';
}

/** genderItems: the nouns of `ids` (in that order) with one gender. */
export function genderItems(
	ids: readonly number[],
	bases: ReadonlyMap<number, EntryBaseRow>,
	opts: GenderOptions
): DrillItem<GenderItemData>[] {
	const out: DrillItem<GenderItemData>[] = [];
	for (const id of ids) {
		const base = bases.get(id);
		if (base === undefined) continue;
		const g = wordGrammarOf(base.attrs);
		if (g === null || g.pos !== 'noun' || g.number === 'plural-only') continue;
		const gender = g.gender;
		if (gender !== 'm' && gender !== 'f' && gender !== 'n') continue;
		if (!opts.genders.includes(gender) || opts.skipped(base.written, gender, base)) continue;
		const stressed = stressOf(base);
		out.push({
			key: String(id),
			data: {
				written: base.written,
				stressed,
				gender,
				gloss: drillGloss(opts.language, base.glosses),
				language: opts.language,
				genders: [...opts.genders],
				articles: opts.articlesOf ? opts.articlesOf(base.written) : { ...opts.articles }
			}
		});
	}
	return out;
}

/** isRight: the pick is the noun's gender. */
export function isRight(data: GenderItemData, picked: string): boolean {
	return data.gender === picked;
}
