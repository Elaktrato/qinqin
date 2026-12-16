import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.ts';

const fakes = vi.hoisted(() => ({ register: vi.fn() }));
vi.mock('#lib/api/account.ts', () => ({ getAuthOptions: vi.fn(), checkInvite: vi.fn() }));

const { register } = fakes;
import { checkInvite, getAuthOptions } from '#lib/api/account.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import Page from './+page.svelte';

let ctx: TestContext = testContext({ user: null });
beforeEach(() => {
	ctx = testContext({ user: null });
	Object.assign(ctx.app.auth, fakes);
});

const opts = (o: object) => ({
	registration: 'closed',
	emailPolicy: 'off',
	passwordReset: false,
	emailCodeLogin: false,
	passwordMinLength: 10,
	...o
});

let replaceState: ReturnType<typeof vi.spyOn>;
beforeEach(() => {
	replaceState = vi.spyOn(history, 'replaceState');
	location.hash = '';
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	replaceState.mockRestore();
	location.hash = '';
});

describe('register page', () => {
	it('shows the closed sentence and no form when registration is closed', async () => {
		vi.mocked(getAuthOptions).mockResolvedValue(opts({}) as never);
		render(Page, { context: ctx.context });
		expect(await screen.findByText(/Registration is closed/)).toBeTruthy();
		expect(screen.queryByLabelText('Username')).toBeNull();
	});

	it('treats a fresh instance like any closed one: no form, no first-account notice (#211)', async () => {
		// The server no longer sends bootstrap; a stray flag opens nothing.
		vi.mocked(getAuthOptions).mockResolvedValue(opts({ bootstrap: true }) as never);
		render(Page, { context: ctx.context });
		expect(await screen.findByText(/Registration is closed/)).toBeTruthy();
		expect(screen.queryByLabelText('Username')).toBeNull();
		expect(screen.queryByText(/first account/)).toBeNull();
	});

	it('checks the invite from the fragment, strips it and registers with it', async () => {
		location.hash = '#invite=tok-123';
		vi.mocked(getAuthOptions).mockResolvedValue(opts({ registration: 'invite', emailPolicy: 'optional' }) as never);
		vi.mocked(checkInvite).mockResolvedValue({ expiresAt: null, emailPolicy: 'required' });
		vi.mocked(register).mockResolvedValue({} as never);
		render(Page, { context: ctx.context });
		await screen.findByLabelText('Username');
		expect(checkInvite).toHaveBeenCalledWith('tok-123');
		expect(replaceState).toHaveBeenCalledWith(null, '', expect.not.stringContaining('#'));
		// the invite's own policy decides the email field (required here)
		const email = screen.getByLabelText('Email') as HTMLInputElement;
		expect(email.required).toBe(true);
		await fireEvent.input(screen.getByLabelText('Username'), { target: { value: 'newcomer' } });
		await fireEvent.input(email, { target: { value: 'n@example.org' } });
		// one primary action on the register view, and Field underlines (#106)
		expect(primaryActions(document.body).map((b) => b.textContent?.trim())).toEqual(['Create account']);
		expect(screen.getByLabelText('Username').closest('.field')).not.toBeNull();
		expect(screen.getByLabelText('Password').closest('.field')).not.toBeNull();
		await fireEvent.input(screen.getByLabelText('Password'), { target: { value: 'long-enough-pw' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Create account' }));
		await waitFor(() =>
			expect(register).toHaveBeenCalledWith('newcomer', 'long-enough-pw', {
				email: 'n@example.org',
				invite: 'tok-123',
				website: ''
			})
		);
	});

	it('shows the sentence for an invalid invite and no form', async () => {
		location.hash = '#invite=dead';
		vi.mocked(getAuthOptions).mockResolvedValue(opts({ registration: 'invite' }) as never);
		vi.mocked(checkInvite).mockRejectedValue(
			new ApiError(403, JSON.stringify({ error: 'invite_invalid', message: 'x' }))
		);
		render(Page, { context: ctx.context });
		expect((await screen.findByRole('alert')).textContent).toBe('This invite link is no longer valid.');
		expect(screen.queryByLabelText('Username')).toBeNull();
	});

	it('in the approval mode shows the form with a note, then that the sign-up waits (#321)', async () => {
		vi.mocked(getAuthOptions).mockResolvedValue(opts({ registration: 'approval' }) as never);
		vi.mocked(register).mockResolvedValue({ kind: 'pending' } as never);
		render(Page, { context: ctx.context });
		expect(await screen.findByText(/An administrator approves new accounts/)).toBeTruthy();
		// the honeypot is out of the accessibility tree and the tab order
		const trap = document.querySelector('input[name="website"]') as HTMLInputElement;
		expect(trap.tabIndex).toBe(-1);
		expect(trap.closest('[aria-hidden="true"]')).not.toBeNull();
		await fireEvent.input(screen.getByLabelText('Username'), { target: { value: 'newbie' } });
		await fireEvent.input(screen.getByLabelText('Password'), { target: { value: 'long-enough-pw' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Create account' }));
		expect(await screen.findByRole('heading', { name: 'Waiting for approval' })).toBeTruthy();
		expect(screen.getByRole('status').textContent).toMatch(/waiting for an administrator's approval/);
		expect(screen.queryByLabelText('Password')).toBeNull();
		expect(register).toHaveBeenCalledWith('newbie', 'long-enough-pw', { email: '', invite: '', website: '' });
	});

	it('asks to accept the terms of use when the server requires them, and sends their version (#339)', async () => {
		vi.mocked(getAuthOptions).mockResolvedValue(opts({ registration: 'open' }) as never);
		vi.mocked(register).mockResolvedValue({ kind: 'pending' } as never);
		ctx.app.branding.adopt({
			name: 'Acme',
			accentColor: '',
			logoUrl: null,
			pages: ['terms'],
			termsRequired: true,
			termsVersion: 3
		});
		render(Page, { context: ctx.context });
		await fireEvent.input(await screen.findByLabelText('Username'), { target: { value: 'newbie' } });
		await fireEvent.input(screen.getByLabelText('Password'), { target: { value: 'long-enough-pw' } });
		expect(screen.getByRole('link', { name: 'Read' }).getAttribute('href')).toBe('/legal/terms');
		await fireEvent.click(screen.getByRole('button', { name: 'Create account' }));
		expect((await screen.findByRole('alert')).textContent).toMatch(/Accept the terms of use/);
		expect(register).not.toHaveBeenCalled();
		await fireEvent.click(screen.getByRole('checkbox', { name: /I accept the terms of use/ }));
		await fireEvent.click(screen.getByRole('button', { name: 'Create account' }));
		await waitFor(() =>
			expect(register).toHaveBeenCalledWith('newbie', 'long-enough-pw', {
				email: '',
				invite: '',
				website: '',
				acceptTerms: 3
			})
		);
		// The server's name sits over the title; its legal pages are linked at the foot.
		expect(screen.getByText('Acme')).toBeTruthy();
		expect(screen.getByRole('navigation', { name: 'Legal' })).toBeTruthy();
	});

	it('asks for an invite link in invite mode without one', async () => {
		vi.mocked(getAuthOptions).mockResolvedValue(opts({ registration: 'invite' }) as never);
		render(Page, { context: ctx.context });
		expect(await screen.findByText(/You need an invite link/)).toBeTruthy();
	});
});

describe('the SignUp board (#368)', () => {
	it("the password rules checklist is the server's policy, not fixed lines", async () => {
		vi.mocked(getAuthOptions).mockResolvedValue(
			opts({
				registration: 'open',
				passwordPolicy: {
					minLength: 16,
					maxLength: 128,
					digit: true,
					upper: false,
					lower: false,
					special: true,
					notUsername: false,
					notCommon: false
				}
			}) as never
		);
		render(Page, { context: ctx.context });
		await screen.findByLabelText('Username');
		expect(screen.getByRole('heading', { level: 1, name: 'Create your account' })).toBeTruthy();
		const rules = () =>
			[...screen.getByRole('list', { name: 'Password rules' }).querySelectorAll('li')].map((li) =>
				li.textContent?.replace(/\s+/g, ' ').trim()
			);
		expect(rules()).toEqual([
			'· Not yet: At least 16 characters',
			'· Not yet: A number',
			'· Not yet: A special character, such as ! or %'
		]);
		await fireEvent.input(screen.getByLabelText('Password'), { target: { value: 'a1!' } });
		expect(rules()).toEqual([
			'· Not yet: At least 16 characters',
			'✓ Met: A number',
			'✓ Met: A special character, such as ! or %'
		]);
		// The password field has its eye; the foot links back to sign in.
		expect(screen.getByRole('button', { name: 'Show password' })).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Sign in' }).closest('.footer')).not.toBeNull();
	});
});
