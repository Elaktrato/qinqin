import { describe, expect, it } from 'vitest';
import {
	BOXES_PER_ROW,
	practiceBoxes,
	strokeSteps,
	wordLines,
	writable,
	writingChars,
	writingSheetFits
} from './printSheet';
import { row } from './testing/rows';

describe('wordLines', () => {
	it("is one line per word in the rows' order: a word's other cards add no line", () => {
		const rows = [
			row(1, '学习', 'xuéxí', ['to study', 'to learn', 'study', 'learning']),
			row(1, '学习', 'xuéxí', ['to study'], 'reverse'),
			row(2, '你好', 'nǐ hǎo', ['hello'])
		];
		expect(wordLines(rows).lines).toEqual([
			{ written: '学习', reading: 'xuéxí', meaning: 'to study; to learn; study' },
			{ written: '你好', reading: 'nǐ hǎo', meaning: 'hello' }
		]);
	});

	it('leaves out a row without a written form and keeps a word without a reading', () => {
		expect(wordLines([row(1, ' ', null, ['x']), row(2, 'Haus', null, [])]).lines).toEqual([
			{ written: 'Haus', reading: null, meaning: '' }
		]);
	});
});

describe('wordLines cap', () => {
	it('stops at the cap and says so', () => {
		const rows = [row(1, '一', null, []), row(2, '二', null, []), row(3, '三', null, [])];
		expect(wordLines(rows, 2).lines.map((l) => l.written)).toEqual(['一', '二']);
		expect(wordLines(rows, 2).truncated).toBe(true);
		expect(wordLines(rows, 3).truncated).toBe(false);
	});
});

describe('writingChars', () => {
	it('takes each Han character and kana once, in order, with the first word it came in', () => {
		const rows = [row(1, '学生', null, []), row(2, '学校', null, []), row(3, 'ラーメン', null, [])];
		expect(writingChars(rows).chars).toEqual([
			{ char: '学', word: '学生' },
			{ char: '生', word: '学生' },
			{ char: '校', word: '学校' },
			{ char: 'ラ', word: 'ラーメン' },
			{ char: 'メ', word: 'ラーメン' },
			{ char: 'ン', word: 'ラーメン' }
		]);
	});

	it('stops at the cap and says so', () => {
		const rows = [row(1, '一二三', null, [])];
		expect(writingChars(rows, 2)).toEqual({
			chars: [
				{ char: '一', word: '一二三' },
				{ char: '二', word: '一二三' }
			],
			truncated: true
		});
		expect(writingChars(rows, 3).truncated).toBe(false);
	});

	it('practises characters only: not the long-vowel mark, Latin letters, digits or punctuation', () => {
		expect(['ー', 'a', '1', '。', '、'].filter(writable)).toEqual([]);
		expect(['日', 'あ', 'ア', '𠀋'].every(writable)).toBe(true);
	});
});

describe('writingSheetFits', () => {
	it('fits the languages written in characters', () => {
		expect(writingSheetFits('zh')).toBe(true);
		expect(writingSheetFits('ja')).toBe(true);
		expect(writingSheetFits('de')).toBe(false);
		expect(writingSheetFits('ko')).toBe(false);
	});
});

describe('practiceBoxes and strokeSteps', () => {
	it('faints the first boxes of the first row only', () => {
		const boxes = practiceBoxes(2, 3);
		expect(boxes).toHaveLength(2);
		expect(boxes[0]).toHaveLength(BOXES_PER_ROW);
		expect(boxes[0].filter(Boolean)).toHaveLength(3);
		expect(boxes[0].slice(0, 3)).toEqual([true, true, true]);
		expect(boxes[1].some(Boolean)).toBe(false);
		expect(practiceBoxes(1, BOXES_PER_ROW)[0].every(Boolean)).toBe(true);
	});

	it('has one stroke-order box per stroke', () => {
		expect(strokeSteps(3)).toEqual([0, 1, 2]);
		expect(strokeSteps(0)).toEqual([]);
	});
});
