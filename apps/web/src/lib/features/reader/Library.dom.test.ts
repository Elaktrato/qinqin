import { setAi, testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

// #322: the Shared with you section (its own tests: LibrarySharing.dom.test.ts).
vi.mock('#lib/api/libraryShare.ts', async (orig) => ({
	...(await orig<typeof import('#lib/api/libraryShare.ts')>()),
	loadSharedBooks: vi.fn(() => Promise.resolve({ withMe: [], mine: [] }))
}));
vi.mock('#lib/api/library.ts', () => ({
	listSources: vi.fn(() => Promise.resolve([{ id: 'graded', name: 'Graded readers', languages: ['ja', 'zh'] }])),
	listBooks: vi.fn(),
	listAllBooks: vi.fn(),
	previewImport: vi.fn(),
	importText: vi.fn(),
	deleteBook: vi.fn()
}));

import { deleteBook, listAllBooks, listBooks } from '#lib/api/library.ts';
import { installCatalogue, resetCatalogue } from '#lib/i18n/index.ts';
import ja from '#lib/i18n/messages/ja/index.ts';
import type { Book } from '#lib/api/types.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import Library from './Library.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
	setAi(ctx.session);
});

const book = (id: number): Book => ({
	id,
	workspaceId: 1,
	language: 'zh',
	title: `Book ${id}`,
	author: 'Author',
	source: 'upload',
	sourceId: `u-${id}`,
	sourceUrl: '',
	attribution: '',
	licenseNote: '',
	chapterCount: 3,
	position: '',
	createdAt: '2026-01-01T00:00:00Z'
});

beforeEach(() => {
	ctx.session.workspaces.set({
		list: [{ id: 1, language: 'zh', name: 'Chinese' } as never],
		current: { id: 1, language: 'zh', name: 'Chinese' } as never
	});
	vi.mocked(listBooks).mockResolvedValue([book(1), book(2)]);
	vi.mocked(listAllBooks).mockResolvedValue([]);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('the Read place (#362)', () => {
	const journal = (enabled: boolean) =>
		ctx.session.features.set({ list: [{ id: 'journal', enabled, updatedAt: null }], status: 'ready' } as never);

	it('opens with the place tiles: Library, Graded, News, Journal and Add text', async () => {
		journal(true);
		render(Library, { context: ctx.context });
		const places = await screen.findByRole('navigation', { name: 'Places to read' });
		const href = (name: string) => within(places).getByRole('link', { name }).getAttribute('href');
		// Beside Graded, Libraries opens the books, so no two tiles lead to one tab.
		expect(href('Libraries')).toBe('/reader/sources?source=books');
		expect(href('Graded')).toBe('/reader/sources?source=graded');
		expect(href('News')).toBe('/reader/feeds');
		expect(href('Journal')).toBe('/journal');
		expect(href('Add text')).toBe('/reader/import');
	});

	it('leaves the Graded tile out in a language without graded readers', async () => {
		ctx.session.workspaces.set({
			list: [{ id: 1, language: 'de', name: 'German' } as never],
			current: { id: 1, language: 'de', name: 'German' } as never
		});
		render(Library, { context: ctx.context });
		const places = await screen.findByRole('navigation', { name: 'Places to read' });
		await waitFor(() => expect(within(places).queryByRole('link', { name: 'Graded' })).toBeNull());
		expect(within(places).getByRole('link', { name: 'Libraries' })).toBeTruthy();
	});

	it('leaves the Journal tile out while the journal is switched off', async () => {
		journal(false);
		render(Library, { context: ctx.context });
		const places = await screen.findByRole('navigation', { name: 'Places to read' });
		expect(within(places).queryByRole('link', { name: 'Journal' })).toBeNull();
		expect(within(places).getAllByRole('link')).toHaveLength(5);
	});

	it('leaves the Story tile out without an AI key', async () => {
		journal(true);
		render(Library, { context: ctx.context });
		const places = await screen.findByRole('navigation', { name: 'Places to read' });
		expect(within(places).getByRole('link', { name: 'Story' }).getAttribute('href')).toBe('/reader/story');
		setAi(ctx.session, false);
		await waitFor(() => expect(within(places).queryByRole('link', { name: 'Story' })).toBeNull());
	});

	it('lists the books under Continue as rows with the chapter reached; no primary on the place', async () => {
		vi.mocked(listBooks).mockResolvedValue([{ ...book(1), position: '1:0' }, book(2)]);
		render(Library, { context: ctx.context });
		const row = await screen.findByRole('link', { name: /^Book 1/ });
		expect(screen.getByRole('heading', { name: 'Continue' })).toBeTruthy();
		expect(row.textContent).toContain('Chapter 2 of 3 · Author');
		expect(row.getAttribute('href')).toBe('/reader/book/1/1');
		expect(screen.getByRole('link', { name: /^Book 2/ }).textContent).toContain('Chapter 1 of 3');
		expect(primaryActions(document.body)).toHaveLength(0);
		// The import moved to its own page (/reader/import).
		expect(screen.queryByRole('button', { name: 'Next' })).toBeNull();
	});

	it("a book's menu deletes it after the confirm sheet", async () => {
		vi.mocked(deleteBook).mockResolvedValue(undefined as never);
		render(Library, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'More actions for Book 1' }));
		await fireEvent.click(await screen.findByRole('menuitem', { name: 'Delete' }));
		const sheet = await screen.findByRole('dialog', { name: 'Delete this book?' });
		expect(deleteBook).not.toHaveBeenCalled();
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Yes, delete' }));
		await waitFor(() => expect(deleteBook).toHaveBeenCalledWith(1));
		expect(await screen.findByText('Deleted "Book 1".')).toBeTruthy();
		expect(screen.queryByRole('link', { name: /^Book 1/ })).toBeNull();
	});
});

describe('Library opened again (#290)', () => {
	function deferred<T>() {
		let resolve!: (v: T) => void;
		let reject!: (e: unknown) => void;
		const promise = new Promise<T>((res, rej) => {
			resolve = res;
			reject = rej;
		});
		return { promise, resolve, reject };
	}

	it('shows the last books at once, with no loading line, and refreshes them behind', async () => {
		const first = render(Library, { context: ctx.context });
		await screen.findByText('Book 2');
		first.unmount();
		const later = deferred<Book[]>();
		vi.mocked(listBooks).mockReturnValueOnce(later.promise);
		render(Library, { context: ctx.context });
		expect(screen.getByText('Book 2')).toBeTruthy();
		expect(screen.queryByText('Loading your library…')).toBeNull();
		later.resolve([book(1), book(2), book(3)]);
		expect(await screen.findByText('Book 3')).toBeTruthy();
	});

	it('a failed refresh keeps the books with a quiet notice', async () => {
		const first = render(Library, { context: ctx.context });
		await screen.findByText('Book 2');
		first.unmount();
		vi.mocked(listBooks).mockRejectedValueOnce(new TypeError('offline'));
		render(Library, { context: ctx.context });
		expect(await screen.findByText(/Could not refresh/)).toBeTruthy();
		expect(screen.getByText('Book 2')).toBeTruthy();
		expect(screen.queryByRole('alert')).toBeNull();
	});
});

describe('the empty library (#69 follow-up)', () => {
	afterEach(() => resetCatalogue());

	it('joins "empty" and the import hint with a space in English', async () => {
		vi.mocked(listBooks).mockResolvedValue([]);
		render(Library, { context: ctx.context });
		const p = await screen.findByText(/library is empty/);
		expect(p.textContent?.trim()).toBe(
			"This workspace's library is empty. Add your own text, or take one from the free libraries."
		);
	});

	it('joins them without a space after 。 in Japanese', async () => {
		installCatalogue('ja', ja);
		vi.mocked(listBooks).mockResolvedValue([]);
		render(Library, { context: ctx.context });
		const p = await screen.findByText(new RegExp(ja['reader.library.empty']));
		expect(p.textContent?.trim()).toBe(ja['reader.library.empty'] + ja['reader.library.emptyHintAdd']);
	});
});
