// The reverse card's pure logic: meaning in, word out. The front shows
// the first shown sense's glosses (never the written form), the back reuses
// buildVocabFaces.

import type { Entry } from '#lib/api/types.ts';
import { shownGlosses, unitsOf } from '#lib/entry/entrySenses.ts';
import { answerKey } from '#lib/exercises/cloze.ts';
import { typedSlip, type Slip } from '#lib/languages/typedSpelling.ts';
import { profileOf } from '#lib/languages/profiles.ts';
import { nounArticles } from '#lib/aids/genders.ts';
import type { ReviewGrade } from '#lib/studycore/types.ts';
import { cardSenses, shownGlossesLang, type CardDictionaries } from './cardView';

export interface ReverseFront {
	/** Parts of speech of the first sense group. */
	pos: string[];
	/** Up to three glosses. */
	glosses: string[];
	/** The language of their dictionaries' meanings (their `lang`); absent when unknown or mixed. */
	lang?: string;
}

const MAX_GLOSSES = 3;

/**
 * The first display unit's pos and glosses (the sense display rule,
 * docs/contracts/senses: never a folded vulgar or derogatory gloss; only the
 * card's pinned reading's when it has one), from the first dictionary of the
 * person's order that the card shows (`dicts`, #503); without sense groups,
 * the flat senses' shown glosses.
 */
export function buildReverseFront(entry: Entry, pinned?: string, dicts?: CardDictionaries): ReverseFront {
	const units = unitsOf(cardSenses(entry, dicts, pinned), pinned);
	// The glosses' `lang` only when every dictionary they come from shares one meaning language.
	const withLang = (front: ReverseFront, shown: typeof units): ReverseFront => {
		const lang = shownGlossesLang(shown, MAX_GLOSSES, dicts);
		return lang === undefined ? front : { ...front, lang };
	};
	if (entry.senseGroups === undefined || entry.senseGroups.length === 0) {
		return withLang({ pos: [], glosses: shownGlosses(units, MAX_GLOSSES) }, units);
	}
	const first = units[0];
	if (first === undefined) return { pos: [], glosses: [] };
	return withLang({ pos: [...first.of.pos], glosses: first.glosses.slice(0, MAX_GLOSSES) }, [
		{ ...first, folded: false }
	]);
}

/**
 * The accepted typed answers (answerKey in the entry's language: in German ae oe ue ss for ä ö ü ß, in Russian no
 * stress marks and е for ё): written, forms and variants; in a language whose gender aid is the article (German) a
 * noun also with its article (`das Haus`), so the gender can be typed, and only the right article is accepted: of the
 * card's pinned article line when it has one (`pinned`, Gehalt the salary: das), else of each of the noun's lines.
 */
export function acceptedReverseAnswers(
	entry: Pick<Entry, 'written' | 'forms' | 'variants'> & Partial<Pick<Entry, 'language' | 'readings'>>,
	pinned?: string
): Set<string> {
	const written = [
		entry.written,
		...(entry.forms ?? []).map((f) => f.text),
		...(entry.variants ?? []).map((v) => v.written)
	];
	const articles =
		profileOf(entry.language ?? '').genderAid === 'article' ? nounArticles(entry.readings ?? [], pinned) : [];
	const all = [...written, ...articles.flatMap((article) => written.map((w) => `${article} ${w}`))]
		.map((text) => answerKey(text, entry.language))
		.filter((text) => text !== '');
	return new Set(all);
}

/**
 * reverseSlip: what a typed answer graded right as a slip had wrong (#745: the card says so): its marks, an older
 * spelling or its hyphens (typedSlip), or null when it is exact, wrong or empty.
 */
export function reverseSlip(result: {
	typed: string;
	accepted: ReadonlySet<string>;
	language?: string | null;
	others?: ReadonlySet<string>;
}): Slip | null {
	const typed = answerKey(result.typed, result.language);
	if (typed === '' || result.accepted.has(typed)) return null;
	for (const answer of result.accepted) {
		const slip = typedSlip(typed, answer, result.language, result.others);
		if (slip !== null) return slip;
	}
	return null;
}

/**
 * suggestReverseGrade: the grade a typed answer suggests. Nothing typed: no suggestion (self-grade). Accepted, or in Portuguese an accepted answer with a slip of its marks or
 * spelled as before 1990 (typedSlip; `others`: the dictionary's other words such a slip could hit, slips.ts): Good.
 * Not accepted: Again. Never Easy. A hint lowers it afterwards (hints.ts `lowerForHints`).
 */
export function suggestReverseGrade(result: {
	typed: string;
	accepted: ReadonlySet<string>;
	language?: string | null;
	others?: ReadonlySet<string>;
}): ReviewGrade | null {
	const typed = answerKey(result.typed, result.language);
	if (typed === '') return null;
	if (result.accepted.has(typed)) return 3;
	for (const answer of result.accepted)
		if (typedSlip(typed, answer, result.language, result.others) !== null) return 3;
	return 1;
}
