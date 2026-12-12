// Text inside a lookup popup that Shift+hover can look up is marked with
// data-scan="<language>" (cross-references, glosses with Han or kana). This
// maps a caret inside a popup to that region's text and the caret's
// code-point offset in it, the input lookupAt takes. It reads only the node
// tree (no layout), so it runs under vitest with a stand-in tree.
import { utf16ToCodePoint } from './lookup';

const TEXT_NODE = 3;
const ELEMENT_NODE = 1;

export interface ScanTarget {
	/** The innermost data-scan element around the caret. */
	element: HTMLElement;
	text: string;
	/** Code-point offset of the caret in `text`. */
	offset: number;
	/** The data-scan value: the language to look the text up in. */
	lang: string;
}

// A rich gloss (Yomitan structured content) renders ruby, line breaks and
// blocks: a ruby reading is not part of the text, and a line break or the end
// of a block ends a line, so a word never runs on into the next line or cell.
const SKIPPED = new Set(['RT', 'RP']);
const BLOCKS = new Set([
	'DIV',
	'P',
	'LI',
	'UL',
	'OL',
	'TABLE',
	'TR',
	'TD',
	'TH',
	'THEAD',
	'TBODY',
	'TFOOT',
	'DETAILS',
	'SUMMARY'
]);

// The text of `region` and the UTF-16 position of the caret in it: null for
// a caret outside the region or on text the region leaves out (a reading).
function readRegion(region: Node, caretNode: Node, caretOffset: number): { text: string; caret: number } | null {
	let text = '';
	let caret: number | null = null;
	const walk = (node: Node, skipped: boolean) => {
		if (node.nodeType === TEXT_NODE) {
			const value = node.nodeValue ?? '';
			if (node === caretNode)
				caret = skipped ? -1 : text.length + Math.min(Math.max(0, caretOffset), value.length);
			if (!skipped) text += value;
			return;
		}
		if (node.nodeType !== ELEMENT_NODE) return;
		const name = (node.nodeName ?? '').toUpperCase();
		const skip = skipped || SKIPPED.has(name);
		const children = Array.from(node.childNodes);
		children.forEach((child, i) => {
			if (node === caretNode && i === caretOffset) caret = skip ? -1 : text.length;
			walk(child, skip);
		});
		if (node === caretNode && caret === null) caret = skip ? -1 : text.length;
		if (skip) return;
		if (name === 'BR') text += '\n';
		else if (BLOCKS.has(name) && text !== '' && !text.endsWith('\n')) text += '\n';
	};
	walk(region, false);
	if (caret === null || caret < 0) return null;
	return { text, caret };
}

/**
 * scanTarget finds the innermost data-scan element holding the caret
 * (caretNode, caretOffset as caretPositionFromPoint reports it) inside
 * `root`, and returns its full text with the caret's code-point offset.
 * Null when the caret is in no scan region of `root`.
 */
export function scanTarget(root: HTMLElement, caretNode: Node, caretOffset: number): ScanTarget | null {
	let region: Element | null = null;
	for (let n: Node | null = caretNode; n; n = n.parentNode) {
		if (!region && n.nodeType === ELEMENT_NODE && (n as Element).getAttribute('data-scan') !== null) {
			region = n as Element;
		}
		if (n === root) {
			if (!region) return null;
			const read = readRegion(region, caretNode, caretOffset);
			if (!read) return null;
			return {
				element: region as HTMLElement,
				text: read.text,
				offset: utf16ToCodePoint(read.text, read.caret),
				lang: region.getAttribute('data-scan') ?? ''
			};
		}
	}
	return null;
}
