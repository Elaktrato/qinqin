// The items of the case-ending drill (drill id `case-endings`, #722; docs/contracts/drills/README.md, "Grammar drills"):
// for each noun of the learner's studied cards with a singular declension table (ru-words' `declension` attr), one item
// per case after the nominative, `<entryId>:<case>`. A question shows the noun and the case's sentence frame from the
// drill data with a gap (У меня́ нет ___.), and offers the noun's singular forms, each once (by their letters), in an
// order fixed by the item. Every form the table gives for the case is right (руко́й and руко́ю). The frame of the
// prepositional is о: a form in -у or -ю there is the locative (в шкафу́), never right after о, so it is left out; when
// two forms are left (две́ри, двери́) the item is not asked. Indeclinable and plural-only nouns, nouns without the six
// singular forms and the words the drill data leaves out are not asked.
//
// The items are spread so that the round's new items are not five cases of one noun: in the first pass each noun asks
// its own case (the first noun the genitive, the next the dative, …), in the next pass each one case further on.

import type { EntryBaseRow } from '#lib/api/types.ts';
import { parseDeclension } from '#lib/entry/inflection.ts';
import { wordGrammarOf } from '#lib/entry/wordGrammar.ts';
import { stripStress } from '#lib/languages/stress.ts';
import type { DrillItem } from '../types';
import {
	applyFrame,
	FRAME_CASES,
	skipped,
	stableOrder,
	type DrillData,
	type FrameCase
} from '../grammarData/drillData';
import { stressOf } from '../genders/items';

export const CASE_ENDINGS_DRILL = 'case-endings';

/** The cases asked, in table order. */
export const ASKED_CASES: readonly FrameCase[] = FRAME_CASES;

const TABLE_CASES = ['nominative', ...FRAME_CASES] as const;

/** A question needs at least this many different forms to choose from. */
const MIN_CHOICES = 3;

export interface CaseItemData {
	written: string;
	stressed: string;
	case: FrameCase;
	gloss: string;
	/** The right form shown (the case's first form), stressed. */
	answer: string;
	/** Every right form, stressed. */
	rights: string[];
	/** The forms to choose from, stressed, in the order shown. */
	choices: string[];
	/** The frame around the gap, for this noun (об before a vowel). */
	frame: { before: string; after: string };
}

const plain = (s: string): string => stripStress(s).toLowerCase();

/** The locative in -у or -ю (в лесу́, в углу́, во рту) that a prepositional cell may hold. */
const LOCATIVE = /[ую]$/u;

/** The singular forms of a noun's table by case, or null without all six. */
function singularForms(base: EntryBaseRow): Record<(typeof TABLE_CASES)[number], string[]> | null {
	const table = parseDeclension(base.attrs.declension);
	if (table === null) return null;
	const col = table.numbers.indexOf('singular');
	if (col < 0) return null;
	const out = {} as Record<(typeof TABLE_CASES)[number], string[]>;
	for (const c of TABLE_CASES) {
		const forms = table.rows.find((r) => r.case === c)?.cells[col] ?? [];
		if (forms.length === 0) return null;
		out[c] = forms;
	}
	return out;
}

/** The right forms of a case: the prepositional without the locative; null when it cannot be told. */
function rightForms(forms: string[], c: FrameCase): string[] | null {
	if (c !== 'prepositional') return forms;
	const left = forms.filter((f) => !LOCATIVE.test(plain(f)));
	// Two forms left (две́ри, двери́: о две́ри, в двери́) cannot be told apart without the preposition.
	return new Set(left).size === 1 ? left : null;
}

function nounItems(id: number, base: EntryBaseRow, data: DrillData): Map<FrameCase, DrillItem<CaseItemData>> {
	const out = new Map<FrameCase, DrillItem<CaseItemData>>();
	const g = wordGrammarOf(base.attrs);
	if (g === null || g.pos !== 'noun' || g.indeclinable || g.number === 'plural-only') return out;
	const stressed = stressOf(base);
	if (skipped(data, stressed, base.written)) return out;
	const forms = singularForms(base);
	if (forms === null) return out;
	// One form per case as a choice: the first, the prepositional's first that is no locative.
	const shown = TABLE_CASES.map((c) => (c === 'prepositional' ? (rightForms(forms[c], c) ?? forms[c]) : forms[c])[0]);
	for (const c of ASKED_CASES) {
		const rights = rightForms(forms[c], c);
		if (rights === null) continue;
		const answer = rights[0];
		const seen = new Set([plain(answer)]);
		const choices = [answer];
		for (const f of shown) {
			if (seen.has(plain(f))) continue;
			seen.add(plain(f));
			choices.push(f);
		}
		if (choices.length < MIN_CHOICES) continue;
		const key = `${id}:${c}`;
		out.set(c, {
			key,
			data: {
				written: base.written,
				stressed,
				case: c,
				gloss: base.glosses?.[0] ?? '',
				answer,
				rights,
				choices: stableOrder(choices, key),
				frame: applyFrame(data, c, answer)
			}
		});
	}
	return out;
}

/** caseItems: the case items of the nouns of `ids` (in that order), spread over the cases. */
export function caseItems(
	ids: readonly number[],
	bases: ReadonlyMap<number, EntryBaseRow>,
	data: DrillData
): DrillItem<CaseItemData>[] {
	const nouns: Map<FrameCase, DrillItem<CaseItemData>>[] = [];
	for (const id of ids) {
		const base = bases.get(id);
		if (base === undefined) continue;
		const items = nounItems(id, base, data);
		if (items.size > 0) nouns.push(items);
	}
	const out: DrillItem<CaseItemData>[] = [];
	for (let pass = 0; pass < ASKED_CASES.length; pass++) {
		nouns.forEach((items, i) => {
			const item = items.get(ASKED_CASES[(i + pass) % ASKED_CASES.length]);
			if (item !== undefined) out.push(item);
		});
	}
	return out;
}

/** isRight: the pick is one of the case's forms (by its letters: the choices are one per spelling). */
export function isRight(data: CaseItemData, picked: string): boolean {
	return data.rights.some((r) => plain(r) === plain(picked));
}
