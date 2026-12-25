// The stroke data of a writing sheet's characters (the installed strokes packs through /hanzi/, lib/writing), a few
// requests at a time; each answer goes into the map as it comes, so the sheet fills in while it loads. A character
// with no data, or whose request failed, is null: the sheet draws the font's glyph for it. Once `cancelled` says so
// (the view closed), it asks for nothing more and hands nothing over.

import type { StrokeCache } from '#lib/context/caches.ts';
import { fetchStrokeData } from '#lib/writing/strokeData.ts';
import { parseStrokeData, type CharStrokes } from '#lib/writing/strokes.ts';

/** How many stroke files are asked for at once. */
const AT_ONCE = 6;

/**
 * loadSheetStrokes fetches the stroke data of `chars` in `lang` (the shapes of that language) and hands the map over
 * after each answer; it resolves when every character has one.
 */
export async function loadSheetStrokes(
	cache: StrokeCache,
	chars: readonly string[],
	lang: string,
	onupdate: (map: ReadonlyMap<string, CharStrokes | null>) => void,
	cancelled: () => boolean = () => false,
	fetchFn: typeof fetch = fetch
): Promise<ReadonlyMap<string, CharStrokes | null>> {
	const map = new Map<string, CharStrokes | null>();
	let next = 0;
	async function worker(): Promise<void> {
		while (next < chars.length && !cancelled()) {
			const ch = chars[next++];
			const result = await fetchStrokeData(cache, ch, fetchFn, lang);
			if (cancelled()) return;
			map.set(ch, result.kind === 'ok' ? parseStrokeData(ch, result.data) : null);
			onupdate(new Map(map));
		}
	}
	await Promise.all(Array.from({ length: Math.min(AT_ONCE, chars.length) }, worker));
	return map;
}
