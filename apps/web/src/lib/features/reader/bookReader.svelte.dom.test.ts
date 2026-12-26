// The book reader's controller (#418) without BookView: built inside an effect root with a test context, as the
// view builds it during its init. BookView's own DOM tests cover the screen; these cover the controller's loads,
// their failures, the rail, bookmarks and its cleanup.
import { flushSync, tick } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { EventLog } from '#lib/events/index.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import type { Book } from '#lib/api/types.ts';

vi.mock('$app/navigation', () => ({ goto: vi.fn(async () => {}) }));
vi.mock('#lib/api/library.ts', async (orig) => ({
	HighlightOverlapError: (await orig<typeof import('#lib/api/library.ts')>()).HighlightOverlapError,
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
vi.mock('#lib/api/segment.ts', async (orig) => ({
	windowAt: (await orig<typeof import('#lib/api/segment.ts')>()).windowAt,
	segmentWithReadings: vi.fn(async () => []),
	segmentAt: vi.fn(async () => null),
	segmentBatch: vi.fn()
}));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn(async () => ({ decks: [], cards: [], reviews: [], merged: 0 }))
}));
vi.mock('#lib/studycore/currentContext.ts', () => ({ contextForData: () => ({ clock: {} }) }));
vi.mock('#lib/studycore/scheduler.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/scheduler.ts')>()),
	scheduleIndex: vi.fn(() => new Map())
}));
vi.mock('#lib/api/lookup.ts', async (orig) => ({
	...(await orig<typeof import('#lib/api/lookup.ts')>()),
	lookupAt: vi.fn()
}));

import { goto } from '$app/navigation';
import {
	addBookmark,
	addHighlight,
	getBook,
	getChapter,
	listBookmarks,
	listHighlights,
	setPosition
} from '#lib/api/library.ts';
import { lookupAt } from '#lib/api/lookup.ts';
import type { LookupResult } from '#lib/api/types.ts';
import { BookReader } from './bookReader.svelte';
import { bookHref } from './route';

const book = (over: Partial<Book> = {}): Book => ({
	id: 1,
	workspaceId: 7,
	language: 'zh',
	title: 'T',
	author: '',
	source: '',
	sourceId: '',
	sourceUrl: '',
	attribution: '',
	licenseNote: '',
	chapterCount: 2,
	position: '',
	createdAt: '',
	...over
});

class FakeObserver {
	observe() {}
	unobserve() {}
	disconnect() {}
	takeRecords() {
		return [];
	}
}

let ctx: TestContext;
const roots: (() => void)[] = [];

beforeEach(() => {
	vi.spyOn(EventLog.prototype, 'load').mockImplementation((async () => []) as never);
	vi.spyOn(EventLog.prototype, 'onChange').mockImplementation((() => () => {}) as never);
	vi.spyOn(EventLog.prototype, 'record').mockImplementation((async () => {}) as never);
	vi.stubGlobal('IntersectionObserver', FakeObserver);
	ctx = testContext();
	ctx.session.workspaces.set({
		list: [
			{
				id: 7,
				language: 'zh',
				name: '',
				settings: { reader: { readings: 'never', highlightWords: false } },
				updatedAt: ''
			}
		],
		current: null
	} as never);
	vi.mocked(getBook).mockReset().mockResolvedValue(book());
	vi.mocked(getChapter)
		.mockReset()
		.mockImplementation(async (_id, n) => ({ title: `Ch ${n}`, paragraphs: [[{ text: '你好世界' }]] }));
	vi.mocked(listBookmarks).mockClear();
	vi.mocked(listHighlights).mockClear();
	vi.mocked(setPosition).mockClear();
	vi.mocked(addBookmark).mockReset();
	vi.mocked(goto).mockClear();
});

afterEach(() => {
	while (roots.length) roots.pop()!();
	vi.unstubAllGlobals();
});

function open(id = 1, chapter = 0) {
	const props = $state({ id, chapter });
	let reader!: BookReader;
	const destroy = $effect.root(() => {
		reader = new BookReader({
			session: ctx.session,
			app: ctx.app,
			shortcuts: ctx.app.shortcuts,
			id: () => props.id,
			chapter: () => props.chapter,
			at: () => null
		});
	});
	roots.push(destroy);
	flushSync();
	return { reader, props, destroy };
}

async function settle(): Promise<void> {
	for (let i = 0; i < 5; i++) {
		await tick();
		await Promise.resolve();
	}
	flushSync();
}

describe('BookReader loads', () => {
	it('loads the book and its chapter, in the book workspace, and starts tracking', async () => {
		const { reader } = open();
		expect(reader.book).toBeNull();
		await settle();
		expect(getBook).toHaveBeenCalledWith(1);
		expect(getChapter).toHaveBeenCalledWith(1, 0);
		expect(reader.book?.title).toBe('T');
		expect(reader.content?.n).toBe(0);
		expect(reader.paragraphs).toHaveLength(1);
		expect(reader.chapterCount).toBe(2);
		expect(reader.studyWorkspaceId).toBe(7);
		expect(reader.textLang).toMatch(/^zh/);
		// No saved position: nothing to restore, positions are saved from the start.
		expect(reader.tracking).toBe(true);
		expect(reader.chapterTitles).toEqual({ 0: 'Ch 0' });
	});

	it('another chapter loads the chapter only; the book and its bookmarks stay', async () => {
		const { reader, props } = open();
		await settle();
		props.chapter = 1;
		flushSync();
		await settle();
		expect(getBook).toHaveBeenCalledTimes(1);
		expect(listBookmarks).toHaveBeenCalledTimes(1);
		expect(getChapter).toHaveBeenLastCalledWith(1, 1);
		expect(reader.content?.n).toBe(1);
		expect(reader.chapterTitles).toEqual({ 0: 'Ch 0', 1: 'Ch 1' });
	});

	it('a failed book load shows its error, and the retry loads it', async () => {
		vi.mocked(getBook).mockRejectedValueOnce(new Error('down'));
		const { reader } = open();
		await settle();
		expect(reader.book).toBeNull();
		expect(reader.bookError).not.toBe('');
		await reader.loadBook(1);
		expect(reader.bookError).toBe('');
		expect(reader.book?.id).toBe(1);
	});

	it('a failed chapter load shows its error, and the retry loads it', async () => {
		vi.mocked(getChapter).mockRejectedValueOnce(new Error('down'));
		const { reader } = open();
		await settle();
		expect(reader.content).toBeNull();
		expect(reader.chapterError).not.toBe('');
		await reader.loadChapter(1, 0);
		expect(reader.chapterError).toBe('');
		expect(reader.content?.n).toBe(0);
	});

	it('a saved position in another chapter goes there, and restores once it landed', async () => {
		vi.mocked(getBook).mockResolvedValue(book({ position: '1:0' }));
		let route: { chapter: number } | null = null;
		// The navigation lands on the other chapter (the route's props follow).
		vi.mocked(goto).mockImplementationOnce(async () => {
			route!.chapter = 1;
		});
		const { reader, props } = open();
		route = props;
		await settle();
		expect(goto).toHaveBeenCalledWith(bookHref(1, 1), { replace: true, reset: false });
		await settle();
		expect(reader.content?.n).toBe(1);
		expect(reader.restoreTo).toBeNull();
		expect(reader.tracking).toBe(true);
	});

	it('a restore jump the reader has meanwhile left is dropped, and tracking starts', async () => {
		vi.mocked(getBook).mockResolvedValue(book({ position: '1:0' }));
		const { reader } = open();
		await settle();
		expect(goto).toHaveBeenCalledTimes(1);
		expect(reader.restoreTo).toBeNull();
		expect(reader.content?.n).toBe(0);
		expect(reader.tracking).toBe(true);
	});
});

describe('BookReader rail', () => {
	it('a wide window toggles the remembered rail; a narrow one the sheet, closed again when wide', async () => {
		const { reader } = open();
		await settle();
		vi.stubGlobal('innerWidth', 1400);
		window.dispatchEvent(new Event('resize'));
		flushSync();
		expect(reader.rail.mode).toBe('column');
		reader.rail.toggleRail(false);
		expect(reader.rail.railState.open).toBe(false);
		expect(reader.rail.railOpen).toBe(false);
		reader.rail.toggleRail(true);
		expect(reader.rail.railOpen).toBe(true);

		vi.stubGlobal('innerWidth', 500);
		window.dispatchEvent(new Event('resize'));
		flushSync();
		expect(reader.rail.mode).toBe('sheet');
		expect(reader.rail.railOpen).toBe(false);
		reader.rail.toggleRail(true);
		expect(reader.rail.drawerOpen).toBe(true);
		reader.rail.closeSheet();
		expect(reader.rail.drawerOpen).toBe(false);
		reader.rail.toggleRail(true);

		vi.stubGlobal('innerWidth', 1400);
		window.dispatchEvent(new Event('resize'));
		flushSync();
		expect(reader.rail.drawerOpen).toBe(false);
	});

	it('the Words tab, shown, asks for the matches and the known index', async () => {
		const { reader } = open();
		await settle();
		expect(reader.wantsMatches).toBe(false);
		vi.stubGlobal('innerWidth', 1400);
		window.dispatchEvent(new Event('resize'));
		reader.rail.toggleRail(true);
		reader.rail.selectTab('words');
		flushSync();
		expect(reader.activeTab).toBe('words');
		expect(reader.rail.wordsPanelOpen).toBe(true);
		expect(reader.wantsMatches).toBe(true);
		expect(reader.wantsIndex).toBe(true);
		await settle();
		expect(reader.indexState).toBe('ready');
	});
});

describe('BookReader bookmarks', () => {
	it('toggles the bookmark of the paragraph at the top of the screen', async () => {
		vi.mocked(addBookmark).mockResolvedValue({
			id: 5,
			bookId: 1,
			position: '0:0',
			label: '你好世界',
			createdAt: ''
		} as never);
		const { reader } = open();
		await settle();
		expect(reader.here).toBeNull();
		reader.toggleBookmark();
		expect(addBookmark).not.toHaveBeenCalled();
		reader.topParagraph = 0;
		flushSync();
		expect(reader.herePosition).toBe('0:0');
		expect(reader.canToggle).toBe(true);
		reader.toggleBookmark();
		await settle();
		expect(addBookmark).toHaveBeenCalledWith(1, '0:0', '你好世界');
		expect(reader.hereBookmark?.id).toBe(5);
		expect(reader.marked.has(0)).toBe(true);
	});

	it('a bookmark jump to the open chapter scrolls there and keeps tracking', async () => {
		const { reader } = open();
		await settle();
		reader.jumpToBookmark({ id: 1, bookId: 1, position: '0:0', label: '', createdAt: '' } as never);
		expect(reader.restoreTo).toEqual({ chapter: 0, paragraph: 0 });
		await settle();
		expect(reader.restoreTo).toBeNull();
		expect(reader.tracking).toBe(true);
	});

	it('a bookmark the book does not have says so', async () => {
		const { reader } = open();
		await settle();
		reader.jumpToBookmark({ id: 1, bookId: 1, position: '9:0', label: '', createdAt: '' } as never);
		expect(reader.bookmarks.error).not.toBe('');
	});
});

describe('BookReader lookup offline (#455)', () => {
	const marked = {
		entryId: 5,
		term: '你好',
		matched: '你好',
		start: 0,
		end: 2,
		offline: true
	} as unknown as LookupResult;

	it('asks the kept dictionaries for the person signed in when the server cannot be reached', async () => {
		vi.mocked(lookupAt).mockReset().mockRejectedValue(new TypeError('Failed to fetch'));
		const device = vi.spyOn(ctx.session.offlineDictionaries, 'lookup').mockResolvedValue([marked]);
		const { reader } = open();
		await settle();
		expect(await reader.lookup.find('zh', '你好世界', 0)).toEqual([marked]);
		expect(device).toHaveBeenCalledWith('zh', '你好世界', 0, undefined, ctx.session.user);
	});

	it("keeps the server's answer and its other errors", async () => {
		const device = vi.spyOn(ctx.session.offlineDictionaries, 'lookup').mockResolvedValue([marked]);
		const { reader } = open();
		await settle();
		vi.mocked(lookupAt).mockReset().mockResolvedValue([]);
		expect(await reader.lookup.find('zh', '世界', 0)).toEqual([]);
		vi.mocked(lookupAt)
			.mockReset()
			.mockRejectedValue(Object.assign(new Error('nope'), { status: 400 }));
		await expect(reader.lookup.find('zh', '你', 0)).rejects.toThrow('nope');
		expect(device).not.toHaveBeenCalled();
	});
});

describe('BookReader cleanup', () => {
	it('a book load still in flight when the view goes is dropped', async () => {
		let resolve!: (b: Book) => void;
		vi.mocked(getBook).mockImplementationOnce(() => new Promise<Book>((r) => (resolve = r)));
		const { reader, destroy } = open();
		destroy();
		roots.length = 0;
		resolve(book());
		await settle();
		expect(reader.book).toBeNull();
	});

	it('the reader keys stop with the view', async () => {
		vi.mocked(addBookmark).mockResolvedValue({
			id: 5,
			bookId: 1,
			position: '0:0',
			label: '你好世界',
			createdAt: ''
		} as never);
		const { reader, destroy } = open();
		await settle();
		reader.topParagraph = 0;
		flushSync();
		window.dispatchEvent(new KeyboardEvent('keydown', { key: 'b' }));
		await settle();
		expect(addBookmark).toHaveBeenCalledTimes(1);
		destroy();
		roots.length = 0;
		window.dispatchEvent(new KeyboardEvent('keydown', { key: 'b' }));
		await settle();
		expect(addBookmark).toHaveBeenCalledTimes(1);
	});
});

describe('BookReader highlightSelection answers whether it highlighted (the selection bar closes on true)', () => {
	const span = (start: number, end: number) => ({ p: 0, start, end, clamped: false });

	it('nothing selected, or too long: false, with the notice', async () => {
		vi.mocked(getChapter).mockImplementation(async (_id, n) => ({
			title: `Ch ${n}`,
			paragraphs: [[{ text: '你'.repeat(600) }]]
		}));
		const { reader } = open();
		await settle();
		expect(await reader.marks.highlightSelection(null, 'yellow', false)).toBe(false);
		expect(reader.marks.notice).not.toBe('');
		expect(await reader.marks.highlightSelection(span(0, 550), 'yellow', false)).toBe(false);
		expect(reader.marks.notice).not.toBe('');
	});

	it('a highlight saved: true; one the server refused: false', async () => {
		vi.mocked(addHighlight)
			.mockReset()
			.mockImplementationOnce(async (bookId, body) => ({
				id: 9,
				bookId,
				...body,
				note: '',
				createdAt: '',
				updatedAt: ''
			}))
			.mockRejectedValueOnce(new Error('down'));
		const { reader } = open();
		await settle();
		expect(await reader.marks.highlightSelection(span(0, 2), 'yellow', false)).toBe(true);
		expect(await reader.marks.highlightSelection(span(2, 4), 'green', false)).toBe(false);
	});
});
