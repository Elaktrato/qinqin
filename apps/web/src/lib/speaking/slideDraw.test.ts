import { describe, expect, it } from 'vitest';
import { drawOverlay, drawTrack, heard, type Ink } from './slideDraw';

/** A 2D context that records each bar (roundRect) with the alpha and the way it was painted. */
function recorder() {
	const bars: { x: number; h: number; alpha: number; paint?: 'fill' | 'stroke'; colour?: string }[] = [];
	const lines: number[] = [];
	const ctx = {
		globalAlpha: 1,
		fillStyle: '',
		strokeStyle: '',
		lineWidth: 1,
		lineCap: '',
		lineJoin: '',
		setTransform: () => undefined,
		clearRect: () => undefined,
		setLineDash: () => undefined,
		beginPath: () => undefined,
		moveTo: () => undefined,
		lineTo: (x: number) => lines.push(x),
		roundRect: (x: number, _y: number, _w: number, h: number) => bars.push({ x, h, alpha: ctx.globalAlpha }),
		fill: () => Object.assign(bars[bars.length - 1] ?? {}, { paint: 'fill', colour: ctx.fillStyle }),
		stroke: () => {
			const last = bars[bars.length - 1];
			if (last && !last.paint) Object.assign(last, { paint: 'stroke', colour: ctx.strokeStyle });
		}
	};
	return { ctx: ctx as unknown as CanvasRenderingContext2D, bars, lines };
}

const ink: Ink = { model: 'grey', take: 'teal', rule: 'black' };
const size = { width: 100, height: 40, dpr: 1 };
const axis = { from: 0, to: 1 };

describe('the voice-message bars (#492)', () => {
	it('counts a bar as heard once the play head passes its middle', () => {
		expect(heard(0, 0.1, null)).toBe(false);
		expect(heard(0, 0.1, 0.04)).toBe(false);
		expect(heard(0, 0.1, 0.05)).toBe(true);
	});

	it('draws one rounded bar per level, as tall as its level, a silent one still visible', () => {
		const r = recorder();
		drawTrack(r.ctx, size, ink, {
			track: 'take',
			voice: { bars: new Float32Array([0, 0.5, 1]), contour: null },
			step: 0.05,
			shift: 0,
			axis,
			top: null,
			head: null
		});
		expect(r.bars).toHaveLength(3);
		expect(r.bars.map((b) => b.h)).toEqual([3, 17, 34]);
		expect(r.bars.every((b) => b.paint === 'fill' && b.colour === 'teal' && b.alpha === 1)).toBe(true);
		// Shifted by the offset: the same bars, further right on the time line.
		const s = recorder();
		drawTrack(s.ctx, size, ink, {
			track: 'take',
			voice: { bars: new Float32Array([0, 0.5, 1]), contour: null },
			step: 0.05,
			shift: 0.2,
			axis,
			top: null,
			head: null
		});
		expect(s.bars[0].x - r.bars[0].x).toBeCloseTo(20, 6);
	});

	it('while it plays, fills in the bars heard and fades the rest', () => {
		const r = recorder();
		drawTrack(r.ctx, size, ink, {
			track: 'model',
			voice: { bars: new Float32Array([1, 1, 1, 1]), contour: null },
			step: 0.25,
			shift: 0,
			axis,
			top: null,
			head: 0.5
		});
		expect(r.bars.map((b) => b.alpha)).toEqual([1, 1, 0.35, 0.35]);
		expect(r.lines).toContain(50);
	});

	it('on one row draws the model’s bars as outlines and the take’s filled and see-through', () => {
		const r = recorder();
		drawOverlay(r.ctx, size, ink, {
			model: { bars: new Float32Array([1, 1]), contour: null },
			take: { bars: new Float32Array([1, 1]), contour: null },
			step: 0.1,
			shift: 0,
			axis,
			pitch: false,
			head: null
		});
		expect(r.bars.map((b) => [b.paint, b.colour, b.alpha])).toEqual([
			['stroke', 'grey', 1],
			['stroke', 'grey', 1],
			['fill', 'teal', 0.6],
			['fill', 'teal', 0.6]
		]);
	});
});
