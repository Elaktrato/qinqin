// The order of the dictionaries on an entry (#361 reads it; #397 lets the person set it, per workspace): meanings
// are grouped by dictionary in the person's order, each group named. Dictionaries the order does not name follow in
// the server's order; without an order the server's order stays.

import type { Workspace } from '#lib/api/types.ts';

/** The workspace settings key holding the dictionary ids in the person's order (written by #397's settings). */
export const DICTIONARY_ORDER_KEY = 'dictionaryOrder';

/** dictionaryOrder: the ordered dictionary ids of a workspace; only positive integers count, each once. */
export function dictionaryOrder(ws: Workspace | null | undefined): number[] {
	const raw = ws?.settings?.[DICTIONARY_ORDER_KEY];
	if (!Array.isArray(raw)) return [];
	const out: number[] = [];
	for (const id of raw) if (typeof id === 'number' && Number.isInteger(id) && id > 0 && !out.includes(id)) out.push(id);
	return out;
}

/** orderByDictionary: the groups in the order's dictionaries first, the rest after, each part in its given order. */
export function orderByDictionary<T extends { dictionaryId: number }>(groups: readonly T[], order: readonly number[]): T[] {
	if (order.length === 0) return [...groups];
	const rank = (g: T) => {
		const i = order.indexOf(g.dictionaryId);
		return i < 0 ? order.length : i;
	};
	return groups
		.map((g, i) => ({ g, i }))
		.sort((a, b) => rank(a.g) - rank(b.g) || a.i - b.i)
		.map((x) => x.g);
}
