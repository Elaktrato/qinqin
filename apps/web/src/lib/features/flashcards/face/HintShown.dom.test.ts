// The reading hints as a table (#486): one row per reading system, its label and its values, as the card backs show
// them (ReadingTable) — not an inline "Pinyin: bān Bopomofo: ㄅㄢ" line. Hidden romanisation is respected.
import { cleanup, fireEvent, render, screen, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import type { Entry, Workspace } from '#lib/api/types.ts';
import { testContext, updateWorkspaces } from '#lib/testing/context.ts';
import HintFace from './testing/HintFace.svelte';
import CardHarness from './testing/CardHarness.svelte';
import type { HintPlan } from './hints';
import tableSource from '../cards/ReadingTable.svelte?raw';

afterEach(cleanup);

const entry = {
	id: 1,
	language: 'zh',
	written: '班',
	readings: [
		{ type: 'pinyin', value: 'bān', plain: 'ban1', ord: 0 },
		{ type: 'bopomofo', value: 'ㄅㄢ', plain: 'ㄅㄢ', ord: 1 }
	]
} as unknown as Entry;

function setup(hintPlan: HintPlan, settings: Record<string, unknown> = {}) {
	const ctx = testContext();
	const ws: Workspace = { id: 4, language: 'zh', name: '', settings, updatedAt: 't' };
	updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
	return render(CardHarness, { props: { card: HintFace, cardProps: { entry }, hintPlan }, context: ctx.context });
}

const rows = (table: HTMLElement) =>
	within(table)
		.getAllByRole('row')
		.map((row) => [
			within(row).getByRole('rowheader').textContent,
			within(row).getByRole('cell').textContent?.trim()
		]);

describe('HintShown readings (#486)', () => {
	it('the reading hint is a table: one row per reading system, label and value', () => {
		const { container } = setup({ always: ['reading'], onRequest: [] });
		const hint = container.querySelector<HTMLElement>('[data-hint="reading"]')!;
		const table = within(hint).getByRole('table', { name: 'Readings' });
		expect(rows(table)).toEqual([
			['Pinyin', 'bān'],
			['Bopomofo', 'ㄅㄢ']
		]);
		expect(hint.textContent).not.toMatch(/Pinyin:|Bopomofo:/);
		expect(table.querySelector('[lang="zh-Latn-pinyin"]')?.textContent).toBe('bān');
		// Compact rows: a hint sits above the answer area and must not push a writing pad off the screen.
		expect(table.classList.contains('compact')).toBe(true);
		expect(tableSource).toMatch(/\.compact th,\s*\.compact td\s*\{[^}]*padding-block:\s*0/);
	});

	it('with pinyin hidden the reading hint has no pinyin row, and the romanisation hint is a table of the hidden ones', async () => {
		const { container } = setup(
			{ always: [], onRequest: ['reading', 'romanisation'] },
			{ romanisation: { pinyin: 'never' } }
		);
		expect(container.textContent).not.toContain('bān');
		await fireEvent.click(screen.getByRole('button', { name: 'Hint' }));
		const reading = container.querySelector<HTMLElement>('[data-hint="reading"]')!;
		expect(rows(within(reading).getByRole('table'))).toEqual([['Bopomofo', 'ㄅㄢ']]);
		expect(container.textContent).not.toContain('bān');
		await fireEvent.click(screen.getByRole('button', { name: 'Hint' }));
		const roman = container.querySelector<HTMLElement>('[data-hint="romanisation"]')!;
		const table = within(roman).getByRole('table', { name: 'Romanisation' });
		expect(rows(table)).toEqual([['Pinyin', 'bān']]);
	});
});
