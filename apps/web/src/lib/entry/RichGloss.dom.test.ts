import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import type { SenseGroup } from '#lib/api/types.ts';
import Senses from './Senses.svelte';

// A Yomitan sense's rich gloss on the entry page (#299): the whitelist, never HTML.
let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});
afterEach(cleanup);

function group(glosses: string[], rich: unknown): SenseGroup {
	return {
		dictionaryId: 7,
		dictionaryName: 'Mine',
		packId: 'yomitan-mine',
		license: 'x',
		attribution: 'y',
		pos: ['n'],
		tags: [],
		glosses,
		xrefs: [],
		rich
	};
}

describe('rich glosses', () => {
	it('renders ruby, a table, a picture and a search link through the whitelist', () => {
		const rich = {
			glosses: [
				[
					{ tag: 'ruby', content: ['学校', { tag: 'rt', content: ['がっこう'] }] },
					{ tag: 'a', href: 'search:凄い', content: ['凄い'] },
					{ tag: 'a', href: 'https://example.org/', content: ['site'] },
					{ tag: 'script', content: ['alert(1)'] },
					{ tag: 'table', content: [{ tag: 'tr', content: [{ tag: 'td', colSpan: 2, content: ['cell'] }] }] },
					{ tag: 'img', path: 'img/a.png', width: 4, alt: 'a cat' }
				]
			],
			tagNotes: { n: 'noun (common)' }
		};
		const { container } = render(Senses, {
			props: { senses: [], senseGroups: [group(['学校 凄い site cell a cat'], rich)] },
			context: ctx.context
		});
		expect(container.querySelector('ruby rt')?.textContent).toBe('がっこう');
		expect(container.querySelector('a[href^="/search"]')?.getAttribute('href')).toBe(
			'/search?q=%E5%87%84%E3%81%84'
		);
		const out = container.querySelector('a[href="https://example.org/"]');
		expect(out?.getAttribute('rel')).toBe('noopener noreferrer');
		expect(container.querySelector('script')).toBeNull();
		expect(container.textContent).toContain('alert(1)'); // as text only
		expect(container.querySelector('td')?.getAttribute('colspan')).toBe('2');
		// The picture needs the bearer token: its alt text stands in until the fetch answers.
		expect(container.querySelector('.rich-alt')?.textContent).toBe('a cat');
		expect(container.querySelector('.pos')?.getAttribute('title')).toBe('n: noun (common)');
	});

	it('shows a plain gloss where the sense has no rich tree, and a kanji sense its info', () => {
		const { container } = render(Senses, {
			props: {
				senses: [],
				senseGroups: [
					group(['cat'], {
						info: [
							{ key: 'onyomi', value: 'ビョウ' },
							{ key: 'stat', name: 'strokes', label: 'Stroke count', value: '11' }
						]
					})
				]
			},
			context: ctx.context
		});
		expect(container.querySelector('li')?.textContent).toContain('cat');
		const terms = [...container.querySelectorAll('dt')].map((d) => d.textContent);
		expect(terms).toEqual(['On reading', 'Stroke count']);
	});
});
