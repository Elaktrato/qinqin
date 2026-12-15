// The add-on's frame page (#58): the reader's lookup popups in an extension page that the content script puts over
// the page. It runs the web app's own app context and session (record 0009) for the lookup workspace, with the
// transport pointed at the learner's server (transport.ts), and talks to the content script over a MessagePort it
// accepts once, from its parent, with the key in its own URL. frame.html is web-accessible, so a page can embed it
// with a key of its own: the frame reads no settings and starts no session until the background (worker.ts) confirms
// that the add-on's content script registered that key.

import { mount } from 'svelte';
import { lookupAt } from '#lib/api/lookup.ts';
import { setApiObserver } from '#lib/api/client.ts';
import { createAppContext } from '#lib/context/app.svelte.ts';
import { contextOf } from '#lib/context/context.ts';
import { browserDeps } from '#lib/context/deps.ts';
import { studyLang } from '#lib/i18n/lang.ts';
import { applyStartupTheme } from '#lib/theme/apply.ts';
import { cachedLookup } from '../lookupCache';
import AddonFrame from './AddonFrame.svelte';
import type { AddonBrowser } from './browserApi';
import { FrameHost } from './frameHost.svelte';
import { useBrowserLanguage } from './language';
import { CONNECT, pageMessage, parseFrameMessage, type FrameMessage, type PageMessage, type Rect } from './protocol';
import { readSettings, sameConnection, type AddonSettings } from './settings';
import { addonFetch } from './transport';

/** frameKey: the key of the frame's URL (`frame.html#<key>`). */
export function frameKey(location: Pick<Location, 'hash'>): string {
	return location.hash.replace(/^#/, '');
}

/** acceptPort calls `onPort` with the first port its parent sends with the right key; returns the remover. */
export function acceptPort(win: Window, key: string, onPort: (port: MessagePort) => void): () => void {
	const listener = (e: MessageEvent): void => {
		const data = e.data as { qinqin?: unknown; type?: unknown; key?: unknown } | null;
		if (e.source !== win.parent || key === '' || data?.qinqin !== 1 || data.type !== CONNECT || data.key !== key)
			return;
		const port = e.ports[0];
		if (port === undefined) return;
		win.removeEventListener('message', listener);
		onPort(port);
	};
	win.addEventListener('message', listener);
	return () => win.removeEventListener('message', listener);
}

/** popupRects: the viewport rectangles of the popups under `root`. */
export function popupRects(root: ParentNode): Rect[] {
	return [...root.querySelectorAll('[data-lookup-popup]')].map((el) => {
		const r = el.getBoundingClientRect();
		return { x: r.left, y: r.top, w: r.width, h: r.height };
	});
}

/**
 * watchConnection calls `reload` when the stored settings change to another server, token or workspace than
 * `booted` (or cannot be read); a change of the trigger key alone, which only the content script uses, keeps the
 * frame and its session. While `mounted()` is false (the frame stopped before its popups, as when the server could
 * not be reached at boot), any change reloads: saving the same settings again retries the boot. Returns the remover.
 */
export function watchConnection(
	browser: Pick<AddonBrowser, 'loadSettings' | 'onSettingsChange'>,
	booted: AddonSettings,
	mounted: () => boolean,
	reload: () => void
): () => void {
	return browser.onSettingsChange(() => {
		if (!mounted()) {
			reload();
			return;
		}
		void browser
			.loadSettings()
			.then((raw) => sameConnection(booted, readSettings(raw)))
			.catch(() => false)
			.then((same) => {
				if (!same) reload();
			});
	});
}

/** startFrame boots the frame page into `target`. */
export async function startFrame(browser: AddonBrowser, target: HTMLElement, win: Window): Promise<void> {
	applyStartupTheme(null);
	const key = frameKey(win.location);
	// The port listener first: the connect message may arrive while the catalogue loads.
	const portReady = new Promise<MessagePort>((resolve) => acceptPort(win, key, resolve));
	const language = useBrowserLanguage(win);
	const port = await portReady;
	// The parent knowing the key proves nothing (a page that embeds frame.html chose it): the background must know it.
	if (!(await browser.claimFrame(key).catch(() => false))) {
		port.close();
		return;
	}
	// Until the lookups are ready, only the page's last message is kept: a newer one supersedes it.
	const early: { last: FrameMessage | null } = { last: null };
	let receive = (m: FrameMessage): void => void (early.last = m);
	const post = (m: PageMessage): void => port.postMessage(pageMessage(m));
	port.onmessage = (e) => {
		const m = parseFrameMessage(e.data);
		if (m !== null) receive(m);
	};
	post({ type: 'ready' });

	await language;
	const settings = readSettings(await browser.loadSettings());
	let mounted = false;
	watchConnection(
		browser,
		settings,
		() => mounted,
		() => win.location.reload()
	);
	if (settings.server === '' || settings.token === '') return;
	const credentials = { server: settings.server, token: settings.token };
	win.fetch = addonFetch(win.fetch.bind(win), () => credentials);
	// The web client tells its observer about a refused token; the frame has no sign-in page to send anyone to.
	setApiObserver({});

	const app = createAppContext({ ...browserDeps(), worker: null });
	app.auth.set({ token: settings.token, user: null });
	const session = app.session;
	if (session === null) return;
	await session.workspaces.load().catch(() => []);
	if (settings.workspaceId !== null) session.workspaces.select(settings.workspaceId);
	const workspace = session.workspaces.current;
	if (workspace === null) return;

	const host = new FrameHost({
		lookup: cachedLookup(lookupAt),
		lang: () => workspace.language,
		textLang: () => studyLang(workspace.language) ?? '',
		post
	});
	receive = (m) => host.receive(m);
	if (early.last !== null) host.receive(early.last);

	win.addEventListener('keydown', (e) => {
		if (e.key === 'Escape') host.closeTop();
	});
	// Links into the app open on the learner's server, in a new tab: the frame has no app pages.
	win.document.addEventListener('click', (e) => {
		const link = (e.target as Element | null)?.closest?.('a[href]');
		if (!(link instanceof HTMLAnchorElement)) return;
		const href = link.getAttribute('href') ?? '';
		e.preventDefault();
		const url = href.startsWith('/') && !href.startsWith('//') ? `${settings.server}${href}` : link.href;
		if (/^https?:/.test(url)) win.open(url, '_blank', 'noopener');
	});
	// A navigation of a bundled web module (the add-on's $app/navigation) opens on the server too.
	win.addEventListener('qinqin-addon-goto', (e) => {
		const href = String((e as CustomEvent).detail ?? '');
		if (href.startsWith('/') && !href.startsWith('//')) win.open(`${settings.server}${href}`, '_blank', 'noopener');
	});
	mount(AddonFrame, { target, props: { host, workspaceId: workspace.id }, context: contextOf(app) });
	mounted = true;
}
