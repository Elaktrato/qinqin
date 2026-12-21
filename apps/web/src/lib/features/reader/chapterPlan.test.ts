import { describe, expect, it } from 'vitest';
import type { Highlight } from './highlights';
import { splitRunsByHighlights } from './highlights';
import { planParagraph } from './chapterPlan';
import type { Piece } from './smartReadings';
import type { Run } from './paragraphText';

function hl(id: number, start: number, end: number): Highlight {
	return { id, start, end, note: '', color: 'yellow', text: '' } as unknown as Highlight;
}
const dict = (start: number, end: number, rt: string, concealed = false): Piece => ({
	start,
	end,
	rt,
	concealed,
	source: 'dict'
});

const flat = (plan: ReturnType<typeof planParagraph>) =>
	plan.map((g) => g.segs.map((s) => [s.text, s.startInRun, s.rt ?? null, s.concealed ?? null]));

describe('splitRunsByHighlights cuts', () => {
	it('also cuts at extra positions', () => {
		const segs = splitRunsByHighlights([{ text: '你好世界' }], [], [2]);
		expect(segs.map((s) => [s.text, s.startInRun])).toEqual([
			['你好', 0],
			['世界', 2]
		]);
	});
	it('keeps the highlight across a cut', () => {
		const segs = splitRunsByHighlights([{ text: '你好世界' }], [hl(1, 0, 4)], [2]);
		expect(segs.map((s) => [s.text, s.highlight?.id])).toEqual([
			['你好', 1],
			['世界', 1]
		]);
	});
});

describe('planParagraph', () => {
	it('attaches a generated reading to its exact piece', () => {
		const plan = planParagraph(
			[{ text: '你好世界' }],
			[],
			[dict(0, 2, 'nǐ hǎo'), dict(2, 4, 'shì jiè', true)],
			true
		);
		expect(flat(plan)).toEqual([
			[
				['你好', 0, 'nǐ hǎo', false],
				['世界', 2, 'shì jiè', true]
			]
		]);
	});

	it('a highlight edge inside a word drops that word reading only', () => {
		const plan = planParagraph(
			[{ text: '你好世界' }],
			[hl(1, 1, 3)],
			[dict(0, 2, 'nǐ hǎo'), dict(2, 4, 'shì jiè')],
			true
		);
		expect(flat(plan)[0].map((s) => s[2])).toEqual([null, null, null]);
	});

	it('a highlight that does not touch the word keeps its reading', () => {
		const plan = planParagraph([{ text: '你好世界' }], [hl(1, 2, 3)], [dict(0, 2, 'nǐ hǎo')], true);
		expect(flat(plan)[0][0]).toEqual(['你好', 0, 'nǐ hǎo', false]);
	});

	it('a word crossing a run boundary renders without a reading', () => {
		const plan = planParagraph([{ text: '你' }, { text: '好' }], [], [dict(0, 2, 'nǐ hǎo')], true);
		expect(plan.map((g) => g.segs.map((s) => s.rt ?? null))).toEqual([[null], [null]]);
	});

	it('uses code points: an astral character before the word', () => {
		const plan = planParagraph([{ text: '𠮷你好' }], [], [dict(1, 3, 'nǐ hǎo')], true);
		expect(flat(plan)).toEqual([
			[
				['𠮷', 0, null, null],
				['你好', 2, 'nǐ hǎo', false]
			]
		]);
	});

	it('book ruby follows the display flag and the book piece', () => {
		const runs: Run[] = [{ text: '漢字', ruby: 'かんじ' }, { text: 'を' }];
		const book: Piece = { start: 0, end: 2, rt: 'かんじ', concealed: true, source: 'book' };
		const shown = planParagraph(runs, [], [book], true);
		expect(shown[0].ruby).toBe('かんじ');
		expect(shown[0].bookConcealed).toBe(true);
		const hidden = planParagraph(runs, [], [], false);
		expect(hidden[0].ruby).toBeUndefined();
	});
});

describe('planParagraph with word states', () => {
	const words = (plan: ReturnType<typeof planParagraph>) =>
		plan.map((g) => g.segs.map((s) => [s.text, s.word ?? null, s.wordEnd ?? false]));

	it('without words the plan is unchanged', () => {
		const runs: Run[] = [{ text: '漢字', ruby: 'かんじ' }, { text: 'を読む' }];
		const pieces = [dict(3, 4, 'よ')];
		for (const hls of [[], [hl(1, 1, 3)]]) {
			expect(planParagraph(runs, hls, pieces, true, [])).toEqual(planParagraph(runs, hls, pieces, true));
			expect(planParagraph(runs, hls, pieces, true, undefined)).toEqual(planParagraph(runs, hls, pieces, true));
		}
	});

	it('cuts at word edges and marks the last piece of each word', () => {
		const plan = planParagraph([{ text: '你好世界' }], [], [], true, [
			{ start: 0, end: 2, state: 'new' },
			{ start: 2, end: 4, state: 'learning' }
		]);
		expect(words(plan)).toEqual([
			[
				['你好', 'new', true],
				['世界', 'learning', true]
			]
		]);
	});

	it('a ja reading piece inside a new word: both pieces new, only the last ends the word', () => {
		const plan = planParagraph([{ text: '食べました' }], [], [dict(0, 1, 'た')], true, [
			{ start: 0, end: 5, state: 'new' }
		]);
		expect(words(plan)).toEqual([
			[
				['食', 'new', false],
				['べました', 'new', true]
			]
		]);
		expect(plan[0].segs[0].rt).toBe('た');
	});

	it('a word across two runs keeps its state on both', () => {
		const plan = planParagraph([{ text: '你' }, { text: '好世' }], [], [], true, [
			{ start: 0, end: 2, state: 'new' }
		]);
		expect(words(plan)).toEqual([
			[['你', 'new', false]],
			[
				['好', 'new', true],
				['世', null, false]
			]
		]);
	});

	it('a highlight over half a word drops that word, not its neighbour', () => {
		const plan = planParagraph([{ text: '你好世界' }], [hl(1, 1, 2)], [], true, [
			{ start: 0, end: 2, state: 'new' },
			{ start: 2, end: 4, state: 'new' }
		]);
		expect(words(plan)).toEqual([
			[
				['你', null, false],
				['好', null, false],
				['世界', 'new', true]
			]
		]);
	});

	it('plain text between words gets no state', () => {
		const plan = planParagraph([{ text: '你，好' }], [], [], true, [{ start: 2, end: 3, state: 'learning' }]);
		expect(words(plan)).toEqual([
			[
				['你，', null, false],
				['好', 'learning', true]
			]
		]);
	});
});

describe('planParagraph word states at scale', () => {
	it('500 alternating words, given out of order, each get their own state', () => {
		const text = '你'.repeat(1000);
		const ranges = Array.from({ length: 500 }, (_, i) => ({
			start: i * 2,
			end: i * 2 + 2,
			state: (i % 2 === 0 ? 'new' : 'learning') as 'new' | 'learning'
		}));
		const plan = planParagraph([{ text }], [], [], true, [...ranges].reverse());
		const segs = plan[0].segs;
		expect(segs).toHaveLength(500);
		segs.forEach((seg, i) => {
			expect(seg.word).toBe(i % 2 === 0 ? 'new' : 'learning');
			expect(seg.wordEnd).toBe(true);
		});
	});
});

describe('planParagraph: upright digits (#150)', () => {
	const up = (plan: ReturnType<typeof planParagraph>) =>
		plan.map((g) => g.segs.map((s) => [s.text, s.startInRun, s.upright ?? false, s.highlight?.id ?? null]));

	it('cuts an upright run into its own piece', () => {
		const plan = planParagraph([{ text: '第12章' }], [], [], true, [], [{ start: 1, end: 3 }]);
		expect(up(plan)).toEqual([
			[
				['第', 0, false, null],
				['12', 1, true, null],
				['章', 3, false, null]
			]
		]);
	});

	it('keeps the highlight over an upright run, cut at its edges', () => {
		const plan = planParagraph([{ text: '第12章' }], [hl(7, 0, 4)], [], true, [], [{ start: 1, end: 3 }]);
		expect(up(plan)).toEqual([
			[
				['第', 0, false, 7],
				['12', 1, true, 7],
				['章', 3, false, 7]
			]
		]);
	});

	it('offsets stay in UTF-16 per run and a run edge inside a range drops it', () => {
		const plan = planParagraph([{ text: '𠮷1' }, { text: '2日' }], [], [], true, [], [{ start: 1, end: 3 }]);
		expect(up(plan)).toEqual([[['𠮷1', 0, false, null]], [['2日', 0, false, null]]]);
		const plan2 = planParagraph([{ text: '𠮷3人' }], [], [], true, [], [{ start: 1, end: 2 }]);
		expect(up(plan2)).toEqual([
			[
				['𠮷', 0, false, null],
				['3', 2, true, null],
				['人', 3, false, null]
			]
		]);
	});

	it('marks the upright piece inside a word state', () => {
		const plan = planParagraph(
			[{ text: '3人' }],
			[],
			[],
			true,
			[{ start: 0, end: 2, state: 'new' }],
			[{ start: 0, end: 1 }]
		);
		expect(plan[0].segs.map((s) => [s.text, s.upright ?? false, s.word, s.wordEnd ?? false])).toEqual([
			['3', true, 'new', false],
			['人', false, 'new', true]
		]);
	});
});

describe('planParagraph: Russian stress marks (#719)', () => {
	const mark = (at: number, concealed = false): Piece => ({ start: at, end: at + 1, concealed, source: 'stress' });
	const marks = (plan: ReturnType<typeof planParagraph>) =>
		plan.flatMap((g) => g.segs.map((s) => [s.text, s.startInRun, s.stress ?? false, s.concealed ?? false]));

	it('cuts each marked vowel out as a piece of its own, the text unchanged', () => {
		const plan = planParagraph([{ text: 'Она пошла.' }], [], [mark(2), mark(8, true)], true);
		expect(marks(plan)).toEqual([
			['Он', 0, false, false],
			['а', 2, true, false],
			[' пошл', 3, false, false],
			['а', 8, true, true],
			['.', 9, false, false]
		]);
		expect(plan.flatMap((g) => g.segs.map((s) => s.text)).join('')).toBe('Она пошла.');
	});

	it('draws no mark inside a highlight, and never cuts it', () => {
		const plan = planParagraph([{ text: 'Она пошла.' }], [hl(1, 4, 9)], [mark(2), mark(8)], true);
		expect(marks(plan)).toEqual([
			['Он', 0, false, false],
			['а', 2, true, false],
			[' ', 3, false, false],
			['пошла', 4, false, false],
			['.', 9, false, false]
		]);
	});
});
