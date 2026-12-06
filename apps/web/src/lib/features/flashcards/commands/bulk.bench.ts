// Timings of a bulk action on 20,000 cards (#305): the client's part (the
// workspace read, the plan and 100 pushes of 200 rows) against a stub server
// that answers at once. Not part of `vitest run` (bulk.scale.test.ts counts the
// requests instead); run with
//   npx vitest bench --run --project 'unit*' src/lib/features/flashcards/commands/bulk.bench.ts
import { describe, test, vi, type BenchFn } from 'vitest';

import { newSession, studyContext } from '#lib/testing/context.ts';
import { WORKSPACE_ID, card, deck, fakeStorage, isPush, itemsOf, jsonResponse, pluginRow, rawResponse } from '#lib/testing/studyFetch.ts';
import { bulkCards, bulkRestore } from './bulk';

const CARDS = 20_000;
const cards = Array.from({ length: CARDS }, (_, i) => card(`c-vocab-${i + 1}`, i + 1, ['deck-1']));
const ids = cards.map((c) => c.id);
const listed = {
	rows: [pluginRow('deck:deck-1', deck('deck-1', 'deck-1')), pluginRow('deck:deck-2', deck('deck-2', 'deck-2')), ...cards.map((row) => pluginRow(`card:${row.id}`, row))]
};

vi.stubGlobal('localStorage', fakeStorage());
vi.stubGlobal(
	'fetch',
	vi.fn(async (input: unknown, init?: RequestInit) => {
		if (isPush(input, init)) {
			const items = itemsOf(JSON.parse(String(init?.body)));
			return rawResponse({ dataAccepted: items.length, dataSkipped: 0, dataRefused: 0 });
		}
		return jsonResponse(listed);
	})
);

const ctx = studyContext();
const opts = () => ({ iterations: 5, time: 0 });

// Vitest 5: bench is a fixture of the test context, and a benchmark runs when its run() is awaited.
const timed = (name: string, fn: BenchFn) =>
	test(name, async ({ bench }) => {
		await bench(name, fn).run(opts());
	});

describe('bulk actions on 20,000 cards', () => {
	timed(
		'suspend: read, plan, 100 pushes',
		async () => {
			newSession(ctx);
			await bulkCards(ctx.session.study, WORKSPACE_ID, ids, { type: 'suspend' });
		}
	);
	timed(
		'suspend, then its undo (100 pushes each)',
		async () => {
			newSession(ctx);
			const before = await bulkCards(ctx.session.study, WORKSPACE_ID, ids, { type: 'suspend' });
			await bulkRestore(ctx.session.study, WORKSPACE_ID, before, { revive: false });
		}
	);
	timed(
		'move to another deck',
		async () => {
			newSession(ctx);
			await bulkCards(ctx.session.study, WORKSPACE_ID, ids, { type: 'move', deckId: 'deck-2' });
		}
	);
	timed(
		'add a tag',
		async () => {
			newSession(ctx);
			await bulkCards(ctx.session.study, WORKSPACE_ID, ids, { type: 'tag', tag: 'leech' });
		}
	);
});
