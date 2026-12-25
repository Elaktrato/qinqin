import { setAi, testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { JournalEntry, Review } from './types';

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('./store', () => ({ listEntries: vi.fn(), getReview: vi.fn() }));
vi.mock('./photoDraftStore', () => ({ loadDraft: vi.fn(() => null), clearDraft: vi.fn() }));
vi.mock('./api', () => ({ photoObjectUrl: vi.fn(async () => 'blob:x') }));
vi.mock('./conversation/conversations', () => ({ listConversations: vi.fn(async () => []) }));

import EntriesColumn from './EntriesColumn.svelte';
import { textHash } from './textHash';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import columnSource from './EntriesColumn.svelte?raw';

import { listEntries, getReview } from './store';
import { loadDraft } from './photoDraftStore';
import { listConversations } from './conversation/conversations';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

function entry(id: string, date: string, title: string): JournalEntry {
	return {
		id,
		date,
		title,
		text: '',
		source: 'typed',
		createdAt: `${date}T10:00:00Z`,
		updatedAt: `${date}T10:00:00Z`
	};
}

beforeEach(() => {
	vi.mocked(listEntries).mockResolvedValue([entry('b', '2026-11-16', '週末'), entry('a', '2026-11-10', 'Dinner')]);
	vi.mocked(getReview).mockImplementation(async (_ws, id) => (id === 'b' ? ({ entryId: 'b' } as Review) : null));
	vi.mocked(loadDraft).mockReturnValue(null);
	vi.mocked(listConversations).mockReset().mockResolvedValue([]);
});
afterEach(cleanup);

function renderColumn(over: Record<string, unknown> = {}) {
	return render(EntriesColumn, {
		props: {
			workspaceId: 1,
			workspaceName: 'Chinese',
			language: 'zh',
			currentId: null,
			primaryNew: true,
			onideas: vi.fn(),
			...over
		},
		context: ctx.context
	});
}

describe('EntriesColumn in the JournalList look (#362)', () => {
	it("opens with Ideas for today and the one primary, Write today's entry; then Talk it through and From a photo", async () => {
		const onideas = vi.fn();
		setAi(ctx.session);
		renderColumn({ onideas });
		// One ideas place: no extra section heading over the link (it said "Today's idea" beside "Ideas for today").
		expect(screen.queryByRole('heading')).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Ideas for today' }));
		expect(onideas).toHaveBeenCalled();
		const write = screen.getByRole('link', { name: "Write today's entry" });
		expect(write.getAttribute('href')).toBe('/journal/new');
		expect(primaryActions(document.body)).toEqual([write]);
		expect(screen.getByRole('link', { name: /Talk it through/ }).getAttribute('href')).toBe('/journal/talk');
		expect(screen.getByRole('link', { name: /From a photo of a page/ }).getAttribute('href')).toBe(
			'/journal/photo'
		);
	});

	it("has no Talk it through while the learner's AI switch is off (the photo stays: it reads offline)", () => {
		ctx.session.features.set({ list: [{ id: 'ai', enabled: false }], status: 'ready' });
		renderColumn();
		expect(screen.queryByRole('link', { name: /Talk it through/ })).toBeNull();
		expect(screen.getByRole('link', { name: /From a photo of a page/ })).toBeTruthy();
	});

	it('has no Talk it through without an AI key and no conversations, and no hint pointing to the settings', async () => {
		setAi(ctx.session, false);
		renderColumn();
		await waitFor(() => expect(listConversations).toHaveBeenCalledWith(1));
		expect(screen.queryByRole('link', { name: /Talk it through/ })).toBeNull();
		expect(document.querySelector('a[href="/settings?tab=ai"]')).toBeNull();
	});

	it('keeps Talk it through without an AI key while conversations from before are there to read', async () => {
		vi.mocked(listConversations).mockResolvedValue([
			{ id: 'c1', topic: '周末', level: 'beginner', messageCount: 2, createdAt: '', updatedAt: '' }
		]);
		setAi(ctx.session, false);
		renderColumn();
		expect((await screen.findByRole('link', { name: /Talk it through/ })).getAttribute('href')).toBe(
			'/journal/talk'
		);
	});

	it('asks for the conversations only without AI: not with a key, not with the switch off', () => {
		setAi(ctx.session);
		renderColumn();
		cleanup();
		ctx.session.features.set({ list: [{ id: 'ai', enabled: false }], status: 'ready' });
		setAi(ctx.session, false);
		renderColumn();
		expect(listConversations).not.toHaveBeenCalled();
	});

	it('the ideas link is phone-only (the margin holds the ideas from 45rem) and absent without onideas', () => {
		expect(columnSource).toMatch(/@media \(min-width: 45rem\) \{\s*\.ideas \{\s*display: none;/);
		renderColumn({ onideas: undefined });
		expect(screen.queryByRole('button', { name: 'Ideas for today' })).toBeNull();
	});

	it('Write is secondary beside an open entry (primaryNew false)', async () => {
		renderColumn({ primaryNew: false });
		expect(primaryActions(document.body)).toHaveLength(0);
	});

	it('lists the entries as dated rows with their status from the review and the count line', async () => {
		vi.mocked(listEntries).mockResolvedValue([
			{ ...entry('b', '2026-11-16', '週末'), text: '週末に' },
			{ ...entry('a', '2026-11-10', 'Dinner'), text: 'abc' },
			entry('c', '2026-11-09', 'Old')
		]);
		vi.mocked(getReview).mockImplementation(async (_ws, id) =>
			id === 'b'
				? ({
						entryId: 'b',
						textHash: textHash('週末に'),
						annotations: [{ kind: 'mistake' }, { kind: 'mistake' }]
					} as Review)
				: id === 'a'
					? ({ entryId: 'a', textHash: textHash('other'), annotations: [] } as unknown as Review)
					: null
		);
		renderColumn({ currentId: 'a' });
		const list = await screen.findByRole('list', { name: 'Entries' });
		const rows = within(list).getAllByRole('link');
		expect(rows[0].getAttribute('href')).toBe('/journal/e/b');
		await waitFor(() => expect(rows[0].textContent).toContain('2 corrections'));
		expect(rows[0].textContent).toContain('16');
		expect(rows[0].textContent).toContain('Nov');
		expect(rows[0].querySelector('[lang="zh-Hans"]')?.textContent).toBe('週末');
		expect(rows[1].textContent).toContain('Changed since the review');
		expect(rows[1].getAttribute('aria-current')).toBe('page');
		expect(rows[2].textContent).toContain('Draft');
		expect(screen.getByText('3 entries')).toBeTruthy();
	});

	it('offers a saved photo draft and the settings icon button', async () => {
		vi.mocked(loadDraft).mockReturnValue({ photoId: 'p1' } as never);
		renderColumn();
		expect(await screen.findByRole('link', { name: /Resume photo draft/ })).toBeTruthy();
		const settings = screen.getByRole('link', { name: 'Journal settings' });
		expect(settings.getAttribute('href')).toBe('/journal/settings');
	});

	it('shows Retry on a load error and the empty text when there are no entries', async () => {
		vi.mocked(listEntries).mockRejectedValueOnce(new Error('down'));
		renderColumn();
		expect(await screen.findByRole('button', { name: 'Retry' })).toBeTruthy();
		vi.mocked(listEntries).mockResolvedValueOnce([]);
		cleanup();
		renderColumn();
		expect(await screen.findByText(/No entries yet/)).toBeTruthy();
	});
});
