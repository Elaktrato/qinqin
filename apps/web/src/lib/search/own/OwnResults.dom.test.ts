import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fixture from '../../../../../../docs/contracts/search/results.json';
import { testContext, updateWorkspaces } from '#lib/testing/context.ts';
import type { Workspace } from '#lib/api/types.ts';
import { ApiError } from '#lib/api/client.ts';
import type { OwnAnswer } from '#lib/api/ownSearch.ts';

vi.mock('#lib/api/ownSearch.ts', async (orig) => ({
	...(await orig<typeof import('#lib/api/ownSearch.ts')>()),
	searchOwn: vi.fn()
}));

import { searchOwn } from '#lib/api/ownSearch.ts';
import OwnResults from './OwnResults.svelte';

const searchMock = vi.mocked(searchOwn);
const answer = fixture.answers[0].answer as OwnAnswer;

function withWorkspace(settings: Record<string, unknown>) {
	const ctx = testContext();
	const ws: Workspace = { id: 4, language: 'zh', name: '', settings, updatedAt: 't' };
	updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
	return ctx.context;
}

beforeEach(() => searchMock.mockReset());
afterEach(cleanup);

describe('OwnResults', () => {
	it('shows the counts, the groups, the marked hits and the links', async () => {
		searchMock.mockResolvedValue({ ...answer, query: '学习', expanded: [] });
		const { container } = render(OwnResults, {
			props: { query: '学习', workspaceId: 4, language: 'zh' },
			context: withWorkspace({})
		});
		await screen.findByRole('heading', { name: 'Journal' });
		expect(searchMock).toHaveBeenCalledWith(4, '学习', { source: undefined, limit: 20, offset: 0 });
		const chips = screen
			.getAllByRole('button', { pressed: false })
			.map((b) => b.textContent?.replace(/\s+/g, ' ').trim());
		expect(chips).toEqual(['Journal 1', 'Books 1', 'Notes 1', 'Sentences 2']);
		expect(screen.getByRole('button', { pressed: true }).textContent?.replace(/\s+/g, ' ').trim()).toBe('All 5');
		const hrefs = [...container.querySelectorAll('a.result')].map((a) => a.getAttribute('href'));
		expect(hrefs).toEqual(fixture.answers[0].hrefs);
		expect([...container.querySelectorAll('mark')].map((m) => m.textContent)).toEqual([
			'学习',
			'学习',
			'学习',
			'学习',
			'学习'
		]);
		expect(screen.getByText('3 matches')).toBeTruthy();
		// 5 results of 5: nothing more to load.
		expect(screen.queryByRole('button', { name: 'Show more' })).toBeNull();
	});

	it('filters by a source and loads more', async () => {
		searchMock.mockResolvedValue({ ...answer, total: 7 });
		render(OwnResults, { props: { query: '学习', workspaceId: 4, language: 'zh' }, context: withWorkspace({}) });
		await fireEvent.click(await screen.findByRole('button', { name: /^Books/ }));
		await waitFor(() =>
			expect(searchMock).toHaveBeenLastCalledWith(4, '学习', { source: 'book', limit: 20, offset: 0 })
		);
		await fireEvent.click(await screen.findByRole('button', { name: 'Show more' }));
		await waitFor(() =>
			expect(searchMock).toHaveBeenLastCalledWith(4, '学习', { source: 'book', limit: 20, offset: 5 })
		);
	});

	it('names what the query also stood for, without hidden romanisation', async () => {
		searchMock.mockResolvedValue({ ...answer, query: 'xuexi' });
		render(OwnResults, { props: { query: 'xuexi', workspaceId: 4, language: 'zh' }, context: withWorkspace({}) });
		expect(await screen.findByText('Also searched for 学习 (xuéxí).')).toBeTruthy();
		cleanup();
		render(OwnResults, {
			props: { query: 'xuexi', workspaceId: 4, language: 'zh' },
			context: withWorkspace({ romanisation: { pinyin: 'never' } })
		});
		expect(await screen.findByText('Also searched for 学习.')).toBeTruthy();
		expect(document.body.textContent).not.toContain('xuéxí');
	});

	it('says when nothing matches, and shows an error with a retry', async () => {
		searchMock.mockResolvedValueOnce({
			query: '猫',
			expanded: [],
			counts: { journal: 0, book: 0, note: 0, sentence: 0 },
			total: 0,
			results: []
		});
		render(OwnResults, { props: { query: '猫', workspaceId: 4, language: 'zh' }, context: withWorkspace({}) });
		expect(await screen.findByText('Your journal, books, notes and sentences do not contain “猫”.')).toBeTruthy();
		cleanup();
		searchMock.mockRejectedValueOnce(new ApiError(500, '{"error":"internal","message":"x"}'));
		render(OwnResults, { props: { query: '猫', workspaceId: 4, language: 'zh' }, context: withWorkspace({}) });
		expect(await screen.findByRole('alert')).toBeTruthy();
		searchMock.mockResolvedValueOnce({ ...answer });
		await fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
		expect((await screen.findAllByRole('heading', { name: 'Books' })).length).toBeGreaterThan(0);
	});

	it('renders nothing without a query or a workspace', () => {
		const { container } = render(OwnResults, {
			props: { query: '', workspaceId: 4, language: 'zh' },
			context: withWorkspace({})
		});
		expect(container.querySelector('[data-testid="own-results"]')).toBeNull();
		expect(searchMock).not.toHaveBeenCalled();
	});
});
