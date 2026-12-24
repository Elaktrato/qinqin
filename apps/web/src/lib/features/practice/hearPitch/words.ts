// The words of the hear-the-pitch drill (contract 211, drill id `hear-pitch`): Japanese words with a known pitch
// accent, sorted by the kind of their first accent (heiban, atamadaka, nakadaka, odaka; docs/contracts/pitch/
// patterns.json). The learner's deck words first, then the installed word list read through the server, level by
// level (JLPT N5 first), until every kind has PITCH_WORDS. The pitch comes with the bases (POST /api/entries/bases with
// "with": ["pitch"]). Nothing is bundled.

import { primaryLanguage } from '#lib/languages/primary.ts';
import { getEntriesPitch, getPitchPacks, type EntryWithPitch } from '#lib/api/pitch.ts';
import { getSchemeEntries, getSchemes } from '#lib/api/schemes.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import type { PitchKind } from '#lib/pitch/pitch.ts';
import type { DrillAnswer } from '#lib/studycore/drills.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import { wordScheme } from '../tonePairs/words';
import type { DrillItem } from '../types';

export const HEAR_PITCH_DRILL = 'hear-pitch';

/** The kinds, in the order the drill introduces them (its items). */
export const PITCH_KINDS: readonly PitchKind[] = ['heiban', 'atamadaka', 'nakadaka', 'odaka'];

/** The words a kind keeps from the level list (deck words always count, up to MAX_DECK_WORDS). */
export const PITCH_WORDS = 12;
export const MAX_DECK_WORDS = 50;
/** The deck entries asked about (the newest cards' entries). */
export const MAX_DECK_ENTRIES = 500;
/** The most levels read (the lowest first). */
export const MAX_LEVELS = 2;
/** The mora counts asked: one mora has too few patterns to choose from, long words too many. */
export const MIN_MORAE = 2;
export const MAX_MORAE = 6;

/** One word the drill plays. */
export interface PitchWord {
	entryId: number;
	written: string;
	language: string;
	/** The kana reading whose pitch is asked. */
	reading: string;
	morae: string[];
	/** The downsteps the pitch pack gives the reading (any of them is right), the first decides the kind. */
	downsteps: number[];
	kind: PitchKind;
	/** The pack the pitch comes from (credited with its licence when the answer shows the line). */
	source: { packId: string; name: string; license: string };
	/** What a voice speaks: the written form (the entry has one kana reading). */
	speak: string;
	fromDeck: boolean;
}

/** What an item of the drill carries: its words and the one this question asks. */
export interface PitchItemData {
	words: PitchWord[];
	/** The index of the word asked (the kind's answers so far, modulo its words). */
	next: number;
}

export type PitchWords = Map<PitchKind, PitchWord[]>;

/** wordOf: the drill's word of an entry, or null without a usable pitch (none, too few or too many morae). */
export function wordOf(row: EntryWithPitch, fromDeck: boolean): PitchWord | null {
	const { base, pitch } = row;
	// One kana reading only: a recording names no reading, so another one could be played than the one graded.
	if (base.readings.filter((r) => r.type === 'kana').length !== 1) return null;
	const first = pitch.find((r) => r.accents.length > 0);
	if (first === undefined) return null;
	const n = first.morae.length;
	if (n < MIN_MORAE || n > MAX_MORAE) return null;
	return {
		entryId: base.id,
		written: base.written,
		language: base.language,
		reading: first.reading,
		morae: first.morae,
		downsteps: [...new Set(first.accents.map((a) => a.downstep))],
		kind: first.accents[0].kind,
		source: first.source,
		speak: base.written,
		fromDeck
	};
}

/**
 * addWords sorts entries into their kinds, in the given order, each entry once: deck words up to MAX_DECK_WORDS a
 * kind, level words until a kind has PITCH_WORDS.
 */
export function addWords(into: PitchWords, rows: readonly EntryWithPitch[], fromDeck: boolean): PitchWords {
	const seen = new Set([...into.values()].flat().map((w) => w.entryId));
	for (const row of rows) {
		if (seen.has(row.base.id)) continue;
		const word = wordOf(row, fromDeck);
		if (word === null) continue;
		const list = into.get(word.kind) ?? [];
		if (list.length >= (fromDeck ? MAX_DECK_WORDS : PITCH_WORDS)) continue;
		list.push(word);
		into.set(word.kind, list);
		seen.add(row.base.id);
	}
	return into;
}

/** full: every kind has PITCH_WORDS words. */
export function full(words: PitchWords): boolean {
	return PITCH_KINDS.every((kind) => (words.get(kind)?.length ?? 0) >= PITCH_WORDS);
}

/** deckEntryIds: the entries of the workspace's cards, the newest card first, each once, at most MAX_DECK_ENTRIES. */
export function deckEntryIds(cards: readonly StudyCard[]): number[] {
	const sorted = [...cards].sort((a, b) => (a.createdAt > b.createdAt ? -1 : a.createdAt < b.createdAt ? 1 : 0));
	const ids: number[] = [];
	const seen = new Set<number>();
	for (const card of sorted) {
		if (seen.has(card.entryId)) continue;
		seen.add(card.entryId);
		ids.push(card.entryId);
		if (ids.length === MAX_DECK_ENTRIES) break;
	}
	return ids;
}

/**
 * levelWords: the level list's words of a language by kind, the lowest levels first, at most MAX_LEVELS levels and only
 * until every kind is full; kept for the session (a failure is not kept: the drill then has the deck words).
 */
export function levelWords(session: Session, language: string): Promise<PitchWords> {
	const cache = session.caches.hearPitchWords;
	const hit = cache.get(language);
	if (hit !== undefined) return hit;
	const loading = (async () => {
		const scheme = wordScheme(await getSchemes(session.caches.schemeList), language);
		const words: PitchWords = new Map();
		if (scheme === null) return words;
		const levels = [...scheme.levels].sort((a, b) => a.ord - b.ord || a.id - b.id).slice(0, MAX_LEVELS);
		for (const level of levels) {
			const entries = await getSchemeEntries(scheme.id, level.name);
			addWords(words, await getEntriesPitch(entries.map((e) => e.id)), false);
			if (full(words)) break;
		}
		return words;
	})();
	cache.set(language, loading);
	loading.catch(() => {
		if (cache.get(language) === loading) cache.delete(language);
	});
	return loading;
}

/**
 * deckWords: the words of the workspace's cards by kind, the newest first. An entry's answer is kept for the session
 * (record 0009), so a Practice visit asks only about the cards added since.
 */
export async function deckWords(session: Session, cards: readonly StudyCard[]): Promise<PitchWords> {
	const known = session.caches.hearPitchEntries;
	const ids = deckEntryIds(cards);
	const missing = ids.filter((id) => !known.has(id));
	if (missing.length > 0) {
		const rows = await getEntriesPitch(missing);
		for (const id of missing) known.set(id, null);
		for (const row of rows) known.set(row.base.id, row);
	}
	const rows = ids.map((id) => known.get(id)).filter((r): r is EntryWithPitch => r !== null && r !== undefined);
	return addWords(new Map(), rows, true);
}

/** pitchItems: the candidate items, in kind order, each kind with words: deck words first, then level words. */
export function pitchItems(
	deck: PitchWords,
	level: PitchWords,
	answers: readonly DrillAnswer[]
): DrillItem<PitchItemData>[] {
	const count = new Map<string, number>();
	for (const a of answers) if (a.drill === HEAR_PITCH_DRILL) count.set(a.item, (count.get(a.item) ?? 0) + 1);
	const out: DrillItem<PitchItemData>[] = [];
	for (const kind of PITCH_KINDS) {
		const words = [...(deck.get(kind) ?? [])];
		const ids = new Set(words.map((w) => w.entryId));
		for (const w of level.get(kind) ?? []) if (!ids.has(w.entryId)) words.push(w);
		if (words.length === 0) continue;
		out.push({ key: kind, data: { words, next: (count.get(kind) ?? 0) % words.length } });
	}
	return out;
}

/**
 * loadPitchItems: the drill's items for a workspace (its cards' words, then the level list's); none, and no word
 * asked about, while the server has no pitch pack of the language (a failed list is not taken for none).
 */
export async function loadPitchItems(
	session: Session,
	language: string,
	cards: readonly StudyCard[],
	answers: readonly DrillAnswer[]
): Promise<DrillItem<PitchItemData>[]> {
	const primary = primaryLanguage(language);
	const packs = await getPitchPacks().catch(() => null);
	if (packs !== null && !packs.some((p) => p.language === primary)) return [];
	const [deck, level] = await Promise.all([
		deckWords(session, cards).catch((): PitchWords => new Map()),
		levelWords(session, language).catch((): PitchWords => new Map())
	]);
	return pitchItems(deck, level, answers);
}
