// Bulk card commands of the card browser (#305): chunked writes, the rows as
// they were (for one undo), partial failure.
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { newSession, studyContext, type TestContext } from '#lib/testing/context.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import {
	WORKSPACE_ID,
	card,
	deck,
	deletedKeys,
	isPush,
	itemsOf,
	jsonResponse,
	pluginRow,
	pushBodies,
	rawResponse,
	useStudyStoreMocks,
	writtenRows
} from '#lib/testing/studyFetch.ts';
import { PartialCardsError } from './cards';
import { bulkCards, bulkRestore } from './bulk';

let ctx: TestContext = studyContext();
beforeEach(() => {
	ctx = studyContext();
	newSession(ctx);
});

const AT = '2026-11-30T10:00:00Z';
const vocab = card('c-vocab-42', 42, ['deck-1'], '2026-01-01T00:00:00Z', '你好');
const companion: StudyCard = {
	id: 'c-writing-42',
	kind: 'writing',
	entryId: 42,
	deckIds: ['deck-1'],
	createdAt: '2026-01-03T00:00:00Z'
};
const dupe = card('01DUPE', 42, ['deck-2'], '2026-01-02T00:00:00Z');
const other = card('c-vocab-43', 43, ['deck-1']);

/** Serves the rows; every push lands unless `fail(n)` says the n-th push (from 1) fails. */
function serve(rows: StudyCard[], fail: (n: number) => boolean = () => false): void {
	let pushes = 0;
	vi.mocked(fetch).mockImplementation(async (input, init) => {
		if (isPush(input, init)) {
			pushes++;
			if (fail(pushes)) return new Response('{}', { status: 500 });
			const items = itemsOf(JSON.parse(String(init?.body)));
			return rawResponse({ dataAccepted: items.length, dataSkipped: 0, dataRefused: 0 });
		}
		return jsonResponse({
			rows: [
				...['deck-1', 'deck-2', 'deck-3'].map((id) => pluginRow(`deck:${id}`, deck(id, id))),
				...rows.map((row) => pluginRow(`card:${row.id}`, row))
			]
		});
	});
}

const bodyOf = (key: string) =>
	writtenRows().find((entry) => entry.key === key)?.body as Record<string, unknown> | undefined;

describe('bulkCards (#305)', () => {
	useStudyStoreMocks();

	it("moves exactly the chosen cards and their stored duplicates, not the word's companions", async () => {
		serve([vocab, companion, dupe, other]);
		const before = await bulkCards(ctx.session.study, WORKSPACE_ID, ['c-vocab-42'], {
			type: 'move',
			deckId: 'deck-3'
		});
		expect(
			writtenRows()
				.map((e) => e.key)
				.sort()
		).toEqual(['card:01DUPE', 'card:c-vocab-42']);
		expect(bodyOf('card:c-vocab-42')?.deckIds).toEqual(['deck-3']);
		expect(before.map((row) => row.id).sort()).toEqual(['01DUPE', 'c-vocab-42']);
	});

	it('refuses a deck that does not exist', async () => {
		serve([vocab]);
		await expect(
			bulkCards(ctx.session.study, WORKSPACE_ID, ['c-vocab-42'], { type: 'move', deckId: 'ghost' })
		).rejects.toThrow(/not found/);
		expect(writtenRows()).toEqual([]);
	});

	it('writes many cards in chunks of 200, not one request per card', async () => {
		const many = Array.from({ length: 450 }, (_, i) => card(`c-vocab-${1000 + i}`, 1000 + i, ['deck-1']));
		serve(many);
		const before = await bulkCards(
			ctx.session.study,
			WORKSPACE_ID,
			many.map((c) => c.id),
			{ type: 'suspend', at: AT }
		);
		expect(before).toHaveLength(450);
		expect(pushBodies()).toHaveLength(3);
		expect(writtenRows()).toHaveLength(450);
	});

	it('suspends and unsuspends, leaving cards already in that state alone', async () => {
		const held = { ...other, suspended: { at: AT, reason: 'manual' } };
		serve([vocab, held]);
		const before = await bulkCards(ctx.session.study, WORKSPACE_ID, ['c-vocab-42', 'c-vocab-43'], {
			type: 'suspend',
			at: AT
		});
		expect(before.map((row) => row.id)).toEqual(['c-vocab-42']);
		expect(bodyOf('card:c-vocab-42')?.suspended).toEqual({ at: AT, reason: 'manual' });
		vi.mocked(fetch).mockClear();
		newSession(ctx);
		serve([vocab, held]);
		await bulkCards(ctx.session.study, WORKSPACE_ID, ['c-vocab-42', 'c-vocab-43'], { type: 'unsuspend' });
		expect(writtenRows().map((e) => e.key)).toEqual(['card:c-vocab-43']);
	});

	it('resets the schedule: every chosen card gets the reset mark', async () => {
		serve([vocab, other]);
		await bulkCards(ctx.session.study, WORKSPACE_ID, ['c-vocab-42', 'c-vocab-43'], { type: 'reset', at: AT });
		expect(bodyOf('card:c-vocab-42')?.reset).toEqual({ at: AT });
		expect(bodyOf('card:c-vocab-43')?.reset).toEqual({ at: AT });
	});

	it('adds a tag only where it is missing and removes it ignoring case', async () => {
		serve([{ ...vocab, tags: ['Leech'] }, other]);
		const added = await bulkCards(ctx.session.study, WORKSPACE_ID, ['c-vocab-42', 'c-vocab-43'], {
			type: 'tag',
			tag: ' leech '
		});
		expect(added.map((row) => row.id)).toEqual(['c-vocab-43']);
		expect(bodyOf('card:c-vocab-43')?.tags).toEqual(['leech']);
		vi.mocked(fetch).mockClear();
		newSession(ctx);
		serve([{ ...vocab, tags: ['Leech', 'verbs'] }, other]);
		await bulkCards(ctx.session.study, WORKSPACE_ID, ['c-vocab-42', 'c-vocab-43'], { type: 'untag', tag: 'LEECH' });
		expect(writtenRows().map((e) => e.key)).toEqual(['card:c-vocab-42']);
		expect(bodyOf('card:c-vocab-42')?.tags).toEqual(['verbs']);
	});

	it('refuses a tag that is not one word', async () => {
		serve([vocab]);
		await expect(
			bulkCards(ctx.session.study, WORKSPACE_ID, ['c-vocab-42'], { type: 'tag', tag: 'two words' })
		).rejects.toThrow();
		expect(writtenRows()).toEqual([]);
	});

	it('deletes exactly the chosen cards (and duplicates), in one push', async () => {
		serve([vocab, companion, dupe, other]);
		const before = await bulkCards(ctx.session.study, WORKSPACE_ID, ['c-vocab-42', 'c-vocab-43'], {
			type: 'delete'
		});
		expect(deletedKeys().sort()).toEqual(['card:01DUPE', 'card:c-vocab-42', 'card:c-vocab-43']);
		expect(pushBodies()).toHaveLength(1);
		expect(before.map((row) => row.id).sort()).toEqual(['01DUPE', 'c-vocab-42', 'c-vocab-43']);
	});

	it('reports progress per chunk', async () => {
		const many = Array.from({ length: 250 }, (_, i) => card(`c-vocab-${1000 + i}`, 1000 + i, ['deck-1']));
		serve(many);
		const seen: number[] = [];
		await bulkCards(
			ctx.session.study,
			WORKSPACE_ID,
			many.map((c) => c.id),
			{ type: 'tag', tag: 'x' },
			{ onProgress: (done) => seen.push(done) }
		);
		expect(seen).toEqual([200, 250]);
	});

	it('a failure half way keeps the part that landed undoable', async () => {
		const many = Array.from({ length: 250 }, (_, i) => card(`c-vocab-${1000 + i}`, 1000 + i, ['deck-1']));
		serve(many, (n) => n === 2);
		const err = await bulkCards(
			ctx.session.study,
			WORKSPACE_ID,
			many.map((c) => c.id),
			{ type: 'suspend', at: AT }
		).catch((e: unknown) => e);
		expect(err).toBeInstanceOf(PartialCardsError);
		expect((err as PartialCardsError).rows).toHaveLength(200);
	});

	it('writes nothing for unknown ids or an empty list', async () => {
		serve([vocab]);
		expect(await bulkCards(ctx.session.study, WORKSPACE_ID, ['nope'], { type: 'delete' })).toEqual([]);
		expect(await bulkCards(ctx.session.study, WORKSPACE_ID, [], { type: 'suspend' })).toEqual([]);
		expect(pushBodies()).toEqual([]);
	});
});

describe('bulkRestore (#305 undo)', () => {
	useStudyStoreMocks();

	it('puts the old state back in one push (the reset and the tags too)', async () => {
		const before = [vocab, other];
		serve([
			{ ...vocab, reset: { at: AT }, tags: ['x'] },
			{ ...other, reset: { at: AT } }
		]);
		await bulkRestore(ctx.session.study, WORKSPACE_ID, before, { revive: false });
		expect(pushBodies()).toHaveLength(1);
		expect(bodyOf('card:c-vocab-42')).toEqual(vocab);
		expect(bodyOf('card:c-vocab-43')).toEqual(other);
	});

	it('does not revive a card deleted since, unless the undo is of a delete', async () => {
		serve([other]);
		await bulkRestore(ctx.session.study, WORKSPACE_ID, [vocab, other], { revive: false });
		expect(writtenRows().map((e) => e.key)).toEqual([]);
		vi.mocked(fetch).mockClear();
		newSession(ctx);
		serve([other]);
		await bulkRestore(ctx.session.study, WORKSPACE_ID, [vocab], { revive: true });
		expect(writtenRows().map((e) => e.key)).toEqual(['card:c-vocab-42']);
	});
});
