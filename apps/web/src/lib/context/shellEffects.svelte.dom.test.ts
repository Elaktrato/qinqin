// When the root layout's services run (#593): the effects of useSessionFeeds and useShellServices start them for a
// full session, stop them when the session ends or the layout unmounts, and start a fresh set for the next session.
// The services themselves are fakes (lib/context/shellServices.test.ts covers them); timers are the context's manual
// timers.
import { flushSync } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Workspace } from '#lib/api/types.ts';
import { Announcements } from '#lib/announcements/state.svelte.ts';
import { Auth } from '#lib/auth/auth.svelte.ts';
import { EventLog } from '#lib/events/index.ts';
import { followInterfaceLanguage } from '#lib/i18n/interfaceLanguage.ts';
import { InboxState } from '#lib/notifications/inbox.svelte.ts';
import { Warnings } from '#lib/safety/warnings.svelte.ts';
import { ReviewOutbox } from '#lib/studycore/events.ts';
import {
	newSession,
	testContext,
	updateWorkspaces,
	type ManualTimers,
	type TestContext
} from '#lib/testing/context.ts';
import { StudyDays } from '#lib/time/studyDays.ts';
import { useSessionFeeds, useShellServices } from './shellEffects.svelte';
import type { Session } from './session.svelte';
import { PREPARE_DELAY_MS, type ShellServiceDeps } from './shellServices';

// The language follow would reload the page; the test sees what it is asked to follow.
vi.mock('#lib/i18n/interfaceLanguage.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/i18n/interfaceLanguage.ts')>()),
	followInterfaceLanguage: vi.fn()
}));

const zh: Workspace = { id: 7, language: 'zh', name: '', settings: {}, updatedAt: '2026-01-01T00:00:00Z' };
const ja: Workspace = { id: 8, language: 'ja', name: '', settings: {}, updatedAt: '2026-01-01T00:00:00Z' };

let ctx: TestContext;
let booted = $state(false);
let stopRoot: () => void = () => {};
let stopReminders: ReturnType<typeof vi.fn>;
let widgets: { request: ReturnType<typeof vi.fn>; stop: ReturnType<typeof vi.fn> }[];
let deps: { [K in keyof ShellServiceDeps]: ReturnType<typeof vi.fn> };
let feeds: ReturnType<typeof vi.spyOn>[];
let outbox: ReturnType<typeof vi.spyOn>;
let zone: ReturnType<typeof vi.spyOn>;
let recorded: ReturnType<typeof vi.spyOn>;
const followed = vi.mocked(followInterfaceLanguage);

/** mount registers the layout's effects for `ctx` (the feeds first, as the layout does). */
function mount(context: TestContext): void {
	stopRoot = $effect.root(() => {
		useSessionFeeds(context.app);
		useShellServices(context.app, () => booted, deps as unknown as ShellServiceDeps);
	});
	flushSync();
}

/** remount replaces the context with `next` and mounts its effects; nothing has been counted for it yet. */
function remount(next: TestContext): void {
	stopRoot();
	ctx = next;
	for (const spy of [...feeds, outbox, zone, recorded]) spy.mockClear();
	followed.mockClear();
	mount(ctx);
}

beforeEach(() => {
	feeds = [Announcements, InboxState, Warnings].map((c) =>
		vi.spyOn(c.prototype, 'start').mockImplementation(() => {})
	);
	outbox = vi.spyOn(ReviewOutbox.prototype, 'start').mockImplementation(() => {});
	zone = vi.spyOn(StudyDays.prototype, 'follow').mockImplementation(() => null);
	recorded = vi.spyOn(EventLog.prototype, 'recordSessionWhenSettled').mockImplementation((async () => {}) as never);
	followed.mockClear();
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
	mount(ctx);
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
const workspaceCalls = (): number =>
	vi.mocked(ctx.deps.api).mock.calls.filter(([path]) => path === '/api/workspaces').length;
const goOnline = (): void => (ctx.deps.window as unknown as { dispatch(e: Event): void }).dispatch(new Event('online'));
const advance = (ms: number): void => (ctx.deps.timers as ManualTimers).advance(ms);

/** Expects the session services that `boot` started to have stopped, once each, and none to have started again. */
function expectStopped(): void {
	expect(stopReminders).toHaveBeenCalledOnce();
	expect(widgets).toHaveLength(1);
	expect(widgets[0].stop).toHaveBeenCalledOnce();
	// The workspace services: `online` no longer flushes and the prepare timer is gone.
	goOnline();
	expect(deps.flushPending).toHaveBeenCalledOnce();
	advance(PREPARE_DELAY_MS);
	expect(deps.prepareActiveWorkspace).not.toHaveBeenCalled();
	expect(deps.startReminders).toHaveBeenCalledOnce();
	expect(deps.startPhoneWidget).toHaveBeenCalledOnce();
}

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
		goOnline();
		expect(deps.flushPending).toHaveBeenCalledTimes(2);
		stopRoot();
		stopRoot = () => {};
		expect(stopReminders).toHaveBeenCalledOnce();
		expect(widgets[0].stop).toHaveBeenCalledOnce();
		goOnline();
		expect(deps.flushPending).toHaveBeenCalledTimes(2);
	});

	it('stops the services when a restriction comes mid-session', async () => {
		const session = await boot();
		const { token, user } = ctx.app.auth.state;
		ctx.app.auth.set({ token, user: { ...user!, restriction: 'password_change' } });
		flushSync();
		expect(ctx.session).toBe(session);
		expectStopped();
	});

	it('stops the services at a sign-out and starts nothing again', async () => {
		await boot();
		await vi.waitFor(() => expect(deps.copyDefaultDecks).toHaveBeenCalledOnce());
		ctx.app.auth.set({ token: null, user: null }, 'signOut');
		flushSync();
		expect(ctx.app.session).toBeNull();
		expectStopped();
		for (const spy of feeds) expect(spy).toHaveBeenCalledOnce();
		expect(outbox).toHaveBeenCalledOnce();
		expect(workspaceCalls()).toBe(1);
		expect(deps.copyDefaultDecks).toHaveBeenCalledOnce();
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

	it('starts nothing of the session for a restricted one', () => {
		remount(testContext({ user: { restriction: 'password_change' }, routes: { 'GET /api/workspaces': [zh] } }));
		booted = true;
		flushSync();
		for (const spy of feeds) expect(spy).not.toHaveBeenCalled();
		expect(outbox).not.toHaveBeenCalled();
		expect(workspaceCalls()).toBe(0);
		expect(ctx.session.workspaces.loaded).toBe(false);
		expect(deps.startReminders).not.toHaveBeenCalled();
	});

	it('starts the feeds and loads the app once the restriction clears', async () => {
		remount(testContext({ user: { restriction: 'password_change' }, routes: { 'GET /api/workspaces': [zh] } }));
		booted = true;
		flushSync();
		const session = ctx.session;
		const { token, user } = ctx.app.auth.state;
		ctx.app.auth.set({ token, user: { ...user!, restriction: '' } });
		flushSync();
		expect(ctx.session).toBe(session);
		for (const spy of feeds) expect(spy).toHaveBeenCalledOnce();
		expect(outbox).toHaveBeenCalledOnce();
		expect(workspaceCalls()).toBe(1);
		await vi.waitFor(() => expect(session.workspaces.loaded).toBe(true));
		flushSync();
		expect(sessionsOf(deps.startReminders)).toEqual([session]);
		await vi.waitFor(() => expect(sessionsOf(deps.copyDefaultDecks)).toEqual([session]));
	});

	it('starts nothing again when `me` sets the same user anew', async () => {
		const session = await boot();
		await vi.waitFor(() => expect(deps.copyDefaultDecks).toHaveBeenCalledOnce());
		const { token, user } = ctx.app.auth.state;
		ctx.app.auth.set({ token, user: { ...user! } });
		flushSync();
		expect(ctx.session).toBe(session);
		for (const spy of feeds) expect(spy).toHaveBeenCalledOnce();
		expect(outbox).toHaveBeenCalledOnce();
		expect(workspaceCalls()).toBe(1);
		expect(deps.copyDefaultDecks).toHaveBeenCalledOnce();
		expect(deps.startReminders).toHaveBeenCalledOnce();
	});
});

describe('useShellServices: the interface language', () => {
	const followedInput = () => followed.mock.calls.map(([input]) => input);

	it('waits for the boot and the workspace list, then follows the current workspace', async () => {
		let answer: (list: Workspace[]) => void = () => {};
		remount(
			testContext({
				user: { interfaceLanguage: 'de' },
				routes: { 'GET /api/workspaces': () => new Promise<Workspace[]>((resolve) => (answer = resolve)) }
			})
		);
		expect(followed).not.toHaveBeenCalled();
		booted = true;
		flushSync();
		expect(workspaceCalls()).toBe(1);
		expect(followed).not.toHaveBeenCalled();
		answer([zh, ja]);
		await vi.waitFor(() => expect(ctx.session.workspaces.loaded).toBe(true));
		flushSync();
		expect(followedInput()).toEqual([{ account: 'de', workspace: { id: 7, settings: {} } }]);
		updateWorkspaces(ctx.session.workspaces, (s) => ({ ...s, current: ja }));
		flushSync();
		expect(followedInput()).toEqual([
			{ account: 'de', workspace: { id: 7, settings: {} } },
			{ account: 'de', workspace: { id: 8, settings: {} } }
		]);
	});

	it('follows the account of a restricted session without a workspace list', () => {
		remount(
			testContext({
				user: { interfaceLanguage: 'de', restriction: 'password_change' },
				routes: { 'GET /api/workspaces': [zh] }
			})
		);
		expect(followed).not.toHaveBeenCalled();
		booted = true;
		flushSync();
		expect(ctx.session.workspaces.loaded).toBe(false);
		expect(followedInput()).toEqual([{ account: 'de', workspace: null }]);
		expect(followed.mock.calls[0][1].remembered).toBeNull();
	});
});

describe('useShellServices: no half-drawn switch into another language', () => {
	it('a switch the language follow reloads for keeps the current workspace; one it does not switches in place', async () => {
		remount(testContext({ user: { interfaceLanguage: '' }, routes: { 'GET /api/workspaces': [zh, ja] } }));
		const session = await boot();
		expect(session.workspaces.current?.id).toBe(7);
		followed.mockClear();
		followed.mockReturnValueOnce(true);
		session.workspaces.select(8);
		expect(followed.mock.calls.map(([input]) => input)).toEqual([
			{ account: '', workspace: { id: 8, settings: {} } }
		]);
		expect(session.workspaces.current?.id).toBe(7);
		expect(ctx.deps.local()?.getItem('qinqin.workspace')).toBe('8');
		followed.mockReturnValueOnce(false);
		session.workspaces.select(8);
		expect(session.workspaces.current?.id).toBe(8);
	});

	it('the saved `me` of the start decides nothing: no follow and no switch reload until `me` itself answers', async () => {
		const restored = vi.spyOn(Auth.prototype, 'restored', 'get').mockReturnValue(true);
		try {
			remount(testContext({ user: { interfaceLanguage: 'de' }, routes: { 'GET /api/workspaces': [zh, ja] } }));
			const session = await boot();
			expect(followed).not.toHaveBeenCalled();
			session.workspaces.select(8);
			expect(followed).not.toHaveBeenCalled();
			expect(session.workspaces.current?.id).toBe(8);
		} finally {
			restored.mockRestore();
		}
	});
});

describe('useShellServices: the time zone and the session event', () => {
	it('follows the zone of the signed-in user, not of a restricted session, and again for a new session', () => {
		expect(zone.mock.calls).toEqual([[1]]);
		const first = zone.mock.contexts[0];
		newSession(ctx);
		flushSync();
		expect(zone.mock.calls).toEqual([[1], [1]]);
		expect(zone.mock.contexts[1]).not.toBe(first);
		remount(testContext({ user: { restriction: 'password_change' } }));
		expect(zone.mock.calls).toEqual([[null]]);
	});

	it('records a session event for the active workspace once the list is in, and for each one switched to', async () => {
		expect(recorded).not.toHaveBeenCalled();
		const session = await boot();
		expect(recorded.mock.calls).toEqual([[7]]);
		updateWorkspaces(session.workspaces, (s) => ({ ...s, current: ja }));
		flushSync();
		expect(recorded.mock.calls).toEqual([[7], [8]]);
	});
});
