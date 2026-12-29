// The person's own view of their dictionaries (#397; docs/contracts/settings/dictionary-prefs.json), per workspace,
// in the workspace settings: `dictionaryOrder` (ids: which answers first), `dictionaryNames` ({"<id>": name}: a name
// for oneself) and `lookupHiddenDictionaries` (ids left out of the reader popup, hover lookup and cards, still on the
// full entry). Nothing here changes a dictionary for anyone else; the pack's own name stays on Sources and the
// licences. The entry (#361), the reader popup (#362) and the flashcards (#503: every face, in the card's own
// workspace, cardView.ts `cardDictionaries`) read it; Settings → Dictionaries writes it.

import { primaryLanguage } from '#lib/languages/primary.ts';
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
	/** The language of each known dictionary's meanings (empty when the installed dictionaries are not known). */
	glossLanguages: ReadonlyMap<number, string>;
	/** Each known dictionary's place in the administrator's default order (1 first); unplaced ones are absent. */
	defaultRanks?: ReadonlyMap<number, number>;
	/**
	 * The interface language when `order` is the default one (no stored order, the installed dictionaries known or
	 * still loading): entrySenses then also ranks the dictionaries the installed list does not name by the senses' own
	 * glossLanguage. Absent when the order is stored or no interface language was given.
	 */
	defaultLanguage?: string;
}

/** A dictionary as the default order reads it: its id and the language its meanings are written in. */
export interface GlossDictionary {
	id: number;
	/** The language of its meanings; absent reads as English. */
	glossLanguage?: string;
	/**
	 * Its place in the administrator's default order (GET /api/dictionaries `defaultRank`, 1 first); absent or 0: the
	 * administrator has not placed it.
	 */
	defaultRank?: number;
}

/** The installed dictionaries and the interface language: what the default order is made of. */
export interface GlossView {
	dictionaries: readonly GlossDictionary[];
	/** The interface language (`getLanguage()`). */
	language: string;
}

/** sameLanguage: whether two language codes name one language (their primary subtags agree: `es`, `es-MX`). */
export function sameLanguage(a: string, b: string): boolean {
	return primaryLanguage(a) !== '' && primaryLanguage(a) === primaryLanguage(b);
}

/** glossLanguageOf: a dictionary's meaning language, English when it states none. */
export function glossLanguageOf(dictionary: GlossDictionary): string {
	return dictionary.glossLanguage?.trim() || 'en';
}

/** rankOf: a dictionary's place in the administrator's default order, 0 when it has none. */
function rankOf(dictionary: GlossDictionary): number {
	const r = dictionary.defaultRank;
	return typeof r === 'number' && Number.isSafeInteger(r) && r > 0 ? r : 0;
}

/**
 * glossOrder: the dictionaries whose meanings are in `language` first, then those in English, then the rest, each
 * part in the given (server) order. The server ranks so too (lexicon.PreferGlossLanguage), and so does a meaning
 * choice in Setup (meaningOrder).
 */
export function glossOrder(dictionaries: readonly GlossDictionary[], language: string): number[] {
	const rank = (d: GlossDictionary) => {
		const gloss = glossLanguageOf(d);
		if (sameLanguage(gloss, language)) return 0;
		return sameLanguage(gloss, 'en') ? 1 : 2;
	};
	return dictionaries
		.map((d, i) => ({ d, i }))
		.sort((a, b) => rank(a.d) - rank(b.d) || a.i - b.i)
		.map((x) => x.d.id);
}

/**
 * defaultDictionaryOrder: the order without a stored one. The dictionaries the administrator placed in the server's
 * default order (`defaultRank`) come first, in that order; the rest follow in `glossOrder` for `language` (the
 * interface language). Without an administrator's order, that is glossOrder alone.
 */
export function defaultDictionaryOrder(dictionaries: readonly GlossDictionary[], language: string): number[] {
	const placed = dictionaries
		.filter((d) => rankOf(d) > 0)
		.map((d, i) => ({ d, i }))
		.sort((a, b) => rankOf(a.d) - rankOf(b.d) || a.i - b.i)
		.map((x) => x.d.id);
	return [
		...placed,
		...glossOrder(
			dictionaries.filter((d) => rankOf(d) === 0),
			language
		)
	];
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

/**
 * dictionaryPrefs reads a workspace's three keys (anything malformed reads as not set). With `view` (the installed
 * dictionaries and the interface language), a workspace without a stored order gets the default order
 * (`defaultDictionaryOrder`), and `glossLanguages` names each dictionary's meaning language.
 */
export function dictionaryPrefs(ws: Workspace | null | undefined, view?: GlossView): DictionaryPrefs {
	const s = ws?.settings ?? {};
	let order = ids(s[DICTIONARY_ORDER_KEY]);
	const byDefault = order.length === 0 && view !== undefined;
	if (byDefault) order = defaultDictionaryOrder(view.dictionaries, view.language);
	const prefs: DictionaryPrefs = {
		order,
		names: names(s[DICTIONARY_NAMES_KEY]),
		lookupHidden: new Set(ids(s[LOOKUP_HIDDEN_KEY])),
		glossLanguages: new Map((view?.dictionaries ?? []).map((d) => [d.id, glossLanguageOf(d)])),
		defaultRanks: new Map(
			(view?.dictionaries ?? []).flatMap((d): [number, number][] => (rankOf(d) > 0 ? [[d.id, rankOf(d)]] : []))
		)
	};
	if (byDefault) prefs.defaultLanguage = view.language;
	return prefs;
}

/**
 * meaningLanguageOf: the workspace's meaning language for a word of `language` (#721): the meaning language of the
 * first of that language's installed dictionaries in the workspace's dictionary order (Setup's meaning choice writes
 * that order; without one, the default order puts the interface language's first). Null when none is known.
 */
export function meaningLanguageOf(
	dictionaries: readonly (GlossDictionary & { language: string })[],
	prefs: Pick<DictionaryPrefs, 'order'>,
	language: string
): string | null {
	const ofLanguage = dictionaries.filter((d) => sameLanguage(d.language, language));
	const first = orderByDictionary(
		ofLanguage.map((d) => ({ ...d, dictionaryId: d.id })),
		prefs.order
	)[0];
	return first === undefined ? null : glossLanguageOf(first);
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

/**
 * rankDictionaries: the dictionaries in the person's order (the same objects; the rest after, in the server's order).
 * With `language` (the interface language) and no stored order, the default order (`defaultDictionaryOrder`).
 */
export function rankDictionaries<T extends GlossDictionary>(
	dictionaries: readonly T[],
	order: readonly number[],
	language?: string
): T[] {
	const byId = new Map(dictionaries.map((d) => [d.id, d]));
	let wanted = ids(order);
	if (wanted.length === 0 && language !== undefined) wanted = defaultDictionaryOrder(dictionaries, language);
	const first = wanted.flatMap((id) => byId.get(id) ?? []);
	return [...first, ...dictionaries.filter((d) => !first.includes(d))];
}

/**
 * moveDictionaryTo: the order to write with `id` at `index` (clamped) among the dictionaries shown; stored ids of
 * dictionaries not shown (another language's, an uninstalled one) stay after them, so a reinstall keeps its place.
 * `language` as for rankDictionaries: a first move keeps the default order it was shown in.
 */
export function moveDictionaryTo(
	dictionaries: readonly GlossDictionary[],
	order: readonly number[],
	id: number,
	index: number,
	language?: string
): number[] {
	const shown = rankDictionaries(dictionaries, order, language).map((d) => d.id);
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

/**
 * senseOrder: the dictionary order for these senses. A stored order as it is. The default order (prefs.defaultLanguage)
 * also ranks the dictionaries the installed list does not name (it is empty until GET /api/dictionaries answers, and
 * the browser add-on never asks for it) by the senses' own glossLanguage, so the default holds without the list.
 */
function senseOrder(
	senses: readonly { dictionaryId: number; glossLanguage?: string }[],
	prefs: DictionaryPrefs
): number[] {
	if (prefs.defaultLanguage === undefined) return prefs.order;
	const known: GlossDictionary[] = prefs.order.map((id) => ({
		id,
		glossLanguage: prefs.glossLanguages.get(id),
		defaultRank: prefs.defaultRanks?.get(id)
	}));
	for (const s of senses)
		if (!known.some((d) => d.id === s.dictionaryId))
			known.push({ id: s.dictionaryId, glossLanguage: s.glossLanguage });
	return defaultDictionaryOrder(known, prefs.defaultLanguage);
}

/** entrySenses: the senses of the full entry, renamed and in the person's order. */
export function entrySenses<T extends { dictionaryId: number; dictionaryName: string; glossLanguage?: string }>(
	senses: readonly T[],
	prefs: DictionaryPrefs
): T[] {
	return orderByDictionary(renamed(senses, prefs), senseOrder(senses, prefs));
}

/**
 * lookupSenses: the senses of a reader popup or hover lookup — as the entry's, without the dictionaries that are off
 * in the lookup; a lookup they would leave empty keeps them.
 */
export function lookupSenses<T extends { dictionaryId: number; dictionaryName: string; glossLanguage?: string }>(
	senses: readonly T[],
	prefs: DictionaryPrefs
): T[] {
	const all = entrySenses(senses, prefs);
	const kept = all.filter((s) => !prefs.lookupHidden.has(s.dictionaryId));
	return kept.length > 0 ? kept : all;
}
