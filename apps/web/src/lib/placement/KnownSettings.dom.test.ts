import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { testContext, type TestContext } from '#lib/testing/context.ts';

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('#lib/api/schemes.ts', () => ({ getSchemes: vi.fn(), getSchemeEntries: vi.fn() }));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	getStudyData: vi.fn()
}));
vi.mock('#lib/studycore/commands/keyed.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/commands/keyed.ts')>()),
	setKnownMarks: vi.fn(() => Promise.resolve())
}));

import { goto } from '$app/navigation';
import { getSchemeEntries, getSchemes } from '#lib/api/schemes.ts';
import { setKnownMarks } from '#lib/studycore/commands/keyed.ts';
import { getStudyData } from '#lib/studycore/data.ts';
import type { StudyData } from '#lib/studycore/types.ts';
import KnownSettings from './KnownSettings.svelte';

const word = (id: number) => ({
	id,
	language: 'zh',
	kind: 'word',
	written: `字${id}`,
	readings: [],
	attrs: {},
	radicalId: null
});
const LEVELS: Record<string, number[]> = { 'HSK 1': [1, 2, 3], 'HSK 2': [4, 5], 'HSK 3': [6, 7, 8] };

let ctx: TestContext;
beforeEach(() => {
	vi.clearAllMocks();
	ctx = testContext();
	ctx.session.workspaces.set({
		list: [{ id: 1, language: 'zh', name: 'zh' } as never],
		current: { id: 1, language: 'zh', name: 'zh' } as never
	});
	vi.mocked(getSchemes).mockResolvedValue([
		{
			id: 9,
			name: 'HSK',
			unit: 'word',
			language: 'zh',
			packId: 'hsk-words',
			levels: [
				{ id: 1, ord: 1, name: 'HSK 1' },
				{ id: 2, ord: 2, name: 'HSK 2' },
				{ id: 3, ord: 3, name: 'HSK 3' }
			]
		}
	]);
	vi.mocked(getSchemeEntries).mockImplementation(async (_id, level) => (LEVELS[level ?? ''] ?? []).map(word));
});
afterEach(() => cleanup());

function study(data: Partial<StudyData> = {}): void {
	vi.mocked(getStudyData).mockResolvedValue({ decks: [], cards: [], ...data });
}

describe('KnownSettings', () => {
	it('previews the new entries of a range, asks to confirm and writes one batch', async () => {
		study({ known: [1] });
		render(KnownSettings, { context: ctx.context });
		// Default range: up to the second level = 5 entries, 1 already marked.
		await screen.findByText('4 new entries would be marked as known.');
		await fireEvent.click(screen.getByTestId('known-mark'));
		expect(screen.getByText(/Mark 4 entries as known\?/)).toBeTruthy();
		expect(setKnownMarks).not.toHaveBeenCalled();
		await fireEvent.click(screen.getByTestId('known-confirm'));
		await waitFor(() => expect(setKnownMarks).toHaveBeenCalledTimes(1));
		const [, ws, ids, on, opts] = vi.mocked(setKnownMarks).mock.calls[0] as unknown as [
			unknown,
			number,
			number[],
			boolean,
			{ batch: { id: string; source: string; scope: string } }
		];
		expect(ws).toBe(1);
		expect(ids).toEqual([2, 3, 4, 5]);
		expect(on).toBe(true);
		expect(opts.batch).toMatchObject({ source: 'range', scope: 'HSK · HSK 2' });
		expect(opts.batch.id).toMatch(/^[0-9A-HJKMNP-TV-Z]{26}$/);
		await screen.findByText('4 entries marked as known.');
	});

	it('cancelling the confirmation writes nothing', async () => {
		study();
		render(KnownSettings, { context: ctx.context });
		await screen.findByText('5 new entries would be marked as known.');
		await fireEvent.click(screen.getByTestId('known-mark'));
		await fireEvent.click(screen.getByRole('button', { name: 'Cancel' }));
		expect(setKnownMarks).not.toHaveBeenCalled();
		expect(screen.getByTestId('known-mark')).toBeTruthy();
	});

	it('lists declarations and undoes exactly their entries', async () => {
		study({
			known: [4, 5, 20],
			knownDeclared: [
				{
					entryId: 4,
					createdAt: '2026-11-26T10:00:00.000Z',
					batch: { id: 'B1', source: 'placement', scope: 'HSK · HSK 2' }
				},
				{
					entryId: 5,
					createdAt: '2026-11-26T10:00:00.000Z',
					batch: { id: 'B1', source: 'placement', scope: 'HSK · HSK 2' }
				}
			]
		});
		render(KnownSettings, { context: ctx.context });
		await screen.findByText('HSK · HSK 2');
		expect(screen.getByText(/Placement test, .*, 2 entries/)).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Undo' }));
		await waitFor(() => expect(setKnownMarks).toHaveBeenCalledWith(expect.anything(), 1, [4, 5], false));
		await screen.findByText('Declaration undone.');
	});

	it('a failed write is reported, not success', async () => {
		study();
		vi.mocked(setKnownMarks).mockRejectedValueOnce(new Error('offline'));
		render(KnownSettings, { context: ctx.context });
		await screen.findByText('5 new entries would be marked as known.');
		await fireEvent.click(screen.getByTestId('known-mark'));
		await fireEvent.click(screen.getByTestId('known-confirm'));
		await screen.findByText(/Not everything could be saved/);
		expect(screen.queryByText(/^\d+ entries marked as known\.$/)).toBeNull();
	});

	it('placement: a result is proposed first and nothing is written until it is confirmed', async () => {
		study();
		render(KnownSettings, { context: ctx.context });
		await screen.findByText('5 new entries would be marked as known.');
		await fireEvent.click(screen.getByTestId('placement-start'));
		// A learner who knows everything: 3 + 3 answers through the bisection.
		for (let i = 0; i < 12 && screen.queryByTestId('placement-question'); i++) {
			await fireEvent.click(screen.getByTestId('placement-know'));
		}
		await screen.findByTestId('placement-result');
		expect(screen.getByText('Your level looks like HSK 3.')).toBeTruthy();
		expect(setKnownMarks).not.toHaveBeenCalled();
		await fireEvent.click(screen.getByTestId('placement-confirm'));
		await waitFor(() => expect(setKnownMarks).toHaveBeenCalledTimes(1));
		const call = vi.mocked(setKnownMarks).mock.calls[0] as unknown as [
			unknown,
			number,
			number[],
			boolean,
			{ batch: { source: string } }
		];
		expect(call[2]).toHaveLength(8);
		expect(call[4].batch.source).toBe('placement');
	});

	it('placement: the proposal can be lowered before marking, and dropped', async () => {
		study();
		render(KnownSettings, { context: ctx.context });
		await screen.findByText('5 new entries would be marked as known.');
		await fireEvent.click(screen.getByTestId('placement-start'));
		for (let i = 0; i < 12 && screen.queryByTestId('placement-question'); i++) {
			await fireEvent.click(screen.getByTestId('placement-know'));
		}
		await screen.findByText('Your level looks like HSK 3.');
		// Lower the proposal from HSK 3 to HSK 1: only its 3 entries are written.
		await fireEvent.change(screen.getByLabelText('Everything up to'), { target: { value: '1' } });
		await screen.findByText('3 new entries would be marked as known.');
		await fireEvent.click(screen.getByTestId('placement-confirm'));
		await waitFor(() => expect(setKnownMarks).toHaveBeenCalledTimes(1));
		expect((vi.mocked(setKnownMarks).mock.calls[0] as unknown as [unknown, number, number[]])[2]).toEqual([
			1, 2, 3
		]);
	});

	it('placement: a result with no level passed cannot be marked and can be dropped', async () => {
		study();
		render(KnownSettings, { context: ctx.context });
		await screen.findByText('5 new entries would be marked as known.');
		await fireEvent.click(screen.getByTestId('placement-start'));
		for (let i = 0; i < 12 && screen.queryByTestId('placement-question'); i++) {
			await fireEvent.click(screen.getByTestId('placement-unsure'));
		}
		await screen.findByText('You are at the start: no level passed.');
		// "Nothing" chosen: nothing would be marked, not "everything is already marked".
		expect(screen.getByText('Nothing is marked as known: you start from the beginning.')).toBeTruthy();
		const confirm = screen.getByTestId('placement-confirm') as HTMLButtonElement;
		expect(confirm.disabled).toBe(true);
		await fireEvent.click(screen.getByRole('button', { name: "Don't mark anything" }));
		expect(setKnownMarks).not.toHaveBeenCalled();
		expect(screen.getByTestId('known-mark')).toBeTruthy();
		expect(goto).not.toHaveBeenCalled();
	});

	it('from Setup\'s "Find my level": the test starts by itself, and its end goes on to Home', async () => {
		study();
		render(KnownSettings, { context: ctx.context, props: { fromSetup: true } });
		await screen.findByTestId('placement-question');
		expect(screen.queryByTestId('known-mark')).toBeNull();
		for (let i = 0; i < 12 && screen.queryByTestId('placement-question'); i++) {
			await fireEvent.click(screen.getByTestId('placement-unsure'));
		}
		await screen.findByText('You are at the start: no level passed.');
		await fireEvent.click(screen.getByRole('button', { name: "Don't mark anything" }));
		expect(goto).toHaveBeenCalledWith('/');
		expect(setKnownMarks).not.toHaveBeenCalled();
	});

	it('from Setup: a level marked from the test goes on to Home once it is written', async () => {
		study();
		render(KnownSettings, { context: ctx.context, props: { fromSetup: true } });
		await screen.findByTestId('placement-question');
		for (let i = 0; i < 20 && screen.queryByTestId('placement-question'); i++) {
			await fireEvent.click(screen.getByTestId('placement-know'));
		}
		await screen.findByTestId('placement-result');
		await fireEvent.click(screen.getByTestId('placement-confirm'));
		await waitFor(() => expect(setKnownMarks).toHaveBeenCalledTimes(1));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/'));
	});

	it('a double tap on confirm writes one batch', async () => {
		study();
		let release = () => {};
		vi.mocked(setKnownMarks).mockImplementationOnce(() => new Promise<void>((r) => (release = r)));
		render(KnownSettings, { context: ctx.context });
		await screen.findByText('5 new entries would be marked as known.');
		await fireEvent.click(screen.getByTestId('known-mark'));
		const confirm = screen.getByTestId('known-confirm') as HTMLButtonElement;
		await fireEvent.click(confirm);
		await fireEvent.click(confirm);
		expect(confirm.disabled).toBe(true);
		expect(setKnownMarks).toHaveBeenCalledTimes(1);
		release();
		await screen.findByText('5 entries marked as known.');
	});

	it('the placement confirm waits while a declaration is written', async () => {
		study();
		let release = () => {};
		vi.mocked(setKnownMarks).mockImplementationOnce(() => new Promise<void>((r) => (release = r)));
		render(KnownSettings, { context: ctx.context });
		await screen.findByText('5 new entries would be marked as known.');
		await fireEvent.click(screen.getByTestId('placement-start'));
		for (let i = 0; i < 12 && screen.queryByTestId('placement-question'); i++) {
			await fireEvent.click(screen.getByTestId('placement-know'));
		}
		const confirm = await screen.findByTestId('placement-confirm');
		await fireEvent.click(confirm);
		await fireEvent.click(confirm);
		expect((confirm as HTMLButtonElement).disabled).toBe(true);
		expect(setKnownMarks).toHaveBeenCalledTimes(1);
		release();
	});

	it('does not declare until the existing marks loaded; says so and retries', async () => {
		vi.mocked(getStudyData).mockRejectedValueOnce(new Error('offline'));
		study({ known: [1] });
		render(KnownSettings, { context: ctx.context });
		await screen.findByText(/could not be loaded, so nothing can be declared/);
		expect((screen.queryByTestId('known-mark') as HTMLButtonElement | null)?.disabled ?? true).toBe(true);
		expect(setKnownMarks).not.toHaveBeenCalled();
		await fireEvent.click(screen.getByTestId('known-reload'));
		await screen.findByText('4 new entries would be marked as known.');
		expect((screen.getByTestId('known-mark') as HTMLButtonElement).disabled).toBe(false);
	});

	it('shows progress, and a retry after a failure midway reuses the batch id', async () => {
		study();
		vi.mocked(setKnownMarks).mockImplementationOnce(async (_s, _w, _ids, _on, opts) => {
			opts?.onProgress?.(2, 5);
			throw new Error('offline');
		});
		render(KnownSettings, { context: ctx.context });
		await screen.findByText('5 new entries would be marked as known.');
		await fireEvent.click(screen.getByTestId('known-mark'));
		await fireEvent.click(screen.getByTestId('known-confirm'));
		await screen.findByText(/Not everything could be saved/);
		await fireEvent.click(screen.getByTestId('known-mark'));
		await fireEvent.click(screen.getByTestId('known-confirm'));
		await waitFor(() => expect(setKnownMarks).toHaveBeenCalledTimes(2));
		const batches = vi
			.mocked(setKnownMarks)
			.mock.calls.map(
				(c) => (c as unknown as [unknown, number, number[], boolean, { batch: { id: string } }])[4].batch.id
			);
		expect(batches[1]).toBe(batches[0]);
	});

	it('a level list without entries disables marking and the test, with a message', async () => {
		vi.mocked(getSchemeEntries).mockResolvedValue([]);
		study();
		render(KnownSettings, { context: ctx.context });
		await screen.findByTestId('known-no-entries');
		expect((screen.getByTestId('placement-start') as HTMLButtonElement).disabled).toBe(true);
		expect((screen.getByTestId('known-mark') as HTMLButtonElement).disabled).toBe(true);
	});

	it('says so when no level list is installed', async () => {
		vi.mocked(getSchemes).mockResolvedValue([]);
		study();
		render(KnownSettings, { context: ctx.context });
		await screen.findByText(/No level list is installed/);
	});
});
