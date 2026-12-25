import { describe, expect, it, vi } from 'vitest';
import { createInkPointer, type InkPointerEvent, type InkSurface } from './inkPointer';
import type { Pt } from './strokes';

function surface(): InkSurface & { captured: number[] } {
	const captured: number[] = [];
	return {
		captured,
		getBoundingClientRect: () => ({ left: 0, top: 0, width: 100, height: 100 }),
		setPointerCapture: (id) => {
			captured.push(id);
		}
	};
}

function ev(x: number, y: number, over: Partial<InkPointerEvent> = {}): InkPointerEvent {
	return {
		pointerId: 1,
		isPrimary: true,
		pointerType: 'pen',
		button: 0,
		clientX: x,
		clientY: y,
		preventDefault: () => {},
		...over
	};
}

function setup(enabled = () => true) {
	const pad = surface();
	const strokes: Pt[][] = [];
	const onInk = vi.fn();
	const pen = createInkPointer({ surface: () => pad, enabled, onStroke: (ink) => strokes.push(ink), onInk });
	return { pad, strokes, onInk, pen };
}

describe('createInkPointer', () => {
	it('reports one stroke in pad units from down to up', () => {
		const { pad, strokes, onInk, pen } = setup();
		pen.down(ev(10, 20));
		pen.move(ev(30, 40));
		expect(pen.live).toEqual([
			{ x: 0.1, y: 0.2 },
			{ x: 0.3, y: 0.4 }
		]);
		pen.up(ev(50, 60));
		expect(strokes).toEqual([
			[
				{ x: 0.1, y: 0.2 },
				{ x: 0.3, y: 0.4 },
				{ x: 0.5, y: 0.6 }
			]
		]);
		expect(pen.live).toEqual([]);
		expect(pad.captured).toEqual([1]);
		expect(onInk).toHaveBeenCalledTimes(3);
	});

	it('reads coalesced moves when the browser has them', () => {
		const { strokes, pen } = setup();
		pen.down(ev(0, 0));
		pen.move(
			ev(99, 99, {
				getCoalescedEvents: () => [
					{ clientX: 10, clientY: 10 },
					{ clientX: 20, clientY: 20 }
				]
			})
		);
		pen.up(ev(20, 20));
		expect(strokes[0]).toEqual([
			{ x: 0, y: 0 },
			{ x: 0.1, y: 0.1 },
			{ x: 0.2, y: 0.2 }
		]);
	});

	it('ignores a second pointer while one draws, and touch once a pen was seen', () => {
		const { strokes, pen } = setup();
		pen.down(ev(10, 10));
		pen.down(ev(80, 80, { pointerId: 2 }));
		pen.move(ev(90, 90, { pointerId: 2 }));
		pen.up(ev(20, 20));
		pen.down(ev(50, 50, { pointerId: 3, pointerType: 'touch' }));
		pen.up(ev(60, 60, { pointerId: 3, pointerType: 'touch' }));
		expect(strokes).toEqual([
			[
				{ x: 0.1, y: 0.1 },
				{ x: 0.2, y: 0.2 }
			]
		]);
	});

	it('restarts when the same pointer goes down again without an up', () => {
		const { strokes, pen } = setup();
		pen.down(ev(10, 10));
		pen.down(ev(40, 40));
		pen.up(ev(50, 50));
		expect(strokes).toEqual([
			[
				{ x: 0.4, y: 0.4 },
				{ x: 0.5, y: 0.5 }
			]
		]);
	});

	it('drops the stroke on cancel and reset, and draws nothing while off', () => {
		let on = true;
		const { strokes, pen } = setup(() => on);
		pen.down(ev(10, 10));
		pen.cancel(ev(10, 10));
		pen.up(ev(20, 20));
		pen.down(ev(10, 10));
		pen.reset();
		expect(pen.live).toEqual([]);
		pen.up(ev(20, 20));
		on = false;
		pen.down(ev(10, 10));
		pen.up(ev(20, 20));
		expect(strokes).toEqual([]);
	});
});
