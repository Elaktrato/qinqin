import { testContext, updateWorkspaces, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Workspace } from '#lib/api/types.ts';

const { getCompounds } = vi.hoisted(() => ({ getCompounds: vi.fn() }));
vi.mock('#lib/api/compounds.ts', () => ({ getCompounds }));

import WordMap from './WordMap.svelte';

const entry = {
	written: '主动',
	language: 'zh',
	senseGroups: [{ glosses: ['active', 'opposite: passive 被動|被动[bei4 dong4]'], xrefs: [], tags: [] }]
};

function open(settings: Record<string, unknown> = {}, props: Record<string, unknown> = {}) {
	const ctx: TestContext = testContext();
	const ws: Workspace = { id: 4, language: 'zh', name: '', settings, updatedAt: 't' };
	updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
	return render(WordMap, { props: { entryId: 9, entry, ...props }, context: ctx.context });
}

beforeEach(() => {
	getCompounds.mockReset().mockResolvedValue([
		{
			char: '动',
			words: [
				{
					id: 2,
					language: 'zh',
					kind: 'word',
					written: '运动',
					readings: [{ type: 'pinyin', value: 'yùndòng', plain: 'yundong', ord: 0 }],
					attrs: {},
					radicalId: null,
					glosses: [{ dictionaryId: 1, gloss: 'sport' }]
				}
			]
		}
	]);
});
afterEach(cleanup);

describe('WordMap (#276)', () => {
	it('draws the word, a named branch per kind and links to the words', async () => {
		const view = open();
		await waitFor(() => expect(view.container.querySelector('[data-kind="compounds"]')).toBeTruthy());
		expect(getCompounds).toHaveBeenCalledWith(9);
		expect(view.getByRole('heading', { name: 'Word map' })).toBeTruthy();
		expect(view.container.querySelector('.hub')?.textContent).toBe('主动');
		const kinds = [...view.container.querySelectorAll('.branch')].map((b) => (b as HTMLElement).dataset.kind);
		expect(kinds).toEqual(['compounds', 'opposites']);
		expect(view.getByText('Words with the same character')).toBeTruthy();
		expect(view.getByText('with 动')).toBeTruthy();
		const sport = view.getByRole('link', { name: /运动/ });
		expect(sport.getAttribute('href')).toBe('/entry/2');
		expect(sport.textContent).toContain('yùndòng');
		expect(view.getByRole('link', { name: '被动' }).getAttribute('href')).toBe('/search?q=%E8%A2%AB%E5%8A%A8');
	});

	it('offers the map as text', async () => {
		const view = open();
		await waitFor(() => expect(view.container.querySelector('[data-kind="compounds"]')).toBeTruthy());
		await fireEvent.click(view.getByRole('button', { name: 'Show as text' }));
		const lines = [...view.container.querySelectorAll('.text-alt li')].map((li) => li.textContent);
		expect(lines).toEqual(['Words with 动: 运动 yùndòng (sport)', 'Opposites: 被动']);
	});

	it('hides a hidden romanisation', async () => {
		const view = open({ romanisation: { pinyin: 'never' } });
		await waitFor(() => expect(view.container.querySelector('[data-kind="compounds"]')).toBeTruthy());
		expect(view.getByRole('link', { name: /运动/ }).textContent).not.toContain('yùndòng');
	});

	it('shows nothing and asks nothing with the aid off', async () => {
		const view = open({ visualAids: { wordMaps: false } });
		await Promise.resolve();
		expect(view.queryByTestId('word-map')).toBeNull();
		expect(getCompounds).not.toHaveBeenCalled();
	});

	it('still shows what the page has when the compounds fail', async () => {
		getCompounds.mockRejectedValue(new Error('offline'));
		const view = open();
		await waitFor(() => expect(getCompounds).toHaveBeenCalled());
		expect(view.container.querySelector('[data-kind="opposites"]')).toBeTruthy();
		expect(view.container.querySelector('[data-kind="compounds"]')).toBeNull();
	});
});
