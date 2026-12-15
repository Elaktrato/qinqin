// Server admin → Languages (#367, AdminLanguages board): rows, the add form, and removing a language through the confirm
// sheet with the administrator's re-authentication.
import { testContext, testUser } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/languages.ts', () => ({ listLanguages: vi.fn() }));
vi.mock('#lib/api/packs.ts', () => ({ listPacks: vi.fn() }));
vi.mock('#lib/api/adminLanguages.ts', () => ({
	languageUsage: vi.fn(),
	registerLanguage: vi.fn(),
	removeLanguage: vi.fn()
}));
vi.mock('#lib/api/oidc.ts', () => ({
	listLinkedAccounts: vi
		.fn()
		.mockResolvedValue({ available: true, providers: [], links: [], hasPassword: true, passkeys: 0 }),
	startProviderConfirm: vi.fn()
}));

import { ApiError } from '#lib/api/client.ts';
import { languageUsage, registerLanguage, removeLanguage } from '#lib/api/adminLanguages.ts';
import { listLanguages } from '#lib/api/languages.ts';
import { listPacks } from '#lib/api/packs.ts';
import { confirmWithPassword } from '#lib/admin/testing/confirm.ts';
import LanguageManager from './LanguageManager.svelte';

let ctx = testContext();
beforeEach(() => {
	ctx = testContext();
	ctx.app.auth.set({
		token: 't',
		user: testUser({ id: 1, username: 'owner', admin: true, mfa: { totp: false } } as never)
	});
});
const show = () => render(LanguageManager, { context: ctx.context });

function setup() {
	vi.mocked(listLanguages).mockResolvedValue([
		{ code: 'zh', name: 'zh', installed: true, kind: 'code' },
		{ code: 'pt', name: 'pt', installed: false, kind: 'data' }
	]);
	vi.mocked(listPacks).mockResolvedValue([]);
	vi.mocked(languageUsage).mockResolvedValue([]);
}

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('LanguageManager', () => {
	it('lists languages and removes an unused data-only one after confirming', async () => {
		setup();
		vi.mocked(removeLanguage).mockResolvedValue();
		show();
		await screen.findByText('Portuguese');
		expect(screen.getByText(/built-in/)).toBeTruthy();
		expect(screen.getAllByRole('button', { name: /^Remove/ })).toHaveLength(1);
		await fireEvent.click(screen.getByRole('button', { name: 'Remove Portuguese (pt)' }));
		await confirmWithPassword('Remove Portuguese?', 'Remove');
		await waitFor(() => expect(removeLanguage).toHaveBeenCalledWith('pt', { currentPassword: 'own-pw' }));
	});

	it('previews the label, registers the normalized code and shows server errors', async () => {
		setup();
		vi.mocked(registerLanguage).mockRejectedValue(
			new ApiError(409, JSON.stringify({ error: 'language_built_in', message: 'zh is built in.' }))
		);
		show();
		await screen.findByText('Portuguese');
		const input = screen.getByLabelText('Language code');
		await fireEvent.input(input, { target: { value: 'PT_br' } });
		expect(screen.getByText(/Brazilian Portuguese/)).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Add language' }));
		await waitFor(() => expect(registerLanguage).toHaveBeenCalledWith('pt-br'));
		expect((await screen.findByRole('alert')).textContent).toContain('This language is built in');
	});

	it('disables Add for an invalid code', async () => {
		setup();
		show();
		await screen.findByText('Portuguese');
		await fireEvent.input(screen.getByLabelText('Language code'), { target: { value: 'x' } });
		expect((screen.getByRole('button', { name: 'Add language' }) as HTMLButtonElement).disabled).toBe(true);
	});

	it('a submitted invalid code says what a code looks like (catalogue text, English unchanged)', async () => {
		setup();
		show();
		await screen.findByText('Portuguese');
		const input = screen.getByLabelText('Language code');
		await fireEvent.input(input, { target: { value: 'x' } });
		await fireEvent.submit(input.closest('form')!);
		expect((await screen.findByRole('alert')).textContent?.trim()).toBe('language must be a code like es or pt-br');
		expect(registerLanguage).not.toHaveBeenCalled();
	});

	it('a language still in use says so by code and lists the counts the server sent', async () => {
		setup();
		vi.mocked(removeLanguage).mockRejectedValue(
			new ApiError(
				409,
				JSON.stringify({
					error: 'language_in_use',
					message: 'The language is still used by: 2 workspaces.',
					usage: { workspaces: 2, sentencePacks: 1 }
				})
			)
		);
		show();
		await screen.findByText('Portuguese');
		await fireEvent.click(screen.getByRole('button', { name: 'Remove Portuguese (pt)' }));
		const sheet = await confirmWithPassword('Remove Portuguese?', 'Remove');
		expect((await within(sheet).findByRole('alert')).textContent).toBe(
			'Workspaces or installed packs still use this language.'
		);
		const items = [...document.querySelectorAll('.in-use li')].map((li) => li.textContent);
		expect(items).toEqual(['2 workspaces', '1 installed pack']);
		expect(document.body.textContent).not.toContain('still used by');
	});
});
