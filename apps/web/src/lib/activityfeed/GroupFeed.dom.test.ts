import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/activityFeed.ts', () => ({
	groupFeed: vi.fn(),
	feedPreview: vi.fn(),
	loadFeedSharing: vi.fn(),
	saveFeedSharing: vi.fn(),
	reactToItem: vi.fn()
}));

import * as api from '#lib/api/activityFeed.ts';
import type { FeedItem } from '#lib/api/activityFeed.ts';
import GroupFeed from './GroupFeed.svelte';

let ctx: TestContext = testContext();
const off = { streak: false, unit: false, section: false, level: false, deck: false };
const base: FeedItem = {
	id: 'm:12:streak:30',
	userId: 9,
	username: 'tom',
	kind: 'streak',
	day: '2026-12-02',
	language: 'ja',
	streak: 30,
	course: null,
	part: null,
	level: null,
	scheme: null,
	deck: null,
	reactions: 2,
	reacted: false
};
const mineUnit: FeedItem = { ...base, id: 'm:3:course-unit:c:u1', userId: 1, username: 'me', kind: 'unit', streak: null, course: { en: 'Path' }, part: { en: 'Greetings' }, reactions: 0 };
const mineStreak: FeedItem = { ...base, id: 'm:3:streak:7', userId: 1, username: 'me', streak: 7, reactions: 0 };

beforeEach(() => {
	ctx = testContext({ user: { id: 1 } });
	vi.mocked(api.loadFeedSharing).mockResolvedValue({ kinds: { ...off }, groups: [] });
	vi.mocked(api.feedPreview).mockResolvedValue([mineUnit, mineStreak]);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('GroupFeed (#335)', () => {
	it('lists members’ milestones and applauds once', async () => {
		vi.mocked(api.groupFeed).mockResolvedValue([base]);
		vi.mocked(api.reactToItem).mockResolvedValue({ reactions: 3, reacted: true });
		render(GroupFeed, { props: { groupId: 3 }, context: ctx.context });
		expect(await screen.findByText('tom reached a 30-day streak')).toBeTruthy();
		const clap = screen.getByRole('button', { name: 'Applaud tom (2 so far)' });
		expect(clap.getAttribute('aria-pressed')).toBe('false');
		await fireEvent.click(clap);
		expect(api.reactToItem).toHaveBeenCalledWith(3, base, true);
		const after = await screen.findByRole('button', { name: 'Applaud tom (3 so far)' });
		expect(after.getAttribute('aria-pressed')).toBe('true');
		expect(screen.getByRole('button', { name: 'Report tom' })).toBeTruthy();
	});

	it('starts with everything off and previews exactly the kinds switched on', async () => {
		vi.mocked(api.groupFeed).mockResolvedValue([]);
		render(GroupFeed, { props: { groupId: 3 }, context: ctx.context });
		expect(await screen.findByText('No shared milestones in the last 30 days.')).toBeTruthy();
		const group = screen.getByRole('checkbox', { name: 'Share my milestones with this group' }) as HTMLInputElement;
		expect(group.checked).toBe(false);
		for (const box of screen.getAllByRole('checkbox')) expect((box as HTMLInputElement).checked).toBe(false);
		expect(screen.getByText('Nothing to show for the milestones you switched on.')).toBeTruthy();
		expect(screen.getByText('This group sees none of this until you share with it.')).toBeTruthy();
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Course units finished' }));
		expect(await screen.findByText('me finished the unit “Greetings” (Path)')).toBeTruthy();
		expect(screen.queryByText('me reached a 7-day streak')).toBeNull();
	});

	it('saves the switches with this group added', async () => {
		vi.mocked(api.groupFeed).mockResolvedValue([]);
		vi.mocked(api.loadFeedSharing).mockResolvedValue({ kinds: { ...off }, groups: [8] });
		vi.mocked(api.saveFeedSharing).mockImplementation(async (s) => s);
		render(GroupFeed, { props: { groupId: 3 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('checkbox', { name: 'Share my milestones with this group' }));
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Streaks of 7 days and more' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Save sharing' }));
		await waitFor(() => expect(api.saveFeedSharing).toHaveBeenCalledWith({ kinds: { ...off, streak: true }, groups: [8, 3] }));
		expect(await screen.findByText('Saved.')).toBeTruthy();
	});
});
