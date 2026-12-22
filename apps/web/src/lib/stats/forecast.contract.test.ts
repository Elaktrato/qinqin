// docs/contracts/stats/forecast.json: the review forecast rule (#304) on given
// schedules. The replay and the session's own counts are checked in
// forecast.sessions.test.ts.

import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/stats/forecast.json';
import { studyDay } from '#lib/time/studyDay.ts';
import type { LimitPair } from '#lib/studycore/limits.ts';
import { forecastDays, joinSentences, type ForecastCard } from './forecast';

describe('joinSentences (the forecast summary line)', () => {
	it('separates sentences with a space, but none after a full-width full stop', () => {
		expect(
			joinSentences(['7 reviews in the next 30 days, 3 of them today.', 'Plus 3 new cards at your daily limits.'])
		).toBe('7 reviews in the next 30 days, 3 of them today. Plus 3 new cards at your daily limits.');
		expect(
			joinSentences(['今後30日間の復習は7回、うち今日は3回です。', 'ほかに、新規カードが3枚出題されます。'])
		).toBe('今後30日間の復習は7回、うち今日は3回です。ほかに、新規カードが3枚出題されます。');
		expect(joinSentences(['Nur ein Satz.', ''])).toBe('Nur ein Satz.');
	});
});

interface FixtureCard {
	id: string;
	deckIds: string[];
	createdAt: string;
	suspended?: boolean;
	restUntil?: string;
	schedule: { due: string; state: number; stability: number } | null;
}

interface Case {
	name: string;
	now: string;
	zone: string;
	days: number;
	decks: string[];
	limits: { workspace: Partial<LimitPair> | null; decks: Record<string, Partial<LimitPair>> };
	newDone: Record<string, number>;
	vacation: { start: string; end: string }[];
	buried: string[];
	cards: FixtureCard[];
	expect: {
		overdue: number;
		vacation: string[];
		days: Record<string, { learning: number; young: number; mature: number; new: number }>;
	};
}

function cardOf(c: FixtureCard): ForecastCard {
	return {
		id: c.id,
		deckIds: c.deckIds,
		createdAt: c.createdAt,
		schedule: c.schedule,
		...(c.restUntil === undefined ? {} : { restUntil: c.restUntil }),
		...(c.suspended === true ? { suspended: { at: '2026-11-01T00:00:00Z', reason: 'manual' } } : {})
	};
}

describe('docs/contracts/stats/forecast.json', () => {
	it('is the stats/forecast rule', () => {
		expect(fixture.rule).toBe('stats/forecast');
		expect(fixture.cases.length).toBeGreaterThanOrEqual(7);
	});

	for (const c of fixture.cases as unknown as Case[]) {
		it(c.name, () => {
			const out = forecastDays({
				cards: c.cards.map(cardOf),
				now: Date.parse(c.now),
				day: studyDay([{ zone: c.zone, from: null }]),
				vacation: c.vacation,
				limits: {
					workspace: c.limits.workspace,
					decks: c.limits.decks,
					existingDecks: new Set(['general', ...c.decks])
				},
				newDone: new Map(Object.entries(c.newDone)),
				buried: new Set(c.buried),
				days: c.days
			});
			expect(out.days).toHaveLength(c.days);
			expect(out.days[0].today).toBe(true);
			expect(out.days.slice(1).every((d) => !d.today)).toBe(true);
			expect(out.overdue).toBe(c.expect.overdue);
			expect(out.days.filter((d) => d.vacation).map((d) => d.day)).toEqual(c.expect.vacation);
			const nonEmpty = Object.fromEntries(
				out.days
					.filter((d) => d.learning + d.young + d.mature + d.fresh > 0)
					.map((d) => [d.day, { learning: d.learning, young: d.young, mature: d.mature, new: d.fresh }])
			);
			expect(nonEmpty).toEqual(c.expect.days);
		});
	}
});
