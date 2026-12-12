// The card browser at 20,000 cards (#305), counted, not timed (the test
// conventions: docs/architecture/0005-test-conventions.md): building the rows
// is one pass over the reviews, a filter one pass over the rows, and the
// learner-day lookups of the due range are memoised per row. The timings are
// measured by browse.bench.ts (`npx vitest bench`) and recorded in the #305 plan.
import { describe, expect, it } from 'vitest';

import { BIG_CARDS, bigEnv, bigWorkspace } from '#lib/testing/bigWorkspace.ts';
import { buildRows, cardFacts } from './browseRows';
import { filterRows, parseQuery } from './query';
import type { RowSchedule } from './browseRows';

describe('the card browser at 20,000 cards', () => {
	const { cards, reviews, bases } = bigWorkspace();
	// A stand-in schedule per reviewed card (the decks data's index is the FSRS replay's).
	const index = new Map<string, RowSchedule>();
	cards.forEach((card, i) => {
		if (i % 4 !== 3)
			index.set(card.id, {
				due: new Date(Date.parse('2026-11-25T00:00:00Z') + (i % 20) * 86_400_000).toISOString(),
				state: i % 5 === 0 ? 1 : 2,
				stability: 3,
				difficulty: 5
			});
	});

	it('builds one row per card from one pass over the reviews', () => {
		const facts = cardFacts(reviews);
		const rows = buildRows({ cards, facts, index, bases, buried: new Set() });
		expect(rows).toHaveLength(BIG_CARDS);
		expect(facts.size).toBe(cards.filter((_, i) => i % 4 !== 3).length);
	});

	it('filters and sorts all of them; the due range asks the learner day once per card', () => {
		const rows = buildRows({ cards, facts: cardFacts(reviews), index, bases, buried: new Set() });
		const env = bigEnv();
		expect(filterRows(rows, parseQuery(''), env)).toHaveLength(BIG_CARDS);
		expect(filterRows(rows, parseQuery('lapses=1&tag=leech'), env).length).toBeGreaterThan(0);
		expect(filterRows(rows, parseQuery('q=meaning%2012'), env).length).toBeGreaterThan(0);
		const ranged = filterRows(rows, parseQuery('due=..7&sort=interval'), env);
		expect(ranged.length).toBeGreaterThan(0);
		expect(env.dayOfCalls).toBe(index.size);
		filterRows(rows, parseQuery('due=-3..3&sort=due'), env);
		expect(env.dayOfCalls).toBe(index.size);
	});
});
