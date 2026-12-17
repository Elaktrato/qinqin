// A 20,000-card workspace for the card browser's scale test and timings
// (#305): five card kinds over 10,000 words in 12 decks, three of four cards
// reviewed 1 to 9 times (about 75,000 reviews), some tagged `leech`, some
// suspended, every entry with a reading, two glosses and a level.

import type { ReviewEvent, StudyCard, StudyCardKind } from '#lib/studycore/types.ts';
import * as build from '#lib/testing/study.ts';
import type { QueryEnv } from '#lib/features/flashcards/browse/query.ts';
import type { RowBase } from '#lib/features/flashcards/browse/browseRows.ts';
import { studyDay } from '#lib/time/studyDay.ts';

export const BIG_CARDS = 20_000;
export const BIG_NOW = Date.parse('2026-11-30T12:00:00Z');
const KINDS: StudyCardKind[] = ['vocab', 'sentence', 'writing', 'tone', 'reverse'];
const DAY = 86_400_000;

export interface BigWorkspace {
	cards: StudyCard[];
	reviews: ReviewEvent[];
	bases: Map<number, RowBase>;
}

/**
 * A large synthetic workspace (BIG_CARDS cards by default) with reviews and entry bases, for scale tests and timings
 * (#305).
 */
export function bigWorkspace(n = BIG_CARDS): BigWorkspace {
	const cards: StudyCard[] = [];
	const reviews: ReviewEvent[] = [];
	const bases = new Map<number, RowBase>();
	for (let i = 0; i < n; i++) {
		const entryId = 1 + Math.floor(i / 2);
		const kind = KINDS[i % KINDS.length];
		const id = `c-${kind}-${entryId}-${i}`;
		cards.push({
			id,
			kind,
			entryId,
			written: `词${entryId}`,
			deckIds: [`d${i % 12}`],
			createdAt: new Date(BIG_NOW - (n - i) * 60_000).toISOString(),
			...(i % 50 === 0 ? { tags: ['leech'] } : {}),
			...(i % 97 === 0 ? { suspended: { at: '2026-11-01T00:00:00Z', reason: 'manual' } } : {})
		});
		if (!bases.has(entryId)) {
			bases.set(entryId, {
				readings: [{ value: `ci${entryId % 400}`, plain: `ci${entryId % 400}` }],
				glosses: [`meaning ${entryId}`, `sense ${entryId % 300}`],
				levels: [`HSK 3.0:${1 + (entryId % 9)}`]
			});
		}
		if (i % 4 !== 3) {
			const reps = 1 + (i % 9);
			for (let k = 0; k < reps; k++) {
				const ts = new Date(BIG_NOW - (reps - k) * 3 * DAY - (i % 1000) * 1000).toISOString();
				reviews.push(build.review({ id: `r-${i}-${k}`, cardId: id, ts, grade: (i + k) % 7 === 0 ? 1 : 3 }));
			}
		}
	}
	return { cards, reviews, bases };
}

/** The query environment of the big workspace; `dayOf` counts its calls. */
export function bigEnv(): QueryEnv & { dayOfCalls: number } {
	const day = studyDay([]);
	const env = {
		now: BIG_NOW,
		today: '2026-11-30',
		dayOfCalls: 0,
		dayOf: (ms: number): string => {
			env.dayOfCalls++;
			return day.dayOf(ms);
		},
		vacationToday: false,
		deckName: (id: string) => `Deck ${id}`
	};
	return env;
}
