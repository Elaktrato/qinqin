// The Community place (#364, Community boards): underline tabs, the tab in the address, Friends and Challenges follow
// `social`, and the friends tab's requests are answered in place.
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/friends/api.json';
import { testContext } from '#lib/testing/context.ts';

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('#lib/api/friends.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/friends.ts')>();
	return { ...real, loadFriends: vi.fn(), acceptRequest: vi.fn(), deleteRequest: vi.fn() };
});
vi.mock('#lib/api/groups.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/groups.ts')>();
	return { ...real, myGroups: vi.fn() };
});
vi.mock('#lib/api/activityFeed.ts', () => ({ groupFeed: vi.fn(), reactToItem: vi.fn() }));
vi.mock('#lib/api/challenges.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/challenges.ts')>();
	return { ...real, loadChallenges: vi.fn(), loadChallenge: vi.fn() };
});
vi.mock('#lib/api/classes.ts', () => ({ myAssignments: vi.fn() }));
vi.mock('#lib/api/sharedDecks.ts', () => ({ listSharedDecks: vi.fn() }));
vi.mock('#lib/api/sharedNotes.ts', () => ({ loadNotesForWords: vi.fn() }));

import { goto } from '$app/navigation';
import * as friends from '#lib/api/friends.ts';
import * as groups from '#lib/api/groups.ts';
import * as feed from '#lib/api/activityFeed.ts';
import * as challenges from '#lib/api/challenges.ts';
import * as classes from '#lib/api/classes.ts';
import * as decks from '#lib/api/sharedDecks.ts';
import * as notes from '#lib/api/sharedNotes.ts';
import { updateWorkspaces } from '#lib/testing/context.ts';
import type { Workspace } from '#lib/api/types.ts';
import CommunityPlace from './CommunityPlace.svelte';

beforeEach(() => {
	vi.mocked(friends.loadFriends).mockResolvedValue(friends.decodeFriends(structuredClone(fx.friends.answer)));
	vi.mocked(friends.acceptRequest).mockResolvedValue();
	vi.mocked(groups.myGroups).mockResolvedValue([]);
	vi.mocked(feed.groupFeed).mockResolvedValue([]);
	vi.mocked(challenges.loadChallenges).mockResolvedValue({ groups: [], challenges: [], kinds: [] });
	vi.mocked(challenges.loadChallenge).mockResolvedValue(null);
	vi.mocked(classes.myAssignments).mockResolvedValue([]);
	vi.mocked(decks.listSharedDecks).mockResolvedValue([]);
	vi.mocked(notes.loadNotesForWords).mockResolvedValue([]);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

const ctxWith = (social: boolean) => {
	const ctx = testContext();
	Object.defineProperty(ctx.session.permissions, 'can', { value: (key: string) => key !== 'social' || social });
	return ctx;
};

describe('CommunityPlace', () => {
	it('four underline tabs; Activity lists the community pages', () => {
		render(CommunityPlace, { context: ctxWith(true).context });
		expect(screen.getByRole('heading', { level: 1, name: 'Community' })).toBeTruthy();
		expect(screen.getAllByRole('tab').map((t) => t.textContent?.trim())).toEqual([
			'Activity',
			'Groups',
			'Friends',
			'Shared'
		]);
		const nav = screen.getByRole('navigation', { name: 'Activity' });
		expect(
			within(nav)
				.getAllByRole('link')
				.map((a) => a.getAttribute('href'))
		).toEqual(['/challenges', '/assignments', '/shared-journal', '/announcements']);
	});

	it('without social: no Friends tab and no Challenges', () => {
		render(CommunityPlace, { context: ctxWith(false).context });
		expect(screen.getAllByRole('tab').map((t) => t.textContent?.trim())).toEqual(['Activity', 'Groups', 'Shared']);
		expect(screen.queryByRole('link', { name: 'Challenges' })).toBeNull();
	});

	it('a tab changes the address', async () => {
		render(CommunityPlace, { context: ctxWith(true).context });
		await fireEvent.click(screen.getByRole('tab', { name: 'Groups' }));
		expect(goto).toHaveBeenCalledWith('/community?tab=groups', { replace: true, reset: false });
	});

	it('Friends: a request answered in place, friends open their profile, Add a friend', async () => {
		render(CommunityPlace, { props: { tab: 'friends' }, context: ctxWith(true).context });
		expect((await screen.findByRole('link', { name: /mei/ })).getAttribute('href')).toBe('/people/7');
		expect(screen.getByRole('link', { name: /Add a friend/ }).getAttribute('href')).toBe('/community/add-friend');
		expect(screen.getByRole('link', { name: 'Change what you share' }).getAttribute('href')).toBe(
			'/community/sharing'
		);
		await fireEvent.click(screen.getByRole('button', { name: "Accept ana's request" }));
		await waitFor(() => expect(friends.acceptRequest).toHaveBeenCalledWith(31));
		expect(await screen.findByText('You and ana are friends now.')).toBeTruthy();
	});

	it('Activity: the live challenge and Lately, from the groups the person is in (#364 part 2)', async () => {
		vi.useFakeTimers({ toFake: ['Date'] });
		vi.setSystemTime(new Date(2026, 11, 5, 12));
		try {
			const me = {
				kind: 'reviews' as const,
				workspaceId: 1,
				language: 'zh',
				target: 80,
				course: '',
				unit: '',
				amount: 40,
				met: false
			};
			const c = {
				id: 6,
				groupId: 4,
				groupName: 'Book club',
				name: 'Reach your unit',
				start: '2026-12-01',
				end: '2026-12-08',
				total: null,
				ranking: false,
				mine: false,
				canDelete: false,
				participants: 3,
				me,
				notice: null
			};
			vi.mocked(challenges.loadChallenges).mockResolvedValue({ groups: [], challenges: [c], kinds: [] });
			vi.mocked(groups.myGroups).mockResolvedValue([
				{
					id: 4,
					name: 'Book club',
					description: '',
					locked: false,
					memberCount: 6,
					admins: [],
					role: 'member',
					status: 'active',
					joinedAt: null
				}
			]);
			const item = {
				id: 'm:1:streak:30',
				userId: 7,
				username: 'mei',
				kind: 'streak' as const,
				day: '2026-12-04',
				language: 'zh',
				streak: 30,
				course: null,
				part: null,
				level: null,
				scheme: null,
				deck: null,
				reactions: 2,
				reacted: false
			};
			vi.mocked(feed.groupFeed).mockResolvedValue([item]);
			vi.mocked(feed.reactToItem).mockResolvedValue({ reactions: 3, reacted: true });
			render(CommunityPlace, { context: ctxWith(true).context });
			expect(await screen.findByRole('heading', { name: 'Reach your unit' })).toBeTruthy();
			expect(screen.getByRole('link', { name: /Book club/ }).textContent).toContain('4 days left');
			expect(await screen.findByRole('heading', { name: 'Lately' })).toBeTruthy();
			expect(screen.getByText('mei reached a 30-day streak')).toBeTruthy();
			await fireEvent.click(screen.getByRole('button', { name: 'Applaud mei (2 so far)' }));
			await waitFor(() => expect(feed.reactToItem).toHaveBeenCalledWith(4, item, true));
		} finally {
			vi.useRealTimers();
		}
	});

	it('Shared: the best rated decks of the workspace language and the mnemonics on your words', async () => {
		const ctx = ctxWith(true);
		ctx.session.features.set({ list: [{ id: 'flashcards', enabled: true }], status: 'ready' });
		updateWorkspaces(ctx.session.workspaces, () => {
			const list = [{ id: 5, language: 'zh', name: '' }] as Workspace[];
			return { list, current: list[0] };
		});
		vi.mocked(decks.listSharedDecks).mockResolvedValue([
			{
				id: 9,
				sourceId: 's',
				version: 1,
				name: 'Market words',
				description: '',
				language: 'zh',
				level: 'HSK 2',
				licence: 'CC0-1.0',
				author: 'ana',
				cardTypes: [],
				wordCount: 84,
				group: null,
				status: 'published',
				mine: false,
				hidden: false,
				rating: { average: 4.8, count: 23 }
			}
		]);
		vi.mocked(notes.loadNotesForWords).mockResolvedValue([
			{
				id: 3,
				entryId: 70,
				text: 'Sun and moon together: bright.',
				language: 'en',
				group: null,
				allGroups: false,
				anonymous: true,
				author: null,
				mine: false,
				votes: 17,
				voted: false,
				hidden: false,
				createdAt: 't',
				updatedAt: 't',
				headword: '明'
			}
		]);
		render(CommunityPlace, { props: { tab: 'shared' }, context: ctx.context });
		const deck = await screen.findByRole('link', { name: /Market words/ });
		expect(deck.getAttribute('href')).toBe('/flashcards/shared/9');
		expect(deck.textContent).toContain('84 words');
		expect(decks.listSharedDecks).toHaveBeenCalledWith({ sort: 'rating', language: 'zh' });
		const note = await screen.findByRole('link', { name: /明/ });
		expect(note.getAttribute('href')).toBe('/entry/70');
		expect(note.textContent).toContain('anonymous · ▲ 17');
		expect(notes.loadNotesForWords).toHaveBeenCalledWith(5);
	});
});
