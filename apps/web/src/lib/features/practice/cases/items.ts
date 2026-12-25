// The items of the German case drill (drill id `cases`; docs/contracts/drills/README.md, "Grammar drills"): for each
// German noun of the learner's studied cards with one article line, one item per case it can be asked in,
// `<entryId>:<case>`: the singular accusative, dative and genitive, and the dative plural. A question puts the noun in
// a sentence frame of the drill data with a gap for its definite article (Was ist mit ___ Hund los?) and offers the six
// forms der, die, das, den, dem, des.
//
// The noun's form comes from its declension table where the dictionary has one (dem Jungen, des Hauses, den Häusern):
// the first cell, or the bare written form listed after a dated -e first (dem Tagebuch, not dem Tagebuche), whose
// article must be the one the case and gender make; a table whose nominatives are not the line's (a homograph's) is
// not used. Without a table the singular is the
// written form, the dative plural the line's plural with -n added after -e, -el or -er (Hunden; not Frauen, Autos,
// Praktika), and the genitive is never asked (its -s or -es is the table's). A masculine or neuter noun whose plural is the word plus -(e)n (Junge,
// Student, Herz) may change in the singular too, so without a table it is asked only in the dative plural. A noun
// whose line names no plural and takes die (die Milch, or the plural-only die Leute: the line cannot tell) is asked
// without a table only in the accusative, where both take die. Nouns of the drill data's plural-only list are asked
// only in the dative plural, nouns of its no-plural list never in it, and nouns of its case skip list never.
//
// The frame is the case's frame at the item's answers so far modulo its frames. The items are spread as the Russian
// case items: the first noun asks its first case, the next noun its second, …, one case further on each pass.

import type { EntryBaseRow } from '#lib/api/types.ts';
import type { Article } from '#lib/aids/genders.ts';
import type { DrillAnswer } from '#lib/studycore/drills.ts';
import type { DrillItem } from '../types';
import { CASE_SLOTS, type CaseSlot, type GermanDrillData, type GermanGender } from '../grammarData/german';
import { dativePlural, germanNoun, mayChangeInSingular, type GermanNoun } from '../grammarData/germanNouns';

export const CASES_DRILL = 'cases';

/** The definite articles, in the order offered. */
export const DEFINITE_ARTICLES = ['der', 'die', 'das', 'den', 'dem', 'des'] as const;

/** The definite article of a singular case and gender. */
const SINGULAR: Readonly<Record<'accusative' | 'dative' | 'genitive', Record<GermanGender, string>>> = {
	accusative: { m: 'den', f: 'die', n: 'das' },
	dative: { m: 'dem', f: 'der', n: 'dem' },
	genitive: { m: 'des', f: 'der', n: 'des' }
};

export interface CasesItemData {
	written: string;
	/** The noun's article in the nominative (der Hund), shown with it. */
	article: Article;
	/** The dictionary's article line (der Hund, die Hunde). */
	line: string;
	gloss: string;
	case: CaseSlot;
	/** The right article and the noun's form after it. */
	answer: string;
	form: string;
	/** The frame around the article and the noun. */
	before: string;
	after: string;
}

/**
 * The article and noun form of a table cell (`dem Jungen`), when its article is `article`: the first cell, or the bare
 * written form listed after a dated -e first (dem Tagebuch, not dem Tagebuche; but dem Nachbarn before dem Nachbar).
 */
function fromCell(cells: readonly string[] | undefined, article: string, written = ''): string | null {
	const bare = `${article} ${written}`;
	const first = cells?.[0]?.trim();
	const cell = first === `${bare}e` && cells?.some((c) => c.trim() === bare) ? bare : first;
	if (cell === undefined) return null;
	const [art, ...noun] = cell.trim().split(/\s+/u);
	return art === article && noun.length === 1 ? noun[0] : null;
}

/** The form of the noun in a case, or null when it is not asked. */
function formIn(noun: GermanNoun, slot: CaseSlot, data: GermanDrillData): { answer: string; form: string } | null {
	const pluralOnly = data.pluralOnly.has(noun.written) || (noun.table !== null && !noun.table.singular.nominative);
	if (slot === 'dative-plural') {
		if (data.noPlural.has(noun.written)) return null;
		const fromTable = fromCell(noun.table?.plural.dative, 'den');
		if (fromTable !== null) return { answer: 'den', form: fromTable };
		if (noun.table !== null) return null;
		const plural = pluralOnly ? noun.written : noun.plural;
		return plural === '' ? null : { answer: 'den', form: dativePlural(plural) };
	}
	if (pluralOnly) return null;
	const answer = SINGULAR[slot][noun.gender];
	if (noun.table !== null) {
		const form = fromCell(noun.table.singular[slot], answer, noun.written);
		return form === null ? null : { answer, form };
	}
	if (slot === 'genitive' || mayChangeInSingular(noun)) return null;
	// die Milch or die Leute: only the accusative is the same for both.
	if (noun.gender === 'f' && noun.plural === '' && slot !== 'accusative') return null;
	return { answer, form: noun.written };
}

/** casesItems: the case items of the German nouns of `ids` (in that order), spread over the cases. */
export function casesItems(
	ids: readonly number[],
	bases: ReadonlyMap<number, EntryBaseRow>,
	data: GermanDrillData,
	answers: readonly DrillAnswer[]
): DrillItem<CasesItemData>[] {
	const count = new Map<string, number>();
	for (const a of answers) if (a.drill === CASES_DRILL) count.set(a.item, (count.get(a.item) ?? 0) + 1);
	const nouns: Map<CaseSlot, DrillItem<CasesItemData>>[] = [];
	for (const id of ids) {
		const base = bases.get(id);
		const noun = base === undefined ? null : germanNoun(base);
		if (base === undefined || noun === null || data.caseSkip.has(noun.written)) continue;
		const items = new Map<CaseSlot, DrillItem<CasesItemData>>();
		for (const slot of CASE_SLOTS) {
			const asked = formIn(noun, slot, data);
			if (asked === null) continue;
			const key = `${id}:${slot}`;
			const frames = data.caseFrames.filter((f) => f.case === slot);
			const frame = frames[(count.get(key) ?? 0) % frames.length];
			items.set(slot, {
				key,
				data: {
					written: noun.written,
					article: noun.article,
					line: noun.line,
					gloss: base.glosses?.[0] ?? '',
					case: slot,
					...asked,
					before: frame.before,
					after: frame.after
				}
			});
		}
		if (items.size > 0) nouns.push(items);
	}
	const out: DrillItem<CasesItemData>[] = [];
	for (let pass = 0; pass < CASE_SLOTS.length; pass++) {
		nouns.forEach((items, i) => {
			const item = items.get(CASE_SLOTS[(i + pass) % CASE_SLOTS.length]);
			if (item !== undefined) out.push(item);
		});
	}
	return out;
}

/** isRight: the article picked is the case's. */
export const isRight = (data: CasesItemData, picked: string): boolean => picked === data.answer;
