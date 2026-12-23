// The book reader's display settings and writing direction (#418, from BookView): the display settings (per
// workspace through displayController; book ruby in this browser without one), the writing direction (#150,
// vertical.ts), keeping the paragraph in view when it turns, and the vertical column's wheel and page keys.
// Built by BookReader at the place its effects had in BookView.
import { tick, untrack } from 'svelte';
import { createDisplayController, type DisplayController } from './displayController';
import { DEFAULT_DISPLAY, defaultReadings } from './displaySettings';
import { apiErrorMessage } from './errors';
import { paragraphElement } from './dom';
import { saveFurigana, browserStorage } from './prefs';
import { parseWritingModes, writingModeOf, writingModePatch, type WritingMode } from './vertical';
import type { BookReader } from './bookReader.svelte';

/** The learner asked for less motion: scrolls jump instead of gliding. */
export function reducedMotion(): boolean {
	return typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches;
}

/** The book reader's display settings and writing direction (#150, #418). */
export class ReaderDisplay {
	readonly #r: BookReader;
	settings = $state(DEFAULT_DISPLAY);
	notice = $state('');
	#controller: DisplayController | null = null;

	// The book declares vertical text (every chapter of it carries the flag);
	// the learner's choice per book lives in the workspace's reader settings.
	readonly declaredVertical = $derived.by(() => this.#r.content?.data.vertical === true);
	// The choice just made, shown at once while it is saved (and kept when the save fails).
	chosenMode = $state<{ bookId: number; mode: WritingMode } | null>(null);
	readonly storedMode = $derived.by((): WritingMode | null => {
		const book = this.#r.book;
		if (!book) return null;
		if (this.chosenMode?.bookId === book.id) return this.chosenMode.mode;
		const wsId = this.#r.studyWorkspaceId;
		return wsId === null ? null : (parseWritingModes(this.#r.settingsOf(wsId))[String(book.id)] ?? null);
	});
	readonly writingMode = $derived.by(() =>
		writingModeOf(this.#r.book?.language ?? '', this.declaredVertical, this.storedMode)
	);
	readonly vertical = $derived.by(() => this.writingMode === 'vertical');

	// The column (the chapter's <article>) scrolls sideways in vertical text.
	column = $state<HTMLElement | null>(null);
	#shownVertical: boolean | null = null;

	constructor(reader: BookReader) {
		this.#r = reader;
		const r = reader;
		const session = r.session;

		$effect(() => {
			const wsId = r.studyWorkspaceId;
			untrack(() => {
				void this.#controller?.flush();
				this.#controller?.destroy();
				this.#controller = null;
				if (wsId === null) {
					this.settings = {
						...DEFAULT_DISPLAY,
						bookRuby: r.prefs.furigana,
						readings: defaultReadings(r.book?.language)
					};
					return;
				}
				this.#controller = createDisplayController({
					settings: () => r.settingsOf(wsId),
					localFurigana: () => r.prefs.furigana,
					language: () => r.settingsLanguageOf(wsId),
					save: (patch) => session.workspaces.setSettings(wsId, patch),
					onError: (err) => (this.notice = apiErrorMessage(err, 'display')),
					onChange: (next) => (this.settings = next)
				});
				this.settings = this.#controller.display;
			});
		});
		// Settings changed elsewhere (another tab, the server's copy of our own save).
		$effect(() => {
			void session.workspaces.list;
			void session.workspaces.current;
			untrack(() => this.#controller?.adopt());
		});
		// As onDestroy (Svelte compiles it to this effect): the last change is saved.
		$effect(
			() => () =>
				untrack(() => {
					void this.#controller?.flush();
					this.#controller?.destroy();
				})
		);

		// Turning the direction keeps the first paragraph in view in view.
		$effect(() => {
			const now = this.vertical;
			const ready = r.content !== null && r.container !== null;
			untrack(() => {
				if (!ready) return;
				const before = this.#shownVertical;
				this.#shownVertical = now;
				if (before === null || before === now) return;
				r.lookup.close();
				const p = r.topParagraph;
				if (p === null) return;
				void tick().then(() => {
					const container = r.container;
					const el = container && paragraphElement(container, p);
					el?.scrollIntoView({ block: 'start' });
				});
			});
		});

		// A vertical wheel turns the column's lines (towards later lines); Page
		// Down/Up, Space, Home and End move it a screen at a time while it (or a
		// paragraph in it, after a jump) has focus. Arrow keys scroll it natively.
		$effect(() => {
			const el = this.column;
			if (!el || !this.vertical) return;
			const onWheel = (e: WheelEvent): void => {
				if (e.ctrlKey || Math.abs(e.deltaY) <= Math.abs(e.deltaX)) return;
				const before = el.scrollLeft;
				const unit = e.deltaMode === 1 ? 40 : e.deltaMode === 2 ? el.clientWidth : 1;
				el.scrollBy({ left: -e.deltaY * unit, behavior: 'instant' });
				if (el.scrollLeft !== before) e.preventDefault();
			};
			const onKey = (e: KeyboardEvent): void => {
				const target = e.target instanceof HTMLElement ? e.target : null;
				if (e.defaultPrevented || e.altKey || e.ctrlKey || e.metaKey || !target) return;
				if (target !== el && !(target.matches('p[data-p]') && el.contains(target))) return;
				const page = Math.max(40, el.clientWidth * 0.9);
				const step =
					e.key === 'PageDown' || (e.key === ' ' && !e.shiftKey)
						? -page
						: e.key === 'PageUp' || (e.key === ' ' && e.shiftKey)
							? page
							: null;
				const behavior = reducedMotion() ? 'instant' : 'smooth';
				if (step !== null) el.scrollBy({ left: step, behavior });
				else if (e.key === 'Home') el.scrollTo({ left: 0, behavior });
				else if (e.key === 'End') el.scrollTo({ left: -el.scrollWidth, behavior });
				else return;
				e.preventDefault();
			};
			el.addEventListener('wheel', onWheel, { passive: false });
			el.addEventListener('keydown', onKey);
			return () => {
				el.removeEventListener('wheel', onWheel);
				el.removeEventListener('keydown', onKey);
			};
		});
	}

	change = (change: Partial<ReaderDisplay['settings']>): void => {
		this.notice = '';
		this.#controller?.change(change);
		if (!this.#controller) {
			// No workspace to hold the setting: remember book ruby in this browser.
			this.settings = { ...this.settings, ...change };
			if (change.bookRuby !== undefined) {
				this.#r.prefs.furigana = change.bookRuby;
				saveFurigana(browserStorage(), change.bookRuby);
			}
		}
	};

	changeWritingMode = (mode: WritingMode): void => {
		const r = this.#r;
		const current = r.book;
		if (!current) return;
		this.notice = '';
		this.chosenMode = { bookId: current.id, mode };
		const wsId = r.studyWorkspaceId;
		if (wsId === null) return;
		r.session.workspaces
			.setSettings(wsId, writingModePatch(current.id, mode, r.settingsOf(wsId)))
			.catch((err: unknown) => (this.notice = apiErrorMessage(err, 'display')));
	};
}
