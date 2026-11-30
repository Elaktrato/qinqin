// Per-deck card type switches: the deck settings row (typed collection
// `deckSettings`, docs/contracts/study/), so the implicit General deck can
// carry one too. Unknown fields are kept verbatim in `extra` so another
// feature's fields (or a newer client's) survive a read-modify-write.

import type { NewOrder } from './newOrder';
import { OPT_IN_KINDS, isForeignKind, type OptInKind } from './types';

export interface DeckSettings {
	deckId: string;
	cardTypes: OptInKind[];
	/** The order of new cards (#75); absent, null or malformed = added. */
	newOrder?: NewOrder | null;
	/** Every field this version does not know, verbatim. */
	extra: Record<string, unknown>;
	/**
	 * The card types a newer client switched on that this version does not know (contract 60): written back
	 * unchanged after the known ones, so switching Reverse here never drops them. Absent = none.
	 */
	keptCardTypes?: string[];
}

/** The known opt-in kinds of a list, in kind order, deduplicated. */
export function cleanCardTypes(list: readonly unknown[]): OptInKind[] {
	return OPT_IN_KINDS.filter((kind) => list.includes(kind));
}

/** The foreign kind tokens of a list (a newer client's kinds, contract 60), once each, in the order given. */
export function foreignKinds(list: readonly unknown[]): string[] {
	const out: string[] = [];
	for (const kind of list) if (isForeignKind(kind) && !out.includes(kind)) out.push(kind);
	return out;
}

/** The opt-in kinds any of the given decks enables. */
export function enabledKinds(
	settings: Readonly<Record<string, DeckSettings>> | undefined,
	deckIds: readonly string[]
): Set<OptInKind> {
	const out = new Set<OptInKind>();
	if (settings === undefined) return out;
	for (const id of deckIds) {
		for (const kind of settings[id]?.cardTypes ?? []) out.add(kind);
	}
	return out;
}
