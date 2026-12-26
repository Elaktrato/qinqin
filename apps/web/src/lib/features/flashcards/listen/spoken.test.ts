import { describe, expect, it } from 'vitest';
import {
	cleanGloss,
	MAX_SPOKEN_MEANING,
	spokenMeaning,
	spokenSentence,
	spokenWord,
	translationLanguage
} from './spoken';

describe('spokenWord', () => {
	it('says a German noun with its one article', () => {
		const readings = [{ type: 'article', value: 'der Hund, die Hunde' }];
		expect(spokenWord({ written: 'Hund', language: 'de', readings })).toBe('der Hund');
	});

	it('keeps the bare word for a noun of two genders, unless the card is pinned to one line', () => {
		const readings = [
			{ type: 'article', value: 'der Gehalt, die Gehalte' },
			{ type: 'article', value: 'das Gehalt, die Gehälter' }
		];
		expect(spokenWord({ written: 'Gehalt', language: 'de', readings })).toBe('Gehalt');
		expect(spokenWord({ written: 'Gehalt', language: 'de', readings }, 'das Gehalt, die Gehälter')).toBe(
			'das Gehalt'
		);
	});

	it('says a Japanese word by its kana reading', () => {
		const readings = [{ type: 'kana', value: 'たべる' }];
		expect(spokenWord({ written: '食べる', language: 'ja', readings })).toBe('たべる');
	});

	it('says other words as written', () => {
		expect(spokenWord({ written: '你好', language: 'zh', readings: [{ type: 'pinyin', value: 'nǐ hǎo' }] })).toBe(
			'你好'
		);
	});
});

describe('cleanGloss', () => {
	it('drops the notes in brackets', () => {
		expect(cleanGloss('(n) dog [colloquial]')).toBe('dog');
		expect(cleanGloss('to eat (food {formal}) ; to dine')).toBe('to eat; to dine');
		expect(cleanGloss('（名）猫')).toBe('猫');
	});

	it('is empty when only notes were left', () => {
		expect(cleanGloss('(abbr)')).toBe('');
	});
});

describe('spokenMeaning', () => {
	const gloss = (text: string) => ({ text, mark: null });

	it('reads the first two meanings of the first dictionary that has any, in its language', () => {
		const groups = [
			{ dictionaryName: 'Empty', glosses: [gloss('(n)')] },
			{
				dictionaryName: 'HanDeDict',
				lang: 'de',
				glosses: [gloss('Hund'), gloss('hund'), gloss('Köter'), gloss('Rüde')]
			}
		];
		expect(spokenMeaning(groups)).toEqual({ text: 'Hund, Köter', lang: 'de' });
	});

	it('reads English when the dictionary names no language, and null without meanings', () => {
		expect(spokenMeaning([{ dictionaryName: 'CEDICT', glosses: [gloss('dog')] }])).toEqual({
			text: 'dog',
			lang: 'en'
		});
		expect(spokenMeaning([])).toBeNull();
	});

	it('cuts a long meaning at a word break', () => {
		const long = Array.from({ length: 60 }, (_, i) => `word${i}`).join(' ');
		const got = spokenMeaning([{ dictionaryName: 'X', glosses: [gloss(long)] }]);
		expect(got).not.toBeNull();
		expect(Array.from(got?.text ?? '').length).toBeLessThanOrEqual(MAX_SPOKEN_MEANING);
		expect(long.startsWith(got?.text ?? '-')).toBe(true);
		expect(got?.text.endsWith(' ')).toBe(false);
	});
});

describe('spokenSentence', () => {
	const own = { sourcePack: '', userId: 3 };
	it('reads the first sentence with text, and its translation', () => {
		expect(
			spokenSentence(
				[
					{ hanzi: ' ', translation: 'x', ...own },
					{ hanzi: '我饿了。', translation: ' Ich habe Hunger. ', ...own }
				],
				'de'
			)
		).toEqual({ text: '我饿了。', translation: 'Ich habe Hunger.', translationLang: 'de' });
		expect(spokenSentence([])).toBeNull();
	});
});

describe('translationLanguage', () => {
	it('reads the language a sentence pack names at the end of its id, else English', () => {
		expect(translationLanguage({ sourcePack: 'de-sentences-tatoeba-hr', userId: null })).toBe('hr');
		expect(translationLanguage({ sourcePack: 'ru-sentences-tatoeba-de', userId: null }, 'hr')).toBe('de');
		expect(translationLanguage({ sourcePack: 'zh-sentences-tatoeba', userId: null }, 'de')).toBe('en');
		expect(translationLanguage({ sourcePack: 'zh-sentences-tatoeba-chars', userId: null })).toBe('en');
		expect(translationLanguage({ sourcePack: 'ja-sentences-openjlpt', userId: null })).toBe('en');
	});

	it("reads the learner's own sentence in their meaning language, English when unknown", () => {
		expect(translationLanguage({ sourcePack: '', userId: 4 }, 'hr')).toBe('hr');
		expect(translationLanguage({ sourcePack: '', userId: 4 })).toBe('en');
	});
});
