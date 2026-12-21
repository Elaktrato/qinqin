// Theme decks (#726): the decks of the installed deck packs of the workspace language (themes such as numbers,
// family or false friends), listed under Ready-made decks. Like the starter decks they are computed by the server and
// never stored; a copy is an ordinary deck with a deterministic id (ownedThemeDeckId) whose source names the pack and
// the deck. Contract: docs/contracts/deck-packs/README.md.

import { getDeckPackWords, type DeckPack, type DeckPackEntry, type DeckText } from '#lib/api/deckPacks.ts';
import type { Deck } from '#lib/studycore/types.ts';
import type { ThemeDeckCache } from '../../../context/caches';
import { fnv1a32, slugId } from './systemDecks';

export interface ThemeDeck {
	kind: 'theme';
	packId: string;
	packName: string;
	license: string;
	attribution: string;
	deckId: string;
	title: DeckText;
	note: DeckText;
	/** The number of words the pack lists (before the server resolves them). */
	size: number;
}

/** themeDecks: every deck of the packs of `language`, in pack order, then deck order. */
export function themeDecks(packs: readonly DeckPack[], language: string): ThemeDeck[] {
	const code = language.toLowerCase();
	return packs
		.filter((pack) => pack.language.toLowerCase() === code)
		.flatMap((pack) =>
			pack.decks.map((deck) => ({
				kind: 'theme' as const,
				packId: pack.packId,
				packName: pack.name,
				license: pack.license,
				attribution: pack.attribution,
				deckId: deck.id,
				title: deck.title,
				note: deck.note ?? {},
				size: deck.size
			}))
		);
}

/** themeText: a deck's title or note in the interface language, else English ('' when it has none). */
export function themeText(text: DeckText, ui: string): string {
	return text[ui] ?? text.en ?? '';
}

/** The id of the owned copy of a theme deck: `d-thm-<slug(packId)>-<fnv1a32(packId NUL deckId)>`. */
export function ownedThemeDeckId(packId: string, deckId: string): string {
	return `d-thm-${slugId(packId)}-${fnv1a32(`${packId}\u0000${deckId}`)}`;
}

/**
 * The add-to-deck target of a theme deck: its name is "<title> · <pack name>", and its source the level variant
 * naming the pack and the deck's English title ("Copied from ru-decks · Numbers"); no new source variant.
 */
export function themeTarget(
	deck: ThemeDeck,
	ui: string
): { id: string; name: string; source: Extract<Deck['source'], { type: 'level' }> } {
	return {
		id: ownedThemeDeckId(deck.packId, deck.deckId),
		name: `${themeText(deck.title, ui)} · ${deck.packName}`,
		source: { type: 'level', packId: deck.packId, level: deck.title.en ?? deck.deckId }
	};
}

/**
 * loadThemeWords: the words of every deck of a pack (deck id -> words in deck order), loaded once per session; a
 * pack re-install shows after a reload. Failures are not cached.
 */
export function loadThemeWords(cache: ThemeDeckCache, packId: string): Promise<Map<string, DeckPackEntry[]>> {
	let pending = cache.cache.get(packId);
	if (pending === undefined) {
		pending = getDeckPackWords(packId).then(
			(body) => new Map((Array.isArray(body?.decks) ? body.decks : []).map((d) => [d.id, d.entries ?? []]))
		);
		cache.cache.set(packId, pending);
		const mine = pending;
		mine.catch(() => {
			if (cache.cache.get(packId) === mine) cache.cache.delete(packId);
		});
	}
	return pending;
}
