import { describe, expect, it } from 'vitest';
import { cleanText, isPdfFile, isScannedText, pageLines, reflow } from './pdfText';

describe('a PDF page’s text (#469)', () => {
	it('knows a PDF by its name or its type', () => {
		expect(isPdfFile({ name: '课本.PDF', type: '' })).toBe(true);
		expect(isPdfFile({ name: 'scan', type: 'application/pdf' })).toBe(true);
		expect(isPdfFile({ name: 'book.epub', type: 'application/epub+zip' })).toBe(false);
	});

	it('cleans a line: control characters, white space, vertical forms', () => {
		expect(cleanText('​水\u0007を\t飲む︒ ')).toBe('水を飲む。');
		expect(cleanText('︐︵A︶')).toBe('，（A）');
	});

	it('a page with no letter is a scanned page', () => {
		expect(isScannedText('')).toBe(true);
		expect(isScannedText('12 — 3')).toBe(true);
		expect(isScannedText('第3页')).toBe(false);
	});

	it('groups pdf.js runs into lines and marks an indented one, horizontal and vertical', () => {
		const run = (str: string, x: number, y: number, hasEOL: boolean, fontName = 'h') => ({
			str,
			hasEOL,
			fontName,
			transform: [14, 0, 0, 14, x, y]
		});
		const h = pageLines(
			[
				run('我每天', 48, 500, false),
				run('学习', 90, 500, true),
				run('', 0, 0, true),
				run('你好。', 76, 476, false)
			],
			{ h: { vertical: false } }
		);
		expect(h).toEqual({
			lines: [
				{ text: '我每天学习', indent: false },
				{ text: '你好。', indent: true }
			],
			chars: 8,
			verticalChars: 0
		});
		const v = pageLines([run('私は', 356, 531, true, 'v'), run('水を', 324, 515, false, 'v')], {
			v: { vertical: true }
		});
		expect(v.lines).toEqual([
			{ text: '私は', indent: false },
			{ text: '水を', indent: true }
		]);
		expect(v.verticalChars).toBe(4);
		expect(reflow(v.lines)).toEqual(['私は', '水を']);
	});
});
