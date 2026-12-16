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
	const pointer = (type, pointerId = 1, target = pad) => {
		const e = new Event(type, { bubbles: true });
		Object.assign(e, { pointerId, pointerType: 'touch' });
		target.dispatchEvent(e);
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

	it("ends a stroke on pointercancel: a scroll after it is not the stroke's, a move during it is", () => {
		window.eval(INSTRUMENT('canvas.ink'));
		let top = 300;
		pad.getBoundingClientRect = () => ({ top, left: 0, width: 100, height: 100 });
		pointer('pointerdown');
		top = 250; // the browser took the gesture over and panned
		pointer('pointercancel');
		scroll();
		const t = window.eval(READ);
		expect(t).toMatchObject({ down: 1, up: 0, cancel: 1, scrollsDuringStroke: 0, movedDuringStroke: 1 });
		expect(padProblems(ok, t, 1)).toEqual(
			expect.arrayContaining(['pointercancel fired 1 times', expect.stringMatching(/1 strokes moved the page/)])
		);
	});

	it('counts strokes on every pad (the writing card has two), each against its own pad', () => {
		document.body.innerHTML =
			'<canvas class="ink" id="a"></canvas><canvas class="ink" id="b"></canvas><div class="other"></div>';
		const [a, b] = document.querySelectorAll('canvas.ink');
		const before = window.eval(INSTRUMENT('canvas.ink'));
		expect(before.pads).toBe(2);
		pointer('pointerdown', 1, a);
		pointer('pointerup', 1, a);
		scroll(); // between the strokes
		pointer('pointerdown', 2, b);
		scroll(); // while a finger is on the second pad
		pointer('pointerup', 2, b);
		pointer('pointerdown', 3, document.querySelector('.other')); // not a pad: not counted
		const t = window.eval(READ);
		expect(t).toMatchObject({ down: 2, up: 2, scrolls: 2, scrollsDuringStroke: 1 });
		expect(t.scrolled.map((s) => s.during)).toEqual([false, true]);
	});

	it("catches a scroll of an inner element (scroll events do not bubble) in the window's capture listener", () => {
		document.body.innerHTML = '<div id="sheet" class="body scroll"><canvas class="ink"></canvas></div>';
		pad = document.querySelector('canvas.ink');
		window.eval(INSTRUMENT('canvas.ink'));
		pointer('pointerdown');
		document.getElementById('sheet').dispatchEvent(new Event('scroll', { bubbles: false }));
		pointer('pointerup');
		const t = window.eval(READ);
		expect(t).toMatchObject({ scrolls: 1, scrollsDuringStroke: 1 });
		expect(t.scrolled[0]).toMatchObject({ target: 'div#sheet.body.scroll', during: true });
		expect(padProblems(ok, t, 1)[0]).toMatch(/div#sheet\.body\.scroll/);
	});

	it('BOX answers null for a missing element and a box for one', () => {
		expect(window.eval(BOX('.nothing'))).toBeNull();
		expect(window.eval(BOX('canvas.ink'))).toEqual({ x: 0, y: 0, w: 0, h: 0 });
	});
});
