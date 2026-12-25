// The items of the separable-verb drill (drill id `separable-verbs`; docs/contracts/drills/README.md, "Grammar
// drills"): per verb of the German drill data (grammarData/de.json), separable (anrufen) or inseparable (verstehen),
// one item per sentence kind, `<verb>:<kind>`: `present` (the main clause: Ich rufe dich morgen an.), `subordinate`
// (after the verb's lead: Ich hoffe, dass ich dich morgen anrufe.) and `perfect` (Ich habe dich gestern angerufen.).
// The learner picks the right sentence among three.
//
// The wrong sentences are the usual mistakes. A separable verb: unsplit in second place (Ich anrufe dich morgen.), split
// with the prefix right after the verb (Ich rufe an dich morgen.; the data puts a pronoun, an object or a bare adverb
// first after the verb, never only a prepositional phrase, which may follow the prefix in real German); in the
// subordinate clause split (… dass ich dich morgen rufe an.) or unsplit in second place (… dass ich anrufe dich
// morgen.); in the perfect ge- before the prefix (geanrufen) or none at all (anrufen, eingekauft: einkauft). An
// inseparable verb: split like a separable one (Ich stehe dich gut ver.), in the subordinate clause split or in
// second place, and in the perfect with ge- (geverstanden) or with ge- after the prefix (vergestanden).
//
// Every verb is a candidate from the start; the verbs the learner studies come first (in the order of first review),
// then the others in the file's order, spread so that a round's new items are not three kinds of one verb.

import type { DrillItem } from '../types';
import { stableOrder } from '../grammarData/drillData';
import { capitalise, type GermanVerb } from '../grammarData/german';

export const SEPARABLE_VERBS_DRILL = 'separable-verbs';

export const SENTENCE_KINDS = ['present', 'subordinate', 'perfect'] as const;
export type SentenceKind = (typeof SENTENCE_KINDS)[number];

export interface SeparableItemData {
	verb: string;
	separable: boolean;
	kind: SentenceKind;
	en: string;
	hr: string;
	answer: string;
	/** The three sentences, in the order shown. */
	choices: string[];
}

const join = (...words: string[]): string => words.filter((w) => w !== '').join(' ');

/** sentencesOf: a verb's right sentence of a kind, then its two wrong ones. */
export function sentencesOf(v: GermanVerb, kind: SentenceKind): [string, string, string] {
	const S = capitalise(v.subject);
	const s = v.subject;
	const pre = v.prefix;
	const stem = v.separable ? v.finite : v.finite.slice(pre.length);
	const whole = v.separable ? `${pre}${v.finite}` : v.finite;
	switch (kind) {
		case 'present':
			return v.separable
				? [
						`${join(S, stem, v.middle, pre)}.`,
						`${join(S, whole, v.middle)}.`,
						`${join(S, stem, pre, v.middle)}.`
					]
				: [
						`${join(S, whole, v.middle)}.`,
						`${join(S, stem, v.middle, pre)}.`,
						`${join(S, stem, pre, v.middle)}.`
					];
		case 'subordinate':
			return [
				`${join(v.lead, s, v.middle, whole)}.`,
				`${join(v.lead, s, v.middle, stem, pre)}.`,
				`${join(v.lead, s, whole, v.middle)}.`
			];
		case 'perfect': {
			const after = v.participle.slice(pre.length);
			const bare = after.startsWith('ge') ? after.slice(2) : after;
			const wrong = v.separable
				? [`ge${pre}${bare}`, `${pre}${bare}`]
				: [`ge${v.participle}`, `${pre}ge${after}`];
			return [v.participle, ...wrong].map((p) => `${join(S, v.aux, v.pastMiddle, p)}.`) as [
				string,
				string,
				string
			];
		}
	}
}

/** separableItems: every verb's three sentence kinds, the studied verbs (by their infinitive) first. */
export function separableItems(
	verbs: readonly GermanVerb[],
	studied: readonly string[]
): DrillItem<SeparableItemData>[] {
	const rank = new Map(studied.map((w, i) => [w, i]));
	const ordered = verbs
		.map((v, i) => ({ v, i, r: rank.get(v.verb) ?? Infinity }))
		.sort((a, b) => a.r - b.r || a.i - b.i)
		.map((x) => x.v);
	const out: DrillItem<SeparableItemData>[] = [];
	for (let pass = 0; pass < SENTENCE_KINDS.length; pass++) {
		ordered.forEach((v, i) => {
			const kind = SENTENCE_KINDS[(i + pass) % SENTENCE_KINDS.length];
			const [answer, ...wrong] = sentencesOf(v, kind);
			const key = `${v.verb}:${kind}`;
			const choices = [...new Set([answer, ...wrong])];
			if (choices.length < 3) return;
			out.push({
				key,
				data: {
					verb: v.verb,
					separable: v.separable,
					kind,
					en: v.en,
					hr: v.hr,
					answer,
					choices: stableOrder(choices, key)
				}
			});
		});
	}
	return out;
}

/** isRight: the sentence picked is the right one. */
export const isRight = (data: SeparableItemData, picked: string): boolean => picked === data.answer;
