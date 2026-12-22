// docs/contracts/study/bury.json (#359): "Not today" from the card menu buries a card until the learner's next day,
// stored as extra.buried; every planner reads it through buriedNow.
import { describe, expect, it } from 'vitest';

import fixture from '../../../../../docs/contracts/study/bury.json';
import { buriedNow } from '#lib/features/flashcards/session/siblings.ts';
import { studyDay } from '#lib/time/studyDay.ts';
import { BURIED_MEMBER, parseBury, withBury, type Bury } from './bury';
import { cardOf, cardRow, type CardBody } from './rows';
import type { StudyCard } from './types';

describe('bury contract: header', () => {
	it('names the member', () => {
		expect(fixture.version).toBe(1);
		expect(fixture.rule).toBe('study/bury');
		expect(fixture.member).toBe(`extra.${BURIED_MEMBER}`);
	});
});

describe('bury contract: parse', () => {
	for (const c of fixture.parse) {
		it(c.name, () => {
			expect(parseBury(c.value)).toEqual(c.expect);
		});
	}
});

describe('bury contract: write', () => {
	for (const c of fixture.write) {
		it(c.name, () => {
			const body = cardRow(c.card as unknown as StudyCard, c.stored as Record<string, unknown>);
			expect(body).toEqual(c.expect);
			const read = cardOf(body as CardBody);
			expect(read.buried).toEqual((c.card as { buried?: Bury }).buried);
		});
	}
});

describe('bury contract: buried', () => {
	for (const c of fixture.buried) {
		it(c.name, () => {
			const day = studyDay([{ zone: c.zone, from: null }]);
			const now = new Date(c.now);
			expect(day.dayOf(now.getTime())).toBe(c.today);
			const cards = (c.cards as unknown as StudyCard[]).map((card) => ({
				...card,
				deckIds: ['general'],
				createdAt: '2026-11-01T00:00:00Z'
			}));
			const { cardIds } = buriedNow({ cards, reviews: [], now, studyDay: day });
			expect([...cardIds].sort()).toEqual(c.buriedCardIds);
		});
	}
});

describe('withBury', () => {
	it('sets and clears the day', () => {
		const card: StudyCard = {
			id: 'c',
			kind: 'vocab',
			entryId: 1,
			deckIds: ['general'],
			createdAt: '2026-11-01T00:00:00Z'
		};
		expect(withBury(card, '2026-12-05').buried).toEqual({ day: '2026-12-05' });
		expect('buried' in withBury(withBury(card, '2026-12-05'), null)).toBe(false);
	});
});

describe('buriedExtra keeps what it does not write', () => {
	it('keeps other members of the stored bury and drops an old until for a one-day bury', () => {
		const card: StudyCard = {
			id: 'c',
			kind: 'vocab',
			entryId: 1,
			deckIds: ['general'],
			createdAt: '2026-11-01T00:00:00Z',
			buried: { day: '2026-12-20' }
		};
		const body = cardRow(card, { buried: { day: '2026-12-05', until: '2026-12-11', why: 'x' } });
		expect(body.extra.buried).toEqual({ why: 'x', day: '2026-12-20' });
	});
});
