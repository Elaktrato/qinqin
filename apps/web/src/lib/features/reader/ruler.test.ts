// The reading ruler (#234): the band of one line in the reading column,
// horizontal text and #150's vertical text alike.
import { describe, expect, it } from 'vitest';
import { isVertical, rulerBand } from './ruler';

const host = { left: 100, top: 50, right: 700, bottom: 1050 };
const column = { left: 120, top: 80, right: 680, bottom: 1000 };

describe('rulerBand', () => {
	it('horizontal: a row one line height tall, centred on the glyphs, across the column (host coordinates)', () => {
		// Glyphs of a 20px font at y 300..320; the line height is 44px.
		expect(rulerBand({ left: 200, top: 300, right: 260, bottom: 320 }, column, host, 44, false)).toEqual({
			left: 20,
			top: 238,
			width: 560,
			height: 44
		});
	});

	it('vertical: a column one line height wide, centred on the glyphs, the column’s height', () => {
		expect(rulerBand({ left: 400, top: 200, right: 420, bottom: 420 }, column, host, 44, true)).toEqual({
			left: 288,
			top: 30,
			width: 44,
			height: 920
		});
	});

	it('a line taller than the line height (ruby, a large glyph) keeps its own size', () => {
		expect(rulerBand({ left: 200, top: 300, right: 260, bottom: 360 }, column, host, 44, false).height).toBe(60);
	});

	it('rounds to whole pixels', () => {
		const b = rulerBand({ left: 200.4, top: 300.3, right: 260, bottom: 320.6 }, column, host, 44.5, false);
		expect(Object.values(b).every(Number.isInteger)).toBe(true);
	});
});

describe('isVertical', () => {
	it('the vertical writing modes', () => {
		expect(isVertical('vertical-rl')).toBe(true);
		expect(isVertical('vertical-lr')).toBe(true);
		expect(isVertical('sideways-rl')).toBe(true);
		expect(isVertical('horizontal-tb')).toBe(false);
		expect(isVertical('')).toBe(false);
	});
});
