// Settings → Dictionaries and packs and one dictionary's page (#397): the list in the person's order, a move writes
// the order of the current workspace; the page renames for oneself, switches, sets the position and the workspaces.
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Workspace } from '#lib/api/types.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';

vi.mock('$app/navigation', () => ({ goto: vi.fn(() => Promise.resolve()) }));
vi.mock('#lib/api/client.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/client.ts')>()),
	api: vi.fn()
}));

import { api } from '#lib/api/client.ts';
import DictionaryDetail from './DictionaryDetail.svelte';
import DictionarySettings from './DictionarySettings.svelte';

const dicts = [
	{
		id: 1,
		name: 'CC-CEDICT',
		version: '1',
		license: 'CC BY-SA 4.0',
		attribution: '',
		packId: 'cedict',
		language: 'zh',
		scope: 'server'
	},
	{
		id: 2,
		name: 'Notes v3',
		version: '1',
		license: '',
		attribution: '',
		packId: 'p-2',
		language: 'zh',
		scope: 'personal'
	},
	{
		id: 3,
		name: 'Cantonese',
		version: '1',
		license: '',
		attribution: '',
		packId: 'p-3',
		language: 'zh',
		scope: 'group',
		groupName: 'Book club'
	},
	{
		id: 9,
		name: 'JMdict',
		version: '1',
		license: '',
		attribution: '',
		packId: 'jmdict',
		language: 'ja',
		scope: 'server'
	}
];

let ctx: TestContext;
let setSettings: ReturnType<typeof vi.fn>;
function workspaces(...list: Partial<Workspace>[]): Workspace[] {
	const full = list.map((w) => ({ language: 'zh', name: '', settings: {}, updatedAt: 't', ...w }) as Workspace);
	ctx.session.workspaces.set({ list: full, current: full[0] });
	return full;
}

beforeEach(() => {
	ctx = testContext();
	vi.mocked(api).mockImplementation((async (url: string) => (url === '/api/dictionaries' ? dicts : [])) as never);
	setSettings = vi.fn(async () => ({}) as Workspace);
	ctx.session.workspaces.setSettings = setSettings as never;
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('the dictionary list (#397)', () => {
	it('lists the workspace language’s dictionaries in the person’s order, with their own names and who has them', async () => {
		workspaces({
			id: 5,
			settings: { dictionaryOrder: [3], dictionaryNames: { '2': 'My notes' }, hiddenDictionaries: [1] }
		});
		render(DictionarySettings, { context: ctx.context });
		const list = await screen.findByRole('list', { name: 'Your dictionaries in order' });
		const rows = within(list).getAllByRole('link');
		expect(rows.map((a) => a.querySelector('.label')?.textContent)).toEqual(['Cantonese', 'CC-CEDICT', 'My notes']);
		expect(rows[0].textContent).toContain('Book club');
		expect(rows[1].textContent).toContain('off');
		expect(rows[2].textContent).toContain('Only you');
		expect(rows[2].getAttribute('href')).toBe('/settings?tab=dictionary&id=2');
		expect(list.textContent).not.toContain('JMdict');
	});

	it('a move writes the whole order of the current workspace', async () => {
		workspaces({ id: 5 });
		render(DictionarySettings, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Move Cantonese up' }));
		expect(setSettings).toHaveBeenCalledWith(5, { dictionaryOrder: [1, 3, 2] });
	});
});

describe('one dictionary’s page (#397)', () => {
	it('renames it for this workspace; an empty name brings the pack’s name back', async () => {
		workspaces({ id: 5 });
		render(DictionaryDetail, { props: { id: 1 }, context: ctx.context });
		const name = (await screen.findByLabelText('Name')) as HTMLInputElement;
		expect(name.placeholder).toBe('CC-CEDICT');
		await fireEvent.input(name, { target: { value: ' Everyday ' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		expect(setSettings).toHaveBeenCalledWith(5, { dictionaryNames: { '1': 'Everyday' } });
		await fireEvent.input(name, { target: { value: '' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		expect(setSettings).toHaveBeenLastCalledWith(5, { dictionaryNames: { '1': null } });
	});

	it('the two switches write the workspace’s on/off and lookup lists', async () => {
		workspaces({ id: 5, settings: { hiddenDictionaries: [7] } });
		render(DictionaryDetail, { props: { id: 1 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('switch', { name: /Use this dictionary/ }));
		expect(setSettings).toHaveBeenCalledWith(5, { hiddenDictionaries: [7, 1] });
		await fireEvent.click(screen.getByRole('switch', { name: /In the reader and hover lookup/ }));
		expect(setSettings).toHaveBeenLastCalledWith(5, { lookupHiddenDictionaries: [1] });
	});

	it('the position stepper moves it in the order', async () => {
		workspaces({ id: 5 });
		render(DictionaryDetail, { props: { id: 1 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: /^Later/ }));
		expect(setSettings).toHaveBeenCalledWith(5, { dictionaryOrder: [2, 1, 3] });
	});

	it('the workspaces of its language each switch it; one’s own dictionary can be removed', async () => {
		workspaces({ id: 5 }, { id: 6, name: 'Novels' }, { id: 7, language: 'ja' });
		render(DictionaryDetail, { props: { id: 2 }, context: ctx.context });
		const group = await screen.findByRole('group', { name: 'Workspaces' });
		const boxes = within(group).getAllByRole('checkbox');
		expect(boxes).toHaveLength(2);
		await fireEvent.click(boxes[1]);
		await waitFor(() => expect(setSettings).toHaveBeenCalledWith(6, { hiddenDictionaries: [2] }));
		expect(screen.getByRole('button', { name: 'Remove' })).toBeTruthy();
	});

	it('a server dictionary cannot be removed here; an unknown id is not found', async () => {
		workspaces({ id: 5 });
		const { unmount } = render(DictionaryDetail, { props: { id: 1 }, context: ctx.context });
		await screen.findByLabelText('Name');
		expect(screen.queryByRole('button', { name: 'Remove' })).toBeNull();
		unmount();
		render(DictionaryDetail, { props: { id: 99 }, context: ctx.context });
		await waitFor(() => expect(screen.queryByLabelText('Name')).toBeNull());
		expect(await screen.findByRole('link', { name: 'Dictionaries and packs' })).toBeTruthy();
	});
});
