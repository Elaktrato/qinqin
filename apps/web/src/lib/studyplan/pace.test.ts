// docs/contracts/studyplan/pace.json: the study plan's pace and progress (#226).

import { describe, expect, it } from 'vitest';

import fixture from '../../../../../docs/contracts/studyplan/pace.json';
import {
	AHEAD_DAYS,
	HEAVY_REVIEWS_PER_DAY,
	HEAVY_WORDS_PER_DAY,
	MAX_PROJECTION_DAYS,
	RECENT_DAYS,
	REVIEWS_PER_NEW_WORD,
	planPace,
	type PaceInput
} from './pace';

describe('studyplan/pace', () => {
	it('uses the contract constants', () => {
		expect({
			recentDays: RECENT_DAYS,
			aheadDays: AHEAD_DAYS,
			reviewsPerNewWord: REVIEWS_PER_NEW_WORD,
			heavyWordsPerDay: HEAVY_WORDS_PER_DAY,
			heavyReviewsPerDay: HEAVY_REVIEWS_PER_DAY,
			maxProjectionDays: MAX_PROJECTION_DAYS
		}).toEqual(fixture.constants);
	});

	for (const c of fixture.cases) {
		it(c.name, () => {
			expect(planPace(c.input as unknown as PaceInput)).toEqual(c.expect);
		});
	}
});
