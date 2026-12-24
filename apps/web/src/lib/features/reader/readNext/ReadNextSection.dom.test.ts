// The library's "Read next" section (#183): the texts at the target with their figures, Show more, the fallback,
// what is still counted, the target select (a workspace-settings patch) and Read for a graded reader not in the
// library; nothing for a language without word counts.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const { goto } = vi.hoisted(() => ({ goto: vi.fn() }));
vi.mock('$app/navigation', () => ({ goto }));
vi.mock('./load', async (orig) => ({
	...(await orig<typeof import('./load')>()),
	loadReadNext: vi.fn(),
	addGraded: vi.fn()
}));

import type { Workspace } from '#lib/api/types.ts';
import type { ReadNextAnswer, ReadNextCandidate } from './api';
import { addGraded, loadReadNext } from './load';
import ReadNextSection from './ReadNextSection.svelte';

let ctx: TestContext = testContext();

const ws = (settings: Record<string, unknown> = {}, language = 'zh'): Workspace => ({
	id: 1,
	language,
	name: '',
	settings,
	updatedAt: 't'
});

function graded(key: string, known: number, bookId: number | null = 7): ReadNextCandidate {
	return {
		key: `graded:${key}`,
		kind: 'graded',
		language: 'zh',
		title: `T-${key}`,
		tokens: 100,
		known,
		percent: known,
		newWords: 100 - known,
		sampled: false,
		graded: { id: key, level: 0, levelName: 'HSK 1', bookId, chapter: 0 }
	};
}

const answer = (candidates: ReadNextCandidate[], pending = 0): ReadNextAnswer => ({
	candidates,
	pending,
	retryAfter: pending ? 2 : 0
});

beforeEach(() => {
	ctx = testContext();
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('ReadNextSection', () => {
	it('lists the texts at the target, nearest first, three then up to ten', async () => {
		vi.mocked(loadReadNext).mockResolvedValue(
			answer(['a', 'b', 'c', 'd', 'e'].map((k, i) => graded(k, 95 + (i % 4))))
		);
		render(ReadNextSection, { context: ctx.context, props: { workspace: ws() } });
		const rows = await screen.findByTestId('read-next-rows');
		expect(rows.querySelectorAll('li')).toHaveLength(3);
		expect(screen.getByRole('link', { name: 'T-a' }).getAttribute('href')).toBe('/reader/book/7/0');
		expect(rows.textContent).toContain('95% known · 5 new words');
		expect(rows.textContent).toContain('Graded reader · HSK 1');
		await fireEvent.click(screen.getByRole('button', { name: 'Show more' }));
		expect(screen.getByTestId('read-next-rows').querySelectorAll('li')).toHaveLength(5);
		expect(screen.queryByRole('button', { name: 'Show more' })).toBeNull();
		expect(screen.getByText(/one new word in 20/)).toBeTruthy();
	});

	it('shows the nearest with their band when nothing is at the target, and what is still counted', async () => {
		vi.mocked(loadReadNext).mockResolvedValue(answer([graded('hard', 80)], 4));
		render(ReadNextSection, { context: ctx.context, props: { workspace: ws() } });
		await screen.findByText('Nothing is at 95% known yet. The nearest:');
		expect(screen.getByTestId('read-next-rows').textContent).toContain('A stretch');
		expect(screen.getByRole('status').textContent).toContain('Counting 4 more texts');
	});

	it('the target comes from the workspace and is saved by merge patch', async () => {
		vi.mocked(loadReadNext).mockResolvedValue(answer([graded('a', 92)]));
		const setSettings = vi
			.spyOn(ctx.session.workspaces, 'setSettings')
			.mockResolvedValue(ws({ readNext: { target: 92 } }));
		render(ReadNextSection, { context: ctx.context, props: { workspace: ws({ readNext: { target: 92 } }) } });
		const select = (await screen.findByLabelText('Aim for')) as HTMLSelectElement;
		expect(select.value).toBe('92');
		expect(select.options).toHaveLength(9);
		await screen.findByRole('link', { name: 'T-a' });
		await fireEvent.change(select, { target: { value: '97' } });
		await waitFor(() => expect(setSettings).toHaveBeenCalledWith(1, { readNext: { target: 97 } }));
	});

	it('Read adds a graded reader that is not in the library, then opens it', async () => {
		vi.mocked(loadReadNext).mockResolvedValue(answer([graded('new', 96, null)]));
		vi.mocked(addGraded).mockResolvedValue(42);
		render(ReadNextSection, { context: ctx.context, props: { workspace: ws() } });
		await fireEvent.click(await screen.findByRole('button', { name: 'Read' }));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/reader/book/42/0'));
		expect(vi.mocked(addGraded).mock.calls[0][0]).toBe(1);
	});

	it('says how to start when there is nothing to suggest', async () => {
		vi.mocked(loadReadNext).mockResolvedValue(answer([]));
		render(ReadNextSection, { context: ctx.context, props: { workspace: ws() } });
		const link = await screen.findByRole('link', { name: 'Find a graded reader or a book' });
		expect(link.getAttribute('href')).toBe('/reader/sources');
	});

	it('is not shown for a language without word counts', () => {
		render(ReadNextSection, { context: ctx.context, props: { workspace: ws({}, 'fr') } });
		expect(screen.queryByTestId('read-next')).toBeNull();
		expect(loadReadNext).not.toHaveBeenCalled();
	});
});
