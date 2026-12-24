import { describe, expect, it } from 'vitest';
import { chooseLanguage, translator } from './messages';

// #405: the first-run screen speaks the phone's language when the web app has a catalogue for it, else English.
describe('chooseLanguage', () => {
	it('the first device language with messages, by its primary subtag; English otherwise', () => {
		expect(chooseLanguage(['de-AT', 'en'], ['en', 'de', 'ja'])).toBe('de');
		expect(chooseLanguage(['fr-FR', 'ja-JP'], ['en', 'de', 'ja'])).toBe('ja');
		expect(chooseLanguage(['fr'], ['en', 'de', 'ja'])).toBe('en');
		expect(chooseLanguage([], ['en', 'de', 'ja'])).toBe('en');
	});
	it('reads a Spanish device language by its primary subtag', () => {
		expect(chooseLanguage(['es-MX', 'en'], ['en', 'de', 'es', 'ja', 'zh-Hans'])).toBe('es');
	});
	it('reads a Croatian device language by its primary subtag', () => {
		expect(chooseLanguage(['hr-HR', 'de'], ['en', 'de', 'es', 'hr', 'ja', 'zh-Hans'])).toBe('hr');
	});
	it('reads a Korean device language by its primary subtag', () => {
		expect(chooseLanguage(['ko-KR', 'en'], ['en', 'de', 'es', 'hr', 'ja', 'ko', 'ms', 'zh-Hans'])).toBe('ko');
	});
	it('reads a Lithuanian device language by its primary subtag', () => {
		expect(chooseLanguage(['lt-LT', 'en'], ['en', 'de', 'es', 'hr', 'ja', 'ko', 'lt', 'ms', 'zh-Hans'])).toBe('lt');
	});
	it('reads a Malay device language by its primary subtag, and never gives it to Indonesian', () => {
		expect(chooseLanguage(['ms-MY', 'en'], ['en', 'de', 'es', 'hr', 'ja', 'ms', 'zh-Hans'])).toBe('ms');
		expect(chooseLanguage(['id-ID', 'en'], ['en', 'de', 'es', 'hr', 'ja', 'ms', 'zh-Hans'])).toBe('en');
	});
	it('reads a Chinese device language by its script (#146)', () => {
		const available = ['en', 'de', 'ja', 'zh-Hans'];
		expect(chooseLanguage(['zh-CN'], available)).toBe('zh-Hans');
		expect(chooseLanguage(['zh'], available)).toBe('zh-Hans');
		expect(chooseLanguage(['zh-Hans-HK'], available)).toBe('zh-Hans');
		expect(chooseLanguage(['zh-TW', 'ja'], available)).toBe('ja');
		expect(chooseLanguage(['zh_HK'], available)).toBe('en');
	});
});

describe('translator', () => {
	const messages = {
		en: { 'app.firstRun.found': 'Found qinqin {name}.', 'app.firstRun.title': 'Welcome to qinqin' },
		de: { 'app.firstRun.found': 'qinqin {name} gefunden.' }
	};
	it('formats with the web message rules and falls back to English for a missing message', () => {
		const t = translator(messages, ['de-DE']);
		expect(t.lang).toBe('de');
		expect(t.t('app.firstRun.found', { name: 'Server' })).toBe('qinqin Server gefunden.');
		expect(t.t('app.firstRun.title')).toBe('Welcome to qinqin');
	});
	it('never throws for a missing argument or message: the key shows instead of a blank screen', () => {
		const t = translator(messages, ['en']);
		expect(t.t('app.firstRun.found')).toBe('Found qinqin {name}.');
		expect(t.t('app.firstRun.retry')).toBe('app.firstRun.retry');
	});
});
