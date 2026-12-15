// An update the server only partly applied (it held a newer card row: another device wrote it meanwhile) must not
// leave a half-updated copy: the deck row's new `shared` link must not turn a word that never arrived into a word
// the learner "took out" (review web-1, unverified follow-up).
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('#lib/api/sharedDecks.ts', () => ({
	importSharedDeck: vi.fn(),
	sharedDeckFile: vi.fn(),
	unpublishDeck: vi.fn()
}));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadRawStudyData: vi.fn()
}));
vi.mock('#lib/studycore/commands/write.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/commands/write.ts')>()),
	pushStudy: vi.fn()
}));

import type { SharedPreview } from '#lib/api/sharedDecks.ts';
import { loadRawStudyData } from '#lib/studycore/data.ts';
import { pushStudy } from '#lib/studycore/commands/write.ts';
import type { StudyWrite } from '#lib/studycore/plan.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import { PartialPushError } from '#lib/sync/push.ts';
import SharedDeckPreview from './SharedDeckPreview.svelte';
import { sharedDeckId, sharedLinkOf } from './sharedImport';

const SRC = 'abcdefabcdefabcdefabcdefabcdefab';
const DECK = sharedDeckId(SRC);
const at = '2026-12-01T00:00:00.000Z';

const preview: SharedPreview = {
	deck: {
		id: 7,
		sourceId: SRC,
		version: 2,
		name: 'Animals',
		description: '',
		language: 'zh',
		level: '',
		licence: 'CC-BY-4.0',
		author: 'bo',
		cardTypes: [],
		wordCount: 2,
		group: null,
		status: 'published',
		mine: false,
		hidden: false
	},
	words: [
		{ written: '狗', reading: 'gǒu', entryId: 1 },
		{ written: '猫', reading: 'māo', entryId: 2 }
	],
	matched: 2,
	unmatched: 0
};

function card(entryId: number, deckIds: string[]): StudyCard {
	return { id: `c-vocab-${entryId}`, kind: 'vocab', entryId, written: `w${entryId}`, deckIds, createdAt: at };
}

/** The workspace's rows as the server holds them: the copy (with its link) and the cards. */
function rows(link: unknown, cards: StudyCard[], cardStamp = at) {
	const stored = new Map<string, unknown>([
		[
			`decks:${DECK}`,
			{
				id: DECK,
				name: 'Animals',
				createdAt: at,
				source: null,
				extra: { shared: link },
				workspaceId: 1,
				version: 1,
				updatedAt: at,
				deletedAt: null
			}
		]
	]);
	const knownAt = new Map<string, string>([[`decks:${DECK}`, at]]);
	for (const c of cards) knownAt.set(`cards:${c.id}`, cardStamp);
	return {
		decks: [{ id: DECK, name: 'Animals', createdAt: at }],
		cards,
		unreadable: new Set<string>(),
		deckSettings: {},
		knownAt,
		stored
	};
}

let ctx: TestContext;
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});
beforeEach(() => {
	ctx = testContext();
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'zh' } as never });
});

describe('SharedDeckPreview: an update the server skipped part of', () => {
	it('plans again from the copy it started from and writes the missing rows', async () => {
		// v1 copy: word 1 in the deck; word 2's card exists in another deck (the update adds it to the copy).
		let server = rows({ sourceId: SRC, version: 1, entryIds: [1] }, [card(1, [DECK]), card(2, ['general'])]);
		vi.mocked(loadRawStudyData).mockImplementation(async () => server as never);
		let calls = 0;
		vi.mocked(pushStudy).mockImplementation(async (_s, _ws, writes: readonly StudyWrite[]) => {
			calls++;
			if (calls > 1) return;
			// The server applies the deck row but skips card 2: another device wrote it a moment ago.
			const deck = writes.find((w) => w.collection === 'decks')!;
			server = rows(
				(deck.row as { extra: Record<string, unknown> }).extra.shared,
				[card(1, [DECK]), card(2, ['general', 'other'])],
				'2026-12-02T00:00:00.000Z'
			);
			throw new PartialPushError('1 change was not saved', writes.length - 1, 1);
		});
		render(SharedDeckPreview, { props: { preview, source: { kind: 'file' } }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Update my copy…' }));
		await fireEvent.click(await screen.findByRole('button', { name: 'Update' }));
		await waitFor(() => expect(calls).toBe(2));
		const second = vi.mocked(pushStudy).mock.calls[1][2];
		const row = second.find((w) => w.collection === 'cards' && (w.row as { id: string }).id === 'c-vocab-2')
			?.row as { deckIds: string[] } | undefined;
		expect(row?.deckIds).toEqual(['general', 'other', DECK]);
		const deck = second.find((w) => w.collection === 'decks');
		if (deck)
			expect(sharedLinkOf((deck.row as { extra: Record<string, unknown> }).extra)?.entryIds).toEqual([1, 2]);
		expect(screen.queryByRole('alert')).toBeNull();
	});
});
