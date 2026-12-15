import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	getStudyData: vi.fn()
}));
vi.mock('#lib/features/flashcards/commands/settings.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/features/flashcards/commands/settings.ts')>()),
	saveDeckLimits: vi.fn(() => Promise.resolve())
}));

import { saveDeckLimits } from '#lib/features/flashcards/commands/settings.ts';
import { getStudyData } from '#lib/studycore/data.ts';
import DeckLimitsEditor from './DeckLimitsEditor.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

function setup(limits?: { workspace: object | null; decks: Record<string, object> }) {
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'zh' } as never });
	vi.mocked(getStudyData).mockResolvedValue({ decks: [], cards: [], ...(limits ? { limits: limits as never } : {}) });
	return render(DeckLimitsEditor, { props: { deckId: 'd1', deckName: 'HSK 1' }, context: ctx.context });
}

beforeEach(() => vi.clearAllMocks());
afterEach(() => cleanup());

describe('DeckLimitsEditor', () => {
	it('offers the workspace value and keeps it as the default choice (#360: an inline choice per limit)', async () => {
		setup({ workspace: { new: 12 }, decks: {} });
		expect((await screen.findByRole('radio', { name: 'Workspace (12)' })).getAttribute('aria-checked')).toBe(
			'true'
		);
		expect(screen.getByRole('radio', { name: 'Workspace (200)' }).getAttribute('aria-checked')).toBe('true');
		expect(screen.queryByRole('group', { name: 'New cards per day' })).toBeNull();
	});

	it('writes unlimited reviews as limits:deck with reviews null and no new field', async () => {
		setup();
		const unlimited = await screen.findAllByRole('radio', { name: 'Unlimited' });
		await fireEvent.click(unlimited[1]);
		await fireEvent.click(screen.getByRole('button', { name: 'Save limits' }));
		await waitFor(() => expect(saveDeckLimits).toHaveBeenCalledTimes(1));
		expect(saveDeckLimits).toHaveBeenCalledWith(expect.anything(), 1, 'd1', { reviews: null });
	});

	it('writes an own value set with the stepper', async () => {
		setup({ workspace: null, decks: { d1: { new: 5 } } });
		const stepper = await screen.findByRole('group', { name: 'New cards per day' });
		expect(stepper.querySelector('output')?.textContent).toBe('5');
		await fireEvent.click(screen.getByRole('button', { name: 'More: New cards per day' }));
		await fireEvent.click(screen.getByRole('button', { name: 'More: New cards per day' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Save limits' }));
		await waitFor(() => expect(saveDeckLimits).toHaveBeenCalledWith(expect.anything(), 1, 'd1', { new: 7 }));
	});

	it('Own starts from the value that applies now', async () => {
		setup({ workspace: { new: 12 }, decks: {} });
		await fireEvent.click((await screen.findAllByRole('radio', { name: 'Own' }))[0]);
		expect(screen.getByRole('group', { name: 'New cards per day' }).querySelector('output')?.textContent).toBe(
			'12'
		);
	});

	it('saves to the workspace its limits were loaded from, not one selected since (#174)', async () => {
		setup({ workspace: null, decks: { d1: { new: 5 } } });
		await screen.findByRole('group', { name: 'New cards per day' });
		ctx.session.workspaces.set({ list: [], current: { id: 2, language: 'ja', name: 'ja' } as never });
		await fireEvent.click(screen.getByRole('button', { name: 'More: New cards per day' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Save limits' }));
		await waitFor(() => expect(saveDeckLimits).toHaveBeenCalledWith(expect.anything(), 1, 'd1', { new: 6 }));
	});
});
