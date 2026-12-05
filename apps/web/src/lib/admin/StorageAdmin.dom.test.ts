import { testContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import fixture from '../../../../../docs/contracts/storage/storage.json';
import quotas from '../../../../../docs/contracts/storage/quotas.json';
import type { OrphansAnswer, QuotasAnswer, StorageAnswer, StorageFilesPage } from '#lib/api/adminStorage.ts';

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
vi.mock('#lib/api/groups.ts', () => ({ adminGroups: vi.fn(async () => [{ id: 7, name: 'Family' }]) }));
vi.mock('#lib/api/adminUsers.ts', () => ({ listUsers: vi.fn(async () => [{ id: 5, username: 'alice' }, { id: 6, username: 'carol' }]) }));
import * as api from '#lib/api/adminStorage.ts';
import StorageAdmin from './StorageAdmin.svelte';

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
		render(StorageAdmin, { context: testContext().context });
		expect(await screen.findByTestId('storage-total')).toHaveProperty('textContent', '1.8 GB');
		expect(screen.getByTestId('storage-categories').textContent).toContain('Database');
		expect(screen.getByTestId('storage-users').textContent).toContain('alice');
		expect(screen.getByTestId('storage-packs').textContent).toContain('CC-CEDICT');
		expect(screen.getByTestId('storage-packs').textContent).toContain('Not installed');
		expect(screen.getByTestId('storage-largest').textContent).toContain('Books and texts · alice');
		expect(screen.getByRole('link', { name: 'Manage packs' }).getAttribute('href')).toBe('/settings?tab=data');
		expect(screen.getByText('Show all 3 people')).toBeTruthy();
	});

	it('says a scan is running before the first report', async () => {
		vi.mocked(api.getStorage).mockResolvedValue(fixture.running as unknown as StorageAnswer);
		render(StorageAdmin, { context: testContext().context });
		expect(await screen.findByText('Measuring… 1,200 files, 52 MB so far.')).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Measure again' })).toHaveProperty('disabled', true);
	});

	it('clears one person’s AI audio after a confirmation', async () => {
		vi.mocked(api.getStorage).mockResolvedValue(withBob);
		vi.mocked(api.clearUserAIAudio).mockResolvedValue({ clips: 300, bytes: 9_000_000 });
		render(StorageAdmin, { context: testContext().context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Clear AI audio' }));
		expect(screen.getByText(/Clear the AI audio of bobby \(9 MB\)\?/)).toBeTruthy();
		expect(api.clearUserAIAudio).not.toHaveBeenCalled();
		await fireEvent.click(screen.getByRole('button', { name: 'Clear' }));
		await waitFor(() => expect(api.clearUserAIAudio).toHaveBeenCalledWith(3));
		expect(await screen.findByText('Cleared the AI audio of bobby (9 MB).')).toBeTruthy();
	});

	it('removes the older backups and says how many went', async () => {
		vi.mocked(api.getStorage).mockResolvedValue(answer);
		vi.mocked(api.pruneSafetyExports).mockResolvedValue({ files: 2, bytes: 4_000_000 });
		render(StorageAdmin, { context: testContext().context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Remove older copies' }));
		expect(await screen.findByText('Removed 2 older copies (4 MB).')).toBeTruthy();
	});

	it('loads every person page by page', async () => {
		vi.mocked(api.getStorage).mockResolvedValue(answer);
		vi.mocked(api.getStorageUsers).mockResolvedValue({ computedAt: 'x', total: 3, users: [answer.report!.users[0], bob, { ...bob, id: 4, username: 'carla' }] });
		render(StorageAdmin, { context: testContext().context });
		await fireEvent.click(await screen.findByText('Show all 3 people'));
		await waitFor(() => expect(screen.getByTestId('storage-users').textContent).toContain('carla'));
		expect(api.getStorageUsers).toHaveBeenCalledWith(0, 50);
	});

	it('lists files as metadata, previews orphans and removes them after a confirmation (#317)', async () => {
		vi.mocked(api.getStorage).mockResolvedValue(answer);
		render(StorageAdmin, { context: testContext().context });
		const files = await screen.findByTestId('storage-files');
		expect(files.textContent).toContain('Books and texts · alice');
		expect(vi.mocked(api.getStorageFiles)).toHaveBeenCalled();
		await fireEvent.click(screen.getByRole('button', { name: 'Look for orphaned files' }));
		const list = await screen.findByTestId('storage-orphans');
		expect(list.textContent).toContain('of a deleted account');
		expect(list.textContent).toContain('without an entry');
		expect(vi.mocked(api.removeOrphans)).not.toHaveBeenCalled();
		await fireEvent.click(screen.getByRole('button', { name: 'Remove orphaned files…' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Remove' }));
		await waitFor(() => expect(vi.mocked(api.removeOrphans)).toHaveBeenCalledOnce());
		expect((await screen.findByText('Removed 2 files (90 B).')).textContent).toBeTruthy();
	});

	it('edits the server default quota in megabytes (#317)', async () => {
		vi.mocked(api.getStorage).mockResolvedValue(answer);
		render(StorageAdmin, { context: testContext().context });
		const list = await screen.findByTestId('storage-quotas');
		expect(list.textContent).toContain('Class 3B');
		expect(list.textContent).toContain('no limit');
		await fireEvent.click(screen.getAllByRole('button', { name: 'Edit' })[0]);
		const form = screen.getByTestId('quota-form-server');
		const total = form.querySelector('input') as HTMLInputElement;
		await fireEvent.input(total, { target: { value: 'lots' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save quota' }));
		expect(await screen.findByText('Enter a number of megabytes, or leave it empty.')).toBeTruthy();
		expect(vi.mocked(api.putQuota)).not.toHaveBeenCalled();
		await fireEvent.input(total, { target: { value: '500' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save quota' }));
		await waitFor(() =>
			expect(vi.mocked(api.putQuota)).toHaveBeenCalledWith('server', 0, { total: 500_000_000, books: null, journalPhotos: null, avatars: null })
		);
	});
});
