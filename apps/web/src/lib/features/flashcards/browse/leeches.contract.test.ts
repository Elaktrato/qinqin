// docs/contracts/study/leeches.json `filter` (#66): the card browser's
// Leeches filter, `leech=1`.
import { describe, expect, it } from 'vitest';

import fixture from '../../../../../../../docs/contracts/study/leeches.json';
import type { StudyCard } from '#lib/studycore/types.ts';
import { makeRow, type BrowseRow } from './browseRows';
import { FILTERS, filterRows, parseQuery, writeQuery, type QueryEnv } from './query';

type FixtureRow = (typeof fixture.filter.rows)[number];

function rowOf(raw: FixtureRow): BrowseRow {
	const card: StudyCard = {
		id: raw.id,
		kind: 'vocab',
		entryId: Number(raw.id.slice(2)),
		deckIds: ['general'],
		createdAt: raw.createdAt,
		...(raw.tags.length > 0 ? { tags: raw.tags } : {}),
		...(raw.suspended !== null ? { suspended: { at: '2026-11-25T00:00:00Z', reason: raw.suspended } } : {})
	};
	return makeRow({
		card,
		base: null,
		schedule: { due: '2026-12-10T08:00:00Z', state: 2, stability: 1, difficulty: 5 },
		lastMs: Date.parse('2026-11-28T08:00:00Z'),
		lapses: raw.lapses,
		reviews: raw.lapses + 1,
		buried: false
	});
}

const env: QueryEnv = {
	now: Date.parse('2026-11-30T12:00:00Z'),
	today: '2026-11-30',
	dayOf: (ms) => new Date(ms).toISOString().slice(0, 10),
	vacationToday: false,
	deckName: (id) => id
};

describe('leeches contract: the Leeches filter', () => {
	it('is one entry of the filter table', () => {
		expect(FILTERS.filter((f) => f.param === fixture.filter.param)).toHaveLength(1);
	});
	for (const c of fixture.filter.parse) {
		it(`parse: ${c.name}`, () => {
			const q = parseQuery(c.search);
			expect(q.leech).toBe(c.leech);
			expect(writeQuery(q)).toBe(c.canonical);
			expect(parseQuery(c.canonical)).toEqual(q);
		});
	}
	const rows = fixture.filter.rows.map(rowOf);
	for (const c of fixture.filter.match) {
		it(`match: ${c.name}`, () => {
			expect(filterRows(rows, parseQuery(c.search), env).map((row) => row.card.id)).toEqual(c.expect);
		});
	}
});
