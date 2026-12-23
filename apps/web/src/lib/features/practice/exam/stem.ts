// How a stem and a text are written (docs/contracts/exam-packs/README.md, "Question types"), split into the pieces
// the exam screens draw: underlined parts (`__x__`), the starred blank (`＿★＿`), other blanks (`＿＿＿`), numbered
// blanks (`[1]`), and a text's paragraphs and tables (lines `| a | b |`).

export type StemPiece =
	| { kind: 'text'; text: string }
	| { kind: 'underline'; text: string }
	| { kind: 'blank'; star: boolean }
	| { kind: 'number'; n: number };

const PIECE = /(__[^_]+?__|＿★＿|＿＿＿|\[\d+\])/;

/** stemPieces splits a stem or a paragraph into its pieces. */
export function stemPieces(text: string): StemPiece[] {
	return text
		.split(PIECE)
		.filter((p) => p !== '')
		.map((p): StemPiece => {
			if (p.startsWith('__') && p.endsWith('__') && p.length > 4)
				return { kind: 'underline', text: p.slice(2, -2) };
			if (p === '＿★＿') return { kind: 'blank', star: true };
			if (p === '＿＿＿') return { kind: 'blank', star: false };
			const n = /^\[(\d+)\]$/.exec(p);
			if (n !== null) return { kind: 'number', n: Number(n[1]) };
			return { kind: 'text', text: p };
		});
}

export type TextBlock = { kind: 'paragraph'; lines: string[] } | { kind: 'table'; head: string[]; rows: string[][] };

const isTableLine = (line: string) => /^\s*\|.*\|\s*$/.test(line);
const cells = (line: string) =>
	line
		.trim()
		.slice(1, -1)
		.split('|')
		.map((c) => c.trim());

/**
 * textBlocks splits a text into paragraphs (blank lines between them; a single line break stays inside one) and
 * tables (runs of lines `| a | b |`; the first is the head, a `|---|` line under it is left out).
 */
export function textBlocks(text: string): TextBlock[] {
	const out: TextBlock[] = [];
	let lines: string[] = [];
	let table: string[][] = [];
	const flush = () => {
		if (lines.length > 0) out.push({ kind: 'paragraph', lines });
		if (table.length > 0) out.push({ kind: 'table', head: table[0], rows: table.slice(1) });
		lines = [];
		table = [];
	};
	for (const line of text.replace(/\r\n?/g, '\n').split('\n')) {
		if (isTableLine(line)) {
			if (lines.length > 0) flush();
			const row = cells(line);
			if (!row.every((c) => /^:?-+:?$/.test(c))) table.push(row);
		} else if (line.trim() === '') {
			flush();
		} else {
			if (table.length > 0) flush();
			lines.push(line);
		}
	}
	flush();
	return out;
}
