// The services the root layout starts for the app context and its session (#593, record 0009): plain functions,
// each starting one concern and returning what stops it. The layout's effects (lib/context/shellEffects.svelte.ts)
// decide when: which session, whether it is restricted, whether its workspaces are loaded, which one is current.
// What stops with the session's end (its timers, its listeners) the session's dispose stops anyway; the stops here
// are for the moments the session lives on (another workspace, a restriction, the layout unmounting).

import { untrack } from 'svelte';
import { errorText } from '#lib/api/apiErrors.ts';
import { catalogueLanguage, getLanguage, t } from '#lib/i18n/index.ts';
import { browserLanguages, followInterfaceLanguage } from '#lib/i18n/interfaceLanguage.ts';
import { reloadPage } from '#lib/i18n/reloadPage.ts';
import { rememberedWorkspace } from '#lib/workspace/workspaces.svelte.ts';
import { prepareActiveWorkspace } from '#lib/pwa/prepareRuntime.ts';
import { startReminders } from '#lib/reminders/runtime.ts';
import { startPhoneWidget, type PhoneWidgetHandle } from '#lib/home/phoneWidget.ts';
import { flushPending } from '#lib/features/scripts/pending.ts';
import type { AppContext } from './app.svelte';
import type { Session } from './session.svelte';

/** How long after the active workspace is up its study queue is prepared for offline use. */
export const PREPARE_DELAY_MS = 4000;

/** What the services call; a test replaces the parts it watches. */
export interface ShellServiceDeps {
	startReminders(session: Session): () => void;
	startPhoneWidget(session: Session, offline: AppContext['offline']): PhoneWidgetHandle;
	prepareActiveWorkspace(app: AppContext): Promise<void>;
	flushPending: typeof flushPending;
	copyDefaultDecks(session: Session): Promise<unknown>;
}

/** shellServiceDeps: the production services, with `over` replacing some. */
export function shellServiceDeps(over: Partial<ShellServiceDeps> = {}): ShellServiceDeps {
	return {
		startReminders: (session) => startReminders(session),
		startPhoneWidget: (session, offline) => startPhoneWidget(session, offline),
		prepareActiveWorkspace,
		flushPending,
		// Loaded on demand: the add-to-deck plan stays out of the first page's bundle.
		copyDefaultDecks: (session) =>
			import('#lib/groups/defaults/sessionDecks.ts').then((m) => m.copyDefaultDecks(session)),
		...over
	};
}

/**
 * startSessionFeeds starts what a full (not restricted) session loads once and again when the tab comes back: the
 * announcements (#320), the bell's unread count (#365, also after each navigation) and a moderator's warnings
 * (#329, once). The session's end stops them.
 */
export function startSessionFeeds(session: Session): void {
	session.announcements.start();
	session.inbox.start();
	session.warnings.start();
}

/**
 * loadShellWorkspaces loads the workspace list; a failure shows a message with "Try again" (the session's token
 * stays, so a transient error is recoverable).
 */
export async function loadShellWorkspaces(session: Session | null): Promise<void> {
	const workspaces = session?.workspaces;
	if (workspaces === undefined) return;
	workspaces.loadError = '';
	try {
		await workspaces.load();
	} catch (err) {
		workspaces.loadError = errorText(err, t('app.workspaces.loadFailed'));
	}
}

/**
 * loadSessionApp loads the app once per session: the workspaces, the feature switches, the installed dictionaries
 * (their meaning languages order them by default), and the review outbox
 * (reviews queued while offline drain on whichever route the user opens). A new session is a new set of objects
 * (record 0009), so nothing of the previous user is left to drop here.
 */
export function loadSessionApp(session: Session, deps: ShellServiceDeps): void {
	session.outbox.start();
	void session.features.load();
	void session.permissions.load();
	void session.dictionaries.load();
	// Then the decks a default gave this user (#314), into the workspaces just loaded.
	void loadShellWorkspaces(session).then(() => {
		if (!session.alive || !session.workspaces.loaded) return;
		void deps.copyDefaultDecks(session).catch(() => undefined);
	});
}

/**
 * startWorkspaceServices runs while workspace `workspaceId` is the active one of a loaded, unrestricted session:
 *
 * - today's study queue is kept available offline: a few seconds after the active workspace is up, and again
 *   whenever the app comes back to the front (throttled inside; a no-op without a controlling worker);
 * - offline script answers (#204) wait in the browser; they are sent when the app starts, when the browser comes
 *   back online and when the app returns to the front, not only when /scripts opens.
 */
export function startWorkspaceServices(
	app: AppContext,
	session: Session,
	workspaceId: number,
	deps: ShellServiceDeps
): () => void {
	const { timers, window, document } = session.deps;
	const prepare = () => void deps.prepareActiveWorkspace(app);
	const timer = timers.set(prepare, PREPARE_DELAY_MS);
	const onVisiblePrepare = () => {
		if (document?.visibilityState === 'visible') prepare();
	};
	document?.addEventListener('visibilitychange', onVisiblePrepare);

	const flush = () =>
		void deps.flushPending(session.deps.local(), workspaceId, (events) => session.events.post(events));
	flush();
	const onVisibleFlush = () => {
		if (document?.visibilityState === 'visible') flush();
	};
	window?.addEventListener('online', flush);
	document?.addEventListener('visibilitychange', onVisibleFlush);
	return () => {
		timers.clear(timer);
		document?.removeEventListener('visibilitychange', onVisiblePrepare);
		window?.removeEventListener('online', flush);
		document?.removeEventListener('visibilitychange', onVisibleFlush);
	};
}

export interface LoadedSessionServices {
	/** The home-screen widget's feed: the layout asks it again when the current workspace changes. */
	readonly widget: PhoneWidgetHandle;
	stop(): void;
}

/**
 * startLoadedSessionServices runs while the session's workspaces are loaded and it is not restricted:
 *
 * - reminders (#137): facts for the server and local notifications for the Android shell, only for accounts that
 *   turned them on (lib/reminders/runtime.ts reads the row);
 * - the Android home-screen widget (#468): the current workspace's counts handed to the shell (lib/home/phoneWidget),
 *   sent again when the workspace changes (`widget.request()`); the session's end (signing out) clears the widget.
 */
export function startLoadedSessionServices(
	app: AppContext,
	session: Session,
	deps: ShellServiceDeps
): LoadedSessionServices {
	const stopReminders = deps.startReminders(session);
	const widget = deps.startPhoneWidget(session, app.offline);
	return {
		widget,
		stop: () => {
			stopReminders();
			widget.stop();
		}
	};
}

/**
 * watchResume: back to the front, another device may have changed the phone navigation or the workspace order
 * (#398). Returns the stop.
 */
export function watchResume(app: AppContext): () => void {
	const document = app.deps.document;
	if (document === null) return () => undefined;
	const onVisible = () => {
		if (document.visibilityState !== 'visible') return;
		void app.navLayout.resume();
		// …and the workspace order (#398).
		if (app.auth.restriction === null) void app.session?.workspaces.reloadOrder();
	};
	document.addEventListener('visibilitychange', onVisible);
	return () => document.removeEventListener('visibilitychange', onVisible);
}

/**
 * accountFollower: the person's appearance row, phone navigation, shortcuts and installed font pack faces, loaded
 * once per signed-in user (null: none, or a restricted session); signing out forgets them and keeps what is
 * painted. The returned function takes the user id each time it may have changed and acts only on a change.
 */
export function accountFollower(app: AppContext): (user: number | null) => void {
	let followed: number | null | undefined = undefined;
	return (id) => {
		if (id === followed) return;
		followed = id;
		void app.theme.setUser(id);
		void app.navLayout.setUser(id);
		void app.shortcuts.setUser(id);
		// The installed font pack faces (#97): the list needs a session.
		if (id === null) app.fonts.clear();
		else void app.fonts.load();
	};
}

/**
 * switchReloadsLanguage: asked before the person switches to another workspace (Workspaces.onSwitch). When that
 * workspace's interface language has another catalogue than the running one, it mirrors the language and reloads at
 * once (under followInterfaceLanguage's guard) and answers true, so the page never draws the new workspace in the old
 * language before the reload. Otherwise false: the switch happens in place and followShellLanguage follows it.
 */
export function switchReloadsLanguage(
	app: AppContext,
	target: { id: number; settings?: Readonly<Record<string, unknown>> | null }
): boolean {
	const user = app.auth.user;
	if (user === null || app.auth.restored || app.auth.restriction !== null) return false;
	return followInterfaceLanguage(
		{ account: user.interfaceLanguage, workspace: { id: target.id, settings: target.settings } },
		{
			running: getLanguage(),
			storage: app.deps.local(),
			session: app.deps.session(),
			browser: browserLanguages(),
			catalogue: catalogueLanguage,
			// Another workspace's pages open at their top.
			reload: () => reloadPage({ keepPlace: false })
		}
	);
}

/**
 * followShellLanguage: the interface language of this page load (#297, lib/i18n/interfaceLanguage.ts). Once `me`
 * and the workspace list are in, and whenever the current workspace, its setting or the account setting changes,
 * the current workspace's language (else the account's) is mirrored and, when its catalogue is not the running
 * one, the page reloads once under the guard. Until the list loads (offline, a failing list) the start's language
 * stays. A restricted session loads no workspaces: it follows the account unless a remembered workspace decides the
 * start. Called from an effect: what it reads before the follow is what the effect follows.
 */
export function followShellLanguage(app: AppContext, booted: boolean): void {
	const user = app.auth.user;
	// The saved `me` of the start may name the language from before the change that caused this reload: wait for
	// `me` itself, or the page reloads back into the old language once.
	if (!booted || user === null || app.auth.restored) return;
	const restrictedNow = app.auth.restriction !== null;
	const workspaces = app.session?.workspaces;
	if (!restrictedNow && (workspaces === undefined || !workspaces.loaded || workspaces.loadError !== '')) return;
	const current = restrictedNow ? null : (workspaces?.current ?? null);
	const storage = app.deps.local();
	untrack(() =>
		followInterfaceLanguage(
			{
				account: user.interfaceLanguage,
				workspace: current === null ? null : { id: current.id, settings: current.settings }
			},
			{
				running: getLanguage(),
				storage,
				session: app.deps.session(),
				browser: browserLanguages(),
				catalogue: catalogueLanguage,
				reload: reloadPage,
				remembered: current === null ? rememberedWorkspace(storage) : null
			}
		)
	);
}
