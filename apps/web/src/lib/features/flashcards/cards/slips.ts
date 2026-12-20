// The other words a Portuguese typed answer could hit (#735, docs/contracts/cards/typed-answers.json `others`;
// Portuguese plan ruling 8.6: "the minimal-pair check reads the installed dictionary's headwords"), with the curated
// minimal pairs (minimalPairs.ts) the headwords cannot show yet. A slip of the marks
// is right with a correction only when the answer has no other word that differs from it only in its marks (avô and
// avó), and a spelling from before 1990 only when it is not itself a word (facto is not fato). The card asks the
// dictionary once when it opens: GET /api/search, or the kept dictionaries when the server cannot be reached. Words
// the dictionary marks as a Brazilian or a pre-1990 spelling of a word (the `variety` attr, plan §4) are that word, not
// another one. Any other language asks nothing.

import { answerKey } from '#lib/exercises/cloze.ts';
import { existingApp } from '#lib/context/context.ts';
import { formFold, goLower, stripDiacritics } from '#lib/languages/diacritics.ts';
import { pairPartners } from '#lib/languages/minimalPairs.ts';
import { folds } from '#lib/languages/profiles.ts';
import { searchOrOffline } from '#lib/offline/fallback.ts';

/** A search of the installed dictionaries: the hits' ids, headwords and attrs. */
export type SlipSearch = (
	lang: string,
	q: string
) => Promise<{ id: number; written: string; attrs?: Record<string, string> }[]>;

/** The most older spellings of an answer asked for. */
const MAX_OLDER = 6;
/** Entries that are spellings of another word (plan §4, `variety`): never another word. */
const SPELLING_VARIETIES = new Set(['BR', 'pre1990']);
const VOWELS = 'aeiou';

/**
 * olderSpellings: the spellings from before 1990 an answer could have had, one silent c or p put back after a vowel and
 * before c, ç or t (ação: acção, apção), at most six; none in a language that does not fold ao1990.
 */
export function olderSpellings(language: string, answer: string): string[] {
	if (!folds(language, 'ao1990')) return [];
	const chars = [...answer];
	const out: string[] = [];
	for (let i = 1; i < chars.length && out.length < MAX_OLDER; i++) {
		const prev = stripDiacritics(goLower(chars[i - 1]));
		if (prev === '' || !VOWELS.includes(prev) || !['c', 'ç', 't'].includes(goLower(chars[i]))) continue;
		for (const letter of ['c', 'p']) {
			if (out.length < MAX_OLDER) out.push([...chars.slice(0, i), letter, ...chars.slice(i)].join(''));
		}
	}
	return out;
}

/**
 * slipOthers: the answer keys of the dictionary's other words (not entry `entryId`) a slip of `answer` could hit: the
 * headwords that differ from it only in their marks, and the headwords spelled like one of its older spellings. Empty
 * in a language without the Portuguese folding; a failed search leaves its part out (the slip is then accepted, with
 * its correction shown).
 */
export async function slipOthers(
	language: string,
	answer: string,
	entryId: number,
	search: SlipSearch
): Promise<Set<string>> {
	const out = new Set<string>();
	if (!folds(language, 'diacritics') && !folds(language, 'ao1990')) return out;
	const key = (s: string) => formFold(language, s) || s.toLowerCase();
	const ask = async (q: string, hits: (written: string) => boolean) => {
		try {
			for (const h of await search(language, q)) {
				if (h.id === entryId || SPELLING_VARIETIES.has(h.attrs?.variety ?? '') || !hits(h.written)) continue;
				out.add(answerKey(h.written, language));
			}
		} catch {
			// No answer: this part stays unknown.
		}
	};
	// The curated pairs first: most are inflected forms the dictionary's headwords do not show (está, têm).
	for (const partner of pairPartners(language, answerKey(answer, language))) out.add(answerKey(partner, language));
	const own = key(answer);
	await Promise.all([
		ask(own, (written) => key(written) === own),
		...olderSpellings(language, answer).map((older) => ask(older, (written) => key(written) === key(older)))
	]);
	return out;
}

/**
 * cardSlipSearch: the card's search for slipOthers, GET /api/search or the kept dictionaries (the session's); call it
 * while the component starts (it reads the app context). Outside an app (a test) it finds nothing.
 */
export function cardSlipSearch(): SlipSearch {
	const session = existingApp()?.session;
	if (session === undefined || session === null) return async () => [];
	return async (lang, q) =>
		(await searchOrOffline(lang, q, {}, (l, text, opts) => session.offlineDictionaries.search(l, text, opts))).hits;
}
