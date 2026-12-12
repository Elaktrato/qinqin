// Settings → Add a dictionary (#366 part 2): the file is read back by the server's dry run before anything is
// installed; Install sends it to the scope chosen (Me or a group the person runs) and opens the new page.
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';

vi.mock('$app/navigation', () => ({ goto: vi.fn(() => Promise.resolve()) }));
vi.mock('#lib/api/dictionaries.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/dictionaries.ts')>()),
	checkScopedDictionary: vi.fn(),
	addScopedDictionary: vi.fn()
}));
vi.mock('#lib/api/groups.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/groups.ts')>()),
	myGroups: vi.fn(async () => [
		{
			id: 4,
			name: 'Book club',
			description: '',
			locked: false,
			memberCount: 3,
			admins: [],
			role: 'groupAdmin',
			status: 'active',
			joinedAt: null
		}
	])
}));
vi.mock('#lib/api/languages.ts', () => ({ listLanguages: vi.fn(async () => [{ code: 'zh' }, { code: 'ja' }]) }));

import { goto } from '$app/navigation';
import { addScopedDictionary, checkScopedDictionary } from '#lib/api/dictionaries.ts';
import DictionaryAdd from './DictionaryAdd.svelte';

const back = {
	format: 'yomitan',
	name: 'CN grammar notes',
	version: '3',
	language: 'zh',
	fileLanguage: 'zh',
	license: 'Your own copy',
	attribution: 'CC BY-SA 4.0',
	terms: 4200,
	kanji: 10,
	bytes: 1000,
	fits: true
};

let ctx: TestContext;
beforeEach(() => {
	ctx = testContext();
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

async function pick(container: HTMLElement): Promise<File> {
	const file = new File(['zip'], 'notes.zip', { type: 'application/zip' });
	const input = container.querySelector('input[type=file]') as HTMLInputElement;
	Object.defineProperty(input, 'files', { value: [file] });
	await fireEvent.change(input);
	return file;
}

describe('Add a dictionary', () => {
	it('reads the file back, then installs it for the scope chosen and opens its page', async () => {
		vi.mocked(checkScopedDictionary).mockResolvedValue(back);
		vi.mocked(addScopedDictionary).mockResolvedValue({ id: 12 } as never);
		const { container } = render(DictionaryAdd, { context: ctx.context });
		expect(screen.getByRole('button', { name: 'Install' }).hasAttribute('disabled')).toBe(true);
		const file = await pick(container);
		expect(checkScopedDictionary).toHaveBeenCalledWith('/api/account/dictionaries', file, '');
		const heading = await screen.findByRole('heading', { name: 'Read from your file' });
		const section = heading.closest('section') as HTMLElement;
		expect(section.textContent).toContain('Yomitan / Yomichan · terms and kanji');
		expect(section.textContent).toContain('4,210 entries');
		expect(section.textContent).toContain('CC BY-SA 4.0');
		await fireEvent.click(await screen.findByRole('radio', { name: 'Book club' }));
		expect(addScopedDictionary).not.toHaveBeenCalled();
		await fireEvent.click(screen.getByRole('button', { name: 'Install' }));
		await waitFor(() => expect(addScopedDictionary).toHaveBeenCalledWith('/api/groups/4/dictionaries', file, ''));
		expect(goto).toHaveBeenCalledWith('/settings?tab=dictionary&id=12');
	});

	it('asks for the language when the file names none, and reads it again with it', async () => {
		vi.mocked(checkScopedDictionary)
			.mockRejectedValueOnce(
				new ApiError(422, JSON.stringify({ error: 'pack_language_required', message: 'No language' }))
			)
			.mockResolvedValueOnce({ ...back, fileLanguage: '', language: 'ja' });
		const { container } = render(DictionaryAdd, { context: ctx.context });
		const file = await pick(container);
		const select = (await screen.findByLabelText('Study language')) as HTMLSelectElement;
		await waitFor(() => expect(select.options.length).toBeGreaterThan(1));
		await fireEvent.change(select, { target: { value: 'ja' } });
		await waitFor(() =>
			expect(checkScopedDictionary).toHaveBeenLastCalledWith('/api/account/dictionaries', file, 'ja')
		);
		expect(await screen.findByText(/Japanese · 4,210 entries/)).toBeTruthy();
	});

	it('a dictionary that does not fit the storage cannot be installed', async () => {
		vi.mocked(checkScopedDictionary).mockResolvedValue({ ...back, fits: false });
		const { container } = render(DictionaryAdd, { context: ctx.context });
		await pick(container);
		expect(await screen.findByRole('alert')).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Install' }).hasAttribute('disabled')).toBe(true);
	});
});
