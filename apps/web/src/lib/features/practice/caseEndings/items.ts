// The items of the case-ending drill (drill id `case-endings`, #722; docs/contracts/drills/README.md, "Grammar drills"):
// for each noun of the learner's studied cards with a singular declension table (ru-words' `declension` attr), one item
// per case after the nominative, `<entryId>:<case>`. A question shows the noun and the case's sentence frame from the
// drill data with a gap (Э́то для ___.), and offers the noun's singular forms, each once (by their letters), in an
// order fixed by the item. One form is right: the case's first form, where for the genitive and the prepositional a
// form in -у or -ю never counts (the partitive ча́ю, the locative в шкафу́: never right after для or о), and a
// prepositional whose forms differ only in stress takes the dative's stress (о две́ри). Indeclinable and plural-only
// nouns, nouns without the six singular forms or with a form of two syllables or more without a stress mark (a gap in
// the data), and the words and cases the drill data leaves out are not asked.
//
// The items are spread so that the round's new items are not five cases of one noun: in the first pass each noun asks
// its own case (the first noun the genitive, the next the dative, …), in the next pass each one case further on.

import type { EntryBaseRow } from '#lib/api/types.ts';
import { parseDeclension } from '#lib/entry/inflection.ts';
import { wordGrammarOf } from '#lib/entry/wordGrammar.ts';
import type { DrillItem } from '../types';
import {
	applyFrame,
	FRAME_CASES,
	plain,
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
type TableCase = (typeof TABLE_CASES)[number];

/** A question needs at least this many different forms to choose from. */
const MIN_CHOICES = 3;

export interface CaseItemData {
	written: string;
	stressed: string;
	case: FrameCase;
	gloss: string;
	/** The right form, stressed. */
	answer: string;
	/** The forms to choose from, stressed, in the order shown. */
	choices: string[];
	/** The frame around the gap, for this noun (об, со where the answer needs it). */
	frame: { before: string; after: string };
}

/** A form in -у or -ю: the partitive (ча́ю) or the locative (в шкафу́) a genitive or prepositional cell may hold. */
const IN_U = /[ую]$/u;
const VOWEL = /[аеёиоуыэюя]/gu;

/** A form of two syllables or more with no stress mark and no ё: a gap in the data. */
const unstressed = (form: string): boolean =>
	(form.toLowerCase().match(VOWEL) ?? []).length >= 2 && !form.includes('\u0301') && !/[ёЁ]/u.test(form);

/** The singular forms of a noun's table by case, or null without all six. */
function singularForms(base: EntryBaseRow): Record<TableCase, string[]> | null {
	const table = parseDeclension(base.attrs.declension);
	if (table === null) return null;
	const col = table.numbers.indexOf('singular');
	if (col < 0) return null;
	const out = {} as Record<TableCase, string[]>;
	for (const c of TABLE_CASES) {
		const forms = table.rows.find((r) => r.case === c)?.cells[col] ?? [];
		if (forms.length === 0) return null;
		out[c] = forms;
	}
	return out;
}

/** The right form of a case, or null when the question is not asked. */
function rightForm(forms: Record<TableCase, string[]>, c: FrameCase): string | null {
	if (c !== 'genitive' && c !== 'prepositional') return forms[c][0];
	const left = forms[c].filter((f) => !IN_U.test(plain(f)));
	if (left.length === 0) return null;
	if (c === 'genitive' || new Set(left).size === 1) return left[0];
	// Forms that differ only in stress (две́ри, двери́: о две́ри, в двери́): the one stressed like the dative.
	if (new Set(left.map(plain)).size > 1) return null;
	return left.find((f) => f === forms.dative[0]) ?? null;
}

function nounItems(id: number, base: EntryBaseRow, data: DrillData): Map<FrameCase, DrillItem<CaseItemData>> {
	const out = new Map<FrameCase, DrillItem<CaseItemData>>();
	const g = wordGrammarOf(base.attrs);
	if (g === null || g.pos !== 'noun' || g.indeclinable || g.number === 'plural-only') return out;
	if (skipped(data, CASE_ENDINGS_DRILL, base.written)) return out;
	const forms = singularForms(base);
	if (forms === null || TABLE_CASES.some((c) => forms[c].some(unstressed))) return out;
	const stressed = stressOf(base);
	const rights = new Map(ASKED_CASES.map((c) => [c, rightForm(forms, c)]));
	// One form per case as a choice: the right one where there is one, else the first.
	const shown = TABLE_CASES.map((c) => (c === 'nominative' ? null : rights.get(c)) ?? forms[c][0]);
	for (const c of ASKED_CASES) {
		const answer = rights.get(c);
		if (answer === undefined || answer === null || skipped(data, CASE_ENDINGS_DRILL, base.written, c)) continue;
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
				choices: stableOrder(choices, key),
				frame: applyFrame(data, c, answer, base.written)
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

/** isRight: the pick is the right form (by its letters: the choices are one per spelling). */
export function isRight(data: CaseItemData, picked: string): boolean {
	return plain(data.answer) === plain(picked);
}
