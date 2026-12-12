// The person's own view of their dictionaries (#397; docs/contracts/settings/dictionary-prefs.json), per workspace,
// in the workspace settings: `dictionaryOrder` (ids: which answers first), `dictionaryNames` ({"<id>": name}: a name
// for oneself) and `lookupHiddenDictionaries` (ids left out of the reader popup, hover lookup and cards, still on the
// full entry). Nothing here changes a dictionary for anyone else; the pack's own name stays on Sources and the
// licences. The entry (#361), the reader popup (#362) and the flashcards (#503: every face, in the card's own
// workspace, cardView.ts `cardDictionaries`) read it; Settings → Dictionaries writes it.

import type { Workspace } from '#lib/api/types.ts';

export const DICTIONARY_ORDER_KEY = 'dictionaryOrder';
export const DICTIONARY_NAMES_KEY = 'dictionaryNames';
export const LOOKUP_HIDDEN_KEY = 'lookupHiddenDictionaries';
/** The longest name of one's own, in characters (code points). */
export const MAX_DICTIONARY_NAME = 80;

export interface DictionaryPrefs {
	/** Dictionary ids in the person's order. */
	order: number[];
	/** One's own names by dictionary id. */
	names: Map<number, string>;
	/** Dictionaries left out of the reader popup and hover lookup. */
	lookupHidden: Set<number>;
}

function ids(raw: unknown): number[] {
	if (!Array.isArray(raw)) return [];
	const out: number[] = [];
	for (const id of raw)
		if (typeof id === 'number' && Number.isSafeInteger(id) && id > 0 && !out.includes(id)) out.push(id);
	return out;
}

function names(raw: unknown): Map<number, string> {
	const out = new Map<number, string>();
	if (typeof raw !== 'object' || raw === null || Array.isArray(raw)) return out;
	for (const [key, value] of Object.entries(raw)) {
		if (!/^[1-9]\d*$/.test(key) || typeof value !== 'string') continue;
		const id = Number(key);
		const name = value.trim();
		if (Number.isSafeInteger(id) && name !== '' && [...name].length <= MAX_DICTIONARY_NAME) out.set(id, name);
	}
	return out;
}

/** dictionaryPrefs reads a workspace's three keys (anything malformed reads as not set). */
export function dictionaryPrefs(ws: Workspace | null | undefined): DictionaryPrefs {
	const s = ws?.settings ?? {};
	return {
		order: ids(s[DICTIONARY_ORDER_KEY]),
		names: names(s[DICTIONARY_NAMES_KEY]),
		lookupHidden: new Set(ids(s[LOOKUP_HIDDEN_KEY]))
	};
}

/** dictionaryLabel: one's own name for a dictionary, else the pack's. */
export function dictionaryLabel(prefs: DictionaryPrefs, id: number, packName: string): string {
	return prefs.names.get(id) ?? packName;
}

/** dictionaryNamePatch: the merge patch that names a dictionary (trimmed), or removes the name when it is blank. */
export function dictionaryNamePatch(id: number, value: string): Record<string, unknown> {
	const name = value.trim();
	return { [DICTIONARY_NAMES_KEY]: { [String(id)]: name === '' ? null : name } };
}

/** orderByDictionary: the items of the order's dictionaries first, the rest after, each part in its given order. */
export function orderByDictionary<T extends { dictionaryId: number }>(
	items: readonly T[],
	order: readonly number[]
): T[] {
	if (order.length === 0) return [...items];
	const rank = (item: T) => {
		const i = order.indexOf(item.dictionaryId);
		return i < 0 ? order.length : i;
	};
	return items
		.map((item, i) => ({ item, i }))
		.sort((a, b) => rank(a.item) - rank(b.item) || a.i - b.i)
		.map((x) => x.item);
}

/** rankDictionaries: the dictionaries in the person's order (the same objects; the rest after, in the server's order). */
export function rankDictionaries<T extends { id: number }>(dictionaries: readonly T[], order: readonly number[]): T[] {
	const byId = new Map(dictionaries.map((d) => [d.id, d]));
	const first = ids(order).flatMap((id) => byId.get(id) ?? []);
	return [...first, ...dictionaries.filter((d) => !first.includes(d))];
}

/**
 * moveDictionaryTo: the order to write with `id` at `index` (clamped) among the dictionaries shown; stored ids of
 * dictionaries not shown (another language's, an uninstalled one) stay after them, so a reinstall keeps its place.
 */
export function moveDictionaryTo(
	dictionaries: readonly { id: number }[],
	order: readonly number[],
	id: number,
	index: number
): number[] {
	const shown = rankDictionaries(dictionaries, order).map((d) => d.id);
	const from = shown.indexOf(id);
	if (from >= 0) {
		shown.splice(from, 1);
		shown.splice(Math.max(0, Math.min(shown.length, index)), 0, id);
	}
	return [...shown, ...ids(order).filter((other) => !shown.includes(other))];
}

function renamed<T extends { dictionaryId: number; dictionaryName: string }>(
	items: readonly T[],
	prefs: DictionaryPrefs
): T[] {
	return items.map((item) => {
		const name = prefs.names.get(item.dictionaryId);
		return name === undefined ? item : { ...item, dictionaryName: name };
	});
}

/** entrySenses: the senses of the full entry, renamed and in the person's order. */
export function entrySenses<T extends { dictionaryId: number; dictionaryName: string }>(
	senses: readonly T[],
	prefs: DictionaryPrefs
): T[] {
	return orderByDictionary(renamed(senses, prefs), prefs.order);
}

/**
 * lookupSenses: the senses of a reader popup or hover lookup — as the entry's, without the dictionaries that are off
 * in the lookup; a lookup they would leave empty keeps them.
 */
export function lookupSenses<T extends { dictionaryId: number; dictionaryName: string }>(
	senses: readonly T[],
	prefs: DictionaryPrefs
): T[] {
	const all = entrySenses(senses, prefs);
	const kept = all.filter((s) => !prefs.lookupHidden.has(s.dictionaryId));
	return kept.length > 0 ? kept : all;
}
