import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));
vi.mock('./loadPlaylist', () => ({
	loadListenItems: vi.fn(),
	prepareListenWord: vi.fn(),
	sayWith: vi.fn()
}));
vi.mock('../cards/listening', () => ({ voiceReady: vi.fn(() => Promise.resolve(true)) }));

import { setUrl } from '#lib/testing/appState.svelte.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { voiceReady } from '../cards/listening';
import { loadListenItems, prepareListenWord, sayWith } from './loadPlaylist';
import ListenView from './ListenView.svelte';

let ctx: TestContext;

beforeEach(() => {
	localStorage.clear();
	ctx = testContext({});
	ctx.session.workspaces.set({
		list: [{ id: 1, language: 'zh', name: 'Chinese', settings: {} } as never],
		current: { id: 1, language: 'zh', name: 'Chinese', settings: {} } as never
	});
	setUrl('/flashcards/listen');
	vi.mocked(loadListenItems).mockResolvedValue([
		{ entryId: 1, written: '猫', due: true },
		{ entryId: 2, written: '狗', due: true }
	]);
	vi.mocked(prepareListenWord).mockImplementation(async (_s, _o, _w, item) => ({
		item,
		written: item.written ?? '',
		word: { text: item.written ?? '', lang: 'zh', clips: [] },
		meaning: { text: item.entryId === 1 ? 'cat' : 'dog', lang: 'en' },
		sentence: null
	}));
	// The voice never ends on its own: the page stays on the first word.
	vi.mocked(sayWith).mockReturnValue(new Promise(() => {}));
});

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('ListenView', () => {
	it('starts with the chosen length and reads the first word', async () => {
		render(ListenView, { context: ctx.context });
		const start = await screen.findByRole('button', { name: 'Listen to 2 words' });
		await fireEvent.click(start);
		expect(await screen.findByText('猫')).toBeTruthy();
		expect(screen.getByText('Word 1 of 2')).toBeTruthy();
		await waitFor(() =>
			expect(sayWith).toHaveBeenCalledWith(
				expect.anything(),
				true,
				expect.objectContaining({ text: '猫', lang: 'zh' })
			)
		);
		// The meaning stays hidden until the answer pause is over.
		expect(screen.queryByText('cat')).toBeNull();
		expect(screen.getByRole('button', { name: 'Pause' })).toBeTruthy();
	});

	it('remembers the choices in this browser', async () => {
		render(ListenView, { context: ctx.context });
		await fireEvent.change(await screen.findByLabelText('Pause to answer'), { target: { value: '8' } });
		await waitFor(() => expect(JSON.parse(localStorage.getItem('qinqin.listen.prefs') ?? '{}').pause).toBe(8));
	});

	it('moves to the next word', async () => {
		render(ListenView, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Listen to 2 words' }));
		await screen.findByText('猫');
		await fireEvent.click(screen.getByRole('button', { name: 'Next word' }));
		expect(await screen.findByText('狗')).toBeTruthy();
		expect(screen.getByText('Word 2 of 2')).toBeTruthy();
	});

	it('says when there is nothing to listen to yet', async () => {
		vi.mocked(loadListenItems).mockResolvedValue([]);
		render(ListenView, { context: ctx.context });
		expect(await screen.findByText(/nothing to listen to yet/)).toBeTruthy();
	});

	it('warns when nothing can read the study language aloud', async () => {
		vi.mocked(voiceReady).mockResolvedValue(false);
		render(ListenView, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Listen to 2 words' }));
		const alert = await screen.findByRole('alert');
		expect(alert.textContent).toMatch(/can read Chinese aloud/);
	});
});
