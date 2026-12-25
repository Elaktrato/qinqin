// Hover, tap and selection lookup over the chapter text, shown as a stack of
// popups. One controller per reading view; listen() delegates the text
// container's pointer events here (no per-paragraph listeners), the popups
// delegate theirs to `popups` (PopupPointer), and attach() wires the
// document-level ones. This file is the DOM side: it turns pointers, taps
// and selections into text offsets. The timing (grace, aborts, stale
// results) lives in the DOM-free HoverLookup and NestedScan, what a tap is
// in tapGesture, and where the word scrolls to in keepAbove.
import { isImeKey } from '#lib/ui/ime.ts';
import { defaultMatcher } from '#lib/shortcuts/bindings.ts';
import { lookupAt } from '#lib/api/lookup.ts';
import type { LookupResult } from '#lib/api/types.ts';
import { DwellCounter } from '#lib/lookups/dwell.ts';
import {
	caretFromPoint,
	highlightSpan,
	paragraphElement,
	rangeContainsPoint,
	rangeForSpan,
	runPointAt,
	selectionSpan,
	type RunsOf
} from './dom';
import { apiErrorMessage } from './errors';
import type { ParagraphSpan } from './highlightUi';
import { HoverLookup, type HoverShown, type Span } from './hoverLookup';
import { scrollDeltaAbove, scrollParent } from './keepAbove';
import { HOVER_DEBOUNCE_MS, hoverable } from './lookup';
import { cachedLookup, type LookupFn } from './lookupCache';
import { lookupOrOffline, type OfflineLookup } from '#lib/offline/fallback.ts';
import { offsetFromRun, paragraphString, sliceCodePoints } from './paragraphText';
import { anchorOf, inPopup, onLookupBackdrop, PopupPointer } from './popupPointer.svelte';
import type { PopupHost } from './popupHost';
import { PopupStack } from './popupStack.svelte';
import { copyTextOf } from './copySelection';
import { lookupSelection, selectionSpanTarget, type PickedSelection, type SelectionAt } from './selectionLookup';
import { TAP_IGNORE, TAP_SETTLE_MS, TapTracker, tapProbes, touchClick, type PointerSample } from './tapGesture';

// The registry's `reader.close` (#306, a fixed key: Escape); a handled event is not ours.
const isCloseKey = defaultMatcher('reader.close');

const SELECTION_DEBOUNCE_MS = 250;
/** How long after a press on the selection bar a selection that went away keeps the bar (the press took it). */
const PICKED_PRESS_MS = 1000;
const HIGHLIGHT = 'reader-lookup';

/** What the whole open stack shares: how it was opened and its language. */

export interface StackInfo {
	/** Hover stacks close after the grace delay; selection stacks (a selection or a tap) are sticky. */
	mode: 'hover' | 'selection';
	/** The lookup language (zh, ja): what data-scan regions look up in. */
	lang: string;
	/** The lang attribute of CJK text, as the reader text uses (zh-Hans/zh-Hant). */
	textLang: string;
	/** Shown in the root popup (selection fallbacks). */
	note: string;
	/**
	 * The text of the paragraph the root popup was opened on: result
	 * offsets of the root popup are code points in it (the book sentence
	 * saved with a study card is cut from it).
	 */
	paragraph: string;
	/**
	 * Where the root popup's paragraph is in a library book (#280): the
	 * book, chapter and paragraph a saved sentence keeps as its source;
	 * null or absent outside a book (grammar lessons, conversations).
	 */
	source?: BookPlace | null;
	/**
	 * Whether the workspace's automatic sentence saving (`reader.saveSentences`) may run in this stack; absent is
	 * true. The browser add-on sets false: a page sentence leaves the page only when the learner acts (#58).
	 */
	autoSave?: boolean;
}

/** A paragraph of a library book. */
export interface BookPlace {
	bookId: number;
	chapter: number;
	paragraph: number;
	/** A line of a video text (#470): its time on the video in milliseconds, kept with a saved sentence. */
	time?: number;
}

export interface LookupOptions {
	container: () => HTMLElement | null;
	lang: () => string;
	/** The reader text's lang attribute (zh-Hans/zh-Hant select glyphs). */
	textLang: () => string;
	runsOf: RunsOf;
	/**
	 * A lookup for the lookup history (#72): a root hover popup that stayed
	 * open HOVER_DWELL_MS or was entered, or a selection or tap popup with
	 * results (both 'selection'); the entry is the popup's first result.
	 * Nested popups never count.
	 */
	onLookup?: (entryId: number, mode: 'hover' | 'selection') => void;
	/** The clock taps are timed with (ms); performance.now by default. */
	now?: () => number;
	/**
	 * A tap inside the text found no word (punctuation, Latin, digits, a
	 * gap): what it landed on, so the reader can open a highlight there.
	 */
	onTapNoWord?: (target: Element) => void;
	/** The book and chapter on screen (the reader); absent elsewhere: saved sentences then get no source (#280). */
	book?: () => { bookId: number; chapter: number } | null;
	/** The time on the video of paragraph p (#470: the video page's lines); absent elsewhere. */
	timeOf?: (p: number) => number | undefined;
	/**
	 * The kept dictionaries' match (#455: the session's offlineDictionaries.lookup), asked when the server cannot be
	 * reached; its results are marked offline and the popup says "Offline match". Absent: the server's error shows.
	 */
	offline?: OfflineLookup;
}

/** A word under a point: paragraph p, its text, and the code point there. */
interface WordPoint {
	p: number;
	text: string;
	offset: number;
}

/** The element under a viewport point (null where the browser cannot tell). */
function hitTest(x: number, y: number): Element | null {
	return typeof document.elementFromPoint === 'function' ? document.elementFromPoint(x, y) : null;
}

/** Whether an event target is on the selection bar. */
const inPicked = (t: EventTarget | null): boolean => t instanceof Element && t.closest('[data-picked-bar]') !== null;

function reducedMotion(): boolean {
	return typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches;
}

/** Hover, tap and selection lookups over the chapter text, shown as a stack of popups; one per reading view. */
export class LookupController implements PopupHost {
	readonly stack = new PopupStack();
	info = $state<StackInfo | null>(null);
	readonly popups: PopupPointer;

	#opts: LookupOptions;
	#lookup: LookupFn;
	#hover: HoverLookup;
	#hoverTimer: ReturnType<typeof setTimeout> | undefined;
	#pointer = { x: 0, y: 0, target: null as EventTarget | null };
	/** Primary button held anywhere in the document: a click or a drag. */
	#pointerDown = false;
	// Selection lookups: their own canceller, sequence and shown span.
	#selectionAbort: AbortController | null = null;
	#selectionSeq = 0;
	#selectionTimer: ReturnType<typeof setTimeout> | undefined;
	#selectionSpan: Span | null = null;
	#frame = 0;
	#dwell: DwellCounter;
	/** The paragraph of the current (or last) lookup's word, for focus after the phone sheet closes. */
	#word: HTMLElement | null = null;
	// Taps (touch and pen): the gesture, the settle timer, the last touch release.
	#tap = new TapTracker();
	#tapTimer: ReturnType<typeof setTimeout> | undefined;
	#lastTouchUp: number | null = null;
	/** The press went down on the phone sheet's backdrop: lifting it closes the sheet. */
	#onBackdrop = false;
	/** A touch press on the backdrop: the click it produces must not reach what was under the sheet. */
	#swallowClick = false;
	#now: () => number;
	/** The open sticky stack was opened by a tap (not a selection). */
	tapped = false;
	/** The last primary press was a finger or a pen: the selection it makes goes to the selection bar, not a lookup. */
	#touchSelecting = false;
	/** When the last press on the selection bar went down: a selection it cleared keeps the bar a moment. */
	#pickedPressAt = -Infinity;
	#downOnBar = false;
	/** A touch selection the selection bar acts on; null otherwise. */
	picked = $state.raw<PickedSelection | null>(null);
	/**
	 * The selection a selection popup was opened for, as the highlighter
	 * needs it (untrimmed, clamped to its first paragraph); null otherwise.
	 */
	selectedSpan: ParagraphSpan | null = null;

	constructor(opts: LookupOptions) {
		this.#opts = opts;
		this.#lookup = lookupOrOffline(cachedLookup(lookupAt), opts.offline);
		this.#now = opts.now ?? (() => performance.now());
		this.#dwell = new DwellCounter((entryId) => this.#opts.onLookup?.(entryId, 'hover'));
		this.#hover = new HoverLookup({
			lookup: this.#lookup,
			lang: opts.lang,
			show: (shown) => this.#showHover(shown),
			hide: () => {
				if (this.info?.mode === 'hover') this.close();
			}
		});
		this.popups = new PopupPointer({
			lookup: this.#lookup,
			stack: this.stack,
			// A hover lookup still debouncing is for a word passed on the way.
			entered: () => {
				clearTimeout(this.#hoverTimer);
				this.#hover.enterPopup();
				if (this.info?.mode === 'hover') this.#dwell.entered();
			},
			left: () => this.#hover.leavePopup()
		});
	}

	/** The lookup every popup of this controller runs: the server's (cached), else the kept dictionaries' (#455). */
	get find(): LookupFn {
		return this.#lookup;
	}

	/** Document-level listeners; returns the cleanup. */
	attach(): () => void {
		const onKey = (e: KeyboardEvent) => {
			// Escape that cancels an IME composition (or was handled) is not ours.
			if (this.info && !isImeKey(e) && isCloseKey(e)) {
				// Handled: the shell's back button reads this as "closed something" and does not also go back.
				e.preventDefault();
				this.closeTop();
			} else if (this.picked && !isImeKey(e) && isCloseKey(e)) {
				e.preventDefault();
				if (inPicked(document.activeElement)) this.wordParagraph()?.focus(); // not lost with the bar
				this.dismissPicked();
			}
			// A keyboard selection (Shift+arrow, Ctrl+A) opens a lookup; keys on the bar itself select nothing.
			const selects = e.shiftKey || ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'a');
			if (selects && !inPicked(e.target)) this.#touchSelecting = false;
			this.popups.key(e);
		};
		const onDown = (e: PointerEvent) => {
			// Tracked document-wide, so a drag that starts outside the text
			// and extends into it still counts as a drag in progress.
			if (e.button === 0) this.#pointerDown = true;
			clearTimeout(this.#tapTimer);
			const sample = this.#sample(e);
			this.#tap.down(sample);
			const onBar = inPicked(e.target);
			this.#downOnBar = onBar;
			if (onBar) this.#pickedPressAt = sample.at;
			else if (this.picked && (window.getSelection()?.isCollapsed ?? true)) this.dismissPicked(false);
			if (sample.primary && !onBar) this.#touchSelecting = sample.type === 'touch' || sample.type === 'pen';
			// The phone sheet is modal: a press beside it lands on its backdrop.
			// The sheet stays (modal) until the finger lifts, so the release
			// reaches us; the browser's click after it is swallowed, since by
			// then the sheet is gone and the click would land on the page.
			this.#onBackdrop = this.info !== null && onLookupBackdrop(e.target);
			this.#swallowClick = this.#onBackdrop && (sample.type === 'touch' || sample.type === 'pen');
			// A tap on no word closes the lookup here; a tap on a word opens the next.
			if (this.info && !this.#onBackdrop && !inPopup(e.target)) this.close();
		};
		const onMove = (e: PointerEvent) => this.#tap.move(this.#sample(e));
		const release = () => {
			if (!this.#pointerDown) return;
			this.#pointerDown = false;
			this.#scheduleSelection(30);
		};
		const onUp = (e: PointerEvent) => {
			const sample = this.#sample(e);
			if (sample.type === 'touch' || sample.type === 'pen') this.#lastTouchUp = sample.at;
			// The selection may go only after the release (Android): the bar's moment counts from here too.
			if (inPicked(e.target)) this.#pickedPressAt = sample.at;
			const point = this.#tap.up(sample);
			const behind = this.#onBackdrop;
			this.#onBackdrop = false;
			if (behind) this.close();
			if (point) {
				const target = e.target;
				clearTimeout(this.#tapTimer);
				// A tap on the backdrop is for the word behind it: hit-test the
				// point once the sheet is gone.
				this.#tapTimer = setTimeout(
					() => void this.#resolveTap(point.x, point.y, behind ? hitTest(point.x, point.y) : target),
					TAP_SETTLE_MS
				);
			}
			release();
		};
		const onCancel = () => {
			// The browser took the gesture over (a pan, a zoom): no tap.
			this.#tap.cancel();
			if (this.#onBackdrop) this.close();
			this.#onBackdrop = false;
			release();
		};
		const onClick = (e: MouseEvent) => {
			if (!this.#swallowClick) return;
			this.#swallowClick = false;
			if (!this.fromTouch(e)) return;
			e.preventDefault();
			e.stopPropagation();
		};
		const onSelection = () => {
			if (!this.#pointerDown) this.#scheduleSelection(SELECTION_DEBOUNCE_MS);
		};
		const onScroll = (e: Event) => {
			// A finger that scrolled the page did not tap, nor does one that stops a fling.
			this.#tap.scrolled(this.#now());
			// A popup scrolling its own long entry list moves nothing.
			if (!this.info || inPopup(e.target)) return;
			if (this.info.mode === 'hover') this.close();
			else if (!this.#frame) this.#frame = requestAnimationFrame(() => this.#reanchor());
		};
		window.addEventListener('keydown', onKey);
		window.addEventListener('keyup', this.popups.key);
		window.addEventListener('blur', this.popups.blur);
		window.addEventListener('pointerdown', onDown, true);
		window.addEventListener('pointermove', onMove, { passive: true });
		window.addEventListener('pointerup', onUp);
		window.addEventListener('pointercancel', onCancel);
		window.addEventListener('click', onClick, true);
		window.addEventListener('scroll', onScroll, { capture: true, passive: true });
		document.addEventListener('selectionchange', onSelection);
		return () => {
			window.removeEventListener('keydown', onKey);
			window.removeEventListener('keyup', this.popups.key);
			window.removeEventListener('blur', this.popups.blur);
			window.removeEventListener('pointerdown', onDown, true);
			window.removeEventListener('pointermove', onMove);
			window.removeEventListener('pointerup', onUp);
			window.removeEventListener('pointercancel', onCancel);
			window.removeEventListener('click', onClick, true);
			window.removeEventListener('scroll', onScroll, { capture: true });
			document.removeEventListener('selectionchange', onSelection);
			this.close();
		};
	}

	/**
	 * listen wires the text container's pointer events to this controller
	 * (hover) and sets touch-action: manipulation on it, so a tap is not held
	 * back for a double-tap zoom; returns the cleanup, which gives the
	 * element's touch-action back.
	 */
	listen(el: HTMLElement): () => void {
		const options = { passive: true };
		el.addEventListener('pointermove', this.pointermove, options);
		el.addEventListener('pointerleave', this.pointerleave, options);
		el.addEventListener('pointerdown', this.pointerdown, options);
		const touchAction = el.style.touchAction;
		el.style.touchAction = 'manipulation';
		return () => {
			el.removeEventListener('pointermove', this.pointermove);
			el.removeEventListener('pointerleave', this.pointerleave);
			el.removeEventListener('pointerdown', this.pointerdown);
			el.style.touchAction = touchAction;
		};
	}

	/**
	 * fromTouch tells a click that a touch or pen tap produced (the tap has
	 * opened its lookup already), so a click handler on the text can leave it
	 * alone; a mouse click is never one.
	 */
	fromTouch(e: MouseEvent): boolean {
		return touchClick(
			{ pointerType: (e as Partial<PointerEvent>).pointerType, detail: e.detail, at: this.#now() },
			this.#lastTouchUp
		);
	}

	// --- container events (delegated) ---

	pointermove = (e: PointerEvent): void => {
		// Hover is a mouse enhancement; touch and pen select instead.
		if (e.pointerType !== 'mouse') return;
		if (this.#pointerDown && e.buttons === 0) {
			// The button was released outside the window: the drag is over.
			this.#pointerDown = false;
			this.#scheduleSelection(30);
		}
		if (this.#pointerDown || e.buttons !== 0) return;
		if (this.info?.mode === 'selection') return;
		this.#pointer = { x: e.clientX, y: e.clientY, target: e.target };
		clearTimeout(this.#hoverTimer);
		this.#hoverTimer = setTimeout(() => this.#resolveHover(), HOVER_DEBOUNCE_MS);
	};

	pointerleave = (e: PointerEvent): void => {
		if (e.pointerType !== 'mouse') return;
		clearTimeout(this.#hoverTimer);
		// Possibly on the way into the popup: the grace delay decides.
		this.#hover.noWord();
	};

	pointerdown = (e: PointerEvent): void => {
		if (e.button !== 0) return;
		clearTimeout(this.#hoverTimer);
		this.#hover.close();
	};

	// --- closing ---

	/** Closes every popup and cancels everything in flight. */
	close(): void {
		clearTimeout(this.#hoverTimer);
		clearTimeout(this.#tapTimer);
		this.#hover.close();
		this.#dwell.closed();
		this.popups.cancel();
		this.#selectionSeq++;
		this.#selectionAbort?.abort();
		this.#selectionAbort = null;
		this.#selectionSpan = null;
		this.selectedSpan = null;
		this.picked = null;
		clearTimeout(this.#selectionTimer);
		cancelAnimationFrame(this.#frame);
		this.#frame = 0;
		this.#highlight(null);
		this.stack.closeAll();
		this.info = null;
		this.tapped = false;
	}

	/**
	 * hold pins a hover stack while a menu inside a popup is open (no grace
	 * hide, no replacement by another word); release with hold(false).
	 */
	hold(on: boolean): void {
		this.#hover.hold(on);
	}

	/** Escape: the top popup only; the last one closes everything. */
	closeTop(): void {
		if (this.stack.frames.length <= 1) return this.close();
		this.stack.closeTop();
		this.popups.prune();
	}

	/**
	 * The phone sheet shows the root frame only (a mouse cannot nest there):
	 * drop every frame opened from it, so narrowing a window leaves nothing
	 * outside the now modal sheet.
	 */
	closeNested(): void {
		const root = this.stack.frames[0];
		if (!root) return;
		this.stack.closeAbove(root.id);
		this.popups.prune();
	}

	/** A popup's close button: that popup and the ones opened from it. */
	closeFrame(id: number): void {
		const index = this.stack.frames.findIndex((f) => f.id === id);
		if (index < 0) return;
		if (index === 0) return this.close();
		this.stack.closeAbove(this.stack.frames[index - 1].id);
		this.popups.prune();
	}

	// --- hover ---

	#resolveHover(): void {
		const { x, y, target } = this.#pointer;
		const at = this.#wordAt(x, y, target);
		if (!at) return this.#hover.noWord();
		this.#hover.point(at.p, at.text, at.offset);
	}

	/**
	 * wordAt finds the lookable character under a point of the text: the
	 * word finding of hover and tap alike, so the two always agree. Null
	 * over a gap between lines or paragraphs, outside the text, or on
	 * whitespace, punctuation and digits (and Latin letters in Chinese and Japanese). A tap (`tap`) may
	 * land in the gap between lines: it also tries points up to TAP_SLACK_PX
	 * above and below (tapProbes) and takes the first character it meets;
	 * hover stays exact.
	 */
	#wordAt(x: number, y: number, target: EventTarget | null, tap = false): WordPoint | null {
		const container = this.#opts.container();
		// Only text counts: for hover the gaps between lines and paragraphs do not.
		if (!container || !(target instanceof Element) || !container.contains(target)) return null;
		if (!target.closest(tap ? '[data-p]' : '[data-r]')) return null;
		for (const probe of tap ? tapProbes(x, y) : [{ x, y }]) {
			const at = this.#charAt(container, probe.x, probe.y);
			if (at) return hoverable(sliceCodePoints(at.text, at.offset, at.offset + 1), this.#opts.lang()) ? at : null;
		}
		return null;
	}

	/** The character whose box holds the point, whatever it is; null over no character. */
	#charAt(container: HTMLElement, x: number, y: number): WordPoint | null {
		const caret = caretFromPoint(x, y);
		const point = caret && runPointAt(caret.node, caret.offset, 'start');
		const runs = point && this.#opts.runsOf(point.p);
		if (!point || !runs) return null;
		const text = paragraphString(runs);
		let offset = offsetFromRun(runs, point.r, point.utf16);
		if (!point.inRt) {
			// The caret is the boundary NEAREST the pointer: over the right
			// half of a character it is after it. Use the character whose box
			// actually holds the pointer.
			const under = [offset, offset - 1].find((o) => {
				const range = o >= 0 && rangeForSpan(container, point.p, runs, o, o + 1);
				return range && rangeContainsPoint(range, x, y);
			});
			if (under === undefined) return null;
			offset = under;
		}
		return { p: point.p, text, offset };
	}

	#sample(e: PointerEvent): PointerSample {
		return {
			id: e.pointerId,
			type: e.pointerType,
			x: e.clientX,
			y: e.clientY,
			at: this.#now(),
			primary: e.isPrimary,
			button: e.button
		};
	}

	// --- tap ---

	/**
	 * A tap (touch or pen) at x, y: the word under it opens a sticky lookup
	 * the way a selection does, on the span of its first (longest) result.
	 * A tap on a control, or one that left a selection (a long press), is
	 * not ours; a tap on no word leaves the lookup closed (pointerdown
	 * closed it).
	 */
	async #resolveTap(x: number, y: number, target: EventTarget | null): Promise<void> {
		const container = this.#opts.container();
		if (!container || !(target instanceof Element) || !container.contains(target) || target.closest(TAP_IGNORE))
			return;
		const selection = typeof window === 'undefined' ? null : window.getSelection();
		if (selection && selection.rangeCount > 0 && !selection.isCollapsed) return;
		const at = this.#wordAt(x, y, target, true);
		this.close();
		if (!at) return this.#opts.onTapNoWord?.(target);
		await this.#openSticky(container, at);
	}

	/**
	 * openAt opens the sticky lookup of the word at code point `offset` of paragraph `p`, as a tap on it does: for a
	 * page that shows its words as buttons (the photo lookup, #467), on a click or a key. A paragraph or an offset
	 * that is not there opens nothing.
	 */
	async openAt(p: number, offset: number): Promise<void> {
		const container = this.#opts.container();
		const runs = this.#opts.runsOf(p);
		if (!container || !runs) return;
		const text = paragraphString(runs);
		if (!Number.isInteger(offset) || offset < 0 || offset >= Array.from(text).length) return;
		this.close();
		await this.#openSticky(container, { p, text, offset });
	}

	/** The sticky lookup of a tap or openAt: the word's results, highlighted and anchored at the word. */
	async #openSticky(container: HTMLElement, at: WordPoint): Promise<void> {
		const abort = new AbortController();
		this.#selectionAbort = abort;
		const seq = this.#selectionSeq;
		const lang = this.#opts.lang();
		let results: LookupResult[] = [];
		let error = '';
		try {
			results = await this.#lookup(lang, at.text, at.offset, undefined, abort.signal);
		} catch (err) {
			error = apiErrorMessage(err, 'lookup');
		}
		if (abort.signal.aborted || seq !== this.#selectionSeq) return;
		const first = results[0];
		const span = first
			? { p: at.p, start: first.start, end: first.end }
			: { p: at.p, start: at.offset, end: at.offset + 1 };
		const range = this.#rangeOf(span);
		if (!range) return;
		this.#highlight(range);
		this.#word = paragraphElement(container, span.p);
		this.#selectionSpan = span;
		this.selectedSpan = { ...span, clamped: false };
		const id = this.stack.open({
			anchor: anchorOf(range.getBoundingClientRect()),
			text: first?.matched ?? sliceCodePoints(at.text, at.offset, at.offset + 1),
			offset: at.offset,
			results,
			error: error || undefined
		});
		if (id === null) return;
		this.tapped = true;
		this.info = {
			mode: 'selection',
			lang,
			textLang: this.#opts.textLang(),
			note: '',
			paragraph: at.text,
			source: this.#placeOf(at.p)
		};
		if (first) this.#opts.onLookup?.(first.entryId, 'selection');
	}

	/**
	 * keepWordAbove scrolls the text so the word of the sticky lookup ends
	 * above `sheetTop` (the phone sheet's top edge, viewport px) with a small
	 * margin. The phone sheet calls it when it opens and when it grows; a
	 * word in view already does not move. Never for a hover lookup, which a
	 * scroll closes.
	 */
	keepWordAbove(sheetTop: number): void {
		// The selection bar's selection likewise stays above the bar.
		const span = this.info?.mode === 'selection' ? this.#selectionSpan : (this.picked?.span ?? null);
		const range = span && this.#rangeOf(span);
		if (!range) return;
		const scroller = this.#word?.isConnected ? scrollParent(this.#word) : null;
		const top = scroller ? scroller.getBoundingClientRect().top : 0;
		const delta = scrollDeltaAbove(range.getBoundingClientRect(), { top, bottom: sheetTop });
		if (Math.abs(delta) < 1) return;
		(scroller ?? window).scrollBy({ top: delta, behavior: reducedMotion() ? 'instant' : 'smooth' });
	}

	#showHover(shown: HoverShown): void {
		// A sticky selection stack, or the selection bar, is never replaced by a hover result.
		if (this.info?.mode === 'selection' || this.picked) return;
		const range = this.#rangeOf(shown.span);
		if (!range) return this.#hover.close();
		this.#highlight(range);
		const container = this.#opts.container();
		this.#word = container ? paragraphElement(container, shown.span.p) : null;
		this.popups.cancel();
		this.stack.open({
			anchor: anchorOf(range.getBoundingClientRect()),
			text: shown.text,
			offset: shown.offset,
			results: shown.results,
			error: shown.error || undefined
		});
		const runs = this.#opts.runsOf(shown.span.p);
		this.info = {
			mode: 'hover',
			lang: this.#opts.lang(),
			textLang: this.#opts.textLang(),
			note: '',
			paragraph: runs ? paragraphString(runs) : '',
			source: this.#placeOf(shown.span.p)
		};
		this.#dwell.shown(shown.results[0]?.entryId ?? null);
	}

	// --- selection ---

	#scheduleSelection(delay: number): void {
		clearTimeout(this.#selectionTimer);
		this.#selectionTimer = setTimeout(() => void this.#resolveSelection(), delay);
	}

	async #resolveSelection(): Promise<void> {
		const container = this.#opts.container();
		const selection = typeof window === 'undefined' ? null : window.getSelection();
		if (!container || !selection || selection.rangeCount === 0 || selection.isCollapsed) {
			// The selection is gone (a tap elsewhere, the phone's own Copy): so is the bar.
			const tookIt = this.#downOnBar && this.#now() - this.#pickedPressAt <= PICKED_PRESS_MS;
			if (this.picked && !tookIt) this.dismissPicked(false);
			return;
		}
		const found = selectionSpan(container, selection.getRangeAt(0), this.#opts.runsOf);
		const runs = found && this.#opts.runsOf(found.p);
		const text = runs ? paragraphString(runs) : '';
		const target = found && runs ? selectionSpanTarget(text, found.start, found.end) : null;
		// Nothing to look up selected (outside the text, only punctuation): the bar's old selection is gone too.
		if (!found || !target) return void (this.picked && this.dismissPicked(false));
		const span = { p: found.p, start: target.start, end: target.end };
		const forHighlight = highlightSpan(container, selection.getRangeAt(0), this.#opts.runsOf);
		const shown = this.#selectionSpan;
		if (
			this.info?.mode === 'selection' &&
			shown &&
			shown.p === span.p &&
			shown.start === span.start &&
			shown.end === span.end
		) {
			// Same lookup; the selection may have grown past the paragraph.
			this.selectedSpan = forHighlight;
			return;
		}
		if (this.#touchSelecting) {
			// A finger selects to copy as often as to look up: the page stays selected, the bar offers both.
			if (this.info) this.close();
			this.#word = paragraphElement(container, span.p);
			this.selectedSpan = forHighlight;
			this.picked = { span, target, paragraph: text, copy: copyTextOf(selection.getRangeAt(0)) };
			return;
		}
		await this.#openSelection(container, { span, target, paragraph: text }, forHighlight);
	}

	/** The selection bar's Look up: the lookup a mouse selection opens. */
	lookUpPicked = async (): Promise<void> => {
		const picked = this.picked;
		const container = this.#opts.container();
		if (!picked || !container) return;
		if (!this.#rangeOf(picked.span)) return this.dismissPicked(false); // the text changed under it
		await this.#openSelection(container, picked, this.selectedSpan);
	};

	/** Closes the selection bar; with `deselect` (Escape) the page's selection goes too. */
	dismissPicked(deselect = true): void {
		this.picked = null;
		this.selectedSpan = null;
		if (deselect && typeof window !== 'undefined') window.getSelection()?.removeAllRanges();
	}

	async #openSelection(container: HTMLElement, at: SelectionAt, forHighlight: ParagraphSpan | null): Promise<void> {
		const { span, target, paragraph: text } = at;
		const range = this.#rangeOf(span);
		if (!range) return;
		this.close();
		this.#word = paragraphElement(container, span.p);
		const abort = new AbortController();
		this.#selectionAbort = abort;
		const seq = this.#selectionSeq;
		this.#selectionSpan = span;
		this.selectedSpan = forHighlight;
		const lang = this.#opts.lang();
		const id = this.stack.open({
			anchor: anchorOf(range.getBoundingClientRect()),
			text: target.text,
			offset: target.start,
			results: null
		});
		if (id === null) return;
		this.info = {
			mode: 'selection',
			lang,
			textLang: this.#opts.textLang(),
			note: '',
			paragraph: text,
			source: this.#placeOf(span.p)
		};
		try {
			const found = await lookupSelection(lang, text, target, this.#lookup, abort.signal);
			if (seq !== this.#selectionSeq || !this.info) return;
			this.stack.update(id, { results: found.results });
			this.info = { ...this.info, note: found.note };
			const first = found.results[0];
			if (first) this.#opts.onLookup?.(first.entryId, 'selection');
		} catch (err) {
			if (abort.signal.aborted || seq !== this.#selectionSeq) return;
			this.stack.update(id, { results: [], error: apiErrorMessage(err, 'lookup') });
		}
	}

	/**
	 * wordParagraph is the <p> the current (or last) lookup was opened on:
	 * the phone sheet returns focus there, because the page text itself is
	 * not a tab stop. Null once the chapter was re-rendered under it.
	 */
	wordParagraph(): HTMLElement | null {
		return this.#word?.isConnected ? this.#word : null;
	}

	/**
	 * currentSelection maps the page's selection right now (for the `h`
	 * key) to the highlighter's span; null when nothing in the chapter text
	 * is selected.
	 */
	currentSelection(): ParagraphSpan | null {
		const container = this.#opts.container();
		const selection = typeof window === 'undefined' ? null : window.getSelection();
		if (!container || !selection || selection.rangeCount === 0 || selection.isCollapsed) return null;
		return highlightSpan(container, selection.getRangeAt(0), this.#opts.runsOf);
	}

	// --- shared ---

	#placeOf(p: number): BookPlace | null {
		const book = this.#opts.book?.();
		if (!book) return null;
		const time = this.#opts.timeOf?.(p);
		return time === undefined ? { ...book, paragraph: p } : { ...book, paragraph: p, time };
	}

	#rangeOf(span: Span): Range | null {
		const container = this.#opts.container();
		const runs = this.#opts.runsOf(span.p);
		return container && runs ? rangeForSpan(container, span.p, runs, span.start, span.end) : null;
	}

	// The page scrolled under a sticky selection stack: the root follows its
	// text; popups opened from it would no longer sit on their words.
	#reanchor(): void {
		this.#frame = 0;
		const root = this.stack.frames[0];
		const range = this.#selectionSpan && this.#rangeOf(this.#selectionSpan);
		if (!root || !range) return;
		this.stack.closeAbove(root.id);
		this.popups.prune();
		this.stack.update(root.id, { anchor: anchorOf(range.getBoundingClientRect()) });
	}

	// Marks the looked-up word without touching the DOM, where supported.
	#highlight(range: Range | null): void {
		if (typeof CSS === 'undefined' || !('highlights' in CSS)) return;
		if (range) CSS.highlights.set(HIGHLIGHT, new Highlight(range));
		else CSS.highlights.delete(HIGHLIGHT);
	}
}
