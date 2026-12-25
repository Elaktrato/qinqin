import { describe, expect, it } from 'vitest';
import { initialUploadLanguage } from './uploadLanguage';

describe('initialUploadLanguage', () => {
	it('follows zh and ja workspaces', () => {
		expect(initialUploadLanguage('zh')).toBe('zh');
		expect(initialUploadLanguage('ja')).toBe('ja');
		expect(initialUploadLanguage('de')).toBe('de');
		expect(initialUploadLanguage('de-AT')).toBe('de');
		expect(initialUploadLanguage('en-GB')).toBe('en');
		expect(initialUploadLanguage('it')).toBe('it');
		expect(initialUploadLanguage('fr')).toBe('fr');
	});

	it('otherwise detects from the file', () => {
		expect(initialUploadLanguage('nl')).toBe('');
		expect(initialUploadLanguage(null)).toBe('');
	});
});
