// The page side of the add-on (#58): from the text node under the pointer to the one sentence the frame may see.
// The text of the hovered character's block (its paragraph on most pages) is read as runs, one per text node, as the
// reader reads a paragraph; the reader's sentence rule (sentenceSpan) cuts the sentence around the character.

import { hoverable } from '../lookup';
import { locate, offsetFromRun, paragraphString, sliceCodePoints, type Run } from '../paragraphText';
import { sentenceSpan } from '../sentence';

/** The hovered sentence, the hovered code point in it, and where the sentence starts in the runs (code points). */
export interface PageCut {
	sentence: string;
	offset: number;
	start: number;
}

/** cutSentence: the sentence around UTF-16 offset `utf16` of run `runIndex`; null when nothing there is looked up. */
export function cutSentence(runs: readonly Run[], runIndex: number, utf16: number): PageCut | null {
	const run = runs[runIndex];
	if (run === undefined || utf16 < 0 || utf16 >= run.text.length) return null;
	const paragraph = paragraphString([...runs]);
	const at = offsetFromRun([...runs], runIndex, utf16);
	// The page does not know the workspace's language: every letter may look up, and the frame checks its language.
	if (!hoverable(sliceCodePoints(paragraph, at, at + 1), '*')) return null;
	const span = sentenceSpan(paragraph, at, at + 1);
	if (at < span.start || at >= span.end) return null;
	return { sentence: sliceCodePoints(paragraph, span.start, span.end), offset: at - span.start, start: span.start };
}

/** Elements whose text is never page text to look up in (scripts, styles, form fields, ruby readings). */
const SKIP = new Set(['SCRIPT', 'STYLE', 'NOSCRIPT', 'TEMPLATE', 'TEXTAREA', 'INPUT', 'SELECT', 'RT', 'RP']);

/** How many UTF-16 units of the block are read on each side of the hovered node (a sentence is at most 200 code points). */
const READ_AROUND = 1000;

function isInline(el: Element): boolean {
	const view = el.ownerDocument.defaultView;
	const display = view ? view.getComputedStyle(el).display : '';
	return display === 'inline' || display === 'contents' || display.startsWith('ruby');
}

/** The nearest ancestor of `node` that is not inline: the block whose text is the paragraph. */
export function blockOf(node: Node): Element | null {
	let el = node.parentElement;
	while (el !== null && el.parentElement !== null && isInline(el)) el = el.parentElement;
	return el;
}

/** Whether `node` sits in a left-out element below `top` (null: anywhere above it). */
function skipped(node: Node, top: Element | null): boolean {
	for (let el = node.parentElement; el !== null && el !== top; el = el.parentElement)
		if (SKIP.has(el.tagName)) return true;
	return false;
}

/** The text nodes of a block around `hit` and the index of `hit` among them. */
export interface PageRuns {
	nodes: Text[];
	runs: Run[];
	index: number;
}

/**
 * pageRuns reads the text nodes of `hit`'s block in document order, at most READ_AROUND UTF-16 units on each side
 * of `hit`, leaving out scripts, form fields and ruby readings. Null when `hit` is itself left out. The walk starts at
 * `hit` and goes outward, so a probe costs the text it reads, not the size of the block.
 */
export function pageRuns(hit: Text): PageRuns | null {
	if (skipped(hit, null)) return null;
	const block = blockOf(hit);
	if (block === null) return null;
	// Elements are shown only to be filtered: a left-out element is rejected with its whole subtree, others are passed
	// through, so the walk steps over a skipped subtree at once and yields text nodes only.
	const walker = hit.ownerDocument.createTreeWalker(block, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT, {
		acceptNode: (n) =>
			n.nodeType !== Node.ELEMENT_NODE
				? NodeFilter.FILTER_ACCEPT
				: SKIP.has((n as Element).tagName)
					? NodeFilter.FILTER_REJECT
					: NodeFilter.FILTER_SKIP
	});
	const before: Text[] = [];
	walker.currentNode = hit;
	for (let n = walker.previousNode(), len = 0; n !== null && len < READ_AROUND; n = walker.previousNode()) {
		before.push(n as Text);
		len += (n as Text).data.length;
	}
	const after: Text[] = [];
	walker.currentNode = hit;
	for (let n = walker.nextNode(), len = 0; n !== null && len < READ_AROUND; n = walker.nextNode()) {
		after.push(n as Text);
		len += (n as Text).data.length;
	}
	const nodes = [...before.reverse(), hit, ...after];
	return { nodes, runs: nodes.map((n) => ({ text: n.data })), index: before.length };
}

/** rangeOf: the DOM range of code points [start, end) of the runs' text, or null when the runs are empty. */
export function rangeOf(page: PageRuns, start: number, end: number): Range | null {
	if (page.nodes.length === 0) return null;
	const a = locate(page.runs, start);
	const b = locate(page.runs, end);
	const range = page.nodes[0].ownerDocument.createRange();
	range.setStart(page.nodes[a.runIndex], a.utf16Offset);
	range.setEnd(page.nodes[b.runIndex], b.utf16Offset);
	return range;
}
