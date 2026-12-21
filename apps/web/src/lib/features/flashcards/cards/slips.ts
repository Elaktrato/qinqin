// The other words a Portuguese typed answer could hit (#735, docs/contracts/cards/typed-answers.json `others`;
// Portuguese plan ruling 8.6: "the minimal-pair check reads the installed dictionary's headwords"), with the curated
// minimal pairs (minimalPairs.ts) the headwords cannot show yet. A slip of the marks
// is right with a correction only when the answer has no other word that differs from it only in its marks (avô and
// avó), and a spelling from before 1990 only when it is not itself a word (facto is not fato). The card asks the
// dictionary once when it opens: GET /api/search, or the kept dictionaries when the server cannot be reached. Words
// the dictionary marks as a Brazilian or a pre-1990 spelling of a word (the `variety` attr, plan §4) are that word, not
// another one. Inflected forms join them (#741): the server's form index names the forms that differ from the answer
// only in their marks and whose word is frequent enough to be meant (GET /api/lemma-forms/others: pratica for prática,
// not numero for número); offline there is no form index and that part is left out. Any other language asks nothing.

import { api } from '#lib/api/client.ts';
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

/**
 * The server's form index for a typed answer (GET /api/lemma-forms/others): the forms that count as another word, and
 * whether q itself is a form.
 */
export type SlipForms = (lang: string, q: string) => Promise<{ others: string[]; known: boolean }>;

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
 * its correction shown). `forms` adds the inflected forms the server's form index names (none when left out).
 */
export async function slipOthers(
	language: string,
	answer: string,
	entryId: number,
	search: SlipSearch,
	forms: SlipForms = async () => ({ others: [], known: false })
): Promise<Set<string>> {
	const out = new Set<string>();
	if (!folds(language, 'diacritics') && !folds(language, 'ao1990')) return out;
	const key = (s: string) => formFold(language, s) || s.toLowerCase();
	const answerSpelling = goLower(answer);
	const ask = async (q: string, hits: (written: string) => boolean) => {
		try {
			for (const h of await search(language, q)) {
				// A Brazilian or older spelling of the answer itself is the same word; of another word, another word.
				const variant = SPELLING_VARIETIES.has(h.attrs?.variety ?? '');
				if (
					h.id === entryId ||
					(variant && goLower(h.attrs?.spelling ?? answer) === answerSpelling) ||
					!hits(h.written)
				)
					continue;
				out.add(answerKey(h.written, language));
			}
		} catch {
			// No answer: this part stays unknown.
		}
	};
	// The curated pairs first: most are inflected forms the dictionary's headwords do not show (está, têm).
	for (const partner of pairPartners(language, answerKey(answer, language))) out.add(answerKey(partner, language));
	const own = key(answer);
	const inflected = async () => {
		try {
			for (const f of (await forms(language, answer)).others) out.add(answerKey(f, language));
		} catch {
			// No answer (offline): the forms stay unknown.
		}
	};
	// The answer written as one word, when it has a hyphen or a space (pedi-a: pedia), is another word when the
	// dictionary or the form index knows it: then the slip of the hyphens is not accepted.
	const joined = answer.replace(/[-\s]+/gu, '');
	const asOneWord = async () => {
		if (joined === answer || joined === '') return;
		try {
			if ((await forms(language, joined)).known) out.add(answerKey(joined, language));
		} catch {
			// No answer: this part stays unknown.
		}
		await ask(joined, (written) => goLower(written) === goLower(joined));
	};
	await Promise.all([
		inflected(),
		asOneWord(),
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

/**
 * cardSlipForms: the card's ask for the inflected forms of slipOthers, GET /api/lemma-forms/others (no offline copy: a
 * failed request leaves them out). Outside an app (a test) it finds nothing.
 */
export function cardSlipForms(): SlipForms {
	const session = existingApp()?.session;
	if (session === undefined || session === null) return async () => ({ others: [], known: false });
	return async (lang, q) => {
		const params = new URLSearchParams({ lang, q });
		return api<{ others: string[]; known: boolean }, 'GET /api/lemma-forms/others'>(
			`/api/lemma-forms/others?${params.toString()}`
		);
	};
}
