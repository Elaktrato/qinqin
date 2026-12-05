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

import { goto } from '$app/navigation';
import * as friends from '#lib/api/friends.ts';
import * as groups from '#lib/api/groups.ts';
import CommunityPlace from './CommunityPlace.svelte';

beforeEach(() => {
	vi.mocked(friends.loadFriends).mockResolvedValue(friends.decodeFriends(structuredClone(fx.friends.answer)));
	vi.mocked(friends.acceptRequest).mockResolvedValue();
	vi.mocked(groups.myGroups).mockResolvedValue([]);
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
		expect(screen.getAllByRole('tab').map((t) => t.textContent?.trim())).toEqual(['Activity', 'Groups', 'Friends', 'Shared']);
		const nav = screen.getByRole('navigation', { name: 'Activity' });
		expect(within(nav).getAllByRole('link').map((a) => a.getAttribute('href'))).toEqual(['/challenges', '/assignments', '/shared-journal', '/announcements']);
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
		expect(screen.getByRole('link', { name: 'Change what you share' }).getAttribute('href')).toBe('/profile/privacy');
		await fireEvent.click(screen.getByRole('button', { name: "Accept ana's request" }));
		await waitFor(() => expect(friends.acceptRequest).toHaveBeenCalledWith(31));
		expect(await screen.findByText('You and ana are friends now.')).toBeTruthy();
	});
});
