// The deck grants of defaults (#314, docs/contracts/defaults/): the server says which decks a default gave the
// user (GET /api/account/default-decks); the client copies each with the ordinary add-to-deck plan (level decks and
// the Starter set have deterministic ids, so two devices doing it at once write the same rows) and says it is done.
// A deck that cannot exist on this server (its pack is not installed, the language has no Starter set) is given up
// (done too); any other failure leaves it for the next session. Pure: the session wires the dependencies.

import type { Deck } from './profile';

export interface PendingDeck {
	workspaceId: number;
	key: string;
	deck: Deck;
}

/** Thrown by an add when the deck cannot exist here. */
export class DeckUnavailable extends Error {
	constructor() {
		super('deck unavailable');
	}
}

export interface DeckRunnerDeps {
	list(): Promise<PendingDeck[]>;
	done(workspaceId: number, key: string): Promise<void>;
	/** The workspaces this device knows. */
	workspaces(): readonly { id: number; language: string }[];
	addLevel(workspaceId: number, language: string, deck: { packId: string; level: string }): Promise<void>;
	addStarter(workspaceId: number, language: string): Promise<void>;
	/** False once the session ended: nothing more is done. */
	alive(): boolean;
}

/** runDefaultDecks copies the pending decks, one at a time; answers how many it copied. Never throws. */
export async function runDefaultDecks(deps: DeckRunnerDeps): Promise<number> {
	let pending: PendingDeck[];
	try {
		pending = await deps.list();
	} catch {
		return 0;
	}
	let copied = 0;
	for (const p of pending) {
		if (!deps.alive()) break;
		const ws = deps.workspaces().find((w) => w.id === p.workspaceId);
		if (ws === undefined) continue;
		try {
			if (p.deck.type === 'starter') await deps.addStarter(ws.id, ws.language);
			else await deps.addLevel(ws.id, ws.language, p.deck);
		} catch (err) {
			if (!(err instanceof DeckUnavailable)) continue;
			await deps.done(p.workspaceId, p.key).catch(() => undefined);
			continue;
		}
		if (!deps.alive()) break;
		try {
			await deps.done(p.workspaceId, p.key);
			copied++;
		} catch {
			// Copied; the next session finds nothing new to add and marks it then.
		}
	}
	return copied;
}
