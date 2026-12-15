// When the root layout's services run (#593, record 0009): the effects that follow the app context's auth and
// session and start or stop the services of lib/context/shellServices.ts. Each effect reads exactly what decides
// its service, so a change elsewhere (another workspace, a token refresh) restarts nothing else. The layout calls
// useShellServices once while it initialises; the effects are the layout's and stop when it unmounts.

import { untrack } from 'svelte';
import type { PhoneWidgetHandle } from '#lib/home/phoneWidget.ts';
import type { AppContext } from './app.svelte';
import type { Session } from './session.svelte';
import {
	accountFollower,
	followShellLanguage,
	loadSessionApp,
	shellServiceDeps,
	startLoadedSessionServices,
	startSessionFeeds,
	startWorkspaceServices,
	watchResume,
	type ShellServiceDeps
} from './shellServices';

/**
 * useShellServices registers the layout's service effects; `booted` reads whether the boot (the saved `me`, or
 * `me` itself) is done. Call it during component initialisation (or inside `$effect.root`).
 */
export function useShellServices(app: AppContext, booted: () => boolean, over: Partial<ShellServiceDeps> = {}): void {
	const deps = shellServiceDeps(over);
	// A signed-in session that is not restricted (forced password change, MFA enrolment); null otherwise.
	const full = (): Session | null => (app.auth.token !== null && app.auth.restriction === null ? app.session : null);

	$effect(() => {
		const s = full();
		if (s !== null) untrack(() => startSessionFeeds(s));
	});

	// The session whose app is loaded; guards the effect against loading again on unrelated re-runs.
	let loadedSession: Session | null = null;
	$effect(() => {
		if (!booted()) return;
		const current = app.session;
		if (current === null) {
			loadedSession = null;
			return;
		}
		// Nothing of the app loads for a restricted session; the effect runs
		// again when the restriction clears.
		if (app.auth.restriction !== null) return;
		if (current === loadedSession) return;
		loadedSession = current;
		loadSessionApp(current, deps);
	});

	$effect(() => followShellLanguage(app, booted()));

	$effect(() => {
		const current = app.session;
		const id =
			current?.workspaces.loaded && app.auth.restriction === null
				? (current.workspaces.current?.id ?? null)
				: null;
		if (current === null || id === null) return;
		return startWorkspaceServices(app, current, id, deps);
	});

	// Stops with the session, a restriction or the layout; the widget is asked again when the workspace changes.
	let widget: PhoneWidgetHandle | null = null;
	$effect(() => {
		const current = app.session;
		if (current === null || !current.workspaces.loaded || app.auth.restriction !== null) return;
		const started = untrack(() => startLoadedSessionServices(app, current, deps));
		widget = started.widget;
		return () => {
			started.stop();
			if (widget === started.widget) widget = null;
		};
	});
	$effect(() => {
		void app.session?.workspaces.current?.id;
		untrack(() => widget?.request());
	});

	const followUser = accountFollower(app);
	$effect(() => {
		followUser(
			booted() && app.auth.token !== null && app.auth.restriction === null ? (app.auth.user?.id ?? null) : null
		);
	});

	$effect(() => watchResume(app));

	// The learner's time zone history (and, once per account, the browser
	// zone as its default) loads right after sign-in; every "day" follows it.
	// Signing out forgets it, so signing in again (same user, no reload)
	// loads it again instead of falling back to the browser zone.
	// Not for a restricted session: the zone call would 403 and loop.
	$effect(() => {
		void app.session?.zone.follow(app.auth.restriction === null ? (app.auth.user?.id ?? null) : null);
	});

	// One session event per workspace per learner day, recorded for whichever
	// workspace is active once the list is in: the first one at load and any
	// the user switches to or creates later (receipts keep it once a day).
	$effect(() => {
		const session = app.session;
		const id = session?.workspaces.loaded ? (session.workspaces.current?.id ?? null) : null;
		// The receipt is keyed by the learner day, so wait for the zone to settle.
		if (id !== null) void session?.events.recordSessionWhenSettled(id);
	});
}
