import { cleanup, render, screen, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import { testContext } from '#lib/testing/context.ts';

import fixture from '../../../../../docs/contracts/inflection/tables.json';
import EntryInflection from './EntryInflection.svelte';

afterEach(cleanup);

function attrsOf(word: string): Record<string, string> {
	const c = fixture.cases.find((x) => x.word === word);
	if (!c) throw new Error(word);
	return c.attrs as Record<string, string>;
}

describe('EntryInflection', () => {
	it('draws a noun declension with case rows and number columns', () => {
		const ctx = testContext();
		render(EntryInflection, { props: { attrs: attrsOf('Haus'), language: 'de' }, context: ctx.context });
		const table = screen.getByRole('table', { name: 'Declension' });
		const rows = within(table).getAllByRole('row');
		const cells = (r: HTMLElement): string =>
			[...r.querySelectorAll('th, td')].map((c) => (c.textContent ?? '').replace(/\s+/g, ' ').trim()).join(' | ');
		expect(rows.map(cells)).toEqual([
			'Case | Singular | Plural',
			'Nominative | das Haus | die Häuser',
			'Genitive | des Hauses | der Häuser',
			'Dative | dem Haus / dem Hause | den Häusern',
			'Accusative | das Haus | die Häuser'
		]);
		expect(within(table).getByRole('rowheader', { name: 'Dative' })).toBeTruthy();
		expect(within(table).getByText('dem Hause').getAttribute('lang')).toBe('de');
	});

	it('draws a verb with its tenses, imperative, participle and auxiliary', () => {
		const ctx = testContext();
		render(EntryInflection, { props: { attrs: attrsOf('gehen'), language: 'de' }, context: ctx.context });
		const present = screen.getByRole('table', { name: 'Present' });
		expect(within(present).getAllByRole('row')).toHaveLength(6);
		expect(within(present).getByRole('rowheader', { name: 'er/sie/es' })).toBeTruthy();
		const text = (document.body.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain('Imperative geh! (du) · geht! (ihr)');
		expect(text).toContain('Past participle (Partizip II) gegangen');
		expect(text).toContain('Perfect with sein');
	});

	it('draws nothing without a table', () => {
		const ctx = testContext();
		render(EntryInflection, { props: { attrs: { strokes: '5' }, language: 'de' }, context: ctx.context });
		expect(screen.queryByRole('region')).toBeNull();
		expect(document.body.textContent?.trim()).toBe('');
	});
});
