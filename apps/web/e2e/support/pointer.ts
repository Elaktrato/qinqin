// Pointing at text the way a reader does: the lookup popup opens on hover,
// from the character under the pointer.

import type { Locator, Page } from '@playwright/test';

/** The viewport box of the first occurrence of `text` inside `container`. */
export async function boxOf(
	container: Locator,
	text: string
): Promise<{ x: number; y: number; width: number; height: number }> {
	// The text may run over several text nodes (a word cut around a Russian stress mark, #719): it is found in their
	// joined text and the range spans the nodes it covers.
	const box = await container.evaluate((el, needle) => {
		const walker = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
		const nodes: { node: Text; start: number }[] = [];
		let joined = '';
		for (let node = walker.nextNode(); node; node = walker.nextNode()) {
			nodes.push({ node: node as Text, start: joined.length });
			joined += (node as Text).data;
		}
		const at = joined.indexOf(needle);
		if (at < 0) return null;
		const end = at + needle.length;
		// The node holding `offset` (an end offset: the node it ends in, not the next one it starts).
		const place = (offset: number, last: boolean) => {
			let i = 0;
			while (i + 1 < nodes.length && (last ? nodes[i + 1].start < offset : nodes[i + 1].start <= offset)) i++;
			return { node: nodes[i].node, offset: offset - nodes[i].start };
		};
		const from = place(at, false);
		const to = place(end, true);
		const range = document.createRange();
		range.setStart(from.node, from.offset);
		range.setEnd(to.node, to.offset);
		const r = range.getBoundingClientRect();
		return { x: r.x, y: r.y, width: r.width, height: r.height };
	}, text);
	if (box === null) throw new Error(`${text} is not in the text`);
	return box;
}

/** The centre of the first occurrence of `text` inside `container`. */
export async function centreOf(container: Locator, text: string): Promise<{ x: number; y: number }> {
	const box = await boxOf(container, text);
	return { x: box.x + box.width / 2, y: box.y + box.height / 2 };
}

/** Moves the mouse onto `text`. */
export async function pointAt(page: Page, container: Locator, text: string): Promise<void> {
	const { x, y } = await centreOf(container, text);
	await page.mouse.move(x - 40, y);
	await page.mouse.move(x, y, { steps: 4 });
}

/** Taps `text` inside `container` the way a phone reader does: the lookup sheet opens from the character tapped. */
export async function tapAt(container: Locator, text: string): Promise<void> {
	const box = await container.boundingBox();
	if (box === null) throw new Error(`the text holding ${text} is not rendered`);
	const { x, y } = await centreOf(container, text);
	await container.tap({ position: { x: x - box.x, y: y - box.y } });
}
