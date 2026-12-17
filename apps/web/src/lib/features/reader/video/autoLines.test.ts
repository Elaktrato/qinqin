import { describe, expect, it } from 'vitest';
import { cuesOf, linesOfText, sentencesOf, splitLong } from './autoLines';
import { vttOf } from './video';

describe('the lines of a piece', () => {
	it('splits after each sentence, with closing quotes kept and empty parts dropped', () => {
		expect(sentencesOf('大家好！今天我们说「你好。」好吗？')).toEqual([
			'大家好！',
			'今天我们说「你好。」',
			'好吗？'
		]);
		expect(sentencesOf('Hello there. It is 3.5 metres… Fine')).toEqual([
			'Hello there.',
			'It is 3.5 metres…',
			'Fine'
		]);
		expect(sentencesOf(' 。。 ')).toEqual([]);
	});

	it('splits a long sentence at the comma nearest its middle, else a space, else in half', () => {
		expect(splitLong('一二三四五，六七八九十一二，三四五六', 10)).toEqual([
			'一二三四五，',
			'六七八九十一二，',
			'三四五六'
		]);
		expect(splitLong('一二三四五六七八九十', 5)).toEqual(['一二三四五', '六七八九十']);
		expect(splitLong('one two three four', 9)).toEqual(['one two', 'three four']);
		expect(splitLong('短い', 5)).toEqual(['短い']);
	});

	it('keeps Chinese and Japanese lines shorter than lines of spaced languages', () => {
		const zh = '我'.repeat(40) + '。';
		expect(linesOfText(zh, 'zh').length).toBe(2);
		expect(linesOfText('a '.repeat(40), 'en').length).toBe(1);
	});
});

describe('the times of the lines', () => {
	const fallback = { start: 0, end: 10_000 };

	it('gives each line of a piece with one pause per sentence the speech between the pauses', () => {
		const spans = [
			{ start: 1_000, end: 3_000 },
			{ start: 3_800, end: 8_000 },
			{ start: 9_000, end: 10_000 }
		];
		// Letters 4, 8, 2 against speech 2 s, 4.2 s, 1 s.
		expect(cuesOf('你好你好。今天天气很好很好。好的。', 'zh', spans, fallback)).toEqual([
			{ start: 1_000, end: 3_000, text: '你好你好。' },
			{ start: 3_800, end: 8_000, text: '今天天气很好很好。' },
			{ start: 9_000, end: 10_000, text: '好的。' }
		]);
	});

	it('spreads lines over the speech by their letters where no pause is near', () => {
		const cues = cuesOf('一二三四。五六七八。', 'zh', [{ start: 2_000, end: 12_000 }], fallback);
		expect(cues).toEqual([
			{ start: 2_000, end: 7_000, text: '一二三四。' },
			{ start: 7_000, end: 12_000, text: '五六七八。' }
		]);
	});

	it('keeps lines in order and apart when the text has more sentences than pauses', () => {
		const spans = [
			{ start: 0, end: 4_000 },
			{ start: 5_000, end: 6_000 }
		];
		const cues = cuesOf('一。二。三。四。五。', 'zh', spans, fallback);
		expect(cues).toHaveLength(5);
		for (let i = 1; i < cues.length; i++) expect(cues[i].start).toBeGreaterThanOrEqual(cues[i - 1].end);
		for (const c of cues) expect(c.end).toBeGreaterThanOrEqual(c.start);
		expect(cues[0].start).toBe(0);
		expect(cues.at(-1)!.end).toBe(6_000);
	});

	it('uses the whole piece without spans, and makes no line of an empty answer', () => {
		expect(cuesOf('はい。', 'ja', [], { start: 500, end: 2_500 })).toEqual([
			{ start: 500, end: 2_500, text: 'はい。' }
		]);
		expect(cuesOf('', 'ja', [], fallback)).toEqual([]);
	});

	it('makes a WebVTT file the import reads, text escaped', () => {
		expect(vttOf([{ start: 1_000, end: 61_500, text: 'a < b & c' }])).toBe(
			'WEBVTT\n\n00:00:01.000 --> 00:01:01.500\na &lt; b &amp; c\n'
		);
	});
});
