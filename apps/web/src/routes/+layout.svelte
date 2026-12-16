<script lang="ts">
	import { errorText } from '#lib/api/apiErrors.ts';
	import { onDestroy, onMount, untrack } from 'svelte';
	import { afterNavigate, beforeNavigate, goto } from '$app/navigation';
	import { page } from '$app/state';
	import { APP_NAME } from '#lib/frame/app.ts';
	import { isShell, reportOutbox, startIncoming, startNative, type IncomingHandle } from '#lib/native/index.ts';
	import { deviceOutboxSize } from '#lib/studycore/outboxStore.ts';
	import { setDevicePort } from '#lib/reminders/device/port.ts';
	import { shellPort } from '#lib/reminders/device/shellPort.ts';
	import { catalogueLanguage, getLanguage, t } from '#lib/i18n/index.ts';
	import { browserLanguages, followInterfaceLanguage } from '#lib/i18n/interfaceLanguage.ts';
	import { reloadPage } from '#lib/i18n/reloadPage.ts';
	import { rememberedWorkspace } from '#lib/workspace/workspaces.svelte.ts';
	import FirstWorkspace from '#lib/starter/FirstWorkspace.svelte';
	import AccountMenu from '#lib/frame/AccountMenu.svelte';
	import { currentSection, frameSections, homeSection } from '#lib/frame/sections.ts';
	import { barHiddenOn } from '#lib/frame/barItems.ts';
	import BottomBar from '#lib/frame/BottomBar.svelte';
	import PhoneBar from '#lib/frame/PhoneBar.svelte';
	import TopBar from '#lib/frame/TopBar.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import {
		allowed as routeAllowed,
		normalizePath,
		redirectTarget,
		restrictedTarget,
		routeAccess
	} from '#lib/routing/routeAccess.ts';
	import NoticeBanners from '#lib/banners/NoticeBanners.svelte';
	import OfflineNote from '#lib/frame/OfflineNote.svelte';
	import { persistOnceNow } from '#lib/pwa/install.ts';
	import { prepareActiveWorkspace } from '#lib/pwa/prepareRuntime.ts';
	import { markAppStarted } from '#lib/pwa/bootRetry.ts';
	import { startReminders } from '#lib/reminders/runtime.ts';
	import { startPhoneWidget, type PhoneWidgetHandle } from '#lib/home/phoneWidget.ts';
	import { flushPending } from '#lib/features/scripts/pending.ts';
	import BrandLink from '#lib/frame/BrandLink.svelte';
	import LogoutDialog from '#lib/account/LogoutDialog.svelte';
	import StudyModal from '#lib/features/flashcards/setup/StudyModal.svelte';
	import ShortcutsOverlay from '#lib/shortcuts/ShortcutsOverlay.svelte';
	import { applyHanziVars, hanziVars } from '#lib/fonts/hanziVars.ts';
	import { applyReading, readingVars, saveLastReading } from '#lib/theme/reading.ts';
	import { watchTitle } from '#lib/branding/tabTitle.ts';
	import '../app.css';
	import '#lib/fonts/hanzi.css';
	import { existingApp, provideApp } from '#lib/context/context.ts';
	import { createAppContext } from '#lib/context/app.svelte.ts';
	import { browserDeps, webIndexedDB, webStorage } from '#lib/context/deps.ts';

	// The tab's app context (record 0009): a test may provide one; otherwise
	// the root layout creates it and disposes it when it unmounts.
	const given = existingApp();
	const app = provideApp(given ?? createAppContext(browserDeps()));
	onMount(() => {
		// The app has started: the boot retry (static/boot/retry.js) leaves a later failing import to the router (#352),
		// and its count of failed starts in a row ends (#444).
		markAppStarted();
		app.start();
	});
	// The Android shell's back button and system bars; nothing in a browser (lib/native).
	onMount(() => startNative());
	// Reminders on the phone: the shell's local notifications are the device channel's port (#137).
	onMount(() => {
		if (!isShell()) return;
		setDevicePort(shellPort);
		return () => setDevicePort(null);
	});
	onDestroy(() => {
		if (given === null) app.dispose();
	});
	// A text shared to the Android app, a selected text ("Look up in qinqin") or a tapped notification waits here
	// until the person is signed in and the workspaces are loaded, then opens (lib/native/incoming.ts).
	let incoming: IncomingHandle | null = null;
	onMount(() => {
		incoming = startIncoming({ ready: () => appReady, open: (href) => void goto(href) });
		return () => incoming?.stop();
	});

	let { children } = $props();

	let booted = $state(false);
	// The session (record 0009): the per-user state the shell shows.
	const session = $derived(app.session);
	// The session whose app is loaded; guards the effect below against
	// loading again on unrelated re-runs.
	let loadedSession: object | null = null;
	const workspaceError = $derived(session?.workspaces.loadError ?? '');

	const path = $derived(normalizePath(page.url.pathname));
	// The frame's sections (lib/frame/sections.ts): Search, the core features
	// that are switched on, Stats.
	const sections = $derived(
		frameSections(session?.features ?? { list: [], status: 'idle' }, session?.workspaces.current?.language ?? null)
	);
	const current = $derived(currentSection(path, sections));
	const signedIn = $derived(app.auth.token !== null);
	// An open page (the Sources page) seen signed out gets a minimal
	// bar: the logo (to sign in) and a sign-in link, nothing private.
	const openSignedOut = $derived(!signedIn && routeAccess(path) === 'open');
	// Render a route only when the session matches it: protected pages
	// never flash while a redirect is in flight, auth pages do not show
	// once signed in, and open pages show either way (lib/routing/routeAccess.ts).
	// A restricted session (forced password change, MFA enrolment) sees only
	// its own page and the open Sources page, and loads nothing of the app.
	const restricted = $derived(signedIn && app.auth.restriction !== null);
	const allowed = $derived(
		routeAllowed(path, signedIn, booted) && restrictedTarget(path, app.auth.restriction) === null
	);
	// The frame (window frame, bar, raised panel) shows with a bar: signed
	// in, or signed out on an open page. Sign-in pages stay plain.
	const framed = $derived(signedIn || openSignedOut);
	// The phone navigation (#188, the person's nav-layout row): the bottom bar
	// (default) or the side menu. Desktop and tablet widths ignore it: the
	// bar is in the phone-only wrapper and every rule for it is phone-only.
	const phoneMode = $derived(app.navLayout.phone);
	const barSections = $derived([homeSection(), ...sections]);
	const bottomBar = $derived(signedIn && !restricted && phoneMode === 'bar' && !barHiddenOn(path));
	$effect(() => {
		// :root carries the switch, so the page's scroll padding (app.css) and
		// fixed elements (--bottom-bar-space) keep clear of the bar.
		document.documentElement.toggleAttribute('data-bottom-bar', bottomBar);
		return () => document.documentElement.removeAttribute('data-bottom-bar');
	});
	const appReady = $derived(
		booted &&
			signedIn &&
			!restricted &&
			session !== null &&
			session.workspaces.loaded &&
			!workspaceError &&
			session.workspaces.list.length > 0
	);
	$effect(() => {
		if (appReady) incoming?.poke();
	});
	const noWorkspaces = $derived(
		session !== null && session.workspaces.loaded && !workspaceError && session.workspaces.list.length === 0
	);

	// The server's own name in the tab, next to qinqin (#339).
	$effect(() => watchTitle(document, app.branding.name, APP_NAME));

	// A navigation the study modal did not start (Back in the browser, a link
	// elsewhere) closes it; the modal's own navigations close it first and
	// reopen it once they land (session.studyModal.show after goto).
	afterNavigate(() => app.session?.studyModal.hide());
	beforeNavigate(({ type }) => {
		if (type !== 'leave') app.navigated = true;
	});
	// The announcements (#320): a full session loads them once and again when the tab comes back into view.
	$effect(() => {
		const s = signedIn && !restricted ? session : null;
		if (s !== null) untrack(() => s.announcements.start());
	});
	// The bell (#365): a full session loads the unread count once, when the tab comes back and after each navigation.
	$effect(() => {
		const s = signedIn && !restricted ? session : null;
		if (s !== null) untrack(() => s.inbox.start());
	});
	afterNavigate(() => void app.session?.inbox.refresh());
	// A moderator's warnings (#329): a full session loads them once.
	$effect(() => {
		const s = signedIn && !restricted ? session : null;
		if (s !== null) untrack(() => s.warnings.start());
	});

	// A guard redirect replaces the history entry it leaves: Back from
	// home after signing in must not land on /login only to be sent home
	// again (a trap that also swallows the page before /login).
	async function navigate(target: string): Promise<void> {
		try {
			await goto(target, { replace: true });
		} catch {
			// A redirect from the API layer is already in flight.
		}
	}

	// Focus the content itself (not just scroll to it), so the next Tab
	// continues from there; the URL keeps no #main-content fragment.
	function skipToContent(event: MouseEvent): void {
		const target = document.getElementById('main-content');
		if (!target) return;
		event.preventDefault();
		target.focus();
	}

	// Loads the workspace list; a failure shows a message with "Try again"
	// (the session's token stays, so a transient error is recoverable).
	async function loadShellWorkspaces(): Promise<void> {
		const workspaces = app.session?.workspaces;
		if (workspaces === undefined) return;
		workspaces.loadError = '';
		try {
			await workspaces.load();
		} catch (err) {
			workspaces.loadError = errorText(err, t('app.workspaces.loadFailed'));
		}
	}

	onMount(async () => {
		// Installable app: a no-op outside secure contexts (see lib/pwa/register.ts).
		void persistOnceNow();
		// The theme list and the device's light/dark switch, signed in or out.
		void app.theme.start();
		// The server's own name, logo and legal pages (#339), signed in or out.
		void app.branding.load();
		// The saved `me` of this session first (#485): the app shows at once and `me` refreshes it behind.
		if (await app.auth.restore().catch(() => false)) booted = true;
		// Rehydrate the session (qinqin.sessionKey; a legacy qinqin.token moves to the cookie) before guarding.
		try {
			await app.auth.loadMe();
		} catch {
			// api() has already cleared the token and redirected on 401.
		}
		booted = true;
	});

	// Load the app once per session: the workspaces, the feature switches, and
	// the review outbox (reviews queued while offline drain on whichever route
	// the user opens). A new session is a new set of objects (record 0009), so
	// nothing of the previous user is left to drop here.
	$effect(() => {
		if (!booted) return;
		const current = session;
		if (current === null) {
			loadedSession = null;
			return;
		}
		// Nothing of the app loads for a restricted session; the effect runs
		// again when the restriction clears.
		if (app.auth.restriction !== null) return;
		if (current === loadedSession) return;
		loadedSession = current;
		current.outbox.start();
		void current.features.load();
		void current.permissions.load();
		// Then the decks a default gave this user (#314), into the workspaces just loaded.
		void loadShellWorkspaces().then(() => {
			if (!current.alive || !current.workspaces.loaded) return;
			// Loaded on demand: the add-to-deck plan stays out of the first page's bundle.
			void import('#lib/groups/defaults/sessionDecks.ts')
				.then((m) => m.copyDefaultDecks(current))
				.catch(() => undefined);
		});
	});

	// The interface language of this page load (#297, lib/i18n/interfaceLanguage.ts): once `me` and the workspace
	// list are in, and whenever the current workspace, its setting or the account setting changes, the current
	// workspace's language (else the account's) is mirrored and, when its catalogue is not the running one, the page
	// reloads once under the guard. Until the list loads (offline, a failing list) the start's language stays. A
	// restricted session loads no workspaces: it follows the account unless a remembered workspace decides the start.
	$effect(() => {
		const user = app.auth.user;
		if (!booted || user === null) return;
		const restrictedNow = app.auth.restriction !== null;
		const workspaces = session?.workspaces;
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
	});

	// Keep today's study queue available offline: a few seconds after the
	// active workspace is up, and again whenever the app comes back to the
	// front (throttled inside; a no-op without a controlling worker).
	$effect(() => {
		const id =
			session?.workspaces.loaded && app.auth.restriction === null
				? (session.workspaces.current?.id ?? null)
				: null;
		if (id === null) return;
		const run = () => void prepareActiveWorkspace(app);
		const timer = setTimeout(run, 4000);
		const onVisible = () => {
			if (document.visibilityState === 'visible') run();
		};
		document.addEventListener('visibilitychange', onVisible);
		return () => {
			clearTimeout(timer);
			document.removeEventListener('visibilitychange', onVisible);
		};
	});

	// Offline script answers (#204) wait in the browser; send them when the app starts, when the browser
	// comes back online and when the app returns to the front, not only when /scripts opens.
	$effect(() => {
		const current = session;
		const id =
			current?.workspaces.loaded && app.auth.restriction === null
				? (current.workspaces.current?.id ?? null)
				: null;
		if (current === null || id === null) return;
		const run = () => void flushPending(localStorageOrNull(), id, (events) => current.events.post(events));
		run();
		const onVisible = () => {
			if (document.visibilityState === 'visible') run();
		};
		window.addEventListener('online', run);
		document.addEventListener('visibilitychange', onVisible);
		return () => {
			window.removeEventListener('online', run);
			document.removeEventListener('visibilitychange', onVisible);
		};
	});

	function localStorageOrNull(): Storage | null {
		try {
			return typeof localStorage === 'undefined' ? null : localStorage;
		} catch {
			return null;
		}
	}

	// Reminders (#137): facts for the server and local notifications for the Android shell, only for
	// accounts that turned them on (lib/reminders/runtime.ts reads the row); stops with the session.
	$effect(() => {
		const current = session;
		if (current === null || !current.workspaces.loaded || app.auth.restriction !== null) return;
		return untrack(() => startReminders(current));
	});

	// The Android app changes a plain-http server between its own web app and the one in the APK only while nothing
	// waits in the outbox here (#456, lib/native/handover.ts): told once at start, also with no one signed in; a
	// session's outbox store then tells it after every change (reportingStore, context/session.svelte.ts).
	$effect(() => {
		if (!isShell()) return;
		untrack(
			() =>
				void deviceOutboxSize({ indexedDB: webIndexedDB(), local: () => webStorage('localStorage') })
					.then(reportOutbox)
					.catch(() => undefined)
		);
	});

	// The Android home-screen widget (#468): the current workspace's counts handed to the shell (lib/home/phoneWidget),
	// sent again when the workspace changes; the session's end (signing out) clears the widget.
	let phoneWidget: PhoneWidgetHandle | null = null;
	$effect(() => {
		const current = session;
		if (current === null || !current.workspaces.loaded || app.auth.restriction !== null) return;
		const handle = untrack(() => startPhoneWidget(current, app.offline));
		phoneWidget = handle;
		return () => {
			handle.stop();
			if (phoneWidget === handle) phoneWidget = null;
		};
	});
	$effect(() => {
		void session?.workspaces.current?.id;
		untrack(() => phoneWidget?.request());
	});

	// The person's appearance row: loaded once per signed-in user (not for a
	// restricted session); signing out forgets it and keeps what is painted.
	let themeUser: number | null | undefined = undefined;
	$effect(() => {
		const id = booted && signedIn && app.auth.restriction === null ? (app.auth.user?.id ?? null) : null;
		if (id === themeUser) return;
		themeUser = id;
		void app.theme.setUser(id);
		void app.navLayout.setUser(id);
		void app.shortcuts.setUser(id);
		// The installed font pack faces (#97): the list needs a session.
		if (id === null) app.fonts.clear();
		else void app.fonts.load();
	});

	// The `?` overlay (#306): `?` outside a text field opens it (and closes it again); not over another
	// open dialog. Every key press tells the store a hardware keyboard is likely (the account menu item).
	function onShortcutKey(e: KeyboardEvent): void {
		app.shortcuts.noteKey(e);
		if (!signedIn || restricted || !app.shortcuts.matches('global.help', e)) return;
		if (!app.shortcuts.overlayOpen && document.querySelector('dialog[open]') !== null) return;
		e.preventDefault();
		app.shortcuts.overlayOpen = !app.shortcuts.overlayOpen;
	}

	// Back to the front: another device may have changed the phone navigation or the workspace order.
	$effect(() => {
		const onVisible = () => {
			if (document.visibilityState !== 'visible') return;
			void app.navLayout.resume();
			// …and the workspace order (#398).
			if (app.auth.restriction === null) void app.session?.workspaces.reloadOrder();
		};
		document.addEventListener('visibilitychange', onVisible);
		return () => document.removeEventListener('visibilitychange', onVisible);
	});

	// The app-wide hanzi font (#97): the saved choice (or the Appearance
	// preview) sets one stack per script on :root, an installed pack face
	// first; only that face's slices are registered.
	const hanziFont = $derived((app.theme.preview ?? app.theme.appearance).hanziFont);
	const latinFont = $derived((app.theme.preview ?? app.theme.appearance).latinFont);
	$effect(() => {
		applyHanziVars(hanziVars(hanziFont, app.fonts.installed), document.documentElement);
		app.fonts.need('app', latinFont === 'default' ? [hanziFont] : [hanziFont, latinFont]);
	});

	// The reading settings (#234): sizes, spacing and the Latin face on :root,
	// the saved row (or the Appearance preview); a saved state is kept on the
	// device for the next start's first paint (app.html). Only once the row is
	// known, so the first paint is never overwritten by the defaults.
	$effect(() => {
		const preview = app.theme.preview;
		if (preview === null && !app.theme.rowLoaded) return;
		const vars = readingVars(preview ?? app.theme.appearance, app.fonts.installed);
		applyReading(vars, document.documentElement);
		if (preview === null) saveLastReading(vars);
	});

	// The learner's time zone history (and, once per account, the browser
	// zone as its default) loads right after sign-in; every "day" follows it.
	// Signing out forgets it, so signing in again (same user, no reload)
	// loads it again instead of falling back to the browser zone.
	// Not for a restricted session: the zone call would 403 and loop.
	$effect(() => {
		void session?.zone.follow(app.auth.restriction === null ? (app.auth.user?.id ?? null) : null);
	});

	// One session event per workspace per learner day, recorded for whichever
	// workspace is active once the list is in: the first one at load and any
	// the user switches to or creates later (receipts keep it once a day).
	$effect(() => {
		const id = session?.workspaces.loaded ? (session.workspaces.current?.id ?? null) : null;
		// The receipt is keyed by the learner day, so wait for the zone to settle.
		if (id !== null) void session?.events.recordSessionWhenSettled(id);
	});

	// Re-evaluate on every client-side navigation and auth change, so
	// logout (or a token expiring) cannot leave a protected page mounted.
	// Open pages never redirect.
	$effect(() => {
		if (!booted) return;
		const restrictedTo = restrictedTarget(path, app.auth.restriction);
		if (restrictedTo !== null) {
			void navigate(restrictedTo);
			return;
		}
		const target = redirectTarget(path, signedIn);
		if (target !== null) void navigate(target);
	});
</script>

<svelte:window onkeydown={onShortcutKey} />

<!-- A new session mounts a new page tree: nothing a page held of the
     previous user survives a switch (record 0009). -->
{#key app.session}
	{#if allowed}
		<!-- First focusable element on every page: jumps past the bar. -->
		<a class="skip-link" href="#main-content" onclick={skipToContent}>{t('nav.skipToContent')}</a>
		<div class="frame" class:framed>
			{#if signedIn && !restricted}
				<!-- One banner landmark holding both bars (#99): the desktop bar
			     (frame A) at 720px and wider, the phone bar below. A CSS switch
			     (no layout jump, follows zoom); the hidden one is display: none,
			     so it is out of the accessibility tree and the tab order. -->
				<header class="bar">
					<div class="desktop" data-frame="desktop"><TopBar {sections} {current} /></div>
					<div class="phone" data-frame="phone"><PhoneBar {sections} {current} mode={phoneMode} /></div>
				</header>
			{:else if framed}
				<!-- A restricted session (forced password change, MFA enrolment)
			     and a signed-out visitor of an open page: the logo and the
			     account menu (Sources and Sign out only) or a sign-in link; no sections,
			     no workspace, nothing private. -->
				<header class="bar">
					<div class="minimal">
						{#if signedIn}
							<BrandLink />
						{:else}
							<BrandLink
								href="/login"
								label={t('nav.brand.signIn', { app: APP_NAME })}
								title={t('nav.brand.signInTitle', { app: APP_NAME })}
							/>
						{/if}
						{#if signedIn}
							<AccountMenu restricted />
						{:else}
							<a class="sign-in" href="/login">
								<Icon name="sign-in" size="s" /><span>{t('nav.signIn')}</span>
							</a>
						{/if}
					</div>
				</header>
			{/if}

			<!-- The page: a raised panel on the window frame (desktop), the
		     whole width on the phone. Notices about the page sit at its top. -->
			<div class="panel">
				<OfflineNote />
				<!-- One notice at a time, the most important first (#365 Banners board). -->
				<NoticeBanners session={signedIn && !restricted ? session : null} />
				{#if workspaceError && signedIn && !restricted}
					<p class="workspace-error" role="alert">
						{workspaceError}
						<button type="button" class="retry" onclick={() => void loadShellWorkspaces()}>
							{t('app.workspaces.retry')}
						</button>
					</p>
				{/if}

				<!-- Always in the DOM, so screen readers announce what arrives. -->
				<div class="notice-region" role="status">
					{#if signedIn && session?.notices.text}
						<p class="notice">
							<span>{session.notices.text}</span>
							<button type="button" class="notice-dismiss" onclick={() => session?.notices.dismiss()}>
								{t('app.notice.dismiss')}
							</button>
						</p>
					{/if}
				</div>

				{#if app.logoutPrompt !== null}<LogoutDialog />{/if}
				<!-- The study modal (one per session), opened by every Study button. -->
				{#if signedIn && !restricted && session !== null}<StudyModal />{/if}
				{#if signedIn && !restricted}<ShortcutsOverlay store={app.shortcuts} />{/if}

				<!-- The one main landmark of every page (the skip link's target):
			     pages bring plain containers, never their own <main>. -->
				<main class="content" id="main-content" tabindex="-1">
					<!-- No workspace yet (#368, FirstWorkspace board): Home is the way into Setup; other pages show their own
				     no-workspace state. -->
					{#if signedIn && !restricted && noWorkspaces && path === '/'}
						<FirstWorkspace />
					{:else}
						{@render children()}
					{/if}
				</main>
			</div>

			{#if bottomBar}
				<!-- The phone bottom bar (#188), after the page in the reading order
			     (a nav landmark of its own). Phone only: the wrapper is display:
			     none at 720px and wider. -->
				<div class="phone" data-frame="phone-nav">
					<BottomBar sections={barSections} bar={app.navLayout.bar} {current} />
				</div>
			{/if}
		</div>
	{:else}
		<p class="booting">{t('app.loading')}</p>
	{/if}
{/key}

<style>
	/* The frame (#99, design §9 frame A): the window frame in --chrome holds
	   the bar; the page is a raised --panel inset 0.5rem with large corners.
	   The page scrolls with the window (not inside the panel), so find in
	   page, scroll restoration and fragment jumps keep working. */
	.frame {
		box-sizing: border-box;
		/* viewport-fit=cover (app.html, for the bottom bar's safe area): keep
		   clear of a notch or the status bar; every inset is 0 on desktop. */
		padding: var(--safe-top) var(--safe-right) 0 var(--safe-left);
		display: flex;
		flex-direction: column;
		min-height: 100vh;
		min-height: 100dvh;
		background: var(--panel);
	}

	.frame.framed {
		background: var(--chrome);
	}

	/* The status bar's strip (#483): the page scrolls with the window, so on
	   a phone that draws the app under the status bar (the Android app; a
	   phone browser or the installed app with a notch) the scrolled content
	   would show through it. A fixed band of the frame's own colour covers
	   the safe area at the top; it is 0 high where there is none. */
	.frame::before {
		content: '';
		position: fixed;
		inset-block-start: 0;
		inset-inline: 0;
		z-index: var(--layer-float);
		block-size: var(--safe-top);
		background: inherit;
		pointer-events: none;
	}

	.panel {
		flex: 1 0 auto;
		display: flex;
		flex-direction: column;
		min-width: 0;
		background: var(--panel);
		color: var(--text);
	}

	.framed .panel {
		margin: 0 0.5rem 0.5rem;
		border-radius: var(--radius-large);
	}

	.content {
		flex: 1 0 auto;
	}

	/* Focused by the skip link only; a ring around the whole page would
	   be noise. */
	.content:focus {
		outline: none;
	}

	.skip-link {
		position: absolute;
		top: 0.5rem;
		left: calc(0.5rem + var(--safe-left));
		z-index: var(--layer-modal);
		padding: 0.5rem 0.9rem;
		border-radius: var(--radius);
		background: var(--panel);
		color: var(--text);
		font-weight: var(--weight-strong);
		box-shadow: var(--shadow-float);
		transform: translateY(-200%);
	}

	.skip-link:focus {
		transform: none;
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}

	.bar {
		color: var(--text);
	}

	.minimal {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-4);
		min-height: 4rem;
		padding: 0 var(--space-3);
	}

	.sign-in:hover {
		background: var(--raised);
	}

	.sign-in:focus-visible,
	.retry:focus-visible,
	.notice-dismiss:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}

	.sign-in {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		min-height: 2.25rem;
		padding: 0 var(--space-3);
		border-radius: var(--radius);
		color: inherit;
		text-decoration: none;
		font-weight: var(--weight-strong);
	}

	.workspace-error {
		margin: 0;
		padding: var(--space-2) var(--space-4);
		padding-inline-start: var(--space-3);
		border-inline-start: 3px solid var(--bad);
		color: var(--readable-bad);
		font-weight: var(--weight-strong);
	}

	.retry,
	.notice-dismiss {
		margin-inline-start: var(--space-3);
		font: inherit;
		font-weight: var(--weight-medium);
		padding: 0.15rem 0.6rem;
		border: 1px solid var(--hair);
		border-radius: var(--radius);
		background: transparent;
		color: inherit;
		cursor: pointer;
	}

	.notice {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2) var(--space-4);
		margin: 0;
		padding: var(--space-2) var(--space-4);
		background: var(--primary-wash);
		border-bottom: 1px solid var(--hair);
	}

	.phone {
		display: none;
	}

	/* The phone frame (lib/frame/breakpoint.ts): the phone bar, and the page
	   takes the whole width. */
	@media (max-width: 719.98px) {
		.desktop {
			display: none;
		}
		.phone {
			display: block;
		}
		.framed .panel {
			margin: 0;
			border-radius: 0;
		}
		/* The bottom bar is fixed over the page's end: the page ends above it
		   (app.css sets --bottom-bar-space with the bar, safe area included).
		   An open lookup sheet covers more: while it is open LookupSheet sets
		   --lookup-sheet-space to its height, so the last line of the text can
		   still scroll above it. */
		.framed .panel {
			padding-bottom: max(var(--bottom-bar-space), var(--lookup-sheet-space, 0px));
		}
	}

	@media (forced-colors: active) {
		/* Fills vanish: the panel keeps an edge. */
		.framed .panel {
			outline: 1px solid CanvasText;
		}
	}

	.booting {
		margin: 0 auto;
		max-width: 48rem;
		padding: 3rem 1.5rem;
	}
</style>
