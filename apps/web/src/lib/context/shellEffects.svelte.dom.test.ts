// When the root layout's services run (#593): the effects of useShellServices start them for a full session, stop
// them when the session ends or the layout unmounts, and start a fresh set for the next session. The services
// themselves are fakes (lib/context/shellServices.test.ts covers them); timers are the context's manual timers.
import { flushSync } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Workspace } from '#lib/api/types.ts';
import { Announcements } from '#lib/announcements/state.svelte.ts';
import { EventLog } from '#lib/events/index.ts';
import { InboxState } from '#lib/notifications/inbox.svelte.ts';
import { Warnings } from '#lib/safety/warnings.svelte.ts';
import { newSession, testContext, updateWorkspaces, type TestContext } from '#lib/testing/context.ts';
import { useShellServices } from './shellEffects.svelte';
import type { Session } from './session.svelte';
import type { ShellServiceDeps } from './shellServices';

const zh: Workspace = { id: 7, language: 'zh', name: '', settings: {}, updatedAt: '2026-01-01T00:00:00Z' };
const ja: Workspace = { id: 8, language: 'ja', name: '', settings: {}, updatedAt: '2026-01-01T00:00:00Z' };

let ctx: TestContext;
let booted = $state(false);
let stopRoot: () => void = () => {};
let stopReminders: ReturnType<typeof vi.fn>;
let widgets: { request: ReturnType<typeof vi.fn>; stop: ReturnType<typeof vi.fn> }[];
let deps: { [K in keyof ShellServiceDeps]: ReturnType<typeof vi.fn> };
let feeds: ReturnType<typeof vi.spyOn>[];

beforeEach(() => {
	feeds = [Announcements, InboxState, Warnings].map((c) =>
		vi.spyOn(c.prototype, 'start').mockImplementation(() => {})
	);
	vi.spyOn(EventLog.prototype, 'recordSessionWhenSettled').mockImplementation((async () => {}) as never);
	booted = false;
	stopReminders = vi.fn();
	widgets = [];
	deps = {
		startReminders: vi.fn(() => stopReminders),
		startPhoneWidget: vi.fn(() => {
			const widget = { request: vi.fn(), stop: vi.fn() };
			widgets.push(widget);
			return widget;
		}),
		prepareActiveWorkspace: vi.fn(async () => {}),
		flushPending: vi.fn(async () => true),
		copyDefaultDecks: vi.fn(async () => 0)
	};
	ctx = testContext({ routes: { 'GET /api/workspaces': [zh, ja], 'GET /api/features': [] } });
	stopRoot = $effect.root(() => useShellServices(ctx.app, () => booted, deps as unknown as ShellServiceDeps));
	flushSync();
});

afterEach(() => {
	stopRoot();
	vi.restoreAllMocks();
});

/** Boots the layout and waits until the session's list is in and the effects have followed it. */
async function boot(): Promise<Session> {
	booted = true;
	flushSync();
	const session = ctx.session;
	await vi.waitFor(() => expect(session.workspaces.loaded).toBe(true));
	flushSync();
	return session;
}

const sessionsOf = (fn: ReturnType<typeof vi.fn>): unknown[] => fn.mock.calls.map(([s]) => s);

describe('useShellServices', () => {
	it('starts the feeds at once and the session services once booted and loaded', async () => {
		for (const spy of feeds) expect(spy).toHaveBeenCalledOnce();
		expect(deps.startReminders).not.toHaveBeenCalled();
		const session = await boot();
		expect(sessionsOf(deps.startReminders)).toEqual([session]);
		expect(sessionsOf(deps.startPhoneWidget)).toEqual([session]);
		expect(deps.flushPending.mock.calls.map((c) => c[1])).toEqual([7]);
		await vi.waitFor(() => expect(sessionsOf(deps.copyDefaultDecks)).toEqual([session]));
	});

	it('stops the services when the layout unmounts', async () => {
		await boot();
		stopRoot();
		stopRoot = () => {};
		expect(stopReminders).toHaveBeenCalledOnce();
		expect(widgets[0].stop).toHaveBeenCalledOnce();
		(ctx.deps.window as unknown as { dispatch(e: Event): void }).dispatch(new Event('online'));
		expect(deps.flushPending).toHaveBeenCalledOnce();
	});

	it('stops at the end of a session and starts a clean set for the next one', async () => {
		const first = await boot();
		newSession(ctx);
		flushSync();
		expect(stopReminders).toHaveBeenCalledOnce();
		expect(widgets[0].stop).toHaveBeenCalledOnce();
		const second = ctx.session;
		expect(second).not.toBe(first);
		await vi.waitFor(() => expect(second.workspaces.loaded).toBe(true));
		flushSync();
		expect(sessionsOf(deps.startReminders)).toEqual([first, second]);
		expect(sessionsOf(deps.startPhoneWidget)).toEqual([first, second]);
		for (const spy of feeds) expect(spy).toHaveBeenCalledTimes(2);
		await vi.waitFor(() => expect(sessionsOf(deps.copyDefaultDecks)).toEqual([first, second]));
		expect(widgets[1].stop).not.toHaveBeenCalled();
	});

	it('restarts only the workspace services when the workspace changes, and asks the widget again', async () => {
		const session = await boot();
		const asked = widgets[0].request.mock.calls.length;
		updateWorkspaces(session.workspaces, (s) => ({ ...s, current: ja }));
		flushSync();
		expect(deps.flushPending.mock.calls.map((c) => c[1])).toEqual([7, 8]);
		expect(deps.startReminders).toHaveBeenCalledOnce();
		expect(stopReminders).not.toHaveBeenCalled();
		expect(widgets[0].request.mock.calls.length).toBe(asked + 1);
	});

	it('starts nothing of the session for a restricted one', async () => {
		stopRoot();
		ctx = testContext({ user: { restriction: 'password_change' }, routes: { 'GET /api/workspaces': [zh] } });
		for (const spy of feeds) spy.mockClear();
		stopRoot = $effect.root(() => useShellServices(ctx.app, () => booted, deps as unknown as ShellServiceDeps));
		booted = true;
		flushSync();
		for (const spy of feeds) expect(spy).not.toHaveBeenCalled();
		expect(vi.mocked(ctx.deps.api).mock.calls.map(([path]) => path)).not.toContain('/api/workspaces');
		expect(ctx.session.workspaces.loaded).toBe(false);
		expect(deps.startReminders).not.toHaveBeenCalled();
	});
});
