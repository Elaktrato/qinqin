// The banners (#365 Banners board): one at a time, the most important first, its place in words and Next; dismissing
// one tells the server and shows the next.
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { testContext, type TestContext } from '#lib/testing/context.ts';

vi.mock('$app/state', () => ({ page: { url: new URL('http://localhost/') } }));
vi.mock('#lib/api/account.ts', async (orig) => ({ ...(await orig<object>()), getAuthOptions: vi.fn() }));
vi.mock('#lib/api/friends.ts', async (orig) => ({ ...(await orig<object>()), myNudges: vi.fn(), seeNudge: vi.fn() }));
vi.mock('#lib/api/challenges.ts', async (orig) => ({
	...(await orig<object>()),
	loadChallenges: vi.fn(),
	seeChallengeNotice: vi.fn()
}));
vi.mock('#lib/api/journalShare.ts', async (orig) => ({
	...(await orig<object>()),
	shareNotices: vi.fn(),
	seeShareNotices: vi.fn()
}));

import * as account from '#lib/api/account.ts';
import * as challenges from '#lib/api/challenges.ts';
import * as friends from '#lib/api/friends.ts';
import * as journal from '#lib/api/journalShare.ts';
import NoticeBanners from './NoticeBanners.svelte';

let ctx: TestContext;
beforeEach(() => {
	ctx = testContext({
		routes: {
			'GET /api/announcements': { announcements: [] },
			'GET /api/safety/warnings': {
				warnings: [
					{
						id: 4,
						source: 'server',
						group: null,
						reason: 'spam',
						message: 'Please keep comments kind.',
						createdAt: 't',
						seenAt: null
					}
				]
			},
			'POST /api/safety/warnings/4/seen': {}
		}
	});
	ctx.session.warnings.start();
	vi.mocked(account.getAuthOptions).mockResolvedValue({ emailPolicy: 'optional' } as never);
	vi.mocked(friends.myNudges).mockResolvedValue([
		{ id: 9, userId: 7, username: 'mei', kind: 'keepGoing', createdAt: 't' }
	]);
	vi.mocked(friends.seeNudge).mockResolvedValue();
	vi.mocked(challenges.loadChallenges).mockResolvedValue({ groups: [], challenges: [], kinds: [] });
	vi.mocked(journal.shareNotices).mockResolvedValue([]);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('NoticeBanners', () => {
	it('shows one banner, the most important first, with its place and Next', async () => {
		render(NoticeBanners, { props: { session: ctx.session }, context: ctx.context });
		expect(await screen.findByRole('region', { name: 'A warning from the moderators' })).toBeTruthy();
		expect(screen.getByText('Please keep comments kind.')).toBeTruthy();
		await screen.findByText('1 of 2');
		expect(screen.queryByText('mei: Keep going!')).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Next' }));
		expect(await screen.findByText('mei: Keep going!')).toBeTruthy();
		expect(screen.getByText('2 of 2')).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Study now' }).getAttribute('href')).toBe('/study');
	});

	it('dismissing tells the server and shows the next; the last one has no place line', async () => {
		render(NoticeBanners, { props: { session: ctx.session }, context: ctx.context });
		await screen.findByText('Please keep comments kind.');
		await fireEvent.click(await screen.findByRole('button', { name: 'Close the warning' }));
		expect(await screen.findByText('mei: Keep going!')).toBeTruthy();
		expect(screen.queryByText(/of 2/)).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Close' }));
		await waitFor(() => expect(friends.seeNudge).toHaveBeenCalledWith(9));
		await waitFor(() => expect(screen.queryByText('mei: Keep going!')).toBeNull());
	});

	it('signed out: only the app states (none here), nothing is asked of the server', () => {
		const { container } = render(NoticeBanners, { props: { session: null }, context: ctx.context });
		expect(container.querySelector('.banner')).toBeNull();
		expect(friends.myNudges).not.toHaveBeenCalled();
	});

	it('shows the Android app’s update (#731), signed out too: Update, Later, and the release page after a failure', async () => {
		const ready = {
			enabled: true,
			installed: '0.14.0',
			checkedAt: 1,
			available: {
				version: '0.15.0',
				notes: '- Russian.',
				page: 'https://github.com/Elaktrato/qinqin/releases/tag/v0.15.0'
			},
			notice: true,
			phase: 'idle' as const,
			progress: 0,
			error: null,
			canInstall: true
		};
		const update = vi.spyOn(ctx.app.appUpdate, 'update').mockResolvedValue();
		const later = vi.spyOn(ctx.app.appUpdate, 'later').mockResolvedValue();
		ctx.app.appUpdate.status = ready;
		render(NoticeBanners, { props: { session: null }, context: ctx.context });
		expect(await screen.findByRole('region', { name: 'Version 0.15.0 is ready' })).toBeTruthy();
		expect(screen.getByText('• Russian.')).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Dismiss' })).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Update' }));
		expect(update).toHaveBeenCalledTimes(1);
		await fireEvent.click(screen.getByRole('button', { name: 'Later' }));
		expect(later).toHaveBeenCalledTimes(1);
		ctx.app.appUpdate.status = { ...ready, error: 'certificate' };
		expect(
			await screen.findByText('The downloaded file is not signed with qinqin’s key, so it was not installed.')
		).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Release page' }).getAttribute('href')).toBe(ready.available.page);
		ctx.app.appUpdate.status = { ...ready, notice: false };
		await waitFor(() => expect(screen.queryByRole('region', { name: 'Version 0.15.0 is ready' })).toBeNull());
	});
});
