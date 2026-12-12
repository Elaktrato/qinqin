import { describe, expect, it } from 'vitest';
import { MIN_BOX, boxFromDrag, cropRect, nudgeBox } from './box';

describe('the box drawn around the text', () => {
	const frame = { left: 100, top: 50, width: 400, height: 200 };

	it('is the drag as fractions of the photo, whichever way it was drawn', () => {
		expect(boxFromDrag({ x: 200, y: 100 }, { x: 400, y: 200 }, frame)).toEqual({
			x: 0.25,
			y: 0.25,
			w: 0.5,
			h: 0.5
		});
		expect(boxFromDrag({ x: 400, y: 200 }, { x: 200, y: 100 }, frame)).toEqual({
			x: 0.25,
			y: 0.25,
			w: 0.5,
			h: 0.5
		});
	});

	it('stays on the photo', () => {
		expect(boxFromDrag({ x: 0, y: 0 }, { x: 900, y: 900 }, frame)).toEqual({ x: 0, y: 0, w: 1, h: 1 });
	});

	it('is no box when the drag is too small to hold text', () => {
		expect(boxFromDrag({ x: 200, y: 100 }, { x: 205, y: 104 }, frame)).toBeNull();
		expect(MIN_BOX).toBeGreaterThan(0);
	});

	it('crops whole pixels of the photo, at least one', () => {
		expect(cropRect({ x: 0.25, y: 0.25, w: 0.5, h: 0.5 }, 900, 1200)).toEqual({
			sx: 225,
			sy: 300,
			sw: 450,
			sh: 600
		});
		expect(cropRect(null, 900, 1200)).toEqual({ sx: 0, sy: 0, sw: 900, sh: 1200 });
		expect(cropRect({ x: 0.999, y: 0.999, w: 0.001, h: 0.001 }, 10, 10)).toEqual({ sx: 9, sy: 9, sw: 1, sh: 1 });
	});

	it('moves and grows by the arrow keys, inside the photo', () => {
		const box = { x: 0.25, y: 0.25, w: 0.5, h: 0.5 };
		expect(nudgeBox(box, 'ArrowRight', false)).toEqual({ x: 0.27, y: 0.25, w: 0.5, h: 0.5 });
		expect(nudgeBox(box, 'ArrowDown', true)).toEqual({ x: 0.25, y: 0.25, w: 0.5, h: 0.52 });
		expect(nudgeBox({ x: 0.99, y: 0, w: 0.01, h: 0.5 }, 'ArrowRight', false)).toEqual({
			x: 0.99,
			y: 0,
			w: 0.01,
			h: 0.5
		});
		expect(nudgeBox(box, 'Enter', false)).toBeNull();
	});
});
