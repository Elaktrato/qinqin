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

	it('draws a Russian adjective with gender columns and its short forms (#710)', () => {
		const ctx = testContext();
		render(EntryInflection, { props: { attrs: attrsOf('хороший'), language: 'ru' }, context: ctx.context });
		const table = screen.getByRole('table', { name: 'Declension' });
		const rows = within(table).getAllByRole('row');
		const cells = (r: HTMLElement): string =>
			[...r.querySelectorAll('th, td')].map((c) => (c.textContent ?? '').replace(/\s+/g, ' ').trim()).join(' | ');
		expect(rows.map(cells)[0]).toBe('Case | Masculine | Feminine | Neuter | Plural');
		expect(rows.map(cells)).toContain('Instrumental | хоро́шим | хоро́шей / хоро́шею | хоро́шим | хоро́шими');
		expect(rows.map(cells).at(-1)).toBe('Short form | хоро́ш | хороша́ | хорошо́ | хороши́');
		expect(within(table).getByText('хоро́шею').getAttribute('lang')).toBe('ru');
		const text = (document.body.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain('Comparative лу́чше');
	});

	it('draws a Russian verb with Russian pronouns, its future and its past by gender (#710)', () => {
		const ctx = testContext();
		render(EntryInflection, { props: { attrs: attrsOf('сказать'), language: 'ru' }, context: ctx.context });
		const future = screen.getByRole('table', { name: 'Future' });
		expect(within(future).getByRole('rowheader', { name: 'ты' })).toBeTruthy();
		const past = screen.getByRole('table', { name: 'Past' });
		const rows = within(past)
			.getAllByRole('row')
			.map((r) => [...r.querySelectorAll('th, td')].map((c) => (c.textContent ?? '').trim()).join(' | '));
		expect(rows).toEqual(['он | сказа́л', 'она́ | сказа́ла', 'оно́ | сказа́ло', 'они́ | сказа́ли']);
		const text = (document.body.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain('Imperative скажи́ (ты) · скажи́те (вы)');
		expect(screen.queryByRole('table', { name: 'Simple past (Präteritum)' })).toBeNull();
	});

	it('draws a Portuguese verb: its tenses in order, both imperatives, the gerund and the participle (#736)', () => {
		const ctx = testContext();
		render(EntryInflection, { props: { attrs: attrsOf('ser'), language: 'pt' }, context: ctx.context });
		const captions = screen.getAllByRole('table').map((t) => t.querySelector('caption')?.textContent?.trim());
		expect(captions).toEqual([
			'Present (presente)',
			'Preterite (pretérito perfeito simples)',
			'Imperfect (pretérito imperfeito)',
			'Pluperfect (pretérito mais-que-perfeito simples)',
			'Future (futuro)',
			'Conditional (condicional)',
			'Present subjunctive (presente do conjuntivo)',
			'Imperfect subjunctive (pretérito imperfeito do conjuntivo)',
			'Future subjunctive (futuro do conjuntivo)',
			'Personal infinitive (infinitivo pessoal)'
		]);
		const present = screen.getByRole('table', { name: 'Present (presente)' });
		expect(within(present).getByRole('rowheader', { name: 'vós' })).toBeTruthy();
		expect(within(present).getByText('és').getAttribute('lang')).toBe('pt-PT');
		const text = (document.body.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain(
			'Imperative (imperativo) sê (tu) · seja (você) · sejamos (nós) · sede (vós) · sejam (vocês)'
		);
		expect(text).toContain('Negative imperative (imperativo negativo) não sejas (tu) · não seja (você)');
		expect(text).toContain('Gerund (gerúndio) sendo');
		expect(text).toContain('Past participle (particípio passado) sido');
		expect(text).not.toContain('Partizip');
	});

	it('draws an impersonal Portuguese verb with its third persons only (#736)', () => {
		const ctx = testContext();
		render(EntryInflection, { props: { attrs: attrsOf('chover'), language: 'pt' }, context: ctx.context });
		const present = screen.getByRole('table', { name: 'Present (presente)' });
		const rows = within(present).getAllByRole('row');
		const cells = (r: HTMLElement): string =>
			[...r.querySelectorAll('th, td')].map((c) => (c.textContent ?? '').replace(/\s+/g, ' ').trim()).join(' | ');
		expect(rows.map(cells)).toEqual(['ele/ela/você | chove', 'eles/elas/vocês | chovem']);
	});

	it('draws nothing without a table', () => {
		const ctx = testContext();
		render(EntryInflection, { props: { attrs: { strokes: '5' }, language: 'de' }, context: ctx.context });
		expect(screen.queryByRole('region')).toBeNull();
		expect(document.body.textContent?.trim()).toBe('');
	});
});
