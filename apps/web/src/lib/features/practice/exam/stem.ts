// How a stem and a text are written (docs/contracts/exam-packs/README.md, "Question types"), split into the pieces
// the exam screens draw: underlined parts (`__x__`), the starred blank (`＿★＿`), other blanks (`＿＿＿`), numbered
// blanks (`[1]`), a gap (full-width brackets around spaces, drawn as printed on a Japanese or Chinese paper and as a
// blank line elsewhere), a word with its pinyin over it (`{汉字|hànzì}`, a low HSK paper), and a text's paragraphs and
// tables (lines `| a | b |`).

export type StemPiece =
	| { kind: 'text'; text: string }
	| { kind: 'underline'; text: string }
	| { kind: 'blank'; star: boolean }
	| { kind: 'number'; n: number }
	| { kind: 'gap'; text: string }
	| { kind: 'ruby'; text: string; reading: string };

const PIECE = /(__[^_]+?__|＿★＿|＿＿＿|\[\d+\]|（[ \u3000]*）|\{[^{}|]+\|[^{}|]+\})/;
const RUBY = /\{([^{}|]+)\|([^{}|]+)\}/g;

/** plainText is a stem, choice or text without the pinyin of its words: `{汉字|hànzì}` reads 汉字. */
export const plainText = (text: string): string => text.replace(RUBY, '$1');

/** rubyReading is the pinyin of the words of a choice or option, word by word; empty when it has none. */
export const rubyReading = (text: string): string => [...text.matchAll(RUBY)].map((m) => m[2]).join(' ');

/** printsGaps: whether a paper in the language prints a gap as its brackets (Japanese, Chinese, Korean), not a blank line. */
export const printsGaps = (lang: string): boolean => /^(ja|zh|ko)\b/u.test(lang);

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
			if (/^（[ \u3000]*）$/.test(p)) return { kind: 'gap', text: p };
			const r = /^\{([^{}|]+)\|([^{}|]+)\}$/.exec(p);
			if (r !== null) return { kind: 'ruby', text: r[1], reading: r[2] };
			return { kind: 'text', text: p };
		});
}

export type TextBlock = { kind: 'paragraph'; lines: string[] } | { kind: 'table'; head: string[]; rows: string[][] };

const isTableLine = (line: string) => /^\s*\|.*\|\s*$/.test(line);
const cells = (line: string) =>
	line
		.trim()
		.slice(1, -1)
		.split(/\|(?![^{}]*\})/)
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
