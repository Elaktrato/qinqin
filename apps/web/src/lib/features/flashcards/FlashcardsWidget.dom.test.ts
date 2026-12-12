import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));
vi.mock('#lib/goals/loadGoal.ts', () => ({ loadGoalStatus: vi.fn() }));

import type { GoalView } from '#lib/goals/loadGoal.ts';
import { loadGoalStatus } from '#lib/goals/loadGoal.ts';
import { levelProgress, xpFromReviews } from '#lib/studycore/exp.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import type { ReviewEvent } from '#lib/studycore/types.ts';
import FlashcardsWidget from './FlashcardsWidget.svelte';
import { defaultSetup } from './setup/setup';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const NO_GOAL: GoalView = {
	row: null,
	newer: false,
	today: {
		day: '2026-11-16',
		status: 'none',
		metric: null,
		target: null,
		amount: 0,
		fraction: 0,
		unavailable: false
	},
	streak: null,
	week: [],
	sources: [],
	limitsNew: 20,
	others: [],
	activityError: null
};

const WITH_GOAL: GoalView = {
	row: {
		version: 1,
		showStreak: true,
		history: [{ from: '2026-11-01', metric: 'activity:review', target: 50 }]
	},
	newer: false,
	today: {
		day: '2026-11-16',
		status: 'open',
		metric: 'activity:review',
		target: 50,
		amount: 32,
		fraction: 0.64,
		unavailable: false
	},
	streak: { current: 4, todayMet: false, capped: false },
	week: [],
	sources: [
		{
			type: 'review',
			feature: 'flashcards',
			unit: 'count'
		}
	],
	limitsNew: 20,
	others: [],
	activityError: null
};

const text = (el: HTMLElement) => el.textContent?.replace(/\s+/g, ' ').trim();

beforeEach(() => {
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'zh' } as never });
	vi.mocked(loadStudyHistory).mockResolvedValue({
		decks: [],
		cards: [],
		reviews: [],
		merged: 0,
		grammarRuns: [],
		courseEvents: []
	});
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

async function ready(): Promise<HTMLElement> {
	const { container } = render(FlashcardsWidget, { context: ctx.context });
	await screen.findByText(/days streak/);
	return container;
}

describe('FlashcardsWidget goal ring', () => {
	it('renders exactly as before without a goal', async () => {
		vi.mocked(loadGoalStatus).mockResolvedValue(NO_GOAL);
		const container = await ready();
		await new Promise((r) => setTimeout(r, 0));
		expect(text(container)).toBe(
			'Flashcards Nothing due today · Level 1 · 0 / 100 XP 🔥 0 days streak · study today to start one'
		);
		expect(screen.queryByRole('progressbar', { name: 'Daily goal' })).toBeNull();
	});

	it('above level 1 the XP line shows the XP into the level, not the cumulative total', async () => {
		// Twenty vocab reviews at grade 3, one on each of twenty learner days:
		// 20 × (10 base + 5 grade) + 20 × 10 daily bonus = 500 XP, which is
		// level 3 with 200 XP into a 300-XP level.
		const reviews: ReviewEvent[] = Array.from({ length: 20 }, (_, i) => ({
			id: `level-${i}`,
			workspaceId: 1,
			device: 'test',
			ts: new Date(Date.UTC(2026, 9, 30 + i, 12)).toISOString(),
			type: 'review',
			payload: { cardId: `c${i}`, mode: 'vocab', grade: 3 }
		}));
		vi.mocked(loadStudyHistory).mockResolvedValue({
			decks: [],
			cards: [],
			reviews,
			merged: 0,
			grammarRuns: [],
			courseEvents: []
		});
		vi.mocked(loadGoalStatus).mockResolvedValue(NO_GOAL);
		const total = xpFromReviews(reviews, ctx.session.zone.day().dayOf);
		const progress = levelProgress(total);
		expect(progress).toEqual({ level: 3, xpInto: 200, xpForNext: 300 });

		const container = await ready();
		const bar = screen.getByRole('progressbar', { name: 'Progress to the next level' });
		expect(bar.getAttribute('aria-valuenow')).toBe('200');
		expect(bar.getAttribute('aria-valuemax')).toBe('300');
		expect(text(container)).toContain('Level 3 · 200 / 300 XP');
		expect(text(container)).not.toContain('500 / 300');
	});

	it('shows the small ring and the goal streak beside the review streak', async () => {
		vi.mocked(loadGoalStatus).mockResolvedValue(WITH_GOAL);
		await ready();
		const ring = await screen.findByRole('progressbar', { name: 'Daily goal' });
		expect(ring.getAttribute('aria-valuetext')).toBe('32 of 50 flashcard reviews today');
		expect(screen.getByText('32/50')).toBeTruthy();
		expect(screen.getByText('Goal streak: 4 days')).toBeTruthy();
		expect(loadGoalStatus).toHaveBeenCalledWith(expect.anything(), 1, { force: false });
	});

	it('says "Goal reached" next to the small ring when met', async () => {
		vi.mocked(loadGoalStatus).mockResolvedValue({
			...WITH_GOAL,
			today: { ...WITH_GOAL.today, status: 'met', amount: 50, fraction: 1 }
		});
		await ready();
		await screen.findByRole('progressbar', { name: 'Daily goal' });
		expect(screen.getByText('Goal reached')).toBeTruthy();
	});

	it('has no goal streak line when the streak is hidden', async () => {
		vi.mocked(loadGoalStatus).mockResolvedValue({ ...WITH_GOAL, streak: null });
		await ready();
		await screen.findByRole('progressbar', { name: 'Daily goal' });
		expect(screen.queryByText(/Goal streak/)).toBeNull();
	});

	it('leaves the ring out when the activity request failed (offline)', async () => {
		vi.mocked(loadGoalStatus).mockResolvedValue({
			...WITH_GOAL,
			activityError: 'offline',
			today: { ...WITH_GOAL.today, status: 'none', amount: 0, fraction: 0, unavailable: true },
			streak: null
		});
		await ready();
		await waitFor(() => expect(loadGoalStatus).toHaveBeenCalled());
		await new Promise((r) => setTimeout(r, 0));
		expect(screen.queryByText("This goal's activity is no longer counted")).toBeNull();
		expect(screen.queryByRole('progressbar', { name: 'Daily goal' })).toBeNull();
	});

	it('keeps the widget when the goal fails to load', async () => {
		vi.mocked(loadGoalStatus).mockRejectedValue(new Error('offline'));
		const container = await ready();
		await waitFor(() => expect(loadGoalStatus).toHaveBeenCalled());
		await new Promise((r) => setTimeout(r, 0));
		expect(screen.queryByRole('progressbar', { name: 'Daily goal' })).toBeNull();
		expect(screen.queryByText(/offline/)).toBeNull();
		expect(screen.queryByRole('button', { name: 'Try again' })).toBeNull();
		expect(text(container)).toContain('Level 1');
	});
});

describe('FlashcardsWidget and the saved study setup', () => {
	it('counts the kinds of the saved setup: a tone card counts only when the setup studies tone', async () => {
		vi.mocked(loadGoalStatus).mockResolvedValue(NO_GOAL);
		const tone = {
			id: 'c-tone-5',
			kind: 'tone',
			entryId: 5,
			written: '好',
			entryKind: null,
			sentenceId: null,
			skipKinds: [],
			deckIds: ['general'],
			createdAt: '2026-01-01T00:00:00Z',
			extra: {}
		};
		vi.mocked(loadStudyHistory).mockResolvedValue({
			decks: [],
			cards: [tone],
			reviews: [],
			merged: 0,
			grammarRuns: [],
			courseEvents: []
		} as never);
		const container = await ready();
		await waitFor(() => expect(text(container)).toContain('Nothing due today'));
		cleanup();
		ctx.session.setups.update(1, { ...defaultSetup(), cardTypes: ['vocab', 'tone'] }).catch(() => undefined);
		const again = await ready();
		await waitFor(() => expect(text(again)).toMatch(/1 new left today/));
	});
});

describe('FlashcardsWidget counts what the session plans (#288)', () => {
	it('a word salad of a studied word counts as new only when the server says the word has a sentence', async () => {
		ctx = testContext({
			routes: {
				// The saved setup studies Vocab and Word Salad.
				'GET /api/rows': [
					{
						key: 'study-setup',
						userId: 1,
						workspaceId: 1,
						data: { ...defaultSetup(), cardTypes: ['vocab', 'sentence'] },
						version: 1,
						updatedAt: '2026-11-25T00:00:00Z',
						deletedAt: null
					}
				],
				'POST /api/study/eligibility': (body: unknown) => ({
					entries: Object.fromEntries(
						(body as { ids: number[] }).ids.map((id) => [String(id), id === 1 ? ['sentence'] : []])
					)
				})
			}
		});
		ctx.session.workspaces.set({
			list: [{ id: 1, language: 'ja', name: 'ja' } as never],
			current: { id: 1, language: 'ja', name: 'ja' } as never
		});
		vi.mocked(loadGoalStatus).mockResolvedValue(NO_GOAL);
		const card = (n: number, written: string) => ({
			id: `c-vocab-${n}`,
			kind: 'vocab',
			entryId: n,
			written,
			deckIds: ['general'],
			createdAt: '2026-01-01T00:00:00Z'
		});
		const studied = (n: number) => ({
			id: `r${n}`,
			workspaceId: 1,
			device: 'web',
			ts: new Date().toISOString(),
			type: 'review',
			payload: { cardId: `c-vocab-${n}`, mode: 'vocab', grade: 4 }
		});
		vi.mocked(loadStudyHistory).mockResolvedValue({
			decks: [],
			cards: [card(1, '学校'), card(2, '水')],
			reviews: [studied(1), studied(2)],
			merged: 0
		} as never);
		const { container } = render(FlashcardsWidget, { context: ctx.context });
		await waitFor(() => expect(text(container)).toMatch(/0 reviews · 1 new left today/));
	});
});

describe('FlashcardsWidget Study', () => {
	it("has no Study button of its own: Home's Study all and the bar's Study place open the modal (#487)", async () => {
		vi.mocked(loadGoalStatus).mockResolvedValue(NO_GOAL);
		await ready();
		expect(screen.queryByRole('link', { name: 'Study' })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Study' })).toBeNull();
	});
});
