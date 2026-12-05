import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/friends/api.json';

vi.mock('#lib/api/friends.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/friends.ts')>();
	return {
		...real,
		loadFriends: vi.fn(),
		loadCandidates: vi.fn(),
		saveSharing: vi.fn(),
		askFriend: vi.fn(),
		acceptRequest: vi.fn(),
		deleteRequest: vi.fn(),
		nudgeFriend: vi.fn(),
		muteFriend: vi.fn(),
		removeFriend: vi.fn(),
		setPairGoal: vi.fn(),
		endPairGoal: vi.fn()
	};
});

import * as api from '#lib/api/friends.ts';
import FriendsPage from './FriendsPage.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
	vi.mocked(api.loadFriends).mockResolvedValue(api.decodeFriends(structuredClone(fx.friends.answer)));
	vi.mocked(api.loadCandidates).mockResolvedValue(fx.candidates.answer.candidates);
	for (const f of ['askFriend', 'acceptRequest', 'deleteRequest', 'nudgeFriend', 'muteFriend', 'removeFriend', 'setPairGoal', 'endPairGoal'] as const) {
		vi.mocked(api[f]).mockResolvedValue();
	}
	vi.mocked(api.saveSharing).mockImplementation(async (s) => s);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('FriendsPage', () => {
	it('shows each friend with what they share, and nothing for what they keep', async () => {
		render(FriendsPage, { context: ctx.context });
		const list = await screen.findByRole('list', { name: 'Your friends' });
		expect(list.textContent).toContain('12 days in a row, studied today');
		expect(list.textContent).toContain('Chinese: 9 of 15 minutes');
		expect(list.textContent).toContain('Both 20 minutes a day: you on 2 of 7 days, mei on 3 of 7 days.');
		expect(list.textContent).toContain('tom proposes studying 30 minutes a day this week, both of you.');
		expect(screen.getByRole('progressbar', { name: 'Shared goal with mei' })).toBeTruthy();
	});

	it('nudges, accepts a request and a goal, asks by name and from a group', async () => {
		render(FriendsPage, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Send mei: Keep going!' }));
		await waitFor(() => expect(api.nudgeFriend).toHaveBeenCalledWith(7, 'keepGoing'));
		expect(await screen.findByText('Sent to mei.')).toBeTruthy();

		await fireEvent.click(screen.getByRole('button', { name: "Accept ana's request" }));
		await waitFor(() => expect(api.acceptRequest).toHaveBeenCalledWith(31));

		await fireEvent.click(await screen.findByRole('button', { name: 'Accept' }));
		await waitFor(() => expect(api.setPairGoal).toHaveBeenCalledWith(9, 30));

		await fireEvent.click(screen.getByRole('button', { name: 'Send request' }));
		expect(await screen.findByText('Type a user name or email address.')).toBeTruthy();
		await fireEvent.input(screen.getByRole('textbox', { name: 'User name or email' }), { target: { value: ' kai ' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Send request' }));
		await waitFor(() => expect(api.askFriend).toHaveBeenCalledWith({ name: 'kai' }));
		expect(await screen.findByText('Request sent. If the person can be reached, they will see it.')).toBeTruthy();

		await fireEvent.click(screen.getByRole('button', { name: 'Ask teacher-li to be friends' }));
		await waitFor(() => expect(api.askFriend).toHaveBeenCalledWith({ userId: 3 }));
	});

	it('saves a sharing switch and keeps the others', async () => {
		render(FriendsPage, { context: ctx.context });
		const goal = (await screen.findByRole('checkbox', { name: "Today's goal progress" })) as HTMLInputElement;
		expect(goal.checked).toBe(false);
		await fireEvent.click(goal);
		await waitFor(() => expect(api.saveSharing).toHaveBeenCalledWith({ streak: true, goal: true, week: true, course: true }));
	});

	it('a failed load says so', async () => {
		vi.mocked(api.loadFriends).mockRejectedValue(new Error('offline'));
		render(FriendsPage, { context: ctx.context });
		expect((await screen.findByRole('alert')).textContent).toBeTruthy();
	});
});
