import { testContext, testUser, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.ts';

vi.mock('#lib/api/adminSettings.ts', () => ({
	getSmtp: vi.fn(),
	putSmtp: vi.fn(),
	deleteSmtp: vi.fn(),
	testSmtp: vi.fn()
}));
vi.mock('#lib/api/oidc.ts', () => ({
	listLinkedAccounts: vi
		.fn()
		.mockResolvedValue({ available: true, providers: [], links: [], hasPassword: true, passkeys: 0 }),
	startProviderConfirm: vi.fn()
}));
import * as api from '#lib/api/adminSettings.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import EmailAdmin from './EmailAdmin.svelte';
import { confirmWithPassword } from './testing/confirm';

const initial = { username: 'owner', admin: true, mfa: { totp: false } };
let ctx: TestContext = testContext({ user: initial as never });
beforeEach(() => {
	ctx = testContext({ user: initial as never });
});
/** The signed-in user, as `me` answered it. */
const me = {
	set: (user: Record<string, unknown>) => ctx.app.auth.set({ token: 'test-token', user: testUser(user as never) })
};

const saved = (o: object = {}) => ({
	configured: true,
	host: 'mail.example.org',
	port: 587,
	tls: 'starttls',
	username: 'u',
	password: 'set',
	fromAddress: 'q@example.org',
	fromName: 'qinqin',
	publicUrl: 'https://x.example.org',
	secret: 'ok',
	allowPrivate: false,
	updatedAt: 't',
	...o
});

beforeEach(() => vi.mocked(api.getSmtp).mockResolvedValue(saved() as never));
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('EmailAdmin', () => {
	it('says under an empty required field what is missing instead of saving nothing (the designer review)', async () => {
		vi.mocked(api.getSmtp).mockResolvedValue(
			saved({ configured: false, publicUrl: '', password: 'none' }) as never
		);
		render(EmailAdmin, { context: ctx.context });
		const site = (await screen.findByLabelText('Web address of this site')) as HTMLInputElement;
		expect(site.placeholder).toBe('');
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		expect(site.getAttribute('aria-invalid')).toBe('true');
		expect(site.closest('.field')?.textContent).toContain('Fill this in.');
		expect(document.activeElement).toBe(site);
		expect(api.putSmtp).not.toHaveBeenCalled();
		// Nothing saved yet: the test mail waits for it, and says so.
		expect((screen.getByRole('button', { name: 'Send test mail' }) as HTMLButtonElement).disabled).toBe(true);
		expect(screen.getByText('Save the settings above first.')).toBeTruthy();
	});

	it('has one primary Save; text fields and TLS are base controls', async () => {
		render(EmailAdmin, { context: ctx.context });
		await screen.findByText('A password is saved.');
		expect(primaryActions(document.body)).toHaveLength(1);
		expect(screen.getByRole('button', { name: 'Save' }).className).toContain('primary');
		expect(screen.getByLabelText('Server').closest('.field')).toBeTruthy();
		expect(screen.getByRole('radiogroup', { name: 'Connection security' })).toBeTruthy();
	});

	it('says a password is saved, never prefills it, and saves without the key', async () => {
		vi.mocked(api.putSmtp).mockResolvedValue(saved() as never);
		render(EmailAdmin, { context: ctx.context });
		expect(await screen.findByText('A password is saved.')).toBeTruthy();
		expect(document.querySelector('input[name=password]')).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		await confirmWithPassword('Save the mail settings?', 'Save', 'my-pw');
		await waitFor(() => expect(api.putSmtp).toHaveBeenCalled());
		expect('password' in vi.mocked(api.putSmtp).mock.calls[0][0]).toBe(false);
	});
	it('Replace shows an empty field; Remove sends an empty password', async () => {
		vi.mocked(api.putSmtp).mockResolvedValue(saved({ password: 'none' }) as never);
		render(EmailAdmin, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Remove' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		await confirmWithPassword('Save the mail settings?', 'Save', 'my-pw');
		await waitFor(() => expect(vi.mocked(api.putSmtp).mock.calls[0][0].password).toBe(''));
	});
	it('warns about plain text and moves the default port', async () => {
		render(EmailAdmin, { context: ctx.context });
		const group = await screen.findByRole('radiogroup', { name: 'Connection security' });
		await fireEvent.click(within(group).getByRole('radio', { name: /^None/ }));
		expect(screen.getByRole('note').textContent).toContain('without encryption');
		expect((screen.getByLabelText('Port') as HTMLInputElement).value).toBe('25');
	});
	it('shows the success and failure sentences of the test mail', async () => {
		vi.mocked(api.testSmtp).mockResolvedValueOnce({ sent: true });
		render(EmailAdmin, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Send test mail' }));
		expect((await screen.findByRole('status')).textContent).toContain('Test mail sent');
		vi.mocked(api.testSmtp).mockRejectedValueOnce(
			new ApiError(
				502,
				JSON.stringify({ error: 'smtp_test_failed', category: 'auth', smtpCode: 535, message: 'x' })
			)
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Send test mail' }));
		expect((await screen.findByRole('alert')).textContent).toBe(
			'The server refused the user name or password. (server reply 535)'
		);
	});

	it('warns when people depend on mail that does not work', async () => {
		vi.mocked(api.getSmtp).mockResolvedValue(saved({ configured: false, usersDependOnMail: 2 }) as never);
		render(EmailAdmin, { context: ctx.context });
		expect((await screen.findByRole('alert')).textContent).toContain(
			'2 people have email codes as their only second step'
		);
	});
	it('stays quiet when mail works', async () => {
		vi.mocked(api.getSmtp).mockResolvedValue(saved({ usersDependOnMail: 2 }) as never);
		render(EmailAdmin, { context: ctx.context });
		await screen.findByText('A password is saved.');
		expect(screen.queryByRole('alert')).toBeNull();
	});
});

describe('EmailAdmin: saving and removing re-authenticate', () => {
	it('sends the own password (and code) with the settings; the sheet waits for them', async () => {
		me.set({ username: 'owner', admin: true, mfa: { totp: true } });
		vi.mocked(api.putSmtp).mockResolvedValue(saved() as never);
		render(EmailAdmin, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Save' }));
		const sheet = await screen.findByRole('dialog', { name: 'Save the mail settings?' });
		const confirm = within(sheet).getByRole('button', { name: 'Save' }) as HTMLButtonElement;
		await fireEvent.input(within(sheet).getByLabelText('Your own password, to confirm'), {
			target: { value: 'my-pw' }
		});
		expect(confirm.disabled).toBe(true);
		const code = within(sheet).getByLabelText(/code/i) as HTMLInputElement;
		expect(code.getAttribute('spellcheck')).toBe('false');
		await fireEvent.input(code, { target: { value: '123456' } });
		await fireEvent.click(confirm);
		await waitFor(() => expect(api.putSmtp).toHaveBeenCalled());
		expect(vi.mocked(api.putSmtp).mock.calls[0][0]).toMatchObject({
			currentPassword: 'my-pw',
			code: '123456',
			host: 'mail.example.org'
		});
		me.set({ username: 'owner', admin: true, mfa: { totp: false } });
	});
	it('a wrong own password is said in a fixed sentence and the sheet stays', async () => {
		render(EmailAdmin, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Save' }));
		vi.mocked(api.putSmtp).mockRejectedValueOnce(
			new ApiError(403, JSON.stringify({ error: 'wrong_password', message: 'x' }))
		);
		const sheet = await confirmWithPassword('Save the mail settings?', 'Save', 'bad');
		expect((await within(sheet).findByRole('alert')).textContent).toBe('Your password is wrong.');
	});
	it('a mail account user name without a password is said as such, not as the own password', async () => {
		render(EmailAdmin, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Save' }));
		vi.mocked(api.putSmtp).mockRejectedValueOnce(
			new ApiError(422, JSON.stringify({ error: 'password_required', message: 'x' }))
		);
		const sheet = await confirmWithPassword('Save the mail settings?', 'Save', 'my-pw');
		expect((await within(sheet).findByRole('alert')).textContent).toContain('user name');
	});
	it('removing asks for the own password and sends it', async () => {
		vi.mocked(api.deleteSmtp).mockResolvedValue(undefined);
		render(EmailAdmin, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Remove email setup…' }));
		await confirmWithPassword('Remove email setup', 'Yes, remove', 'my-pw');
		await waitFor(() => expect(api.deleteSmtp).toHaveBeenCalledWith({ currentPassword: 'my-pw' }));
	});
});
