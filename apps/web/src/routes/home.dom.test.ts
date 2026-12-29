import type { MockInstance } from 'vitest';
/** One rule object, as the session's StudyDays caches it. */
import { EventLog } from '#lib/events/index.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { tick } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/navigation', () => ({ goto: vi.fn(() => Promise.resolve()) }));
vi.mock('#lib/widgets/layout.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/widgets/layout.ts')>()),
	loadLayout: vi.fn(async () => null)
}));
vi.mock('#lib/widgets/registry.ts', () => ({ allWidgets: vi.fn(() => []) }));
vi.mock('#lib/api/account.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/account.ts')>()),
	getAuthOptions: vi.fn(() => Promise.reject(new Error('offline')))
}));
vi.mock('#lib/milestones/loadMilestones.ts', () => ({ loadMilestones: vi.fn(), markSeen: vi.fn() }));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	onStudyChange: vi.fn(() => () => {})
}));

import { allWidgets } from '#lib/widgets/registry.ts';
import { loadMilestones, markSeen, type MilestonesView } from '#lib/milestones/loadMilestones.ts';
import { onStudyChange } from '#lib/studycore/data.ts';
import Page from './+page.svelte';
import { loadLayout } from '#lib/widgets/layout.ts';

// The session's event log (record 0009): its methods, faked on the class.
let onEventLogChange!: MockInstance<EventLog['onChange']>;
beforeEach(() => {
	onEventLogChange = vi.spyOn(EventLog.prototype, 'onChange').mockImplementation((() => () => {}) as never);
});

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
	vi.mocked(loadLayout).mockResolvedValue(null);
});

function milestones(title = '100 reviews'): MilestonesView {
	const r = { id: 'reviews:100', at: Date.parse('2026-11-17T09:00:00Z'), day: '2026-11-17' };
	return {
		plan: { kind: 'recent', items: [r], ids: ['reviews:100'] },
		history: [],
		titles: new Map([['reviews:100', title]]),
		reached: [r],
		live: new Map(),
		workspaceId: 1
	};
}

function deferred<T>() {
	let resolve!: (v: T) => void;
	const promise = new Promise<T>((res) => (resolve = res));
	return { promise, resolve };
}

function select(id: number | null, language = 'zh'): void {
	ctx.session.workspaces.set({ list: [], current: id === null ? null : ({ id, language, name: `w${id}` } as never) });
}

beforeEach(() => {
	select(1);
	ctx.session.features.set({ list: [], status: 'ready' });
	vi.mocked(loadMilestones).mockResolvedValue(milestones());
	vi.mocked(markSeen).mockResolvedValue(undefined);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	select(null);
	ctx.session.features.set({ list: [], status: 'idle' });
});

const cardHeading = () => screen.queryByRole('heading', { level: 2, name: 'Milestone reached' });

describe('home milestones', () => {
	it('shows the card for the log families above the widgets', async () => {
		render(Page, { context: ctx.context });
		await waitFor(() => expect(cardHeading()).toBeTruthy());
		expect(loadMilestones).toHaveBeenCalledWith(expect.anything(), 1, {
			scope: 'home',
			language: 'zh',
			states: expect.anything(),
			hiddenAt: null
		});
		expect(screen.getByText(/^100 reviews, reached/)).toBeTruthy();
	});

	it('the status region is there before the card loads, and the card sits outside it', async () => {
		const later = deferred<MilestonesView>();
		vi.mocked(loadMilestones).mockReturnValueOnce(later.promise);
		render(Page, { context: ctx.context });
		const status = document.querySelector('.milestone-status[role="status"]')!;
		expect(status).not.toBeNull();
		later.resolve(milestones());
		await waitFor(() => expect(cardHeading()).toBeTruthy());
		expect(document.querySelector('.milestone-status[role="status"]')).toBe(status);
		expect(status.textContent).toBe('Milestone reached: 100 reviews');
		expect(status.contains(cardHeading())).toBe(false);
	});

	it('Dismiss hides it and marks the covered ids', async () => {
		const ms = milestones();
		vi.mocked(loadMilestones).mockResolvedValue(ms);
		render(Page, { context: ctx.context });
		await waitFor(() => expect(cardHeading()).toBeTruthy());
		await fireEvent.click(screen.getByRole('button', { name: 'Dismiss' }));
		expect(markSeen).toHaveBeenCalledWith(expect.anything(), ms);
		expect(cardHeading()).toBeNull();
		expect(document.activeElement?.tagName).toBe('H1');
	});

	it('nothing before the plugin states are ready, and nothing without a workspace', async () => {
		ctx.session.features.set({ list: [], status: 'loading' });
		render(Page, { context: ctx.context });
		await tick();
		expect(loadMilestones).not.toHaveBeenCalled();
		ctx.session.features.set({ list: [], status: 'ready' });
		await waitFor(() => expect(cardHeading()).toBeTruthy());
		select(null);
		await waitFor(() => expect(cardHeading()).toBeNull());
	});

	it('a workspace switch removes the old card at once: its ids are never written into the new workspace', async () => {
		render(Page, { context: ctx.context });
		await waitFor(() => expect(cardHeading()).toBeTruthy());
		const next = deferred<MilestonesView>();
		vi.mocked(loadMilestones).mockReturnValueOnce(next.promise);
		select(2);
		await tick();
		expect(cardHeading()).toBeNull();
		expect(screen.queryByRole('button', { name: 'Dismiss' })).toBeNull();
		expect(markSeen).not.toHaveBeenCalled();
	});

	it('a workspace switch reloads and drops the stale answer', async () => {
		const first = deferred<MilestonesView>();
		vi.mocked(loadMilestones)
			.mockReturnValueOnce(first.promise)
			.mockResolvedValueOnce(milestones('from workspace 2'));
		render(Page, { context: ctx.context });
		await tick();
		select(2);
		await waitFor(() => expect(screen.getByText(/^from workspace 2, reached/)).toBeTruthy());
		expect(loadMilestones).toHaveBeenLastCalledWith(expect.anything(), 2, {
			scope: 'home',
			language: 'zh',
			states: expect.anything(),
			hiddenAt: null
		});
		first.resolve(milestones('from workspace 1'));
		await tick();
		await Promise.resolve();
		expect(screen.queryByText(/from workspace 1/)).toBeNull();
	});

	it('a study write or a posted event of the workspace loads again; another workspace does not', async () => {
		vi.mocked(loadMilestones).mockResolvedValue({ ...milestones(), plan: { kind: 'none' } });
		render(Page, { context: ctx.context });
		await waitFor(() => expect(loadMilestones).toHaveBeenCalledTimes(1));
		const onWrite = vi.mocked(onStudyChange).mock.calls.at(-1)![1];
		const onLog = vi.mocked(onEventLogChange).mock.calls.at(-1)![0];
		onWrite(2);
		await tick();
		expect(loadMilestones).toHaveBeenCalledTimes(1);
		vi.mocked(loadMilestones).mockResolvedValue(milestones());
		onWrite(1);
		await waitFor(() => expect(cardHeading()).toBeTruthy());
		onLog(1);
		await waitFor(() => expect(loadMilestones).toHaveBeenCalledTimes(3));
	});
});

describe('home heading (#358 Main board)', () => {
	it('the one h1 names Home for the outline; no greeting, no search', async () => {
		render(Page, { context: ctx.context });
		const headings = screen.getAllByRole('heading', { level: 1 });
		expect(headings).toHaveLength(1);
		expect(headings[0].textContent).toBe('Home');
		expect(headings[0].classList.contains('visually-hidden')).toBe(true);
		expect(screen.queryByRole('searchbox')).toBeNull();
	});
});

describe('home with a feature switched off', () => {
	it('shows no widget of a switched-off feature', async () => {
		const actual = await vi.importActual<typeof import('#lib/widgets/registry.ts')>('#lib/widgets/registry.ts');
		vi.mocked(allWidgets).mockImplementation((states, language) => actual.allWidgets(states, language, []));
		// A stored layout with a Flashcards widget (the default no longer has one, design review 2026-12-29).
		vi.mocked(loadLayout).mockResolvedValue(['flashcards-summary', 'weekly-summary']);
		ctx.session.features.set({ list: [{ id: 'flashcards', enabled: true }], status: 'ready' });
		const { unmount } = render(Page, { context: ctx.context });
		await waitFor(() => expect(document.querySelector('[data-widget="flashcards-summary"]')).not.toBeNull());
		unmount();
		ctx.session.features.set({ list: [{ id: 'flashcards', enabled: false }], status: 'ready' });
		render(Page, { context: ctx.context });
		await waitFor(() =>
			expect(screen.getByText(/None of your home widgets is available in this workspace/)).toBeTruthy()
		);
		expect(document.querySelector('[data-widget="flashcards-summary"]')).toBeNull();
		// Edit mode on Home itself (#493), no longer a Settings screen.
		expect(screen.getByRole('button', { name: 'Edit the home page' })).toBeTruthy();
	});

	it('shows no Stats widget while Stats is switched off; the other features stay (#295)', async () => {
		const actual = await vi.importActual<typeof import('#lib/widgets/registry.ts')>('#lib/widgets/registry.ts');
		vi.mocked(allWidgets).mockImplementation((states, language) => actual.allWidgets(states, language, []));
		vi.mocked(loadLayout).mockResolvedValue(['activity-heatmap', 'flashcards-summary']);
		const on = [{ id: 'flashcards', enabled: true }];
		ctx.session.features.set({ list: [...on, { id: 'stats', enabled: true }], status: 'ready' });
		const { unmount } = render(Page, { context: ctx.context });
		await waitFor(() => expect(document.querySelector('[data-widget="activity-heatmap"]')).not.toBeNull());
		unmount();
		ctx.session.features.set({ list: [...on, { id: 'stats', enabled: false }], status: 'ready' });
		render(Page, { context: ctx.context });
		await waitFor(() => expect(document.querySelector('[data-widget="flashcards-summary"]')).not.toBeNull());
		expect(document.querySelector('[data-widget="activity-heatmap"]')).toBeNull();
	});
});
