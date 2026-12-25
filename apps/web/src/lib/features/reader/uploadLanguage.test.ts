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
	});

	it('otherwise detects from the file', () => {
		expect(initialUploadLanguage('fr')).toBe('');
		expect(initialUploadLanguage(null)).toBe('');
	});
});
