// The recognised text as lines of words (#467): the text's lines (one per line of the photo, one per column of a
// vertical read), each cut where the server's segmenter (POST /api/segment) matched a dictionary entry. A match is a
// tappable word; what lies between matches (punctuation, Latin, a particle without its own entry) is plain text.

import type { SegmentMatch } from '#lib/api/types.ts';

/** One piece of a line: `start` is its code-point offset in the line. */
export interface LinePiece {
	text: string;
	start: number;
	word: boolean;
}

/** wordLines: the lines of `text` (code points), cut by `matches` (code-point offsets into the whole text). */
export function wordLines(text: string, matches: readonly SegmentMatch[]): LinePiece[][] {
	const points = Array.from(text);
	if (points.length === 0) return [];
	const isWord = new Map<number, number>();
	for (const m of matches) {
		if (m.entries.length === 0 || m.start < 0 || m.end > points.length || m.end <= m.start) continue;
		if (points.slice(m.start, m.end).includes('\n')) continue;
		isWord.set(m.start, m.end);
	}
	const lines: LinePiece[][] = [];
	let line: LinePiece[] = [];
	let lineStart = 0;
	let plain = '';
	let plainStart = 0;
	const flush = (at: number) => {
		if (plain) line.push({ text: plain, start: plainStart - lineStart, word: false });
		plain = '';
		plainStart = at;
	};
	let i = 0;
	while (i < points.length) {
		if (points[i] === '\n') {
			flush(i + 1);
			lines.push(line);
			line = [];
			lineStart = i + 1;
			i++;
			continue;
		}
		const end = isWord.get(i);
		if (end !== undefined) {
			flush(i);
			line.push({ text: points.slice(i, end).join(''), start: i - lineStart, word: true });
			i = end;
			plainStart = i;
			continue;
		}
		if (!plain) plainStart = i;
		plain += points[i];
		i++;
	}
	flush(i);
	lines.push(line);
	return lines.filter((l) => l.length > 0);
}
