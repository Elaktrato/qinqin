import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/challenges/api.json';

vi.mock('#lib/api/challenges.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/challenges.ts')>();
	return { ...real, loadChallenges: vi.fn(), createChallenge: vi.fn(), setMembersCreate: vi.fn() };
});

import * as api from '#lib/api/challenges.ts';
import ChallengesPage from './ChallengesPage.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
	const view = api.decodeChallenges(structuredClone(fx.list.answer));
	view.groups.push({ id: 4, name: 'Teachers', groupAdmin: true, membersCreate: false, canCreate: true });
	vi.mocked(api.loadChallenges).mockResolvedValue(view);
	vi.mocked(api.createChallenge).mockResolvedValue(view.challenges[0]);
	vi.mocked(api.setMembersCreate).mockImplementation(async (_g, on) => on);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('ChallengesPage', () => {
	it('lists the challenges with the own progress and notice, numbers only', async () => {
		render(ChallengesPage, { context: ctx.context });
		const list = await screen.findByRole('list', { name: "Your groups' challenges" });
		expect(list.textContent).toContain('December sprint');
		expect(list.textContent).toContain('Class 3B · 2026-12-01 to 2026-12-31');
		expect(list.textContent).toContain('3 people take part');
		expect(list.textContent).toContain('Unit 4 of 6');
		expect(list.textContent).toContain('“December sprint” ends soon and your target is still open.');
		expect(screen.getByRole('progressbar', { name: 'Your progress in December sprint' })).toBeTruthy();
		expect(screen.getByRole('link', { name: 'December sprint' }).getAttribute('href')).toBe('/challenges/12');
	});

	it('makes a challenge with a shared total, checking the form first', async () => {
		render(ChallengesPage, { context: ctx.context });
		const submit = await screen.findByRole('button', { name: 'Make challenge' });
		await fireEvent.click(submit);
		expect(await screen.findByText('Give the challenge a name.')).toBeTruthy();
		await fireEvent.input(screen.getByRole('textbox', { name: 'Name' }), { target: { value: ' Sprint ' } });
		await fireEvent.change(screen.getByRole('combobox', { name: /Shared total/ }), { target: { value: 'reviews' } });
		await fireEvent.click(submit);
		expect(await screen.findByText('Enter a whole number for the total.')).toBeTruthy();
		await fireEvent.input(screen.getByRole('spinbutton', { name: 'Total to reach' }), { target: { value: '500' } });
		await fireEvent.click(screen.getByRole('checkbox', { name: /Show a ranking/ }));
		await fireEvent.click(submit);
		await waitFor(() =>
			expect(api.createChallenge).toHaveBeenCalledWith(3, expect.objectContaining({ name: 'Sprint', total: { kind: 'reviews', amount: 500 }, ranking: true }))
		);
		expect(await screen.findByText('“Sprint” was created.')).toBeTruthy();
	});

	it('a group admin lets members make challenges', async () => {
		render(ChallengesPage, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('checkbox', { name: 'Members of Teachers may make challenges too' }));
		await waitFor(() => expect(api.setMembersCreate).toHaveBeenCalledWith(4, true));
	});

	it('a failed load says so', async () => {
		vi.mocked(api.loadChallenges).mockRejectedValue(new Error('offline'));
		render(ChallengesPage, { context: ctx.context });
		expect((await screen.findByRole('alert')).textContent).toBeTruthy();
	});
});
