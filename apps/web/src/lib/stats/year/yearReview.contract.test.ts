import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../docs/contracts/stats/year.json';
import type { ActivityCell } from '#lib/api/stats.ts';
import type { GrammarRun } from '#lib/studycore/grammarRuns.ts';
import type { ReviewEvent, ReviewGrade, StudyCard, StudyCardKind } from '#lib/studycore/types.ts';
import { studyDay } from '#lib/time/studyDay.ts';
import { yearReview, type YearReview } from './yearReview';
import { autoGrain, weekdayAverages, yearBuckets, type YearMetric } from './yearSeries';

interface Case {
	name: string;
	year: number;
	now: string;
	zone: string;
	workspace: number;
	cards: { id: string; entryId: number; written?: string }[];
	reviews: {
		id: string;
		cardId: string;
		ts: string;
		grade: number;
		mode?: string;
		durationMs?: number;
		workspace?: number;
	}[];
	grammar: string[];
	reads: { ts: string; bookId: number; seconds: number }[];
	cells: { day: string; workspace: number; type: string; points: number }[] | null;
	vacation: { start: string; end: string }[];
	expect: Record<string, unknown> & {
		hours: Record<string, number>;
		december?: unknown;
		series?: { metric: string; autoGrain: string; weeks?: unknown[]; months?: unknown[]; weekdays?: number[] };
	};
}

function run(c: Case): YearReview {
	const reviews: ReviewEvent[] = c.reviews.map((r) => ({
		id: r.id,
		workspaceId: r.workspace ?? c.workspace,
		device: 'd',
		ts: r.ts,
		type: 'review',
		payload: {
			cardId: r.cardId,
			mode: (r.mode ?? 'vocab') as StudyCardKind,
			grade: r.grade as ReviewGrade,
			...(r.durationMs === undefined ? {} : { meta: { durationMs: r.durationMs } })
		}
	}));
	const grammarRuns: GrammarRun[] = c.grammar.map((ts, i) => ({
		id: `g${i}`,
		workspaceId: c.workspace,
		ts,
		at: Date.parse(ts),
		point: 'p',
		packId: 'pack',
		lessonId: 'l',
		mode: 'lesson',
		score: 1,
		total: 1
	}));
	const cards: StudyCard[] = c.cards.map((card) => ({
		id: card.id,
		kind: 'vocab',
		entryId: card.entryId,
		deckIds: ['general'],
		createdAt: '2020-01-01T00:00:00Z',
		...(card.written === undefined ? {} : { written: card.written })
	}));
	const cells: ActivityCell[] | null =
		c.cells === null ? null : c.cells.map((cell) => ({ ...cell, raw: cell.points }));
	return yearReview({
		year: c.year,
		now: Date.parse(c.now),
		day: studyDay(c.zone === 'UTC' ? [] : [{ zone: c.zone, from: null }]),
		workspaceId: c.workspace,
		reviews,
		grammarRuns,
		events: c.reads.map((r) => ({
			ts: r.ts,
			type: 'read',
			workspaceId: c.workspace,
			payload: { bookId: r.bookId, seconds: r.seconds }
		})),
		cards,
		vacation: c.vacation,
		activity: cells === null ? null : { cells }
	});
}

describe('Your year (docs/contracts/stats/year.json)', () => {
	for (const c of fixture.cases as unknown as Case[]) {
		it(c.name, () => {
			const review = run(c);
			const { hours, december, series, ...rest } = c.expect;
			for (const [key, value] of Object.entries(rest)) {
				expect(review[key as keyof YearReview], key).toEqual(value);
			}
			const counted = Object.fromEntries(review.hours.flatMap((n, h) => (n > 0 ? [[String(h), n]] : [])));
			expect(counted).toEqual(hours);
			if (december !== undefined) {
				const { reviews, again, activeDays } = review.months[11];
				expect({ reviews, again, activeDays }).toEqual(december);
			}
			if (series !== undefined) {
				const metric = series.metric as YearMetric;
				const today = studyDay(c.zone === 'UTC' ? [] : [{ zone: c.zone, from: null }]).today(Date.parse(c.now));
				expect(autoGrain(review)).toBe(series.autoGrain);
				if (series.weeks) expect(yearBuckets(review, metric, 'week', today)).toEqual(series.weeks);
				if (series.months) expect(yearBuckets(review, metric, 'month', today)).toEqual(series.months);
				if (series.weekdays) expect(weekdayAverages(review, metric)).toEqual(series.weekdays);
			}
		});
	}
});
