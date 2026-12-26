// The items of the verb-form drill (drill id `verb-forms`, #746; docs/contracts/drills/README.md, "Grammar drills"):
// for each European Portuguese verb of the learner's studied cards with a conjugation table (pt-words' `conjugation`
// attr), one item per tense the drill data asks (the present, the preterite, the imperfect) and person of the teaching
// (eu, tu, ele, nós, eles; vós is not taught), `<entryId>:<tense>:<person>`. A question shows the verb, the tense and
// the person's cue with a gap (tu ___), and offers the tense's forms of the five persons, each once
// (by its letters and accents: falamos and falámos are two). The right form is the cell's first; a cell's other forms
// are never offered. A verb with a space or a hyphen, a cell without a form, a tense whose persons give fewer than three
// different forms and the words the drill data leaves out (verbs said of no person: chover) are not asked.
//
// Spanish (#207, Spanish plan S6) is asked the same way from es-words' tables, with the six persons Spain teaches (yo,
// tú, él, nosotros, vosotros, ellos), so a question offers up to six forms. Italian (Italian plan I6) asks the present,
// the imperfetto and the futuro semplice from it-words' tables with io, tu, lui/lei, noi, voi, loro, and leaves out its
// pronominal verbs (chiamarsi), whose tables hold the forms without the pronoun. French asks the présent, the imparfait
// and the futur simple from fr-words' tables with je, tu, il/elle, nous, vous, ils/elles (j' before a vowel or a mute h:
// j'aime, j'irai, but je vais), and leaves out the verbs written with their pronoun (se laver, s'appeler).
//
// The items are spread as the case drill's: in the first pass each verb asks its own slot (the first verb the present's
// eu, the next the present's tu, …), in the next pass each one slot further on.

import type { EntryBaseRow } from '#lib/api/types.ts';
import { parseConjugation } from '#lib/entry/inflection.ts';
import { wordGrammarOf } from '#lib/entry/wordGrammar.ts';
import { GAP, stableOrder } from '../grammarData/drillData';
import {
	drillGloss,
	romanceKey,
	romanceVerbSkipped,
	type RomanceDrillData,
	type RomancePerson,
	type RomanceTense
} from '../grammarData/romance';
import type { DrillItem } from '../types';

export const VERB_FORMS_DRILL = 'verb-forms';

const MIN_CHOICES = 3;

export interface VerbFormItemData {
	written: string;
	gloss: string;
	/** The study language's primary subtag (pt, es): the question's lang. */
	language: string;
	tense: RomanceTense;
	person: RomancePerson;
	/** The right form. */
	answer: string;
	/** The forms to choose from, in the order shown. */
	choices: string[];
	/** The frame around the gap. */
	frame: { before: string; after: string };
}

type Slot = { tense: RomanceTense; person: RomancePerson };

function verbItems(id: number, base: EntryBaseRow, data: RomanceDrillData): Map<string, DrillItem<VerbFormItemData>> {
	const out = new Map<string, DrillItem<VerbFormItemData>>();
	if (/[\s-]/u.test(base.written) || romanceVerbSkipped(data, base.written)) return out;
	const g = wordGrammarOf(base.attrs);
	if (g !== null && g.pos !== null && g.pos !== 'verb') return out;
	const table = parseConjugation(base.attrs.conjugation);
	if (table === null) return out;
	for (const tense of data.verbTenses) {
		const rows = table.tenses.find((t) => t.tense === tense)?.rows ?? [];
		const cells = new Map(data.persons.map((p) => [p, rows.find((r) => r.person === p)?.forms ?? []]));
		for (const person of data.persons) {
			const own = cells.get(person)!;
			if (own.length === 0) continue;
			const answer = own[0];
			const ownKeys = new Set(own.map(romanceKey));
			const choices = [answer];
			for (const p of data.persons) {
				const f = cells.get(p)![0];
				if (
					f === undefined ||
					ownKeys.has(romanceKey(f)) ||
					choices.some((c) => romanceKey(c) === romanceKey(f))
				)
					continue;
				choices.push(f);
			}
			const frame = data.verbFrames[tense][person];
			if (frame === undefined) continue;
			const key = `${id}:${tense}:${person}`;
			const [cue, after] = frame.split(GAP);
			const cueOf = (form: string) => (data.cueBefore ? data.cueBefore(cue, form, base.written) : cue);
			const before = cueOf(answer);
			// A form the cue would not fit is no choice: j'___ would rule out vais and suis by their first letter alone.
			const fitting = choices.filter((c) => cueOf(c) === before);
			if (fitting.length < MIN_CHOICES) continue;
			out.set(`${tense}:${person}`, {
				key,
				data: {
					written: base.written,
					language: data.language,
					gloss: drillGloss(data.language, base.glosses),
					tense,
					person,
					answer,
					choices: stableOrder(fitting, key),
					frame: { before, after }
				}
			});
		}
	}
	return out;
}

/** verbFormItems: the verb-form items of the verbs of `ids` (in that order), spread over the tenses and persons. */
export function verbFormItems(
	ids: readonly number[],
	bases: ReadonlyMap<number, EntryBaseRow>,
	data: RomanceDrillData
): DrillItem<VerbFormItemData>[] {
	const slots: Slot[] = data.verbTenses.flatMap((tense) => data.persons.map((person) => ({ tense, person })));
	const verbs: Map<string, DrillItem<VerbFormItemData>>[] = [];
	for (const id of ids) {
		const base = bases.get(id);
		if (base === undefined) continue;
		const items = verbItems(id, base, data);
		if (items.size > 0) verbs.push(items);
	}
	const out: DrillItem<VerbFormItemData>[] = [];
	for (let pass = 0; pass < slots.length; pass++) {
		verbs.forEach((items, i) => {
			const slot = slots[(i + pass) % slots.length];
			const item = items.get(`${slot.tense}:${slot.person}`);
			if (item !== undefined) out.push(item);
		});
	}
	return out;
}

/** isRight: the pick is the right form (by its letters and accents: the choices are one per spelling). */
export function isRight(data: VerbFormItemData, picked: string): boolean {
	return romanceKey(data.answer) === romanceKey(picked);
}
