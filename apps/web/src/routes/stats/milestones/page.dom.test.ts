import { EventLog } from '#lib/events/index.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render, screen, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/milestones/loadMilestonesPage.ts', () => ({ loadMilestonesPage: vi.fn() }));
vi.mock('#lib/studycore/currentContext.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/currentContext.ts')>()),
	onContextStale: vi.fn(() => () => {})
}));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	onStudyChange: vi.fn(() => () => {})
}));

import type { MilestonesView } from '#lib/milestones/loadMilestones.ts';
import { loadMilestonesPage } from '#lib/milestones/loadMilestonesPage.ts';
import Page from './+page.svelte';

beforeEach(() => {
	vi.spyOn(EventLog.prototype, 'onChange').mockImplementation((() => () => {}) as never);
});

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'w1' } as never });
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	ctx.session.workspaces.set({ list: [], current: null });
});

function view(extra: Partial<MilestonesView> = {}): MilestonesView {
	return {
		workspaceId: 1,
		plan: { kind: 'none' },
		history: [
			{ id: 'reviews:500', day: '2026-11-17', isNew: true },
			{ id: 'streak:7', day: '2026-11-02', isNew: false }
		],
		titles: new Map([
			['reviews:500', '500 reviews'],
			['streak:7', '7-day streak']
		]),
		reached: [],
		live: new Map(),
		next: [
			{ id: 'streak:30', family: 'streak', value: 24, threshold: 30, left: 6, share: 0.8 },
			{ id: 'reading-hours:5', family: 'reading-hours', value: 9900, threshold: 18000, left: 8100, share: 0.55 },
			{ id: 'reviews:1000', family: 'reviews', value: 520, threshold: 1000, left: 480, share: 0.52 }
		],
		...extra
	};
}

describe('Progress → Milestones (#363)', () => {
	it('the count, next up with what is left, and every reached milestone newest first', async () => {
		vi.mocked(loadMilestonesPage).mockResolvedValue(view());
		render(Page, { context: ctx.context });
		await screen.findByRole('heading', { name: 'Next up' });
		expect(screen.getByText('2 reached')).toBeTruthy();
		const next = screen.getByRole('heading', { name: 'Next up' }).closest('section')!;
		expect([...next.querySelectorAll('.bar-row')].map((r) => r.textContent?.replace(/\s+/g, ' ').trim())).toEqual([
			'30-day streak 6 days to go',
			'5 hours of reading 2 h 15 min to go',
			'1,000 reviews 480 to go'
		]);
		const reached = screen.getByRole('heading', { name: 'Reached' }).closest('section')!;
		const rows = [...reached.querySelectorAll('.row')].map((r) => r.textContent?.replace(/\s+/g, ' ').trim());
		expect(rows).toEqual(['500 reviews 17 November 2026 New', '7-day streak 2 November 2026']);
		expect(within(reached).queryAllByRole('link')).toHaveLength(0);
	});

	it('nothing yet: the empty state', async () => {
		vi.mocked(loadMilestonesPage).mockResolvedValue(view({ history: [], next: [] }));
		render(Page, { context: ctx.context });
		expect(await screen.findByRole('heading', { name: 'No milestones yet' })).toBeTruthy();
	});
});
