// Japanese vertical text (#150, docs/contracts/reader/vertical.json): which
// direction a book is shown in, the per-book choice in the workspace's reader
// settings, the upright (縦中横) digit runs, and the arithmetic that keeps a
// range inside the sideways-scrolling column. DOM-free.

export type WritingMode = 'horizontal' | 'vertical';

export const WRITING_MODES: readonly WritingMode[] = ['horizontal', 'vertical'];

/** At most this many per-book choices are kept in the workspace settings. */
export const MAX_WRITING_MODES = 500;

/** Vertical text is offered for Japanese books only (Chinese books keep the horizontal layout). */
export function verticalSupported(lang: string): boolean {
	return lang.split('-')[0].toLowerCase() === 'ja';
}

/**
 * writingModeOf: a book in another language is horizontal; otherwise the
 * stored per-book choice wins, else the book's own declaration.
 */
export function writingModeOf(lang: string, declared: boolean, stored: WritingMode | null | undefined): WritingMode {
	if (!verticalSupported(lang)) return 'horizontal';
	if (stored === 'horizontal' || stored === 'vertical') return stored;
	return declared ? 'vertical' : 'horizontal';
}

const BOOK_ID = /^[1-9][0-9]*$/;

function readerObject(settings: Record<string, unknown> | null): Record<string, unknown> {
	const raw = settings?.reader;
	return typeof raw === 'object' && raw !== null && !Array.isArray(raw) ? (raw as Record<string, unknown>) : {};
}

/** parseWritingModes reads `reader.writingModes`: valid book ids with a valid mode, everything else dropped. */
export function parseWritingModes(settings: Record<string, unknown> | null): Record<string, WritingMode> {
	const raw = readerObject(settings).writingModes;
	const out: Record<string, WritingMode> = {};
	if (typeof raw !== 'object' || raw === null || Array.isArray(raw)) return out;
	for (const [key, value] of Object.entries(raw as Record<string, unknown>)) {
		if (BOOK_ID.test(key) && WRITING_MODES.includes(value as WritingMode)) out[key] = value as WritingMode;
	}
	return out;
}

/**
 * writingModePatch is the workspace-settings merge patch storing `mode` for
 * `bookId`: that one key, plus `null` for the smallest ids when the map would
 * hold more than MAX_WRITING_MODES (RFC 7396 merges the nested object, so other
 * books' choices stay).
 */
export function writingModePatch(
	bookId: number,
	mode: WritingMode,
	settings: Record<string, unknown> | null
): { reader: { writingModes: Record<string, WritingMode | null> } } {
	const key = String(bookId);
	const stored = parseWritingModes(settings);
	const change: Record<string, WritingMode | null> = { [key]: mode };
	const others = Object.keys(stored)
		.filter((id) => id !== key)
		.map(Number)
		.sort((a, b) => a - b);
	// The book being written always stays; the smallest of the others make room.
	for (const id of others.slice(0, Math.max(0, others.length + 1 - MAX_WRITING_MODES))) change[String(id)] = null;
	return { reader: { writingModes: change } };
}

const isDigit = (c: string): boolean => c >= '0' && c <= '9';
const isAlnum = (c: string): boolean => isDigit(c) || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z');
const JOINERS = new Set(['.', ',', ':', '/']);

/**
 * uprightRanges returns the 縦中横 runs of a text, code-point [start, end):
 * maximal runs of ASCII letters and digits that are 1 or 2 ASCII digits and
 * are not joined to another digit run by `.` `,` `:` or `/`.
 */
export function uprightRanges(text: string): { start: number; end: number }[] {
	const cps = Array.from(text);
	const out: { start: number; end: number }[] = [];
	let i = 0;
	while (i < cps.length) {
		if (!isAlnum(cps[i])) {
			i++;
			continue;
		}
		const start = i;
		while (i < cps.length && isAlnum(cps[i])) i++;
		const run = cps.slice(start, i);
		if (run.length > 2 || !run.every(isDigit)) continue;
		const joinedBefore = start >= 2 && JOINERS.has(cps[start - 1]) && isDigit(cps[start - 2]);
		const joinedAfter = i + 1 < cps.length && JOINERS.has(cps[i]) && isDigit(cps[i + 1]);
		if (!joinedBefore && !joinedAfter) out.push({ start, end: i });
	}
	return out;
}

/**
 * columnDelta answers how far to scroll the column sideways (scrollBy's
 * `left`, negative = towards later lines) so that `rect` sits in the middle of
 * `bounds`; 0 when it is wholly inside already. Viewport coordinates.
 */
export function columnDelta(rect: { left: number; right: number }, bounds: { left: number; right: number }): number {
	if (rect.left >= bounds.left && rect.right <= bounds.right) return 0;
	return Math.round((rect.left + rect.right) / 2 - (bounds.left + bounds.right) / 2);
}
