import { describe, expect, it } from 'vitest';
import { LOOKUP_CLAUSE, LOOKUP_WORD, lookupWindow, wordMode, wordSpan } from './lookupWindow';

describe('lookupWindow', () => {
	it('sends the code points from the offset in Chinese and Japanese', () => {
		expect(lookupWindow('zh', '我们学习中文', 2, 3)).toEqual({ window: '学习中', at: 0, base: 2 });
		expect(lookupWindow('ja', 'Hello です', 1, 4)).toEqual({ window: 'ello', at: 0, base: 1 });
	});

	it('sends the whole word around the offset in an alphabetic language', () => {
		expect(lookupWindow('de', 'Die Hundehütte, bitte.', 9, 12)).toEqual({ window: 'Hundehütte', at: 5, base: 4 });
		expect(lookupWindow('de', 'eine E-Mail-Adresse', 7, 12)).toEqual({ window: 'E-Mail-Adresse', at: 2, base: 5 });
		expect(lookupWindow('ru', 'мой дом', 5, 12)).toEqual({ window: 'дом', at: 1, base: 4 });
		// Russian (#728): a stress mark is part of the word, and an offset at it is its vowel's; a hyphenated word is one.
		expect(lookupWindow('ru', 'Я читаю кни\u0301гу.', 9, 12)).toEqual({ window: 'кни\u0301гу', at: 1, base: 8 });
		expect(lookupWindow('ru', 'Я читаю кни\u0301гу.', 11, 12)).toEqual({ window: 'кни\u0301гу', at: 2, base: 8 });
		// Two marks on one letter (е + diaeresis + acute, decomposed): the second is the letter's too.
		expect(lookupWindow('ru', 'её\u0308\u0301', 3, 12)).toEqual({ window: 'её\u0308\u0301', at: 1, base: 0 });
		expect(lookupWindow('ru', ' \u0301', 1, 12)).toEqual({ window: '\u0301', at: 0, base: 1 });
		expect(lookupWindow('ru', 'кто-то пришёл', 4, 12)).toEqual({ window: 'кто-то', at: 4, base: 0 });
	});

	it('sends the clause around the word in a language with separable verbs, when asked', () => {
		const text = 'Gestern stand er um sieben auf, dann ging er.';
		expect(lookupWindow('de', text, 9, 12, true)).toEqual({
			window: 'Gestern stand er um sieben auf',
			at: 9,
			base: 0
		});
		expect(lookupWindow('de', text, 37, 12, true)).toEqual({ window: ' dann ging er', at: 6, base: 31 });
		// Without asking, and in a language without separable verbs, the word alone.
		expect(lookupWindow('de', text, 9, 12)).toEqual({ window: 'stand', at: 1, base: 8 });
		expect(lookupWindow('pt', 'Ele levanta-se cedo, sempre.', 5, 12, true)).toEqual({
			window: 'levanta-se',
			at: 1,
			base: 4
		});
		// A clause longer than LOOKUP_CLAUSE sends the word alone.
		const long = 'Er ' + 'sehr '.repeat(LOOKUP_CLAUSE / 5) + 'auf';
		expect(lookupWindow('de', long, 0, 12, true)).toEqual({ window: 'Er', at: 0, base: 0 });
	});

	it('keeps the window rule off letters: digits and Han in a German text', () => {
		expect(lookupWindow('de', 'Jahr 2026', 6, 3)).toEqual({ window: '026', at: 0, base: 6 });
		expect(lookupWindow('de', '東京', 0, 2)).toEqual({ window: '東京', at: 0, base: 0 });
	});

	it('is null out of range', () => {
		expect(lookupWindow('de', 'Haus', 4, 12)).toBeNull();
		expect(lookupWindow('de', 'Haus', -1, 12)).toBeNull();
	});
});

describe('wordSpan', () => {
	it('stops at spaces, punctuation and a hyphen at a word edge, and at LOOKUP_WORD code points', () => {
		const points = Array.from('ein -Wort- hier');
		expect(wordSpan(points, 6)).toEqual({ start: 5, end: 9 });
		const long = Array.from('a'.repeat(LOOKUP_WORD + 10));
		const span = wordSpan(long, 0);
		expect(span.end - span.start).toBe(LOOKUP_WORD);
	});
});

describe('wordMode', () => {
	it('is on for alphabetic letters outside Chinese and Japanese', () => {
		expect(wordMode('de', 'ä')).toBe(true);
		expect(wordMode('el', 'λ')).toBe(true);
		expect(wordMode('de', '7')).toBe(false);
		expect(wordMode('ko', '한')).toBe(false);
		expect(wordMode('ja', 'a')).toBe(false);
	});
});
