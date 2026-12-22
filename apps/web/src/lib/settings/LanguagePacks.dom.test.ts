import { testContext, testUser } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { confirmWithPassword } from '#lib/admin/testing/confirm.ts';
import type { LanguagePacks as Answer, LanguagePackRow } from '#lib/api/adminSetup.ts';
vi.mock('#lib/api/oidc.ts', () => ({
	listLinkedAccounts: vi
		.fn()
		.mockResolvedValue({ available: true, providers: [], links: [], hasPassword: true, passkeys: 0 }),
	startProviderConfirm: vi.fn()
}));
import LanguagePacks from './LanguagePacks.svelte';

// Server admin → Packs → Languages on this server: each bundled language with its state and use, Install with the
// meaning languages switched on and its progress, Remove through the re-authenticated confirm sheet that says what
// the learners keep.

afterEach(cleanup);

const ja: LanguagePackRow = {
	code: 'ja',
	packs: 3,
	installed: 3,
	bytes: 3 * 1024 * 1024,
	meanings: [{ code: 'de', packs: 1, installed: 0, bytes: 1024 }],
	workspaces: 2,
	cards: 40
};
const zh: LanguagePackRow = { code: 'zh', packs: 2, installed: 0, bytes: 2048, meanings: [], workspaces: 0, cards: 0 };

function answer(languages: LanguagePackRow[], over: Partial<Answer> = {}): Answer {
	return { languages, running: null, failed: '', ...over };
}

function show(deps: Record<string, unknown>) {
	const ctx = testContext();
	ctx.app.auth.set({
		token: 't',
		user: testUser({ id: 1, username: 'owner', admin: true, mfa: { totp: false } } as never)
	});
	const onchange = vi.fn();
	render(LanguagePacks, { context: ctx.context, props: { onchange, deps: { wait: async () => {}, ...deps } } });
	return { onchange };
}

describe('LanguagePacks', () => {
	it('lists each language with what is installed and who uses it', async () => {
		show({ get: async () => answer([ja, zh]) });
		expect(await screen.findByText('Installed · 3.0 MiB')).toBeTruthy();
		expect(screen.getByText('2 workspaces · 40 cards')).toBeTruthy();
		expect(screen.getByText('Not installed · 2 KiB')).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Remove Japanese' })).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Install Japanese' })).toBeNull();
		expect(screen.getByRole('button', { name: 'Install Chinese' })).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Remove Chinese' })).toBeNull();
	});

	it('installs a language with the meanings switched on and follows the progress', async () => {
		const reads = [
			answer([ja, zh], { running: { language: 'ja', kind: 'install', done: 1, total: 2 } }),
			answer([{ ...ja, meanings: [{ code: 'de', packs: 1, installed: 1, bytes: 1024 }] }, zh])
		];
		let first = true;
		const install = vi.fn(async () =>
			answer([ja, zh], { running: { language: 'ja', kind: 'install', done: 0, total: 2 } })
		);
		const { onchange } = show({
			get: async () => (first ? ((first = false), answer([ja, zh])) : reads.shift()!),
			install
		});
		await fireEvent.click(await screen.findByRole('switch', { name: /Meanings also in German/ }));
		await fireEvent.click(await screen.findByRole('button', { name: 'Install Japanese' }));
		expect(install).toHaveBeenCalledWith('ja', ['de']);
		expect(await screen.findByText('Japanese is installed.')).toBeTruthy();
		expect(onchange).toHaveBeenCalled();
	});

	it('an install that ended before its answer still says how it went', async () => {
		const install = vi.fn(async () => answer([{ ...zh, installed: 2 }, ja]));
		show({ get: async () => answer([ja, zh]), install });
		await fireEvent.click(await screen.findByRole('button', { name: 'Install Chinese' }));
		expect(await screen.findByText('Chinese is installed.')).toBeTruthy();
		expect(screen.queryByText(/stopped partway/)).toBeNull();
	});

	it('says when an install failed', async () => {
		let n = 0;
		show({
			get: async () =>
				n++ === 0
					? answer([ja, zh], { running: { language: 'zh', kind: 'install', done: 1, total: 2 } })
					: answer([ja, zh], { failed: 'zh' })
		});
		expect(await screen.findByText(/Installing Chinese stopped partway/)).toBeTruthy();
	});

	it('removing warns what learners keep and re-authenticates', async () => {
		const remove = vi.fn(async () => answer([{ ...ja, installed: 0 }, zh]));
		const { onchange } = show({ get: async () => answer([ja, zh]), remove });
		await fireEvent.click(await screen.findByRole('button', { name: 'Remove Japanese' }));
		const sheet = await screen.findByRole('dialog', { name: 'Remove Japanese?' });
		expect(sheet.textContent).toContain('Japanese is studied in 2 workspaces, with 40 cards');
		await confirmWithPassword('Remove Japanese?', 'Remove');
		await waitFor(() => expect(remove).toHaveBeenCalledWith('ja', { currentPassword: 'own-pw' }));
		expect(await screen.findByText('Japanese was removed.')).toBeTruthy();
		expect(onchange).toHaveBeenCalled();
	});

	it('a removal under way says so and claims no install', async () => {
		let n = 0;
		const { onchange } = show({
			get: async () =>
				n++ === 0
					? answer([ja, zh], { running: { language: 'ja', kind: 'remove', done: 0, total: 0 } })
					: answer([{ ...ja, installed: 0 }, zh])
		});
		await waitFor(() => expect(onchange).toHaveBeenCalled());
		expect(screen.queryByText('Japanese is installed.')).toBeNull();
	});

	it('follows the Setup seed and enables the buttons once it ends', async () => {
		let n = 0;
		show({
			get: async () =>
				n++ === 0
					? answer([ja, zh], { running: { language: '', kind: 'setup', done: 0, total: 0 } })
					: answer([ja, zh])
		});
		await waitFor(() =>
			expect((screen.getByRole('button', { name: 'Install Chinese' }) as HTMLButtonElement).disabled).toBe(false)
		);
	});

	it('shows nothing when the server has no bundled languages', async () => {
		const get = vi.fn(async () => answer([]));
		show({ get });
		await waitFor(() => expect(get).toHaveBeenCalled());
		expect(screen.queryByText('Languages on this server')).toBeNull();
	});
});
