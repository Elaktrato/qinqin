import { testContext, testUser } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import fixture from '../../../../../docs/contracts/storage/storage.json';
import quotas from '../../../../../docs/contracts/storage/quotas.json';
import type { StorageAnswer } from '#lib/api/adminStorage.ts';

vi.mock('#lib/api/adminStorage.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/adminStorage.ts')>()),
	getStorage: vi.fn(),
	refreshStorage: vi.fn(),
	getStorageUsers: vi.fn(),
	clearUserAIAudio: vi.fn(),
	pruneSafetyExports: vi.fn(),
	getStorageFiles: vi.fn(async () => structuredClone(quotas.answers.files.answer)),
	getQuotas: vi.fn(async () => structuredClone(quotas.answers.quotas.answer)),
	putQuota: vi.fn(async () => ({ limits: {} })),
	getOrphans: vi.fn(async () => structuredClone(quotas.answers.orphans.answer)),
	removeOrphans: vi.fn(async () => structuredClone(quotas.answers.removeOrphans.answer))
}));
vi.mock('#lib/api/oidc.ts', () => ({
	listLinkedAccounts: vi
		.fn()
		.mockResolvedValue({ available: true, providers: [], links: [], hasPassword: true, passkeys: 0 }),
	startProviderConfirm: vi.fn()
}));
vi.mock('#lib/api/groups.ts', () => ({ adminGroups: vi.fn(async () => [{ id: 7, name: 'Family' }]) }));
vi.mock('#lib/api/adminUsers.ts', () => ({
	listUsers: vi.fn(async () => [
		{ id: 5, username: 'alice' },
		{ id: 6, username: 'carol' }
	])
}));
import * as api from '#lib/api/adminStorage.ts';
import StorageAdmin from './StorageAdmin.svelte';
import { confirmWithPassword } from './testing/confirm';

function ctx() {
	const c = testContext();
	c.app.auth.set({
		token: 't',
		user: testUser({ id: 1, username: 'owner', admin: true, mfa: { totp: false } } as never)
	});
	return c.context;
}

const answer = structuredClone(fixture.answer) as unknown as StorageAnswer;
const bob = { ...answer.report!.users[0], id: 3, username: 'bobby', aiAudio: { bytes: 9_000_000, files: 300 } };
const withBob: StorageAnswer = { ...answer, report: { ...answer.report!, users: [answer.report!.users[0], bob] } };

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('StorageAdmin', () => {
	it('shows the total, the categories, people, packs and the largest items', async () => {
		vi.mocked(api.getStorage).mockResolvedValue(answer);
		render(StorageAdmin, { context: ctx() });
		expect(await screen.findByTestId('storage-total')).toHaveProperty('textContent', '1.8 GB');
		expect(screen.getByTestId('storage-categories').textContent).toContain('Database');
		expect(screen.getByTestId('storage-users').textContent).toContain('alice');
		expect(screen.getByTestId('storage-packs').textContent).toContain('CC-CEDICT');
		expect(screen.getByTestId('storage-packs').textContent).toContain('Not installed');
		expect(screen.getByTestId('storage-largest').textContent).toContain('Books and texts · alice');
		expect(screen.getByRole('link', { name: 'Manage packs' }).getAttribute('href')).toBe(
			'/settings?tab=admin&section=packs'
		);
		expect(screen.getByText('Show all 3 people')).toBeTruthy();
	});

	it('says a scan is running before the first report', async () => {
		vi.mocked(api.getStorage).mockResolvedValue(fixture.running as unknown as StorageAnswer);
		render(StorageAdmin, { context: ctx() });
		expect(await screen.findByText('Measuring… 1,200 files, 52 MB so far.')).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Measure again' })).toHaveProperty('disabled', true);
	});

	it('clears one person’s AI voice clips after a re-authenticated confirmation (#367)', async () => {
		vi.mocked(api.getStorage).mockResolvedValue(withBob);
		vi.mocked(api.clearUserAIAudio).mockResolvedValue({ clips: 300, bytes: 9_000_000 });
		render(StorageAdmin, { context: ctx() });
		await fireEvent.click(await screen.findByRole('button', { name: 'Clear bobby’s AI voice clips' }));
		expect(api.clearUserAIAudio).not.toHaveBeenCalled();
		await confirmWithPassword('Clear bobby’s AI voice clips?', 'Clear');
		await waitFor(() => expect(api.clearUserAIAudio).toHaveBeenCalledWith(3, { currentPassword: 'own-pw' }));
		expect(await screen.findByText('Cleared the AI audio of bobby (9 MB).')).toBeTruthy();
	});

	it('removes the older backups and says how many went', async () => {
		vi.mocked(api.getStorage).mockResolvedValue(answer);
		vi.mocked(api.pruneSafetyExports).mockResolvedValue({ files: 2, bytes: 4_000_000 });
		render(StorageAdmin, { context: ctx() });
		await fireEvent.click(await screen.findByRole('button', { name: /^Remove older copies/ }));
		await confirmWithPassword('Remove the older safety copies?', 'Remove older copies');
		await waitFor(() => expect(api.pruneSafetyExports).toHaveBeenCalledWith({ currentPassword: 'own-pw' }));
		expect(await screen.findByText('Removed 2 older copies (4 MB).')).toBeTruthy();
	});

	it('loads every person page by page', async () => {
		vi.mocked(api.getStorage).mockResolvedValue(answer);
		vi.mocked(api.getStorageUsers).mockResolvedValue({
			computedAt: 'x',
			total: 3,
			users: [answer.report!.users[0], bob, { ...bob, id: 4, username: 'carla' }]
		});
		render(StorageAdmin, { context: ctx() });
		await fireEvent.click(await screen.findByText('Show all 3 people'));
		await waitFor(() => expect(screen.getByTestId('storage-users').textContent).toContain('carla'));
		expect(api.getStorageUsers).toHaveBeenCalledWith(0, 50);
	});

	it('lists files as metadata, previews orphans and removes them after a confirmation (#317)', async () => {
		vi.mocked(api.getStorage).mockResolvedValue(answer);
		render(StorageAdmin, { context: ctx() });
		const files = await screen.findByTestId('storage-files');
		expect(files.textContent).toContain('alice');
		expect(files.textContent).toContain('Books and texts');
		expect(vi.mocked(api.getStorageFiles)).toHaveBeenCalled();
		await fireEvent.click(screen.getByRole('button', { name: /^Orphaned files/ }));
		const list = await screen.findByTestId('storage-orphans');
		expect(list.textContent).toContain('of a deleted account');
		expect(list.textContent).toContain('without an entry');
		expect(vi.mocked(api.removeOrphans)).not.toHaveBeenCalled();
		await fireEvent.click(screen.getByRole('button', { name: 'Remove orphaned files' }));
		await confirmWithPassword('Remove the orphaned files?', 'Remove');
		await waitFor(() => expect(vi.mocked(api.removeOrphans)).toHaveBeenCalledWith({ currentPassword: 'own-pw' }));
		expect((await screen.findByText('Removed 2 files (90 B).')).textContent).toBeTruthy();
	});

	it('edits the server default quota in megabytes (#317)', async () => {
		vi.mocked(api.getStorage).mockResolvedValue(answer);
		render(StorageAdmin, { context: ctx() });
		const list = await screen.findByTestId('storage-quotas');
		expect(list.textContent).toContain('Class 3B');
		expect(list.textContent).toContain('no limit');
		await fireEvent.click(screen.getAllByRole('button', { name: /Edit$/ })[0]);
		const form = screen.getByTestId('quota-form-server');
		const total = form.querySelector('input') as HTMLInputElement;
		await fireEvent.input(total, { target: { value: 'lots' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save quota' }));
		expect(await screen.findByText('Enter a number of megabytes, or leave it empty.')).toBeTruthy();
		expect(vi.mocked(api.putQuota)).not.toHaveBeenCalled();
		await fireEvent.input(total, { target: { value: '500' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save quota' }));
		await waitFor(() =>
			expect(vi.mocked(api.putQuota)).toHaveBeenCalledWith('server', 0, {
				total: 500_000_000,
				books: null,
				journalPhotos: null,
				avatars: null
			})
		);
	});
});
