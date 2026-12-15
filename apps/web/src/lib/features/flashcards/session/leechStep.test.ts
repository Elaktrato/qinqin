import { describe, expect, it } from 'vitest';

import { DEFAULT_LEECH_POLICY } from '#lib/studycore/leech.ts';
import type { ReviewEvent, StudyCard } from '#lib/studycore/types.ts';
import * as build from '#lib/testing/study.ts';
import { cardLapses, leechAtAnswer, sessionCopy, withMarks } from './leechStep';

const AT = '2026-11-30T10:00:00Z';
const card: StudyCard = {
	id: 'c-vocab-1',
	kind: 'vocab',
	entryId: 1,
	deckIds: ['general'],
	createdAt: '2026-11-01T00:00:00Z'
};

function graded(cardId: string, grades: number[]): ReviewEvent[] {
	return grades.map((grade, i) =>
		build.review({ id: `${cardId}-${i}`, cardId, grade, ts: new Date(Date.UTC(2026, 10, 1 + i, 8)).toISOString() })
	);
}

describe('the leech rule at an answer (#66)', () => {
	it("counts only the card's own lapses", () => {
		expect(cardLapses([...graded('c-vocab-1', [3, 1, 1]), ...graded('other', [3, 1, 1, 1])], 'c-vocab-1')).toBe(2);
	});

	it('is due at the eighth lapse, not at the seventh', () => {
		const seven = graded('c-vocab-1', [3, 1, 1, 1, 1, 1, 1, 1]);
		expect(leechAtAnswer(DEFAULT_LEECH_POLICY, card, seven)).toEqual({ due: false });
		const eight = graded('c-vocab-1', [3, 1, 1, 1, 1, 1, 1, 1, 1]);
		expect(leechAtAnswer(DEFAULT_LEECH_POLICY, card, eight)).toEqual({ due: true, lapses: 8 });
	});

	it('is not due again for the card the rule just acted on', () => {
		const eight = graded('c-vocab-1', [3, 1, 1, 1, 1, 1, 1, 1, 1]);
		const nine = graded('c-vocab-1', [3, 1, 1, 1, 1, 1, 1, 1, 1, 1]);
		for (const offline of [false, true]) {
			const after = sessionCopy(DEFAULT_LEECH_POLICY, card, 8, AT, offline);
			expect(leechAtAnswer(DEFAULT_LEECH_POLICY, after, nine)).toEqual({ due: false });
		}
		expect(leechAtAnswer(DEFAULT_LEECH_POLICY, undefined, eight)).toEqual({ due: false });
	});

	it('offline the copy only carries the mark; online the tag too', () => {
		expect(sessionCopy({ threshold: 8, action: 'suspend' }, card, 8, AT, true)).toEqual({
			...card,
			leech: { at: AT, lapses: 8 }
		});
		expect(sessionCopy({ threshold: 8, action: 'suspend' }, card, 8, AT, false)).toEqual({
			...card,
			tags: ['leech'],
			leech: { at: AT, lapses: 8 },
			suspended: { at: AT, reason: 'leech' }
		});
	});

	it("applies a catch-up to the page's cards", () => {
		const other = { ...card, id: 'c-vocab-2', entryId: 2 };
		const out = withMarks([card, other], [{ cardId: 'c-vocab-2', lapses: 9 }], DEFAULT_LEECH_POLICY, AT);
		expect(out[0]).toBe(card);
		expect(out[1]).toEqual({ ...other, tags: ['leech'], leech: { at: AT, lapses: 9 } });
	});
});
