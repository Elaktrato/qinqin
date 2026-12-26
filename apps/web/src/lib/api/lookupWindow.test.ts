import { describe, expect, it } from 'vitest';
import {
	LOOKUP_CLAUSE,
	LOOKUP_WORD,
	hangulWordStart,
	lookupStart,
	lookupWindow,
	wordMode,
	wordSpan
} from './lookupWindow';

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

describe('elided words (profile elision: Italian)', () => {
	it('keeps an apostrophe after a letter in the word, typographic or not', () => {
		expect(lookupWindow('it', "Vedo l'uomo.", 8, 16)).toEqual({ window: "l'uomo", at: 3, base: 5 });
		expect(lookupWindow('it', 'Vedo l’uomo.', 5, 16)).toEqual({ window: 'l’uomo', at: 0, base: 5 });
		expect(lookupWindow('it', "un po' di pane", 3, 16)).toEqual({ window: "po'", at: 0, base: 3 });
		expect(lookupWindow('it', "'parola'", 1, 16)).toEqual({ window: "parola'", at: 0, base: 1 });
		// At the apostrophe itself: the word, at the letter before it (the server answers the piece it ends).
		expect(lookupWindow('it', "Vedo l'uomo.", 6, 16)).toEqual({ window: "l'uomo", at: 0, base: 5 });
	});

	it('ends the word at an apostrophe in other languages, and keeps one apostrophe only', () => {
		expect(lookupWindow('de', "Vedo l'uomo.", 8, 16)).toEqual({ window: 'uomo', at: 1, base: 7 });
		expect(wordSpan(Array.from("l''uomo"), 0, true)).toEqual({ start: 0, end: 2 });
	});
});

describe('English contractions (profile elision, cut before the apostrophe)', () => {
	it('sends the whole word; at the apostrophe the offset stays there, where the clitic starts', () => {
		expect(lookupWindow('en', "I think it's late.", 8, 16)).toEqual({ window: "it's", at: 0, base: 8 });
		expect(lookupWindow('en', 'I think it’s late.', 10, 16)).toEqual({ window: 'it’s', at: 2, base: 8 });
		expect(lookupWindow('en', "We didn't go.", 6, 16)).toEqual({ window: "didn't", at: 3, base: 3 });
		// A closing apostrophe (the students' books) is the word's, a lookup there at the letter before it.
		expect(lookupWindow('en', "the students' books", 12, 16)).toEqual({ window: "students'", at: 7, base: 4 });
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

describe('Korean lookups start at the word (hangulWordStart)', () => {
	it('sends the window from the first syllable of the word under the pointer', () => {
		expect(lookupWindow('ko', '저는 학교에서 공부해요', 4, 12, true)).toEqual({
			window: '학교에서 공부해요',
			at: 0,
			base: 3
		});
		expect(lookupWindow('ko', '밥을 먹었습니다.', 5, 12, true)).toEqual({ window: '먹었습니다.', at: 0, base: 3 });
		// At the word's first syllable nothing moves.
		expect(lookupWindow('ko', '학교에서', 0, 12)).toEqual({ window: '학교에서', at: 0, base: 0 });
	});

	it('stops at a space, punctuation, digits and Latin letters', () => {
		const points = Array.from('「TV를」 3번');
		expect(hangulWordStart('ko', points, 3)).toBe(3);
		expect(hangulWordStart('ko', points, 7)).toBe(7);
		expect(hangulWordStart('ko', points, 1)).toBeNull();
	});

	it('leaves Chinese and Japanese, read from the point by the dictionary, alone', () => {
		expect(hangulWordStart('ja', Array.from('한국어'), 1)).toBeNull();
		expect(lookupWindow('zh', '한국어', 1, 12)).toEqual({ window: '국어', at: 0, base: 1 });
	});

	it('moves the offline lookup to the word start too (lookupStart)', () => {
		expect(lookupStart('ko', '밥을 먹었습니다', 5)).toBe(3);
		expect(lookupStart('ja', '食べた', 1)).toBe(1);
	});
});
