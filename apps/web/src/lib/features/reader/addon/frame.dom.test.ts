import { afterEach, describe, expect, it, vi } from 'vitest';
import { pagedPull } from '#lib/testing/legacyCodec.ts';
import type { AddonBrowser } from './browserApi';
import { acceptPort, frameKey, popupRects, startFrame, watchConnection } from './frame';
import { FrameHost } from './frameHost.svelte';
import { frameMessage, type FrameMessage } from './protocol';
import { readSettings } from './settings';

// The add-on frame's side of the connection (#58): it takes one MessagePort, only from its parent and only with the
// key in its own URL (a page cannot read a cross-origin frame's URL, so it cannot forge the key).

function connectEvent(data: unknown, source: unknown, port: MessagePort | null): MessageEvent {
	return new MessageEvent('message', { data, source: source as MessageEventSource, ports: port ? [port] : [] });
}

describe('acceptPort', () => {
	let stop: (() => void) | null = null;
	afterEach(() => stop?.());

	it('takes the first port its parent sends with the key, and no other after it', () => {
		const got: MessagePort[] = [];
		stop = acceptPort(window, 'k123', (p) => got.push(p));
		const one = new MessageChannel();
		const two = new MessageChannel();
		window.dispatchEvent(connectEvent({ qinqin: 1, type: 'connect', key: 'k123' }, window.parent, one.port2));
		window.dispatchEvent(connectEvent({ qinqin: 1, type: 'connect', key: 'k123' }, window.parent, two.port2));
		expect(got).toEqual([one.port2]);
		one.port1.close();
		two.port1.close();
	});

	it('refuses a wrong key, another sender, a message without a port and an empty key', () => {
		const got: MessagePort[] = [];
		stop = acceptPort(window, 'k123', (p) => got.push(p));
		const c = new MessageChannel();
		window.dispatchEvent(connectEvent({ qinqin: 1, type: 'connect', key: 'guess' }, window.parent, c.port2));
		window.dispatchEvent(connectEvent({ qinqin: 1, type: 'connect', key: 'k123' }, {}, c.port2));
		window.dispatchEvent(connectEvent({ qinqin: 1, type: 'connect', key: 'k123' }, window.parent, null));
		window.dispatchEvent(connectEvent({ qinqin: 1, type: 'point', key: 'k123' }, window.parent, c.port2));
		window.dispatchEvent(connectEvent(null, window.parent, c.port2));
		expect(got).toEqual([]);
		stop();
		stop = acceptPort(window, '', (p) => got.push(p));
		window.dispatchEvent(connectEvent({ qinqin: 1, type: 'connect', key: '' }, window.parent, c.port2));
		expect(got).toEqual([]);
		c.port1.close();
	});
});

describe('frameKey and popupRects', () => {
	it('frameKey is the URL hash without its #', () => {
		expect(frameKey({ hash: '#abc' })).toBe('abc');
		expect(frameKey({ hash: '' })).toBe('');
	});
	it('popupRects reads the boxes of the lookup popups only', () => {
		document.body.innerHTML = '<div data-lookup-popup></div><div></div><div data-lookup-popup></div>';
		const [a, , b] = [...document.body.children] as HTMLElement[];
		a.getBoundingClientRect = () => ({ left: 1, top: 2, width: 3, height: 4 }) as DOMRect;
		b.getBoundingClientRect = () => ({ left: 5, top: 6, width: 7, height: 8 }) as DOMRect;
		expect(popupRects(document.body)).toEqual([
			{ x: 1, y: 2, w: 3, h: 4 },
			{ x: 5, y: 6, w: 7, h: 8 }
		]);
		document.body.innerHTML = '';
	});
});

describe('startFrame', () => {
	// A page can embed the web-accessible frame.html itself with a key it chose and send the connect message as the
	// frame's parent (W2/S3b review finding): the frame starts nothing until the add-on's background confirms that
	// its own content script registered that key.
	function fakeBrowser(claimed: boolean) {
		return {
			loadSettings: vi.fn(async () => ({
				server: 'https://qinqin.example',
				token: 'qq_fake_token_for_tests',
				workspaceId: 3,
				trigger: 'shift'
			})),
			saveSettings: vi.fn(async () => undefined),
			onSettingsChange: vi.fn(() => () => undefined),
			url: (path: string) => `chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg/${path}`,
			claimFrame: vi.fn(async () => claimed)
		} as unknown as AddonBrowser & { claimFrame: ReturnType<typeof vi.fn>; loadSettings: ReturnType<typeof vi.fn> };
	}

	afterEach(() => {
		window.location.hash = '';
		vi.restoreAllMocks();
	});

	it('a frame embedded by a page with its own key gets no session: no settings read, no token, no answer', async () => {
		window.location.hash = '#pagechosenkey';
		const browser = fakeBrowser(false);
		const fetchBefore = window.fetch;
		const started = startFrame(browser, document.createElement('div'), window);
		const c = new MessageChannel();
		const answers: unknown[] = [];
		c.port1.onmessage = (e) => answers.push(e.data);
		window.dispatchEvent(
			connectEvent({ qinqin: 1, type: 'connect', key: 'pagechosenkey' }, window.parent, c.port2)
		);
		await started;
		await new Promise((r) => setTimeout(r, 20));
		expect(browser.claimFrame).toHaveBeenCalledWith('pagechosenkey');
		expect(browser.loadSettings).not.toHaveBeenCalled();
		expect(window.fetch).toBe(fetchBefore);
		expect(answers).toEqual([]);
		c.port1.close();
	});

	it('reads the settings only after the background confirms the key', async () => {
		window.location.hash = '#registeredkey';
		const browser = fakeBrowser(true);
		const started = startFrame(browser, document.createElement('div'), window);
		await new Promise((r) => setTimeout(r, 0));
		expect(browser.loadSettings).not.toHaveBeenCalled();
		const c = new MessageChannel();
		const answers: unknown[] = [];
		c.port1.onmessage = (e) => answers.push(e.data);
		window.dispatchEvent(
			connectEvent({ qinqin: 1, type: 'connect', key: 'registeredkey' }, window.parent, c.port2)
		);
		await vi.waitFor(() => expect(browser.loadSettings).toHaveBeenCalled());
		expect(browser.claimFrame).toHaveBeenCalledWith('registeredkey');
		await vi.waitFor(() => expect(answers).toEqual([{ qinqin: 1, type: 'ready' }]));
		await started.catch(() => undefined);
		c.port1.close();
	});

	it('of the messages sent before the lookups are ready, only the last reaches them', async () => {
		window.location.hash = '#earlykey';
		const browser = fakeBrowser(true);
		// The settings arrive only once the page has sent its messages.
		let settingsArrive: () => void = () => undefined;
		const settingsAsked = new Promise<void>((resolve) => (settingsArrive = resolve));
		const load = browser.loadSettings.getMockImplementation() as () => Promise<unknown>;
		browser.loadSettings.mockImplementation(async () => {
			await settingsAsked;
			return load();
		});
		const fetchBefore = window.fetch;
		window.fetch = vi.fn(async (input: RequestInfo | URL) => {
			const url = String(input instanceof Request ? input.url : input);
			if (url.endsWith('/api/workspaces'))
				return Response.json([{ id: 3, language: 'zh', name: '', settings: {}, updatedAt: '' }]);
			return new Response('{}', { status: 404, headers: { 'Content-Type': 'application/json' } });
		}) as typeof window.fetch;
		const received: FrameMessage[] = [];
		vi.spyOn(FrameHost.prototype, 'receive').mockImplementation((m) => void received.push(m));
		try {
			const started = startFrame(browser, document.createElement('div'), window);
			const c = new MessageChannel();
			const answers: unknown[] = [];
			c.port1.onmessage = (e) => answers.push(e.data);
			const anchor = { x: 1, y: 2, w: 3, h: 4 };
			c.port1.postMessage(frameMessage({ type: 'point', sentence: '水を飲みます。', offset: 0, anchor }));
			c.port1.postMessage(frameMessage({ type: 'point', sentence: '水を飲みます。', offset: 2, anchor }));
			window.dispatchEvent(connectEvent({ qinqin: 1, type: 'connect', key: 'earlykey' }, window.parent, c.port2));
			await vi.waitFor(() => expect(answers).toEqual([{ qinqin: 1, type: 'ready' }]));
			settingsArrive();
			await vi.waitFor(() => expect(received).toHaveLength(1));
			expect(received).toEqual([expect.objectContaining({ type: 'point', offset: 2 })]);
			await started.catch(() => undefined);
			c.port1.close();
		} finally {
			window.fetch = fetchBefore;
		}
	});
});

describe('watchConnection', () => {
	// Any write of the stored settings used to reload every tab's frame (and its session) at once; only a change of
	// what the session was built from does now.
	const booted = {
		server: 'https://qinqin.example',
		token: 'qq_fake_token_for_tests',
		workspaceId: 3,
		trigger: 'shift'
	};

	function fakeStore(initial: unknown) {
		let stored: unknown = initial;
		let listener: (() => void) | null = null;
		const browser = {
			loadSettings: vi.fn(async () => {
				if (stored instanceof Error) throw stored;
				return stored;
			}),
			onSettingsChange: (fn: () => void) => {
				listener = fn;
				return () => (listener = null);
			}
		};
		return {
			browser,
			write(next: unknown) {
				stored = next;
				listener?.();
			}
		};
	}

	async function reloadsAfter(next: unknown): Promise<boolean> {
		const store = fakeStore(booted);
		const reload = vi.fn();
		watchConnection(store.browser, readSettings(booted), () => true, reload);
		store.write(next);
		await vi.waitFor(() => expect(store.browser.loadSettings).toHaveBeenCalled());
		await new Promise((r) => setTimeout(r, 0));
		return reload.mock.calls.length > 0;
	}

	it('keeps the frame on a trigger-key change or a write of the same values', async () => {
		expect(await reloadsAfter({ ...booted, trigger: 'alt' })).toBe(false);
		expect(await reloadsAfter({ ...booted, trigger: 'none' })).toBe(false);
		expect(await reloadsAfter({ ...booted })).toBe(false);
		// The same server written another way reads the same.
		expect(await reloadsAfter({ ...booted, server: 'https://qinqin.example/' })).toBe(false);
	});

	it('reloads when the server, the token or the workspace changes, or the settings cannot be read', async () => {
		expect(await reloadsAfter({ ...booted, server: 'https://other.example' })).toBe(true);
		expect(await reloadsAfter({ ...booted, token: 'qq_another_fake_token' })).toBe(true);
		expect(await reloadsAfter({ ...booted, workspaceId: 4 })).toBe(true);
		expect(await reloadsAfter({ ...booted, workspaceId: null })).toBe(true);
		expect(await reloadsAfter(undefined)).toBe(true);
		expect(await reloadsAfter(new Error('storage gone'))).toBe(true);
	});

	it('reloads on any write, the same values too, while the frame has not mounted', async () => {
		// A frame that stopped before its popups (the server unreachable at boot) has only a reload to retry with.
		const store = fakeStore(booted);
		const reload = vi.fn();
		watchConnection(store.browser, readSettings(booted), () => false, reload);
		store.write({ ...booted });
		expect(reload).toHaveBeenCalledTimes(1);
		expect(store.browser.loadSettings).not.toHaveBeenCalled();
	});

	it('stops watching when removed', async () => {
		const store = fakeStore(booted);
		const reload = vi.fn();
		const stop = watchConnection(store.browser, readSettings(booted), () => true, reload);
		stop();
		store.write({ ...booted, token: 'qq_another_fake_token' });
		await new Promise((r) => setTimeout(r, 0));
		expect(store.browser.loadSettings).not.toHaveBeenCalled();
		expect(reload).not.toHaveBeenCalled();
	});
});

describe('startFrame settings watch', () => {
	// startFrame hands the settings it booted with to watchConnection, and tells it whether the popups mounted.
	const stored = {
		server: 'https://qinqin.example',
		token: 'qq_fake_token_for_tests',
		workspaceId: 3,
		trigger: 'shift'
	};

	function fakeWindow(hash: string) {
		const events = new EventTarget();
		const reload = vi.fn();
		const win = {
			location: { hash, reload },
			parent: window.parent,
			navigator: window.navigator,
			document,
			fetch: vi.fn(async () => new Response('[]')),
			open: vi.fn(),
			addEventListener: events.addEventListener.bind(events),
			removeEventListener: events.removeEventListener.bind(events),
			dispatchEvent: events.dispatchEvent.bind(events)
		};
		return { win: win as unknown as Window, reload };
	}

	function fakeBrowser() {
		let current: unknown = stored;
		let listener: (() => void) | null = null;
		const browser = {
			loadSettings: vi.fn(async () => current),
			saveSettings: vi.fn(async () => undefined),
			onSettingsChange: vi.fn((fn: () => void) => {
				listener = fn;
				return () => (listener = null);
			}),
			url: (path: string) => `chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg/${path}`,
			claimFrame: vi.fn(async () => true)
		} as unknown as AddonBrowser & { loadSettings: ReturnType<typeof vi.fn> };
		return {
			browser,
			write(next: unknown) {
				current = next;
				listener?.();
			}
		};
	}

	async function boot(api: (path: string) => Response) {
		vi.stubGlobal(
			'fetch',
			vi.fn(async (input: RequestInfo | URL) => api(String(input instanceof Request ? input.url : input)))
		);
		const { win, reload } = fakeWindow('#watchkey');
		const store = fakeBrowser();
		const started = startFrame(store.browser, document.createElement('div'), win);
		const c = new MessageChannel();
		win.dispatchEvent(connectEvent({ qinqin: 1, type: 'connect', key: 'watchkey' }, window.parent, c.port2));
		await started;
		c.port1.close();
		return { store, reload };
	}

	async function settle(): Promise<void> {
		for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
	}

	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('a mounted frame keeps its session on a trigger-key change and reloads on another token', async () => {
		const { store, reload } = await boot((path) =>
			path.endsWith('/api/workspaces') ? Response.json([{ id: 3, language: 'zh', name: '' }]) : Response.json([])
		);
		expect(store.browser.onSettingsChange).toHaveBeenCalledTimes(1);
		store.write({ ...stored, trigger: 'alt' });
		await settle();
		expect(reload).not.toHaveBeenCalled();
		store.write({ ...stored, token: 'qq_another_fake_token' });
		await vi.waitFor(() => expect(reload).toHaveBeenCalledTimes(1));
	});

	it('a frame that could not reach its server reloads when the same settings are saved again', async () => {
		const { store, reload } = await boot(() => {
			throw new TypeError('Failed to fetch');
		});
		store.write({ ...stored });
		expect(reload).toHaveBeenCalledTimes(1);
	});
});

describe('startFrame study history (#595)', () => {
	// Every tab has a frame: its start reads the workspaces, and the workspace's study history (the full card pull
	// and the review log) only once the tab shows a popup.
	const stored = {
		server: 'https://qinqin.example',
		token: 'qq_fake_token_for_tests',
		workspaceId: 3,
		trigger: 'shift'
	};
	const anchor = { x: 1, y: 2, w: 3, h: 4 };
	const isHistory = (path: string): boolean => path.includes('/api/sync/pull') || path.includes('/api/events');

	afterEach(() => {
		vi.unstubAllGlobals();
		vi.restoreAllMocks();
	});

	async function boot() {
		const paths: string[] = [];
		vi.stubGlobal(
			'fetch',
			vi.fn(async (input: RequestInfo | URL) => {
				const path = String(input instanceof Request ? input.url : input).replace(stored.server, '');
				paths.push(path);
				if (path === '/api/workspaces')
					return Response.json([{ id: 3, language: 'zh', name: '', settings: {} }]);
				if (path.startsWith('/api/lookup'))
					return Response.json({
						results: [
							{
								entryId: 7,
								kind: 'word',
								term: '学生',
								matched: '学生',
								start: 0,
								end: 2,
								forms: [],
								readings: [],
								reasons: [],
								tags: [],
								frequencies: [],
								senses: [],
								levels: []
							}
						]
					});
				if (path.startsWith('/api/sync/pull')) return Response.json(pagedPull({ rows: [] }));
				if (path.startsWith('/api/events')) return Response.json([]);
				return Response.json({});
			})
		);
		const events = new EventTarget();
		const win = {
			location: { hash: '#historykey', reload: vi.fn() },
			parent: window.parent,
			navigator: window.navigator,
			document,
			fetch: vi.fn(async () => new Response('[]')),
			open: vi.fn(),
			addEventListener: events.addEventListener.bind(events),
			removeEventListener: events.removeEventListener.bind(events),
			dispatchEvent: events.dispatchEvent.bind(events)
		} as unknown as Window;
		const browser = {
			loadSettings: vi.fn(async () => stored),
			saveSettings: vi.fn(async () => undefined),
			onSettingsChange: vi.fn(() => () => undefined),
			url: (path: string) => `chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg/${path}`,
			claimFrame: vi.fn(async () => true)
		} as unknown as AddonBrowser;
		// The popup measures itself.
		vi.stubGlobal(
			'ResizeObserver',
			class {
				observe() {}
				unobserve() {}
				disconnect() {}
			}
		);
		const target = document.createElement('div');
		const started = startFrame(browser, target, win);
		const c = new MessageChannel();
		win.dispatchEvent(connectEvent({ qinqin: 1, type: 'connect', key: 'historykey' }, window.parent, c.port2));
		await started;
		return { paths, target, port: c.port1 };
	}

	async function settle(): Promise<void> {
		for (let i = 0; i < 10; i++) await new Promise((r) => setTimeout(r, 0));
	}

	it('a frame start reads the workspaces and no study history', async () => {
		const { paths, port } = await boot();
		await settle();
		expect(paths).toContain('/api/workspaces');
		expect(paths.filter(isHistory)).toEqual([]);
		port.close();
	});

	it('the first popup reads the history and shows the word’s state line', async () => {
		const { paths, port, target } = await boot();
		await settle();
		port.postMessage(frameMessage({ type: 'point', sentence: '学生', offset: 0, anchor }));
		await vi.waitFor(() => expect(target.textContent).toContain('学生'));
		await vi.waitFor(() => expect(target.querySelector('.state')?.textContent).toBe('New word'));
		expect(paths.some((p) => p.startsWith('/api/sync/pull'))).toBe(true);
		port.close();
	});
});
