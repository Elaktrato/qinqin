// The phone-width guard (#296): no page may scroll sideways at 360 px, and
// nothing may stick out of the viewport at the left or right. Every screen
// is checked with it (docs/wiki/Development.md, record 0007).
//
// A box that scrolls sideways on purpose (a wide table in its own
// `overflow-x: auto` wrapper, the activity heatmap) is allowed: what is
// inside a box that clips or scrolls sideways is bounded by that box, and the
// box itself is checked. The page root does not count as such a box, so a
// root with `overflow-x: hidden` cannot hide a page that is too wide.

import { expect, type Page } from '@playwright/test';

/** The phone viewport the guard is run at. */
export const PHONE = { width: 360, height: 740 } as const;

export interface SidewaysReport {
	/** The width the screen was opened at (the test's viewport). */
	screenWidth: number;
	/**
	 * window.innerWidth. On a phone (isMobile) a page that is too wide widens
	 * the layout viewport (the browser zooms out), so this is checked against
	 * the screen width, and the rest against the screen width, not this.
	 */
	innerWidth: number;
	/** document.documentElement.scrollWidth. */
	scrollWidth: number;
	/** body.scrollWidth (a body that scrolls instead of the root). */
	bodyScrollWidth: number;
	/** What sticks out, as `tag.class "text…" [left, right]`, at most 20. */
	offenders: string[];
}

/**
 * sidewaysOverflow measures the page: its scroll width against the
 * viewport, and every rendered element and text that reaches past the left
 * or right edge (by more than half a pixel) and is not inside a box that
 * clips or scrolls sideways.
 */
export function sidewaysOverflow(page: Page): Promise<SidewaysReport> {
	const screen = page.viewportSize();
	if (!screen) throw new Error('the guard needs a fixed viewport');
	return page.evaluate((vw) => {
		const root = document.documentElement;
		const body = document.body;
		const SLACK = 0.5;
		// Whether a box that clips or scrolls sideways, below the root, bounds an
		// element's box. An absolutely positioned element escapes every such box
		// up to its containing block (a visually hidden label in a scrolling table
		// widens the page unless the scroller is positioned); a fixed one escapes all.
		const insideSidewaysBox = (el: Element): boolean => {
			let position = getComputedStyle(el).position;
			for (let cur = el.parentElement; cur && cur !== body && cur !== root; cur = cur.parentElement) {
				const style = getComputedStyle(cur);
				const contains =
					position === 'absolute'
						? style.position !== 'static' || style.transform !== 'none' || style.contain.includes('layout')
						: position === 'fixed'
							? style.transform !== 'none' || style.contain.includes('layout')
							: true;
				if (!contains) continue;
				if (style.overflowX !== 'visible') return true;
				position = style.position;
			}
			return false;
		};
		/** A text node is bounded by its parent's own clipping, or by the parent's boxes. */
		const textInsideSidewaysBox = (parent: Element): boolean =>
			getComputedStyle(parent).overflowX !== 'visible' || insideSidewaysBox(parent);
		const describe = (el: Element, left: number, right: number, text?: string): string => {
			const cls =
				typeof el.className === 'string' && el.className.trim()
					? '.' + el.className.trim().split(/\s+/).join('.')
					: '';
			const sample = (text ?? el.textContent ?? '').replace(/\s+/g, ' ').trim().slice(0, 40);
			const id = el.id ? '#' + el.id : '';
			return `${el.tagName.toLowerCase()}${id}${cls} "${sample}" [${Math.round(left)}, ${Math.round(right)}]`;
		};
		const sticksOut = (r: DOMRect) => r.width > 0 && r.height > 0 && (r.left < -SLACK || r.right > vw + SLACK);

		const offenders: string[] = [];
		const reported = new Set<Element>();
		const within = (el: Element) => [...reported].some((r) => r.contains(el));
		for (const el of body.querySelectorAll('*')) {
			if (offenders.length >= 20) break;
			const style = getComputedStyle(el);
			if (style.visibility !== 'visible' || style.display === 'contents') continue;
			const r = el.getBoundingClientRect();
			// The outermost box that sticks out is reported, not each of its children.
			if (sticksOut(r) && !within(el) && !insideSidewaysBox(el)) {
				reported.add(el);
				offenders.push(describe(el, r.left, r.right));
			}
		}
		// Text that overflows its own box (a long unbroken string) is not in any element's rectangle.
		const walker = document.createTreeWalker(body, NodeFilter.SHOW_TEXT);
		const range = document.createRange();
		for (let node = walker.nextNode(); node && offenders.length < 20; node = walker.nextNode()) {
			const parent = node.parentElement;
			if (!parent || !node.textContent?.trim()) continue;
			if (getComputedStyle(parent).visibility !== 'visible') continue;
			range.selectNodeContents(node);
			const r = range.getBoundingClientRect();
			if (sticksOut(r) && !within(parent) && !textInsideSidewaysBox(parent)) {
				reported.add(parent);
				offenders.push(describe(parent, r.left, r.right, node.textContent));
			}
		}
		return {
			screenWidth: vw,
			innerWidth: window.innerWidth,
			scrollWidth: root.scrollWidth,
			bodyScrollWidth: body.scrollWidth,
			offenders
		};
	}, screen.width);
}

/**
 * expectNoSidewaysScroll fails when the page scrolls sideways or anything
 * sticks out of the viewport at the side. `where` names the screen in the
 * failure message.
 */
export async function expectNoSidewaysScroll(page: Page, where: string): Promise<void> {
	const report = await sidewaysOverflow(page);
	expect(report.offenders, `${where}: elements sticking out of the ${report.screenWidth} px screen`).toEqual([]);
	expect(report.innerWidth, `${where}: the page widened the phone's viewport (zoomed out)`).toBe(report.screenWidth);
	expect(report.scrollWidth, `${where}: the page scrolls sideways`).toBeLessThanOrEqual(report.innerWidth);
	expect(report.bodyScrollWidth, `${where}: the body scrolls sideways`).toBeLessThanOrEqual(report.innerWidth);
}

/** The longest label the wrapped-action guard checks (#489): a short action never needs a second line. */
export const SHORT_ACTION = 12;

/**
 * wrappedActions finds action labels that break where they should not (#489). Two checks on every rendered button,
 * link, tab, menu item and labelled mark (role="img", a course path's step):
 * - short: an action whose whole text is at most SHORT_ACTION characters, one of whose text pieces lies on more
 *   than one line although the label fits on one line in the room its container gives it: squeezed by what sits
 *   beside it. In Japanese and Chinese a line may break between any two characters, so a label squeezed by a long
 *   title beside it ends up as 変 / 更. A link inside running text (display: inline) wraps with its sentence, and a
 *   label wider than its own grid cell (a tile) has no room to keep, so neither counts.
 * - split: a word of a spaced script (Latin, Greek, Cyrillic, Hangul) broken between two letters without
 *   hyphenation (`hyphens: auto`, which breaks a word properly at a hyphen), where the word is narrower than the
 *   phone's text column and so could have had a line of its own ("Gramma / tik"). A word wider than the column (a
 *   120-character id) may still break anywhere: that is the last resort that keeps the page from scrolling sideways.
 * Text a screen reader alone reads (clipped to a pixel) and vertical text are left out. Reported as
 * `tag.class "text" (n lines)` or `tag.class "text" (word split: "word")`, at most 20.
 */
export function wrappedActions(page: Page): Promise<string[]> {
	return page.evaluate((limit) => {
		const offenders: string[] = [];
		const range = document.createRange();
		/** The text column of a 360 px phone: the screen less its 16 px gutters. */
		const column = window.innerWidth - 32;
		const spaced = /[\p{Script=Latin}\p{Script=Greek}\p{Script=Cyrillic}\p{Script=Hangul}]/u;
		const wordChar = /[\p{L}\p{M}\p{N}]/u;
		const actions = document.body.querySelectorAll(
			'button, a[href], [role="button"], [role="link"], [role="tab"], [role="menuitem"], [role="img"], summary'
		);
		const describe = (el: Element, text: string, what: string): string => {
			const cls =
				typeof el.className === 'string' && el.className.trim()
					? '.' + el.className.trim().split(/\s+/).join('.')
					: '';
			return `${el.tagName.toLowerCase()}${cls} "${text.slice(0, 40)}" (${what})`;
		};
		/** The line tops of a range's rectangles: a new line starts at least half a line below the last one's top. */
		const lineTops = (rects: DOMRectList): number[] => {
			const tops: number[] = [];
			for (const r of rects) {
				if (r.width === 0 || r.height === 0) continue;
				if (!tops.some((top) => Math.abs(top - r.top) < r.height / 2)) tops.push(r.top);
			}
			return tops;
		};
		/** The first word of a text node broken between two letters without hyphenation, if any. */
		const splitWord = (node: Text, hyphens: string): string | null => {
			const text = node.data;
			if (hyphens === 'auto' || text.length > 400) return null;
			let prevTop: number | null = null;
			let prevHeight = 0;
			let prevIndex = -1;
			for (let i = 0; i < text.length; i++) {
				range.setStart(node, i);
				range.setEnd(node, i + 1);
				// The character's own box: its last rectangle (a range at the start of a line can also hold the hyphen a
				// soft hyphen draws at the end of the line before).
				const rects = [...range.getClientRects()].filter((x) => x.width > 0 || x.height > 0);
				const r = rects[rects.length - 1];
				if (!r) continue;
				if (prevTop !== null && Math.abs(r.top - prevTop) >= Math.max(r.height, prevHeight) / 2) {
					const before = text[prevIndex];
					const after = text[i];
					// Two letters with nothing between them: a soft hyphen (\u00ad) or a hyphen between them is a proper break.
					const between = text.slice(prevIndex + 1, i);
					if (
						between === '' &&
						spaced.test(before) &&
						spaced.test(after) &&
						wordChar.test(before) &&
						wordChar.test(after)
					) {
						let a = i - 1;
						let b = i + 1;
						while (a > 0 && wordChar.test(text[a - 1])) a--;
						while (b < text.length && wordChar.test(text[b])) b++;
						let width = 0;
						for (let j = a; j < b; j++) {
							range.setStart(node, j);
							range.setEnd(node, j + 1);
							width += range.getBoundingClientRect().width;
						}
						if (width <= column) return text.slice(a, b);
					}
				}
				prevTop = r.top;
				prevHeight = r.height;
				prevIndex = i;
			}
			return null;
		};
		/**
		 * Whether a block-level action would fit on one line in the room its container gives it. The room is the
		 * content box of the nearest block that is not a flex container (flex items share their line, so a long title
		 * beside the action takes from it), or the grid cell it sits in (a tile's cell is all it has). An inline link
		 * wraps with its text and is never squeezed.
		 */
		const squeezed = (el: Element): boolean => {
			if (!(el instanceof HTMLElement) || getComputedStyle(el).display === 'inline') return false;
			let room = Infinity;
			for (let cur: Element = el, p = el.parentElement; p; cur = p, p = p.parentElement) {
				const style = getComputedStyle(p);
				if (style.display === 'contents') continue;
				if (style.display.includes('grid')) {
					room = cur.getBoundingClientRect().width;
					break;
				}
				if (style.display.includes('flex')) continue;
				room = p.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight);
				break;
			}
			const saved = el.style.cssText;
			el.style.whiteSpace = 'nowrap';
			el.style.width = 'max-content';
			el.style.maxWidth = 'none';
			el.style.flexShrink = '0';
			const oneLine = el.getBoundingClientRect().width;
			el.style.cssText = saved;
			return oneLine <= room + 0.5;
		};
		for (const el of actions) {
			if (offenders.length >= 20) break;
			const text = (el.textContent ?? '').replace(/\s+/g, ' ').trim();
			if (text.length === 0) continue;
			const short = [...text].length <= limit;
			const walker = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
			let lines = 1;
			let split: string | null = null;
			for (let node = walker.nextNode() as Text | null; node; node = walker.nextNode() as Text | null) {
				const parent = node.parentElement;
				if (!parent || !node.data.trim()) continue;
				const style = getComputedStyle(parent);
				if (style.visibility !== 'visible' || !style.writingMode.startsWith('horizontal')) continue;
				// Visually hidden text (a 1 px clipped box) wraps by design.
				const box = parent.getBoundingClientRect();
				if (box.width <= 1 || box.height <= 1) continue;
				range.selectNodeContents(node);
				const tops = lineTops(range.getClientRects());
				if (short) lines = Math.max(lines, tops.length);
				if (tops.length > 1 && split === null) split = splitWord(node, style.hyphens);
			}
			if (lines > 1 && !squeezed(el)) lines = 1;
			if (lines > 1) offenders.push(describe(el, text, `${lines} lines`));
			else if (split !== null) offenders.push(describe(el, text, `word split: "${split}"`));
		}
		return offenders;
	}, SHORT_ACTION);
}

/** expectNoWrappedActions fails when an action label breaks where it should not (#489); `where` names the screen. */
export async function expectNoWrappedActions(page: Page, where: string): Promise<void> {
	expect(await wrappedActions(page), `${where}: action labels broken across lines`).toEqual([]);
}
