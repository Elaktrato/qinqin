import { describe, expect, it } from 'vitest';
import { readingTag, translationText, uiText, uiTranslation } from './uiText';

const traditional = (text: string) => text.replaceAll('两个', '兩個').replaceAll('会', '會');

describe('uiText', () => {
	it('converts the course text to the learner script', () => {
		expect(uiText({ en: 'Which means 两个人?' }, 'en', traditional)).toBe('Which means 兩個人?');
	});

	it('falls back to English, converted', () => {
		expect(uiText({ en: '两个' }, 'de', traditional)).toBe('兩個');
		expect(uiText({ en: '两个' }, 'ja', traditional)).toBe('兩個');
	});

	it('leaves Japanese text as written', () => {
		expect(uiText({ en: 'meet', ja: '会う' }, 'ja', traditional)).toBe('会う');
	});
});

describe('readingTag', () => {
	it('tags pinyin, romaji and kana readings by their script', () => {
		expect(readingTag('nǐ hǎo', 'zh')).toBe('zh-Latn-pinyin');
		expect(readingTag('konnichiwa', 'ja')).toBe('ja-Latn');
		expect(readingTag('やま', 'ja')).toBe('ja');
	});
});

describe('translationText and uiTranslation (an English course, contract 315)', () => {
	const none = (s: string) => `[${s}]`;
	it('gives the interface language, else English, else nothing', () => {
		expect(translationText({ de: 'Hallo!', hr: 'Bok!' }, 'hr')).toBe('Bok!');
		expect(translationText({ en: 'Hello!', de: 'Hallo!' }, 'ja')).toBe('Hello!');
		expect(translationText({ de: 'Hallo!', hr: 'Bok!' }, 'en')).toBeNull();
	});
	it('converts like uiText, and shows nothing for no translation', () => {
		expect(uiTranslation({ de: 'Hallo!' }, 'de', none)).toBe('[Hallo!]');
		expect(uiTranslation({ de: 'Hallo!' }, 'en', none)).toBeNull();
	});
});
