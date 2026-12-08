// Home's head (v0.11.0 Main board, #358): the streak, the 28-day strip (a link to Stats), the date and today's
// minutes, Study all with the koi in its fill and the quick icons, the level and what you're studying.
import { EventLog } from '#lib/events/index.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn(),
	onStudyChange: vi.fn(() => () => {})
}));
vi.mock('#lib/studycore/currentContext.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/currentContext.ts')>()),
	onContextStale: vi.fn(() => () => {})
}));

import { loadStudyHistory } from '#lib/studycore/data.ts';
import * as build from '#lib/testing/study.ts';
import HomeHead from './HomeHead.svelte';

let ctx: TestContext;
beforeEach(() => {
	vi.spyOn(EventLog.prototype, 'onChange').mockImplementation((() => () => {}) as never);
	ctx = testContext();
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'ja', name: 'ja' } as never });
	ctx.session.features.set({ list: [{ id: 'flashcards', enabled: true }], status: 'ready' });
});
afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
});

const now = new Date();
const iso = (daysAgo: number): string => new Date(now.getTime() - daysAgo * 86_400_000).toISOString();

describe('HomeHead', () => {
	it('shows the streak, the 28-day strip as a link to Stats, the level and the stages', async () => {
		const cards = [build.card({ id: 'c1', entryId: 1, createdAt: iso(3) }), build.card({ id: 'c2', entryId: 2, createdAt: iso(3) })];
		const reviews = [
			build.review({ cardId: 'c1', ts: iso(2), grade: 3, meta: { durationMs: 30_000 } }),
			build.review({ cardId: 'c1', ts: iso(1), grade: 3, meta: { durationMs: 30_000 } }),
			build.review({ cardId: 'c2', ts: iso(0), grade: 3, meta: { durationMs: 30_000 } })
		];
		vi.mocked(loadStudyHistory).mockResolvedValue(build.history({ cards, reviews }));
		render(HomeHead, { context: ctx.context });

		const streak = await screen.findByRole('region', { name: 'Your streak' });
		expect(within(streak).getByText('Current streak').nextElementSibling?.textContent).toBe('3days');
		expect(within(streak).getByText('Last studied').nextElementSibling?.textContent).toBe('Today');
		const strip = within(streak).getByRole('link', { name: 'The last 28 days, studied on 3 days: see your stats' });
		expect(strip.getAttribute('href')).toBe('/stats');
		expect(strip.querySelectorAll('.day')).toHaveLength(28);
		expect(streak.textContent).toContain('1 min today');

		expect(screen.getByRole('region', { name: 'Your level' }).textContent).toContain('Level 1');
		expect(screen.getByRole('heading', { name: 'What you’re studying' })).toBeTruthy();
		expect(screen.getByRole('list', { name: 'All your items by stage' })).toBeTruthy();
	});

	it('Study all opens the study sheet; the koi swim in its fill and the setting hides them', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(build.history());
		render(HomeHead, { context: ctx.context });
		const button = await screen.findByRole('button', { name: /^Study all/ });
		expect(button.querySelector('.koi-field')).not.toBeNull();
		await fireEvent.click(button);
		expect(ctx.session.studyModal.open).toBe(true);
		cleanup();
		ctx.app.theme.setPreview({ ...ctx.app.theme.appearance, koi: false });
		render(HomeHead, { context: ctx.context });
		expect((await screen.findByRole('button', { name: /^Study all/ })).querySelector('.koi-field')).toBeNull();
		ctx.app.theme.setPreview(null);
	});

	it('a failed load says so with a retry', async () => {
		vi.mocked(loadStudyHistory).mockRejectedValue(new Error('down'));
		render(HomeHead, { context: ctx.context });
		await waitFor(() => expect(screen.getByRole('button', { name: 'Try again' })).toBeTruthy());
	});
});
