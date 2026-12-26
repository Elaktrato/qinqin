import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));
vi.mock('./loadPlaylist', () => ({
	loadListenItems: vi.fn(),
	prepareListenWord: vi.fn(),
	sayWith: vi.fn()
}));
vi.mock('../cards/listening', () => ({ voiceReady: vi.fn(() => Promise.resolve(true)) }));
vi.mock('./newWords', () => ({
	addNewWordCard: vi.fn(() => Promise.resolve()),
	loadNewWords: vi.fn(() => Promise.resolve([]))
}));

import { setUrl } from '#lib/testing/appState.svelte.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { voiceReady } from '../cards/listening';
import { loadListenItems, prepareListenWord, sayWith } from './loadPlaylist';
import { addNewWordCard, loadNewWords } from './newWords';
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
	vi.mocked(loadNewWords).mockResolvedValue([]);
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
	vi.useRealTimers();
	cleanup();
	vi.clearAllMocks();
});

const fish = {
	entryId: 3,
	written: '鱼',
	deck: { id: 'd-course-zh', name: 'Chinese', source: 'course' as const }
};

/** runToDone moves the fake clock on until the session says it is done. */
async function runToDone(): Promise<void> {
	for (let i = 0; i < 200 && screen.queryByText(/^Done: you heard/) === null; i++)
		await vi.advanceTimersByTimeAsync(500);
	expect(screen.getByText(/^Done: you heard/)).toBeTruthy();
}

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
		expect(screen.queryByLabelText('New words per session')).toBeNull();
	});

	it('hides the new-word choice when there is no new word', async () => {
		render(ListenView, { context: ctx.context });
		await screen.findByRole('button', { name: 'Listen to 2 words' });
		expect(screen.queryByLabelText('New words per session')).toBeNull();
		expect(screen.queryByTestId('listen-new-note')).toBeNull();
	});

	it('shows the reviewed words while the new words are still read', async () => {
		vi.mocked(loadNewWords).mockReturnValue(new Promise(() => {}));
		render(ListenView, { context: ctx.context });
		expect(await screen.findByRole('button', { name: 'Listen to 2 words' })).toBeTruthy();
	});

	it('introduces a new word and leaves it as a new card once, however often it is heard', async () => {
		vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
		vi.mocked(loadListenItems).mockResolvedValue([]);
		vi.mocked(loadNewWords).mockResolvedValue([fish]);
		vi.mocked(prepareListenWord).mockImplementation(async (_s, _o, _w, item) => ({
			item,
			written: item.written ?? '',
			word: { text: item.written ?? '', lang: 'zh', clips: [] },
			meaning: { text: 'fish', lang: 'en' },
			sentence: null
		}));
		vi.mocked(sayWith).mockResolvedValue(undefined);
		render(ListenView, { context: ctx.context });
		await vi.waitFor(() => expect(screen.getByTestId('listen-new-note')).toBeTruthy());
		await fireEvent.click(screen.getByRole('button', { name: 'Listen to 1 word' }));
		// Introduced, then recalled: two items for one word, played to the end.
		await runToDone();
		expect(addNewWordCard).toHaveBeenCalledTimes(1);
		expect(addNewWordCard).toHaveBeenCalledWith(expect.anything(), 1, fish);
		// Played again: the card is not written a second time.
		await fireEvent.click(screen.getByRole('button', { name: 'Listen again' }));
		await runToDone();
		expect(addNewWordCard).toHaveBeenCalledTimes(1);
	});

	it('says there is nothing to listen to when new words are off and no word was reviewed', async () => {
		localStorage.setItem('qinqin.listen.prefs', JSON.stringify({ newWords: 0 }));
		vi.mocked(loadListenItems).mockResolvedValue([]);
		vi.mocked(loadNewWords).mockResolvedValue([fish]);
		render(ListenView, { context: ctx.context });
		expect(await screen.findByText(/nothing to listen to yet/)).toBeTruthy();
		// The choice that turns them on again stays, the start button does nothing.
		expect(screen.getByLabelText('New words per session')).toBeTruthy();
		expect((screen.getByTestId('listen-start') as HTMLButtonElement).disabled).toBe(true);
	});

	it('warns when nothing can read the study language aloud', async () => {
		vi.mocked(voiceReady).mockResolvedValue(false);
		render(ListenView, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Listen to 2 words' }));
		const alert = await screen.findByRole('alert');
		expect(alert.textContent).toMatch(/can read Chinese aloud/);
	});
});
