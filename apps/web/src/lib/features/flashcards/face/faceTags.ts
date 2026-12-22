// The tags of the study face's header (#486; v0.11.0 design §5): after the task tag, one line of outline tags —
// the level first, then the status of this showing (practice, re-show, new, tier, graded), then the deck in the
// accent — with no duplicates (lib/ui tags.ts tagKey: the owned level deck "HSK 3.0 · HSK 1" beside the level
// "HSK 3.0 HSK 1" shows once) and at most three places, the last one "+n" for the rest.
import { TAG_MAX, capTags, uniqueTags } from '#lib/ui/tags.ts';

export interface FaceTag {
	label: string;
	tone: 'neutral' | 'accent';
}

/**
 * The study face header's tags: level, status, then deck, without duplicates; at most three, the rest counted in
 * `more`.
 */
export function faceTags(input: { level?: string | null; deck?: string | null; status?: readonly string[] }): {
	shown: FaceTag[];
	more: number;
} {
	const all: FaceTag[] = [
		...(input.level ? [{ label: input.level, tone: 'neutral' as const }] : []),
		...(input.status ?? []).filter((label) => label !== '').map((label) => ({ label, tone: 'neutral' as const })),
		...(input.deck ? [{ label: input.deck, tone: 'accent' as const }] : [])
	];
	return capTags(uniqueTags(all), TAG_MAX);
}
