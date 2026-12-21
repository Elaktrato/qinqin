import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import type { Workspace } from '#lib/api/types.ts';
import { testContext, updateWorkspaces } from '#lib/testing/context.ts';
import CardGrammar from './CardGrammar.svelte';

afterEach(cleanup);

function open(language: string, g: object | null, settings: Record<string, unknown> = {}) {
	const ctx = testContext();
	const ws: Workspace = { id: 4, language, name: '', settings, updatedAt: 't' };
	updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
	const attrs: Record<string, string> = g === null ? {} : { grammar: JSON.stringify(g) };
	return render(CardGrammar, { props: { language, attrs }, context: ctx.context });
}

describe('CardGrammar (#721)', () => {
	it("marks a Russian noun's gender compactly, its name for screen readers and as the tooltip", () => {
		open('ru', { pos: 'noun', gender: 'f', animate: false });
		const mark = screen.getByTestId('card-grammar');
		expect(mark.querySelector('[aria-hidden="true"]')?.textContent).toBe('f');
		expect(mark.querySelector('.sr-only')?.textContent).toBe('feminine');
		expect(mark.getAttribute('title')).toBe('feminine');
	});

	it('colours it with the Gender colours aid on', () => {
		open('ru', { pos: 'noun', gender: 'n' }, { visualAids: { genderColors: true } });
		const mark = screen.getByTestId('card-grammar');
		expect(mark.style.color).not.toBe('');
		expect(mark.dataset.gender).toBe('das');
	});

	it("marks a verb's aspect", () => {
		open('ru', { pos: 'verb', aspect: 'perfective', aspectPartners: ['говори́ть'] });
		expect(screen.getByTestId('card-grammar').getAttribute('title')).toBe('perfective');
		expect(screen.getByTestId('card-grammar').textContent).toContain('pf');
		cleanup();
		open('ru', { pos: 'verb', aspect: 'imperfective' });
		expect(screen.getByTestId('card-grammar').textContent).toContain('impf');
	});

	it('marks a common-gender noun m/f and a plural-only one pl, neither coloured (the teachers, R8.6)', () => {
		open('ru', { pos: 'noun', gender: 'common', animate: true }, { visualAids: { genderColors: true } });
		let mark = screen.getByTestId('card-grammar');
		expect(mark.querySelector('[aria-hidden="true"]')?.textContent).toBe('m/f');
		expect(mark.getAttribute('title')).toBe('masculine or feminine');
		expect(mark.style.color).toBe('');
		cleanup();
		open('ru', { pos: 'noun', gender: 'f', number: 'plural-only' }, { visualAids: { genderColors: true } });
		mark = screen.getByTestId('card-grammar');
		expect(mark.querySelector('[aria-hidden="true"]')?.textContent).toBe('pl');
		expect(mark.getAttribute('title')).toBe('plural only');
		expect(mark.style.color).toBe('');
	});

	it('draws nothing for an adjective, no grammar, or German', () => {
		for (const [lang, g] of [
			['ru', { pos: 'adjective' }],
			['ru', null],
			['de', { pos: 'noun', gender: 'm' }]
		] as const) {
			open(lang, g);
			expect(screen.queryByTestId('card-grammar')).toBeNull();
			cleanup();
		}
	});
});
