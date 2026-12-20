import { describe, expect, it, vi } from 'vitest';
import type { AddonBrowser } from './browserApi';
import { HELP_URL, hintOf, popupView, searchUrl, serverHost, withWorkspace } from './popup';
import { PopupModel } from './popupModel.svelte';
import { readSettings } from './settings';

// The add-on's toolbar panel (#372): what it shows for the stored settings and the server's answer, and what its
// switch, select and buttons write. The token is only ever sent to the server, never shown.

const ws = (id: number, language: string, name = '') => ({
	id,
	language,
	name,
	settings: {},
	updatedAt: '2026-11-01T00:00:00Z'
});
const SET_UP = { server: 'https://q.example', token: 'qq_fake_token_for_tests', workspaceId: 5, trigger: 'shift' };
const answer = (status: number, body: unknown) =>
	new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json' } });

describe('popupView', () => {
	it('is not set up without a server or a token', () => {
		expect(popupView(readSettings({}), null)).toEqual({ kind: 'notSetUp', reason: 'missing' });
		expect(popupView(readSettings({ ...SET_UP, token: '' }), null)).toEqual({
			kind: 'notSetUp',
			reason: 'missing'
		});
		expect(popupView(readSettings({ ...SET_UP, server: '' }), null)).toEqual({
			kind: 'notSetUp',
			reason: 'missing'
		});
	});
	it('is checking until the server answered', () => {
		expect(popupView(readSettings(SET_UP), null)).toEqual({ kind: 'checking' });
	});
	it('a refused or workspace-limited token is not set up either', () => {
		expect(popupView(readSettings(SET_UP), { ok: false, problem: 'token' })).toEqual({
			kind: 'notSetUp',
			reason: 'token'
		});
		expect(popupView(readSettings(SET_UP), { ok: false, problem: 'tokenWorkspace' })).toEqual({
			kind: 'notSetUp',
			reason: 'tokenWorkspace'
		});
	});
	it('a server with no workspace for the token is not set up', () => {
		expect(popupView(readSettings(SET_UP), { ok: true, workspaces: [] })).toEqual({
			kind: 'notSetUp',
			reason: 'missing'
		});
	});
	it('an unreachable server keeps the switch, with the problem and no workspace list', () => {
		expect(popupView(readSettings(SET_UP), { ok: false, problem: 'unreachable' })).toEqual({
			kind: 'ready',
			workspaces: [],
			workspaceId: 5,
			problem: 'unreachable'
		});
		expect(popupView(readSettings(SET_UP), { ok: false, problem: 'other' })).toEqual({
			kind: 'ready',
			workspaces: [],
			workspaceId: 5,
			problem: 'other'
		});
	});
	it('lists the workspaces with the stored one chosen, or the first when the stored one is gone or unset', () => {
		const list = [ws(3, 'zh'), ws(5, 'ja')];
		expect(popupView(readSettings(SET_UP), { ok: true, workspaces: list })).toEqual({
			kind: 'ready',
			workspaces: list,
			workspaceId: 5,
			problem: null
		});
		expect(popupView(readSettings({ ...SET_UP, workspaceId: 9 }), { ok: true, workspaces: list })).toMatchObject({
			workspaceId: 3
		});
		expect(popupView(readSettings({ ...SET_UP, workspaceId: null }), { ok: true, workspaces: list })).toMatchObject(
			{ workspaceId: 3 }
		);
	});
});

describe('serverHost (#362 part 2: the panel’s head line)', () => {
	it('is the stored server’s host, without the scheme; empty without a server', () => {
		expect(serverHost('https://qinqin.example.org')).toBe('qinqin.example.org');
		expect(serverHost('http://localhost:8080')).toBe('localhost:8080');
		expect(serverHost('')).toBe('');
		expect(serverHost('not a url')).toBe('');
	});
});

describe('hintOf, searchUrl, withWorkspace', () => {
	it('names the trigger key, says plain hover, or says lookups are off', () => {
		expect(hintOf('shift', true)).toEqual({ kind: 'hold', trigger: 'shift' });
		expect(hintOf('alt', true)).toEqual({ kind: 'hold', trigger: 'alt' });
		expect(hintOf('ctrl', true)).toEqual({ kind: 'hold', trigger: 'ctrl' });
		expect(hintOf('none', true)).toEqual({ kind: 'plain' });
		expect(hintOf('shift', false)).toEqual({ kind: 'off' });
	});
	it('searches on the learner’s server, the query encoded; nothing for a blank query', () => {
		expect(searchUrl('https://q.example', ' 学校 ')).toBe('https://q.example/search?q=%E5%AD%A6%E6%A0%A1');
		expect(searchUrl('https://q.example', 'a&b=c#d')).toBe('https://q.example/search?q=a%26b%3Dc%23d');
		expect(searchUrl('https://q.example', '   ')).toBeNull();
		expect(searchUrl('', '学校')).toBeNull();
	});
	it('the help page is the wiki’s add-on page', () => {
		expect(HELP_URL).toBe('https://github.com/Elaktrato/qinqin/wiki/Browser-Add-on');
	});
	it('a workspace choice keeps the rest of the stored settings', () => {
		expect(withWorkspace(SET_UP, 3)).toEqual({ ...SET_UP, workspaceId: 3 });
	});
});

function fakeBrowser(stored: { settings?: unknown; enabled?: unknown } = {}) {
	const state = { settings: stored.settings, enabled: stored.enabled };
	const listeners = { settings: [] as (() => void)[], enabled: [] as (() => void)[] };
	const browser = {
		loadSettings: vi.fn(async () => state.settings),
		saveSettings: vi.fn(async (s: object) => {
			state.settings = s;
			for (const fn of listeners.settings) fn();
		}),
		onSettingsChange: (fn: () => void) => {
			listeners.settings.push(fn);
			return () => (listeners.settings = listeners.settings.filter((f) => f !== fn));
		},
		loadEnabled: vi.fn(async () => state.enabled),
		saveEnabled: vi.fn(async (on: boolean) => {
			state.enabled = on;
			for (const fn of listeners.enabled) fn();
		}),
		onEnabledChange: (fn: () => void) => {
			listeners.enabled.push(fn);
			return () => (listeners.enabled = listeners.enabled.filter((f) => f !== fn));
		},
		openOptions: vi.fn(async () => undefined),
		openTab: vi.fn(async (_url: string) => undefined),
		url: (p: string) => `chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg/${p}`,
		registerFrame: async () => false,
		claimFrame: async () => false,
		pageSettings: async () => undefined,
		onPageSettingsChange: () => () => undefined,
		loadUpdate: async () => ({ check: undefined, status: undefined, dismissed: undefined }),
		saveUpdateCheck: async () => undefined,
		saveUpdateDismissed: async () => undefined,
		onUpdateChange: () => () => undefined,
		manifest: () => ({ version: '0.14.0' })
	} satisfies AddonBrowser;
	return { browser, state };
}

describe('PopupModel', () => {
	it('not set up: no request at all, and Settings opens the options page', async () => {
		const { browser } = fakeBrowser();
		const fetchFn = vi.fn();
		const model = new PopupModel({ browser, fetchFn: fetchFn as unknown as typeof fetch });
		await model.load();
		expect(model.view).toEqual({ kind: 'notSetUp', reason: 'missing' });
		expect(fetchFn).not.toHaveBeenCalled();
		await model.openSettings();
		expect(browser.openOptions).toHaveBeenCalledOnce();
	});

	it('checks the token with the server, lists the workspaces and keeps the stored one', async () => {
		const { browser } = fakeBrowser({ settings: SET_UP });
		const fetchFn = vi.fn(async () => answer(200, [ws(3, 'zh'), ws(5, 'ja')]));
		const model = new PopupModel({ browser, fetchFn: fetchFn as unknown as typeof fetch });
		await model.load();
		expect(model.view).toMatchObject({ kind: 'ready', workspaceId: 5 });
		expect(model.enabled).toBe(true);
		expect(model.trigger).toBe('shift');
		expect(browser.saveSettings, 'nothing to fix: nothing saved').not.toHaveBeenCalled();
		const [url, init] = fetchFn.mock.calls[0] as unknown as [string, RequestInit];
		expect(url).toBe('https://q.example/api/workspaces');
		expect(new Headers(init.headers).get('authorization')).toBe('Bearer qq_fake_token_for_tests');
	});

	it('saves the first workspace when the stored one is gone', async () => {
		const { browser, state } = fakeBrowser({ settings: { ...SET_UP, workspaceId: 9 } });
		const model = new PopupModel({
			browser,
			fetchFn: (async () => answer(200, [ws(3, 'zh')])) as unknown as typeof fetch
		});
		await model.load();
		expect(state.settings).toEqual({ ...SET_UP, workspaceId: 3 });
	});

	it('a refused token is "not set up"', async () => {
		const { browser } = fakeBrowser({ settings: SET_UP });
		const model = new PopupModel({
			browser,
			fetchFn: (async () => answer(401, { error: 'unauthorized' })) as unknown as typeof fetch
		});
		await model.load();
		expect(model.view).toEqual({ kind: 'notSetUp', reason: 'token' });
	});

	it('the switch stores off and on, and reads the stored state', async () => {
		const { browser, state } = fakeBrowser({ settings: SET_UP, enabled: false });
		const model = new PopupModel({
			browser,
			fetchFn: (async () => answer(200, [ws(5, 'ja')])) as unknown as typeof fetch
		});
		await model.load();
		expect(model.enabled).toBe(false);
		await model.toggle();
		expect(state.enabled).toBe(true);
		expect(model.enabled).toBe(true);
		await model.toggle();
		expect(state.enabled).toBe(false);
		expect(model.enabled).toBe(false);
	});

	it('choosing a workspace stores it with the rest of the settings', async () => {
		const { browser, state } = fakeBrowser({ settings: SET_UP });
		const model = new PopupModel({
			browser,
			fetchFn: (async () => answer(200, [ws(3, 'zh'), ws(5, 'ja')])) as unknown as typeof fetch
		});
		await model.load();
		await model.selectWorkspace(3);
		expect(state.settings).toEqual({ ...SET_UP, workspaceId: 3 });
		expect(model.view).toMatchObject({ workspaceId: 3 });
	});

	it('Search opens the server’s search in a new tab; Help opens the wiki', async () => {
		const { browser } = fakeBrowser({ settings: SET_UP });
		const model = new PopupModel({
			browser,
			fetchFn: (async () => answer(200, [ws(5, 'ja')])) as unknown as typeof fetch
		});
		await model.load();
		expect(await model.search('  ')).toBe(false);
		expect(await model.search('水')).toBe(true);
		await model.openHelp();
		expect(browser.openTab.mock.calls.map((c) => c[0])).toEqual(['https://q.example/search?q=%E6%B0%B4', HELP_URL]);
	});

	it('Open qinqin opens the stored server in a new tab, and nothing without one (#362 part 2)', async () => {
		const { browser } = fakeBrowser({ settings: SET_UP });
		const model = new PopupModel({
			browser,
			fetchFn: (async () => answer(200, [ws(5, 'ja')])) as unknown as typeof fetch
		});
		await model.load();
		expect(model.server).toBe('https://q.example');
		expect(await model.openServer()).toBe(true);
		expect(browser.openTab).toHaveBeenLastCalledWith('https://q.example/');
		expect(await model.openReport()).toBe(true);
		expect(browser.openTab).toHaveBeenLastCalledWith('https://q.example/settings?tab=report');
		const bare = fakeBrowser({});
		const none = new PopupModel({
			browser: bare.browser,
			fetchFn: (async () => answer(200, [])) as unknown as typeof fetch
		});
		await none.load();
		expect(await none.openServer()).toBe(false);
		expect(await none.openReport()).toBe(false);
		expect(bare.browser.openTab).not.toHaveBeenCalled();
	});

	it('follows a change made elsewhere (the options page, another window) while open', async () => {
		const { browser } = fakeBrowser({ settings: SET_UP });
		const model = new PopupModel({
			browser,
			fetchFn: (async () => answer(200, [ws(5, 'ja')])) as unknown as typeof fetch
		});
		const stop = model.start();
		await vi.waitFor(() => expect(model.view.kind).toBe('ready'));
		await browser.saveEnabled(false);
		await vi.waitFor(() => expect(model.enabled).toBe(false));
		await browser.saveSettings({ ...SET_UP, token: '' });
		await vi.waitFor(() => expect(model.view).toEqual({ kind: 'notSetUp', reason: 'missing' }));
		stop();
	});
});
