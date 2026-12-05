import { testContext, updateWorkspaces, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/challenges/api.json';

vi.mock('#lib/api/challenges.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/challenges.ts')>();
	return { ...real, loadChallenge: vi.fn(), joinChallenge: vi.fn(), leaveChallenge: vi.fn(), deleteChallenge: vi.fn(), seeChallengeNotice: vi.fn() };
});
vi.mock('#lib/api/courses.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/courses.ts')>();
	return { ...real, courses: vi.fn(), course: vi.fn() };
});

import * as api from '#lib/api/challenges.ts';
import * as coursesApi from '#lib/api/courses.ts';
import type { Workspace } from '#lib/api/types.ts';
import ChallengePage from './ChallengePage.svelte';
import { isoDate } from './view';

let ctx: TestContext = testContext();
function detail(edit?: (d: api.ChallengeDetail) => void): api.ChallengeDetail {
	const d = api.decodeChallenge(structuredClone(fx.detail.answer)) as api.ChallengeDetail;
	// The fixture's challenge runs through 2026-12-31; the page judges it by today's date, so it is moved to run
	// around today (an ended challenge has no Join button).
	d.challenge.start = isoDate(new Date(), -3);
	d.challenge.end = isoDate(new Date(), 27);
	edit?.(d);
	return d;
}
beforeEach(() => {
	ctx = testContext();
	updateWorkspaces(ctx.session.workspaces, () => {
		const list = [{ id: 5, language: 'zh', name: '' }, { id: 6, language: 'ja', name: '' }] as Workspace[];
		return { list, current: list[0] };
	});
	vi.mocked(api.loadChallenge).mockResolvedValue(detail());
	for (const f of ['joinChallenge', 'leaveChallenge', 'deleteChallenge', 'seeChallengeNotice'] as const) vi.mocked(api[f]).mockResolvedValue();
	vi.mocked(coursesApi.courses).mockResolvedValue([]);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('ChallengePage', () => {
	it('shows the total and each participant as numbers', async () => {
		render(ChallengePage, { props: { id: 12 }, context: ctx.context });
		const people = await screen.findByRole('list', { name: 'Participants' });
		expect(people.textContent).toContain('mei');
		expect(people.textContent).toContain('480 of 500 reviews');
		expect(people.textContent).toContain('tom (you)');
		expect(screen.getByText('790 of 2000 reviews')).toBeTruthy();
		expect(screen.getByRole('progressbar', { name: 'Shared total' })).toBeTruthy();
		expect(screen.getByRole('progressbar', { name: 'Progress of mei' })).toBeTruthy();
	});

	it('hides the people from a member who has not joined, and joins with a target', async () => {
		vi.mocked(api.loadChallenge).mockResolvedValue(
			detail((d) => {
				d.challenge.me = null;
				d.canSeePeople = false;
				d.people = [];
			})
		);
		render(ChallengePage, { props: { id: 12 }, context: ctx.context });
		expect(await screen.findByText("Join to see the other participants' progress.")).toBeTruthy();
		const join = screen.getByRole('button', { name: 'Join' });
		await fireEvent.input(screen.getByRole('spinbutton', { name: 'Your target' }), { target: { value: '100001' } });
		await fireEvent.click(join);
		expect(await screen.findByText(/^Enter a whole number from 1 to 100.?000\.$/)).toBeTruthy();
		await fireEvent.input(screen.getByRole('spinbutton', { name: 'Your target' }), { target: { value: '300' } });
		await fireEvent.click(join);
		await waitFor(() => expect(api.joinChallenge).toHaveBeenCalledWith(12, { workspaceId: 5, kind: 'reviews', amount: 300 }));
	});

	it('leaves, dismisses a notice and deletes', async () => {
		vi.mocked(api.loadChallenge).mockResolvedValue(
			detail((d) => {
				d.challenge.notice = 'met';
				d.challenge.canDelete = true;
			})
		);
		render(ChallengePage, { props: { id: 12 }, context: ctx.context });
		expect(await screen.findByText('You met your target in “December sprint”.')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Close' }));
		await waitFor(() => expect(api.seeChallengeNotice).toHaveBeenCalledWith(12, 'met'));
		await fireEvent.click(screen.getByRole('button', { name: 'Leave challenge' }));
		await waitFor(() => expect(api.leaveChallenge).toHaveBeenCalledWith(12));
		await fireEvent.click(await screen.findByRole('button', { name: 'Delete challenge' }));
		await waitFor(() => expect(api.deleteChallenge).toHaveBeenCalledWith(12));
		expect(await screen.findByText('The challenge was deleted.')).toBeTruthy();
	});
});
