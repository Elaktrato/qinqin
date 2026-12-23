import { describe, expect, it } from 'vitest';
import { parseStrokeData } from '#lib/writing/strokes.ts';
import { blockSound } from './hangul';
import { hangulStrokeData, hangulStrokeGlyphs, strokeOutline } from './hangulStrokes';
import { systemById } from './packs';
import { bundledStrokes } from './strokeSource';

const hangul = systemById('hangul')!;

describe('the Hangul stroke data (Korean plan K10)', () => {
	it('covers every jamo of the chart, and nothing else', () => {
		expect(hangulStrokeGlyphs().sort()).toEqual(hangul.items.map((i) => i.glyph).sort());
	});

	it('gives each jamo strokes the writing pad reads, inside its box', () => {
		for (const glyph of hangulStrokeGlyphs()) {
			const raw = hangulStrokeData(glyph)!;
			expect(raw.strokes).toHaveLength(raw.medians.length);
			const parsed = parseStrokeData(glyph, raw);
			expect(parsed, glyph).not.toBeNull();
			for (const line of raw.medians)
				for (const [x, y] of line) {
					expect(x).toBeGreaterThanOrEqual(0);
					expect(x).toBeLessThanOrEqual(1024);
					expect(y).toBeGreaterThanOrEqual(-124);
					expect(y).toBeLessThanOrEqual(900);
				}
		}
	});

	it('draws the strokes in the taught order and count', () => {
		const count = (g: string) => hangulStrokeData(g)!.medians.length;
		expect(['ㄱ', 'ㄴ', 'ㅇ', 'ㅡ', 'ㅣ'].map(count)).toEqual([1, 1, 1, 1, 1]);
		expect(['ㄷ', 'ㅅ', 'ㅈ', 'ㅋ', 'ㅏ', 'ㅓ'].map(count)).toEqual([2, 2, 2, 2, 2, 2]);
		expect(['ㄹ', 'ㅁ', 'ㅊ', 'ㅌ', 'ㅎ'].map(count)).toEqual([3, 3, 3, 3, 3]);
		expect(['ㅂ', 'ㅍ'].map(count)).toEqual([4, 4]);
		// A double letter is the single one twice: ㄲ is ㄱ then ㄱ, the second to its right.
		const kk = hangulStrokeData('ㄲ')!.medians;
		expect(kk).toHaveLength(2);
		expect(Math.min(...kk[1].map(([x]) => x))).toBeGreaterThan(Math.max(...kk[0].map(([x]) => x)) - 1);
	});

	it('has no data for a glyph that is not a jamo', () => {
		expect(hangulStrokeData('a')).toBeNull();
		expect(hangulStrokeData('toString')).toBeNull();
	});

	it('draws a closed outline round a line, and round a dot', () => {
		expect(
			strokeOutline([
				[100, 100],
				[200, 100]
			])
		).toMatch(/^M .* Z$/);
		expect(strokeOutline([[100, 100]])).toMatch(/^M .* Z$/);
	});

	it('is the bundled stroke source for Hangul only', () => {
		expect(bundledStrokes('hangul')).toBe(hangulStrokeData);
		expect(bundledStrokes('hiragana')).toBeNull();
		expect(bundledStrokes('cyrillic')).toBeNull();
	});
});

describe('blockSound', () => {
	it('gives the sound of a block whose final is said as another (값 [갑], 꽃 [꼳], 밖 [박])', () => {
		expect(blockSound('값')).toBe('갑');
		expect(blockSound('꽃')).toBe('꼳');
		expect(blockSound('밖')).toBe('박');
		expect(blockSound('밟')).toBe('밥');
		expect(blockSound('넓')).toBe('널');
		expect(blockSound('닭')).toBe('닥');
		expect(blockSound('앉')).toBe('안');
		expect(blockSound('옷')).toBe('옫');
		expect(blockSound('잎')).toBe('입');
	});

	it('is null for a block said as written, with no final, or for other text', () => {
		expect(blockSound('한')).toBeNull();
		expect(blockSound('학')).toBeNull();
		expect(blockSound('가')).toBeNull();
		expect(blockSound('a')).toBeNull();
	});
});
