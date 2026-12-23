// The popup host of the add-on's frame (#58): the reader's hover rules over the page's hovered sentence. The content
// script resolves the pointer to a sentence and an offset (pageText.ts) and posts `point` / `noWord` / `close`
// (protocol.ts); this feeds them to the reader's DOM-free HoverLookup (grace hide, aborts, stale answers), opens the
// reader's PopupStack at the character's rectangle and lets the reader's PopupPointer run nested lookups inside the
// popups. It tells the page which span is shown (the page highlights it), where the popups are (the iframe takes
// pointer events only over them) and when the pointer left them or the stack closed.

import { hoverable } from '../lookup';
import { sliceCodePoints } from '../paragraphText';
import { HoverLookup, type HoverShown } from '../hoverLookup';
import type { LookupFn } from '../lookupCache';
import type { PopupHost } from '../popupHost';
import { PopupPointer } from '../popupPointer.svelte';
import { PopupStack } from '../popupStack.svelte';
import type { StackInfo } from '../useLookup.svelte';
import type { FrameMessage, PageMessage, Rect } from './protocol';

export interface FrameHostDeps {
	lookup: LookupFn;
	/** The lookup language (the workspace's). */
	lang: () => string;
	/** The lang attribute of the study text. */
	textLang: () => string;
	post: (message: PageMessage) => void;
}

const sameRects = (a: readonly Rect[], b: readonly Rect[]): boolean =>
	a.length === b.length && a.every((r, i) => r.x === b[i].x && r.y === b[i].y && r.w === b[i].w && r.h === b[i].h);

/**
 * The add-on frame's popup host (#58): runs the reader's hover rules and popup stack over the page's hovered
 * sentence.
 */
export class FrameHost implements PopupHost {
	readonly stack = new PopupStack();
	info = $state<StackInfo | null>(null);
	/** The page pointed at text at least once (#595): the frame then starts reading what its popups need. */
	pointed = $state(false);
	readonly popups: PopupPointer;

	#deps: FrameHostDeps;
	#hover: HoverLookup;
	/** The sentence of the last point and its number: a different sentence is another "paragraph" for HoverLookup. */
	#sentence = '';
	#p = 0;
	#anchor: Rect = { x: 0, y: 0, w: 0, h: 0 };
	#rects: Rect[] = [];

	constructor(deps: FrameHostDeps) {
		this.#deps = deps;
		this.#hover = new HoverLookup({
			lookup: deps.lookup,
			lang: deps.lang,
			show: (shown) => this.#show(shown),
			hide: () => this.close()
		});
		this.popups = new PopupPointer({
			lookup: deps.lookup,
			stack: this.stack,
			entered: () => this.#hover.enterPopup(),
			left: () => {
				this.#hover.leavePopup();
				deps.post({ type: 'left' });
			}
		});
	}

	/** receive handles a message from the page. */
	receive(message: FrameMessage): void {
		switch (message.type) {
			case 'point':
				this.pointed = true;
				// The page sends any letter; Latin text is no word in a Chinese or Japanese workspace.
				if (
					!hoverable(sliceCodePoints(message.sentence, message.offset, message.offset + 1), this.#deps.lang())
				) {
					this.#hover.noWord();
					return;
				}
				if (message.sentence !== this.#sentence) {
					this.#sentence = message.sentence;
					this.#p++;
				}
				this.#anchor = message.anchor;
				this.#hover.point(this.#p, message.sentence, message.offset);
				return;
			case 'noWord':
				this.#hover.noWord();
				return;
			case 'close':
				this.close();
				return;
		}
	}

	#show(shown: HoverShown): void {
		this.popups.cancel();
		this.stack.open({
			anchor: { ...this.#anchor },
			text: shown.text,
			offset: shown.offset,
			results: shown.results,
			error: shown.error || undefined
		});
		this.info = {
			mode: 'hover',
			lang: this.#deps.lang(),
			textLang: this.#deps.textLang(),
			note: '',
			paragraph: this.#sentence,
			// A web page is no library book: a saved sentence keeps no source (#280).
			source: null,
			// A page sentence leaves only when the learner acts: never the automatic saving (docs/contracts/addon).
			autoSave: false
		};
		this.#deps.post({ type: 'shown', start: shown.span.start, end: shown.span.end });
	}

	/** close ends the stack and tells the page. */
	close(): void {
		const open = this.info !== null || this.stack.frames.length > 0;
		this.#hover.close();
		this.popups.cancel();
		this.stack.closeAll();
		this.info = null;
		if (open) this.#deps.post({ type: 'closed' });
	}

	hold(on: boolean): void {
		this.#hover.hold(on);
	}

	closeFrame(id: number): void {
		const index = this.stack.frames.findIndex((f) => f.id === id);
		if (index < 0) return;
		if (index === 0) return this.close();
		this.stack.closeAbove(this.stack.frames[index - 1].id);
		this.popups.prune();
	}

	/** Escape: the top popup goes (the root one closes the stack). */
	closeTop(): void {
		if (this.stack.frames.length <= 1) return this.close();
		this.stack.closeTop();
		this.popups.prune();
	}

	/** reportRects tells the page where the popups are, when that changed. */
	reportRects(rects: Rect[]): void {
		if (sameRects(rects, this.#rects)) return;
		this.#rects = rects.map((r) => ({ ...r }));
		this.#deps.post({ type: 'popups', rects: this.#rects });
	}
}
