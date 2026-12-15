// Card tags (#305): the client member `extra.tags` of a card's typed row, a
// list of one-word tags. Written and read like `extra.suspended` (#302): the
// server keeps it verbatim, every client echoes it. #66 tags a leech `leech`.
// Contract: docs/contracts/study/card-browser.json ("Card browser" in
// docs/contracts/study/README.md). Pure.

/** The `extra` member that holds the tags. */
export const TAGS_MEMBER = 'tags';

/** A tag is at most this many characters (code points). */
export const TAG_MAX_LENGTH = 40;

/** A card holds at most this many tags. */
export const TAGS_PER_CARD = 20;

/** The tag #66 gives a leech. */
export const LEECH_TAG = 'leech';

const WHITESPACE = /\s/u;

/** normalizeTag: the tag as stored (NFC, trimmed), or null when it is empty, has whitespace inside or is too long. */
export function normalizeTag(input: string): string | null {
	const tag = input.normalize('NFC').trim();
	if (tag === '' || WHITESPACE.test(tag) || [...tag].length > TAG_MAX_LENGTH) return null;
	return tag;
}

/** tagKey: what two tags are compared by (case-insensitive). */
export function tagKey(tag: string): string {
	return tag.toLowerCase();
}

/** hasTag: the list holds the tag in any case. */
export function hasTag(tags: readonly string[] | undefined, tag: string): boolean {
	const key = tagKey(tag);
	return (tags ?? []).some((t) => tagKey(t) === key);
}

/**
 * parseTags reads `extra.tags`: the valid tags of a list, normalised, a repeat
 * in another case dropped (the first spelling stays), at most TAGS_PER_CARD.
 * Anything but a list is no tags.
 */
export function parseTags(value: unknown): string[] {
	if (!Array.isArray(value)) return [];
	const out: string[] = [];
	for (const item of value) {
		if (typeof item !== 'string') continue;
		const tag = normalizeTag(item);
		if (tag === null || hasTag(out, tag)) continue;
		out.push(tag);
		if (out.length === TAGS_PER_CARD) break;
	}
	return out;
}

/** addTag: the list with the tag last; unchanged when it is there in any case, invalid, or the list is full. */
export function addTag(tags: readonly string[], input: string): string[] {
	const tag = normalizeTag(input);
	if (tag === null || hasTag(tags, tag) || tags.length >= TAGS_PER_CARD) return [...tags];
	return [...tags, tag];
}

/** removeTag: the list without the tag (any case). */
export function removeTag(tags: readonly string[], input: string): string[] {
	const key = tagKey(input.normalize('NFC').trim());
	return tags.filter((t) => tagKey(t) !== key);
}

/** mergeTags: the union, the first list's tags first (canonical merge of duplicates). */
export function mergeTags(a: readonly string[], b: readonly string[]): string[] {
	const out = [...a];
	for (const tag of b) if (!hasTag(out, tag) && out.length < TAGS_PER_CARD) out.push(tag);
	return out;
}

/**
 * tagsExtra puts a card's tags into the stored `extra` it echoes: a non-empty
 * list is written; without tags a readable list is dropped and a value that
 * is not a list is kept (a newer client's shape is not ours to remove).
 */
export function tagsExtra(
	extra: Record<string, unknown>,
	tags: readonly string[] | undefined
): Record<string, unknown> {
	if (tags !== undefined && tags.length > 0) return { ...extra, [TAGS_MEMBER]: [...tags] };
	if (!(TAGS_MEMBER in extra) || !Array.isArray(extra[TAGS_MEMBER])) return extra;
	const { [TAGS_MEMBER]: _gone, ...rest } = extra;
	void _gone;
	return rest;
}
