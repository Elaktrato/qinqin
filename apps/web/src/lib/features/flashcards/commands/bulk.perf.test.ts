// Timings of a bulk action on 20,000 cards (#305): planning every row against
// the read model and pushing it in chunks of 200 (the server answered by a
// stub, so this measures the client's part and counts the requests). Loose
// bounds; the numbers are recorded in the #305 plan.
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { newSession, studyContext, type TestContext } from '$lib/testing/context';
import { WORKSPACE_ID, card, deck, isPush, itemsOf, jsonResponse, pluginRow, pushBodies, rawResponse, useStudyStoreMocks } from '$lib/testing/studyFetch';
import type { StudyCard } from '$lib/studycore/types';
import { bulkCards, bulkRestore } from './bulk';

let ctx: TestContext = studyContext();
beforeEach(() => {
	ctx = studyContext();
	newSession(ctx);
});

const CARDS = 20_000;

function serve(rows: StudyCard[]): void {
	const listed = {
		rows: [pluginRow('deck:deck-1', deck('deck-1', 'deck-1')), pluginRow('deck:deck-2', deck('deck-2', 'deck-2')), ...rows.map((row) => pluginRow(`card:${row.id}`, row))]
	};
	vi.mocked(fetch).mockImplementation(async (input, init) => {
		if (isPush(input, init)) {
			const items = itemsOf(JSON.parse(String(init?.body)));
			return rawResponse({ dataAccepted: items.length, dataSkipped: 0, dataRefused: 0 });
		}
		return jsonResponse(listed);
	});
}

describe('bulk action timings at 20,000 cards', () => {
	useStudyStoreMocks();

	it('suspends, undoes and moves 20,000 cards in 100 requests each', async () => {
		const cards = Array.from({ length: CARDS }, (_, i) => card(`c-vocab-${i + 1}`, i + 1, ['deck-1']));
		serve(cards);
		const ids = cards.map((c) => c.id);
		const ms: Record<string, number> = {};
		const t0 = performance.now();
		const before = await bulkCards(ctx.session.study, WORKSPACE_ID, ids, { type: 'suspend' });
		ms['suspend 20,000 (plan + 100 pushes, first read included)'] = Math.round(performance.now() - t0);
		expect(before).toHaveLength(CARDS);
		expect(pushBodies()).toHaveLength(100);
		const t1 = performance.now();
		await bulkRestore(ctx.session.study, WORKSPACE_ID, before, { revive: false });
		ms['undo 20,000'] = Math.round(performance.now() - t1);
		const t2 = performance.now();
		await bulkCards(ctx.session.study, WORKSPACE_ID, ids, { type: 'move', deckId: 'deck-2' });
		ms['move 20,000'] = Math.round(performance.now() - t2);
		expect(pushBodies()).toHaveLength(300);
		console.log(`bulk timings (${CARDS} cards), ms:\n${JSON.stringify(ms, null, 2)}`);
		for (const [label, value] of Object.entries(ms)) expect(value, label).toBeLessThan(20_000);
	}, 60_000);
});
