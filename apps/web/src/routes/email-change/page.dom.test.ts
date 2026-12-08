import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.ts';

vi.mock('#lib/api/account.ts', () => ({ answerEmailChangeLink: vi.fn() }));
import { answerEmailChangeLink } from '#lib/api/account.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import Page from './+page.svelte';

// The old address's link of an address change (#378).
let ctx: TestContext = testContext({ user: null });
beforeEach(() => {
	ctx = testContext({ user: null });
	vi.spyOn(history, 'replaceState');
	location.hash = '';
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	location.hash = '';
});

describe('email change link page', () => {
	it('does nothing on opening; agreeing sends the token from the fragment and strips it', async () => {
		location.hash = '#t=link-token';
		vi.mocked(answerEmailChangeLink).mockResolvedValue({ status: 'confirmed' });
		render(Page, { context: ctx.context });
		const agree = await screen.findByRole('button', { name: 'Agree' });
		expect(answerEmailChangeLink).not.toHaveBeenCalled();
		expect(history.replaceState).toHaveBeenCalled();
		expect(primaryActions(document.body).map((b) => b.textContent?.trim())).toEqual(['Agree']);
		await fireEvent.click(agree);
		expect(answerEmailChangeLink).toHaveBeenCalledWith('confirm', 'link-token');
		expect((await screen.findByRole('status')).textContent).toMatch(/new address is confirmed too/);
	});

	it('cancels, and says the password should change', async () => {
		location.hash = '#t=link-token';
		vi.mocked(answerEmailChangeLink).mockResolvedValue({ status: 'cancelled' });
		render(Page, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Cancel the change' }));
		expect(answerEmailChangeLink).toHaveBeenCalledWith('cancel', 'link-token');
		expect((await screen.findByRole('status')).textContent).toMatch(/change your password/);
	});

	it('says when the change applied', async () => {
		location.hash = '#t=link-token';
		vi.mocked(answerEmailChangeLink).mockResolvedValue({ status: 'changed' });
		render(Page, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Agree' }));
		expect((await screen.findByRole('status')).textContent).toContain('The email address was changed.');
	});

	it('names a spent or unknown link', async () => {
		location.hash = '#t=old-token';
		vi.mocked(answerEmailChangeLink).mockRejectedValue(
			new ApiError(400, JSON.stringify({ error: 'token_invalid', message: 'server words' }))
		);
		render(Page, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Agree' }));
		expect((await screen.findByRole('alert')).textContent).toContain('This link is not valid any more.');
	});

	it('says a removal was cancelled because the server now requires an address (#448)', async () => {
		location.hash = '#t=link-token';
		vi.mocked(answerEmailChangeLink).mockRejectedValue(
			new ApiError(422, JSON.stringify({ error: 'email_required', message: 'server words' }))
		);
		render(Page, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Agree' }));
		const alert = await screen.findByRole('alert');
		expect(alert.textContent).toContain('now requires an email address');
		expect(alert.textContent).toContain('The removal was cancelled.');
	});

	it('without a token asks for the link from the mail (the not-found state, #369)', async () => {
		render(Page, { context: ctx.context });
		expect(await screen.findByText(/link from the email/)).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Agree' })).toBeNull();
	});
});
