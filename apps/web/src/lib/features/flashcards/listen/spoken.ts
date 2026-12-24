// What hands-free listening says for a word (/flashcards/listen): the word as the listening card speaks it (a German
// noun with its article), its meaning as the card's answer shows it, read in the meaning's own language, and
// optionally one example sentence with its translation. Pure.

import type { Entry, Sentence } from '#lib/api/types.ts';
import { nounArticles } from '#lib/aids/genders.ts';
import { listeningSpeakText } from '../cards/listening';
import type { VocabGlossGroup } from '../cards/cardView';

/** How many meanings are read out: the first ones the card shows. */
export const SPOKEN_GLOSSES = 2;
/** The longest meaning text read out, in code points; a longer one is cut at a word break. */
export const MAX_SPOKEN_MEANING = 120;

/**
 * spokenWord: the word as the voices say it: listeningSpeakText (a Japanese word's kana reading), and a German noun
 * with one article ("der Hund"), so the gender is heard too. A noun of two genders keeps the bare word.
 */
export function spokenWord(
	entry: Pick<Entry, 'written' | 'language'> & { readings: readonly { type: string; value: string }[] },
	pinned?: string
): string {
	const text = listeningSpeakText(entry, pinned);
	if (entry.language !== 'de') return text;
	const articles = nounArticles(entry.readings, pinned);
	return articles.length === 1 ? `${articles[0]} ${text}` : text;
}

/**
 * cleanGloss: a meaning as a voice should read it: without the notes in brackets ("(n) dog [colloquial]" → "dog"),
 * spaces collapsed; empty when only notes were left.
 */
export function cleanGloss(gloss: string): string {
	let text = gloss;
	// Nested notes go from the inside out.
	for (let i = 0; i < 3; i++) text = text.replace(/\([^()]*\)|\[[^[\]]*\]|\{[^{}]*\}|（[^（）]*）/gu, ' ');
	return text
		.replace(/\s+([,;.:!?])/gu, '$1')
		.replace(/\s+/gu, ' ')
		.replace(/^[\s,;:]+|[\s,;:]+$/gu, '');
}

/** cutAtWord: text of at most max code points, cut at the last space or comma before the limit. */
function cutAtWord(text: string, max: number): string {
	const chars = Array.from(text);
	if (chars.length <= max) return text;
	const head = chars.slice(0, max).join('');
	const at = Math.max(head.lastIndexOf(' '), head.lastIndexOf(','));
	return (at > 0 ? head.slice(0, at) : head).replace(/[\s,;:]+$/u, '');
}

/** The meaning read out: its text and the language it is written in (`en` when the dictionary names none). */
export interface SpokenMeaning {
	text: string;
	lang: string;
}

/**
 * spokenMeaning: the first SPOKEN_GLOSSES meanings of the card's first dictionary that has any, cleaned and joined
 * with ", ", in that dictionary's meaning language; null when the card shows no readable meaning.
 */
export function spokenMeaning(groups: readonly VocabGlossGroup[]): SpokenMeaning | null {
	for (const group of groups) {
		const seen = new Set<string>();
		const texts: string[] = [];
		for (const gloss of group.glosses) {
			const text = cleanGloss(gloss.text);
			if (text === '' || seen.has(text.toLowerCase())) continue;
			seen.add(text.toLowerCase());
			texts.push(text);
			if (texts.length === SPOKEN_GLOSSES) break;
		}
		if (texts.length > 0)
			return { text: cutAtWord(texts.join(', '), MAX_SPOKEN_MEANING), lang: group.lang ?? 'en' };
	}
	return null;
}

/** An example sentence as it is read: the sentence in the study language, then its translation when it has one. */
export interface SpokenSentence {
	text: string;
	translation: string;
}

/**
 * spokenSentence: the entry's first example sentence with text, as the entry lists them, with its translation; null
 * when the entry has none.
 */
export function spokenSentence(sentences: readonly Pick<Sentence, 'hanzi' | 'translation'>[]): SpokenSentence | null {
	const first = sentences.find((s) => s.hanzi.trim() !== '');
	if (first === undefined) return null;
	return { text: first.hanzi.trim(), translation: first.translation.trim() };
}
