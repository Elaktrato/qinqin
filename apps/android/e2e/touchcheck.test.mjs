// The touch suite's pad counters and their reading (#37, #594): only a scroll while a finger is on a pad fails.
// @vitest-environment jsdom
import { beforeEach, describe, expect, it } from 'vitest';
import { BOX, INSTRUMENT, READ, padProblems, sameBox } from './touchcheck.mjs';

const ok = { pads: 1, touchAction: 'none', userSelect: 'none', overscroll: 'auto', scrollY: 0 };
const events = (over = {}) => ({
	down: 2,
	move: 6,
	up: 2,
	cancel: 0,
	types: ['touch'],
	contextmenu: 0,
	selectionchange: 0,
	scrolls: 0,
	scrollsDuringStroke: 0,
	movedDuringStroke: 0,
	scrolled: [],
	selection: '',
	scrollY: 0,
	...over
});

describe('padProblems', () => {
	it('passes two clean strokes', () => {
		expect(padProblems(ok, events(), 2)).toEqual([]);
	});

	it('passes scrolls outside the strokes (the card done focusing its grade, the driver bringing the pad on screen)', () => {
		// The extended run of 2026-12-16 on develop: two scroll events, none while a finger was down, window scrollY 0.
		const t = events({
			scrolls: 2,
			scrolled: [
				{ target: 'document', during: false, scrollY: 40 },
				{ target: 'document', during: false, scrollY: 0 }
			]
		});
		expect(padProblems(ok, t, 2)).toEqual([]);
	});

	it('fails a scroll while a finger is on the pad, and a stroke that moved the page', () => {
		expect(padProblems(ok, events({ scrolls: 1, scrollsDuringStroke: 1 }), 2)[0]).toMatch(
			/the page scrolled during the strokes \(1 scroll events, 0 strokes/
		);
		expect(padProblems(ok, events({ movedDuringStroke: 1 }), 2)[0]).toMatch(/1 strokes moved the page/);
	});

	it('fails a pad that lets the browser pan, missing pointer events, mouse events, a selection', () => {
		expect(padProblems({ ...ok, touchAction: 'auto' }, events(), 2)).toEqual(['touch-action auto']);
		expect(padProblems(ok, events({ cancel: 1 }), 2)).toEqual(['pointercancel fired 1 times']);
		expect(padProblems(ok, events({ up: 1 }), 2)[0]).toMatch(/^pointer events/);
		expect(padProblems(ok, events({ types: ['touch', 'mouse'] }), 2)).toEqual(['pointer types touch,mouse']);
		expect(padProblems(ok, events({ selection: '十' }), 2)).toEqual(['selection "十" / context menu 0']);
	});
});

describe('sameBox', () => {
	const box = { x: 66.8, y: 298, w: 278.4, h: 278.4 };
	it('holds within half a pixel, not across a move or for a missing or empty box', () => {
		expect(sameBox(box, { ...box, y: 298.3 })).toBe(true);
		expect(sameBox(box, { ...box, y: 290 })).toBe(false);
		expect(sameBox(null, box)).toBe(false);
		expect(sameBox({ ...box, w: 0 }, { ...box, w: 0 })).toBe(false);
	});
});

describe('INSTRUMENT in a page', () => {
	let pad;
	const pointer = (type, pointerId = 1) => {
		const e = new Event(type, { bubbles: true });
		Object.assign(e, { pointerId, pointerType: 'touch' });
		pad.dispatchEvent(e);
	};
	const scroll = () => document.dispatchEvent(new Event('scroll'));

	beforeEach(() => {
		document.body.innerHTML = '<div class="pad" style="touch-action: none"><canvas class="ink"></canvas></div>';
		pad = document.querySelector('canvas.ink');
		delete window.__t;
	});

	it("counts a scroll as the stroke's only while a pointer is down", () => {
		const before = window.eval(INSTRUMENT('canvas.ink'));
		expect(before.pads).toBe(1);
		scroll(); // the driver or the page, before the stroke
		pointer('pointerdown');
		pointer('pointermove');
		scroll(); // during the stroke
		pointer('pointerup');
		scroll(); // after: the card is done
		const t = window.eval(READ);
		expect(t).toMatchObject({ down: 1, move: 1, up: 1, scrolls: 3, scrollsDuringStroke: 1, movedDuringStroke: 0 });
		expect(t.scrolled.map((s) => s.during)).toEqual([false, true, false]);
	});

	it('counts a stroke during which the pad moved on screen', () => {
		window.eval(INSTRUMENT('canvas.ink'));
		let top = 300;
		pad.getBoundingClientRect = () => ({ top, left: 0, width: 100, height: 100 });
		pointer('pointerdown');
		top = 260; // the page moved under the finger; its scroll event comes a frame late
		pointer('pointerup');
		expect(window.eval(READ).movedDuringStroke).toBe(1);
	});

	it('BOX answers null for a missing element and a box for one', () => {
		expect(window.eval(BOX('.nothing'))).toBeNull();
		expect(window.eval(BOX('canvas.ink'))).toEqual({ x: 0, y: 0, w: 0, h: 0 });
	});
});
