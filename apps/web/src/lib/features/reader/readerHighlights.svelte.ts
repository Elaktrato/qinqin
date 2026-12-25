// The book reader's highlights (#418, from BookView): the list, which ones are drawn on the open chapter, the
// last colour, the notices, the editor (opened from the text or the panel, focus after it closes, a refused or
// retried add), highlighting a selection from the popup's bar or with `h`, and jumping to a highlight. Built by
// BookReader at the place its effects had in BookView (the load, the live line, the notice reset, the editor
// reset, the `h` key).
import { t } from '#lib/i18n/index.ts';
import { tick, untrack } from 'svelte';
import { addHighlight, deleteHighlight, listHighlights, updateHighlight, type NewHighlight } from '#lib/api/library.ts';
import { HighlightList } from './highlightList.svelte';
import { visibleHighlights, type Highlight, type HighlightColor } from './highlights';
import {
	clampNotice,
	overlapNotice,
	addFailure,
	neighbourAfter,
	tooLongNotice,
	highlightKey,
	highlightKeyBusy,
	loadLastColor,
	actionSpan,
	planHighlight,
	saveLastColor,
	type HighlightActions,
	type ParagraphSpan
} from './highlightUi';
import { snippetAt } from './bookmarks';
import { paragraphElement } from './dom';
import { paragraphString } from './paragraphText';
import { inPopup } from './popupPointer.svelte';
import { formatPosition } from './position';
import { browserStorage } from './prefs';
import type { BookReader } from './bookReader.svelte';

// Focus an element that is not a tab stop (a paragraph, a highlight):
// focusable only until focus leaves it again.
export function focusQuietly(el: HTMLElement): void {
	if (!el.hasAttribute('tabindex')) {
		el.tabIndex = -1;
		el.addEventListener('blur', () => el.removeAttribute('tabindex'), { once: true });
	}
	el.focus({ preventScroll: true });
}

export interface EditorState {
	key: number;
	id: number;
	anchor: HTMLElement;
	/** Where focus goes back to, if it is still there. */
	returnTo: HTMLElement | null;
	/** Opened from the text or from the panel: decides where focus goes after a delete. */
	from: 'text' | 'panel';
	/** Where the highlight is (reading order), for focus after it is gone. */
	place: { chapter: number; paragraph: number; start: number };
	focusNote: boolean;
	notice: string;
	/** A note to start from (carried over from a failed add). */
	initialNote?: string;
	/** The add of a "Note" highlight, while it may still fail (then retried with the note). */
	body?: NewHighlight;
	failure: string;
}

/** The book reader's highlights: the list, what is drawn on the chapter, the editor and the notices (#418). */
export class ReaderHighlights {
	readonly #r: BookReader;
	readonly list = new HighlightList({
		list: listHighlights,
		add: addHighlight,
		update: updateHighlight,
		remove: deleteHighlight
	});
	readonly failed = $derived.by(() => this.list.loadError !== '' && !this.list.loading);

	// Drawn on the open chapter when their snapshot still matches its
	// displayed text; the others are listed as "text changed".
	readonly visible = $derived.by(() => {
		const content = this.#r.content;
		return content
			? visibleHighlights(this.list.items, content.n, (p) =>
					this.#r.paragraphs[p] ? paragraphString(this.#r.paragraphs[p]) : null
				)
			: { drawn: new Map<number, Highlight[]>(), changed: [] as Highlight[] };
	});
	readonly changedIds = $derived.by(() => new Set(this.visible.changed.map((h) => h.id)));

	lastColor = $state<HighlightColor>(loadLastColor(browserStorage()));

	// A short message about the last highlight attempt (shown in the
	// popup's bar) and what the polite live region says.
	notice = $state('');
	live = $state('');

	// Raw: replaced as a whole, never mutated (and `body` keeps its identity).
	editor = $state.raw<EditorState | null>(null);
	#editorKey = 0;
	// The open editor's note as typed (kept when its add fails).
	editorDraft = '';

	// Heard even while the rail is collapsed or the drawer closed.
	readonly alert = $derived.by(() => this.list.error || (this.failed ? this.list.loadError : ''));

	// The popup's action bar acts on the selection the popup was opened for,
	// or for a tapped word inside a highlight on that highlight.
	readonly actionTarget = (): ParagraphSpan | null =>
		actionSpan(this.#r.lookup.selectedSpan, this.#r.lookup.tapped, this.list.items, this.#r.content?.n ?? -1);
	readonly highlighter: HighlightActions;

	constructor(reader: BookReader) {
		this.#r = reader;
		const r = reader;
		// The getters below are the highlighter's own; these read the class's state.
		const lastColor = () => this.lastColor;
		const listReady = () => this.list.ready;
		const notice = () => this.notice;
		this.highlighter = {
			get color() {
				return lastColor();
			},
			get ready() {
				return listReady();
			},
			get notice() {
				return notice();
			},
			pick: (color) => this.highlightSelection(this.actionTarget(), color, false),
			note: () => void this.highlightSelection(this.actionTarget(), this.lastColor, true),
			readAloud: () => r.aloud.readSelectionAloud()
		};

		$effect(() => {
			const current = r.openBookId;
			untrack(() => void this.list.load(current));
		});
		$effect(() => {
			const said = this.list.announcement;
			if (said) this.live = said;
		});
		// A new selection popup starts without the last one's notice.
		$effect(() => {
			void r.lookup.stack.frames[0]?.id;
			untrack(() => (this.notice = ''));
		});
		// Another chapter or book: the editor's highlight is not on screen.
		$effect(() => {
			void r.content?.n;
			void r.openBookId;
			untrack(() => (this.editor = null));
		});
		// `h` highlights the current selection in the last colour.
		$effect(() => {
			const onKey = (e: KeyboardEvent): void => {
				const target = e.target instanceof HTMLElement ? e.target : null;
				const busy = highlightKeyBusy(target, document, inPopup(e.target));
				if (!highlightKey(e, { busy, matches: (ev) => r.shortcuts.matches('reader.highlight', ev, false) }))
					return;
				const span =
					r.lookup.currentSelection() ?? (r.lookup.info?.mode === 'selection' ? this.actionTarget() : null);
				if (!span) return;
				e.preventDefault();
				void this.highlightSelection(span, this.lastColor, false);
			};
			window.addEventListener('keydown', onKey);
			return () => window.removeEventListener('keydown', onKey);
		});
	}

	rememberColor = (color: HighlightColor): void => {
		this.lastColor = color;
		saveLastColor(browserStorage(), color);
	};

	tell = (message: string): void => {
		this.notice = message;
		if (message) this.live = message;
	};

	markOf = (hid: number): HTMLElement | null => {
		return this.#r.container?.querySelector<HTMLElement>(`mark[data-h="${hid}"]`) ?? null;
	};

	openEditor = async (
		hid: number,
		opts: {
			anchor?: HTMLElement | null;
			returnTo?: HTMLElement | null;
			from?: 'text' | 'panel';
			focusNote?: boolean;
			notice?: string;
			initialNote?: string;
			body?: NewHighlight;
		} = {}
	): Promise<void> => {
		await tick();
		const h = this.list.get(hid);
		if (!h) return;
		const mark = this.markOf(h.id) ?? this.markOf(hid);
		const container = this.#r.container;
		const anchor = opts.anchor ?? mark ?? (container && paragraphElement(container, h.paragraph));
		if (!anchor) return;
		this.editorDraft = '';
		this.editor = {
			key: ++this.#editorKey,
			id: hid,
			anchor,
			returnTo: opts.returnTo === undefined ? mark : opts.returnTo,
			from: opts.from ?? 'text',
			place: { chapter: h.chapter, paragraph: h.paragraph, start: h.start },
			focusNote: opts.focusNote ?? false,
			notice: opts.notice ?? '',
			initialNote: opts.initialNote,
			body: opts.body,
			failure: ''
		};
	};

	closeEditor = async (how: { deleted: boolean; refocus: boolean }): Promise<void> => {
		const closing = this.editor;
		this.editor = null;
		if (!closing || !how.refocus) return;
		// Let a delete reach the DOM first: the mark or the panel row that
		// opened the editor may be on its way out.
		await tick();
		if (!how.deleted && closing.returnTo?.isConnected) {
			focusQuietly(closing.returnTo);
			return;
		}
		if (closing.from === 'panel') {
			// The next highlight in the panel, else the previous, else the tab.
			const next = how.deleted ? neighbourAfter(this.list.items, closing.place) : this.list.get(closing.id);
			const row = next && document.getElementById(`hl-jump-${next.id}`);
			const target = row ?? document.getElementById('rail-tab-highlights');
			if (target && target.getClientRects().length > 0) {
				target.focus({ preventScroll: true });
				return;
			}
		}
		const container = this.#r.container;
		const paragraph =
			container && this.#r.content?.n === closing.place.chapter
				? paragraphElement(container, closing.place.paragraph)
				: null;
		if (paragraph) focusQuietly(paragraph);
	};

	// An add was refused. Overlapping a highlight known here: open it (the
	// note typed for the failed one comes along, not yet saved). Otherwise
	// say why; an editor waiting on this add keeps the note and can retry.
	addRefused = async (
		result: { ok: false; existingId?: number; available?: boolean },
		waitingKey: number | null,
		withNote: boolean
	): Promise<void> => {
		const failure = addFailure(result, this.list.error);
		const editor = this.editor;
		const waiting = editor && waitingKey !== null && editor.key === waitingKey ? editor : null;
		const draft = waiting ? this.editorDraft : '';
		if (failure.kind === 'existing') {
			this.tell(overlapNotice());
			this.#r.lookup.close();
			const existing = this.list.get(failure.id);
			const carried =
				draft.trim() && existing ? (existing.note ? `${existing.note}\n${draft}` : draft) : undefined;
			await this.openEditor(failure.id, { focusNote: withNote, notice: overlapNotice(), initialNote: carried });
			return;
		}
		// The store announces its own errors on the page; repeat it here too:
		// behind the phone sheet that page region is inert.
		this.tell(failure.text);
		if (waiting) this.editor = { ...waiting, failure: failure.text };
	};

	retryAdd = async (draft: string): Promise<void> => {
		const open = this.editor;
		if (!open?.body) return;
		const body: NewHighlight = { ...open.body, note: draft.trim() ? draft : undefined };
		this.editor = { ...open, body, failure: t('reader.book.tryingAgain') };
		const result = await this.list.add(body);
		if (this.editor?.key !== open.key) return;
		if (result.ok) {
			this.editor = null;
			await this.openEditor(result.highlight.id, { from: 'text' });
			return;
		}
		await this.addRefused(result, open.key, true);
	};

	/**
	 * highlightSelection highlights a selection in `color`; with `withNote`
	 * it also opens the editor on the note. A selection over an existing
	 * highlight recolours it when it is the same span, otherwise opens it.
	 * False when it refused (nothing selected, too long, the list not loaded) or the new highlight was not saved:
	 * the notice says why. A recolour counts as done at once (its result is told when it comes).
	 */
	highlightSelection = async (
		span: ParagraphSpan | null,
		color: HighlightColor,
		withNote: boolean
	): Promise<boolean> => {
		const content = this.#r.content;
		if (!content) return false;
		const highlights = this.list;
		if (!highlights.ready) {
			this.tell(this.failed ? highlights.loadError : t('reader.book.highlightsLoading'));
			return false;
		}
		const runs = span ? this.#r.paragraphs[span.p] : undefined;
		const plan = planHighlight(span, runs ? paragraphString(runs) : null, content.n, color, highlights.items);
		if (plan.kind === 'none') {
			this.tell(t('reader.book.selectFirst'));
			return false;
		}
		if (plan.kind === 'tooLong') {
			this.tell(tooLongNotice());
			return false;
		}
		// The new colour shows on the text, not under the selection.
		window.getSelection()?.removeAllRanges();
		if (plan.kind === 'existing') {
			if (plan.exact && !withNote) {
				this.rememberColor(color);
				this.tell(plan.clamped ? clampNotice() : '');
				void highlights.update(plan.highlight.id, { color }).then((ok) => {
					if (ok) this.tell(plan.clamped ? clampNotice() : t('reader.highlights.updated'));
					else this.tell(highlights.error);
				});
				return true;
			}
			this.tell(plan.exact ? '' : overlapNotice());
			this.#r.lookup.close();
			await this.openEditor(plan.highlight.id, {
				focusNote: withNote,
				notice: plan.exact ? '' : overlapNotice()
			});
			return true;
		}
		this.rememberColor(color);
		this.tell(plan.clamped ? clampNotice() : '');
		const body = plan.body;
		const adding = highlights.add(body);
		let waitingKey: number | null = null;
		if (withNote) {
			// The editor replaces the popup. The new highlight shows at once
			// (a temporary id until it is saved; the editor follows it).
			this.#r.lookup.close();
			const temp = highlights.items.find(
				(h) =>
					h.id < 0 && h.chapter === body.chapter && h.paragraph === body.paragraph && h.start === body.start
			);
			if (temp)
				await this.openEditor(temp.id, { focusNote: true, notice: plan.clamped ? clampNotice() : '', body });
			waitingKey = this.editor?.body === body ? this.editor.key : null;
		}
		const result = await adding;
		if (!result.ok) await this.addRefused(result, waitingKey, withNote);
		else if (!withNote)
			this.tell(plan.clamped ? clampNotice() : t('reader.highlights.added', { text: snippetAt(body.text, 30) }));
		return result.ok;
	};

	editFromText = (hid: number, mark: HTMLElement): void => {
		void this.openEditor(hid, { anchor: mark, returnTo: mark, from: 'text' });
	};

	editFromPanel = (h: Highlight, opener: HTMLElement): void => {
		const rail = this.#r.rail;
		if (rail.mode === 'sheet') {
			// The modal sheet makes the page inert: close it first, then edit
			// at the highlight in the text (focus returns there).
			rail.closeSheet();
			void this.openEditor(h.id, { from: 'text' });
			return;
		}
		void this.openEditor(h.id, { anchor: opener, returnTo: opener, from: 'panel' });
	};

	jumpToHighlight = (h: Highlight): void => {
		const r = this.#r;
		r.rail.closeSheet();
		r.focusMark = h.id;
		if (!r.jumpTo(formatPosition(h.chapter, h.paragraph))) {
			r.focusMark = null;
			this.list.error = t('reader.book.highlightMissing');
		}
	};
}
