// Timings of the card browser for a 20,000-card workspace (#305; the v0.10.0
// plan asks for them). Not part of `vitest run` (the unit tests count
// operations instead: browse.scale.test.ts); run with
//   npx vitest bench --run src/lib/features/flashcards/browse/browse.bench.ts
// and record the means in docs/superpowers/plans/2026-11-30-305-card-browser.md.
import { describe, test } from 'vitest';

import { DEFAULT_W } from '#lib/studycore/fsrsParams.ts';
import { IDENTITY_CLOCK } from '#lib/studycore/studyClock.ts';
import { bigEnv, bigWorkspace } from '#lib/testing/bigWorkspace.ts';
import { scheduleIndex } from '#lib/studycore/scheduler.ts';
import { buildRows, cardFacts } from './browseRows';
import { filterRows, parseQuery } from './query';

const { cards, reviews, bases } = bigWorkspace();
const index = scheduleIndex(cards, reviews, DEFAULT_W, IDENTITY_CLOCK);
const facts = cardFacts(reviews);
const rows = buildRows({ cards, facts, index, bases, buried: new Set() });
const env = bigEnv();
const opts = () => ({ iterations: 10, time: 0 });

// Vitest 5: bench is a fixture of the test context, and a benchmark runs when its run() is awaited.
describe('loading (once per load)', () => {
	test('schedule index: the FSRS replay of the decks data (existing)', async ({ bench }) => {
		await bench(
			'schedule index: the FSRS replay of the decks data (existing)',
			() => void scheduleIndex(cards, reviews, DEFAULT_W, IDENTITY_CLOCK)
		).run({
			iterations: 3,
			time: 0
		});
	});
	test('facts: one pass over the reviews', async ({ bench }) => {
		await bench('facts: one pass over the reviews', () => void cardFacts(reviews)).run(opts());
	});
	test('rows: 20,000', async ({ bench }) => {
		await bench('rows: 20,000', () => void buildRows({ cards, facts, index, bases, buried: new Set() })).run(
			opts()
		);
	});
});

describe('filter and sort (per change of the address)', () => {
	for (const [name, query] of [
		['no filter, newest first', ''],
		['text "meaning 12"', 'q=meaning%2012'],
		['due + deck, sorted by due', 'state=due&deck=d3&sort=due&dir=asc'],
		['due range ..7, sorted by interval', 'due=..7&sort=interval'],
		['lapses >= 2 + tag leech (the leeches view)', 'lapses=2&tag=leech'],
		['all, sorted by written form', 'sort=written&dir=asc'],
		['all, sorted by deck name', 'sort=deck']
	] as const) {
		const q = parseQuery(query);
		test(name, async ({ bench }) => {
			await bench(name, () => void filterRows(rows, q, env)).run(opts());
		});
	}
});
