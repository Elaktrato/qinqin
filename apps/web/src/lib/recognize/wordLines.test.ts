import { describe, expect, it } from 'vitest';
import type { SegmentMatch } from '#lib/api/types.ts';
import { wordLines } from './wordLines';

const match = (surface: string, start: number, entries = 1): SegmentMatch => ({
	surface,
	start,
	end: start + Array.from(surface).length,
	lemma: surface,
	reason: '',
	entries: Array.from({ length: entries }, (_, i) => ({ id: start * 10 + i + 1, kind: 'word' as const }))
});

describe('the recognised text as lines of words', () => {
	it('splits the text into its lines, words where the segmenter matched an entry, the rest as plain text', () => {
		const text = '禁止吸烟\n出口!';
		const lines = wordLines(text, [match('禁止', 0), match('吸烟', 2), match('出口', 5)]);
		expect(lines).toEqual([
			[
				{ text: '禁止', start: 0, word: true },
				{ text: '吸烟', start: 2, word: true }
			],
			[
				{ text: '出口', start: 0, word: true },
				{ text: '!', start: 2, word: false }
			]
		]);
	});

	it('keeps text the segmenter did not match, and a match without entries, as plain text', () => {
		const lines = wordLines('東京駅はこちら', [match('東京駅', 0), match('は', 3, 0), match('こちら', 4)]);
		expect(lines).toEqual([
			[
				{ text: '東京駅', start: 0, word: true },
				{ text: 'は', start: 3, word: false },
				{ text: 'こちら', start: 4, word: true }
			]
		]);
	});

	it('counts code points, not UTF-16 units', () => {
		const lines = wordLines('𠀋の出口', [match('出口', 2)]);
		expect(lines).toEqual([
			[
				{ text: '𠀋の', start: 0, word: false },
				{ text: '出口', start: 2, word: true }
			]
		]);
	});

	it('shows the plain lines while there are no matches', () => {
		expect(wordLines('出口\n東京', [])).toEqual([
			[{ text: '出口', start: 0, word: false }],
			[{ text: '東京', start: 0, word: false }]
		]);
		expect(wordLines('', [])).toEqual([]);
	});

	it('ignores a match that crosses a line end or lies outside the text', () => {
		expect(wordLines('出口\n東京', [match('口\n東', 1), match('京都', 4)])).toEqual([
			[{ text: '出口', start: 0, word: false }],
			[{ text: '東京', start: 0, word: false }]
		]);
	});
});
