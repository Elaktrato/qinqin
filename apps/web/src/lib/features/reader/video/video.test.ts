import { describe, expect, it } from 'vitest';
import type { Chapter } from '#lib/api/types.ts';
import {
	SUBTITLE_ACCEPT,
	durationOf,
	formatClock,
	lengthMatches,
	lineAt,
	lineOfPosition,
	linesOf,
	openingLine,
	replayEnd,
	videoProblem,
	vttOf
} from './video';

const ch = (cues: [number, number][], texts: string[]): Chapter => ({
	title: '',
	paragraphs: texts.map((text) => [{ text }]),
	cues: cues.map(([start, end]) => ({ start, end }))
});

describe('linesOf', () => {
	it('flattens the chapters into lines with their place and times', () => {
		const lines = linesOf([
			ch(
				[
					[1000, 2500],
					[3000, 4000]
				],
				['你好', '再见']
			),
			ch([[605000, 607000]], ['我是'])
		]);
		expect(lines?.map((l) => [l.chapter, l.paragraph, l.start, l.end, l.text])).toEqual([
			[0, 0, 1000, 2500, '你好'],
			[0, 1, 3000, 4000, '再见'],
			[1, 0, 605000, 607000, '我是']
		]);
	});

	it('is null when a chapter has no times or not one per paragraph', () => {
		expect(linesOf([{ title: '', paragraphs: [[{ text: 'a' }]] }])).toBeNull();
		expect(linesOf([ch([[0, 1]], ['a', 'b'])])).toBeNull();
	});

	it('is null when a time is not a number of milliseconds in order', () => {
		expect(linesOf([ch([[-1, 0]], ['a'])])).toBeNull();
		expect(linesOf([ch([[2000, 1000]], ['a'])])).toBeNull();
		expect(linesOf([ch([[Number.NaN, 1000]], ['a'])])).toBeNull();
	});
});

describe('lineAt', () => {
	const lines = linesOf([
		ch(
			[
				[1000, 2500],
				[3000, 4000],
				[9000, 9500]
			],
			['一', '二', '三']
		)
	])!;
	it('is the last line that has started, -1 before the first', () => {
		expect(lineAt(lines, 0)).toBe(-1);
		expect(lineAt(lines, 999)).toBe(-1);
		expect(lineAt(lines, 1000)).toBe(0);
		expect(lineAt(lines, 2999)).toBe(0);
		expect(lineAt(lines, 3000)).toBe(1);
		expect(lineAt(lines, 8000)).toBe(1);
		expect(lineAt(lines, 100000)).toBe(2);
		expect(lineAt([], 5)).toBe(-1);
	});
});

describe('replayEnd', () => {
	const lines = linesOf([
		ch(
			[
				[1000, 2500],
				[3000, 3000],
				[9000, 9000]
			],
			['一', '二', '三']
		)
	])!;
	it('is the line end, else the next start, else three seconds on', () => {
		expect(replayEnd(lines, 0)).toBe(2500);
		expect(replayEnd(lines, 1)).toBe(9000);
		expect(replayEnd(lines, 2)).toBe(12000);
	});
});

describe('lineOfPosition', () => {
	const lines = linesOf([
		ch(
			[
				[0, 1],
				[2, 3]
			],
			['a', 'b']
		),
		ch([[600000, 600001]], ['c'])
	])!;
	it('finds the saved line; anything else is the first line', () => {
		expect(lineOfPosition(lines, '0:1')).toBe(1);
		expect(lineOfPosition(lines, '1:0')).toBe(2);
		expect(lineOfPosition(lines, '1:9')).toBe(2);
		expect(lineOfPosition(lines, '')).toBe(0);
		expect(lineOfPosition(lines, 'x')).toBe(0);
		expect(lineOfPosition([], '0:0')).toBe(-1);
	});
});

describe('openingLine (#554 stage 4)', () => {
	const lines = linesOf([
		ch(
			[
				[500, 1000],
				[2000, 3000]
			],
			['a', 'b']
		),
		ch([[600000, 600001]], ['c'])
	])!;
	it('opens a sentence’s link at its line, even the first one (whose start is after 0)', () => {
		expect(openingLine(lines, { chapter: 1, paragraph: 0 }, '0:1')).toBe(2);
		expect(openingLine(lines, { chapter: 0, paragraph: 0 }, '1:0')).toBe(0);
	});
	it('opens a line the text no longer has at the last line before it', () => {
		expect(openingLine(lines, { chapter: 0, paragraph: 7 }, '')).toBe(1);
	});
	it('without a link resumes at the saved line, and nowhere at the start of the text', () => {
		expect(openingLine(lines, null, '0:1')).toBe(1);
		expect(openingLine(lines, null, '0:0')).toBeNull();
		expect(openingLine(lines, null, '')).toBeNull();
		expect(openingLine([], { chapter: 0, paragraph: 0 }, '')).toBeNull();
	});
});

describe('formatClock', () => {
	it('is m:ss under an hour and h:mm:ss from an hour', () => {
		expect(formatClock(0)).toBe('0:00');
		expect(formatClock(605500)).toBe('10:05');
		expect(formatClock(3599999)).toBe('59:59');
		expect(formatClock(3723000)).toBe('1:02:03');
	});
});

describe('the video file', () => {
	it('reads a length in whole milliseconds, under 100 hours', () => {
		expect(durationOf(8.0004)).toBe(8000);
		expect(durationOf(0)).toBeNull();
		expect(durationOf(Number.NaN)).toBeNull();
		expect(durationOf(Number.POSITIVE_INFINITY)).toBeNull();
		expect(durationOf(360000)).toBeNull();
	});

	it('matches a saved length within two seconds', () => {
		expect(lengthMatches(8000, 9999)).toBe(true);
		expect(lengthMatches(8000, 10001)).toBe(false);
	});

	it('names what is missing before the subtitles can be sent', () => {
		const sub = new File(['x'], 'a.srt');
		expect(videoProblem({ video: null, length: null, subtitles: sub })).toBe('needVideo');
		expect(videoProblem({ video: new File([''], 'a.mp4'), length: null, subtitles: sub })).toBe('unplayable');
		expect(videoProblem({ video: new File([''], 'a.mp4'), length: 8000, subtitles: null })).toBe('needSubtitles');
		const big = { name: 'a.srt', size: 20 * 1024 * 1024 + 1 } as File;
		expect(videoProblem({ video: new File([''], 'a.mp4'), length: 8000, subtitles: big })).toBe('tooLarge');
		expect(videoProblem({ video: new File([''], 'a.mp4'), length: 8000, subtitles: sub })).toBe('');
	});

	it('picks the subtitle formats the import reads', () => {
		expect(SUBTITLE_ACCEPT).toBe('.srt,.vtt,.ass,.ssa');
	});
});

describe('vttOf', () => {
	it('writes the lines as a WebVTT captions file, the text escaped', () => {
		const lines = linesOf([
			ch(
				[
					[500, 2500],
					[3723000, 3723000]
				],
				['a <b>&</b> -->', '再见']
			)
		])!;
		expect(vttOf(lines)).toBe(
			'WEBVTT\n\n00:00:00.500 --> 00:00:02.500\na &lt;b&gt;&amp;&lt;/b&gt; --&gt;\n\n01:02:03.000 --> 01:02:03.000\n再见\n'
		);
		expect(vttOf([])).toBe('WEBVTT\n');
	});
});
