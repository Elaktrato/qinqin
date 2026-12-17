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
const mineUnit: FeedItem = {
	...base,
	id: 'm:3:course-unit:c:u1',
	userId: 1,
	username: 'me',
	kind: 'unit',
	streak: null,
	course: { en: 'Path' },
	part: { en: 'Greetings' },
	reactions: 0
};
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

describe('GroupFeed (#335; #364 GroupFeed board)', () => {
	it('lists members’ milestones, applauds once and offers the person menu', async () => {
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
		expect(screen.getByRole('button', { name: 'More for tom' })).toBeTruthy();
	});

	it('starts with everything off and previews exactly the kinds switched on', async () => {
		vi.mocked(api.groupFeed).mockResolvedValue([]);
		render(GroupFeed, { props: { groupId: 3 }, context: ctx.context });
		expect(await screen.findByText('No shared milestones in the last 30 days.')).toBeTruthy();
		await fireEvent.click(screen.getByRole('tab', { name: 'Your sharing' }));
		const group = await screen.findByRole('switch', { name: 'Share my milestones with this group' });
		expect(group.getAttribute('aria-checked')).toBe('false');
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
		await fireEvent.click(await screen.findByRole('tab', { name: 'Your sharing' }));
		await fireEvent.click(await screen.findByRole('switch', { name: 'Share my milestones with this group' }));
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Streaks of 7 days and more' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Save sharing' }));
		await waitFor(() =>
			expect(api.saveFeedSharing).toHaveBeenCalledWith({ kinds: { ...off, streak: true }, groups: [8, 3] })
		);
		expect(await screen.findByText('Saved.')).toBeTruthy();
	});

	it('latest: the newest three with a way to all of them and to Your sharing', async () => {
		vi.mocked(api.groupFeed).mockResolvedValue([
			base,
			{ ...base, id: 'b' },
			{ ...base, id: 'c' },
			{ ...base, id: 'd' }
		]);
		render(GroupFeed, { props: { groupId: 3, latest: true }, context: ctx.context });
		expect(await screen.findByRole('heading', { name: 'Milestones' })).toBeTruthy();
		expect(screen.getAllByText('tom reached a 30-day streak')).toHaveLength(3);
		expect(screen.getByRole('link', { name: 'All milestones' }).getAttribute('href')).toBe('/groups/3/feed');
		expect(screen.getByRole('link', { name: 'Your sharing' }).getAttribute('href')).toBe('/groups/3/feed?tab=mine');
		expect(screen.queryByText('No shared milestones in the last 30 days.')).toBeNull();
		expect(api.loadFeedSharing).not.toHaveBeenCalled();
	});

	it('latest: with none shared yet, a plain member still reaches Your sharing', async () => {
		vi.mocked(api.groupFeed).mockResolvedValue([]);
		render(GroupFeed, { props: { groupId: 3, latest: true }, context: ctx.context });
		expect(await screen.findByRole('heading', { name: 'Milestones' })).toBeTruthy();
		expect(screen.getByText('No shared milestones in the last 30 days.')).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Your sharing' }).getAttribute('href')).toBe('/groups/3/feed?tab=mine');
		expect(screen.queryByRole('link', { name: 'All milestones' })).toBeNull();
		expect(api.loadFeedSharing).not.toHaveBeenCalled();
	});

	it('latest: a load error says so and still leads to Your sharing', async () => {
		vi.mocked(api.groupFeed).mockRejectedValue(new Error('down'));
		render(GroupFeed, { props: { groupId: 3, latest: true }, context: ctx.context });
		expect(await screen.findByRole('alert')).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Your sharing' }).getAttribute('href')).toBe('/groups/3/feed?tab=mine');
		expect(screen.queryByText('No shared milestones in the last 30 days.')).toBeNull();
	});

	it('opens on Your sharing when asked', async () => {
		vi.mocked(api.groupFeed).mockResolvedValue([]);
		render(GroupFeed, { props: { groupId: 3, start: 'mine' }, context: ctx.context });
		expect(await screen.findByRole('switch', { name: 'Share my milestones with this group' })).toBeTruthy();
		expect(screen.getByRole('tab', { name: 'Your sharing' }).getAttribute('aria-selected')).toBe('true');
	});
});
