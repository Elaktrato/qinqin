import { describe, expect, it, vi } from 'vitest';
import type { SegmentMatch } from '#lib/api/types.ts';
import { DEFAULT_DISPLAY, type ReaderDisplay } from './displaySettings';
import { ReadingsController } from './readings.svelte';
import { EMPTY_KNOWN_INDEX, type KnownIndex } from '#lib/studycore/known.ts';
import type { Run } from './paragraphText';

const zhMatch = (start: number, end: number, entry: number, value: string): SegmentMatch => ({
	surface: '你好',
	start,
	end,
	lemma: '你好',
	reason: '',
	entries: [{ id: entry, kind: 'word' }],
	reading: { type: 'pinyin', value }
});
const display = (over: Partial<ReaderDisplay>): ReaderDisplay => ({ ...DEFAULT_DISPLAY, ...over });
const scored = (entries: [number, number][]): KnownIndex => ({
	scores: new Map(entries),
	carded: new Set(entries.map(([id]) => id)),
	marks: new Set()
});
const runs: Run[][] = [[{ text: '你好' }], [{ text: '你好' }]];

describe('ReadingsController', () => {
	it('makes no request in never mode and keeps no pieces', async () => {
		const segment = vi.fn(async () => []);
		const c = new ReadingsController(segment);
		await c.run({
			key: 'a',
			lang: 'zh',
			runs,
			start: 0,
			display: display({ readings: 'never' }),
			index: EMPTY_KNOWN_INDEX
		});
		expect(segment).not.toHaveBeenCalled();
		expect(c.pieces.size).toBe(0);
	});

	it('makes no request for other languages', async () => {
		const segment = vi.fn(async () => []);
		const c = new ReadingsController(segment);
		await c.run({
			key: 'a',
			lang: 'en',
			runs,
			start: 0,
			display: display({ readings: 'always' }),
			index: EMPTY_KNOWN_INDEX
		});
		expect(segment).not.toHaveBeenCalled();
	});

	it('fills pieces per paragraph as chunks arrive', async () => {
		const segment = vi.fn(async () => [zhMatch(0, 2, 1, 'nǐ hǎo'), zhMatch(3, 5, 1, 'nǐ hǎo')]);
		const c = new ReadingsController(segment);
		await c.run({
			key: 'a',
			lang: 'zh',
			runs,
			start: 0,
			display: display({ readings: 'always' }),
			index: EMPTY_KNOWN_INDEX
		});
		expect(c.pieces.get(0)).toEqual([{ start: 0, end: 2, rt: 'nǐ hǎo', concealed: false, source: 'dict' }]);
		expect(c.pieces.get(1)?.[0].rt).toBe('nǐ hǎo');
	});

	it('update re-applies the smart rule without a new request', async () => {
		const segment = vi.fn(async () => [zhMatch(0, 2, 1, 'nǐ hǎo')]);
		const c = new ReadingsController(segment);
		const smart = display({ readings: 'smart', smartThreshold: 80 });
		await c.run({ key: 'a', lang: 'zh', runs: [runs[0]], start: 0, display: smart, index: scored([[1, 50]]) });
		expect(c.pieces.get(0)?.[0].concealed).toBe(false);
		c.update(smart, scored([[1, 90]]));
		expect(c.pieces.get(0)?.[0].concealed).toBe(true);
		c.update({ ...smart, smartThreshold: 95 }, scored([[1, 90]]));
		expect(c.pieces.get(0)?.[0].concealed).toBe(false);
		expect(segment).toHaveBeenCalledTimes(1);
	});

	it('a new key starts clean and a cached chapter needs no request', async () => {
		const segment = vi.fn(async () => [zhMatch(0, 2, 1, 'nǐ hǎo')]);
		const c = new ReadingsController(segment);
		const d = display({ readings: 'always' });
		await c.run({ key: 'a', lang: 'zh', runs: [runs[0]], start: 0, display: d, index: EMPTY_KNOWN_INDEX });
		await c.run({ key: 'b', lang: 'zh', runs: [runs[0]], start: 0, display: d, index: EMPTY_KNOWN_INDEX });
		expect(segment).toHaveBeenCalledTimes(2);
		await c.run({ key: 'a', lang: 'zh', runs: [runs[0]], start: 0, display: d, index: EMPTY_KNOWN_INDEX });
		expect(segment).toHaveBeenCalledTimes(2);
		expect(c.pieces.get(0)).toBeDefined();
	});

	it('counts failed requests and leaves paragraphs plain', async () => {
		const c = new ReadingsController(async () => {
			throw new Error('x');
		});
		await c.run({
			key: 'a',
			lang: 'zh',
			runs,
			start: 0,
			display: display({ readings: 'always' }),
			index: EMPTY_KNOWN_INDEX
		});
		expect(c.failed).toBe(1);
		expect(c.pieces.size).toBe(0);
	});

	it('stop aborts and clears', async () => {
		const c = new ReadingsController(async () => [zhMatch(0, 2, 1, 'x')]);
		await c.run({
			key: 'a',
			lang: 'zh',
			runs,
			start: 0,
			display: display({ readings: 'always' }),
			index: EMPTY_KNOWN_INDEX
		});
		c.stop();
		expect(c.pieces.size).toBe(0);
	});
});

describe('ReadingsController as the one match source', () => {
	const both = { readings: true, words: true };
	const wordsOnly = { readings: false, words: true };
	it('readings never + words: requests made, only book pieces, words filled', async () => {
		const segment = vi.fn(async () => [zhMatch(0, 2, 1, 'nǐ hǎo')]);
		const c = new ReadingsController(segment);
		const d = display({ readings: 'never', highlightWords: true });
		const r: Run[][] = [[{ text: '你好' }], [{ text: '漢', ruby: 'かん' }]];
		await c.run({ key: 'a', lang: 'zh', runs: r, start: 0, display: d, index: EMPTY_KNOWN_INDEX, want: wordsOnly });
		expect(segment).toHaveBeenCalled();
		expect([...c.pieces.values()].flat().every((p) => p.source === 'book')).toBe(true);
		expect(c.words.get(0)).toEqual([{ start: 0, end: 2, state: 'new' }]);
		expect(c.matches.get(0)?.length).toBe(1);
	});

	it('Russian and German: word states and coverage from whole words (#728); German has no readings to draw', async () => {
		const ruMatch: SegmentMatch = {
			surface: 'книгами',
			start: 0,
			end: 7,
			lemma: 'книга',
			reason: 'instrumental plural',
			entries: [{ id: 7, kind: 'word' }],
			reading: { type: 'stress', value: 'кни́гами' }
		};
		const ru = new ReadingsController(vi.fn(async () => [ruMatch]));
		const d = display({ readings: 'always', highlightWords: true });
		await ru.run({
			key: 'r',
			lang: 'ru',
			runs: [[{ text: 'книгами' }]],
			start: 0,
			display: d,
			index: EMPTY_KNOWN_INDEX,
			want: both
		});
		expect(ru.words.get(0)).toEqual([{ start: 0, end: 7, state: 'new' }]);
		expect(ru.matches.get(0)?.length).toBe(1);
		expect(ru.pieces.get(0)?.some((p) => p.source === 'stress')).toBe(true);

		const deMatch: SegmentMatch = { ...ruMatch, surface: 'Kindern', lemma: 'Kind', reason: '', reading: undefined };
		const deSegment = vi.fn(async () => [deMatch]);
		const de = new ReadingsController(deSegment);
		await de.run({
			key: 'd',
			lang: 'de',
			runs: [[{ text: 'Kindern' }]],
			start: 0,
			display: d,
			index: EMPTY_KNOWN_INDEX,
			want: wordsOnly
		});
		expect(deSegment).toHaveBeenCalled();
		expect(de.words.get(0)).toEqual([{ start: 0, end: 7, state: 'new' }]);

		// Readings alone in German: nothing to draw, no request.
		const deReadings = vi.fn(async () => [deMatch]);
		const de2 = new ReadingsController(deReadings);
		await de2.run({
			key: 'd',
			lang: 'de',
			runs: [[{ text: 'Kindern' }]],
			start: 0,
			display: d,
			index: EMPTY_KNOWN_INDEX,
			want: { readings: true, words: false }
		});
		expect(deReadings).not.toHaveBeenCalled();
	});

	it('a language whose words the Reader does not read (Spanish): no word states', async () => {
		const segment = vi.fn(async () => []);
		const c = new ReadingsController(segment);
		await c.run({
			key: 'e',
			lang: 'es',
			runs,
			start: 0,
			display: display({ highlightWords: true }),
			index: EMPTY_KNOWN_INDEX,
			want: both
		});
		expect(segment).not.toHaveBeenCalled();
	});

	it('neither wanted: no request', async () => {
		const segment = vi.fn(async () => []);
		const c = new ReadingsController(segment);
		await c.run({
			key: 'a',
			lang: 'zh',
			runs,
			start: 0,
			display: display({}),
			index: EMPTY_KNOWN_INDEX,
			want: { readings: false, words: false }
		});
		expect(segment).not.toHaveBeenCalled();
	});

	it('switching readings on after words costs no request (same key)', async () => {
		const segment = vi.fn(async () => [zhMatch(0, 2, 1, 'nǐ hǎo')]);
		const c = new ReadingsController(segment);
		await c.run({
			key: 'a',
			lang: 'zh',
			runs,
			start: 0,
			display: display({ highlightWords: true }),
			index: EMPTY_KNOWN_INDEX,
			want: wordsOnly
		});
		const n = segment.mock.calls.length;
		const on = display({ readings: 'always', highlightWords: true });
		await c.run({ key: 'a', lang: 'zh', runs, start: 0, display: on, index: EMPTY_KNOWN_INDEX, want: both });
		expect(segment).toHaveBeenCalledTimes(n);
		expect(c.pieces.get(0)?.[0].rt).toBe('nǐ hǎo');
	});

	it('update with a new index recomputes words without a request', async () => {
		const segment = vi.fn(async () => [zhMatch(0, 2, 1, 'nǐ hǎo')]);
		const c = new ReadingsController(segment);
		const d = display({ highlightWords: true });
		await c.run({
			key: 'a',
			lang: 'zh',
			runs: [runs[0]],
			start: 0,
			display: d,
			index: EMPTY_KNOWN_INDEX,
			want: wordsOnly
		});
		expect(c.words.get(0)?.[0].state).toBe('new');
		c.update(d, scored([[1, 10]]), wordsOnly);
		expect(c.words.get(0)?.[0].state).toBe('learning');
		c.update(d, scored([[1, 90]]), wordsOnly);
		expect(c.words.get(0)).toEqual([]);
		expect(segment).toHaveBeenCalledTimes(1);
	});

	it('words stay empty while highlighting is off (the panel alone wants matches)', async () => {
		const c = new ReadingsController(async () => [zhMatch(0, 2, 1, 'x')]);
		await c.run({
			key: 'a',
			lang: 'zh',
			runs,
			start: 0,
			display: display({}),
			index: EMPTY_KNOWN_INDEX,
			want: wordsOnly
		});
		expect(c.words.size).toBe(0);
		expect(c.matches.size).toBe(2);
	});

	it('progress counts paragraphs with text', async () => {
		const c = new ReadingsController(async () => [zhMatch(0, 2, 1, 'x')]);
		const r: Run[][] = [[{ text: '你好' }], [{ text: '' }], [{ text: '你好' }]];
		await c.run({
			key: 'a',
			lang: 'zh',
			runs: r,
			start: 0,
			display: display({}),
			index: EMPTY_KNOWN_INDEX,
			want: wordsOnly
		});
		expect(c.progress).toEqual({ done: 2, total: 2 });
		expect(c.key).toBe('a');
		c.stop();
		expect(c.key).toBe('');
	});
});

describe('ReadingsController cost', () => {
	it('readings only: the matches are not copied out for the panel', async () => {
		const c = new ReadingsController(async () => [zhMatch(0, 2, 1, 'x')]);
		await c.run({
			key: 'a',
			lang: 'zh',
			runs,
			start: 0,
			display: display({ readings: 'always' }),
			index: EMPTY_KNOWN_INDEX,
			want: { readings: true, words: false }
		});
		expect(c.pieces.size).toBe(2);
		expect(c.matches.size).toBe(0);
		// The panel opens: the loaded matches are published without a request.
		c.update(display({ readings: 'always' }), EMPTY_KNOWN_INDEX, { readings: true, words: true });
		expect(c.matches.size).toBe(2);
		expect(c.progress).toEqual({ done: 2, total: 2 });
	});

	it('a whitespace-only paragraph (U+FEFF, spaces) is not counted as a part to load', async () => {
		const c = new ReadingsController(async () => [zhMatch(0, 2, 1, 'x')]);
		const r: Run[][] = [[{ text: '你好' }], [{ text: ' \uFEFF ' }], [{ text: '\u3000' }]];
		await c.run({
			key: 'a',
			lang: 'zh',
			runs: r,
			start: 0,
			display: display({}),
			index: EMPTY_KNOWN_INDEX,
			want: { readings: false, words: true }
		});
		expect(c.progress).toEqual({ done: 1, total: 1 });
	});

	it('publishes per chunk, not per paragraph (4 000 one-word paragraphs)', async () => {
		const many: Run[][] = Array.from({ length: 4000 }, () => [{ text: '你' }]);
		const one = (start: number): SegmentMatch => ({
			surface: '你',
			start,
			end: start + 1,
			lemma: '你',
			reason: '',
			entries: [{ id: 1, kind: 'word' }]
		});
		// Every paragraph "你" sits at an even offset of the chunk text (joined by newlines).
		const segment = vi.fn(async (text: string) =>
			Array.from({ length: Math.ceil(text.length / 2) }, (_, i) => one(i * 2))
		);
		const c = new ReadingsController(segment);
		// Count publications, not milliseconds: every assignment of the pieces map is one.
		const published = vi.spyOn(c, 'pieces', 'set');
		await c.run({
			key: 'a',
			lang: 'zh',
			runs: many,
			start: 0,
			display: display({ readings: 'always', highlightWords: true }),
			index: EMPTY_KNOWN_INDEX,
			want: { readings: true, words: true }
		});
		expect(c.progress).toEqual({ done: 4000, total: 4000 });
		expect(c.words.size).toBe(4000);
		const chunks = segment.mock.calls.length;
		expect(chunks).toBeGreaterThan(0);
		expect(chunks).toBeLessThan(100);
		expect(published.mock.calls.length).toBeLessThanOrEqual(chunks + 2);
	});
});
