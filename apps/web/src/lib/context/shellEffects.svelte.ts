// When the root layout's services run (#593, record 0009): the effects that follow the app context's auth and
// session and start or stop the services of lib/context/shellServices.ts. Each effect reads exactly what decides
// its service, so a change elsewhere (another workspace, a token refresh) restarts nothing else. The layout calls
// useSessionFeeds and then useShellServices once while it initialises, at the places its effects always had (the
// feeds before its boot `onMount`, the rest after it); the effects are the layout's and stop when it unmounts.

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
	switchReloadsLanguage,
	watchResume,
	type ShellServiceDeps
} from './shellServices';

/** What the effects read of auth. */
interface SignedInState {
	readonly signedIn: boolean;
	/** A signed-in session that is restricted (forced password change, MFA enrolment). */
	readonly restricted: boolean;
	/** The signed-in user's id, null when none is known. */
	readonly user: number | null;
}

/**
 * signedInState: what the effects read of auth, as `$derived`s, so an effect that reads them re-runs when they
 * change, not on every `auth.set` (a `me` refresh of the same user replaces the whole auth state).
 */
function signedInState(app: AppContext): SignedInState {
	const signedIn = $derived(app.auth.token !== null);
	const restricted = $derived(signedIn && app.auth.restriction !== null);
	const user = $derived(app.auth.user?.id ?? null);
	return {
		get signedIn() {
			return signedIn;
		},
		get restricted() {
			return restricted;
		},
		get user() {
			return user;
		}
	};
}

/**
 * useSessionFeeds registers the effect that starts the feeds of a full (not restricted) session
 * (startSessionFeeds). Call it during component initialisation (or inside `$effect.root`).
 */
export function useSessionFeeds(app: AppContext): void {
	const auth = signedInState(app);
	const full = $derived(auth.signedIn && !auth.restricted ? app.session : null);
	$effect(() => {
		const s = full;
		if (s !== null) untrack(() => startSessionFeeds(s));
	});
}

/**
 * useShellServices registers the layout's other service effects; `booted` reads whether the boot (the saved `me`,
 * or `me` itself) is done. Call it during component initialisation (or inside `$effect.root`).
 */
export function useShellServices(app: AppContext, booted: () => boolean, over: Partial<ShellServiceDeps> = {}): void {
	const deps = shellServiceDeps(over);
	const auth = signedInState(app);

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
		if (auth.restricted) return;
		if (current === loadedSession) return;
		loadedSession = current;
		loadSessionApp(current, deps);
	});

	$effect(() => followShellLanguage(app, booted()));
	// A switch to a workspace in another interface language reloads straight away (switchReloadsLanguage).
	$effect(() => {
		const current = app.session;
		if (current === null) return;
		return current.workspaces.onSwitch((target) => untrack(() => booted() && switchReloadsLanguage(app, target)));
	});

	$effect(() => {
		const current = app.session;
		const id = current?.workspaces.loaded && !auth.restricted ? (current.workspaces.current?.id ?? null) : null;
		if (current === null || id === null) return;
		return startWorkspaceServices(app, current, id, deps);
	});

	// Stops with the session, a restriction or the layout; the widget is asked again when the workspace changes.
	let widget: PhoneWidgetHandle | null = null;
	$effect(() => {
		const current = app.session;
		if (current === null || !current.workspaces.loaded || auth.restricted) return;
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
		followUser(booted() && auth.signedIn && !auth.restricted ? auth.user : null);
	});

	$effect(() => watchResume(app));

	// The learner's time zone history (and, once per account, the browser
	// zone as its default) loads right after sign-in; every "day" follows it.
	// Signing out forgets it, so signing in again (same user, no reload)
	// loads it again instead of falling back to the browser zone.
	// Not for a restricted session: the zone call would 403 and loop.
	$effect(() => {
		void app.session?.zone.follow(auth.restricted ? null : auth.user);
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
