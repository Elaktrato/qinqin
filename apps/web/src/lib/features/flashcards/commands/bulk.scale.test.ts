// A bulk action on 20,000 cards (#305), counted, not timed: one read of the
// workspace and 100 pushes of 200 rows (never one request per card), and the
// undo the same. The timings are in the #305 plan (browse.bench.ts).
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { newSession, studyContext, type TestContext } from '#lib/testing/context.ts';
import {
	WORKSPACE_ID,
	card,
	deck,
	isPush,
	itemsOf,
	jsonResponse,
	pluginRow,
	pushBodies,
	rawResponse,
	useStudyStoreMocks
} from '#lib/testing/studyFetch.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import { bulkCards, bulkRestore } from './bulk';

let ctx: TestContext = studyContext();
beforeEach(() => {
	ctx = studyContext();
	newSession(ctx);
});

const CARDS = 20_000;

function serve(rows: StudyCard[]): void {
	const listed = {
		rows: [
			pluginRow('deck:deck-1', deck('deck-1', 'deck-1')),
			pluginRow('deck:deck-2', deck('deck-2', 'deck-2')),
			...rows.map((row) => pluginRow(`card:${row.id}`, row))
		]
	};
	vi.mocked(fetch).mockImplementation(async (input, init) => {
		if (isPush(input, init)) {
			const items = itemsOf(JSON.parse(String(init?.body)));
			return rawResponse({ dataAccepted: items.length, dataSkipped: 0, dataRefused: 0 });
		}
		return jsonResponse(listed);
	});
}

describe('bulk actions on 20,000 cards', () => {
	useStudyStoreMocks();

	it('suspends, undoes and moves them in 100 pushes each', async () => {
		const cards = Array.from({ length: CARDS }, (_, i) => card(`c-vocab-${i + 1}`, i + 1, ['deck-1']));
		serve(cards);
		const ids = cards.map((c) => c.id);
		const before = await bulkCards(ctx.session.study, WORKSPACE_ID, ids, { type: 'suspend' });
		expect(before).toHaveLength(CARDS);
		expect(pushBodies()).toHaveLength(100);
		await bulkRestore(ctx.session.study, WORKSPACE_ID, before, { revive: false });
		expect(pushBodies()).toHaveLength(200);
		await bulkCards(ctx.session.study, WORKSPACE_ID, ids, { type: 'move', deckId: 'deck-2' });
		expect(pushBodies()).toHaveLength(300);
	}, 60_000);
});
