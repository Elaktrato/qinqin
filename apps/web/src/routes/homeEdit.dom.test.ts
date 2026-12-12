// Home's edit mode from the page (#493): `/?edit` and a request from elsewhere open it in place, the head steps aside
// meanwhile, and the address goes back to plain Home.
import type { MockInstance } from 'vitest';
import { EventLog } from '#lib/events/index.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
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
vi.mock('#lib/milestones/loadMilestones.ts', () => ({ loadMilestones: vi.fn(async () => null), markSeen: vi.fn() }));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	onStudyChange: vi.fn(() => () => {})
}));

import { goto } from '$app/navigation';
import { loadLayout } from '#lib/widgets/layout.ts';
import { markSetupNext } from '#lib/starter/setupNext.ts';
import Page from './+page.svelte';

let onEventLogChange!: MockInstance<EventLog['onChange']>;
let ctx: TestContext = testContext();

beforeEach(() => {
	onEventLogChange = vi.spyOn(EventLog.prototype, 'onChange').mockImplementation((() => () => {}) as never);
	ctx = testContext();
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'w1' } as never });
	ctx.session.features.set({ list: [], status: 'ready' });
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	history.replaceState(null, '', '/');
	onEventLogChange.mockRestore();
	ctx.session.workspaces.set({ list: [], current: null });
	ctx.session.features.set({ list: [], status: 'idle' });
});

const editHeading = () => screen.queryByRole('heading', { level: 2, name: 'Edit home page' });

describe('Home: the edit mode from the page (#493)', () => {
	it('Edit home page switches in place and hides the head; Done brings it back', async () => {
		render(Page, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Edit home page' }));
		await waitFor(() => expect(editHeading()).toBeTruthy());
		expect(document.querySelector<HTMLElement>('.home .head')?.hidden).toBe(true);
		await fireEvent.click(screen.getByRole('button', { name: 'Done' }));
		await waitFor(() => expect(editHeading()).toBeNull());
		expect(document.querySelector<HTMLElement>('.home .head')?.hidden).toBe(false);
	});

	it('/?edit opens the edit mode, and the address goes back to plain Home', async () => {
		history.replaceState(null, '', '/?edit');
		render(Page, { context: ctx.context });
		await waitFor(() => expect(editHeading()).toBeTruthy());
		expect(goto).toHaveBeenCalledWith('/', { replace: true, shallow: true });
	});

	it('only `edit` leaves the address: other query parameters and the hash stay', async () => {
		history.replaceState(null, '', '/?edit=bar&from=mail#top');
		render(Page, { context: ctx.context });
		await waitFor(() => expect(editHeading()).toBeTruthy());
		expect(goto).toHaveBeenCalledWith('/?from=mail#top', { replace: true, shallow: true });
	});

	it('the address and a request left by the link open the edit mode once (one fresh read, the request cleared)', async () => {
		ctx.app.homeEdit.ask('widgets');
		history.replaceState(null, '', '/?edit');
		render(Page, { context: ctx.context });
		await waitFor(() => expect(editHeading()).toBeTruthy());
		expect(ctx.app.homeEdit.pending).toBeNull();
		// The page's read, then the edit mode's own fresh read: no second opening.
		await waitFor(() => expect(loadLayout).toHaveBeenCalledTimes(2));
		await new Promise((r) => setTimeout(r, 20));
		expect(loadLayout).toHaveBeenCalledTimes(2);
	});

	it('a request is cleared when Home goes on to Setup instead, so it cannot open the edit mode later', async () => {
		markSetupNext(sessionStorage, true);
		ctx.app.homeEdit.ask('bar');
		render(Page, { context: ctx.context });
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/setup', { replace: true }));
		expect(ctx.app.homeEdit.pending).toBeNull();
	});

	it('a request while Home is showing (the bar’s “Edit the bar”) opens it in place, once', async () => {
		render(Page, { context: ctx.context });
		await screen.findByRole('button', { name: 'Edit home page' });
		ctx.app.homeEdit.ask('widgets');
		await waitFor(() => expect(editHeading()).toBeTruthy());
		expect(ctx.app.homeEdit.pending).toBeNull();
	});
});
