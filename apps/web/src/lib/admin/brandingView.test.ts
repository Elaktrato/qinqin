import { describe, expect, it } from 'vitest';
import fx from '../../../../../docs/contracts/branding/branding.json';
import { t } from '#lib/i18n/index.ts';
import { MAX_BODY, MAX_LANGUAGES, MAX_NAME, accentProblem, nameProblem, pageProblem, textsOf } from './brandingView';

// The Branding form checks a draft as the server does (#339, docs/contracts/branding/).

describe('brandingView', () => {
	it('has the limits of branding.json', () => {
		expect([MAX_NAME, MAX_BODY, MAX_LANGUAGES]).toEqual([
			fx.limits.nameChars,
			fx.limits.bodyChars,
			fx.limits.languages
		]);
	});

	it('checks the name and the accent colour', () => {
		expect(nameProblem('Acme Chinese')).toBe('');
		expect(nameProblem('é'.repeat(MAX_NAME))).toBe('');
		expect(nameProblem('é'.repeat(MAX_NAME + 1))).not.toBe('');
		expect(nameProblem('a\nb')).not.toBe('');
		expect(accentProblem('')).toBe('');
		expect(accentProblem('#AA3300')).toBe('');
		expect(accentProblem('red')).not.toBe('');
		expect(accentProblem('#12345')).not.toBe('');
	});

	it('takes only canonical-case language tags, as the server does', () => {
		const invalid = t('admin.branding.languageInvalid');
		for (const lang of ['en', 'zh-Hant', 'pt-BR', ' de ']) expect(pageProblem([{ lang, body: 'x' }])).toBe('');
		for (const lang of ['', 'EN', 'zh-hant', 'en-gb', 'en-GB-x', 'english'])
			expect(pageProblem([{ lang, body: 'x' }])).toBe(invalid);
	});

	it('refuses a language twice, an empty or too long text, and too many languages', () => {
		expect(pageProblem([])).toBe('');
		expect(
			pageProblem([
				{ lang: 'en', body: 'a' },
				{ lang: 'en', body: 'b' }
			])
		).not.toBe('');
		expect(pageProblem([{ lang: 'en', body: '  ' }])).not.toBe('');
		expect(pageProblem([{ lang: 'en', body: 'x'.repeat(MAX_BODY + 1) }])).not.toBe('');
		const many = ['en', 'de', 'ja', 'fr', 'es', 'it', 'nl', 'pt', 'sv'].map((lang) => ({ lang, body: 'x' }));
		expect(pageProblem(many)).not.toBe('');
		expect(pageProblem(many.slice(0, MAX_LANGUAGES))).toBe('');
	});

	it('sends the languages trimmed', () => {
		expect(textsOf([{ lang: ' de ', body: '# Impressum' }])).toEqual([{ lang: 'de', body: '# Impressum' }]);
	});
});
