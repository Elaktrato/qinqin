import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { installCatalogue, resetCatalogue } from '#lib/i18n/index.ts';
import en from '#lib/i18n/messages/en/index.ts';
import preview from '../../../../../../../docs/contracts/anki-import/preview.json';
import result from '../../../../../../../docs/contracts/anki-import/result.json';

vi.mock('#lib/api/ankiImport.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/ankiImport.ts')>()),
	previewAnkiImport: vi.fn(),
	runAnkiImport: vi.fn()
}));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	getStudyData: vi.fn(async () => ({
		decks: [{ id: 'd1', name: 'Mine', createdAt: '2026-01-01T00:00:00Z' }],
		cards: []
	}))
}));

import { previewAnkiImport, runAnkiImport, type AnkiPreview, type AnkiResult } from '#lib/api/ankiImport.ts';
import { ApiError } from '#lib/api/client.ts';
import AnkiImport from './AnkiImport.svelte';

const apkg = preview.examples[0].answer as AnkiPreview;

let ctx: TestContext;

beforeEach(() => {
	installCatalogue('en', en);
	ctx = testContext();
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'zh' } as never });
	vi.mocked(previewAnkiImport).mockReset();
	vi.mocked(runAnkiImport).mockReset();
});

afterEach(() => {
	cleanup();
	resetCatalogue();
});

function choose(name = 'HSK.apkg', size = 10): File {
	const file = new File(['x'.repeat(size)], name);
	const input = document.querySelector('input[type="file"]') as HTMLInputElement;
	Object.defineProperty(input, 'files', { value: [file], configurable: true });
	void fireEvent.change(input);
	return file;
}

describe('the Anki import screen', () => {
	it('reads the chosen file and shows what it found', async () => {
		vi.mocked(previewAnkiImport).mockResolvedValue(apkg);
		render(AnkiImport, { context: ctx.context });
		expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Bring cards from Anki');
		const file = choose();
		await screen.findByText('3 of 4 notes found in your dictionaries');
		expect(previewAnkiImport).toHaveBeenCalledWith(file, { workspaceId: 1, mappings: {}, deck: 'anki' });
		expect(screen.getByText('3 reviews come along')).toBeTruthy();
		expect(screen.getByText('Not found (1)')).toBeTruthy();
		expect(screen.getByText('2 picture and sound files stay in Anki.')).toBeTruthy();
		expect(screen.getAllByText('For example: 学习')).toHaveLength(2);
		expect(screen.getByText('Chinese::HSK 1 · Default')).toBeTruthy();
		// Only the written form of an unmatched note: no reading, whatever the romanisation setting.
		expect(screen.getByText('龘')).toBeTruthy();
		expect((screen.getByRole('button', { name: 'Import 3 words' }) as HTMLButtonElement).disabled).toBe(false);
	});

	it('reads the file again with a changed field and imports with the learner choice', async () => {
		vi.mocked(previewAnkiImport).mockResolvedValue(apkg);
		vi.mocked(runAnkiImport).mockResolvedValue(result.examples[0].answer as AnkiResult);
		const markStale = vi.spyOn(ctx.session.study.cache, 'markStale');
		render(AnkiImport, { context: ctx.context });
		const file = choose();
		await screen.findByText('3 of 4 notes found in your dictionaries');
		const word = screen.getAllByLabelText('Word')[0] as HTMLSelectElement;
		await fireEvent.change(word, { target: { value: '2' } });
		await waitFor(() => expect(previewAnkiImport).toHaveBeenCalledTimes(2));
		expect(vi.mocked(previewAnkiImport).mock.calls[1][1].mappings['1700000000001']).toEqual({
			written: 2,
			reading: 1
		});
		await screen.findByRole('button', { name: 'Import 3 words' });
		await fireEvent.change(screen.getByLabelText('Put the cards into'), { target: { value: 'd1' } });
		await waitFor(() => expect(previewAnkiImport).toHaveBeenCalledTimes(3));
		await fireEvent.click(await screen.findByRole('button', { name: 'Import 3 words' }));
		await screen.findByText('Imported');
		expect(runAnkiImport).toHaveBeenCalledWith(file, expect.objectContaining({ workspaceId: 1, deck: 'd1' }));
		expect(markStale).toHaveBeenCalledWith(1);
		expect(screen.getByRole('status').textContent).toContain('New cards');
		expect(screen.getByRole('link', { name: 'Back to your decks' }).getAttribute('href')).toBe('/flashcards');
	});

	it('names a refusal with the catalogue text and checks the size before sending', async () => {
		vi.mocked(previewAnkiImport).mockRejectedValue(
			new ApiError(422, JSON.stringify({ error: 'anki_import_unreadable', message: 'x' }))
		);
		render(AnkiImport, { context: ctx.context });
		choose();
		expect((await screen.findByRole('alert')).textContent).toBe('This file could not be read as an Anki export.');
		cleanup();
		render(AnkiImport, { context: ctx.context });
		const input = document.querySelector('input[type="file"]') as HTMLInputElement;
		Object.defineProperty(input, 'files', {
			value: [{ name: 'big.apkg', size: 200 * 1024 * 1024 }],
			configurable: true
		});
		await fireEvent.change(input);
		expect((await screen.findByRole('alert')).textContent).toBe(
			'This file is larger than 128 MiB. In Anki, export it without media.'
		);
	});

	it('cannot import when nothing matched', async () => {
		vi.mocked(previewAnkiImport).mockResolvedValue({ ...apkg, counts: { ...apkg.counts, matched: 0 } });
		render(AnkiImport, { context: ctx.context });
		choose();
		await screen.findByText('None of these notes is in your dictionaries. Check which field holds the word.');
		expect((screen.getByRole('button', { name: 'Import 0 words' }) as HTMLButtonElement).disabled).toBe(true);
	});
});
