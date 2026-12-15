import { afterEach, describe, expect, it, vi } from 'vitest';
import type { AddonBrowser } from './browserApi';
import { acceptPort, frameKey, popupRects, startFrame } from './frame';
import { FrameHost } from './frameHost.svelte';
import { frameMessage, type FrameMessage } from './protocol';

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
