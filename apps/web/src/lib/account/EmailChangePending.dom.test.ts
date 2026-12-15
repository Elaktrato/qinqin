import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/account.ts', () => ({ cancelEmailChange: vi.fn() }));
vi.mock('#lib/api/mfa.ts', () => ({ verifyEmailCode: vi.fn(), resendEmailCode: vi.fn() }));
import { cancelEmailChange, type EmailChange } from '#lib/api/account.ts';
import { verifyEmailCode } from '#lib/api/mfa.ts';
import EmailChangePending from './EmailChangePending.svelte';

// The pending change of a confirmed address on the account screen (#378).
let ctx: TestContext = testContext();
beforeEach(() => (ctx = testContext()));
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

const change = (o: Partial<EmailChange> = {}): EmailChange => ({
	newEmail: 'new@example.org',
	newConfirmed: false,
	oldConfirmed: false,
	createdAt: '2026-12-04T10:00:00Z',
	expiresAt: '2026-12-05T10:00:00Z',
	...o
});

describe('pending email change', () => {
	it('says what it waits for and asks for the new address code', async () => {
		const onchanged = vi.fn();
		vi.mocked(verifyEmailCode).mockResolvedValue({
			emailVerified: true,
			emailChange: change({ newConfirmed: true })
		});
		render(EmailChangePending, {
			context: ctx.context,
			props: { change: change(), current: 'old@example.org', onchanged }
		});
		expect(screen.getByText(/new@example\.org/, { selector: '.title' })).toBeTruthy();
		expect(screen.getByText(/link we sent to old@example\.org/)).toBeTruthy();
		await fireEvent.input(screen.getByLabelText(/code/i), { target: { value: '123456' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Confirm address' }));
		await vi.waitFor(() => expect(onchanged).toHaveBeenCalledWith(change({ newConfirmed: true }), ''));
	});

	it('reports the change applied when the code was the last step', async () => {
		const onchanged = vi.fn();
		vi.mocked(verifyEmailCode).mockResolvedValue({ emailVerified: true, emailChange: null });
		render(EmailChangePending, {
			context: ctx.context,
			props: { change: change({ oldConfirmed: true }), current: 'old@example.org', onchanged }
		});
		expect(screen.getByText('old@example.org agreed.')).toBeTruthy();
		await fireEvent.input(screen.getByLabelText(/code/i), { target: { value: '123456' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Confirm address' }));
		await vi.waitFor(() => expect(onchanged).toHaveBeenCalledWith(null, 'Your email address was changed.'));
	});

	it('a removal asks no code; cancelling ends it', async () => {
		const onchanged = vi.fn();
		vi.mocked(cancelEmailChange).mockResolvedValue(undefined);
		render(EmailChangePending, {
			context: ctx.context,
			props: { change: change({ newEmail: null, newConfirmed: true }), current: 'old@example.org', onchanged }
		});
		expect(screen.getByText('Waiting to remove your address')).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Confirm address' })).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Cancel the change' }));
		await vi.waitFor(() => expect(onchanged).toHaveBeenCalledWith(null, 'The change was cancelled.'));
	});
});
