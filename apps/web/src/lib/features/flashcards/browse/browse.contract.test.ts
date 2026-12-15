// docs/contracts/study/card-browser.json (#305): card tags, the reset mark,
// lapses, the filter query (parse, canonical form, matching, sorting) and the
// saved filters row.
import { describe, expect, it } from 'vitest';

import fixture from '../../../../../../../docs/contracts/study/card-browser.json';
import { cardOf, cardRow, type CardBody } from '#lib/studycore/rows.ts';
import { addTag, normalizeTag, parseTags, removeTag, TAG_MAX_LENGTH, TAGS_PER_CARD } from '#lib/studycore/tags.ts';
import { applyResets, parseReset } from '#lib/studycore/reset.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import * as build from '#lib/testing/study.ts';
import { lapsesOf } from './facts';
import { makeRow, type BrowseRow } from './browseRows';
import { filterRows, parseQuery, writeQuery, type QueryEnv } from './query';
import { CARD_FILTERS_KEY, MAX_FILTER_NAME, MAX_SAVED_FILTERS, parseSavedFilters } from './savedFilters';

describe('card browser contract: header', () => {
	it('names the members and the limits', () => {
		expect(fixture.version).toBe(1);
		expect(fixture.rule).toBe('study/card-browser');
		expect(fixture.members).toEqual({ tags: 'extra.tags', reset: 'extra.reset' });
		expect(fixture.tagLimits).toEqual({ maxLength: TAG_MAX_LENGTH, maxPerCard: TAGS_PER_CARD });
	});
});

describe('card browser contract: tags', () => {
	for (const c of fixture.tags.parse) it(`parse: ${c.name}`, () => expect(parseTags(c.value)).toEqual(c.expect));
	for (const c of fixture.tags.normalize)
		it(`normalize: ${c.name}`, () => expect(normalizeTag(c.input)).toEqual(c.expect));
	for (const c of fixture.tags.add) it(`add: ${c.name}`, () => expect(addTag(c.tags, c.tag)).toEqual(c.expect));
	for (const c of fixture.tags.remove)
		it(`remove: ${c.name}`, () => expect(removeTag(c.tags, c.tag)).toEqual(c.expect));
	for (const c of fixture.tags.write) {
		it(`write: ${c.name}`, () => {
			const body = cardRow(c.card as unknown as StudyCard, c.stored as Record<string, unknown>);
			expect(body).toEqual(c.expect);
			expect(cardOf(body as CardBody).tags).toEqual((c.card as { tags?: string[] }).tags);
		});
	}
});

describe('card browser contract: reset', () => {
	for (const c of fixture.reset.parse) it(`parse: ${c.name}`, () => expect(parseReset(c.value)).toEqual(c.expect));
	for (const c of fixture.reset.write) {
		it(`write: ${c.name}`, () => {
			const body = cardRow(c.card as unknown as StudyCard, c.stored as Record<string, unknown>);
			expect(body).toEqual(c.expect);
			const read = cardOf(body as CardBody);
			expect(read.reset).toEqual((c.card as { reset?: { at: string } }).reset);
		});
	}
	for (const c of fixture.reset.history) {
		it(`history: ${c.name}`, () => {
			const reviews = c.reviews.map((r) =>
				build.review({ id: r.id, cardId: r.cardId, ts: r.ts, grade: r.grade })
			);
			const cards = c.cards as unknown as StudyCard[];
			const out = applyResets(cards, reviews);
			const ids = new Set(cards.map((card) => card.id));
			const counted = out.filter((r) => ids.has(r.payload.cardId)).map((r) => r.id);
			const detached = out.filter((r) => !ids.has(r.payload.cardId)).map((r) => r.id);
			expect(counted.sort()).toEqual([...c.expect.counted].sort());
			expect(detached.sort()).toEqual([...c.expect.detached].sort());
			// Nothing is lost: EXP and streaks still count every review.
			expect(out).toHaveLength(reviews.length);
		});
	}
});

describe('card browser contract: lapses', () => {
	for (const c of fixture.lapses) it(c.name, () => expect(lapsesOf(c.grades)).toBe(c.expect));
});

type FixtureRow = (typeof fixture.query.rows)[number];

function rowOf(raw: FixtureRow): BrowseRow {
	const card: StudyCard = {
		id: raw.id,
		kind: raw.kind as StudyCard['kind'],
		entryId: raw.entryId,
		written: raw.written,
		deckIds: raw.deckIds,
		createdAt: raw.createdAt,
		...(raw.tags.length > 0 ? { tags: raw.tags } : {}),
		...(raw.suspended ? { suspended: { at: '2026-11-25T00:00:00Z', reason: 'manual' } } : {})
	};
	return makeRow({
		card,
		base: { readings: raw.readings, glosses: raw.glosses, levels: raw.levels },
		schedule:
			raw.schedule === null
				? null
				: { due: raw.schedule.due, state: raw.schedule.state, stability: 1, difficulty: 5 },
		lastMs: raw.lastReview === null ? null : Date.parse(raw.lastReview),
		lapses: raw.lapses,
		reviews: raw.lastReview === null ? 0 : 1,
		buried: raw.buried
	});
}

const env: QueryEnv = {
	now: Date.parse(fixture.query.now),
	today: fixture.query.today,
	dayOf: (ms) => new Date(ms).toISOString().slice(0, 10),
	vacationToday: false,
	deckName: (id) => fixture.query.decks.find((d) => d.id === id)?.name ?? id
};

describe('card browser contract: query parse and canonical form', () => {
	for (const c of fixture.query.parse) {
		it(c.name, () => {
			const q = parseQuery(c.search);
			expect(q).toEqual(c.expect);
			expect(writeQuery(q)).toBe(c.canonical);
			// The canonical form reads back as the same query.
			expect(parseQuery(c.canonical)).toEqual(c.expect);
		});
	}
});

describe('card browser contract: matching and sorting', () => {
	const rows = fixture.query.rows.map(rowOf);
	for (const c of [...fixture.query.match, ...fixture.query.sort]) {
		it(c.name, () => {
			expect(filterRows(rows, parseQuery(c.search), env).map((row) => row.card.id)).toEqual(c.expect);
		});
	}
});

describe('card browser contract: saved filters', () => {
	it('names the row and its limits', () => {
		expect(fixture.savedFilters.key).toBe(CARD_FILTERS_KEY);
		expect(fixture.savedFilters.scope).toBe('workspace');
		expect(fixture.savedFilters.limits.maxFilters).toBe(MAX_SAVED_FILTERS);
		expect(fixture.savedFilters.limits.maxName).toBe(MAX_FILTER_NAME);
	});
	for (const c of fixture.savedFilters.parse) it(c.name, () => expect(parseSavedFilters(c.data)).toEqual(c.expect));
});
