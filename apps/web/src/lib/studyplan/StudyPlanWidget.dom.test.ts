// The study plan widget (#226): nothing on Home without a target, "Set a target" on Stats, the status and the pace
// with one; and Stats → Week's line for the current week only.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));
vi.mock('#lib/api/schemes.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/schemes.ts')>()),
	getSchemes: vi.fn(),
	getSchemeEntries: vi.fn()
}));

import { getSchemeEntries, getSchemes } from '#lib/api/schemes.ts';
import type { EntryBase, Scheme } from '#lib/api/types.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import * as build from '#lib/testing/study.ts';
import { parseStudyPlanRow } from './row';
import PlanWeekLine from './PlanWeekLine.svelte';
import StudyPlanHome from './StudyPlanHome.svelte';
import StudyPlanWidget from './StudyPlanWidget.svelte';

const NOW = Date.parse('2026-12-10T12:00:00Z');
let ctx: TestContext;
const scheme = {
	id: 7,
	name: 'Test levels',
	unit: 'word',
	language: 'zh',
	packId: 'lv',
	levels: [{ id: 71, name: 'Level 1', ord: 1 }]
} as Scheme;

function withTarget() {
	const cards = Array.from({ length: 14 }, (_, i) => build.card({ id: `c${i}`, entryId: 100 + i }));
	const reviews = cards.map((c, i) =>
		build.review({ cardId: c.id, ts: new Date(NOW - (i + 1) * 86_400_000).toISOString() })
	);
	return build.history({
		cards,
		reviews,
		studyPlan: parseStudyPlanRow({
			version: 1,
			scheme: 'lv',
			level: 1,
			date: '2027-03-31',
			setOn: '2026-12-01'
		}) as never
	});
}

beforeEach(() => {
	vi.clearAllMocks();
	vi.useFakeTimers({ toFake: ['Date'] });
	vi.setSystemTime(NOW);
	ctx = testContext();
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'zh', settings: {} } as never });
	ctx.session.features.set({ list: [{ id: 'courses', enabled: false }], status: 'ready' });
	vi.mocked(getSchemes).mockResolvedValue([scheme]);
	vi.mocked(getSchemeEntries).mockResolvedValue(
		Array.from({ length: 100 }, (_, i) => ({ id: 100 + i, kind: 'word' }) as EntryBase)
	);
});
afterEach(() => {
	cleanup();
	vi.useRealTimers();
});

describe('the study plan widget', () => {
	it('shows nothing on Home without a target, and a way to set one on Stats', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(build.history());
		const home = render(StudyPlanHome, { context: ctx.context });
		await waitFor(() => expect(loadStudyHistory).toHaveBeenCalled());
		await Promise.resolve();
		expect(home.container.textContent?.trim()).toBe('');
		home.unmount();
		render(StudyPlanWidget, { context: ctx.context });
		expect((await screen.findByRole('link', { name: 'Set a target' })).getAttribute('href')).toBe('/plan');
	});

	it('shows the target, the status, the words a day and the week', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(withTarget());
		render(StudyPlanHome, { context: ctx.context });
		expect(await screen.findByText('Level 1 by 31 Mar 2027')).toBeTruthy();
		// 86 left at 1 a day: Mar 6, over three weeks early; 86 over 112 study days is 1 a day.
		expect(screen.getByText('Ahead of plan')).toBeTruthy();
		expect(screen.getByText('1 new word a day')).toBeTruthy();
		expect(screen.getByText('This week: 3 of 7 new words')).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Open the plan' }).getAttribute('href')).toBe('/plan');
	});

	it('gives Stats → Week a line for the current week only', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(withTarget());
		const past = render(PlanWeekLine, { props: { monday: '2026-11-30' }, context: ctx.context });
		await waitFor(() => expect(getSchemeEntries).toHaveBeenCalled());
		await new Promise((r) => setTimeout(r, 0));
		expect(screen.queryByTestId('plan-week-line')).toBeNull();
		past.unmount();
		render(PlanWeekLine, { props: { monday: '2026-12-07' }, context: ctx.context });
		expect((await screen.findByTestId('plan-week-line')).textContent).toContain('This week: 3 of 7 new words');
	});
});
