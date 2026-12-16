import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/branding/branding.json';
import { parseInline, parseMarkdown, safeHref } from './markdown';

// docs/contracts/branding/branding.json "markdown" (#339): the tree every client draws a legal page from.
describe('legal page Markdown (contract)', () => {
	for (const c of fixture.markdown) {
		it(c.name, () => {
			expect(parseMarkdown(c.in)).toEqual(c.out);
		});
	}
});

describe('safeHref', () => {
	it('keeps http, https, mailto and same-site paths only', () => {
		expect(safeHref('https://example.org/a')).toBe('https://example.org/a');
		expect(safeHref(' HTTP://example.org ')).toBe('HTTP://example.org');
		expect(safeHref('mailto:a@example.org')).toBe('mailto:a@example.org');
		expect(safeHref('/legal/terms')).toBe('/legal/terms');
		for (const bad of [
			'javascript:alert(1)',
			'JaVaScRiPt:alert(1)',
			'java\tscript:alert(1)',
			'data:text/html,x',
			'vbscript:x',
			'//evil.example',
			'/\\evil.example',
			'https:/x',
			'https://exa mple.org',
			'relative/path',
			''
		]) {
			expect(safeHref(bad), bad).toBeNull();
		}
	});
});

describe('parseInline', () => {
	it('stays linear on text full of unmatched marks', () => {
		const text = '['.repeat(20_000) + '<'.repeat(20_000) + '_ '.repeat(10_000) + '`';
		// A quadratic scan of these 60,000 marks would outlast the test's time limit.
		expect(parseInline(text)).toEqual([{ type: 'text', text }]);
	});

	it('stops nesting after a few levels', () => {
		const deep = '*'.repeat(1) + '**a '.repeat(30) + 'x' + ' a**'.repeat(30) + '*';
		expect(() => parseInline(deep)).not.toThrow();
	});

	it('takes a link out of a link label', () => {
		expect(parseInline('[see [x](/a)](/b)')).toEqual([
			{
				type: 'link',
				href: '/b',
				children: [
					{ type: 'text', text: 'see ' },
					{ type: 'text', text: 'x' }
				]
			}
		]);
	});
});
