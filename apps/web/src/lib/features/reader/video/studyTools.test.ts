import { describe, expect, it } from 'vitest';
import {
	SPEEDS,
	loopSpan,
	nextSpeed,
	nextStop,
	parseSecond,
	secondFor,
	stepLine,
	stepLoop,
	type SecondLine
} from './studyTools';
import type { VideoLine } from './video';

const line = (start: number, end: number, text = ''): VideoLine => ({
	chapter: 0,
	paragraph: 0,
	start,
	end,
	runs: [{ text }],
	text
});

// 0.5–2.5, 3–5, 5–5 (no end of its own), then 7–8.
const LINES = [line(500, 2500), line(3000, 5000), line(5000, 5000), line(7000, 8000)];

describe('stepLine (previous and next line)', () => {
	it('moves one line from the line on screen, null past either end', () => {
		expect(stepLine(LINES, 1, -1)).toBe(0);
		expect(stepLine(LINES, 1, 1)).toBe(2);
		expect(stepLine(LINES, 0, -1)).toBeNull();
		expect(stepLine(LINES, 3, 1)).toBeNull();
	});

	it('before the first line, next is the first line and there is no previous', () => {
		expect(stepLine(LINES, -1, 1)).toBe(0);
		expect(stepLine(LINES, -1, -1)).toBeNull();
		expect(stepLine([], -1, 1)).toBeNull();
	});
});

describe('nextStop (pause after each line)', () => {
	it('is the end of the line on screen while it runs', () => {
		expect(nextStop(LINES, 600)).toBe(2500);
		expect(nextStop(LINES, 4999)).toBe(5000);
	});

	it('after a line has ended (or before the first) it is the end of the next line', () => {
		expect(nextStop(LINES, 0)).toBe(2500);
		expect(nextStop(LINES, 2500)).toBe(5000);
		expect(nextStop(LINES, 2700)).toBe(5000);
	});

	it('a line without an end of its own stops where the next one starts', () => {
		expect(nextStop(LINES, 5000)).toBe(7000);
	});

	it('nothing after the last line has ended', () => {
		expect(nextStop(LINES, 8000)).toBeNull();
		expect(nextStop([], 0)).toBeNull();
	});
});

describe('the A–B loop', () => {
	it('A is the line on screen, B another line; the loop runs from the earlier start to the later end', () => {
		const a = stepLoop(null, 2);
		expect(a).toEqual({ from: 2, to: null });
		expect(loopSpan(LINES, a)).toBeNull();
		const ab = stepLoop(a, 0);
		expect(ab).toEqual({ from: 0, to: 2 });
		expect(loopSpan(LINES, ab)).toEqual({ start: 500, end: 7000 });
		expect(stepLoop(ab, 1)).toBeNull();
	});

	it('A and B on one line loop that line; before the first line A is the first line', () => {
		expect(loopSpan(LINES, stepLoop(stepLoop(null, 1), 1))).toEqual({ start: 3000, end: 5000 });
		expect(stepLoop(null, -1)).toEqual({ from: 0, to: null });
	});

	it('a loop that names lines the text does not have is none', () => {
		expect(loopSpan(LINES, { from: 2, to: 9 })).toBeNull();
		expect(loopSpan([], { from: 0, to: 0 })).toBeNull();
	});
});

describe('the speeds', () => {
	it('normal, then slower, then slowest, then normal again', () => {
		expect(SPEEDS).toEqual([1, 0.75, 0.5]);
		expect(nextSpeed(1)).toBe(0.75);
		expect(nextSpeed(0.75)).toBe(0.5);
		expect(nextSpeed(0.5)).toBe(1);
		expect(nextSpeed(2)).toBe(1);
	});
});

const second = (start: number, end: number, text: string): SecondLine => ({ start, end, text });

describe('secondFor (the second subtitle of a line)', () => {
	const SECOND = [
		second(400, 2600, 'Hello, China!'),
		second(2900, 3900, 'I study'),
		second(3900, 5100, 'Chinese.'),
		second(6900, 7100, 'Tea')
	];

	it('the second lines timed with the line, joined, even when their times differ a little', () => {
		expect(secondFor(SECOND, LINES[0])).toBe('Hello, China!');
		expect(secondFor(SECOND, LINES[1])).toBe('I study\nChinese.');
	});

	it('a second line that only touches the line belongs to its own line', () => {
		expect(secondFor(SECOND, line(2400, 2950))).toBe('');
		expect(secondFor(SECOND, LINES[3])).toBe('Tea');
	});

	it('a line without an end of its own takes the second line on at its start', () => {
		expect(secondFor(SECOND, line(4000, 4000))).toBe('Chinese.');
		expect(secondFor([], LINES[0])).toBe('');
	});
});

describe('parseSecond (a stored or answered second subtitle)', () => {
	it('keeps lines with whole times, the end at or after the start, and text', () => {
		expect(
			parseSecond({
				format: 'srt',
				encoding: 'UTF-8',
				lines: [
					{ start: 500, end: 3000, text: 'Hello, China!' },
					{ start: 3000, end: 5000, text: 'I study Chinese.' }
				]
			})
		).toEqual([second(500, 3000, 'Hello, China!'), second(3000, 5000, 'I study Chinese.')]);
	});

	it('refuses anything else', () => {
		for (const bad of [
			null,
			[],
			{ lines: 'x' },
			{ lines: [] },
			{ lines: [{ start: 1.5, end: 2, text: 'a' }] },
			{ lines: [{ start: 2, end: 1, text: 'a' }] },
			{ lines: [{ start: -1, end: 1, text: 'a' }] },
			{ lines: [{ start: 0, end: 360_000_000, text: 'a' }] },
			{ lines: [{ start: 0, end: 1, text: 3 }] }
		])
			expect(parseSecond(bad), JSON.stringify(bad)).toBeNull();
	});
});
