// The text of a PDF's pages as the Reader keeps it (#469, docs/contracts/library/pdf.json): the limits the device checks
// before it parses, a page's lines from pdf.js's text runs, the lines joined into paragraphs (reflow), whether a page
// is a scanned one, and the JSON sent to POST /api/library/import (kind pdf). Pure: pdf.js itself is in pdfjs.ts.

/** The most a PDF may weigh (pdf.json limits.maxBytes: an epub's). */
export const MAX_PDF_BYTES = 20 * 1024 * 1024;
/** The most pages a PDF may have (limits.maxPages: an epub's chapter cap). */
export const MAX_PDF_PAGES = 2000;
/** The time the whole parse may take on the device (limits.parseSeconds). */
export const PARSE_SECONDS = 120;

/** What the file picker adds for a PDF. */
export const PDF_ACCEPT = '.pdf,application/pdf';

/** isPdfFile: a chosen file the Reader reads as a PDF on the device (by its name or type; pdf.js checks the rest). */
export function isPdfFile(file: { name: string; type: string }): boolean {
	return file.type === 'application/pdf' || /\.pdf$/i.test(file.name);
}

/** A line of a page: its text and whether it starts further in than the page's lines do (a new paragraph). */
export interface PdfLine {
	text: string;
	indent: boolean;
}

/** A page as it is sent: its number from 1, its label, its paragraphs. */
export interface PdfPageText {
	page: number;
	label: string;
	paragraphs: string[];
}

/** The PDF's own title and author, and whether most of its text is set vertically. */
export interface PdfMeta {
	title: string;
	author: string;
	vertical: boolean;
}

/** What POST /api/library/import takes as the file of kind pdf (pdf.json `payload`). */
export interface PdfPayload {
	title: string;
	author: string;
	vertical: boolean;
	pages: { page: number; label: string; text: string }[];
}

/** A line shorter than this share of the page's longest line ends its paragraph. */
const FULL_LINE = 0.8;
/** A line starting this many font sizes further in than the page's lines is indented. */
const INDENT_EM = 0.5;

const CJK =
	'\\p{Script=Han}\\p{Script=Hiragana}\\p{Script=Katakana}\\p{Script=Hangul}\\u3000-\\u303f\\uff00-\\uffef\\u30fc';
const SPACE_BETWEEN_CJK = new RegExp(`(?<=[${CJK}]) +(?=[${CJK}])`, 'gu');
// CJK and full-width punctuation (。，、！？」）…): no space before it.
const SPACE_BEFORE_PUNCTUATION = / +(?=[\u3001-\u303f\uff01-\uff0f\uff1a-\uff20\uff3b-\uff40\uff5b-\uff65])/gu;
// The vertical presentation forms (︒ ︑ ︵ ︶ ﹁ ﹂…): their compatibility forms are the usual characters.
const VERTICAL_FORMS = /[︐-︙︰-﹏]/g;

/**
 * cleanText: vertical forms folded, control characters dropped (a tab a space), every run of white space one space,
 * none between CJK characters, before CJK punctuation or at the ends.
 */
export function cleanText(s: string): string {
	return s
		.replace(VERTICAL_FORMS, fold)
		.replace(/[\p{Cc}\p{Cf}]/gu, (c) => (c === '\t' ? ' ' : ''))
		.replace(/\s+/gu, ' ')
		.replace(SPACE_BETWEEN_CJK, '')
		.replace(SPACE_BEFORE_PUNCTUATION, '')
		.trim();
}

/** A vertical form as its usual character; one whose compatibility form is ASCII (︵ → "(") is the full-width one (（). */
function fold(c: string): string {
	const k = c.normalize('NFKC');
	return k.length === 1 && k >= '!' && k <= '~' ? String.fromCharCode(k.charCodeAt(0) + 0xfee0) : k;
}

const length = (s: string): number => Array.from(s).length;

/** reflow: a page's lines as paragraphs; a line joins the one before unless that one is short or this one indented. */
export function reflow(lines: PdfLine[]): string[] {
	const kept = lines.map((l) => ({ text: cleanText(l.text), indent: l.indent })).filter((l) => l.text !== '');
	const longest = Math.max(0, ...kept.map((l) => length(l.text)));
	const out: string[] = [];
	let open = false;
	for (const l of kept) {
		if (open && !l.indent) out[out.length - 1] = joined(out[out.length - 1], l.text);
		else out.push(l.text);
		open = length(l.text) >= FULL_LINE * longest;
	}
	return out;
}

/** Two lines of one paragraph: directly next to a CJK character, else with a space. */
function joined(a: string, b: string): string {
	return new RegExp(`[${CJK}]$`, 'u').test(a) || new RegExp(`^[${CJK}]`, 'u').test(b) ? a + b : `${a} ${b}`;
}

/** isScannedText: a page whose text has no letter at all is a scanned one (a picture of text). */
export function isScannedText(text: string): boolean {
	return !/\p{L}/u.test(text);
}

/** The slice of a pdf.js text run read here. */
export interface TextRun {
	str: string;
	hasEOL: boolean;
	/** [a, b, c, d, x, y]: the run's start on the page and its size. */
	transform: number[];
	fontName: string;
}

/** A page's lines and how many of its characters are set in vertical fonts. */
export interface PageLines {
	lines: PdfLine[];
	chars: number;
	verticalChars: number;
}

/**
 * pageLines: pdf.js's runs of a page as lines (a run with hasEOL ends one), each marked indented when it starts
 * further in than the page's lines do: further right for horizontal text, lower for a vertical column.
 */
export function pageLines(runs: TextRun[], styles: Record<string, { vertical?: boolean }>): PageLines {
	type Raw = { text: string; start: number; size: number; vertical: boolean };
	const raw: Raw[] = [];
	let cur: Raw | null = null;
	let chars = 0;
	let verticalChars = 0;
	for (const run of runs) {
		const vertical = styles[run.fontName]?.vertical === true;
		if (run.str !== '') {
			const n = length(run.str.replace(/\s/gu, ''));
			chars += n;
			if (vertical) verticalChars += n;
			const [a, b, , , x, y] = run.transform;
			const size = Math.hypot(a, b) || 1;
			if (!cur) {
				cur = { text: '', start: vertical ? -y : x, size, vertical };
				raw.push(cur);
			}
			cur.text += run.str;
		}
		if (run.hasEOL) cur = null;
	}
	const starts = (vertical: boolean) => raw.filter((r) => r.vertical === vertical).map((r) => r.start);
	const base = { true: Math.min(...starts(true)), false: Math.min(...starts(false)) };
	return {
		lines: raw.map((r) => ({
			text: r.text,
			indent: r.start - base[`${r.vertical}`] > INDENT_EM * r.size
		})),
		chars,
		verticalChars
	};
}

/** pdfPayload: the JSON of kind pdf, a page's paragraphs one per line. */
export function pdfPayload(meta: PdfMeta, pages: PdfPageText[]): PdfPayload {
	return {
		title: meta.title,
		author: meta.author,
		vertical: meta.vertical,
		pages: pages.map((p) => ({ page: p.page, label: p.label, text: p.paragraphs.join('\n') }))
	};
}
