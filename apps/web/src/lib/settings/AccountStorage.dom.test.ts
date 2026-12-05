import { testContext } from '#lib/testing/context.ts';
import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import quotas from '../../../../../docs/contracts/storage/quotas.json';
import type { MyStorage } from '#lib/api/adminStorage.ts';

vi.mock('#lib/api/adminStorage.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/adminStorage.ts')>()),
	getMyStorage: vi.fn()
}));
import * as api from '#lib/api/adminStorage.ts';
import AccountStorage from './AccountStorage.svelte';

const mine = structuredClone(quotas.answers.mine.answer) as MyStorage;

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('Settings → Account → Storage (#317)', () => {
	it('shows the own files by kind, links to manage them and a notice near the quota', async () => {
		vi.mocked(api.getMyStorage).mockResolvedValue(mine);
		render(AccountStorage, { context: testContext().context });
		expect((await screen.findByTestId('my-storage-total')).textContent).toContain('1 MB of 1 MB');
		expect(screen.getByTestId('storage-notice').textContent).toContain("You're close to your storage quota");
		expect(screen.getByRole('link', { name: 'Books and texts' }).getAttribute('href')).toBe('/reader');
		expect(screen.getAllByText('not counted')).toHaveLength(2);
	});

	it('shows no notice and no limit without a quota (the default)', async () => {
		vi.mocked(api.getMyStorage).mockResolvedValue({ ...mine, totalLimitBytes: 0, near: [], full: [] });
		render(AccountStorage, { context: testContext().context });
		expect((await screen.findByTestId('my-storage-total')).textContent).toBe('Your files: 1 MB');
		expect(screen.queryByTestId('storage-notice')).toBeNull();
	});
});
