// Read aloud in the reader (#232): BookView with a stand-in speech synthesis.
import { EventLog } from '#lib/events/index.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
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
	deleteHighlight: vi.fn()
}));
vi.mock('#lib/api/segment.ts', () => ({
	segmentWithReadings: vi.fn(async () => []),
	segmentAt: vi.fn(async () => null),
	segmentBatch: vi.fn()
}));

import { goto } from '$app/navigation';
import { getBook, getChapter } from '#lib/api/library.ts';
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
		source: '',
		sourceId: '',
		sourceUrl: '',
		attribution: '',
		licenseNote: '',
		chapterCount: 2,
		position: '',
		createdAt: ''
	});
	vi.mocked(getChapter).mockResolvedValue({ title: 'One', paragraphs: [[{ text: '一です。二です。' }]] });
	vi.mocked(goto).mockClear();
});
afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});

const flush = () => new Promise((r) => setTimeout(r, 0));
const live = () => document.querySelector<HTMLElement>('.visually-hidden[aria-live]:last-of-type')?.textContent ?? '';

describe('BookView read aloud', () => {
	it('reads from the paragraph in view at the workspace speed, sentence by sentence, then turns the chapter', async () => {
		stubSpeech([{ lang: 'ja-JP' }]);
		render(BookView, { props: { id: 1, chapter: 0 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Read aloud' }));
		await waitFor(() => expect(spoken.map((u) => u.text)).toEqual(['一です。']));
		expect(spoken[0].rate).toBe(1.25);
		expect(spoken[0].lang).toBe('ja-JP');
		const bar = screen.getByRole('region', { name: 'Read aloud' });
		expect(bar).toBeTruthy();
		expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Pause' }));
		expect(screen.queryByRole('button', { name: 'Read aloud' })).toBeNull();
		await waitFor(() => expect(screen.getByText('Reading aloud')).toBeTruthy());
		spoken[0].onend?.();
		await waitFor(() => expect(spoken.map((u) => u.text)).toEqual(['一です。', '二です。']));
		spoken[1].onend?.();
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/reader/book/1/1'));
		await waitFor(() => expect(screen.getByText('On to the next chapter…', { selector: '.state' })).toBeTruthy());
	});

	it('the speed and shadowing are saved to the workspace one member at a time', async () => {
		stubSpeech([{ lang: 'ja-JP' }]);
		render(BookView, { props: { id: 1, chapter: 0 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Read aloud' }));
		await waitFor(() => expect(spoken).toHaveLength(1));
		await fireEvent.change(screen.getByRole('combobox', { name: 'Speed' }), { target: { value: '0.75' } });
		expect(ctx.session.workspaces.setSettings).toHaveBeenCalledWith(7, { readAloud: { rate: 0.75 } });
		// The sentence starts again at the new speed.
		await waitFor(() =>
			expect(spoken.map((u) => [u.text, u.rate])).toEqual([
				['一です。', 1.25],
				['一です。', 0.75]
			])
		);
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Shadowing' }));
		expect(ctx.session.workspaces.setSettings).toHaveBeenCalledWith(7, { readAloud: { shadowing: true } });
	});

	it('the keys: P pauses and resumes, S stops and gives focus back to Read aloud', async () => {
		stubSpeech([{ lang: 'ja-JP' }]);
		render(BookView, { props: { id: 1, chapter: 0 }, context: ctx.context });
		await screen.findByRole('button', { name: 'Read aloud' });
		await fireEvent.keyDown(document.body, { key: 'p', code: 'KeyP' });
		await waitFor(() => expect(spoken).toHaveLength(1));
		await fireEvent.keyDown(document.body, { key: 'p', code: 'KeyP' });
		await waitFor(() => expect(screen.getByRole('button', { name: 'Resume' })).toBeTruthy());
		await fireEvent.keyDown(document.body, { key: '.', code: 'Period' });
		await fireEvent.keyDown(document.body, { key: 'p', code: 'KeyP' });
		await waitFor(() => expect(spoken.at(-1)?.text).toBe('二です。'));
		(document.activeElement as HTMLElement | null)?.blur();
		await fireEvent.keyDown(document.body, { key: 's', code: 'KeyS' });
		await waitFor(() => expect(screen.queryByRole('region', { name: 'Read aloud' })).toBeNull());
		await waitFor(() => expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Read aloud' })));
		expect(screen.getByText('Stopped reading aloud')).toBeTruthy();
	});

	it('the page going out of sight pauses', async () => {
		stubSpeech([{ lang: 'ja-JP' }]);
		render(BookView, { props: { id: 1, chapter: 0 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Read aloud' }));
		await waitFor(() => expect(spoken).toHaveLength(1));
		const visibility = vi.spyOn(document, 'visibilityState', 'get').mockReturnValue('hidden');
		document.dispatchEvent(new Event('visibilitychange'));
		await flush();
		visibility.mockRestore();
		await waitFor(() => expect(screen.getByRole('button', { name: 'Resume' })).toBeTruthy());
	});

	it('without a voice for the language the bar says so and takes focus', async () => {
		stubSpeech([{ lang: 'en-US' }]);
		render(BookView, { props: { id: 1, chapter: 0 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Read aloud' }));
		await waitFor(() =>
			expect(screen.getAllByText(/There’s no Japanese voice on this device/).length).toBeGreaterThan(0)
		);
		expect(spoken).toEqual([]);
		await waitFor(() => expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Try again' })));
		expect(live()).toMatch(/no Japanese voice/);
	});
});
