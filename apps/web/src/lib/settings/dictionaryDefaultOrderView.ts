// Server admin → Packs → Default dictionary order: the server dictionaries of each study language with more than one,
// in the administrator's default order (placed ones by defaultRank, the rest after in the server's order).
import type { Dictionary } from '#lib/api/types.ts';

/** One study language's server dictionaries in the default order, and whether the administrator set one. */
export interface DefaultOrderGroup {
	language: string;
	dictionaries: Dictionary[];
	placed: boolean;
}

const rank = (d: Dictionary) => (typeof d.defaultRank === 'number' && d.defaultRank > 0 ? d.defaultRank : 0);

/** defaultOrderGroups: the languages with two or more server dictionaries, each in its default order. */
export function defaultOrderGroups(list: readonly Dictionary[]): DefaultOrderGroup[] {
	const byLanguage = new Map<string, Dictionary[]>();
	for (const d of list) {
		if ((d.scope ?? 'server') !== 'server' || d.language === '') continue;
		byLanguage.set(d.language, [...(byLanguage.get(d.language) ?? []), d]);
	}
	const out: DefaultOrderGroup[] = [];
	for (const [language, ds] of byLanguage) {
		if (ds.length < 2) continue;
		const sorted = ds
			.map((d, i) => ({ d, i }))
			.sort((a, b) => (rank(a.d) || Infinity) - (rank(b.d) || Infinity) || a.i - b.i)
			.map((x) => x.d);
		out.push({ language, dictionaries: sorted, placed: ds.some((d) => rank(d) > 0) });
	}
	return out;
}

/** movedOrder: the ids of `dictionaries` with `id` moved to `index` (clamped). */
export function movedOrder(dictionaries: readonly Dictionary[], id: number, index: number): number[] {
	const ids = dictionaries.map((d) => d.id);
	const from = ids.indexOf(id);
	if (from < 0) return ids;
	ids.splice(from, 1);
	ids.splice(Math.max(0, Math.min(ids.length, index)), 0, id);
	return ids;
}
