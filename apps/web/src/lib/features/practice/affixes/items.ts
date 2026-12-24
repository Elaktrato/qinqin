// The items of the Malay prefix drill (drill id `affixes`; docs/contracts/drills/README.md, "Grammar drills"): the
// verb roots of the learner's studied cards that the drill data lists, found by the entry's letters as the root or as
// one of its prefixed forms (membaca finds baca), each root once, in the order of the first review. Each of the root's
// sentences is an item, `<entryId>:<sentence index>`: the sentence with its gap, the root and its meaning, and four
// forms to choose from (the form that fills the gap and three that do not: another prefix, or a wrong sound change), in
// an order fixed by the item, so a question looks the same each time.

import type { EntryBaseRow } from '#lib/api/types.ts';
import { GAP, stableOrder } from '../grammarData/drillData';
import type { MalayDrillData } from '../grammarData/malay';
import type { DrillItem } from '../types';

export const AFFIXES_DRILL = 'affixes';

export interface AffixItemData {
	/** The root as the drill data writes it. */
	root: string;
	gloss: string;
	answer: string;
	/** The four forms, in the order shown. */
	choices: string[];
	frame: { before: string; after: string };
	english: string;
}

/** affixItems: the sentences of the listed roots of `ids` (in that order). */
export function affixItems(
	ids: readonly number[],
	bases: ReadonlyMap<number, EntryBaseRow>,
	data: Pick<MalayDrillData, 'roots'>
): DrillItem<AffixItemData>[] {
	const out: DrillItem<AffixItemData>[] = [];
	const asked = new Set<string>();
	for (const id of ids) {
		const base = bases.get(id);
		if (base === undefined) continue;
		const root = data.roots.get(base.written.trim().toLowerCase());
		if (root === undefined || asked.has(root.root)) continue;
		asked.add(root.root);
		root.frames.forEach((f, i) => {
			const key = `${id}:${i}`;
			const [before, after] = f.sentence.split(GAP);
			out.push({
				key,
				data: {
					root: root.root,
					gloss: root.gloss,
					answer: f.answer,
					choices: stableOrder([f.answer, ...f.wrong], key),
					frame: { before, after },
					english: f.english
				}
			});
		});
	}
	return out;
}

/** isRight: the pick is the form that fills the gap. */
export function isRight(data: AffixItemData, picked: string): boolean {
	return picked === data.answer;
}
