import { describe, expect, it } from 'vitest';
import { exampleReadingLang, exampleReadingText, glossLang, readingLang, studyLang, wordReadingLang } from './lang';

// The one source of a `lang` attribute on study text (spec "lang and dir attributes"): the workspace (or book or
// pack) language, with the script the text is shown in; interface text never carries its own `lang`.

describe('studyLang', () => {
	it('names the script of Chinese (zh reads as simplified) and keeps other languages', () => {
		expect(studyLang('zh')).toBe('zh-Hans');
		expect(studyLang('zh-Hant')).toBe('zh-Hant');
		expect(studyLang('zh-TW')).toBe('zh-TW');
		expect(studyLang('ja')).toBe('ja');
		expect(studyLang('ko')).toBe('ko');
	});
	it('reads bare Portuguese as European Portuguese and keeps a region given (#735, plan ruling 8.4)', () => {
		expect(studyLang('pt')).toBe('pt-PT');
		expect(studyLang('PT')).toBe('pt-PT');
		expect(studyLang('pt-PT')).toBe('pt-PT');
		expect(studyLang('pt-BR')).toBe('pt-BR');
		expect(studyLang('es')).toBe('es-ES');
		expect(studyLang('en')).toBe('en-GB');
		expect(studyLang('en-US')).toBe('en-US');
		expect(studyLang('es-MX')).toBe('es-MX');
		expect(studyLang('fr')).toBe('fr-FR');
		expect(studyLang('fr-CA')).toBe('fr-CA');
	});
	it('follows a script variant: converted text names its script, the original keeps the stored language', () => {
		expect(studyLang('zh', { variant: 'simplified' })).toBe('zh-Hans');
		expect(studyLang('zh', { variant: 'traditional' })).toBe('zh-Hant');
		expect(studyLang('zh', { variant: 'original' })).toBe('zh');
		expect(studyLang('ja', { variant: 'traditional' })).toBe('ja');
	});
	it('an unknown or empty language gives no attribute value (undefined): nothing is guessed', () => {
		expect(studyLang('')).toBeUndefined();
		expect(studyLang(undefined)).toBeUndefined();
	});
});

describe('readingLang', () => {
	it.each([
		['pinyin', 'zh', 'zh-Latn-pinyin'],
		['bopomofo', 'zh', 'zh-Bopo'],
		['kana', 'ja', 'ja'],
		['on', 'ja', 'ja'],
		['kun', 'ja', 'ja'],
		['romaji', 'ja', 'ja-Latn'],
		['Pinyin', 'zh-Hant', 'zh-Latn-pinyin'],
		['other', 'ko', 'ko'],
		// IPA (#739): the reading's language with the BCP 47 variant fonipa, which sets it in the IPA face.
		['ipa', 'pt', 'pt-PT-fonipa'],
		['ipa', 'de', 'de-fonipa'],
		['IPA', 'ru', 'ru-fonipa'],
		['ipa', '', 'und-fonipa']
	])('%s of %s → %s', (type, language, want) => expect(readingLang(type, language)).toBe(want));
});

describe('exampleReadingLang', () => {
	it('an IPA transcription between slashes or brackets is IPA in the language (#739); other readings carry none', () => {
		expect(exampleReadingLang('/ɐʃ kɾiˈɐ̃sɐʃ ˈtɐ̃j̃ɐ̃j̃ ˈfɔmɨ/', 'pt')).toBe('pt-PT-fonipa');
		expect(exampleReadingLang('[ˈhaʊ̯s]', 'de')).toBe('de-fonipa');
		expect(exampleReadingLang('Где А́нна? — Она́ до́ма.', 'ru')).toBeUndefined();
		expect(exampleReadingLang('Wǒ zài xuéxiào.', 'zh')).toBeUndefined();
		expect(exampleReadingLang('/half', 'pt')).toBeUndefined();
		expect(exampleReadingLang('', 'pt')).toBeUndefined();
		expect(exampleReadingLang('머거요', 'ko')).toBe('ko');
	});
});

describe('wordReadingLang', () => {
	it('is the main reading of a word in the language: pinyin for Chinese, kana for Japanese', () => {
		expect(wordReadingLang('zh')).toBe('zh-Latn-pinyin');
		expect(wordReadingLang('zh-Hant')).toBe('zh-Latn-pinyin');
		expect(wordReadingLang('ja')).toBe('ja');
		expect(wordReadingLang('ko')).toBe('ko');
		expect(wordReadingLang('')).toBeUndefined();
	});
});

describe('glossLang', () => {
	it('is the gloss language of the dictionary pack, English by default', () => {
		expect(glossLang(undefined)).toBe('en');
		expect(glossLang('')).toBe('en');
		expect(glossLang('de')).toBe('de');
	});
});

describe('exampleReadingText', () => {
	it('puts a Korean pronunciation in brackets and leaves other readings as written', () => {
		expect(exampleReadingText('친구가 학꾜에 가요.', 'ko')).toBe('[친구가 학꾜에 가요.]');
		expect(exampleReadingText('', 'ko')).toBe('');
		expect(exampleReadingText('Wǒ zài xuéxiào.', 'zh')).toBe('Wǒ zài xuéxiào.');
		expect(exampleReadingText('[ˈhaʊ̯s]', 'de')).toBe('[ˈhaʊ̯s]');
	});
});
