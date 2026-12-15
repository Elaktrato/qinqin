// Group and personal dictionaries (#318): the list, adding a Yomitan zip, removing with a confirmation, and the
// note shown when a group denies importDictionaries.
import { testContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/languages.ts', () => ({ listLanguages: vi.fn().mockResolvedValue([{ code: 'ja' }]) }));
vi.mock('#lib/api/dictionaries.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/dictionaries.ts')>()),
	listScopedDictionaries: vi.fn(),
	addScopedDictionary: vi.fn(),
	removeScopedDictionary: vi.fn()
}));
import * as api from '#lib/api/dictionaries.ts';
import ScopedDictionaries from './ScopedDictionaries.svelte';

const jitendex = {
	id: 4,
	name: 'Jitendex',
	version: '1',
	language: 'ja',
	license: 'CC BY-SA 4.0',
	attribution: 'Jitendex authors',
	bytes: 2_000_000,
	updatedAt: '2026-12-02T10:00:00Z'
};

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('ScopedDictionaries', () => {
	it('lists the own dictionaries and adds a file through the own route', async () => {
		vi.mocked(api.listScopedDictionaries).mockResolvedValueOnce([]).mockResolvedValueOnce([jitendex]);
		vi.mocked(api.addScopedDictionary).mockResolvedValue(jitendex);
		render(ScopedDictionaries, { context: testContext().context });
		expect(await screen.findByTestId('scoped-dictionaries-empty')).toBeTruthy();
		const input = screen.getByLabelText('Yomitan dictionary (.zip)') as HTMLInputElement;
		const file = new File(['zip'], 'jitendex.zip', { type: 'application/zip' });
		await fireEvent.change(input, { target: { files: [file] } });
		await fireEvent.click(screen.getByRole('button', { name: 'Add dictionary' }));
		await vi.waitFor(() =>
			expect(api.addScopedDictionary).toHaveBeenCalledWith('/api/account/dictionaries', file, '')
		);
		expect((await screen.findByTestId('scoped-dictionaries')).textContent).toContain(
			'Jitendex authors · CC BY-SA 4.0'
		);
	});

	it('removes a group dictionary only after the confirmation', async () => {
		vi.mocked(api.listScopedDictionaries).mockResolvedValueOnce([jitendex]).mockResolvedValueOnce([]);
		const ctx = testContext();
		ctx.session.caches.courses.glosses.set(3, { stamp: '[]', byEntry: new Map([[7, 'to send out']]) });
		render(ScopedDictionaries, { props: { groupId: 7 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Remove' }));
		expect(api.removeScopedDictionary).not.toHaveBeenCalled();
		await fireEvent.click(screen.getByRole('button', { name: 'Remove for good' }));
		await vi.waitFor(() =>
			expect(api.removeScopedDictionary).toHaveBeenCalledWith('/api/groups/7/dictionaries', 4)
		);
		expect(await screen.findByTestId('scoped-dictionaries-empty')).toBeTruthy();
		// Its senses are gone: course lessons read their glosses again.
		expect(ctx.session.caches.courses.glosses.size).toBe(0);
	});

	it('says so when the group denies adding own dictionaries', async () => {
		vi.mocked(api.listScopedDictionaries).mockResolvedValue([]);
		render(ScopedDictionaries, { props: { canAdd: false }, context: testContext().context });
		expect(await screen.findByTestId('scoped-dictionaries-denied')).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Add dictionary' })).toBeNull();
	});
});
