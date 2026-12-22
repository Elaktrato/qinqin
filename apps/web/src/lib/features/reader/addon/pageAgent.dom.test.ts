import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { AddonBrowser } from './browserApi';
import { HOVER_DEBOUNCE_MS } from '../lookup';
import { PageAgent, inRects, randomKey, type CaretAt } from './pageAgent';
import { pageMessage, type FrameMessage } from './protocol';
import { UNCONFIGURED, type PageSettings } from './settings';

// The content script (#58): only a trigger-key hover over page text reaches the frame, and what crosses is the
// hovered sentence and nothing else. jsdom has no layout, so the caret under the pointer is given.

const FRAME_URL = 'chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg/';
const SIGNED_IN: PageSettings = { configured: true, enabled: true, trigger: 'shift' };

/** The keys the content script registered with the background, and whether the settings were ever read. */
let registered: string[] = [];
let settingsRead = false;
let registerAnswer = true;
/** A background the content script cannot reach any more (the add-on was updated under the page). */
let registerFails = false;
/** The background's settings push, as the content script listens for it. */
let pushSettings: (message: unknown) => void = () => undefined;

function browser(): AddonBrowser {
	return {
		loadSettings: async () => {
			settingsRead = true;
			return {};
		},
		saveSettings: async () => undefined,
		loadEnabled: async () => undefined,
		saveEnabled: async () => undefined,
		onEnabledChange: () => () => undefined,
		openOptions: async () => undefined,
		openTab: async () => undefined,
		onSettingsChange: () => {
			settingsRead = true;
			return () => undefined;
		},
		url: (path) => `${FRAME_URL}${path}`,
		registerFrame: async (key) => {
			registered.push(key);
			if (registerFails) throw new Error('Extension context invalidated.');
			return registerAnswer;
		},
		claimFrame: async () => false,
		pageSettings: async () => ({ qinqin: 1, type: 'pageSettings', ...SIGNED_IN }),
		onPageSettingsChange: (fn) => {
			pushSettings = fn;
			return () => undefined;
		},
		loadUpdate: async () => ({ check: undefined, status: undefined, dismissed: undefined }),
		saveUpdateCheck: async () => undefined,
		saveUpdateDismissed: async () => undefined,
		onUpdateChange: () => () => undefined,
		manifest: () => ({})
	};
}

function move(
	opts: { shift?: boolean; alt?: boolean; ctrl?: boolean; type?: string; x?: number; y?: number; page?: boolean } = {}
): void {
	const e = new MouseEvent('pointermove', {
		clientX: opts.x ?? 50,
		clientY: opts.y ?? 50,
		shiftKey: opts.shift ?? false,
		altKey: opts.alt ?? false,
		ctrlKey: opts.ctrl ?? false,
		bubbles: true
	});
	Object.defineProperty(e, 'pointerType', { value: opts.type ?? 'mouse' });
	// A page dispatching its own event: untrusted, as jsdom makes every dispatched event.
	if (opts.page) {
		window.dispatchEvent(e);
		return;
	}
	// The person's pointer: jsdom cannot dispatch a trusted event, so the agent's own listener gets the event with
	// isTrusted read as true.
	const trusted = new Proxy(e, {
		get: (target, prop) => {
			if (prop === 'isTrusted') return true;
			const v: unknown = Reflect.get(target, prop, target);
			return typeof v === 'function' ? (v as (...a: unknown[]) => unknown).bind(target) : v;
		}
	});
	for (const listener of moveListeners) listener(trusted);
}

/** The agent's pointermove listeners, so move() can hand them a trusted event. */
let moveListeners: ((e: Event) => void)[] = [];

beforeEach(() => {
	moveListeners = [];
	const add = window.addEventListener.bind(window);
	const remove = window.removeEventListener.bind(window);
	vi.spyOn(window, 'addEventListener').mockImplementation(((
		type: string,
		listener: EventListenerOrEventListenerObject,
		options?: boolean | AddEventListenerOptions
	) => {
		if (type === 'pointermove' && typeof listener === 'function') moveListeners.push(listener);
		add(type, listener, options);
	}) as typeof window.addEventListener);
	vi.spyOn(window, 'removeEventListener').mockImplementation(((
		type: string,
		listener: EventListenerOrEventListenerObject,
		options?: boolean | EventListenerOptions
	) => {
		moveListeners = moveListeners.filter((l) => l !== listener);
		remove(type, listener, options);
	}) as typeof window.removeEventListener);
});

describe('PageAgent', () => {
	let iframes: HTMLIFrameElement[];
	let stop: (() => void) | null;
	let caret: { node: Node; offset: number } | null;

	beforeEach(() => {
		vi.useFakeTimers();
		registered = [];
		settingsRead = false;
		registerAnswer = true;
		registerFails = false;
		iframes = [];
		stop = null;
		document.body.innerHTML =
			'<p id="a">私は学校に行きます。</p><p id="b">毎朝、<b>水</b>を飲みます。それから出かけます。</p>';
		caret = { node: document.querySelector('b')!.firstChild!, offset: 0 };
		const create = document.createElement.bind(document);
		vi.spyOn(document, 'createElement').mockImplementation(((tag: string, options?: ElementCreationOptions) => {
			const el = create(tag, options);
			if (el instanceof HTMLIFrameElement) iframes.push(el);
			return el;
		}) as typeof document.createElement);
		// jsdom has no layout: every range has an empty box.
		if (!Range.prototype.getBoundingClientRect) {
			Range.prototype.getBoundingClientRect = () => ({ left: 0, top: 0, width: 0, height: 0 }) as DOMRect;
		}
	});

	afterEach(() => {
		stop?.();
		vi.restoreAllMocks();
		vi.useRealTimers();
		document.body.innerHTML = '';
		document.querySelectorAll('qinqin-addon').forEach((el) => el.remove());
	});

	function start(settings: PageSettings = SIGNED_IN): PageAgent {
		const agent = new PageAgent(browser(), window, settings, () => caret);
		stop = agent.start();
		return agent;
	}

	/** Connects the frame as frame.ts does (the port sent with the key) and returns what reaches it. */
	async function connect(): Promise<{ received: FrameMessage[]; key: string; port: MessagePort }> {
		expect(iframes).toHaveLength(1);
		const iframe = iframes[0];
		const url = new URL(iframe.src);
		expect(`${url.protocol}//${url.host}${url.pathname}`).toBe(
			`chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg/frame.html`
		);
		const key = url.hash.slice(1);
		let port: MessagePort | null = null;
		let target = '';
		// jsdom gives an iframe in a shadow root no window: the frame's window is a stand-in.
		const postMessage = (message: unknown, origin: string, transfer?: Transferable[]): void => {
			expect(message).toEqual({ qinqin: 1, type: 'connect', key });
			target = origin;
			port = transfer![0] as MessagePort;
		};
		Object.defineProperty(iframe, 'contentWindow', { value: { postMessage }, configurable: true });
		iframe.dispatchEvent(new Event('load'));
		expect(target, 'no connect before the background has the key').toBe('');
		await vi.waitFor(() => expect(target).toBe('chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg'));
		expect(registered).toEqual([key]);
		const received: FrameMessage[] = [];
		port!.onmessage = (e) => received.push(e.data as FrameMessage);
		vi.useRealTimers();
		await new Promise((r) => setTimeout(r, 20));
		return { received, key, port: port! };
	}

	it('does nothing before it is set up', () => {
		start({ ...UNCONFIGURED });
		move({ shift: true });
		vi.advanceTimersByTime(HOVER_DEBOUNCE_MS * 2);
		expect(iframes).toHaveLength(0);
		expect(document.querySelector('qinqin-addon')).toBeNull();
	});

	it('does nothing while switched off in the toolbar panel (#372)', () => {
		start({ ...SIGNED_IN, enabled: false });
		move({ shift: true });
		vi.advanceTimersByTime(HOVER_DEBOUNCE_MS * 2);
		expect(iframes).toHaveLength(0);
		// Switched on again: the background's push is enough, no reload.
		pushSettings({ qinqin: 1, type: 'pageSettings', ...SIGNED_IN });
		move({ shift: true });
		vi.advanceTimersByTime(HOVER_DEBOUNCE_MS);
		expect(iframes).toHaveLength(1);
	});

	it('switching off closes an open popup and stops looking up (#372)', async () => {
		start();
		move({ shift: true });
		vi.advanceTimersByTime(HOVER_DEBOUNCE_MS);
		const { received, port } = await connect();
		port.postMessage(pageMessage({ type: 'shown', start: 3, end: 4 }));
		await new Promise((r) => setTimeout(r, 20));
		received.length = 0;
		pushSettings({ qinqin: 1, type: 'pageSettings', ...SIGNED_IN, enabled: false });
		await new Promise((r) => setTimeout(r, 20));
		expect(received).toEqual([{ qinqin: 1, type: 'close' }]);
		received.length = 0;
		vi.useFakeTimers();
		move({ shift: true });
		vi.advanceTimersByTime(HOVER_DEBOUNCE_MS * 2);
		vi.useRealTimers();
		await new Promise((r) => setTimeout(r, 20));
		expect(received).toEqual([]);
	});

	it('does not look up without the trigger key, or for a touch or pen', () => {
		start();
		move();
		move({ alt: true });
		move({ shift: true, type: 'touch' });
		vi.advanceTimersByTime(HOVER_DEBOUNCE_MS * 2);
		expect(iframes).toHaveLength(0);
	});

	it('ignores a pointer event the page dispatched itself (#424)', () => {
		start();
		move({ shift: true, page: true });
		vi.advanceTimersByTime(HOVER_DEBOUNCE_MS * 2);
		expect(iframes).toHaveLength(0);
		expect(document.querySelector('qinqin-addon')).toBeNull();
		expect(registered).toHaveLength(0);
	});

	it('sends the frame the hovered sentence and offset only, after the hover debounce', async () => {
		start();
		move({ shift: true });
		vi.advanceTimersByTime(HOVER_DEBOUNCE_MS - 1);
		expect(iframes).toHaveLength(0);
		vi.advanceTimersByTime(1);
		expect(document.querySelector('qinqin-addon')).not.toBeNull();
		const { received, key } = await connect();
		expect(key).toMatch(/^[0-9a-f]{32}$/);
		expect(received).toEqual([
			{
				qinqin: 1,
				type: 'point',
				sentence: '毎朝、水を飲みます。',
				offset: 3,
				anchor: { x: 0, y: 0, w: 0, h: 0 }
			}
		]);
		expect(JSON.stringify(received)).not.toContain('私は');
		expect(JSON.stringify(received)).not.toContain('それから');
	});

	it('keeps only the last message while the frame is not connected: the frame gets the latest point alone', async () => {
		start();
		for (const [selector, offset] of [
			['#a', 0],
			['#a', 2],
			['b', 0]
		] as const) {
			caret = { node: document.querySelector(selector)!.firstChild!, offset };
			move({ shift: true });
			vi.advanceTimersByTime(HOVER_DEBOUNCE_MS);
		}
		const { received } = await connect();
		expect(received).toEqual([
			{
				qinqin: 1,
				type: 'point',
				sentence: '毎朝、水を飲みます。',
				offset: 3,
				anchor: { x: 0, y: 0, w: 0, h: 0 }
			}
		]);
	});

	it('the trigger key is the one set: Alt, or none for plain hover', async () => {
		start({ configured: true, enabled: true, trigger: 'alt' });
		move({ shift: true });
		vi.advanceTimersByTime(HOVER_DEBOUNCE_MS);
		expect(iframes).toHaveLength(0);
		move({ alt: true });
		vi.advanceTimersByTime(HOVER_DEBOUNCE_MS);
		expect(iframes).toHaveLength(1);
		stop?.();
		iframes = [];
		start({ configured: true, enabled: true, trigger: 'none' });
		move({ ctrl: true });
		vi.advanceTimersByTime(HOVER_DEBOUNCE_MS);
		expect(iframes).toHaveLength(0);
		move();
		vi.advanceTimersByTime(HOVER_DEBOUNCE_MS);
		expect(iframes).toHaveLength(1);
	});

	it('a hover off page text, or in a form field, tells the frame there is no word', async () => {
		start();
		move({ shift: true });
		vi.advanceTimersByTime(HOVER_DEBOUNCE_MS);
		const { received } = await connect();
		received.length = 0;
		document.body.insertAdjacentHTML('beforeend', '<textarea>秘密の下書き</textarea>');
		caret = { node: document.querySelector('textarea')!.firstChild!, offset: 1 };
		vi.useFakeTimers();
		move({ shift: true });
		vi.advanceTimersByTime(HOVER_DEBOUNCE_MS);
		vi.useRealTimers();
		await new Promise((r) => setTimeout(r, 20));
		expect(received).toEqual([{ qinqin: 1, type: 'noWord' }]);
	});

	it('Escape and a scroll close an open popup; messages from the page itself are ignored', async () => {
		start();
		move({ shift: true });
		vi.advanceTimersByTime(HOVER_DEBOUNCE_MS);
		const { received, port } = await connect();
		received.length = 0;
		// A message on the window (anyone can post one) is not the frame's port.
		window.postMessage(pageMessage({ type: 'shown', start: 0, end: 1 }), '*');
		await new Promise((r) => setTimeout(r, 20));
		window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
		await new Promise((r) => setTimeout(r, 20));
		expect(received, 'no popup open yet: nothing to close').toEqual([]);
		port.postMessage(pageMessage({ type: 'shown', start: 3, end: 4 }));
		await new Promise((r) => setTimeout(r, 20));
		window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
		window.dispatchEvent(new Event('scroll'));
		await new Promise((r) => setTimeout(r, 20));
		expect(received).toEqual([
			{ qinqin: 1, type: 'close' },
			{ qinqin: 1, type: 'close' }
		]);
	});

	it('the iframe takes pointer events only over a popup', async () => {
		start();
		move({ shift: true });
		vi.advanceTimersByTime(HOVER_DEBOUNCE_MS);
		const { port } = await connect();
		const iframe = iframes[0];
		expect(iframe.style.pointerEvents).toBe('none');
		port.postMessage(pageMessage({ type: 'shown', start: 3, end: 4 }));
		port.postMessage(pageMessage({ type: 'popups', rects: [{ x: 100, y: 100, w: 200, h: 100 }] }));
		await new Promise((r) => setTimeout(r, 20));
		move({ x: 150, y: 150 });
		expect(iframe.style.pointerEvents).toBe('auto');
		port.postMessage(pageMessage({ type: 'left' }));
		await new Promise((r) => setTimeout(r, 20));
		expect(iframe.style.pointerEvents).toBe('none');
	});
});

describe('PageAgent and the frame’s lifecycle', () => {
	let iframes: HTMLIFrameElement[];
	let stop: (() => void) | null = null;

	beforeEach(() => {
		registered = [];
		settingsRead = false;
		registerAnswer = true;
		registerFails = false;
		iframes = [];
		document.body.innerHTML = '<p><b>水</b>を飲みます。</p>';
		const create = document.createElement.bind(document);
		vi.spyOn(document, 'createElement').mockImplementation(((tag: string, options?: ElementCreationOptions) => {
			const el = create(tag, options);
			if (el instanceof HTMLIFrameElement) iframes.push(el);
			return el;
		}) as typeof document.createElement);
		if (!Range.prototype.getBoundingClientRect) {
			Range.prototype.getBoundingClientRect = () => ({ left: 0, top: 0, width: 0, height: 0 }) as DOMRect;
		}
	});

	afterEach(() => {
		stop?.();
		vi.restoreAllMocks();
		document.body.innerHTML = '';
		document.querySelectorAll('qinqin-addon').forEach((el) => el.remove());
	});

	async function opened(
		caretAt?: CaretAt
	): Promise<{ iframe: HTMLIFrameElement; load: () => Promise<MessagePort | null> }> {
		const caret = { node: document.querySelector('b')!.firstChild!, offset: 0 };
		const agent = new PageAgent(browser(), window, SIGNED_IN, caretAt ?? (() => caret));
		stop = agent.start();
		move({ shift: true });
		await new Promise((r) => setTimeout(r, HOVER_DEBOUNCE_MS + 10));
		const iframe = iframes[0];
		const load = async (): Promise<MessagePort | null> => {
			let port: MessagePort | null = null;
			Object.defineProperty(iframe, 'contentWindow', {
				value: { postMessage: (_m: unknown, _o: string, t?: Transferable[]) => (port = t![0] as MessagePort) },
				configurable: true
			});
			iframe.dispatchEvent(new Event('load'));
			await new Promise((r) => setTimeout(r, 20));
			return port;
		};
		return { iframe, load };
	}

	it('a frame that reloads with a popup open leaves no dead strip on the page', async () => {
		const { iframe, load } = await opened();
		const port = (await load())!;
		port.postMessage(pageMessage({ type: 'shown', start: 0, end: 1 }));
		port.postMessage(pageMessage({ type: 'popups', rects: [{ x: 100, y: 100, w: 200, h: 100 }] }));
		await new Promise((r) => setTimeout(r, 20));
		move({ x: 150, y: 150 });
		expect(iframe.style.pointerEvents).toBe('auto');
		// The settings changed: the frame reloads without saying `closed`.
		expect(await load()).not.toBeNull();
		move({ x: 150, y: 150 });
		expect(iframe.style.pointerEvents).toBe('none');
	});

	it('a background that cannot be reached is a refusal: no connect, no unhandled rejection', async () => {
		registerFails = true;
		const { load } = await opened();
		expect(await load()).toBeNull();
		expect(registered).toHaveLength(1);
		// It answers again (the frame reloads): the latest point reaches the frame, once.
		registerFails = false;
		const port = await load();
		expect(port).not.toBeNull();
		const received: unknown[] = [];
		port!.onmessage = (e) => received.push(e.data);
		await vi.waitFor(() =>
			expect(received).toEqual([
				expect.objectContaining({ qinqin: 1, type: 'point', sentence: '水を飲みます。' })
			])
		);
	});

	it('a word left before the frame connects is not sent to it when it does', async () => {
		let caret = { node: document.querySelector('b')!.firstChild!, offset: 0 };
		const { load } = await opened(() => caret);
		// The trigger key is let go: the pointed word is gone before the frame is there to show it.
		move();
		caret = { node: document.querySelector('b')!.nextSibling!, offset: 1 };
		const port = (await load())!;
		const received: FrameMessage[] = [];
		port.onmessage = (e) => received.push(e.data as FrameMessage);
		// The next hover, at another word, is the only message the frame gets.
		move({ shift: true });
		await vi.waitFor(() => expect(received.at(-1)).toMatchObject({ type: 'point', offset: 2 }));
		expect(received).toHaveLength(1);
	});

	it('connects only once the background took the key, and never reads the stored settings (they hold the token)', async () => {
		registerAnswer = false;
		const { load } = await opened();
		expect(await load()).toBeNull();
		expect(registered).toHaveLength(1);
		expect(settingsRead).toBe(false);
	});
});

describe('inRects and randomKey', () => {
	it('inRects is inclusive at the top left and exclusive at the bottom right', () => {
		const rects = [{ x: 10, y: 10, w: 10, h: 10 }];
		expect(inRects(rects, 10, 10)).toBe(true);
		expect(inRects(rects, 19.9, 19.9)).toBe(true);
		expect(inRects(rects, 20, 15)).toBe(false);
		expect(inRects([], 0, 0)).toBe(false);
	});
	it('randomKey is hex of the given length, different each time', () => {
		expect(randomKey()).toMatch(/^[0-9a-f]{32}$/);
		expect(randomKey(4)).toMatch(/^[0-9a-f]{8}$/);
		expect(randomKey()).not.toBe(randomKey());
	});
});
