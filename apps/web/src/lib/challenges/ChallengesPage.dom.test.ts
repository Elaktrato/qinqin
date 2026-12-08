import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/challenges/api.json';

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('#lib/api/challenges.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/challenges.ts')>();
	return { ...real, loadChallenges: vi.fn(), createChallenge: vi.fn(), setMembersCreate: vi.fn() };
});

import { goto } from '$app/navigation';
import * as api from '#lib/api/challenges.ts';
import ChallengesPage from './ChallengesPage.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	vi.useFakeTimers({ toFake: ['Date'] });
	vi.setSystemTime(new Date(2026, 11, 5, 12));
	ctx = testContext();
	const view = api.decodeChallenges(structuredClone(fx.list.answer));
	view.groups.push({ id: 4, name: 'Teachers', groupAdmin: true, membersCreate: false, canCreate: true });
	vi.mocked(api.loadChallenges).mockResolvedValue(view);
	vi.mocked(api.createChallenge).mockResolvedValue(view.challenges[0]);
	vi.mocked(api.setMembersCreate).mockImplementation(async (_g, on) => on);
});
afterEach(() => {
	vi.useRealTimers();
	cleanup();
	vi.clearAllMocks();
});

describe('ChallengesPage (#364 Challenges and ChallengeNew boards)', () => {
	it('lists the running challenges as rows with the own part and the days left, numbers only', async () => {
		render(ChallengesPage, { context: ctx.context });
		const row = await screen.findByRole('link', { name: /December sprint/ });
		expect(row.getAttribute('href')).toBe('/challenges/12');
		expect(row.textContent).toContain('Class 3B');
		expect(row.textContent).toContain('3 people take part');
		expect(row.textContent).toContain('your part: Unit 4 of 6');
		expect(row.textContent).toContain('27 days left');
		expect(screen.getByRole('tab', { name: 'Running · 1' })).toBeTruthy();
		await fireEvent.click(screen.getByRole('tab', { name: 'Finished' }));
		expect(await screen.findByText('No finished challenges yet.')).toBeTruthy();
	});

	it('starts a challenge in a sheet: a name is needed, the total on a stepper, a week from today', async () => {
		render(ChallengesPage, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Make a challenge' }));
		const submit = await screen.findByRole('button', { name: 'Make challenge' });
		await fireEvent.click(submit);
		expect(await screen.findByText('Give the challenge a name.')).toBeTruthy();
		await fireEvent.input(screen.getByRole('textbox', { name: 'Name' }), { target: { value: ' Sprint ' } });
		await fireEvent.click(screen.getByRole('radio', { name: 'Reviews' }));
		await fireEvent.click(screen.getByRole('button', { name: /^More/ }));
		await fireEvent.click(screen.getByRole('switch', { name: /Show a ranking/ }));
		await fireEvent.click(submit);
		await waitFor(() =>
			expect(api.createChallenge).toHaveBeenCalledWith(3, {
				name: 'Sprint',
				start: '2026-12-05',
				end: '2026-12-11',
				total: { kind: 'reviews', amount: 600 },
				ranking: true
			})
		);
		await waitFor(() => expect(goto).toHaveBeenCalledWith(`/challenges/${fx.list.answer.challenges[0].id}`));
	});

	it('a failed load says so', async () => {
		vi.mocked(api.loadChallenges).mockRejectedValue(new Error('offline'));
		render(ChallengesPage, { context: ctx.context });
		expect((await screen.findByRole('alert')).textContent).toBeTruthy();
	});
});
