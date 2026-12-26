import { describe, expect, it } from 'vitest';
import { primaryLanguage } from './primary';

describe('primaryLanguage', () => {
	it('takes the lower-case primary subtag', () => {
		expect(primaryLanguage('zh-TW')).toBe('zh');
		expect(primaryLanguage('pt_PT')).toBe('pt');
		expect(primaryLanguage(' KO ')).toBe('ko');
		expect(primaryLanguage('ja')).toBe('ja');
	});
	it('is empty for an empty code', () => {
		expect(primaryLanguage('')).toBe('');
		expect(primaryLanguage('-x')).toBe('');
	});
});
