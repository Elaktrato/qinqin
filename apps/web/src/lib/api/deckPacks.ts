// Deck packs (#726): ready-made theme decks a project writes for one language, shown under Ready-made decks beside
// the level and starter decks. GET /api/deck-packs lists them (public, with their credits); GET /api/deck-packs/{id}
// gives every deck's words, resolved against the server's dictionaries (signed in). Contract:
// docs/contracts/deck-packs/README.md.

import { api } from './client';
import type { EntryBase } from './types';

/** A text per interface language; `en` is always there (a deck's note may be empty). */
export type DeckText = Record<string, string>;

/** One deck of a pack as the list gives it: its id, title, note and how many words it lists. */
export interface DeckPackDeck {
	id: string;
	title: DeckText;
	note: DeckText;
	size: number;
}

/** One installed deck pack (GET /api/deck-packs). */
export interface DeckPack {
	packId: string;
	name: string;
	version: string;
	language: string;
	license: string;
	attribution: string;
	notice: string;
	decks: DeckPackDeck[];
}

/** A word of a theme deck: the entry's base fields and its one gloss. */
export interface DeckPackEntry extends EntryBase {
	gloss: string;
}

/** A pack with its decks' words (GET /api/deck-packs/{id}). */
export interface DeckPackWords extends Omit<DeckPack, 'decks'> {
	decks: { id: string; title: DeckText; note: DeckText; entries: DeckPackEntry[] }[];
}

/** getDeckPacks lists the installed deck packs of the language (public). */
export function getDeckPacks(language: string): Promise<{ packs: DeckPack[] }> {
	return api<{ packs: DeckPack[] }, 'GET /api/deck-packs'>(
		`/api/deck-packs?language=${encodeURIComponent(language)}`,
		{
			auth: false
		}
	);
}

/** getDeckPackWords loads every deck of a pack with its words. */
export function getDeckPackWords(packId: string): Promise<DeckPackWords> {
	return api<DeckPackWords, 'GET /api/deck-packs/{id}'>(`/api/deck-packs/${encodeURIComponent(packId)}`);
}
