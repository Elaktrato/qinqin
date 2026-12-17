// Leech rescue: the memory hook (AI switch and provider), the word's characters, the rest and the fresh start.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/ai.ts', () => ({ getAiStatus: vi.fn() }));
vi.mock('#lib/api/entries.ts', () => ({ getEntry: vi.fn() }));
vi.mock('#lib/api/mnemonic.ts', () => ({ writeMemoryHook: vi.fn() }));
vi.mock('#lib/notes/store.ts', () => ({
	loadNote: vi.fn(),
	saveNote: vi.fn(),
	NoteTooLongError: class extends Error {}
}));
vi.mock('#lib/features/flashcards/commands/cards.ts', () => ({ addCard: vi.fn() }));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	getStudyData: vi.fn()
}));

import { getAiStatus } from '#lib/api/ai.ts';
import { getEntry } from '#lib/api/entries.ts';
import { writeMemoryHook } from '#lib/api/mnemonic.ts';
import { addCard } from '#lib/features/flashcards/commands/cards.ts';
import { loadNote, saveNote } from '#lib/notes/store.ts';
import { getStudyData } from '#lib/studycore/data.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import LeechRescue from './LeechRescue.svelte';

const card: StudyCard = {
	id: 'c1',
	kind: 'vocab',
	entryId: 10,
	written: '学习',
	deckIds: ['d1'],
	createdAt: '2026-11-01T00:00:00Z',
	tags: ['leech']
};

let ctx: TestContext = testContext();

function show(props: Partial<{ card: StudyCard; onchange: (c: unknown) => void }> = {}) {
	return render(LeechRescue, {
		context: ctx.context,
		props: { card, workspaceId: 1, language: 'zh', today: '2026-12-17', onchange: vi.fn(), ...props }
	});
}

beforeEach(() => {
	ctx = testContext();
	vi.mocked(getAiStatus).mockResolvedValue({ available: true } as never);
	vi.mocked(getEntry).mockResolvedValue({
		characters: [
			{ id: 1, written: '学' },
			{ id: 2, written: '习' }
		]
	} as never);
	vi.mocked(getStudyData).mockResolvedValue({ cards: [{ ...card }, { ...card, id: 'c2', entryId: 2 }] } as never);
	vi.mocked(writeMemoryHook).mockResolvedValue({ provider: 'fake', model: 'm-1', text: 'A child under a roof.' });
	vi.mocked(loadNote).mockResolvedValue({ entryId: 10, text: 'Old note', extra: {} });
	vi.mocked(saveNote).mockResolvedValue(null);
	vi.mocked(addCard).mockResolvedValue(card);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('LeechRescue', () => {
	it('writes a memory hook and keeps it after the note there', async () => {
		show();
		await fireEvent.click(await screen.findByRole('button', { name: 'Write a memory hook' }));
		expect(await screen.findByText('A child under a roof.')).toBeTruthy();
		expect(writeMemoryHook).toHaveBeenCalledWith(10, 'en');
		await fireEvent.click(screen.getByRole('button', { name: 'Keep as my note' }));
		expect(await screen.findByText(/Saved to your note/)).toBeTruthy();
		expect(saveNote).toHaveBeenCalledWith(1, 10, 'Old note\n\nA child under a roof.', expect.anything());
	});

	it('offers no memory hook while the AI switch is off', async () => {
		ctx.session.features.set({ list: [{ id: 'ai', enabled: false }], status: 'ready' });
		show();
		await screen.findByRole('button', { name: /^3 days/ });
		await Promise.resolve();
		expect(screen.queryByRole('button', { name: 'Write a memory hook' })).toBeNull();
		expect(getAiStatus).not.toHaveBeenCalled();
	});

	it('adds cards for the characters not studied yet, in the card’s decks', async () => {
		show();
		await fireEvent.click(await screen.findByRole('button', { name: 'Add a card for it' }));
		expect(addCard).toHaveBeenCalledTimes(1);
		expect(addCard).toHaveBeenCalledWith(expect.anything(), 1, 1, {
			written: '学',
			entryKind: 'character',
			deckIds: ['d1']
		});
		expect(await screen.findByText('1 character card added.')).toBeTruthy();
	});

	it('a sentence card gets no memory hook and no characters', async () => {
		show({ card: { ...card, kind: 'sentence' } });
		await screen.findByRole('button', { name: /^3 days/ });
		await Promise.resolve();
		expect(screen.queryByRole('button', { name: 'Write a memory hook' })).toBeNull();
		expect(getEntry).not.toHaveBeenCalled();
	});

	it('hands a rest and a confirmed fresh start to the caller', async () => {
		const onchange = vi.fn();
		show({ onchange });
		await fireEvent.click(await screen.findByRole('button', { name: /^7 days Back on/ }));
		expect(onchange).toHaveBeenCalledWith({ type: 'rest', day: '2026-12-17', until: '2026-12-23' });
		await fireEvent.click(screen.getByRole('button', { name: 'Start over…' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Yes, start over' }));
		expect(onchange).toHaveBeenLastCalledWith({ type: 'restart', at: expect.any(String) });
	});
});
