import { testContext, updateWorkspaces, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import type { Workspace } from '#lib/api/types.ts';
import type { DiagramPart } from './diagrams';

import GrammarDiagram from './GrammarDiagram.svelte';

const parts: DiagramPart[] = [
	{ text: '我', role: 'subject' },
	{ text: '想', role: 'auxiliary' },
	{ text: '去', role: 'predicate' },
	{ text: '中国', role: 'object' }
];

function open(props: { text: string; parts?: DiagramPart[]; force?: boolean }, settings: Record<string, unknown> = {}) {
	const ctx: TestContext = testContext();
	const ws: Workspace = { id: 4, language: 'zh', name: '', settings, updatedAt: 't' };
	updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
	return render(GrammarDiagram, { props: { lang: 'zh-Hans', ...props }, context: ctx.context });
}

afterEach(cleanup);

describe('GrammarDiagram (#276)', () => {
	it('draws one labelled block per part, in order, with its role and line', () => {
		const view = open({ text: '我想去中国。', parts });
		const list = view.getByRole('list', { name: 'Sentence parts' });
		const items = [...list.querySelectorAll('li')];
		expect(items.map((li) => li.textContent?.replace(/\s+/g, ' ').trim())).toEqual([
			'我 subject',
			'想 auxiliary',
			'去 predicate',
			'中国 object'
		]);
		expect(items.map((li) => li.dataset.role)).toEqual(['subject', 'auxiliary', 'predicate', 'object']);
		expect(items.map((li) => li.dataset.line)).toEqual(['solid', 'double', 'double', 'solid']);
		expect(items[0].querySelector('.text')?.getAttribute('lang')).toBe('zh-Hans');
	});

	it('offers the diagram as text', async () => {
		const view = open({ text: '我想去中国。', parts });
		const button = view.getByRole('button', { name: 'Show as text' });
		expect(button.getAttribute('aria-expanded')).toBe('false');
		await fireEvent.click(button);
		expect(view.getByText('我 — subject · 想 — auxiliary · 去 — predicate · 中国 — object')).toBeTruthy();
		expect(view.getByRole('button', { name: 'Hide text' }).getAttribute('aria-expanded')).toBe('true');
	});

	it('shows nothing when the aid is off, without a diagram, or for one that does not fit the text', () => {
		expect(
			open({ text: '我想去中国。', parts }, { visualAids: { grammarDiagrams: false } }).queryByTestId(
				'grammar-diagram'
			)
		).toBeNull();
		cleanup();
		expect(open({ text: '我想去中国。' }).queryByTestId('grammar-diagram')).toBeNull();
		cleanup();
		expect(open({ text: '我想去日本。', parts }).queryByTestId('grammar-diagram')).toBeNull();
	});

	it('draws a preview whatever the switch says (force)', () => {
		const view = open({ text: '我想去中国。', parts, force: true }, { visualAids: { grammarDiagrams: false } });
		expect(view.getByTestId('grammar-diagram')).toBeTruthy();
	});
});
