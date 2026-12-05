// The study plan page (#226) in the DOM: setting a target, the plan of a target, an unavailable target, removing it,
// and the two offers, each asked before anything is written.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn(),
	getStudyData: vi.fn()
}));
vi.mock('#lib/studycore/commands/keyed.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/commands/keyed.ts')>()),
	saveStudyPlan: vi.fn(async () => {}),
	deleteStudyPlan: vi.fn(async () => {}),
	saveGoals: vi.fn(async () => {})
}));
vi.mock('#lib/features/flashcards/commands/settings.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/features/flashcards/commands/settings.ts')>()),
	saveWorkspaceLimits: vi.fn(async () => {})
}));
vi.mock('#lib/api/schemes.ts', async (importOriginal) => ({ ...(await importOriginal<typeof import('#lib/api/schemes.ts')>()), getSchemes: vi.fn(), getSchemeEntries: vi.fn() }));

import { getSchemeEntries, getSchemes } from '#lib/api/schemes.ts';
import type { EntryBase, Scheme } from '#lib/api/types.ts';
import { saveWorkspaceLimits } from '#lib/features/flashcards/commands/settings.ts';
import { deleteStudyPlan, saveGoals, saveStudyPlan } from '#lib/studycore/commands/keyed.ts';
import { getStudyData, loadStudyHistory } from '#lib/studycore/data.ts';
import * as build from '#lib/testing/study.ts';
import { parseStudyPlanRow, type StudyPlanRow } from './row';
import PlanPage from './PlanPage.svelte';

const NOW = Date.parse('2026-12-10T12:00:00Z');
let ctx: TestContext;

const scheme: Scheme = {
	id: 7,
	name: 'Test levels',
	unit: 'word',
	language: 'zh',
	packId: 'lv',
	levels: [
		{ id: 71, name: 'Level 1', ord: 1 },
		{ id: 72, name: 'Level 2', ord: 2 }
	] as Scheme['levels']
};
// 40 words in Level 1, 40 in Level 2.
const members: Record<string, number[]> = { 'Level 1': Array.from({ length: 40 }, (_, i) => 100 + i), 'Level 2': Array.from({ length: 40 }, (_, i) => 200 + i) };

function target(over: Record<string, unknown> = {}): StudyPlanRow {
	return parseStudyPlanRow({ version: 1, scheme: 'lv', level: 2, date: '2026-12-29', setOn: '2026-12-01', ...over }) as StudyPlanRow;
}

/** 14 words started a day apart before today: a recent pace of 1 a day. */
function startedHistory(over: Parameters<typeof build.history>[0] = {}) {
	const cards = Array.from({ length: 14 }, (_, i) => build.card({ id: `c${i}`, entryId: 100 + i }));
	const reviews = cards.map((c, i) => build.review({ cardId: c.id, ts: new Date(NOW - (i + 1) * 86_400_000).toISOString() }));
	return build.history({ cards, reviews, ...over });
}

beforeEach(() => {
	vi.clearAllMocks();
	vi.useFakeTimers({ toFake: ['Date'] });
	vi.setSystemTime(NOW);
	ctx = testContext();
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'zh', settings: {} } as never });
	ctx.session.features.set({ list: [{ id: 'courses', enabled: false }], status: 'ready' });
	vi.mocked(getSchemes).mockResolvedValue([scheme]);
	vi.mocked(getSchemeEntries).mockImplementation(async (_id, level) => (members[level ?? ''] ?? []).map((id) => ({ id, kind: 'word' }) as EntryBase));
	vi.mocked(getStudyData).mockResolvedValue({ decks: [], cards: [] });
});

afterEach(() => {
	cleanup();
	vi.useRealTimers();
});

function show() {
	return render(PlanPage, { context: ctx.context });
}

describe('the study plan page', () => {
	it('sets a first target: the list, the level and a date of today or later', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(build.history());
		show();
		await screen.findByRole('heading', { name: 'Set a target' });
		expect((screen.getByLabelText('Level list') as HTMLSelectElement).value).toBe('lv');
		await fireEvent.change(screen.getByLabelText('Level'), { target: { value: '2' } });
		await fireEvent.input(screen.getByLabelText('Date'), { target: { value: '2026-12-09' } });
		await fireEvent.submit(screen.getByRole('button', { name: 'Save target' }).closest('form')!);
		expect(await screen.findByText('Choose today or a later date.')).toBeTruthy();
		expect(saveStudyPlan).not.toHaveBeenCalled();

		await fireEvent.input(screen.getByLabelText('Date'), { target: { value: '2027-06-30' } });
		await fireEvent.submit(screen.getByRole('button', { name: 'Save target' }).closest('form')!);
		await waitFor(() => expect(saveStudyPlan).toHaveBeenCalledWith(ctx.session.study, 1, { version: 1, scheme: 'lv', level: 2, date: '2027-06-30', setOn: '2026-12-10' }));
		expect(await screen.findByText('Target saved.')).toBeTruthy();
	});

	it('shows the plan of a target: the status, the pace, what is left and the week', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(startedHistory({ studyPlan: target() }));
		show();
		const summary = await screen.findByTestId('plan-summary');
		expect(summary.querySelector('h2')?.textContent).toBe('Level 2 by 29 Dec 2026');
		// 66 left over 20 days: 4 a day; 66 at 1 a day is far beyond the date.
		expect(screen.getByText('Behind plan')).toBeTruthy();
		expect(screen.getByText('4 new words a day')).toBeTruthy();
		expect(screen.getByText('66 of 80 words still to start')).toBeTruthy();
		expect(screen.getByText('Your pace over the last two weeks: 1 new words a study day.')).toBeTruthy();
		expect(screen.getByText('20 study days left, vacation days left out')).toBeTruthy();
		expect(screen.getByText(/Grammar points and course units come from a course/)).toBeTruthy();
		expect(screen.getByRole('heading', { name: 'Change the target' })).toBeTruthy();
		expect((screen.getByLabelText('Level') as HTMLSelectElement).value).toBe('2');
	});

	it('says when the target is no longer installed, and the target can be removed after asking', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(build.history({ studyPlan: target({ scheme: 'gone' }) }));
		show();
		expect(await screen.findByText(/no longer installed/)).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Remove target' }));
		expect(await screen.findByRole('dialog', { name: 'Remove your target?' })).toBeTruthy();
		expect(deleteStudyPlan).not.toHaveBeenCalled();
		await fireEvent.click(screen.getByRole('button', { name: 'Remove' }));
		await waitFor(() => expect(deleteStudyPlan).toHaveBeenCalledWith(ctx.session.study, 1));
		expect(await screen.findByText('Target removed.')).toBeTruthy();
	});

	it('offers the words a day as the daily goal and a higher new-card limit, each only after asking', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(startedHistory({ studyPlan: target(), limits: { workspace: { new: 3, reviews: 150 }, decks: {} } }));
		vi.mocked(getStudyData).mockResolvedValue({ decks: [], cards: [], limits: { workspace: { new: 3, reviews: 150 }, decks: {} } });
		show();
		await fireEvent.click(await screen.findByRole('button', { name: 'Make 4 new cards a day my daily goal' }));
		expect(await screen.findByRole('dialog', { name: 'Change your daily goal?' })).toBeTruthy();
		expect(saveGoals).not.toHaveBeenCalled();
		await fireEvent.click(screen.getByRole('button', { name: 'Change goal' }));
		await waitFor(() =>
			expect(saveGoals).toHaveBeenCalledWith(ctx.session.study, 1, { version: 1, showStreak: true, history: [{ from: '2026-12-10', metric: 'flashcards:new', target: 4 }] })
		);
		expect(await screen.findByText('Your daily goal is now 4 new cards a day.')).toBeTruthy();

		await fireEvent.click(screen.getByRole('button', { name: 'Raise the daily new-card limit to 4' }));
		expect(await screen.findByRole('dialog', { name: 'Raise the new-card limit?' })).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Raise limit' }));
		await waitFor(() => expect(saveWorkspaceLimits).toHaveBeenCalledWith(ctx.session.study, 1, { new: 4, reviews: 150 }));
	});

	it('cancelling an offer writes nothing', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(startedHistory({ studyPlan: target() }));
		show();
		await fireEvent.click(await screen.findByRole('button', { name: 'Make 4 new cards a day my daily goal' }));
		await fireEvent.click(await screen.findByRole('button', { name: 'Cancel' }));
		await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
		expect(saveGoals).not.toHaveBeenCalled();
		// The default limit (20) is above the pace: no limit offer.
		expect(screen.queryByRole('button', { name: /Raise the daily new-card limit/ })).toBeNull();
	});
});
