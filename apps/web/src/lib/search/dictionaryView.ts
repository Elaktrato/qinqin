// The Dictionary's search rules (#361, design §12): results split into Words and Characters; a pinyin word query
// (`guxiang`) shows words only; a single syllable (`gu`, `gu3`) groups by tone and shows a character strip — your own
// characters first, by mastery, then the most common (the server's order); a query that is one character (a radical
// or another part) shows the Characters section, which the page fills with the characters built with it. Pure.

import { primaryLanguage } from '#lib/languages/primary.ts';
import { shortScheme } from '#lib/entry/badgeText.ts';
import type { SearchHit } from '#lib/api/types.ts';
import type { Tone } from '#lib/exercises/tones.ts';
import { isHan } from '#lib/exercises/writing.ts';
import { t } from '#lib/i18n/index.ts';
import { formatNumber } from '#lib/i18n/format.ts';
import type { TagItem } from '#lib/ui/tags.ts';
import { readingSyllables, readPinyinQuery, type QuerySyllable } from './pinyinQuery';

export type DictionaryTab = 'all' | 'words' | 'characters' | 'notes';
export const DICTIONARY_TABS: readonly DictionaryTab[] = ['all', 'words', 'characters', 'notes'];

export type QueryShape =
	| { kind: 'syllable'; syllables: [QuerySyllable] }
	| { kind: 'pinyinWord'; syllables: QuerySyllable[] }
	| { kind: 'character'; char: string }
	| { kind: 'other' };

/** queryShape: what the query is. Pinyin is read for Chinese only; one Han character in any language. */
export function queryShape(query: string, language: string): QueryShape {
	const q = query.trim();
	const glyphs = [...q];
	if (glyphs.length === 1 && isHan(q)) return { kind: 'character', char: q };
	if (primaryLanguage(language) === 'zh') {
		const read = readPinyinQuery(q);
		if (read !== null && read.length === 1) return { kind: 'syllable', syllables: [read[0]] };
		if (read !== null && read.length > 1) return { kind: 'pinyinWord', syllables: read };
	}
	return { kind: 'other' };
}

/**
 * fetchQuery: what the page asks the dictionary for. A single syllable with a tone is asked without it (`yi4` as `yi`;
 * `A` and `lv` stay as typed): the
 * view groups every tone of it and narrows to the query's tone itself, and a toned search ranks that tone's readings
 * first, which for a common syllable (yì has over 100 entries) would fill the hits and leave no other tone to pick.
 */
export function fetchQuery(query: string, language: string): string {
	const shape = queryShape(query, language);
	return shape.kind === 'syllable' && shape.syllables[0].tone !== null ? shape.syllables[0].plain : query;
}

export interface DictionaryView {
	/** 'syllable' groups by tone; 'character' adds the characters built with `partOf`; 'pinyin' is words only. */
	mode: 'syllable' | 'pinyin' | 'character' | 'plain';
	words: SearchHit[];
	/** The Characters section (all of them in the Characters tab; in syllable mode the strip's characters). */
	characters: SearchHit[];
	/** The syllable's character strip, yours first. */
	strip: SearchHit[];
	/** The tones the syllable's results have, in order. */
	tones: Tone[];
	/** The chosen tone (null: every tone). */
	tone: Tone | null;
	showWords: boolean;
	showCharacters: boolean;
	/** The character whose built-with characters the Characters section adds. */
	partOf: string | null;
}

export interface ViewOptions {
	tab: DictionaryTab;
	/** The tone chosen on the page: 0 every tone, null the query's own. */
	tone: Tone | 0 | null;
	/** The person's 0–100 mastery of a hit (0: not studied). */
	mastery: (hit: SearchHit) => number;
}

function pinyinOf(hit: SearchHit): QuerySyllable[] {
	const reading = hit.readings.find((r) => r.type === 'pinyin');
	return reading ? readingSyllables(reading.value) : [];
}

/** stripOrder: the characters you study first (higher mastery first), then the rest in the given order. */
export function stripOrder(chars: readonly SearchHit[], mastery: (hit: SearchHit) => number): SearchHit[] {
	const scored = chars.map((hit, i) => ({ hit, i, score: mastery(hit) }));
	const yours = scored.filter((x) => x.score > 0).sort((a, b) => b.score - a.score || a.i - b.i);
	return [...yours, ...scored.filter((x) => !(x.score > 0))].map((x) => x.hit);
}

function byKind(hits: readonly SearchHit[]): { words: SearchHit[]; characters: SearchHit[] } {
	return {
		words: hits.filter((h) => h.kind !== 'character'),
		characters: hits.filter((h) => h.kind === 'character')
	};
}

/** dictionaryView: the sections of one search answer for the query's shape and the page's tab and tone. */
export function dictionaryView(hits: readonly SearchHit[], shape: QueryShape, opts: ViewOptions): DictionaryView {
	const showWords = opts.tab === 'all' || opts.tab === 'words';
	const showChars = opts.tab === 'all' || opts.tab === 'characters';
	const plain = (): DictionaryView => ({
		mode: 'plain',
		...byKind(hits),
		strip: [],
		tones: [],
		tone: null,
		showWords,
		showCharacters: showChars,
		partOf: null
	});

	if (shape.kind === 'syllable') {
		const want = shape.syllables[0];
		const matching = hits
			.map((hit) => ({ hit, first: pinyinOf(hit)[0] }))
			.filter((x) => x.first !== undefined && x.first.plain === want.plain);
		if (matching.length === 0) return plain();
		const tones = [...new Set(matching.map((x) => x.first.tone as Tone))].sort();
		const tone = opts.tone === 0 ? null : (opts.tone ?? want.tone);
		const kept = matching.filter((x) => tone === null || x.first.tone === tone).map((x) => x.hit);
		const { words, characters } = byKind(kept);
		const strip = stripOrder(
			characters.filter((h) => pinyinOf(h).length === 1),
			opts.mastery
		);
		return {
			mode: 'syllable',
			words,
			characters: strip,
			strip,
			tones,
			tone,
			showWords,
			showCharacters: showChars,
			partOf: null
		};
	}

	if (shape.kind === 'pinyinWord') {
		const words = byKind(hits).words;
		const toned = shape.syllables.some((s) => s.tone !== null);
		const fits = (hit: SearchHit): boolean => {
			const read = pinyinOf(hit);
			return (
				read.length === shape.syllables.length &&
				shape.syllables.every(
					(s, i) => read[i].plain === s.plain && (s.tone === null || read[i].tone === s.tone)
				)
			);
		};
		const narrowed = toned ? words.filter(fits) : words;
		return {
			mode: 'pinyin',
			words: narrowed.length > 0 ? narrowed : words,
			characters: [],
			strip: [],
			tones: [],
			tone: null,
			showWords: opts.tab !== 'characters',
			showCharacters: false,
			partOf: null
		};
	}

	if (shape.kind === 'character') return { ...plain(), mode: 'character', partOf: shape.char };
	return plain();
}

/** What the page knows about a hit beyond the search answer (each part optional). */
export interface HitExtras {
	/** Frequency rank (1 = most common). */
	rank?: number | null;
	/** How many of your decks hold it. */
	decks?: number;
	/** You have a note on it. */
	note?: boolean;
}

/** hitTags: a result's tags for the library TagList (level, frequency, your decks and note; TagList orders them). */
export function hitTags(hit: SearchHit, extras: HitExtras): TagItem[] {
	const tags: TagItem[] = [];
	for (const level of hit.levels ?? []) {
		const label = [shortScheme(level.scheme), level.level].filter(Boolean).join(' ');
		if (label) tags.push({ kind: 'level', label });
	}
	if (typeof extras.rank === 'number' && extras.rank > 0)
		tags.push({ kind: 'frequency', label: `#${formatNumber(extras.rank)}` });
	if ((extras.decks ?? 0) > 0)
		tags.push({ kind: 'own', label: t('search.tags.inDecks', { count: extras.decks ?? 0 }) });
	if (extras.note) tags.push({ kind: 'own', label: t('search.tags.note') });
	return tags;
}

export interface BuiltWithChar {
	id: number;
	glyph: string;
	reading?: string;
}

/**
 * builtWith: the characters of the universe whose parts (the components packs, #71) hold `part`, in the universe's
 * order, at most `cap`, with how many there are in all. The part itself is left out.
 */
export function builtWith(
	part: string,
	components: Readonly<Record<string, readonly string[]>>,
	universe: readonly { i: number; c: string; r?: string }[],
	cap: number
): { chars: BuiltWithChar[]; total: number } {
	const chars: BuiltWithChar[] = [];
	let total = 0;
	for (const row of universe) {
		if (row.c === part || !(components[row.c] ?? []).includes(part)) continue;
		total += 1;
		if (chars.length < cap)
			chars.push(row.r ? { id: row.i, glyph: row.c, reading: row.r } : { id: row.i, glyph: row.c });
	}
	return { chars, total };
}
