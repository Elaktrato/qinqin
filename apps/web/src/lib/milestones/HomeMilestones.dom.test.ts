import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { StudyDays } from '#lib/time/studyDays.ts';
import { studyDay as studyDayOf } from '#lib/time/studyDay.ts';
import { EventLog, type StudyEvent } from '#lib/events/index.ts';
import { studyContext, type Route, type TestContext } from '#lib/testing/context.ts';
import * as build from '#lib/testing/study.ts';
import type { ReviewEvent, StudyHistory } from '#lib/studycore/types.ts';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));
vi.mock('#lib/studycore/commands/keyed.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/commands/keyed.ts')>()),
	saveSeenMilestones: vi.fn()
}));

import { loadStudyHistory } from '#lib/studycore/data.ts';
import { saveSeenMilestones } from '#lib/studycore/commands/keyed.ts';
import HomeMilestones from './HomeMilestones.svelte';

// Home's milestones card and "Hide" (owner request 2026-12-08): hidden in one workspace, the card stays away in the
// others and after a remount, and comes back only for a milestone reached after the hide.

const SHARED_DAY = studyDayOf([]);
const NOW = Date.parse('2026-12-08T12:00:00Z');
const DAY = 86_400_000;
const WS_A = { id: 3, language: 'zh', name: 'A' } as never;
const WS_B = { id: 4, language: 'ja', name: 'B' } as never;

/** 100 reviews over the 10 days before NOW in one workspace (reviews:100, words-studied:10, streaks, days-active:10). */
function reviews(ws: number): ReviewEvent[] {
	return Array.from({ length: 100 }, (_, i) =>
		build.review({
			id: `r${ws}-${String(i).padStart(4, '0')}`,
			workspaceId: ws,
			ts: new Date(NOW - (10 - Math.floor(i / 10)) * DAY + (i % 10) * 60_000).toISOString(),
			cardId: `c-vocab-${(i % 10) + 1}`
		})
	);
}

function history(ws: number): StudyHistory {
	return build.history({
		cards: Array.from({ length: 10 }, (_, i) =>
			build.card({ id: `c-vocab-${i + 1}`, entryId: i + 1, createdAt: 't' })
		),
		reviews: reviews(ws)
	});
}

let row: unknown;
let events: Map<number, StudyEvent[]>;
let ctx: TestContext;
const routes: Record<string, Route> = {
	'GET /api/rows': () =>
		row === null
			? []
			: [
					{
						key: 'home-prompts',
						userId: 1,
						workspaceId: null,
						data: row,
						version: 1,
						updatedAt: '2026-12-08T00:00:00Z',
						deletedAt: null
					}
				],
	'PUT /api/rows/home-prompts': (body) => {
		row = body;
		return {
			key: 'home-prompts',
			userId: 1,
			workspaceId: null,
			data: body,
			version: 1,
			updatedAt: '2026-12-08T00:00:00Z',
			deletedAt: null
		};
	}
};

function newContext(current: never): TestContext {
	const next = studyContext({ routes });
	next.session.workspaces.set({ list: [WS_A, WS_B], current });
	next.session.features.set({ list: [], status: 'ready' });
	return next;
}

// Home shows the milestones as its compact prompt line (design review 2026-12-29).
const card = () => document.querySelector('[data-testid="milestone-card"]');

beforeEach(() => {
	vi.useFakeTimers({ toFake: ['Date'] });
	vi.setSystemTime(NOW);
	localStorage.clear();
	row = null;
	events = new Map();
	vi.spyOn(StudyDays.prototype, 'day').mockImplementation((() => SHARED_DAY) as never);
	vi.spyOn(StudyDays.prototype, 'effectiveHistory').mockImplementation((() => []) as never);
	vi.spyOn(StudyDays.prototype, 'onChange').mockImplementation((() => () => {}) as never);
	vi.spyOn(EventLog.prototype, 'load').mockImplementation((async (ws: number) => events.get(ws) ?? []) as never);
	vi.mocked(loadStudyHistory).mockImplementation((async (_study: unknown, ws: number) => history(ws)) as never);
	vi.mocked(saveSeenMilestones).mockResolvedValue('done');
	ctx = newContext(WS_A);
});
afterEach(() => {
	cleanup();
	vi.useRealTimers();
	vi.restoreAllMocks();
});

async function settled(): Promise<void> {
	await new Promise((r) => setTimeout(r, 20));
}

describe('HomeMilestones: Hide is remembered for the person', () => {
	it('hidden in one workspace: not back in another, nor after a remount; back only for a newer milestone', async () => {
		render(HomeMilestones, { context: ctx.context });
		await waitFor(() => expect(card()).not.toBeNull());
		await fireEvent.click(screen.getByRole('button', { name: 'Dismiss' }));
		expect(card()).toBeNull();
		await waitFor(() => expect(row).toEqual({ version: 1, milestonesHiddenAt: '2026-12-08T12:00:00.000Z' }));

		// Workspace B has its own unseen milestones, all reached before the hide.
		ctx.session.workspaces.set({ list: [WS_A, WS_B], current: WS_B });
		await waitFor(() => expect(loadStudyHistory).toHaveBeenCalledWith(expect.anything(), 4));
		await settled();
		expect(card()).toBeNull();

		// A remount in a new session (a reload): the row keeps it away.
		cleanup();
		localStorage.clear();
		ctx = newContext(WS_B);
		render(HomeMilestones, { context: ctx.context });
		await waitFor(() => expect(loadStudyHistory).toHaveBeenCalledTimes(3));
		await settled();
		expect(card()).toBeNull();

		// A day later, a first journal entry in B: a milestone newer than the hide, and only that one is named.
		cleanup();
		vi.setSystemTime(NOW + DAY);
		events.set(4, [
			{
				id: 'j1',
				workspaceId: 4,
				device: 'web',
				ts: new Date(NOW + DAY - 60_000).toISOString(),
				type: 'journal',
				payload: { entryId: 'J1' }
			}
		]);
		ctx = newContext(WS_B);
		render(HomeMilestones, { context: ctx.context });
		await waitFor(() => expect(card()).not.toBeNull());
		// One milestone: no "and N more".
		expect(card()?.textContent).not.toMatch(/more/);
		expect(card()?.textContent).toContain('journal');
	});
});
