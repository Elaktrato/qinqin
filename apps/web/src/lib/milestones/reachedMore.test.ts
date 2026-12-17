import { beforeEach, describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/milestones/achievements.json';
import { FAMILIES } from './catalogue';
import { reachedFromLog, type Reached } from './reached';
import { asFixture, decodeCase, type ReachedCase } from './testing/reachedCase';

// A fresh memo per test (record 0009: the session owns one).
let memo = new Map<string, Reached[]>();
beforeEach(() => {
	memo = new Map<string, Reached[]>();
});

const scope = new Set(fixture.families);
const cases = fixture.cases as unknown as ReachedCase[];

describe('milestones/achievements.json: the full list’s log families', () => {
	it('names every log family after course-graduated, in catalogue order', () => {
		const after = FAMILIES.slice(FAMILIES.findIndex((f) => f.family === 'grammar-lessons'))
			.filter((f) => f.source === 'log')
			.map((f) => f.family);
		expect(fixture.families).toEqual(after);
	});

	it.each(cases)('$name', (c) => {
		const d = decodeCase(c, scope);
		const got = reachedFromLog(memo, {
			reviews: d.reviews,
			events: d.events,
			cards: d.cards,
			deckIds: d.deckIds,
			day: d.day,
			vacation: d.vacation,
			now: d.now,
			families: d.families
		});
		expect(asFixture(got)).toEqual(c.expect);
	});
});
