import { cleanup, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import type { Workspace } from '#lib/api/types.ts';
import { testContext, updateWorkspaces } from '#lib/testing/context.ts';
import KoreanFacts from './KoreanFacts.svelte';
import KoreanSections from './KoreanSections.svelte';

afterEach(cleanup);

function context() {
	const ctx = testContext();
	const ws: Workspace = { id: 4, language: 'ko', name: '', settings: {}, updatedAt: 't' };
	updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
	return ctx.context;
}

type Hit = { id: number; written: string; kind: string };

function facts(attrs: Record<string, string>, hits: Record<string, Hit[]> = {}) {
	return render(KoreanFacts, {
		props: { language: 'ko', attrs, find: async (q: string) => hits[q] ?? [] },
		context: context()
	});
}

const line = () => screen.getByTestId('korean-facts').textContent?.replace(/\s+/g, ' ').trim();

describe('KoreanFacts (plan K8, Q5 a)', () => {
	it('links each Hanja to the character page its search finds, the others plain', async () => {
		facts({ origin: '學校', originKind: 'hanja' }, { 學: [{ id: 77, written: '學', kind: 'character' }] });
		expect(line()).toBe('Hanja 學校');
		await waitFor(() => expect(screen.getByRole('link', { name: '學' }).getAttribute('href')).toBe('/entry/77'));
		expect(screen.queryByRole('link', { name: '校' })).toBeNull();
	});

	it("names a loanword's source form and a grammar expression", () => {
		facts({ origin: 'television', originKind: 'loan' });
		expect(line()).toBe('loanword from television');
		cleanup();
		facts({ unit: 'grammar' });
		expect(line()).toBe('grammar expression');
	});

	it('draws nothing for a word without an origin', () => {
		facts({ level: 'beginner' });
		expect(screen.queryByTestId('korean-facts')).toBeNull();
	});
});

describe('KoreanSections (plan K8)', () => {
	it('folds the sample forms, with the pronunciation where it differs, and links the related words', () => {
		render(KoreanSections, {
			props: {
				language: 'ko',
				word: '가객',
				attrs: {
					forms: JSON.stringify([{ w: '가객이', p: '가개기' }, { w: '가객' }]),
					related: JSON.stringify([{ type: 'synonym', key: 'krdict:1', word: '가수' }])
				}
			},
			context: context()
		});
		const forms = screen.getByTestId('korean-forms');
		expect(forms.tagName).toBe('DETAILS');
		expect(forms.hasAttribute('open')).toBe(false);
		expect(forms.querySelector('summary')?.textContent).toBe('Forms');
		expect([...forms.querySelectorAll('li')].map((li) => li.textContent?.replace(/\s+/g, ' ').trim())).toEqual([
			'가객이 [가개기]',
			'가객'
		]);
		expect(screen.getByText('Synonyms')).toBeTruthy();
		expect(screen.getByRole('link', { name: '가수' }).getAttribute('href')).toBe(
			`/search?q=${encodeURIComponent('가수')}`
		);
	});

	it('draws nothing for a word without forms or related words', () => {
		render(KoreanSections, { props: { language: 'ko', word: '나무', attrs: {} }, context: context() });
		expect(screen.queryByTestId('korean-forms')).toBeNull();
		expect(screen.queryByTestId('korean-related')).toBeNull();
	});
});
