import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

// #484: a workspace's interface language, saved in Settings → Workspaces, must show at once and on every later start,
// for a cookie session (#377: the session key in localStorage, no legacy bearer token). The whole sequence as the
// phone ran it: the start (root layout load), the app (root layout), the save, the language reload, the next start.
// A fake second catalogue `xx` stands for the browser's and the account's Japanese, en for the chosen English; the
// catalogue loader is mocked so a start "runs" in the language it installed.
vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));
vi.mock('$app/navigation', () => ({
	goto: vi.fn(() => Promise.resolve()),
	afterNavigate: vi.fn(),
	beforeNavigate: vi.fn()
}));
vi.mock('#lib/api/client.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/client.ts')>()),
	api: vi.fn(() => Promise.resolve([]))
}));
vi.mock('#lib/i18n/negotiate.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/i18n/negotiate.ts')>()),
	SUPPORTED_LANGUAGES: ['en', 'xx']
}));
const lang = vi.hoisted(() => ({ running: 'en', installed: [] as string[] }));
vi.mock('#lib/i18n/index.ts', async (importOriginal) => {
	const real = await importOriginal<typeof import('#lib/i18n/index.ts')>();
	const { negotiate } = await import('#lib/i18n/negotiate.ts');
	const catalogueLanguage = (l: string) => negotiate([l], ['en', 'xx']);
	return {
		...real,
		catalogueLanguage,
		getLanguage: () => lang.running,
		loadCatalogue: async (l: string) => {
			lang.installed.push(l);
			lang.running = catalogueLanguage(l);
		}
	};
});
const { reloadPage } = vi.hoisted(() => ({ reloadPage: vi.fn() }));
vi.mock('#lib/i18n/reloadPage.ts', () => ({ reloadPage }));

import { api, SESSION_KEY } from '#lib/api/client.ts';
import type { Workspace } from '#lib/api/types.ts';
import { createAppContext, type AppContext } from '#lib/context/app.svelte.ts';
import { contextOf } from '#lib/context/context.ts';
import { EventLog } from '#lib/events/index.ts';
import { RELOAD_MARKER_KEY, workspaceMirrorKey } from '#lib/i18n/interfaceLanguage.ts';
import WorkspaceLanguageSettings from '#lib/settings/WorkspaceLanguageSettings.svelte';
import { fakeDeps } from '#lib/testing/context.ts';
import { setUrl } from '#lib/testing/appState.svelte.ts';
import Layout from './+layout.svelte';
import { load } from './+layout';

const children = createRawSnippet(() => ({ render: () => '<p>page body</p>' }));

const ZH = 1;
const JA = 2;
const ws = (id: number, settings: Record<string, unknown> = {}): Workspace => ({
	id,
	language: id === JA ? 'ja' : 'zh',
	name: '',
	settings,
	updatedAt: '2026-12-08T00:00:00Z'
});

/** The server: the account's language and the workspaces' stored settings; PUT merges like the real one. */
let server: { account: string; workspaces: Workspace[] };
let app: AppContext | null = null;

beforeEach(() => {
	vi.spyOn(EventLog.prototype, 'record').mockImplementation((async () => {}) as never);
	vi.spyOn(EventLog.prototype, 'recordSessionWhenSettled').mockImplementation((async () => {}) as never);
	// The phone's browser asks for the account's language (the owner's phone: Japanese).
	vi.spyOn(navigator, 'languages', 'get').mockReturnValue(['xx']);
	lang.running = 'en';
	lang.installed = [];
	vi.mocked(api).mockImplementation((async (
		url: string,
		opts?: { method?: string; body?: { settings?: Record<string, unknown> } }
	) => {
		if (url === '/api/auth/me') return { id: 1, username: 'u', admin: false, interfaceLanguage: server.account };
		if (url === '/api/workspaces') return server.workspaces;
		const put = /^\/api\/workspaces\/(\d+)$/.exec(url);
		if (put && opts?.method === 'PUT') {
			const id = Number(put[1]);
			server.workspaces = server.workspaces.map((w) => {
				if (w.id !== id) return w;
				const settings = { ...w.settings };
				for (const [k, v] of Object.entries(opts.body?.settings ?? {})) {
					if (v === null) delete settings[k];
					else settings[k] = v;
				}
				return { ...w, settings };
			});
			return server.workspaces.find((w) => w.id === id);
		}
		return [];
	}) as never);
});

afterEach(() => {
	stop();
	vi.restoreAllMocks();
	vi.clearAllMocks();
	localStorage.clear();
	sessionStorage.clear();
});

function stop(): void {
	cleanup();
	app?.dispose();
	app = null;
}

/** One page load: the root layout's load (the catalogue of this start), then the app. */
async function start(): Promise<AppContext> {
	await load();
	setUrl('/settings');
	app = createAppContext(fakeDeps(undefined, { local: () => localStorage, session: () => sessionStorage, window }));
	render(Layout, { props: { children }, context: contextOf(app) });
	const current = app;
	await waitFor(() => expect(current.session?.workspaces.loaded).toBe(true));
	// Let the layout's language effect run.
	await new Promise((r) => setTimeout(r, 20));
	return current;
}

/** The language reload the layout asked for: this page goes, the next start begins. */
async function reload(): Promise<AppContext> {
	stop();
	reloadPage.mockClear();
	return start();
}

/** A cookie session (#377): the session key, no legacy token. */
function signIn(remembered: number): void {
	localStorage.setItem(SESSION_KEY, 'session-key');
	localStorage.setItem('qinqin.workspace', String(remembered));
}

describe("#484: a workspace's interface language with a cookie session", () => {
	it('saving English in a workspace of an account in another language shows English at once and on the next start', async () => {
		server = { account: 'xx', workspaces: [ws(JA), ws(ZH)] };
		signIn(ZH);
		const first = await start();
		expect(lang.running).toBe('xx');
		expect(reloadPage).not.toHaveBeenCalled();

		// Settings → Workspaces → Interface language → English → Save.
		render(WorkspaceLanguageSettings, { props: { label: 'Chinese' }, context: contextOf(first) });
		const select = (await screen.findAllByRole('combobox')).at(-1) as HTMLSelectElement;
		await fireEvent.change(select, { target: { value: 'en' } });
		await fireEvent.submit(select.closest('form')!);
		await waitFor(() => expect(reloadPage).toHaveBeenCalledTimes(1));
		expect(server.workspaces.find((w) => w.id === ZH)?.settings).toEqual({ interfaceLanguage: 'en' });
		expect(localStorage.getItem(workspaceMirrorKey(ZH))).toBe('en');

		// The language reload: the next start opens in English and stays (no second reload, the marker is used up).
		await reload();
		expect(lang.installed.at(-1)).toBe('en');
		expect(lang.running).toBe('en');
		expect(reloadPage).not.toHaveBeenCalled();
		expect(sessionStorage.getItem(RELOAD_MARKER_KEY)).toBeNull();

		// Any later start (the app opened again) is English too, without a reload.
		await reload();
		expect(lang.running).toBe('en');
		expect(reloadPage).not.toHaveBeenCalled();
	});

	it("switching between a ja and a zh workspace with different languages shows each one's language", async () => {
		server = { account: 'xx', workspaces: [ws(JA), ws(ZH, { interfaceLanguage: 'en' })] };
		signIn(JA);
		let current = await start();
		expect(lang.running).toBe('xx');

		current.session!.workspaces.select(ZH);
		await waitFor(() => expect(reloadPage).toHaveBeenCalledTimes(1));
		current = await reload();
		expect(lang.running).toBe('en');
		expect(reloadPage).not.toHaveBeenCalled();

		current.session!.workspaces.select(JA);
		await waitFor(() => expect(reloadPage).toHaveBeenCalledTimes(1));
		await reload();
		expect(lang.running).toBe('xx');
		expect(reloadPage).not.toHaveBeenCalled();
	});

	it('a language reload whose start never loads the workspaces leaves no marker that blocks a later one', async () => {
		server = { account: 'xx', workspaces: [ws(JA), ws(ZH, { interfaceLanguage: 'en' })] };
		signIn(ZH);
		// The start a language reload caused, offline: the workspace list fails, the layout never follows.
		sessionStorage.setItem(RELOAD_MARKER_KEY, '1');
		localStorage.setItem(workspaceMirrorKey(ZH), 'xx');
		const listFails = vi.mocked(api).getMockImplementation()!;
		vi.mocked(api).mockImplementation((async (url: string, opts?: unknown) => {
			if (url === '/api/workspaces') throw new Error('offline');
			return (listFails as (u: string, o?: unknown) => Promise<unknown>)(url, opts);
		}) as never);
		await load();
		setUrl('/settings');
		app = createAppContext(
			fakeDeps(undefined, { local: () => localStorage, session: () => sessionStorage, window })
		);
		render(Layout, { props: { children }, context: contextOf(app) });
		const offline = app;
		await waitFor(() => expect(offline.session?.workspaces.loadError).not.toBe(''));
		expect(reloadPage).not.toHaveBeenCalled();
		stop();

		// Back online, the app opened again in the same tab: the stored English differs from the start's mirror, and the
		// layout reloads into it once.
		vi.mocked(api).mockImplementation(listFails);
		await start();
		expect(lang.running).toBe('xx');
		expect(reloadPage).toHaveBeenCalledTimes(1);
		await reload();
		expect(lang.running).toBe('en');
		expect(reloadPage).not.toHaveBeenCalled();
	});

	it('a language reload that never ran (another address was opened first) does not stop the next page from reloading', async () => {
		const howLoaded = (type: string) =>
			vi
				.spyOn(performance, 'getEntriesByType')
				.mockImplementation(((kind: string) => (kind === 'navigation' ? [{ type }] : [])) as never);
		// The account is in English; the first page starts in the browser's language and decides on a language reload,
		// but the person opens another address before it runs (the e2e's page.goto right after the first page).
		server = { account: 'en', workspaces: [ws(JA), ws(ZH)] };
		signIn(JA);
		howLoaded('navigate');
		await start();
		expect(lang.running).toBe('xx');
		expect(reloadPage).toHaveBeenCalledTimes(1);
		expect(sessionStorage.getItem(RELOAD_MARKER_KEY)).not.toBeNull();
		stop();
		reloadPage.mockClear();

		// Meanwhile the account went back to following the browser. The next page starts in the mirrored English, finds
		// the marker of the reload that never ran, and still reloads into the browser's language once.
		server = { ...server, account: '' };
		await start();
		expect(lang.running).toBe('en');
		expect(reloadPage).toHaveBeenCalledTimes(1);
		howLoaded('reload');
		await reload();
		expect(lang.running).toBe('xx');
		expect(reloadPage).not.toHaveBeenCalled();
	});
});
