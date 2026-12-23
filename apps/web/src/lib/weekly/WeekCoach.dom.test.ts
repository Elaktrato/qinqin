// Your week's coach: next week's points with their links, and the AI note on request.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('./loadCoach', () => ({ loadCoach: vi.fn() }));
vi.mock('#lib/api/ai.ts', () => ({ getAiStatus: vi.fn() }));
vi.mock('#lib/api/coach.ts', () => ({ writeCoachNote: vi.fn() }));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	onStudyChange: vi.fn(() => () => {})
}));

import { getAiStatus } from '#lib/api/ai.ts';
import { writeCoachNote } from '#lib/api/coach.ts';
import { loadCoach } from './loadCoach';
import WeekCoach from './WeekCoach.svelte';

let ctx: TestContext = testContext();

beforeEach(() => {
	ctx = testContext();
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'w1', settings: {} } as never });
	vi.mocked(loadCoach).mockResolvedValue([
		{ kind: 'days', active: 2, target: 3 },
		{ kind: 'leeches', count: 2, words: ['学习'] }
	]);
	vi.mocked(getAiStatus).mockResolvedValue({ available: true } as never);
	vi.mocked(writeCoachNote).mockResolvedValue({ provider: 'fake', model: 'm-1', text: 'Study three days.' });
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('WeekCoach', () => {
	it('lists the points with where to act on them', async () => {
		render(WeekCoach, { context: ctx.context, props: { monday: '2026-12-14', active: 2 } });
		const heading = await screen.findByRole('heading', { name: 'Next week' });
		const items = [...heading.closest('section')!.querySelectorAll('li')].map((li) =>
			li.textContent?.replace(/\s+/g, ' ').trim()
		);
		expect(items).toEqual([
			'Aim for 3 study days next week (this week: 2).',
			'Rework your 2 leeches, starting with 学习. Show the leeches'
		]);
		expect(screen.getByRole('link', { name: 'Show the leeches' }).getAttribute('href')).toBe(
			'/flashcards/cards?leech=1'
		);
		expect(loadCoach).toHaveBeenCalledWith(expect.anything(), { id: 1, language: 'zh' }, [], '2026-12-14', 2);
	});

	it('writes the same points up with AI and names the model', async () => {
		render(WeekCoach, { context: ctx.context, props: { monday: '2026-12-14', active: 2 } });
		await fireEvent.click(await screen.findByRole('button', { name: 'Write it up with AI' }));
		expect(await screen.findByText('Study three days.')).toBeTruthy();
		expect(screen.getByText('Written by AI (m-1)')).toBeTruthy();
		expect(writeCoachNote).toHaveBeenCalledWith(
			'zh',
			['Aim for 3 study days next week (this week: 2).', 'Rework your 2 leeches, starting with 学习.'],
			'en'
		);
		expect(screen.queryByRole('button', { name: 'Write it up with AI' })).toBeNull();
	});

	it('AI switched off by the learner: no button, even with a usable key', async () => {
		ctx.session.features.set({ list: [{ id: 'ai', enabled: false }], status: 'ready' });
		render(WeekCoach, { context: ctx.context, props: { monday: '2026-12-14', active: 2 } });
		await screen.findByRole('heading', { name: 'Next week' });
		await Promise.resolve();
		expect(screen.queryByRole('button', { name: 'Write it up with AI' })).toBeNull();
	});

	it('no AI: no button', async () => {
		vi.mocked(getAiStatus).mockResolvedValue({ available: false } as never);
		render(WeekCoach, { context: ctx.context, props: { monday: '2026-12-14', active: 2 } });
		await screen.findByRole('heading', { name: 'Next week' });
		await Promise.resolve();
		expect(screen.queryByRole('button', { name: 'Write it up with AI' })).toBeNull();
	});

	it('a failed note is said as an alert and the button stays', async () => {
		vi.mocked(writeCoachNote).mockRejectedValue(new Error('offline'));
		render(WeekCoach, { context: ctx.context, props: { monday: '2026-12-14', active: 2 } });
		await fireEvent.click(await screen.findByRole('button', { name: 'Write it up with AI' }));
		expect((await screen.findByRole('alert')).textContent).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Write it up with AI' })).toBeTruthy();
	});

	it('a note still on its way when the points change is dropped', async () => {
		let resolve: (note: { provider: string; model: string; text: string }) => void = () => {};
		vi.mocked(writeCoachNote).mockReturnValue(new Promise((r) => (resolve = r)));
		const view = render(WeekCoach, { context: ctx.context, props: { monday: '2026-12-14', active: 2 } });
		await fireEvent.click(await screen.findByRole('button', { name: /Write it up with AI|Writing/ }));
		vi.mocked(loadCoach).mockResolvedValue([{ kind: 'days', active: 3, target: 4 }]);
		await view.rerender({ monday: '2026-12-14', active: 3 });
		await screen.findByText('Aim for 4 study days next week (this week: 3).');
		resolve({ provider: 'fake', model: 'm-1', text: 'Old note.' });
		await new Promise((r) => setTimeout(r, 0));
		expect(screen.queryByText('Old note.')).toBeNull();
	});

	it('nothing without a workspace', async () => {
		ctx.session.workspaces.set({ list: [], current: null });
		render(WeekCoach, { context: ctx.context, props: { monday: '2026-12-14', active: 2 } });
		await Promise.resolve();
		expect(screen.queryByRole('heading', { name: 'Next week' })).toBeNull();
		expect(loadCoach).not.toHaveBeenCalled();
	});
});
