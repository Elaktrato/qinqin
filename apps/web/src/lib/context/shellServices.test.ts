// The root layout's services (#593): each starts for a session, its stop stops it, and a new session starts its own
// set. Timers are the context's manual timers and events go to its fake window and document (no wall clock).
import { describe, expect, it, vi } from 'vitest';
import type { Workspace } from '#lib/api/types.ts';
import { newSession, testContext, type ManualTimers } from '#lib/testing/context.ts';
import type { Session } from './session.svelte';
import {
	PREPARE_DELAY_MS,
	accountFollower,
	loadSessionApp,
	loadShellWorkspaces,
	shellServiceDeps,
	startLoadedSessionServices,
	startSessionFeeds,
	startWorkspaceServices,
	watchResume
} from './shellServices';

const ws: Workspace = { id: 7, language: 'zh', name: '', settings: {}, updatedAt: '2026-01-01T00:00:00Z' };

function fakes() {
	const widget = { request: vi.fn(), stop: vi.fn() };
	const stopReminders = vi.fn();
	return {
		widget,
		stopReminders,
		deps: shellServiceDeps({
			startReminders: vi.fn(() => stopReminders),
			startPhoneWidget: vi.fn(() => widget),
			prepareActiveWorkspace: vi.fn(async () => {}),
			flushPending: vi.fn(async () => true),
			copyDefaultDecks: vi.fn(async () => 0)
		})
	};
}

type Dispatcher = { dispatch(event: Event): void; visibilityState: string };

describe('startSessionFeeds', () => {
	it('starts the announcements, the bell and the warnings of the session', () => {
		const session = testContext().session;
		const started = [
			vi.spyOn(session.announcements, 'start').mockImplementation(() => {}),
			vi.spyOn(session.inbox, 'start').mockImplementation(() => {}),
			vi.spyOn(session.warnings, 'start').mockImplementation(() => {})
		];
		startSessionFeeds(session);
		for (const spy of started) expect(spy).toHaveBeenCalledOnce();
	});
});

describe('loadShellWorkspaces', () => {
	it('loads the list and clears an earlier error', async () => {
		const session = testContext({ routes: { 'GET /api/workspaces': [ws] } }).session;
		session.workspaces.loadError = 'earlier';
		await loadShellWorkspaces(session);
		expect(session.workspaces.loaded).toBe(true);
		expect(session.workspaces.loadError).toBe('');
	});

	it('keeps a failure as the message the retry shows', async () => {
		const session = testContext({ routes: {} }).session;
		await loadShellWorkspaces(session);
		expect(session.workspaces.loadError).not.toBe('');
	});

	it('does nothing without a session', async () => {
		await expect(loadShellWorkspaces(null)).resolves.toBeUndefined();
	});
});

describe('loadSessionApp', () => {
	it('starts the outbox, loads the switches, the permissions and the list, then copies the default decks', async () => {
		const ctx = testContext({ routes: { 'GET /api/workspaces': [ws] } });
		const session = ctx.session;
		const outbox = vi.spyOn(session.outbox, 'start').mockImplementation(() => {});
		const features = vi.spyOn(session.features, 'load').mockResolvedValue();
		const permissions = vi.spyOn(session.permissions, 'load').mockResolvedValue();
		const { deps } = fakes();
		loadSessionApp(session, deps);
		expect(outbox).toHaveBeenCalledOnce();
		expect(features).toHaveBeenCalledOnce();
		expect(permissions).toHaveBeenCalledOnce();
		await vi.waitFor(() => expect(deps.copyDefaultDecks).toHaveBeenCalledWith(session));
		expect(session.workspaces.list).toEqual([ws]);
	});

	it('copies nothing into a session that ended while the list loaded', async () => {
		let answer: (list: Workspace[]) => void = () => {};
		const ctx = testContext({
			routes: { 'GET /api/workspaces': () => new Promise<Workspace[]>((resolve) => (answer = resolve)) }
		});
		const session = ctx.session;
		// A list already in (the saved one of #485): only the session's end stops the copy.
		session.workspaces.set({ list: [ws], current: ws }, true);
		vi.spyOn(session.outbox, 'start').mockImplementation(() => {});
		vi.spyOn(session.features, 'load').mockResolvedValue();
		vi.spyOn(session.permissions, 'load').mockResolvedValue();
		const load = session.workspaces.load.bind(session.workspaces);
		let settled = false;
		vi.spyOn(session.workspaces, 'load').mockImplementation(() => load().finally(() => (settled = true)));
		const { deps } = fakes();
		loadSessionApp(session, deps);
		newSession(ctx);
		answer([ws]);
		// vi.waitFor checks again from a timer, so once it sees the load settled every promise callback chained
		// on it (the copy's decision) has run.
		await vi.waitFor(() => expect(settled).toBe(true));
		expect(deps.copyDefaultDecks).not.toHaveBeenCalled();
	});
});

describe('startWorkspaceServices', () => {
	function setup() {
		const ctx = testContext();
		const { deps } = fakes();
		const stop = startWorkspaceServices(ctx.app, ctx.session, 7, deps);
		return {
			ctx,
			deps,
			stop,
			timers: ctx.deps.timers as ManualTimers,
			window: ctx.deps.window as unknown as Dispatcher,
			document: ctx.deps.document as unknown as Dispatcher
		};
	}

	it('sends the waiting script answers at once and prepares the queue after the delay', () => {
		const { ctx, deps, timers } = setup();
		expect(deps.flushPending).toHaveBeenCalledOnce();
		expect(vi.mocked(deps.flushPending).mock.calls[0][1]).toBe(7);
		expect(deps.prepareActiveWorkspace).not.toHaveBeenCalled();
		timers.advance(PREPARE_DELAY_MS);
		expect(deps.prepareActiveWorkspace).toHaveBeenCalledExactlyOnceWith(ctx.app);
	});

	it('posts the waiting answers through the session event log', () => {
		const { ctx, deps } = setup();
		const post = vi.spyOn(ctx.session.events, 'post').mockResolvedValue(undefined as never);
		const send = vi.mocked(deps.flushPending).mock.calls[0][2];
		void send([]);
		expect(post).toHaveBeenCalledWith([]);
	});

	it('sends again when the browser is back online and both run again when the tab comes back', () => {
		const { deps, window, document } = setup();
		window.dispatch(new Event('online'));
		expect(deps.flushPending).toHaveBeenCalledTimes(2);
		document.visibilityState = 'hidden';
		document.dispatch(new Event('visibilitychange'));
		expect(deps.flushPending).toHaveBeenCalledTimes(2);
		document.visibilityState = 'visible';
		document.dispatch(new Event('visibilitychange'));
		expect(deps.flushPending).toHaveBeenCalledTimes(3);
		expect(deps.prepareActiveWorkspace).toHaveBeenCalledOnce();
	});

	it('stops: no timer left and no listener answers', () => {
		const { deps, stop, timers, window, document } = setup();
		stop();
		expect(timers.pending()).toBe(0);
		window.dispatch(new Event('online'));
		document.dispatch(new Event('visibilitychange'));
		timers.advance(PREPARE_DELAY_MS);
		expect(deps.flushPending).toHaveBeenCalledOnce();
		expect(deps.prepareActiveWorkspace).not.toHaveBeenCalled();
	});
});

describe('startLoadedSessionServices', () => {
	it('starts reminders and the phone widget for the session, and stops both', () => {
		const ctx = testContext();
		const { deps, widget, stopReminders } = fakes();
		const started = startLoadedSessionServices(ctx.app, ctx.session, deps);
		expect(deps.startReminders).toHaveBeenCalledExactlyOnceWith(ctx.session);
		expect(deps.startPhoneWidget).toHaveBeenCalledExactlyOnceWith(ctx.session, ctx.app.offline);
		expect(started.widget).toBe(widget);
		started.stop();
		expect(stopReminders).toHaveBeenCalledOnce();
		expect(widget.stop).toHaveBeenCalledOnce();
	});

	it('starts a new set for a new session', () => {
		const ctx = testContext();
		const { deps, stopReminders } = fakes();
		const first: Session = ctx.session;
		startLoadedSessionServices(ctx.app, first, deps).stop();
		newSession(ctx);
		expect(ctx.session).not.toBe(first);
		startLoadedSessionServices(ctx.app, ctx.session, deps);
		expect(vi.mocked(deps.startReminders).mock.calls.map(([s]) => s)).toEqual([first, ctx.session]);
		expect(stopReminders).toHaveBeenCalledOnce();
	});
});

describe('watchResume', () => {
	it('reloads the phone navigation and the workspace order when the tab comes back, until stopped', () => {
		const ctx = testContext();
		const document = ctx.deps.document as unknown as Dispatcher;
		const resume = vi.spyOn(ctx.app.navLayout, 'resume').mockResolvedValue(undefined as never);
		const order = vi.spyOn(ctx.session.workspaces, 'reloadOrder').mockResolvedValue(undefined as never);
		const stop = watchResume(ctx.app);
		document.visibilityState = 'hidden';
		document.dispatch(new Event('visibilitychange'));
		expect(resume).not.toHaveBeenCalled();
		document.visibilityState = 'visible';
		document.dispatch(new Event('visibilitychange'));
		expect(resume).toHaveBeenCalledOnce();
		expect(order).toHaveBeenCalledOnce();
		stop();
		document.dispatch(new Event('visibilitychange'));
		expect(resume).toHaveBeenCalledOnce();
	});

	it('leaves the workspace order alone for a restricted session', () => {
		const ctx = testContext({ user: { restriction: 'password_change' } });
		const document = ctx.deps.document as unknown as Dispatcher;
		vi.spyOn(ctx.app.navLayout, 'resume').mockResolvedValue(undefined as never);
		const order = vi.spyOn(ctx.session.workspaces, 'reloadOrder').mockResolvedValue(undefined as never);
		const stop = watchResume(ctx.app);
		document.dispatch(new Event('visibilitychange'));
		expect(order).not.toHaveBeenCalled();
		stop();
	});
});

describe('accountFollower', () => {
	it('loads the account rows once per user and forgets them at sign-out', () => {
		const ctx = testContext();
		const { app } = ctx;
		const theme = vi.spyOn(app.theme, 'setUser').mockResolvedValue(undefined as never);
		const nav = vi.spyOn(app.navLayout, 'setUser').mockResolvedValue(undefined as never);
		const keys = vi.spyOn(app.shortcuts, 'setUser').mockResolvedValue(undefined as never);
		const load = vi.spyOn(app.fonts, 'load').mockResolvedValue(undefined as never);
		const clear = vi.spyOn(app.fonts, 'clear').mockImplementation(() => {});
		const follow = accountFollower(app);
		follow(1);
		follow(1);
		expect(theme.mock.calls).toEqual([[1]]);
		expect(nav.mock.calls).toEqual([[1]]);
		expect(keys.mock.calls).toEqual([[1]]);
		expect(load).toHaveBeenCalledOnce();
		follow(null);
		expect(theme.mock.calls).toEqual([[1], [null]]);
		expect(clear).toHaveBeenCalledOnce();
	});
});
