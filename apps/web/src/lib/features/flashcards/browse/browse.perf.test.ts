// Timings of the card browser for a 20,000-card workspace (#305; the v0.10.0
// plan asks for them): building the rows, filtering and sorting. The bounds
// are loose (a slow CI machine must pass); the measured numbers are printed
// and recorded in docs/superpowers/plans/2026-11-30-305-card-browser.md.
import { describe, expect, it } from 'vitest';

import { scheduleIndex } from '../decks/deckStats';
import { DEFAULT_W } from '$lib/studycore/fsrsParams';
import { IDENTITY_CLOCK } from '$lib/studycore/studyClock';
import type { ReviewEvent, StudyCard, StudyCardKind } from '$lib/studycore/types';
import * as build from '$lib/testing/study';
import { buildRows, cardFacts, type RowBase } from './browseRows';
import { filterRows, parseQuery, type QueryEnv } from './query';

const CARDS = 20_000;
const KINDS: StudyCardKind[] = ['vocab', 'sentence', 'writing', 'tone', 'reverse'];
const DAY = 86_400_000;
const NOW = Date.parse('2026-11-30T12:00:00Z');

function workspace(): { cards: StudyCard[]; reviews: ReviewEvent[]; bases: Map<number, RowBase> } {
	const cards: StudyCard[] = [];
	const reviews: ReviewEvent[] = [];
	const bases = new Map<number, RowBase>();
	for (let i = 0; i < CARDS; i++) {
		const entryId = 1 + Math.floor(i / 2);
		const kind = KINDS[i % KINDS.length];
		const id = `c-${kind}-${entryId}-${i}`;
		cards.push({
			id,
			kind,
			entryId,
			written: `词${entryId}`,
			deckIds: [`d${i % 12}`],
			createdAt: new Date(NOW - (CARDS - i) * 60_000).toISOString(),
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
		// Three of four cards reviewed, 1 to 9 times each: about 75,000 reviews.
		if (i % 4 !== 3) {
			const n = 1 + (i % 9);
			for (let k = 0; k < n; k++) {
				reviews.push(
					build.review({ id: `r-${i}-${k}`, cardId: id, ts: new Date(NOW - (n - k) * 3 * DAY - (i % 1000) * 1000).toISOString(), grade: (i + k) % 7 === 0 ? 1 : 3 })
				);
			}
		}
	}
	return { cards, reviews, bases };
}

function time<T>(label: string, run: () => T, results: Record<string, number>): T {
	const start = performance.now();
	const out = run();
	results[label] = Math.round((performance.now() - start) * 10) / 10;
	return out;
}

describe('card browser timings at 20,000 cards', () => {
	it('builds, filters and sorts within the budget', () => {
		const ms: Record<string, number> = {};
		const { cards, reviews, bases } = workspace();
		const index = time('schedule index (FSRS replay, the decks data load)', () => scheduleIndex(cards, reviews, DEFAULT_W, IDENTITY_CLOCK), ms);
		const facts = time('facts (one pass over the reviews)', () => cardFacts(reviews), ms);
		const rows = time('rows (20,000)', () => buildRows({ cards, facts, index, bases, buried: new Set() }), ms);
		const env: QueryEnv = {
			now: NOW,
			today: '2026-11-30',
			dayOf: (t) => new Date(t).toISOString().slice(0, 10),
			vacationToday: false,
			deckName: (id) => `Deck ${id}`
		};
		const all = time('no filter, default sort (added)', () => filterRows(rows, parseQuery(''), env), ms);
		time('text search "meaning 12"', () => filterRows(rows, parseQuery('q=meaning%2012'), env), ms);
		time('state due + deck, sorted by due', () => filterRows(rows, parseQuery('state=due&deck=d3&sort=due&dir=asc'), env), ms);
		time('due range ..7 (learner days), sorted by interval', () => filterRows(rows, parseQuery('due=..7&sort=interval'), env), ms);
		time('lapses >= 2 + tag leech (the #66 leeches view)', () => filterRows(rows, parseQuery('lapses=2&tag=leech'), env), ms);
		time('sort by written, all rows', () => filterRows(rows, parseQuery('sort=written&dir=asc'), env), ms);
		time('sort by deck name, all rows', () => filterRows(rows, parseQuery('sort=deck'), env), ms);
		console.log(`card browser timings (${CARDS} cards, ${reviews.length} reviews), ms:\n${JSON.stringify(ms, null, 2)}`);
		expect(all).toHaveLength(CARDS);
		for (const [label, value] of Object.entries(ms)) {
			// The FSRS replay is the existing load's; everything the browser adds stays well under a second.
			if (!label.startsWith('schedule index')) expect(value, label).toBeLessThan(1500);
		}
	});
});
