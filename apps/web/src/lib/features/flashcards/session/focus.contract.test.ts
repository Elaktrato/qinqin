// docs/contracts/study/focus.json (#76): what a focus session plans: the
// weakest characters (the map's strength) and their words' weakest cards, or
// the leeches; reviewed, not suspended, not buried cards of the chosen types.
import { describe, expect, it } from 'vitest';

import fixture from '../../../../../../../docs/contracts/study/focus.json';
import type { StudyEvent } from '#lib/events/index.ts';
import { reviewsOf } from '#lib/studycore/readModel.ts';
import type { Schedule } from '#lib/studycore/scheduler.ts';
import { MASTERY_THRESHOLD } from '#lib/studycore/mastery.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import { studyDay } from '#lib/time/studyDay.ts';
import {
	DEFAULT_FOCUS_SIZE,
	FOCUS_SIZES,
	FOCUS_SOURCES,
	focusCandidates,
	planFocus,
	suspendedLeeches,
	weakCharacters,
	type FocusRequest
} from './focusPlan';

const cards = fixture.cards as unknown as StudyCard[];
const stored = fixture.schedules as Record<string, { due: string; stability: number } | null>;
const scheduleOf = (id: string): Schedule | null => {
	const s = stored[id] ?? null;
	return s === null ? null : { due: s.due, stability: s.stability, difficulty: 5, state: 2 };
};

describe('focus contract: header', () => {
	it('names the rule, the sources, the sizes and the threshold', () => {
		expect(fixture.rule).toBe('study/focus');
		expect(fixture.sources).toEqual(FOCUS_SOURCES);
		expect(fixture.sizes).toEqual(FOCUS_SIZES);
		expect(fixture.defaultSize).toBe(DEFAULT_FOCUS_SIZE);
		expect(fixture.masteryThreshold).toBe(MASTERY_THRESHOLD);
	});
});

describe('focus contract: weak characters', () => {
	it(fixture.weak.note, () => {
		expect(weakCharacters(cards, scheduleOf)).toEqual(fixture.weak.expect);
	});
});

describe('focus contract: plan', () => {
	for (const c of fixture.plan) {
		it(c.name, () => {
			const input = {
				request: c.request as unknown as FocusRequest,
				cards,
				scheduleOf,
				reviews: reviewsOf(7, c.events as unknown as StudyEvent[]),
				now: new Date(c.now),
				day: studyDay(c.zone === 'UTC' ? [] : [{ zone: c.zone, from: null }])
			};
			expect(focusCandidates(input).map((card) => card.id)).toEqual(c.candidates);
			const want = (c as { expect?: string[] }).expect ?? c.candidates;
			const planned = planFocus({ ...input, seed: 76 }).map((card) => card.id);
			expect([...planned].sort()).toEqual([...want].sort());
			// The same seed plans the same order (a reload keeps it).
			expect(planFocus({ ...input, seed: 76 }).map((card) => card.id)).toEqual(planned);
			const suspended = (c as { suspendedLeeches?: number }).suspendedLeeches;
			if (suspended !== undefined) expect(suspendedLeeches(cards, input.request.kinds)).toBe(suspended);
		});
	}
});
