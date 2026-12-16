// What the touch suite (suites/touch.mjs) checks on a pad under real touches (#37, #594): the in-page counters and
// the pure reading of them. Pure: no adb, no DevTools, so touchcheck.test.mjs runs them without an emulator.
//
// "Nothing scrolls" means nothing scrolls WHILE a finger is on the pad. Scrolls outside a stroke are recorded but are
// not the pad's: the driver's own scrollIntoView that brings the pad on screen, and the page's reaction once a card is
// done (the suggested grade button takes focus, the card's height changes). Until #594 the counters were installed
// before the driver's scrollIntoView and counted every scroll event of the page, so a writing card taller than the
// screen failed with "the page scrolled" although the strokes moved nothing.
import { jsLiteral } from './jsLiteral.mjs';

/**
 * INSTRUMENT: installs counters on every element matching `sel` and on the page; returns the state before the
 * strokes. A scroll event while a pointer is down on a pad counts as `scrollsDuringStroke`; each stroke also compares
 * the page's scroll position and the pad's place at pointerdown and at pointerup (capture phase, before the page
 * handles the up), so a scroll whose event comes a frame late still counts (`movedDuringStroke`).
 */
export const INSTRUMENT = (sel) => `(() => {
	const els = [...document.querySelectorAll(${jsLiteral(sel)})];
	const el = els[0];
	const c = { down: 0, move: 0, up: 0, cancel: 0, types: [], contextmenu: 0, selectionchange: 0, scrolls: 0, scrollsDuringStroke: 0, movedDuringStroke: 0, scrolled: [], touchmovePrevented: 0 };
	window.__t = c;
	const active = new Map();
	const where = (pad) => ({ x: scrollX, y: scrollY, top: pad.getBoundingClientRect().top });
	const name = (t) => t === document || t === window ? 'document' : t && t.tagName ? t.tagName.toLowerCase() + (t.id ? '#' + t.id : '') + (typeof t.className === 'string' && t.className.trim() ? '.' + t.className.trim().split(/\\s+/).join('.') : '') : String(t);
	for (const pad of els) {
		pad.addEventListener('pointerdown', (e) => { c.down++; active.set(e.pointerId, { pad, at: where(pad) }); if (!c.types.includes(e.pointerType)) c.types.push(e.pointerType); }, true);
		pad.addEventListener('pointermove', (e) => { c.move++; if (!c.types.includes(e.pointerType)) c.types.push(e.pointerType); }, true);
		const end = (kind) => (e) => {
			c[kind]++;
			const s = active.get(e.pointerId);
			active.delete(e.pointerId);
			if (!s) return;
			const now = where(s.pad);
			if (now.x !== s.at.x || now.y !== s.at.y || Math.abs(now.top - s.at.top) > 1) c.movedDuringStroke++;
		};
		pad.addEventListener('pointerup', end('up'), true);
		pad.addEventListener('pointercancel', end('cancel'), true);
	}
	document.addEventListener('contextmenu', () => c.contextmenu++, true);
	document.addEventListener('selectionchange', () => c.selectionchange++, true);
	addEventListener('scroll', (e) => {
		c.scrolls++;
		const during = active.size > 0;
		if (during) c.scrollsDuringStroke++;
		if (c.scrolled.length < 8) c.scrolled.push({ target: name(e.target), during, scrollY });
	}, true);
	return { pads: els.length, touchAction: el ? getComputedStyle(el).touchAction : null, userSelect: el ? getComputedStyle(el).userSelect : null, overscroll: getComputedStyle(document.documentElement).overscrollBehaviorY, scrollY };
})()`;

/** READ: the counters now. */
export const READ = `({ ...window.__t, selection: String(getSelection()), scrollY })`;

/**
 * BOX: the box of the `index`th match of `sel` in viewport CSS px. With `center`, first scrolls it to the middle of
 * the screen (a stroke must start on the pad, so the pad must be on screen).
 */
export const BOX = (sel, { index = 0, center = false } = {}) =>
	`(() => { const el = document.querySelectorAll(${jsLiteral(sel)})[${index}]; if (!el) return null; ${center ? "el.scrollIntoView({ block: 'center' }); " : ''}const r = el.getBoundingClientRect(); return { x: r.left, y: r.top, w: r.width, h: r.height }; })()`;

/** sameBox: two boxes within half a CSS pixel of each other (a pad that stopped moving). */
export const sameBox = (a, b) =>
	!!a && !!b && ['x', 'y', 'w', 'h'].every((k) => Math.abs(a[k] - b[k]) <= 0.5) && a.w > 0 && a.h > 0;

/**
 * padProblems: what went wrong on the pads, as sentences (empty when all held). `before` is INSTRUMENT's answer,
 * `t` READ's after the strokes, `strokes` how many strokes were drawn.
 */
export function padProblems(before, t, strokes) {
	const problems = [];
	if (before.touchAction !== 'none') problems.push(`touch-action ${before.touchAction}`);
	if (t.down < strokes || t.up < strokes) problems.push(`pointer events: ${jsLiteral(t)}`);
	if (t.cancel > 0) problems.push(`pointercancel fired ${t.cancel} times`);
	if (!t.types.every((x) => x === 'touch')) problems.push(`pointer types ${t.types}`);
	if (t.scrollsDuringStroke > 0 || t.movedDuringStroke > 0)
		problems.push(
			`the page scrolled during the strokes (${t.scrollsDuringStroke} scroll events, ${t.movedDuringStroke} strokes moved the page: ${jsLiteral(t.scrolled)})`
		);
	if (t.selection !== '' || t.contextmenu > 0)
		problems.push(`selection "${t.selection}" / context menu ${t.contextmenu}`);
	return problems;
}
