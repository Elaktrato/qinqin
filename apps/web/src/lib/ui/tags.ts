// The tag order (v0.11.0 design §5, #355; docs/contracts/themes/tags.json): level first, then frequency, then
// word kind, then the person's own tags (decks, notes), each kind in the order given. A tag that says the same as an
// earlier one (its label folded by tagKey: a level deck "HSK 3.0 · HSK 1" beside the level "HSK 3.0 HSK 1", #486) is
// dropped. At most three pills are drawn; when there are more, the last place becomes "+n" for the rest. TagList
// draws the result.

export type TagKind = 'level' | 'frequency' | 'wordKind' | 'own';

export interface TagItem {
	kind: TagKind;
	label: string;
	/** The tag's language when it is a word in the studied language (a deck named 故乡). */
	lang?: string;
}

/** The kinds in the order they are shown. */
export const TAG_KINDS: readonly TagKind[] = ['level', 'frequency', 'wordKind', 'own'];

/** The most pills drawn, a "+n" count included. */
export const TAG_MAX = 3;

/**
 * tagKey: what makes two tags the same — the label with width (NFKC), case, spaces and punctuation folded away (but
 * a dot or comma inside a number), so
 * "HSK 3.0 (characters) · HSK 1" and "HSK 3.0 (characters) HSK 1" are one tag. A label of punctuation only is its
 * own key.
 */
export function tagKey(label: string): string {
	// A dot or comma between two digits is part of the number ("HSK 3.0" is not "HSK 30"), so it is kept.
	const folded = label
		.normalize('NFKC')
		.toLocaleLowerCase()
		.replace(/(?:(?!(?<=\p{N})[.,](?=\p{N}))[^\p{L}\p{N}\p{M}])+/gu, '');
	return folded === '' ? label : folded;
}

/** orderTags: the tags to draw, in order, and how many are left for the "+n" count. */
export function orderTags<T extends TagItem>(tags: readonly T[], max = TAG_MAX): { shown: T[]; more: number } {
	const sorted = tags
		.map((tag, i) => ({ tag, i }))
		.sort((a, b) => TAG_KINDS.indexOf(a.tag.kind) - TAG_KINDS.indexOf(b.tag.kind) || a.i - b.i)
		.map((x) => x.tag);
	return capTags(uniqueTags(sorted), max);
}

/** uniqueTags: the tags in their order, each one only the first time its tagKey appears. */
export function uniqueTags<T extends { label: string }>(tags: readonly T[]): T[] {
	const seen = new Set<string>();
	return tags.filter((tag) => {
		const key = tagKey(tag.label);
		if (seen.has(key)) return false;
		seen.add(key);
		return true;
	});
}

/** capTags: at most `max` places, the last one the "+n" count when more are left (no sorting, no folding). */
export function capTags<T>(tags: readonly T[], max = TAG_MAX): { shown: T[]; more: number } {
	if (tags.length <= max) return { shown: [...tags], more: 0 };
	const shown = tags.slice(0, Math.max(0, max - 1));
	return { shown, more: tags.length - shown.length };
}
