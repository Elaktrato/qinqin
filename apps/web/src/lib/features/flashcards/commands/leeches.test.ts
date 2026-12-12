// Leech commands (#66): the rule's writes at the answer and the catch-up,
// idempotent against what the server holds, and the policy row read with the
// study data.
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { newSession, studyContext, type TestContext } from '#lib/testing/context.ts';
import { loadStudyData } from '#lib/studycore/data.ts';
import { DEFAULT_LEECH_POLICY, LEECH_POLICY_KEY } from '#lib/studycore/leech.ts';
import type { ReviewEvent, StudyCard } from '#lib/studycore/types.ts';
import * as build from '#lib/testing/study.ts';
import {
	WORKSPACE_ID,
	card,
	deck,
	isPush,
	itemsOf,
	jsonResponse,
	pluginRow,
	rawResponse,
	useStudyStoreMocks,
	writtenRows
} from '#lib/testing/studyFetch.ts';
import { catchUpLeeches, lapsesByCard, markLeeches } from './leeches';

let ctx: TestContext = studyContext();
beforeEach(() => {
	ctx = studyContext();
	newSession(ctx);
});

const AT = '2026-11-30T10:00:00Z';
const vocab = card('c-vocab-42', 42, ['deck-1'], '2026-01-01T00:00:00Z', '你好');
const dupe = card('01DUPE', 42, ['deck-2'], '2026-01-02T00:00:00Z');
const other = card('c-vocab-43', 43, ['deck-1']);

function serve(rows: StudyCard[], extra: ReturnType<typeof pluginRow>[] = []): void {
	vi.mocked(fetch).mockImplementation(async (input, init) => {
		if (isPush(input, init)) {
			const items = itemsOf(JSON.parse(String(init?.body)));
			return rawResponse({ dataAccepted: items.length, dataSkipped: 0, dataRefused: 0 });
		}
		if (String(input).startsWith('/api/events')) return jsonResponse({ events: [], more: false, next: null });
		return jsonResponse({
			rows: [
				pluginRow('deck:deck-1', deck('deck-1', 'One')),
				...rows.map((row) => pluginRow(`card:${row.id}`, row)),
				...extra
			]
		});
	});
}

const bodyOf = (key: string) =>
	writtenRows().find((entry) => entry.key === key)?.body as Record<string, unknown> | undefined;

/** Reviews of one card with these grades, a day apart. */
function graded(cardId: string, grades: number[]): ReviewEvent[] {
	return grades.map((grade, i) =>
		build.review({ id: `${cardId}-${i}`, cardId, grade, ts: new Date(Date.UTC(2026, 10, 1 + i, 8)).toISOString() })
	);
}

describe('lapsesByCard (#66)', () => {
	it('counts Again after the first review, per card (the card browser rule)', () => {
		const lapses = lapsesByCard([...graded('a', [1, 1, 3, 1]), ...graded('b', [3, 3])]);
		expect(lapses.get('a')).toBe(2);
		expect(lapses.get('b')).toBe(0);
	});
});

describe('markLeeches (#66)', () => {
	useStudyStoreMocks();

	it('tags and marks the card and its stored duplicates; returns them as they were', async () => {
		serve([vocab, dupe, other]);
		const before = await markLeeches(
			ctx.session.study,
			WORKSPACE_ID,
			[{ cardId: 'c-vocab-42', lapses: 8 }],
			DEFAULT_LEECH_POLICY,
			{ at: AT }
		);
		expect(
			writtenRows()
				.map((e) => e.key)
				.sort()
		).toEqual(['card:01DUPE', 'card:c-vocab-42']);
		expect(bodyOf('card:c-vocab-42')?.tags).toEqual(['leech']);
		expect(bodyOf('card:c-vocab-42')?.leech).toEqual({ at: AT, lapses: 8 });
		expect(bodyOf('card:c-vocab-42')?.suspended).toBeUndefined();
		expect(before.map((row) => row.id).sort()).toEqual(['01DUPE', 'c-vocab-42']);
	});

	it('suspends for the reason leech with the suspend action', async () => {
		serve([vocab]);
		await markLeeches(
			ctx.session.study,
			WORKSPACE_ID,
			[{ cardId: 'c-vocab-42', lapses: 8 }],
			{ threshold: 8, action: 'suspend' },
			{ at: AT }
		);
		expect(bodyOf('card:c-vocab-42')?.suspended).toEqual({ at: AT, reason: 'leech' });
	});

	it('writes nothing for a card the server already holds marked (another device acted)', async () => {
		serve([{ ...vocab, tags: ['leech'], leech: { at: AT, lapses: 8 } }]);
		const before = await markLeeches(
			ctx.session.study,
			WORKSPACE_ID,
			[{ cardId: 'c-vocab-42', lapses: 8 }],
			DEFAULT_LEECH_POLICY,
			{ at: AT }
		);
		expect(before).toEqual([]);
		expect(writtenRows()).toEqual([]);
	});

	it('writes nothing when the policy is off', async () => {
		serve([vocab]);
		expect(
			await markLeeches(ctx.session.study, WORKSPACE_ID, [{ cardId: 'c-vocab-42', lapses: 20 }], {
				threshold: 8,
				action: 'off'
			})
		).toEqual([]);
		expect(writtenRows()).toEqual([]);
	});
});

describe('catchUpLeeches (#66)', () => {
	useStudyStoreMocks();

	it('acts on every card at or over the threshold without a mark, in one push', async () => {
		serve([vocab, other]);
		const marked = await catchUpLeeches(
			ctx.session.study,
			WORKSPACE_ID,
			{
				cards: [vocab, other],
				reviews: [...graded('c-vocab-42', [3, ...Array(9).fill(1)]), ...graded('c-vocab-43', [3, 1, 1])],
				leechPolicy: undefined
			},
			{ at: AT }
		);
		expect(marked).toEqual([{ cardId: 'c-vocab-42', lapses: 9 }]);
		expect(writtenRows().map((e) => e.key)).toEqual(['card:c-vocab-42']);
	});

	it('does nothing (and reads nothing) when no card is due', async () => {
		serve([vocab]);
		const marked = await catchUpLeeches(ctx.session.study, WORKSPACE_ID, {
			cards: [vocab],
			reviews: graded('c-vocab-42', [1, 1, 1])
		});
		expect(marked).toEqual([]);
		expect(vi.mocked(fetch)).not.toHaveBeenCalled();
	});
});

describe('the policy row in the study data (#66)', () => {
	useStudyStoreMocks();

	it('is read from the user-global row; a bad row is the default', async () => {
		serve(
			[vocab],
			[pluginRow(LEECH_POLICY_KEY, { version: 1, threshold: 5, action: 'suspend' }, { workspaceId: null })]
		);
		expect((await loadStudyData(ctx.session.study, WORKSPACE_ID)).leechPolicy).toEqual({
			threshold: 5,
			action: 'suspend'
		});
		newSession(ctx);
		serve([vocab], [pluginRow(LEECH_POLICY_KEY, 'broken', { workspaceId: null })]);
		expect((await loadStudyData(ctx.session.study, WORKSPACE_ID)).leechPolicy).toEqual(DEFAULT_LEECH_POLICY);
	});

	it('is absent without a row', async () => {
		serve([vocab]);
		expect((await loadStudyData(ctx.session.study, WORKSPACE_ID)).leechPolicy).toBeUndefined();
	});
});
