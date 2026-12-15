import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { SharedNote } from '#lib/api/sharedNotes.ts';

// The entry page's shared mnemonics (#332): order, anonymity, votes, copy into my note, sharing, withdrawing.
vi.mock('#lib/api/sharedNotes.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/sharedNotes.ts')>();
	return {
		...real,
		loadSharedNotes: vi.fn(),
		publishSharedNote: vi.fn(),
		editSharedNote: vi.fn(),
		withdrawSharedNote: vi.fn(),
		voteSharedNote: vi.fn()
	};
});
vi.mock('#lib/api/groups.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/groups.ts')>();
	return { ...real, myGroups: vi.fn() };
});
vi.mock('./store', async (orig) => {
	const real = await orig<typeof import('./store')>();
	return { ...real, loadNote: vi.fn(), saveNote: vi.fn() };
});

import { ApiError } from '#lib/api/client.ts';
import * as api from '#lib/api/sharedNotes.ts';
import * as groups from '#lib/api/groups.ts';
import { loadNote, saveNote } from './store';
import SharedNotes from './SharedNotes.svelte';

const base: SharedNote = {
	id: 1,
	entryId: 5,
	text: '',
	language: 'en',
	group: null,
	allGroups: false,
	anonymous: false,
	author: null,
	mine: false,
	votes: 0,
	voted: false,
	hidden: false,
	createdAt: '2026-12-02T09:00:00Z',
	updatedAt: '2026-12-02T09:00:00Z'
};
const named: SharedNote = {
	...base,
	id: 11,
	text: 'Frau <b>und</b> Kind',
	language: 'de',
	votes: 4,
	author: { userId: 9, username: 'tom' }
};
const anon: SharedNote = {
	...base,
	id: 12,
	text: 'woman and child',
	language: 'en',
	votes: 1,
	anonymous: true,
	group: { id: 3, name: 'Class 3B' }
};
const mine: SharedNote = {
	...base,
	id: 13,
	text: 'my own',
	mine: true,
	anonymous: true,
	author: { userId: 4, username: 'ana' }
};

beforeEach(() => {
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
		}
	]);
	vi.mocked(api.loadSharedNotes).mockResolvedValue([named, anon, mine]);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

const items = async () => {
	await screen.findByText('my own');
	return screen.getAllByRole('listitem');
};

describe('SharedNotes', () => {
	it('lists the interface language first, as text, and never names an anonymous author', async () => {
		render(SharedNotes, { entryId: 5, entryLanguage: 'zh', workspaceId: 3 });
		const li = await items();
		expect(li.map((l) => l.querySelector('.text')?.textContent)).toEqual([
			'woman and child',
			'my own',
			'Frau <b>und</b> Kind'
		]);
		expect(li[2].querySelector('b')).toBeNull();
		expect(within(li[0]).getByText(/Anonymous/)).toBeTruthy();
		expect(within(li[0]).getByText(/Group Class 3B/)).toBeTruthy();
		expect(within(li[0]).queryByRole('button', { name: 'Block author' })).toBeNull();
		expect(within(li[2]).getByText(/by tom/)).toBeTruthy();
		expect(within(li[2]).getByText(/4 upvotes/)).toBeTruthy();
		expect(within(li[2]).getByRole('button', { name: 'Block author' })).toBeTruthy();
		expect(within(li[1]).getByText('Shared anonymously: only you see that it is yours.')).toBeTruthy();
		expect(within(li[1]).queryByRole('button', { name: 'Upvote' })).toBeNull();
	});

	it('upvotes and takes the vote back', async () => {
		vi.mocked(api.voteSharedNote).mockResolvedValueOnce({ votes: 5, voted: true });
		render(SharedNotes, { entryId: 5, entryLanguage: 'zh', workspaceId: 3 });
		const li = (await items())[2];
		await fireEvent.click(within(li).getByRole('button', { name: 'Upvote' }));
		expect(api.voteSharedNote).toHaveBeenCalledWith(11, true);
		await waitFor(() => expect(within(li).getByText(/5 upvotes/)).toBeTruthy());
		expect(within(li).getByRole('button', { name: 'Upvote' }).getAttribute('aria-pressed')).toBe('true');
	});

	it('copies into my note, keeping copiedFrom, and tells the page', async () => {
		vi.mocked(loadNote).mockResolvedValue({ entryId: 5, text: 'mine', extra: { pinned: true } });
		vi.mocked(saveNote).mockResolvedValue(null);
		const oncopied = vi.fn();
		render(SharedNotes, { entryId: 5, entryLanguage: 'zh', workspaceId: 3, oncopied });
		const li = (await items())[0];
		await fireEvent.click(within(li).getByRole('button', { name: 'Copy into my note' }));
		await waitFor(() => expect(oncopied).toHaveBeenCalled());
		expect(saveNote).toHaveBeenCalledWith(3, 5, 'mine\n\nwoman and child', {
			entryId: 5,
			text: 'mine',
			extra: { pinned: true, copiedFrom: 12 }
		});
		expect(screen.getByRole('status').textContent).toBe('Copied into your note.');
	});

	it('shares to a group anonymously and says who sees it', async () => {
		vi.mocked(api.publishSharedNote).mockImplementation(async (_e, input) => ({
			...base,
			id: 20,
			text: input.text,
			mine: true
		}));
		render(SharedNotes, { entryId: 5, entryLanguage: 'zh', workspaceId: 3 });
		await items();
		await fireEvent.click(screen.getByRole('button', { name: 'Share a mnemonic' }));
		expect(screen.getByText(/Everyone on this server who uses shared mnemonics/)).toBeTruthy();
		await fireEvent.input(screen.getByRole('textbox', { name: 'Your mnemonic' }), {
			target: { value: '  good = woman + child \r\n' }
		});
		await fireEvent.click(screen.getByRole('radio', { name: /Class 3B/ }));
		expect(screen.getByText('The members of Class 3B can see it, upvote it and copy it.')).toBeTruthy();
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Share anonymously' }));
		expect(screen.getByText(/server administrators can see it if someone reports/)).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Share' }));
		await waitFor(() => expect(api.publishSharedNote).toHaveBeenCalled());
		expect(api.publishSharedNote).toHaveBeenCalledWith(5, {
			text: 'good = woman + child',
			language: 'en',
			anonymous: true,
			groupId: 3
		});
		expect(await screen.findByText('good = woman + child')).toBeTruthy();
	});

	it("withdraws one's own after confirming", async () => {
		vi.mocked(api.withdrawSharedNote).mockResolvedValue(undefined);
		render(SharedNotes, { entryId: 5, entryLanguage: 'zh', workspaceId: 3 });
		const li = (await items())[1];
		await fireEvent.click(within(li).getByRole('button', { name: 'Withdraw' }));
		expect(within(li).getByText('Withdraw this mnemonic? Its upvotes go too.')).toBeTruthy();
		await fireEvent.click(within(li).getByRole('button', { name: 'Withdraw' }));
		await waitFor(() => expect(screen.queryByText('my own')).toBeNull());
		expect(api.withdrawSharedNote).toHaveBeenCalledWith(13);
	});
});

describe('SharedNotes when the server cannot be reached (#455)', () => {
	it('says calmly that shared mnemonics need a connection: no error, no retry, no Share', async () => {
		vi.mocked(api.loadSharedNotes).mockRejectedValue(new TypeError('Failed to fetch'));
		render(SharedNotes, { entryId: 5, entryLanguage: 'zh', workspaceId: 3 });
		expect(await screen.findByText('Shared mnemonics need a connection.')).toBeTruthy();
		expect(screen.queryByText('The shared mnemonics could not be loaded.')).toBeNull();
		expect(screen.queryByRole('alert')).toBeNull();
		expect(screen.queryByRole('button')).toBeNull();
	});

	it('back online the mnemonics load', async () => {
		vi.mocked(api.loadSharedNotes)
			.mockRejectedValueOnce(new ApiError(504, 'timeout'))
			.mockResolvedValueOnce([named]);
		render(SharedNotes, { entryId: 5, entryLanguage: 'zh', workspaceId: 3 });
		await screen.findByText('Shared mnemonics need a connection.');
		window.dispatchEvent(new Event('online'));
		expect(await screen.findByText('Frau <b>und</b> Kind')).toBeTruthy();
	});

	it('keeps the error with Try again for a server error while online', async () => {
		vi.mocked(api.loadSharedNotes).mockRejectedValue(new ApiError(500, 'boom'));
		render(SharedNotes, { entryId: 5, entryLanguage: 'zh', workspaceId: 3 });
		expect(await screen.findByRole('button', { name: 'Try again' })).toBeTruthy();
		expect(screen.getByText('The shared mnemonics could not be loaded.')).toBeTruthy();
	});
});

describe('SharedNotes to all my groups (#361, contract 142)', () => {
	it('offers All my groups when you are in a group, says who sees it and publishes allGroups', async () => {
		vi.mocked(api.publishSharedNote).mockImplementation(async (_e, input) => ({
			...base,
			id: 21,
			text: input.text,
			mine: true,
			allGroups: true
		}));
		render(SharedNotes, { entryId: 5, entryLanguage: 'zh', workspaceId: 3 });
		await items();
		await fireEvent.click(screen.getByRole('button', { name: 'Share a mnemonic' }));
		await fireEvent.input(screen.getByRole('textbox', { name: 'Your mnemonic' }), {
			target: { value: 'gu = old + tap' }
		});
		await fireEvent.click(screen.getByRole('radio', { name: 'All my groups' }));
		expect(screen.getByText('The members of all your groups can see it, upvote it and copy it.')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Share' }));
		await waitFor(() => expect(api.publishSharedNote).toHaveBeenCalled());
		expect(api.publishSharedNote).toHaveBeenCalledWith(5, {
			text: 'gu = old + tap',
			language: 'en',
			anonymous: false,
			allGroups: true
		});
		const item = (await screen.findByText('gu = old + tap')).closest('li')!;
		expect(within(item).getByText(/All my groups/)).toBeTruthy();
	});

	it('editing an all-groups note keeps that audience', async () => {
		vi.mocked(api.loadSharedNotes).mockResolvedValue([{ ...mine, allGroups: true }]);
		render(SharedNotes, { entryId: 5, entryLanguage: 'zh', workspaceId: 3 });
		await screen.findByText('my own');
		await fireEvent.click(screen.getByRole('button', { name: 'Edit' }));
		expect(screen.getByRole('radio', { name: 'All my groups' }).getAttribute('aria-checked')).toBe('true');
	});
});

describe('an all-groups note seen by another member', () => {
	it('says it is shared with groups you share with the author', async () => {
		vi.mocked(api.loadSharedNotes).mockResolvedValue([{ ...named, allGroups: true }]);
		render(SharedNotes, { entryId: 5, entryLanguage: 'zh', workspaceId: 3 });
		const item = (await screen.findByText('Frau <b>und</b> Kind')).closest('li')!;
		expect(within(item).getByText(/Groups you share/)).toBeTruthy();
	});
});
