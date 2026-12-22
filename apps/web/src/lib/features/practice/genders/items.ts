// The items of the gender drill (drill id `genders`, #722, #746; docs/contracts/drills/README.md, "Grammar drills"):
// the nouns of the learner's studied cards whose entry's `grammar` attr gives one of the language's genders, in the
// order of their first review: Russian's masculine, feminine or neuter (ru-words), Portuguese's masculine or feminine
// (pt-words), asked as the article o or a. A common-gender noun (сирота́, estudante), a plural-only noun (но́жницы,
// óculos, whose gender a learner never sees), a noun with no gender in the data and the words the drill data leaves out
// for every drill or for this one (numerals, приве́т, глава́; não, capital) are not asked; nor in Portuguese a name
// (a capital letter) or an entry of Brazil or of another spelling. The item is the noun's entry id.

import type { EntryBaseRow } from '#lib/api/types.ts';
import { wordGrammarOf } from '#lib/entry/wordGrammar.ts';
import type { DrillItem } from '../types';
import { skipped, type DrillData } from '../grammarData/drillData';
import { ptSkipped, taughtEntry, type PtDrillData } from '../grammarData/ptData';

export const GENDERS_DRILL = 'genders';

/** The three genders, in the order the drill offers them. */
export const GENDERS = ['m', 'f', 'n'] as const;
export type Gender = (typeof GENDERS)[number];

/** What the drill needs of a language: its genders, their articles (if asked so) and the words it leaves out. */
export interface GenderRules {
	language: string;
	/** The genders offered, in this order. */
	genders: readonly Gender[];
	/** The article of each gender, offered instead of the gender's name (Portuguese o, a); empty: the names. */
	articles: Readonly<Partial<Record<Gender, string>>>;
	/** Whether the drill leaves out an entry (its written form and attrs). */
	leaves: (written: string, attrs: Readonly<Record<string, string>>) => boolean;
}

/** russianGenderRules: masculine, feminine and neuter by name; the skip lists of the noun drills. */
export function russianGenderRules(data: Pick<DrillData, 'skip' | 'askOnly'>): GenderRules {
	return {
		language: 'ru',
		genders: GENDERS,
		articles: {},
		leaves: (written) => skipped(data, GENDERS_DRILL, written)
	};
}

/** A name (a capital letter first): not asked in Portuguese. */
const NAME = /^\p{Lu}/u;

/** portugueseGenderRules: o or a; the skip lists, names and the entries the drills never teach. */
export function portugueseGenderRules(data: PtDrillData): GenderRules {
	return {
		language: 'pt',
		genders: ['m', 'f'],
		articles: { ...data.articles },
		leaves: (written, attrs) => NAME.test(written) || !taughtEntry(attrs) || ptSkipped(data, GENDERS_DRILL, written)
	};
}

export interface GenderItemData {
	/** The study language (its text and the gender's name). */
	language: string;
	written: string;
	/** The stressed spelling (the `stress` reading), or '' without one. */
	stressed: string;
	gender: Gender;
	/** Its first meaning, or ''. */
	gloss: string;
	/** The genders offered, and their articles where the choices are articles. */
	genders: Gender[];
	articles: Partial<Record<Gender, string>>;
}

/** stressOf: an entry's stressed spelling, or ''. */
export function stressOf(base: Pick<EntryBaseRow, 'readings'>): string {
	return base.readings.find((r) => r.type === 'stress')?.value ?? '';
}

/** genderItems: the nouns of `ids` (in that order) with one gender. */
export function genderItems(
	ids: readonly number[],
	bases: ReadonlyMap<number, EntryBaseRow>,
	rules: GenderRules
): DrillItem<GenderItemData>[] {
	const out: DrillItem<GenderItemData>[] = [];
	for (const id of ids) {
		const base = bases.get(id);
		if (base === undefined) continue;
		const g = wordGrammarOf(base.attrs);
		if (g === null || g.pos !== 'noun' || g.number === 'plural-only') continue;
		const gender = g.gender;
		if (gender !== 'm' && gender !== 'f' && gender !== 'n') continue;
		if (!rules.genders.includes(gender)) continue;
		if (rules.leaves(base.written, base.attrs)) continue;
		const stressed = stressOf(base);
		out.push({
			key: String(id),
			data: {
				language: rules.language,
				written: base.written,
				stressed,
				gender,
				gloss: base.glosses?.[0] ?? '',
				genders: [...rules.genders],
				articles: { ...rules.articles }
			}
		});
	}
	return out;
}

/** isRight: the pick is the noun's gender. */
export function isRight(data: GenderItemData, picked: string): boolean {
	return data.gender === picked;
}
