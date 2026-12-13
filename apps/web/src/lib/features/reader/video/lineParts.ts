// One subtitle line as the subtitle bar draws it (#470): the words the segmenter found (each a button that opens the
// Reader's lookup) and the text between them, each word with the readings the Reader would draw over it
// (smartReadings.annotateParagraph: furigana or pinyin, by the Reader's display setting). A reading that is concealed
// (a known word in smart mode) or that crosses a word's edge is left out. Offsets are code points of the line.
import type { SegmentMatch } from '#lib/api/types.ts';
import { wordLines } from '#lib/recognize/wordLines.ts';
import type { Piece } from '../smartReadings';

/** A stretch of a part's text, with the reading drawn over it when it has one. */
export interface LineSegment {
	text: string;
	rt?: string;
}

/** A word (tappable) or the text between words, at code point `start` of the line. */
export interface LinePart {
	start: number;
	word: boolean;
	text: string;
	segments: LineSegment[];
}

function segmentsOf(points: string[], from: number, to: number, pieces: readonly Piece[]): LineSegment[] {
	const segments: LineSegment[] = [];
	let at = from;
	for (const p of pieces) {
		if (p.rt === undefined || p.concealed || p.start < at || p.end > to || p.end <= p.start) continue;
		if (p.start > at) segments.push({ text: points.slice(at, p.start).join('') });
		segments.push({ text: points.slice(p.start, p.end).join(''), rt: p.rt });
		at = p.end;
	}
	if (at < to) segments.push({ text: points.slice(at, to).join('') });
	return segments;
}

/** lineParts: the line's words and the text between them, with their readings. */
export function lineParts(text: string, matches: readonly SegmentMatch[], pieces: readonly Piece[]): LinePart[] {
	const points = Array.from(text);
	const sorted = [...pieces].sort((a, b) => a.start - b.start);
	// A subtitle line has no line break (the import joins a cue's lines), so it is one line of wordLines.
	return wordLines(text.replaceAll('\n', ' '), matches)
		.flat()
		.map((piece) => {
			const end = piece.start + Array.from(piece.text).length;
			return { ...piece, segments: segmentsOf(points, piece.start, end, sorted) };
		});
}
