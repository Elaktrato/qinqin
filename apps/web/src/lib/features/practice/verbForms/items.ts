// The items of the verb-form drill (drill id `verb-forms`, #746; docs/contracts/drills/README.md, "Grammar drills"):
// for each Portuguese verb of the learner's studied cards with a conjugation table (pt-words' `conjugation` attr), one
// item per tense and person asked, `<entryId>:<tense>:<person>`: the present and the preterite (pretérito perfeito
// simples), eu, tu, ele/ela, nós, eles/elas (vós is folded away, P8.6). A question shows the verb, the tense's name and
// the drill data's sentence frame of the tense and person with a gap (Ontem, tu ___.), and offers the forms of the
// tense's five persons and the person's form in the other tense (falamos, falámos), each once, in an order fixed by the
// item. A cell's form is its first form without a hyphen or a space (estou, not the colloquial tou; falo, not falo-me).
// A tense with a person missing (doer, a defective verb) or with fewer than three forms to choose from, a verb written
// with a hyphen (chamar-se), an entry of Brazil or of another spelling and the verbs of the skip lists are not asked.
//
// The items are spread so that the round's new items are not ten forms of one verb: in the first pass each verb asks
// its own tense and person, in the next pass each one further on (as the case-ending drill's cases).

import type { EntryBaseRow } from '#lib/api/types.ts';
import { parseConjugation } from '#lib/entry/inflection.ts';
import type { DrillItem } from '../types';
import { stableOrder } from '../grammarData/drillData';
import {
	ptSkipped,
	splitFrame,
	taughtEntry,
	VERB_PERSONS,
	VERB_TENSES,
	type PtDrillData,
	type VerbPerson,
	type VerbTense
} from '../grammarData/ptData';

export const VERB_FORMS_DRILL = 'verb-forms';

/** The tenses and persons asked, in table order. */
export const ASKED: readonly { tense: VerbTense; person: VerbPerson }[] = VERB_TENSES.flatMap((tense) =>
	VERB_PERSONS.map((person) => ({ tense, person }))
);

/** A question needs at least this many different forms to choose from. */
const MIN_CHOICES = 3;

export interface VerbItemData {
	/** The infinitive. */
	written: string;
	gloss: string;
	tense: VerbTense;
	person: VerbPerson;
	/** The right form. */
	answer: string;
	/** The forms to choose from, in the order shown. */
	choices: string[];
	/** The frame around the gap. */
	frame: { before: string; after: string };
}

const NOT_PLAIN = /[\s-]/u;

/** The asked tenses' forms by person (each cell's first plain form), a tense with a person missing left out. */
function tables(base: EntryBaseRow): Map<VerbTense, Map<VerbPerson, string>> {
	const out = new Map<VerbTense, Map<VerbPerson, string>>();
	const table = parseConjugation(base.attrs.conjugation);
	if (table === null) return out;
	for (const tense of VERB_TENSES) {
		const rows = table.tenses.find((t) => t.tense === tense)?.rows ?? [];
		const forms = new Map<VerbPerson, string>();
		for (const person of VERB_PERSONS) {
			const form = rows.find((r) => r.person === person)?.forms.find((f) => !NOT_PLAIN.test(f));
			if (form !== undefined) forms.set(person, form);
		}
		if (forms.size === VERB_PERSONS.length) out.set(tense, forms);
	}
	return out;
}

const keyOf = (id: number, tense: VerbTense, person: VerbPerson) => `${id}:${tense}:${person}`;

function verbItemsOf(id: number, base: EntryBaseRow, data: PtDrillData): Map<string, DrillItem<VerbItemData>> {
	const out = new Map<string, DrillItem<VerbItemData>>();
	const { written } = base;
	if (NOT_PLAIN.test(written) || !taughtEntry(base.attrs) || ptSkipped(data, VERB_FORMS_DRILL, written)) return out;
	const forms = tables(base);
	for (const { tense, person } of ASKED) {
		const own = forms.get(tense);
		const answer = own?.get(person);
		if (own === undefined || answer === undefined) continue;
		const other = VERB_TENSES.filter((t) => t !== tense)
			.map((t) => forms.get(t)?.get(person))
			.filter((f): f is string => f !== undefined);
		const choices = [...new Set([answer, ...own.values(), ...other])];
		if (choices.length < MIN_CHOICES) continue;
		const key = keyOf(id, tense, person);
		out.set(`${tense}:${person}`, {
			key,
			data: {
				written,
				gloss: base.glosses?.[0] ?? '',
				tense,
				person,
				answer,
				choices: stableOrder(choices, key),
				frame: splitFrame(data.verbFrames[tense][person])
			}
		});
	}
	return out;
}

/** verbItems: the verb-form items of the verbs of `ids` (in that order), spread over the tenses and persons. */
export function verbItems(
	ids: readonly number[],
	bases: ReadonlyMap<number, EntryBaseRow>,
	data: PtDrillData
): DrillItem<VerbItemData>[] {
	const verbs: Map<string, DrillItem<VerbItemData>>[] = [];
	for (const id of ids) {
		const base = bases.get(id);
		if (base === undefined) continue;
		const items = verbItemsOf(id, base, data);
		if (items.size > 0) verbs.push(items);
	}
	const out: DrillItem<VerbItemData>[] = [];
	for (let pass = 0; pass < ASKED.length; pass++) {
		verbs.forEach((items, i) => {
			const { tense, person } = ASKED[(i + pass) % ASKED.length];
			const item = items.get(`${tense}:${person}`);
			if (item !== undefined) out.push(item);
		});
	}
	return out;
}

/** isRight: the pick is the form of the person and tense (spelling and accents: falamos is not falámos). */
export function isRight(data: VerbItemData, picked: string): boolean {
	return data.answer === picked;
}
