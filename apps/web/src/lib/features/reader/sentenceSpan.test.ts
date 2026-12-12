import { describe, expect, it } from 'vitest';
import { SENTENCE_MAX, sentenceAround, sentenceSpan } from './sentence';

// sentenceSpan (#58): where sentenceAround's sentence is in the paragraph, so the add-on can send the sentence and
// the hovered offset inside it.
const slice = (text: string, s: { start: number; end: number }): string =>
	Array.from(text).slice(s.start, s.end).join('');

describe('sentenceSpan', () => {
	const cases: [string, number, number][] = [
		['我喜欢猫。你喜欢狗吗？', 6, 7],
		['我喜欢猫。你喜欢狗吗？', 0, 1],
		['  前に空白。後ろ  ', 6, 7],
		['「行こう。」と言った。次の文。', 7, 8],
		['one line\n二行目です。', 10, 11],
		['🐱は猫です。🐶は犬です。', 7, 8],
		['', 0, 0],
		['。', 0, 1],
		['猫'.repeat(SENTENCE_MAX + 50) + '。', 120, 121]
	];
	it.each(cases)('slices to sentenceAround for %s at %i', (text, start, end) => {
		const span = sentenceSpan(text, start, end);
		expect(slice(text, span)).toBe(sentenceAround(text, start, end));
	});

	it('holds the span it was asked for', () => {
		const text = '我喜欢猫。你喜欢狗吗？';
		const span = sentenceSpan(text, 6, 8);
		expect(span).toEqual({ start: 5, end: 11 });
		expect(span.start).toBeLessThanOrEqual(6);
		expect(span.end).toBeGreaterThanOrEqual(8);
	});

	it('counts code points and leaves trimmed space out', () => {
		expect(sentenceSpan('  前に空白。後ろ  ', 7, 8)).toEqual({ start: 7, end: 9 });
		expect(sentenceSpan('  前に空白。後ろ  ', 3, 4)).toEqual({ start: 2, end: 7 });
		expect(sentenceSpan('🐱は猫です。🐶は犬です。', 7, 8)).toEqual({ start: 6, end: 12 });
	});
});
