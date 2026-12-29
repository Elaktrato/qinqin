// Wires the deck grants of defaults (#314, runner.ts) to a session: the level decks through the installed schemes
// and the add-to-deck plan, the Starter set through its own copy. Runs once per session after the workspaces load.

import { defaultDeckDone, pendingDefaultDecks } from '#lib/api/defaults.ts';
import { getSchemeEntries, getSchemes } from '#lib/api/schemes.ts';
import { starterSets } from '#lib/api/starter.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import { addDeckFromOverview } from '#lib/features/flashcards/decks/addDeckFromOverview.ts';
import { addStarterSet } from '#lib/features/flashcards/decks/starterSet.ts';
import { levelDecks, levelItems, ownedLevelDeckId } from '#lib/features/flashcards/decks/systemDecks.ts';
import { DeckUnavailable, runDefaultDecks } from './runner';

/**
 * Copies the default decks still pending for the session's workspaces (#314); answers how many it copied and never
 * throws.
 */
export function copyDefaultDecks(session: Session): Promise<number> {
	return runDefaultDecks({
		list: pendingDefaultDecks,
		done: defaultDeckDone,
		workspaces: () => session.workspaces.list,
		alive: () => session.alive,
		async addLevel(workspaceId, language, wanted) {
			const deck = levelDecks(await getSchemes(session.caches.schemeList), language).find(
				(d) => d.packId === wanted.packId && d.level === wanted.level
			);
			if (deck === undefined) throw new DeckUnavailable();
			const items = levelItems(deck, await getSchemeEntries(deck.schemeId, deck.level, deck.unit));
			if (items.length === 0) throw new DeckUnavailable();
			await addDeckFromOverview(session.study, {
				workspaceId,
				items: items.map((entry) => ({
					entryId: entry.id,
					written: entry.written,
					...(deck.unit === 'character' ? { entryKind: 'character' as const } : {})
				})),
				target: {
					id: ownedLevelDeckId(deck.packId, deck.level),
					name: `${deck.schemeName} · ${deck.level}`,
					source: { type: 'level', packId: deck.packId, level: deck.level }
				}
			});
		},
		async addStarter(workspaceId, language) {
			const set = (await starterSets()).find((s) => s.language === language);
			if (set === undefined) throw new DeckUnavailable();
			const result = await addStarterSet(session, workspaceId, set.id);
			if (result.empty) throw new DeckUnavailable();
		}
	});
}
