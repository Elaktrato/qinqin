// The app context (record 0009): one per tab, created by the root layout and
// disposed when it unmounts. It holds what is tab-wide and outlives a sign-in
// (auth, connectivity, the install prompt, the service worker's update, the Android app's own update, the
// sign-out prompt, the theme, the navigation layout and the font faces) and the current session, which it follows from auth: a session
// exists while a token does, a user other than the session's ends it
// (`switched`), a sign-out or a 401 ends it with that reason.

import { setApiObserver } from '../api/client';
import { createPackFaces, type PackFaces } from '../fonts/packFaces.svelte';
import { createNavLayoutStore, type NavLayoutStore } from '../frame/navLayoutStore.svelte';
import { HomeEditRequest } from '../widgets/edit/editRequest.svelte';
import { InstallPrompt } from '../pwa/installPrompt.svelte';
import { AppUpdateState } from '../pwa/appUpdate.svelte';
import { appUpdateDoor } from '../native/appUpdate';
import { createThemeStore, type ThemeStore } from '../theme/store.svelte';
import { ShortcutStore } from '../shortcuts/store.svelte';
import { Connectivity } from '../pwa/offlineState.svelte';
import { MaintenanceState } from '../maintenance/state.svelte';
import { BrandingState } from '../branding/state.svelte';
import { createWorkerRegistration, type WorkerRegistration } from '../pwa/register.svelte';
import { Auth, type AuthState } from '#lib/auth/auth.svelte.ts';
import type { AppDeps } from './deps';
import type { QueuedCounts } from '#lib/studycore/outbox.ts';
import { createSession, type Session, type SessionEndReason } from './session.svelte';

/** The tab's app context (record 0009): the state that outlives a sign-in, and the current session. */
export class AppContext {
	readonly deps: AppDeps;
	readonly auth: Auth;
	/** Online or not, saved copies, the queued and prepared counts (the offline banner). */
	readonly offline: Connectivity;
	/** The server's maintenance mode (#340): the banner, and what ends it. */
	readonly maintenance: MaintenanceState;
	/** The server's own name, accent colour and logo, and its legal pages (#339). */
	readonly branding: BrandingState;
	/** The deferred browser install prompt. */
	readonly install = new InstallPrompt();
	/** The service worker's registration and its waiting update. */
	readonly worker: WorkerRegistration;
	/** The Android app's own update (#731): the notice and the About line; nothing in a browser. */
	readonly appUpdate: AppUpdateState;
	/** The installed themes, the person's appearance row and the device's light/dark switch. */
	readonly theme: ThemeStore;
	/** The learner's keyboard shortcuts (#306): their keys, the screen's scopes, the `?` overlay. */
	readonly shortcuts = new ShortcutStore();
	/** The person's phone navigation (bottom bar or side menu). */
	readonly navLayout: NavLayoutStore;
	/** A request to open Home's edit mode from a link elsewhere (#493). */
	readonly homeEdit = new HomeEditRequest();
	/** The faces of the installed font packs. */
	readonly fonts: PackFaces;
	/** The number of unsent reviews the sign-out dialog is asking about; null = no dialog. */
	logoutPrompt = $state<number | null>(null);
	/** The same by kind (#455: card changes made offline wait too); null = no dialog or not known. */
	logoutKinds = $state.raw<QueuedCounts | null>(null);
	/** True once a client-side navigation has happened in this visit; false while the visit's first page shows. The
	 * first page mounts after the app boots, so its own afterNavigate misses the 'enter' (#356: /study). */
	navigated = $state(false);
	/** Task flows on screen that take the whole window (design review 2026-12-29: a study session, a course lesson,
	 * a drill round, a practice exam). While above 0 the frame hides its top and bottom bars; each flow has its own ✕.
	 * A count, so a flow replacing another never shows the bars for a frame. */
	focusFlows = $state(0);
	#session = $state.raw<Session | null>(null);
	// The stop of the running start(); null while not started.
	#stop: (() => void) | null = null;

	constructor(deps: AppDeps) {
		this.deps = deps;
		this.offline = new Connectivity({ now: deps.now, timers: deps.timers, browserOnline: deps.online });
		// When maintenance ends, what waited (reviews, lookups) is sent now
		// instead of at the next back-off step.
		this.maintenance = new MaintenanceState({
			api: deps.api,
			timers: deps.timers,
			onEnd: () => {
				void this.#session?.outbox.flush();
				void this.#session?.lookups.recorder.flush();
			}
		});
		this.branding = new BrandingState({ api: deps.api });
		this.worker = createWorkerRegistration(
			deps.worker ?? {
				isSecureContext: false,
				serviceWorker: undefined,
				reload: () => undefined,
				setInterval: () => 0
			}
		);
		this.theme = createThemeStore({ storage: deps.local });
		this.navLayout = createNavLayoutStore({ storage: deps.local, now: deps.now });
		this.fonts = createPackFaces();
		this.appUpdate = new AppUpdateState({
			door: deps.appUpdate === undefined ? appUpdateDoor() : deps.appUpdate,
			timers: deps.timers,
			online: deps.online
		});
		this.auth = new Auth(deps, (state, reason) => this.#follow(state, reason));
	}

	/** The current session, or null while signed out. */
	get session(): Session | null {
		return this.#session;
	}

	/**
	 * start connects the context to the tab: the API client's observer (a 401,
	 * a restriction, a deleted workspace, every answer), the other tabs'
	 * sign-ins, the browser's online events, the install prompt and the
	 * service worker. Returns the stop; a second call while running returns the
	 * same stop, and the stop runs once.
	 */
	start(): () => void {
		if (this.#stop !== null) return this.#stop;
		const removeObserver = setApiObserver({
			unauthorized: () => this.auth.expire(),
			restricted: () => this.auth.restricted(),
			workspaceGone: () => void this.#session?.recovery.recover(),
			answered: (headers) => this.offline.reportResponse(headers),
			unreachable: () => this.offline.reportNetworkFailure(),
			maintenance: (status) => this.maintenance.report(status)
		});
		const stops = [
			this.auth.followTabs(),
			this.offline.watch(this.deps.window),
			this.maintenance.watch(this.deps.window, this.deps.document),
			this.install.capture(this.deps.window as EventTarget | null),
			this.appUpdate.watch(this.deps.window, this.deps.document),
			removeObserver
		];
		void this.worker.register();
		let stopped = false;
		const stop = (): void => {
			if (stopped) return;
			stopped = true;
			if (this.#stop === stop) this.#stop = null;
			for (const fn of stops) fn();
		};
		this.#stop = stop;
		return stop;
	}

	/** dispose ends the current session and stops what start connected. */
	dispose(): void {
		this.#stop?.();
		this.#end('switched');
		this.offline.dispose();
	}

	#follow(state: AuthState, reason: SessionEndReason | undefined): void {
		const id = state.user?.id ?? null;
		const current = this.#session;
		// The session ends when the token goes, or when `me` names another user
		// than the one it holds; a user not known yet (`me` in flight) keeps it.
		if (
			current !== null &&
			(state.token === null || (id !== null && current.user !== null && id !== current.user))
		) {
			this.#end(reason ?? 'switched');
		}
		if (state.token === null) return;
		if (this.#session === null)
			this.#session = createSession({ ...this.deps, auth: this.auth, offline: this.offline }, id);
		else if (id !== null) this.#session.adopt(id);
	}

	#end(reason: SessionEndReason): void {
		const current = this.#session;
		if (current === null) return;
		this.#session = null;
		this.logoutPrompt = null;
		this.logoutKinds = null;
		current.dispose(reason);
		this.offline.endSession();
	}
}

/** createAppContext builds the tab's app context. */
export function createAppContext(deps: AppDeps): AppContext {
	return new AppContext(deps);
}
