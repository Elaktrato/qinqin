// Listen first and a graded text's own questions (stories read aloud): BookView with a stand-in speech synthesis.
import { EventLog } from '#lib/events/index.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/navigation', () => ({ goto: vi.fn(async () => undefined) }));
vi.mock('#lib/api/library.ts', () => ({
	getBook: vi.fn(),
	getChapter: vi.fn(),
	listBookmarks: vi.fn(async () => []),
	listHighlights: vi.fn(async () => []),
	setPosition: vi.fn(async () => {}),
	addBookmark: vi.fn(),
	renameBookmark: vi.fn(),
	deleteBookmark: vi.fn(),
	addHighlight: vi.fn(),
	updateHighlight: vi.fn(),
	deleteHighlight: vi.fn(),
	gradedCatalogue: vi.fn(async () => [])
}));
vi.mock('#lib/api/segment.ts', () => ({
	segmentWithReadings: vi.fn(async () => []),
	segmentAt: vi.fn(async () => null),
	segmentBatch: vi.fn()
}));

import { goto } from '$app/navigation';
import { getBook, getChapter, gradedCatalogue } from '#lib/api/library.ts';
import BookView from './BookView.svelte';

class Utterance {
	text: string;
	voice: unknown = null;
	lang = '';
	rate = 1;
	onend: (() => void) | null = null;
	onerror: ((e: { error: string }) => void) | null = null;
	constructor(text: string) {
		this.text = text;
	}
}
let spoken: Utterance[] = [];
function stubSpeech(voices: { lang: string }[]): void {
	spoken = [];
	vi.stubGlobal('SpeechSynthesisUtterance', Utterance);
	vi.stubGlobal('speechSynthesis', {
		speaking: false,
		pending: false,
		getVoices: () => voices,
		speak: (u: Utterance) => spoken.push(u),
		cancel: () => undefined,
		addEventListener: () => undefined,
		removeEventListener: () => undefined
	});
}

class FakeObserver {
	observe() {}
	unobserve() {}
	disconnect() {}
	takeRecords() {
		return [];
	}
}

let ctx: TestContext = testContext();
beforeEach(() => {
	vi.spyOn(EventLog.prototype, 'load').mockImplementation((async () => []) as never);
	vi.spyOn(EventLog.prototype, 'onChange').mockImplementation((() => () => {}) as never);
	vi.spyOn(EventLog.prototype, 'record').mockImplementation((async () => {}) as never);
	ctx = testContext();
	// The server's copy comes back merged, as PUT /api/workspaces/{id} answers.
	let settings: Record<string, Record<string, unknown>> = { readAloud: { rate: 1.25 } };
	const hold = () =>
		ctx.session.workspaces.set({
			list: [{ id: 7, language: 'ja', name: '', settings, updatedAt: '' }],
			current: null
		} as never);
	hold();
	vi.spyOn(ctx.session.workspaces, 'setSettings').mockImplementation(async (_id, patch) => {
		const p = patch as Record<string, Record<string, unknown>>;
		settings = { ...settings, readAloud: { ...settings.readAloud, ...p.readAloud } };
		hold();
		return {} as never;
	});
	vi.stubGlobal('IntersectionObserver', FakeObserver);
	vi.stubGlobal('ResizeObserver', FakeObserver);
	vi.mocked(getBook).mockResolvedValue({
		id: 1,
		workspaceId: 7,
		language: 'ja',
		title: 'T',
		author: '',
		source: 'graded',
		sourceId: 'ja-n5-story',
		sourceUrl: '',
		attribution: '',
		licenseNote: '',
		chapterCount: 2,
		position: '',
		createdAt: ''
	});
	vi.mocked(getChapter).mockResolvedValue({ title: 'One', paragraphs: [[{ text: '一です。二です。' }]] });
	vi.mocked(gradedCatalogue).mockResolvedValue([
		{
			id: 'ja-n5-story',
			language: 'ja',
			glosses: [],
			questions: [
				[
					{
						question: '何ですか。',
						meaning: 'What is it?',
						options: [
							{ text: '一', meaning: 'one' },
							{ text: '三', meaning: 'three' },
							{ text: '五', meaning: 'five' }
						],
						answer: 0
					},
					{
						question: 'いくつですか。',
						meaning: 'How many?',
						options: [
							{ text: '二つ', meaning: 'two' },
							{ text: '四つ', meaning: 'four' },
							{ text: '六つ', meaning: 'six' }
						],
						answer: 0
					}
				],
				[]
			]
		}
	] as never);
	vi.mocked(goto).mockClear();
});
afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});

const live = () => document.querySelector<HTMLElement>('.visually-hidden[aria-live]:last-of-type')?.textContent ?? '';

const cover = () => document.querySelector<HTMLElement>('.chapter-text');

describe('BookView listen first', () => {
	it('reads the chapter from its start with the text hidden, stops at its end and goes to the questions', async () => {
		stubSpeech([{ lang: 'ja-JP' }]);
		render(BookView, { props: { id: 1, chapter: 0 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Listen first (text hidden)' }));
		await waitFor(() => expect(spoken.map((u) => u.text)).toEqual(['一です。']));
		expect(cover()?.classList.contains('hidden-text')).toBe(true);
		expect(cover()?.inert).toBe(true);
		expect(screen.getByText('The text is hidden while you listen.')).toBeTruthy();
		const hide = screen.getByRole('checkbox', { name: 'Hide the text' }) as HTMLInputElement;
		expect(hide.checked).toBe(true);
		spoken[0].onend?.();
		await waitFor(() => expect(spoken).toHaveLength(2));
		spoken[1].onend?.();
		await waitFor(() => expect(live()).toBe('Finished reading the chapter'));
		// No turn to the next chapter: the questions come first, and the text stays hidden.
		expect(goto).not.toHaveBeenCalled();
		const heading = screen.getByRole('heading', { name: 'Questions about this chapter' });
		await waitFor(() => expect(document.activeElement).toBe(heading));
		expect(cover()?.classList.contains('hidden-text')).toBe(true);
		await fireEvent.click(screen.getByRole('button', { name: 'Show the text' }));
		expect(cover()?.classList.contains('hidden-text')).toBe(false);
		expect(cover()?.inert).toBe(false);
		expect(document.activeElement).toBe(screen.getByRole('heading', { name: 'One', level: 2 }));
	});

	it('the bar’s switch hides and shows the text while it reads', async () => {
		stubSpeech([{ lang: 'ja-JP' }]);
		render(BookView, { props: { id: 1, chapter: 0 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Read aloud' }));
		await waitFor(() => expect(spoken).toHaveLength(1));
		expect(cover()?.classList.contains('hidden-text')).toBe(false);
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Hide the text' }));
		expect(cover()?.classList.contains('hidden-text')).toBe(true);
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Hide the text' }));
		expect(cover()?.classList.contains('hidden-text')).toBe(false);
	});

	it('a stopped reading keeps the text hidden but does not move focus to the questions', async () => {
		stubSpeech([{ lang: 'ja-JP' }]);
		render(BookView, { props: { id: 1, chapter: 0 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Listen first (text hidden)' }));
		await waitFor(() => expect(spoken).toHaveLength(1));
		await fireEvent.click(screen.getByRole('button', { name: 'Stop reading aloud' }));
		await waitFor(() => expect(live()).toBe('Stopped reading aloud'));
		expect(document.activeElement).not.toBe(screen.getByRole('heading', { name: 'Questions about this chapter' }));
		expect(cover()?.classList.contains('hidden-text')).toBe(true);
	});

	it('answers the chapter’s questions on the device: right, wrong with the answer, the score and Try again', async () => {
		render(BookView, { props: { id: 1, chapter: 0 }, context: ctx.context });
		await screen.findByRole('heading', { name: 'Questions about this chapter' });
		const answers = screen.getAllByRole('group', { name: 'Answers' });
		await fireEvent.click(within(answers[0]).getByRole('button', { name: '一' }));
		expect(screen.getByText('Right!')).toBeTruthy();
		await fireEvent.click(within(answers[0]).getByRole('button', { name: '三' }));
		expect(within(answers[0]).getByRole('button', { name: '一' }).getAttribute('aria-pressed')).toBe('true');
		expect(screen.queryByText(/of 2 right/)).toBeNull();
		await fireEvent.click(within(answers[1]).getByRole('button', { name: '四つ' }));
		expect(screen.getByText('Not quite: the answer is “二つ”.')).toBeTruthy();
		expect(screen.getByText('1 of 2 right')).toBeTruthy();
		await fireEvent.click(screen.getAllByRole('button', { name: 'Show in English' })[0]);
		expect(screen.getByText('What is it?')).toBeTruthy();
		expect(within(answers[0]).getByText('three')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
		expect(screen.queryByText('Right!')).toBeNull();
		expect(document.activeElement).toBe(screen.getByRole('heading', { name: 'Questions about this chapter' }));
	});

	it('another chapter shows its text again', async () => {
		stubSpeech([{ lang: 'ja-JP' }]);
		const view = render(BookView, { props: { id: 1, chapter: 0 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Listen first (text hidden)' }));
		await waitFor(() => expect(spoken).toHaveLength(1));
		expect(cover()?.classList.contains('hidden-text')).toBe(true);
		await view.rerender({ id: 1, chapter: 1 });
		await waitFor(() => expect(cover()?.classList.contains('hidden-text')).toBe(false));
		expect(screen.queryByText('The text is hidden while you listen.')).toBeNull();
	});

	it('a chapter without questions shows none', async () => {
		render(BookView, { props: { id: 1, chapter: 1 }, context: ctx.context });
		await screen.findByText('一です。二です。');
		await new Promise((r) => setTimeout(r, 0));
		expect(screen.queryByRole('heading', { name: 'Questions about this chapter' })).toBeNull();
	});
});
