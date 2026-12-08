// The tag order (v0.11.0 design §5, #355; docs/contracts/themes/tags.json): level first, then frequency, then
// word kind, then the person's own tags (decks, notes), each kind in the order given. At most three pills are drawn;
// when there are more, the last place becomes "+n" for the rest. TagList draws the result.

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

/** orderTags: the tags to draw, in order, and how many are left for the "+n" count. */
export function orderTags<T extends TagItem>(tags: readonly T[], max = TAG_MAX): { shown: T[]; more: number } {
	const sorted = tags
		.map((tag, i) => ({ tag, i }))
		.sort((a, b) => TAG_KINDS.indexOf(a.tag.kind) - TAG_KINDS.indexOf(b.tag.kind) || a.i - b.i)
		.map((x) => x.tag);
	if (sorted.length <= max) return { shown: sorted, more: 0 };
	const shown = sorted.slice(0, Math.max(0, max - 1));
	return { shown, more: sorted.length - shown.length };
}
