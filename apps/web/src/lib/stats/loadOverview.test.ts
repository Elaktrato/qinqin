// loadOverview (#363): the overview reads the same numbers as the summary rules, and its donut counts the map's set
// with the map's own pass (so the donut and the Characters view agree).
import { describe, expect, it, vi, beforeEach } from 'vitest';
import { testContext } from '#lib/testing/context.ts';
import * as build from '#lib/testing/study.ts';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));
vi.mock('#lib/api/stats.ts', () => ({ fetchActivity: vi.fn() }));
vi.mock('#lib/api/characters.ts', () => ({ fetchCharacters: vi.fn() }));
vi.mock('#lib/api/schemes.ts', () => ({ fetchSchemeCharacters: vi.fn(), getSchemes: vi.fn() }));
vi.mock('#lib/studycore/mastery.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/mastery.ts')>()),
	masteryForChars: vi.fn()
}));

import { fetchActivity } from '#lib/api/stats.ts';
import { fetchCharacters } from '#lib/api/characters.ts';
import { fetchSchemeCharacters, getSchemes } from '#lib/api/schemes.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { masteryForChars, type CharMastery } from '#lib/studycore/mastery.ts';
import { cellStates, masteryGlyphs, sectionStats } from '#lib/studycore/charGroups.ts';
import { loadOverview } from '#lib/stats/loadOverview.ts';
import { downCount, mapSet } from '#lib/stats/mapSet.ts';
import { readMasteryMap } from '#lib/stats/mapGrading.ts';
import { reviewsPerDay, summaryNumbers } from '#lib/stats/summary.ts';

const CHARS = [
	{ i: 1, c: '一', t: 1 },
	{ i: 2, c: '二', t: 1 },
	{ i: 3, c: '三', t: 1 },
	{ i: 4, c: '四', t: 1 },
	{ i: 5, c: '五', t: 1 }
];
const SCORES = [0, 10, 30, 70, 90];
const HSK = [
	{
		id: 7,
		name: 'HSK 3.0 (characters)',
		unit: 'character',
		language: 'zh',
		packId: 'hsk-chars',
		levels: [
			{ id: 70, name: 'HSK 1', ord: 0 },
			{ id: 71, name: 'HSK 2', ord: 1 }
		]
	}
];
const MEMBERS = [
	{ levelId: 70, name: 'HSK 1', chars: new Set(['一', '二']) },
	{ levelId: 71, name: 'HSK 2', chars: new Set(['三', '四']) }
];
const NOW = Date.parse('2026-12-03T10:00:00Z');
const REVIEWS = [
	build.review({ cardId: 'c1', ts: '2026-12-01T09:00:00Z', grade: 3 }),
	build.review({ cardId: 'c1', ts: '2026-12-03T09:00:00Z', grade: 3 })
].map((r) => ({ ...r, workspaceId: 1, payload: { ...r.payload, meta: { durationMs: 30_000 } } }));

function mastery(): Map<string, CharMastery> {
	return new Map(CHARS.map((char, i) => [char.c, { score: SCORES[i], stage: 'none', reviewedCards: 1 }]));
}

let ctx = testContext();
beforeEach(() => {
	ctx = testContext();
	vi.mocked(loadStudyHistory).mockResolvedValue(
		build.history({ cards: [build.card({ id: 'c1' })], reviews: REVIEWS })
	);
	vi.mocked(fetchActivity).mockResolvedValue({
		from: '2026-11-30',
		to: '2026-12-03',
		timeZone: 'UTC',
		sources: [
			{ type: 'review', feature: 'flashcards', unit: 'count' },
			{ type: 'read', feature: 'reader', unit: 'seconds' }
		],
		cells: [
			{ day: '2026-12-01', workspace: 1, type: 'review', points: 1, raw: 1 },
			{ day: '2026-12-02', workspace: 1, type: 'read', points: 3, raw: 600 },
			{ day: '2026-12-02', workspace: 2, type: 'read', points: 9, raw: 9000 }
		]
	});
	vi.mocked(fetchCharacters).mockResolvedValue({ chars: CHARS, count: CHARS.length });
	vi.mocked(getSchemes).mockResolvedValue(HSK);
	vi.mocked(fetchSchemeCharacters).mockResolvedValue(MEMBERS);
	vi.mocked(masteryForChars).mockReturnValue(mastery());
});

describe('loadOverview', () => {
	it('reads the summary numbers and the reviews series of the summary rules', async () => {
		const view = await loadOverview(
			ctx.session,
			{ id: 1, language: 'zh', settings: {} },
			{ flashcards: true, now: NOW }
		);
		const data = await loadStudyHistory(ctx.session.study, 1);
		const day = ctx.session.zone.day();
		expect(view.reviews?.series).toEqual(reviewsPerDay({ workspaceId: 1, now: NOW, day, reviews: data.reviews }));
		expect(view.reviews?.average).toBe(0);
		expect(view.numbers?.streak).toBe(
			summaryNumbers({
				workspaceId: 1,
				now: NOW,
				day,
				cards: data.cards,
				decks: [],
				reviews: data.reviews,
				w: [],
				kinds: []
			}).streak
		);
	});

	it('time this week: flashcards answer time and this workspace’s reading, from Monday', async () => {
		const view = await loadOverview(
			ctx.session,
			{ id: 1, language: 'zh', settings: {} },
			{ flashcards: true, now: NOW }
		);
		expect(view.week.areas).toEqual([
			{ area: 'flashcards', seconds: 60 },
			{ area: 'reading', seconds: 600 }
		]);
	});

	it('the month without a goal: studied days of the days so far', async () => {
		const view = await loadOverview(
			ctx.session,
			{ id: 1, language: 'zh', settings: {} },
			{ flashcards: true, now: NOW }
		);
		expect(view.month.month).toBe('2026-12');
		expect(view.month.goal).toBe(false);
		expect(view.month.line).toEqual({ done: 2, of: 3 });
	});

	it('the donut counts the map’s set with the map’s own pass', async () => {
		const settings = { masteryMap: { grading: 'pack:hsk-chars' } };
		const view = await loadOverview(
			ctx.session,
			{ id: 1, language: 'zh', settings },
			{ flashcards: true, now: NOW }
		);
		const set = mapSet({
			language: 'zh',
			chars: CHARS,
			schemes: HSK,
			settings: readMasteryMap(settings),
			members: MEMBERS
		});
		const map = sectionStats(
			cellStates(set.chars!, masteryForChars(masteryGlyphs(set.chars!), [], [], new Date(NOW), [], {} as never))
		);
		expect(view.donut?.label).toBe('HSK 3.0 (characters)');
		expect(view.donut?.stats).toEqual(map);
		expect(view.donut?.stats.total).toBe(4);
		expect(downCount(view.donut!.stats.byStage)).toBe(1);
	});

	it('flashcards off: no numbers and no reviews line; another language: no donut', async () => {
		const view = await loadOverview(
			ctx.session,
			{ id: 1, language: 'es', settings: {} },
			{ flashcards: false, now: NOW }
		);
		expect(view.numbers).toBeNull();
		expect(view.reviews).toBeNull();
		expect(view.donut).toBeNull();
		expect(fetchCharacters).not.toHaveBeenCalled();
	});

	it('a failed activity request leaves reading out and says so', async () => {
		vi.mocked(fetchActivity).mockRejectedValue(new Error('offline'));
		const view = await loadOverview(
			ctx.session,
			{ id: 1, language: 'zh', settings: {} },
			{ flashcards: true, now: NOW }
		);
		expect(view.activityFailed).toBe(true);
		expect(view.week.areas).toEqual([{ area: 'flashcards', seconds: 60 }]);
	});
});
