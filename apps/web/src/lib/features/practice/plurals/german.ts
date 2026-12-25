// German plurals for the plural drill (docs/contracts/drills/README.md, "Grammar drills"): the German nouns of the
// learner's studied cards whose one article line names one plural (der Hund, die Hunde). The choices are the plural
// and the plurals the other German patterns make of the word, in an order of how likely a learner is to make them:
// by gender and ending (a feminine noun first takes -en, -e with or without an umlaut; a masculine or neuter noun in
// -er, -el or -en first stays the same or takes an umlaut), never the noun's own singular unless a pattern makes it
// (der Lehrer, die Lehrer), at most four and at least three, in an order fixed by the item. Nouns of the drill data's
// no-plural list (mass nouns, months) and plural skip list are left out.

import type { EntryBaseRow } from '#lib/api/types.ts';
import { stableOrder } from '../grammarData/drillData';
import type { GermanDrillData, GermanGender } from '../grammarData/german';
import { germanNoun } from '../grammarData/germanNouns';
import type { DrillItem } from '../types';
import type { PluralItemData } from './items';

const MIN_CHOICES = 3;
const MAX_CHOICES = 4;
const UMLAUT: Readonly<Record<string, string>> = {
	a: 'ä',
	o: 'ö',
	u: 'ü',
	au: 'äu',
	aa: 'ä',
	A: 'Ä',
	O: 'Ö',
	U: 'Ü',
	Au: 'Äu'
};

/**
 * umlauted: the word with an umlaut on its stem vowel, the last vowel before a consonant once an unstressed -e, -er,
 * -el or -en is set aside (Hund: Hünd, Haus: Häus, Bahnhof: Bahnhöf, Garten: Gärten), or null when that vowel takes
 * none (Tisch, Lehrer) or the stem ends in its vowel (Auto, Frau).
 */
export function umlauted(word: string): string | null {
	const suffix = /e[rln]?$/u.exec(word)?.[0] ?? '';
	const stem = word.slice(0, word.length - suffix.length);
	const last = [...stem.matchAll(/[aeiouäöüyAEIOUÄÖÜY]+/gu)].at(-1);
	if (last === undefined || last.index + last[0].length === stem.length) return null;
	const vowel = UMLAUT[last[0]];
	if (vowel === undefined) return null;
	return `${stem.slice(0, last.index)}${vowel}${stem.slice(last.index + last[0].length)}${suffix}`;
}

/** The plurals a learner may make of a German noun, most likely first. */
export function germanPluralCandidates(word: string, gender: GermanGender): string[] {
	const u = umlauted(word);
	const endsE = word.endsWith('e');
	const weakEnding = /(?:er|el|en|chen|lein)$/u.test(word);
	const en = /en$/u.test(word) ? null : endsE || /(?:er|el)$/u.test(word) ? `${word}n` : `${word}en`;
	const e = endsE || weakEnding ? null : `${word}e`;
	const ue = u === null || endsE ? null : `${u}e`;
	const er = endsE ? null : `${word}er`;
	const uer = u === null || endsE ? null : `${u}er`;
	const s = `${word}s`;
	const inn = word.endsWith('in') && gender === 'f' ? `${word}nen` : null;
	let order: (string | null)[];
	if (gender === 'f') order = [inn, en, ue, e, s, word];
	else if (weakEnding) order = [word, u, en, s, e];
	else if (endsE) order = [en, s, word];
	else if (gender === 'm') order = [e, ue, en, uer, er, s];
	else order = [e, uer, er, s, en, ue];
	return [...new Set(order.filter((c): c is string => c !== null && c !== ''))];
}

/** germanPluralItems: the German nouns of `ids` (in that order) with one plural, with their choices. */
export function germanPluralItems(
	ids: readonly number[],
	bases: ReadonlyMap<number, EntryBaseRow>,
	data: Pick<GermanDrillData, 'noPlural' | 'pluralSkip' | 'pluralOnly'>
): DrillItem<PluralItemData>[] {
	const out: DrillItem<PluralItemData>[] = [];
	for (const id of ids) {
		const base = bases.get(id);
		const noun = base === undefined ? null : germanNoun(base);
		if (base === undefined || noun === null || noun.plural === '') continue;
		if (data.noPlural.has(noun.written) || data.pluralSkip.has(noun.written) || data.pluralOnly.has(noun.written))
			continue;
		// The table's other plurals (die Staaten, die Stäte) are never offered as wrong.
		const own = new Set((noun.table?.plural.nominative ?? []).map((c) => c.replace(/^die\s+/u, '')));
		// Without a table a second plural is unknown, so the commonest doubles are not offered: -s after a vowel (die
		// Pizzen, die Pizzas) and -e or umlaut + -e beside an -s plural (die Schals, die Schale). Other doubles (die
		// Wörter, die Worte; die Onkel, die Onkels) are in the plural skip list.
		const doubtful = (c: string): boolean =>
			noun.table === null &&
			((/[aiou]$/u.test(noun.written) && c === `${noun.written}s`) ||
				(noun.plural.endsWith('s') && c.endsWith('e')));
		const choices = [noun.plural];
		for (const c of germanPluralCandidates(noun.written, noun.gender)) {
			if (choices.length >= MAX_CHOICES) break;
			if (choices.includes(c) || own.has(c) || doubtful(c)) continue;
			choices.push(c);
		}
		if (choices.length < MIN_CHOICES) continue;
		const key = String(id);
		out.push({
			key,
			data: {
				written: noun.written,
				gender: noun.gender,
				language: 'de',
				gloss: base.glosses?.[0] ?? '',
				article: noun.article,
				pluralArticle: 'die',
				answer: noun.plural,
				choices: stableOrder(choices, key)
			}
		});
	}
	return out;
}
