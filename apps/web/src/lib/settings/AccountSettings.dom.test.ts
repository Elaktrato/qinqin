import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/client.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/client.ts')>()),
	api: vi.fn()
}));
vi.mock('#lib/i18n/reloadPage.ts', () => ({ reloadPage: vi.fn() }));

import { ApiError, api } from '#lib/api/client.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import AccountPassword from './AccountPassword.svelte';
import AccountSettings from './AccountSettings.svelte';
import InterfaceLanguage from './InterfaceLanguage.svelte';
import { reloadPage } from '#lib/i18n/reloadPage.ts';
import { MIRROR_KEY } from '#lib/i18n/interfaceLanguage.ts';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
	vi.spyOn(ctx.app.auth, 'logout').mockImplementation(() => undefined);
	vi.spyOn(ctx.app.auth, 'loadMe').mockResolvedValue(null);
});

const me = {
	id: 1,
	username: 'alice',
	admin: false,
	email: null,
	emailVerified: false,
	mustChangePassword: false,
	createdAt: 't'
};
const sessions = () => ({
	sessions: [
		{
			id: 5,
			device: 'Firefox on Linux',
			createdAt: '2026-11-01T00:00:00Z',
			lastUsedAt: '2026-11-15T11:59:50Z',
			current: true
		},
		{
			id: 3,
			device: 'Safari on iOS',
			createdAt: '2026-10-01T00:00:00Z',
			lastUsedAt: '2026-11-14T12:00:00Z',
			current: false
		}
	]
});

let list = sessions();
let tokens: unknown[] = [];
beforeEach(() => {
	list = sessions();
	tokens = [];
	localStorage.setItem('qinqin.token', 'tok');
	ctx.app.auth.set({ token: 'tok', user: me });
	vi.mocked(api).mockImplementation((async (url: string, opts?: { method?: string }) => {
		if (url === '/api/account/sessions' && !opts?.method) return list;
		if (url === '/api/account/password') return { status: 'ok' };
		if (url === '/api/auth/options') return { emailPolicy: 'off' };
		if (url === '/api/account/storage')
			return { categories: [], totalBytes: 0, totalLimitBytes: 0, near: [], full: [] };
		if (url.startsWith('/api/account/sessions/') && opts?.method === 'DELETE') return undefined;
		if (url === '/api/account/sessions/revoke') return { revoked: 1 };
		if (url === '/api/account/email/change') return { emailChange: null };
		if (url === '/api/account/tokens' && !opts?.method) return { accessTokens: tokens };
		if (url === '/api/me/interface-language' && opts?.method === 'PUT') return (opts as { body: unknown }).body;
		throw new Error(`unexpected ${url}`);
	}) as never);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

async function fillPassword(current: string, next: string, confirm: string) {
	await fireEvent.input(screen.getByLabelText('Current password'), { target: { value: current } });
	await fireEvent.input(screen.getByLabelText('New password'), { target: { value: next } });
	await fireEvent.input(screen.getByLabelText('Repeat the new password'), { target: { value: confirm } });
}

describe('Settings → Account: password', () => {
	it('signs out other sessions by default', async () => {
		render(AccountPassword, { context: ctx.context });
		expect(screen.getByRole('switch', { name: /Sign out on other devices/ }).getAttribute('aria-checked')).toBe(
			'true'
		);
		await fillPassword('secret-pass-alice', 'A-new-long-password1', 'A-new-long-password1');
		await fireEvent.click(screen.getByRole('button', { name: 'Change password' }));
		await waitFor(() =>
			expect(screen.getAllByRole('status').some((s) => s.textContent?.includes('Password changed'))).toBe(true)
		);
		const call = vi.mocked(api).mock.calls.find(([u]) => u === '/api/account/password');
		expect(call?.[1]).toMatchObject({
			method: 'POST',
			body: { currentPassword: 'secret-pass-alice', newPassword: 'A-new-long-password1', signOutOthers: true }
		});
	});

	it('can keep the other sessions', async () => {
		render(AccountPassword, { context: ctx.context });
		await fireEvent.click(screen.getByRole('switch', { name: /Sign out on other devices/ }));
		await fillPassword('secret-pass-alice', 'A-new-long-password1', 'A-new-long-password1');
		await fireEvent.click(screen.getByRole('button', { name: 'Change password' }));
		await waitFor(() => expect(vi.mocked(api).mock.calls.some(([u]) => u === '/api/account/password')).toBe(true));
		const call = vi.mocked(api).mock.calls.find(([u]) => u === '/api/account/password');
		expect(call?.[1]).toMatchObject({ body: { signOutOthers: false } });
	});

	it('shows "The current password is wrong." for 403 wrong_password and stays signed in', async () => {
		vi.mocked(api).mockImplementation((async (url: string) => {
			if (url === '/api/account/sessions') return list;
			if (url === '/api/account/tokens') return { accessTokens: [] };
			if (url === '/api/auth/options') return { emailPolicy: 'off' };
			if (url === '/api/account/storage')
				return { categories: [], totalBytes: 0, totalLimitBytes: 0, near: [], full: [] };
			throw new ApiError(403, JSON.stringify({ error: 'wrong_password', message: 'x' }));
		}) as never);
		render(AccountPassword, { context: ctx.context });
		await fillPassword('nope', 'A-new-long-password1', 'A-new-long-password1');
		await fireEvent.click(screen.getByRole('button', { name: 'Change password' }));
		expect((await screen.findByRole('alert')).textContent).toBe('The current password is wrong.');
		expect(ctx.app.auth.state.token).toBe('tok');
		expect(ctx.app.auth.logout).not.toHaveBeenCalled();
	});

	it('checks the new password locally and sends nothing', async () => {
		render(AccountPassword, { context: ctx.context });
		await fillPassword('secret-pass-alice', 'short', 'short');
		await fireEvent.click(screen.getByRole('button', { name: 'Change password' }));
		expect((await screen.findByRole('alert')).textContent).toBe('Use at least 12 characters.');
		expect(vi.mocked(api).mock.calls.some(([u]) => u === '/api/account/password')).toBe(false);
	});

	it('has one primary and underline fields; says the access tokens go too when there are any', async () => {
		tokens = [
			{
				id: 1,
				name: 'cron',
				hint: 'abcdef',
				scope: 'read',
				workspaceId: null,
				createdAt: 't',
				expiresAt: null,
				lastUsedAt: null,
				expired: false
			}
		];
		const { container } = render(AccountPassword, { context: ctx.context });
		expect(primaryActions(container)).toHaveLength(1);
		expect(screen.getByLabelText('Current password').closest('.field')).toBeTruthy();
		expect(await screen.findByText('Your access tokens are revoked too.')).toBeTruthy();
	});
});

describe('Settings → Account: the list (#366 SettingsAccount board)', () => {
	it('rows to the account’s own screens; the address shortened', async () => {
		ctx.app.auth.set({ token: 'tok', user: { ...me, email: 'alice@example.org', emailVerified: true } });
		vi.mocked(api).mockImplementation((async (url: string) => {
			if (url === '/api/auth/options') return { emailPolicy: 'optional' };
			if (url === '/api/account/sessions') return list;
			if (url === '/api/account/tokens') return { accessTokens: tokens };
			if (url === '/api/account/email/change') return { emailChange: null };
			throw new Error(`unexpected ${url}`);
		}) as never);
		render(AccountSettings, { context: ctx.context });
		const email = await screen.findByRole('link', { name: /^Email/ });
		expect(email.getAttribute('href')).toBe('/settings?tab=signin#email');
		expect(email.textContent).toContain('al…@example.org');
		expect(email.textContent).not.toContain('alice@');
		const hrefs = screen.getAllByRole('link').map((a) => a.getAttribute('href'));
		for (const h of ['/profile/edit', '/settings?tab=password', '/settings?tab=twostep', '/settings?tab=signin'])
			expect(hrefs).toContain(h);
		// The designer review: developer access, your data (with storage) and privacy are rows of the list itself.
		for (const h of [
			'/settings?tab=tokens',
			'/settings?tab=files',
			'/settings?tab=privacy',
			'/settings?tab=yourdata'
		])
			expect(hrefs).not.toContain(h);
	});
});

describe('Settings → Account: signed in on', () => {
	it('lists the devices; this one is marked and has no Sign out', async () => {
		render(AccountSettings, { context: ctx.context });
		const devices = await screen.findByRole('list', { name: 'Signed in on' });
		await waitFor(() => expect(within(devices).getAllByRole('listitem')).toHaveLength(2));
		const rows = within(devices).getAllByRole('listitem');
		expect(within(rows[0]).getByText('This device')).toBeTruthy();
		expect(within(rows[0]).queryByRole('button')).toBeNull();
		expect(within(rows[1]).getByRole('button', { name: 'Sign out Safari on iOS' })).toBeTruthy();
	});

	it('signing one device out removes it', async () => {
		render(AccountSettings, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Sign out Safari on iOS' }));
		await waitFor(() => expect(screen.queryByText('Safari on iOS')).toBeNull());
		const del = vi
			.mocked(api)
			.mock.calls.find(
				([u, o]) => u === '/api/account/sessions/3' && (o as { method?: string })?.method === 'DELETE'
			);
		expect(del).toBeTruthy();
	});

	it('"Sign out everywhere else" asks the server for the others', async () => {
		render(AccountSettings, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Sign out everywhere else' }));
		await waitFor(() => {
			const call = vi.mocked(api).mock.calls.find(([u]) => u === '/api/account/sessions/revoke');
			expect(call?.[1]).toMatchObject({ method: 'POST', body: { scope: 'others' } });
		});
	});

	it('"Sign out everywhere" confirms first, then signs this device out too; with tokens it says they go too', async () => {
		tokens = [
			{
				id: 1,
				name: 'cron',
				hint: 'abcdef',
				scope: 'read',
				workspaceId: null,
				createdAt: 't',
				expiresAt: null,
				lastUsedAt: null,
				expired: false
			}
		];
		render(AccountSettings, { context: ctx.context });
		await waitFor(() => expect(api).toHaveBeenCalledWith('/api/account/tokens'));
		await fireEvent.click(await screen.findByRole('button', { name: 'Sign out everywhere' }));
		const sheet = await screen.findByRole('dialog', { name: 'Sign out everywhere?' });
		expect(sheet.textContent).toContain('Every device, including this one, will need to sign in again.');
		expect(sheet.textContent).toContain('Your access tokens are revoked too.');
		expect(vi.mocked(api).mock.calls.some(([u]) => u === '/api/account/sessions/revoke')).toBe(false);
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Sign out everywhere' }));
		await waitFor(() => expect(ctx.app.auth.logout).toHaveBeenCalled());
		const call = vi.mocked(api).mock.calls.find(([u]) => u === '/api/account/sessions/revoke');
		expect(call?.[1]).toMatchObject({ body: { scope: 'all' } });
	});

	it('can back out of signing out everywhere; no tokens, no word about them', async () => {
		render(AccountSettings, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Sign out everywhere' }));
		const sheet = await screen.findByRole('dialog', { name: 'Sign out everywhere?' });
		expect(sheet.textContent).not.toContain('Your access tokens are revoked too.');
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Cancel' }));
		await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
		expect(ctx.app.auth.logout).not.toHaveBeenCalled();
	});
});

describe('Settings → Language: interface language (moved off Account)', () => {
	it('is not on the Account screen any more', () => {
		render(AccountSettings, { context: ctx.context });
		expect(screen.queryByLabelText('Interface language')).toBeNull();
	});

	it('a group that fixes the language hides the picker (#319)', async () => {
		ctx.session.permissions.set({ changeLanguage: { allowed: false, reason: 'denied' } });
		render(InterfaceLanguage, { context: ctx.context });
		expect(screen.queryByLabelText('Interface language')).toBeNull();
		expect(screen.getByText(/Your group's settings set the interface language/)).toBeTruthy();
	});

	it('offers the browser default and each supported language by its own name', async () => {
		render(InterfaceLanguage, { context: ctx.context });
		const select = screen.getByLabelText('Interface language') as HTMLSelectElement;
		expect([...select.options].map((o) => o.textContent?.trim())).toEqual([
			'Browser default (English)',
			'English',
			'Deutsch',
			'Español',
			'Français',
			'Hrvatski',
			'Italiano',
			'日本語',
			'한국어',
			'Lietuvių',
			'Melayu',
			'Português',
			'Русский',
			'简体中文',
			'繁體中文'
		]);
		expect(select.value).toBe('');
	});

	it('shows the stored setting', async () => {
		ctx.app.auth.set({ token: 'tok', user: { ...me, interfaceLanguage: 'en' } });
		render(InterfaceLanguage, { context: ctx.context });
		expect((screen.getByLabelText('Interface language') as HTMLSelectElement).value).toBe('en');
	});

	it('saving stores the setting on the server, mirrors it and reloads', async () => {
		render(InterfaceLanguage, { context: ctx.context });
		await fireEvent.change(screen.getByLabelText('Interface language'), { target: { value: 'en' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save language' }));
		await waitFor(() => expect(reloadPage).toHaveBeenCalledTimes(1));
		const call = vi.mocked(api).mock.calls.find(([u]) => u === '/api/me/interface-language');
		expect(call?.[1]).toMatchObject({ method: 'PUT', body: { language: 'en' } });
		expect(localStorage.getItem(MIRROR_KEY)).toBe('en');
	});

	it('a save that cannot be mirrored (storage blocked) does not reload, which would drop the session', async () => {
		// On the prototype: jsdom's Storage keeps a property set on the instance as an item, not a method.
		const setItem = vi.spyOn(Object.getPrototypeOf(localStorage) as Storage, 'setItem').mockImplementation(() => {
			throw new Error('denied');
		});
		try {
			render(InterfaceLanguage, { context: ctx.context });
			await fireEvent.change(screen.getByLabelText('Interface language'), { target: { value: 'en' } });
			await fireEvent.click(screen.getByRole('button', { name: 'Save language' }));
			expect((await screen.findByText(/This browser blocks site storage/)).textContent).toBeTruthy();
			expect(reloadPage).not.toHaveBeenCalled();
			expect((screen.getByRole('button', { name: 'Save language' }) as HTMLButtonElement).disabled).toBe(false);
		} finally {
			setItem.mockRestore();
		}
	});

	it('a refused save says so and does not reload', async () => {
		vi.mocked(api).mockImplementation((async (url: string, opts?: { method?: string }) => {
			if (url === '/api/me/interface-language')
				throw new ApiError(422, JSON.stringify({ error: 'invalid_language', message: 'x' }));
			if (url === '/api/account/sessions') return list;
			if (url === '/api/auth/options') return { emailPolicy: 'off' };
			if (url === '/api/account/storage')
				return { categories: [], totalBytes: 0, totalLimitBytes: 0, near: [], full: [] };
			if (url === '/api/account/tokens') return { accessTokens: [] };
			void opts;
			throw new Error(`unexpected ${url}`);
		}) as never);
		render(InterfaceLanguage, { context: ctx.context });
		await fireEvent.change(screen.getByLabelText('Interface language'), { target: { value: 'en' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save language' }));
		expect((await screen.findByText(/interface language must be empty/)).textContent).toBeTruthy();
		expect(reloadPage).not.toHaveBeenCalled();
	});
});
