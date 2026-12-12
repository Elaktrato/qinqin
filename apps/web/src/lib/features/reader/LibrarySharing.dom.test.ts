import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../../docs/contracts/library-sharing/api.json';

// The shared library's components (#322): the share panel, the Shared with you section and the group highlights.
vi.mock('$app/navigation', () => ({ goto: vi.fn(() => Promise.resolve()) }));
vi.mock('#lib/api/libraryShare.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/libraryShare.ts')>();
	return {
		...real,
		getBookShare: vi.fn(),
		putBookShare: vi.fn(),
		stopSharingBook: vi.fn(),
		loadSharedBooks: vi.fn(),
		openSharedBook: vi.fn(),
		removeGroupBook: vi.fn(),
		loadGroupHighlights: vi.fn(),
		showMyHighlights: vi.fn()
	};
});
vi.mock('#lib/api/groups.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/groups.ts')>();
	return { ...real, myGroups: vi.fn() };
});

import { goto } from '$app/navigation';
import * as api from '#lib/api/libraryShare.ts';
import * as groups from '#lib/api/groups.ts';
import type { Book } from '#lib/api/types.ts';
import BookSharePanel from './BookSharePanel.svelte';
import GroupHighlights from './GroupHighlights.svelte';
import SharedBooks from './SharedBooks.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
	vi.mocked(groups.myGroups).mockResolvedValue([
		{
			id: 3,
			name: 'Class 3B',
			description: '',
			locked: false,
			memberCount: 9,
			admins: [],
			role: 'member',
			status: 'active',
			joinedAt: null
		},
		{
			id: 5,
			name: 'Asked',
			description: '',
			locked: false,
			memberCount: 2,
			admins: [],
			role: 'member',
			status: 'pending',
			joinedAt: null
		}
	]);
	vi.mocked(api.getBookShare).mockResolvedValue(null);
	vi.mocked(api.putBookShare).mockResolvedValue(structuredClone(fx.share.answer.share));
	vi.mocked(api.stopSharingBook).mockResolvedValue();
	vi.mocked(api.loadSharedBooks).mockResolvedValue(structuredClone(fx.list.answer) as api.SharedBooks);
	vi.mocked(api.openSharedBook).mockResolvedValue({ id: 88 } as Book);
	vi.mocked(api.removeGroupBook).mockResolvedValue();
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('BookSharePanel', () => {
	it('says who is responsible, shares with an active group with highlights off by default, then stops', async () => {
		render(BookSharePanel, { props: { bookId: 41 }, context: ctx.context });
		const group = await screen.findByRole('checkbox', { name: 'Class 3B' });
		expect(screen.getByText(/you are responsible for this/)).toBeTruthy();
		expect(screen.queryByRole('checkbox', { name: 'Asked' })).toBeNull();
		await fireEvent.click(group);
		const highlights = screen.getByRole('switch', { name: "Readers in Class 3B may see each other's highlights" });
		expect(highlights.getAttribute('aria-checked')).toBe('false');
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		await waitFor(() => expect(api.putBookShare).toHaveBeenCalledWith(41, [{ id: 3, highlights: false }]));
		expect(await screen.findByText('Saved.')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Stop sharing' }));
		await waitFor(() => expect(api.stopSharingBook).toHaveBeenCalledWith(41));
	});
});

describe('SharedBooks', () => {
	it('lists the books of the workspace language; Read opens a copy here or the one already there', async () => {
		render(SharedBooks, { props: { workspaceId: 6, language: 'zh' }, context: ctx.context });
		expect(await screen.findByText(/Shared by tom in Class 3B/)).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Read 西游记' }));
		await waitFor(() => expect(api.openSharedBook).toHaveBeenCalledWith(41, 6));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/reader/book/88/0'));
		cleanup();
		render(SharedBooks, { props: { workspaceId: 5, language: 'zh' }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Read 西游记' }));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/reader/book/77/0'));
		expect(api.openSharedBook).toHaveBeenCalledTimes(1);
	});
	it('shows nothing of another language, and a group admin removes a book', async () => {
		render(SharedBooks, { props: { workspaceId: 6, language: 'ja' }, context: ctx.context });
		expect(await screen.findByText('Nobody shares a book in this language with you yet.')).toBeTruthy();
		cleanup();
		const list = structuredClone(fx.list.answer) as api.SharedBooks;
		list.withMe[0].groups[0].admin = true;
		vi.mocked(api.loadSharedBooks).mockResolvedValue(list);
		render(SharedBooks, { props: { workspaceId: 6, language: 'zh' }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Remove from Class 3B' }));
		await waitFor(() => expect(api.removeGroupBook).toHaveBeenCalledWith(3, 41));
		expect(await screen.findByText('Removed from Class 3B.')).toBeTruthy();
	});
});

describe('GroupHighlights', () => {
	it('is not there while the sharer has not allowed group highlights', async () => {
		vi.mocked(api.loadGroupHighlights).mockResolvedValue({ enabled: false, show: false, highlights: [] });
		render(GroupHighlights, {
			props: { bookId: 77, lang: 'zh', titles: {}, onjump: () => {} },
			context: ctx.context
		});
		await waitFor(() => expect(api.loadGroupHighlights).toHaveBeenCalledWith(77));
		expect(screen.queryByRole('heading', { name: 'Group highlights' })).toBeNull();
	});
	it('lists others by author, jumps, and switches the reader’s own on', async () => {
		const answer = structuredClone(fx.highlights.answer) as api.GroupHighlights;
		vi.mocked(api.loadGroupHighlights).mockResolvedValue({ ...answer, show: false });
		vi.mocked(api.showMyHighlights).mockResolvedValue(answer);
		const onjump = vi.fn();
		render(GroupHighlights, { props: { bookId: 77, lang: 'zh', titles: {}, onjump }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Go to this highlight by tom' }));
		expect(onjump).toHaveBeenCalledWith(expect.objectContaining({ chapter: 0, paragraph: 2 }));
		expect(screen.getByText('a mountain')).toBeTruthy();
		const mine = screen.getByRole('switch', { name: 'Show my highlights and notes to the group' });
		expect(mine.getAttribute('aria-checked')).toBe('false');
		await fireEvent.click(mine);
		await waitFor(() => expect(api.showMyHighlights).toHaveBeenCalledWith(77, true));
	});
});
