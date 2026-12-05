import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

// #322: the Shared with you section (its own tests: LibrarySharing.dom.test.ts).
vi.mock('#lib/api/libraryShare.ts', async (orig) => ({
	...(await orig<typeof import('#lib/api/libraryShare.ts')>()),
	loadSharedBooks: vi.fn(() => Promise.resolve({ withMe: [], mine: [] }))
}));
vi.mock('#lib/api/library.ts', () => ({
	listBooks: vi.fn(),
	listAllBooks: vi.fn(),
	previewImport: vi.fn(),
	importText: vi.fn(),
	deleteBook: vi.fn()
}));

import { listAllBooks, listBooks } from '#lib/api/library.ts';
import { installCatalogue, resetCatalogue } from '#lib/i18n/index.ts';
import ja from '#lib/i18n/messages/ja.json';
import type { Book } from '#lib/api/types.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import Library from './Library.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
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

describe('Library in the lighter look (#106)', () => {
	it('has one primary action (the import); books are hairline rows with secondary actions', async () => {
		render(Library, { context: ctx.context });
		await screen.findByRole('link', { name: 'Book 1' });
		expect(screen.getByRole('heading', { name: 'Add your own text' })).toBeTruthy();
		expect(primaryActions(document.body)).toHaveLength(1);
		expect(screen.getByRole('button', { name: 'Next' }).className).toContain('primary');
		const row = screen.getByRole('link', { name: 'Book 1' }).closest('li') as HTMLElement;
		expect(row.querySelector('.button.secondary')).toBeTruthy();
		// The source reads as words: an epub upload is "Epub".
		expect(row.textContent).toContain('Epub');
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
		expect(p.textContent?.trim()).toBe("This workspace's library is empty. Add your own text above, or import a text from a source.");
	});

	it('joins them without a space after 。 in Japanese', async () => {
		installCatalogue('ja', ja);
		vi.mocked(listBooks).mockResolvedValue([]);
		render(Library, { context: ctx.context });
		const p = await screen.findByText(new RegExp(ja['reader.library.empty']));
		expect(p.textContent?.trim()).toBe(ja['reader.library.empty'] + ja['reader.library.emptyHintImport']);
	});
});
