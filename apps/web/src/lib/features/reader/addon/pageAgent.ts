// The add-on's content script (#58): hover with the trigger key held, cut the hovered sentence (pageText.ts) and
// hand it to the frame (frame.ts) over a private MessagePort. The frame is one transparent full-viewport iframe in a
// closed shadow root; it takes pointer events only while the pointer is over one of its popups, so the page stays
// usable while a popup is open. The page highlights the shown word with the CSS Custom Highlight API (no change to
// the page's DOM beyond the host element and one style rule).

import { caretUnderPoint } from '../dom';
import { HOVER_DEBOUNCE_MS } from '../lookup';
import type { AddonBrowser } from './browserApi';
import { cutSentence, pageRuns, rangeOf, type PageCut, type PageRuns } from './pageText';
import { CONNECT, frameMessage, parsePageMessage, type FrameMessage, type Rect } from './protocol';
import { UNCONFIGURED, lookupsActive, triggerHeld, type PageSettings } from './settings';
import { parsePageSettingsMessage } from './workerProtocol';

const HIGHLIGHT = 'qinqin-addon-lookup';

/** inRects: whether a viewport point is inside one of the rectangles. */
export function inRects(rects: readonly Rect[], x: number, y: number): boolean {
	return rects.some((r) => x >= r.x && x < r.x + r.w && y >= r.y && y < r.y + r.h);
}

/** randomKey: the frame's URL key (hex). */
export function randomKey(bytes = 16): string {
	const a = new Uint8Array(bytes);
	crypto.getRandomValues(a);
	return [...a].map((b) => b.toString(16).padStart(2, '0')).join('');
}

/** The caret before the character under a viewport point (dom.ts caretUnderPoint; tests give their own). */
export type CaretAt = (x: number, y: number) => { node: Node; offset: number } | null;

interface Hovered {
	page: PageRuns;
	cut: PageCut;
}

/** The add-on's content script (#58): cuts the hovered sentence and hands it to the popup frame over a private port. */
export class PageAgent {
	#browser: AddonBrowser;
	#win: Window;
	#settings: PageSettings;
	#iframe: HTMLIFrameElement | null = null;
	#port: MessagePort | null = null;
	#rects: Rect[] = [];
	#timer: ReturnType<typeof setTimeout> | undefined;
	#pointing = false;
	#hovered: Hovered | null = null;
	#open = false;
	#host: HTMLElement | null = null;
	/**
	 * The last message sent before the frame's port is connected. Only it still matters: a newer `point`, `noWord` or
	 * `close` supersedes the one before, so the frame gets one message when it connects, however long that takes (or
	 * none, if it never does).
	 */
	#pending: FrameMessage | null = null;
	#caretAt: CaretAt;

	constructor(browser: AddonBrowser, win: Window, settings: PageSettings, caretAt: CaretAt = caretUnderPoint) {
		this.#browser = browser;
		this.#win = win;
		this.#settings = settings;
		this.#caretAt = caretAt;
	}

	/**
	 * Whether the add-on looks up: set up (a server, a token and a workspace) and switched on in the toolbar panel
	 * (#372). The background says; the page never sees the token.
	 */
	get active(): boolean {
		return lookupsActive(this.#settings);
	}

	/** start listens on the page; returns the stop. */
	start(): () => void {
		const win = this.#win;
		const onMove = (e: PointerEvent): void => this.#move(e);
		const onKey = (e: KeyboardEvent): void => {
			if (e.key === 'Escape' && this.#open) this.#send({ type: 'close' });
		};
		const onDown = (e: PointerEvent): void => {
			if (this.#open && !inRects(this.#rects, e.clientX, e.clientY)) this.#send({ type: 'close' });
		};
		const onScroll = (): void => {
			if (this.#open) this.#send({ type: 'close' });
		};
		const onHide = (): void => {
			if (win.document.visibilityState === 'hidden' && this.#open) this.#send({ type: 'close' });
		};
		win.addEventListener('pointermove', onMove, { capture: true, passive: true });
		win.addEventListener('keydown', onKey, true);
		win.addEventListener('pointerdown', onDown, true);
		win.addEventListener('scroll', onScroll, { capture: true, passive: true });
		win.document.addEventListener('visibilitychange', onHide);
		const stopSettings = this.#browser.onPageSettingsChange((message) => {
			const settings = parsePageSettingsMessage(message);
			if (settings === null) return;
			this.#settings = settings;
			// Switched off (or no longer set up): nothing stays open or waits to look up.
			if (!this.active) {
				clearTimeout(this.#timer);
				this.#pointing = false;
				if (this.#open) this.#send({ type: 'close' });
			}
		});
		return () => {
			clearTimeout(this.#timer);
			win.removeEventListener('pointermove', onMove, { capture: true });
			win.removeEventListener('keydown', onKey, true);
			win.removeEventListener('pointerdown', onDown, true);
			win.removeEventListener('scroll', onScroll, { capture: true });
			win.document.removeEventListener('visibilitychange', onHide);
			stopSettings();
			this.#port?.close();
			this.#host?.remove();
			this.#highlight(null);
		};
	}

	#move(e: PointerEvent): void {
		// Only the person's own pointer looks up (#424): an event the page dispatched would let any site choose
		// text to send to the learner's server and where the popup opens.
		if (!e.isTrusted || e.pointerType !== 'mouse' || !this.active) return;
		// Over a popup the frame takes the pointer (nested lookups, buttons); elsewhere the page keeps it.
		if (this.#open && inRects(this.#rects, e.clientX, e.clientY)) {
			clearTimeout(this.#timer);
			this.#capture(true);
			return;
		}
		if (!triggerHeld(this.#settings.trigger, e)) {
			clearTimeout(this.#timer);
			if (this.#pointing) this.#noWord();
			return;
		}
		const { clientX: x, clientY: y } = e;
		clearTimeout(this.#timer);
		this.#timer = setTimeout(() => this.#probe(x, y), HOVER_DEBOUNCE_MS);
	}

	#probe(x: number, y: number): void {
		const caret = this.#caretAt(x, y);
		const node = caret?.node;
		if (!caret || !(node instanceof Text) || this.#inOwnHost(node)) return this.#noWord();
		const page = pageRuns(node);
		const index = page?.nodes.indexOf(node) ?? -1;
		const cut = page && index >= 0 ? cutSentence(page.runs, index, caret.offset) : null;
		if (!page || !cut) return this.#noWord();
		const at = cut.start + cut.offset;
		const char = rangeOf(page, at, at + 1);
		if (!char) return this.#noWord();
		const r = char.getBoundingClientRect();
		this.#hovered = { page, cut };
		this.#pointing = true;
		this.#send({
			type: 'point',
			sentence: cut.sentence,
			offset: cut.offset,
			anchor: { x: r.left, y: r.top, w: r.width, h: r.height }
		});
	}

	#noWord(): void {
		this.#pointing = false;
		// Before the frame connects, the word that was pointed at no longer matters: nothing is left to send.
		if (this.#port === null) this.#pending = null;
		else this.#send({ type: 'noWord' });
	}

	#inOwnHost(node: Node): boolean {
		return this.#host !== null && this.#host.contains(node);
	}

	#send(m: FrameMessage): void {
		this.#ensureFrame();
		if (this.#port === null) this.#pending = m;
		else this.#port.postMessage(frameMessage(m));
	}

	#capture(on: boolean): void {
		if (this.#iframe) this.#iframe.style.pointerEvents = on ? 'auto' : 'none';
	}

	#ensureFrame(): void {
		if (this.#iframe !== null) return;
		const doc = this.#win.document;
		const key = randomKey();
		const host = doc.createElement('qinqin-addon');
		host.style.cssText = 'all: initial; position: fixed; inset: 0; width: 0; height: 0; z-index: 2147483647;';
		const root = host.attachShadow({ mode: 'closed' });
		const iframe = doc.createElement('iframe');
		iframe.src = `${this.#browser.url('frame.html')}#${key}`;
		iframe.setAttribute('allowtransparency', 'true');
		iframe.setAttribute('aria-hidden', 'false');
		iframe.style.cssText =
			'position: fixed; inset: 0; width: 100vw; height: 100vh; border: 0; margin: 0; padding: 0; background: transparent; color-scheme: light dark; pointer-events: none; z-index: 2147483647;';
		root.appendChild(iframe);
		doc.documentElement.appendChild(host);
		this.#host = host;
		this.#iframe = iframe;
		// Not URL.origin: the URL standard gives a non-special scheme (chrome-extension:, moz-extension:) an opaque
		// origin, which some engines follow.
		const base = new URL(this.#browser.url(''));
		const target = `${base.protocol}//${base.host}`;
		// Every load (the frame reloads when the settings change) is a new frame: no popup is open in it yet. The key
		// is registered with the background first; the frame starts only once it has claimed it there.
		iframe.addEventListener('load', () => {
			this.#port?.close();
			this.#port = null;
			this.#reset();
			// A background that cannot be reached (the add-on was updated under this page) is a refusal too.
			void this.#browser
				.registerFrame(key)
				.catch(() => false)
				.then((registered) => {
					if (!registered || this.#iframe !== iframe) return;
					const channel = new MessageChannel();
					channel.port1.onmessage = (e) => this.#receive(e.data);
					iframe.contentWindow?.postMessage({ qinqin: 1, type: CONNECT, key }, target, [channel.port2]);
					this.#port = channel.port1;
					const pending = this.#pending;
					this.#pending = null;
					if (pending !== null) this.#port.postMessage(frameMessage(pending));
				});
		});
		this.#ensureHighlightStyle();
	}

	/** No popup open: the page takes every pointer event again and nothing is highlighted. */
	#reset(): void {
		this.#open = false;
		this.#rects = [];
		this.#capture(false);
		this.#highlight(null);
	}

	#ensureHighlightStyle(): void {
		const doc = this.#win.document;
		if (doc.getElementById(HIGHLIGHT)) return;
		const style = doc.createElement('style');
		style.id = HIGHLIGHT;
		style.textContent = `::highlight(${HIGHLIGHT}) { background-color: rgba(255, 196, 0, 0.35); }`;
		(doc.head ?? doc.documentElement).appendChild(style);
	}

	#highlight(range: Range | null): void {
		const css = (this.#win as unknown as { CSS?: { highlights?: Map<string, unknown> } }).CSS;
		const Highlight = (this.#win as unknown as { Highlight?: new (...r: Range[]) => unknown }).Highlight;
		if (!css?.highlights || !Highlight) return;
		if (range === null) css.highlights.delete(HIGHLIGHT);
		else css.highlights.set(HIGHLIGHT, new Highlight(range));
	}

	#receive(data: unknown): void {
		const m = parsePageMessage(data);
		if (m === null) return;
		switch (m.type) {
			case 'shown': {
				this.#open = true;
				const hovered = this.#hovered;
				this.#highlight(
					hovered ? rangeOf(hovered.page, hovered.cut.start + m.start, hovered.cut.start + m.end) : null
				);
				return;
			}
			case 'popups':
				this.#rects = m.rects;
				if (m.rects.length === 0) this.#capture(false);
				return;
			case 'left':
				this.#capture(false);
				return;
			case 'closed':
				this.#reset();
				return;
			case 'ready':
				return;
		}
	}
}

/** startPage runs the content script: asks the background for the page's part of the settings and starts the agent. */
export async function startPage(browser: AddonBrowser, win: Window): Promise<void> {
	const settings = parsePageSettingsMessage(await browser.pageSettings().catch(() => null)) ?? { ...UNCONFIGURED };
	const agent = new PageAgent(browser, win, settings);
	agent.start();
}
