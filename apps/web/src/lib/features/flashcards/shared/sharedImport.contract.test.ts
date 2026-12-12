import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../../docs/contracts/shared-decks/merge.json';
import { FLAG_TAG, SHARED_DECK_PREFIX, planSharedMerge, planSharedImport, sharedLinkOf } from './sharedImport';
import type { StudyCard } from '#lib/studycore/types.ts';

describe('shared-decks/merge', () => {
	it('names the deck prefix and the flag tag of the contract', () => {
		expect(fixture.rule).toBe('shared-decks/merge');
		expect(fixture.deckIdPrefix).toBe(SHARED_DECK_PREFIX);
		expect(fixture.flagTag).toBe(FLAG_TAG);
	});
	for (const c of fixture.cases) {
		it(c.name, () => {
			const flaggedElsewhere = 'flaggedElsewhere' in c ? c.flaggedElsewhere : undefined;
			expect(
				planSharedMerge({
					deck: c.deck,
					words: c.words,
					previous: c.previous,
					cards: c.cards,
					flaggedElsewhere
				})
			).toEqual(c.expect);
		});
	}
});

const SRC = '0123456789abcdef0123456789abcdef';
const deckId = SHARED_DECK_PREFIX + SRC;

function card(entryId: number, deckIds: string[], tags?: string[]): StudyCard {
	return {
		id: `c-vocab-${entryId}`,
		kind: 'vocab',
		entryId,
		written: `w${entryId}`,
		deckIds,
		createdAt: '2026-12-01T00:00:00.000Z',
		...(tags ? { tags } : {})
	};
}

function raw(cards: StudyCard[], shared: unknown) {
	const decks =
		shared === undefined ? [] : [{ id: deckId, name: 'My animals', createdAt: '2026-12-01T00:00:00.000Z' }];
	const stored = new Map();
	if (shared !== undefined) {
		stored.set(`decks:${deckId}`, {
			id: deckId,
			name: 'My animals',
			createdAt: '2026-12-01T00:00:00.000Z',
			source: null,
			extra: { shared, note: 'kept' },
			workspaceId: 1,
			version: 1,
			updatedAt: '2026-12-01T00:00:00.000Z',
			deletedAt: null
		});
	}
	return { decks, cards, unreadable: new Set<string>(), deckSettings: {}, knownAt: new Map(), stored };
}

describe('planSharedImport', () => {
	const words = [
		{ written: '猫', reading: 'ねこ', entryId: 1 },
		{ written: '鳥', reading: '', entryId: 3 },
		{ written: '魚', reading: '', entryId: null }
	];
	const preview = { deck: { sourceId: SRC, version: 2, name: 'Animals', cardTypes: ['cloze'] }, words };

	it('a first import writes the deck with its link, the card kinds and the new cards', () => {
		const plan = planSharedImport(
			preview,
			raw([card(1, ['general'])], undefined),
			new Date('2026-12-02T10:00:00Z')
		);
		expect(plan.update).toBe(false);
		const byCollection = plan.writes.map((w) => w.collection);
		expect(byCollection).toEqual(['deckSettings', 'cards', 'cards', 'decks']);
		const deck = plan.writes[3].row as { id: string; name: string; extra: Record<string, unknown> };
		expect(deck.id).toBe(deckId);
		expect(deck.name).toBe('Animals');
		expect(sharedLinkOf(deck.extra)).toEqual({ sourceId: SRC, version: 2, entryIds: [1, 3] });
		expect((plan.writes[0].row as { cardTypes: string[] }).cardTypes).toEqual(['cloze']);
		const cards = plan.writes
			.slice(1, 3)
			.map((w) => w.row as { id: string; deckIds: string[]; extra: Record<string, unknown> });
		expect(cards.map((c) => c.id)).toEqual(['c-vocab-1', 'c-vocab-3']);
		expect(cards[0].deckIds).toEqual(['general', deckId]);
		expect(cards[1].extra.reading).toBeUndefined();
		expect(plan.merge.skipped).toEqual([{ written: '魚', reading: '' }]);
	});

	it('an update keeps the deck name and its extra, adds the new word and tags the removed one', () => {
		const cards = [card(1, [deckId]), card(2, [deckId], ['n5'])];
		const plan = planSharedImport(
			preview,
			raw(cards, { sourceId: SRC, version: 1, entryIds: [1, 2] }),
			new Date('2026-12-02T10:00:00Z')
		);
		expect(plan.update).toBe(true);
		expect(plan.fromVersion).toBe(1);
		expect(plan.previous).toEqual({ sourceId: SRC, version: 1, entryIds: [1, 2] });
		expect(plan.writes.at(-1)?.collection).toBe('decks');
		const deck = plan.writes.at(-1)!.row as { name: string; extra: Record<string, unknown> };
		expect(deck.name).toBe('My animals');
		expect(deck.extra.note).toBe('kept');
		const rows = plan.writes
			.filter((w) => w.collection === 'cards')
			.map((w) => w.row as { id: string; extra: { tags?: string[] } });
		expect(rows.map((r) => r.id)).toEqual(['c-vocab-3', 'c-vocab-2']);
		expect(rows[1].extra.tags).toEqual(['n5', FLAG_TAG]);
	});
});

describe('flags of several shared decks on one card (review web-3)', () => {
	const A_SRC = 'a'.repeat(32);
	const A = SHARED_DECK_PREFIX + A_SRC;
	const B_SRC = 'b'.repeat(32);
	const B = SHARED_DECK_PREFIX + B_SRC;
	const at = '2026-12-01T00:00:00.000Z';
	function deckStored(id: string, shared: unknown) {
		return [
			`decks:${id}`,
			{
				id,
				name: id,
				createdAt: at,
				source: null,
				extra: { shared },
				workspaceId: 1,
				version: 1,
				updatedAt: at,
				deletedAt: null
			}
		] as const;
	}
	const neko = [{ written: '猫', reading: 'ねこ', entryId: 7 }];

	it('a first import of deck B does not clear the flag deck A put on a card', () => {
		const tagged = card(7, [A], [FLAG_TAG]);
		const stored = new Map([deckStored(A, { sourceId: A_SRC, version: 2, entryIds: [], flagged: [7] })]);
		const plan = planSharedImport(
			{ deck: { sourceId: B_SRC, version: 1, name: 'B', cardTypes: [] }, words: neko },
			{
				decks: [{ id: A, name: 'A', createdAt: at }],
				cards: [tagged],
				unreadable: new Set<string>(),
				deckSettings: {},
				knownAt: new Map(),
				stored
			},
			new Date('2026-12-03T00:00:00Z')
		);
		expect(plan.merge.unflagged).toEqual([]);
		const row = plan.writes.find((w) => w.collection === 'cards')?.row as {
			deckIds: string[];
			extra: { tags?: string[] };
		};
		expect(row.deckIds).toEqual([A, B]);
		expect(row.extra.tags).toEqual([FLAG_TAG]);
	});

	it('the word comes back in deck B: B clears its flag only when deck A no longer flags the card', () => {
		const tagged = card(7, [A, B], [FLAG_TAG]);
		const decks = [
			{ id: A, name: 'A', createdAt: at },
			{ id: B, name: 'B', createdAt: at }
		];
		const bLink = { sourceId: B_SRC, version: 2, entryIds: [], flagged: [7] };
		const update = { deck: { sourceId: B_SRC, version: 3, name: 'B', cardTypes: [] }, words: neko };
		const now = new Date('2026-12-03T00:00:00Z');
		const stillA = new Map([
			deckStored(A, { sourceId: A_SRC, version: 2, entryIds: [], flagged: [7] }),
			deckStored(B, bLink)
		]);
		const kept = planSharedImport(
			update,
			{
				decks,
				cards: [tagged],
				unreadable: new Set<string>(),
				deckSettings: {},
				knownAt: new Map(),
				stored: stillA
			},
			now
		);
		expect(kept.merge.unflagged).toEqual([]);
		expect(kept.writes.filter((w) => w.collection === 'cards')).toEqual([]);
		const notA = new Map([deckStored(A, { sourceId: A_SRC, version: 3, entryIds: [7] }), deckStored(B, bLink)]);
		const cleared = planSharedImport(
			update,
			{
				decks,
				cards: [tagged],
				unreadable: new Set<string>(),
				deckSettings: {},
				knownAt: new Map(),
				stored: notA
			},
			now
		);
		expect(cleared.merge.unflagged).toEqual([7]);
		const row = cleared.writes.find((w) => w.collection === 'cards')?.row as { extra: { tags?: string[] } };
		expect(row.extra.tags ?? []).toEqual([]);
	});
});

describe('a word the importer took out, across an author removal and return (review web-4)', () => {
	const w = (entryId: number) => ({ written: `w${entryId}`, reading: '', entryId });

	it('stays out', () => {
		// v1 imported 1 and 2; the learner took 2 out of the deck (card 2 no longer lists it).
		const cards = [
			{ entryId: 1, inDeck: true, tags: [] },
			{ entryId: 2, inDeck: false, tags: [] }
		];
		const v2 = planSharedMerge({
			deck: { sourceId: SRC, version: 2 },
			words: [w(1)],
			previous: { sourceId: SRC, version: 1, entryIds: [1, 2] },
			cards
		});
		const v3 = planSharedMerge({
			deck: { sourceId: SRC, version: 3 },
			words: [w(1), w(2)],
			previous: v2.shared,
			cards
		});
		expect(v3.added).toEqual([]);
		expect(v3.keptOut).toEqual([2]);
	});
});
