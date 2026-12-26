import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));
vi.mock('$app/navigation', () => ({ goto: vi.fn(() => Promise.resolve()) }));
vi.mock('#lib/api/ai.ts', () => ({ getAiStatus: vi.fn() }));
vi.mock('#lib/api/story.ts', () => ({ writeStory: vi.fn() }));
vi.mock('#lib/features/journal/store.ts', () => ({ getJournalSettings: vi.fn() }));
vi.mock('./loadWords', () => ({ loadStoryWords: vi.fn() }));

import { goto } from '$app/navigation';
import { getAiStatus } from '#lib/api/ai.ts';
import { ApiError } from '#lib/api/client.ts';
import { writeStory } from '#lib/api/story.ts';
import { getJournalSettings } from '#lib/features/journal/store.ts';
import { setUrl } from '#lib/testing/appState.svelte.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { loadStoryWords } from './loadWords';
import StoryView from './StoryView.svelte';

let ctx: TestContext;

beforeEach(() => {
	ctx = testContext({});
	ctx.session.workspaces.set({
		list: [{ id: 1, language: 'zh', name: 'Chinese', settings: {} } as never],
		current: { id: 1, language: 'zh', name: 'Chinese', settings: {} } as never
	});
	setUrl('/reader/story');
	vi.mocked(getAiStatus).mockResolvedValue({ available: true } as never);
	vi.mocked(getJournalSettings).mockResolvedValue({ explanationLanguage: 'de' } as never);
	vi.mocked(loadStoryWords).mockResolvedValue([
		{ written: '学校' },
		{ written: '行', reading: 'háng' },
		{ written: '朋友' }
	]);
	vi.mocked(writeStory).mockResolvedValue({ book: { id: 42 } } as never);
});

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('StoryView', () => {
	it('lists the due words ticked and writes the story with the ones left ticked', async () => {
		render(StoryView, { context: ctx.context });
		const school = await screen.findByRole('checkbox', { name: /学校/ });
		expect((school as HTMLInputElement).checked).toBe(true);
		expect(screen.getByRole('checkbox', { name: /行.*háng/ })).toBeTruthy();
		await fireEvent.click(screen.getByRole('checkbox', { name: /朋友/ }));
		await fireEvent.input(screen.getByLabelText('Topic (optional)'), { target: { value: ' rain ' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Write the story' }));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/reader/book/42/0'));
		expect(writeStory).toHaveBeenCalledWith({
			workspaceId: 1,
			level: 'beginner',
			words: [{ written: '学校' }, { written: '行', reading: 'háng' }],
			topic: ' rain ',
			explanationLanguage: 'de'
		});
	});

	it('needs two words ticked', async () => {
		render(StoryView, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('checkbox', { name: /学校/ }));
		await fireEvent.click(screen.getByRole('checkbox', { name: /朋友/ }));
		expect(screen.getByText('Pick at least 2 words.')).toBeTruthy();
		expect((screen.getByRole('button', { name: 'Write the story' }) as HTMLButtonElement).disabled).toBe(true);
	});

	it('says when there are too few reviewed words', async () => {
		vi.mocked(loadStoryWords).mockResolvedValue([{ written: '学校' }]);
		render(StoryView, { context: ctx.context });
		expect(await screen.findByText(/needs at least 2 words you have reviewed/)).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Write the story' })).toBeNull();
	});

	it('goes back to the library without a usable key, with no hint or link to the settings', async () => {
		vi.mocked(getAiStatus).mockResolvedValue({ available: false } as never);
		render(StoryView, { context: ctx.context });
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/reader', { replaceState: true }));
		expect(screen.queryByRole('link', { name: /AI/ })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Write the story' })).toBeNull();
	});

	it('does not open the story once the page is gone', async () => {
		let finish: (v: never) => void = () => {};
		vi.mocked(writeStory).mockReturnValue(new Promise((resolve) => (finish = resolve)));
		const { unmount } = render(StoryView, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Write the story' }));
		unmount();
		finish({ book: { id: 7 } } as never);
		await Promise.resolve();
		await Promise.resolve();
		expect(goto).not.toHaveBeenCalled();
	});

	it('shows a failed write and stays', async () => {
		vi.mocked(writeStory).mockRejectedValue(
			new ApiError(422, JSON.stringify({ error: 'bad_reply', message: 'x' }))
		);
		render(StoryView, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Write the story' }));
		expect(await screen.findByRole('alert')).toBeTruthy();
		expect(goto).not.toHaveBeenCalled();
	});
});
