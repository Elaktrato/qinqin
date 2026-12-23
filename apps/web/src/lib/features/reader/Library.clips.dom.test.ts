import 'fake-indexeddb/auto';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

// The clips of a video text's lines (#554 stage 3) are kept on this device only: removing the text from this device's
// library removes them; the other texts' clips stay.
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
import type { Book } from '#lib/api/types.ts';
import Library from './Library.svelte';
import { lineClipStore } from './video/lineClips';

let ctx: TestContext = testContext();

const book = (id: number): Book => ({
	id,
	workspaceId: 1,
	language: 'zh',
	title: `Episode ${id}`,
	author: '',
	source: 'video',
	sourceId: `v-${id}`,
	sourceUrl: '',
	attribution: '',
	licenseNote: '',
	chapterCount: 1,
	position: '',
	createdAt: '2026-01-01T00:00:00Z',
	video: { name: `ep${id}.webm`, durationMs: 8000 }
});

beforeEach(() => {
	ctx = testContext();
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

describe('a video text removed from the library (#554 stage 3)', () => {
	it('takes the clips of its lines kept on this device with it', async () => {
		const clips = lineClipStore({ indexedDB: indexedDB, user: 1 });
		const clip = new Blob([new Uint8Array(8)], { type: 'audio/webm' });
		await clips.put({ bookId: 1, chapter: 0, paragraph: 0 }, clip, new Date());
		await clips.put({ bookId: 2, chapter: 0, paragraph: 0 }, clip, new Date());
		vi.mocked(deleteBook).mockResolvedValue(undefined as never);
		render(Library, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'More actions for Episode 1' }));
		await fireEvent.click(await screen.findByRole('menuitem', { name: 'Delete' }));
		const sheet = await screen.findByRole('dialog', { name: 'Delete this book?' });
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Yes, delete' }));
		await waitFor(() => expect(deleteBook).toHaveBeenCalledWith(1));
		await waitFor(async () => expect(await clips.has({ bookId: 1, chapter: 0, paragraph: 0 })).toBe(false));
		expect(await clips.has({ bookId: 2, chapter: 0, paragraph: 0 })).toBe(true);
	});
});
