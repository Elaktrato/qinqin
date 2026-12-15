// The logic of the shared journal pages (#59, docs/contracts/journal-sharing/): where peer corrections sit in the
// current text (the review's anchoring), the code-point span of a marked quote, and the words of a notice. Pure:
// the pages stay thin.
import type { ShareComment, ShareNotice } from '#lib/api/journalShare.ts';
import { anchorAnnotations, type Placed } from '#lib/features/journal/anchor.ts';
import { t, type MessageKey } from '#lib/i18n/index.ts';

const cp = (s: string): number => Array.from(s).length;

/**
 * codePointSpan is the span of `quote` in `text` as the server counts it (code points): the occurrence at or after
 * `from` (a UTF-16 index, the start of the reader's selection), else the first; null for a blank or missing quote.
 */
export function codePointSpan(text: string, quote: string, from = 0): { start: number; end: number } | null {
	if (quote.trim() === '') return null;
	let at = text.indexOf(quote, Math.max(0, from));
	if (at < 0) at = text.indexOf(quote);
	if (at < 0) return null;
	const start = cp(text.slice(0, at));
	return { start, end: start + cp(quote) };
}

/**
 * placeCorrections puts the peer corrections on the current text: `placed` marks spans that do not overlap (the
 * earlier correction wins), `apart` lists the rest (overlapping, or whose quote is no longer in the text), never
 * dropped.
 */
export function placeCorrections(
	text: string,
	corrections: ShareComment[]
): { placed: Placed[]; apart: ShareComment[] } {
	const anns = corrections.flatMap((c) => (c.annotation ? [c.annotation] : []));
	const anchored = anchorAnnotations(text, anns);
	const placed: Placed[] = [];
	for (const p of [...anchored.placed].sort(
		(x, y) => Number(x.annotation.id.slice(1)) - Number(y.annotation.id.slice(1))
	)) {
		if (placed.some((q) => p.start < q.end && q.start < p.end)) continue;
		placed.push(p);
	}
	placed.sort((x, y) => x.start - y.start);
	const on = new Set(placed.map((p) => p.annotation.id));
	return { placed, apart: corrections.filter((c) => !c.annotation || !on.has(c.annotation.id)) };
}

const NOTICE: Record<ShareNotice['what'], MessageKey> = {
	shared: 'journalShare.notice.shared',
	comment: 'journalShare.notice.comment',
	correction: 'journalShare.notice.correction',
	reply: 'journalShare.notice.reply',
	accepted: 'journalShare.notice.accepted',
	dismissed: 'journalShare.notice.dismissed'
};

/** noticeLine words one notice. */
export function noticeLine(n: ShareNotice): string {
	return t(NOTICE[n.what] ?? NOTICE.comment, { name: n.username, title: n.title });
}
