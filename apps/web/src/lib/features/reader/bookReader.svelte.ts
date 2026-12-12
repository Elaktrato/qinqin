// The book reader's state and data (#418, from BookView): the book and chapter loads, the script variant, the
// known index, the readings source, the lookup popups, the saved-sentence mark, the restore and position saving,
// bookmarks, chapter titles and the paragraph in view, with the reader's keys. One per reading view, built during
// BookView's init. Its parts (the rail, the display and writing direction, highlights, the Words panel, read
// aloud, reading time) are built in the constructor at the place their effects had in BookView, so every effect
// is created, and runs, in the old order. BookView keeps the context reads, `$props.id()` and the markup.
import { t } from '#lib/i18n/index.ts';
import { studyLang } from '#lib/i18n/lang.ts';
import { tick, untrack } from 'svelte';
import { goto } from '$app/navigation';
import type { Book, Chapter } from '#lib/api/types.ts';
import type { AppContext } from '#lib/context/app.svelte.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import { useShortcutScope, type ShortcutStore } from '#lib/shortcuts/store.svelte.ts';
import { profileOf, hasReadings } from '#lib/languages/profiles.ts';
import { segmentWithReadings } from '#lib/api/segment.ts';
import { scheduleIndex } from '../flashcards/decks/deckStats';
import { onStudyChange, loadStudyHistory } from '#lib/studycore/data.ts';
import { activeWeights } from '#lib/studycore/readModel.ts';
import { contextForData } from '#lib/studycore/currentContext.ts';
import { EMPTY_KNOWN_INDEX, knownIndex, type KnownIndex } from '#lib/studycore/known.ts';
import type { Deck } from '#lib/studycore/types.ts';
import { recordLookup } from '#lib/lookups/sink.ts';
import {
	addBookmark,
	deleteBookmark,
	getBook,
	getChapter,
	listBookmarks,
	renameBookmark,
	setPosition
} from '#lib/api/library.ts';
import { workspaceForBook } from './readingWorkspace';
import { ReadingsController } from './readings.svelte';
import { createReveal, revealKey } from './reveal';
import { wordCountsSupported } from './wordsPanel';
import { createLatestLoad, type LatestLoad } from './latestLoad';
import { highlightKeyBusy, highlightMark } from './highlightUi';
import { topParagraph as firstInView } from './visibility';
import { BookmarkList, bookmarkKey, inWidget, isTextEntry } from './bookmarkList.svelte';
import { bookmarkedParagraphs, snippetAt, type Bookmark } from './bookmarks';
import { paragraphElement, rangeForSpan } from './dom';
import { apiErrorMessage } from './errors';
import { displayRuns, paragraphString } from './paragraphText';
import { inPopup } from './popupPointer.svelte';
import { chapterTitle, formatPosition, type Position } from './position';
import { jumpPlan, restoreDecision, restorePlan } from './restore';
import { PositionSaver } from './positionSaver';
import { browserStorage, loadPrefs, saveVariant } from './prefs';
import { bookHref, safeHttpUrl, type SourcePlace } from './route';
import { LookupController } from './useLookup.svelte';
import { prepareVariant, type Variant } from './variants';
import { ReaderRailState } from './readerRail.svelte';
import { ReaderDisplay } from './readerDisplay.svelte';
import { ReaderHighlights, focusQuietly } from './readerHighlights.svelte';
import { ReaderWords } from './readerWords.svelte';
import { ReaderAloud } from './readerAloud.svelte';
import { trackReadingTime } from './readingTime.svelte';

const SAVE_DELAY_MS = 1000;
// The word to mark once its paragraph is scrolled to; the mark is a CSS
// highlight, gone when the chapter changes or another word is looked up.
const SOURCE_HIGHLIGHT = 'reader-source';

export interface BookReaderOptions {
	session: Session;
	app: AppContext;
	/** The app's shortcut store; the reader scope is entered here, where BookView entered it. */
	shortcuts: ShortcutStore;
	/** The route's props, read through getters (a new object on every navigation). */
	id: () => number;
	chapter: () => number;
	at: () => SourcePlace | null;
}

export class BookReader {
	readonly session: Session;
	readonly app: AppContext;
	readonly shortcuts: ShortcutStore;
	readonly #props: Pick<BookReaderOptions, 'id' | 'chapter' | 'at'>;

	book = $state<Book | null>(null);
	bookError = $state('');
	content = $state<{ n: number; data: Chapter } | null>(null);
	chapterError = $state('');
	container = $state<HTMLElement | null>(null);
	prefs = $state(loadPrefs(browserStorage()));

	// The chosen script applies once its converter has loaded; until then
	// (or if loading fails) the text stays as it is.
	readonly wantedVariant = $derived.by<Variant>(() =>
		profileOf(this.book?.language ?? '').variants ? this.prefs.variant : 'original'
	);
	variant = $state<Variant>('original');
	variantError = $state('');
	readonly paragraphs = $derived.by(() =>
		this.content ? this.content.data.paragraphs.map((p) => displayRuns(p, this.variant)) : []
	);
	readonly hasRuby = $derived.by(() => this.content?.data.paragraphs.some((p) => p.some((run) => run.ruby)) ?? false);
	// zh-Hans/zh-Hant pick the right glyph forms in fonts covering both.
	readonly textLang = $derived.by(() => studyLang(this.book?.language, { variant: this.variant }) ?? '');
	readonly chapterCount = $derived.by(() => this.book?.chapterCount ?? 0);
	readonly sourceUrl = $derived.by(() => safeHttpUrl(this.book?.sourceUrl ?? ''));
	// Words looked up in the book are added to study in the book's workspace.
	readonly studyWorkspaceId = $derived.by(() =>
		this.book ? workspaceForBook(this.book, this.session.workspaces.list, this.session.workspaces.current) : null
	);

	readonly rail: ReaderRailState;
	readonly display: ReaderDisplay;

	showAll = $state(false);
	readonly reveal = createReveal({ onAll: (v) => (this.showAll = v) });

	// The known index (studycore/known.ts: cards, scores and manual marks) is only
	// needed to hide readings (smart): one replay of the workspace's review
	// log per open, again after study writes.
	index = $state.raw<KnownIndex>(EMPTY_KNOWN_INDEX);
	// Smart readings, word states and the Words panel need it (zh and ja only).
	readonly wantsIndex = $derived.by(
		() =>
			wordCountsSupported(this.book?.language ?? '') &&
			(this.display.settings.readings === 'smart' ||
				this.display.settings.highlightWords ||
				this.rail.wordsPanelOpen)
	);
	studyDecks = $state.raw<Deck[]>([]);
	// Whose index `index` is, and whether it is loaded: the Words panel waits for it.
	#indexWs: number | null = null;
	indexState = $state<'loading' | 'ready' | 'error'>('loading');
	#indexLoad: LatestLoad | null = null;

	readonly readings = new ReadingsController((text, signal) =>
		segmentWithReadings(this.book?.language ?? '', text, signal)
	);
	// One match source for readings, word states and coverage.
	// Primitives, so a display change that keeps both does not restart a load.
	readonly wantReadings = $derived.by(() => this.display.settings.readings !== 'never');
	readonly wantWords = $derived.by(() => this.display.settings.highlightWords || this.rail.wordsPanelOpen);
	readonly wantsMatches = $derived.by(() => this.wantReadings || this.wantWords);
	readonly wantOf = (): { readings: boolean; words: boolean } => ({
		readings: this.wantReadings,
		words: this.wantWords
	});

	readonly lookup = new LookupController({
		container: () => this.container,
		lang: () => this.book?.language ?? '',
		textLang: () => this.textLang,
		runsOf: (p) => this.paragraphs[p],
		// The lookup history (#72), in the book's workspace like "+".
		onLookup: (entryId) =>
			recordLookup(this.session.lookups.recorder, this.studyWorkspaceId, {
				entryId,
				source: 'reader',
				bookId: this.book?.id
			}),
		// A tap on a highlighted character that is no word (punctuation, Latin) edits the highlight.
		onTapNoWord: (target) => {
			const hit = highlightMark(target);
			if (hit) this.marks.editFromText(hit.id, hit.el);
		},
		// A sentence saved from a popup keeps the book, chapter and place (#280).
		book: () =>
			this.book && this.content && this.content.n === this.chapter
				? { bookId: this.book.id, chapter: this.content.n }
				: null,
		// Offline (#455): the kept dictionaries answer, for the person signed in; the popup says "Offline match".
		offline: (lang, text, offset, kinds) =>
			this.session.offlineDictionaries.lookup(lang, text, offset, kinds, this.session.user)
	});

	// --- loading ---

	#bookSeq = 0;
	#chapterSeq = 0;
	// The props are getters on the page's parsed route, a new object on
	// every navigation: read through a derived number, the book (and its
	// bookmarks) reload only when the book changes, not on every chapter
	// change (which also left position tracking off after the first one).
	readonly openBookId = $derived.by(() => this.#props.id());

	// --- reading position ---

	// The restore rule lives in restore.ts. It is applied once per opened
	// book; chapter navigation inside the book never restores again, and a
	// restore that cannot happen (the reader went elsewhere, the chapter
	// failed, the jump failed) is dropped rather than blocking reading.
	#restoredBook = 0;
	restoreTo = $state<Position | null>(null);
	// Set with restoreTo by a bookmark jump (not by the automatic restore).
	#focusAfterRestore = false;
	/** A highlight jump: the highlight to focus once there. */
	focusMark: number | null = null;
	// Positions are saved only once the restore settled, so opening a book
	// never overwrites the saved place with the top of chapter 0.
	tracking = $state(false);
	readonly #saver = new PositionSaver(setPosition, SAVE_DELAY_MS);

	// --- a saved sentence's link (#280): ?at=paragraph:start-end ---
	#sourceMark: SourcePlace | null = null;

	// --- bookmarks ---

	readonly bookmarks = new BookmarkList({
		list: listBookmarks,
		add: addBookmark,
		rename: renameBookmark,
		remove: deleteBookmark
	});
	// Chapter titles seen in this visit, for the panel (the book itself
	// only knows how many chapters it has).
	chapterTitles = $state<Record<number, string>>({});
	// The bookmark spot is the reading position: the first paragraph in
	// view. Watched on its own (also before the restore settled) so the
	// position saving above stays exactly as it was.
	topParagraph = $state<number | null>(null);

	readonly here = $derived.by(() =>
		this.content &&
		this.content.n === this.chapter &&
		this.topParagraph !== null &&
		this.topParagraph < this.paragraphs.length
			? { chapter: this.content.n, paragraph: this.topParagraph }
			: null
	);
	readonly herePosition = $derived.by(() =>
		this.here ? formatPosition(this.here.chapter, this.here.paragraph) : null
	);
	readonly hereBookmark = $derived.by(() => (this.herePosition ? this.bookmarks.at(this.herePosition) : null));
	readonly canToggle = $derived.by(
		() => this.herePosition !== null && this.bookmarks.ready && !this.bookmarks.saving
	);
	// A failed load leaves the button live: pressing it (or `b`) retries.
	readonly bookmarksFailed = $derived.by(() => this.bookmarks.loadError !== '' && !this.bookmarks.loading);
	readonly marked = $derived.by(() =>
		this.content ? bookmarkedParagraphs(this.bookmarks.items, this.content.n) : new Set<number>()
	);

	readonly marks: ReaderHighlights;
	readonly words: ReaderWords;
	readonly aloud: ReaderAloud;

	// Display holds the readings, ruby and font settings: books of a language
	// with readings (its profile), or any book with ruby of its own.
	readonly hasDisplay = $derived.by(() => hasReadings(this.book?.language ?? '') || this.hasRuby);
	readonly railTabs = $derived.by(() => [
		{ id: 'contents' as const, label: t('reader.rail.contents'), icon: 'contents' as const },
		{
			id: 'bookmarks' as const,
			label: t('reader.bookmarks.title'),
			icon: 'bookmark' as const,
			alert: this.bookmarksFailed || this.bookmarks.error !== ''
		},
		{
			id: 'highlights' as const,
			label: t('reader.highlights.title'),
			icon: 'highlight' as const,
			alert: this.marks.failed || this.marks.list.error !== ''
		},
		{ id: 'words' as const, label: t('reader.words.title'), icon: 'words' as const },
		...(this.hasDisplay
			? [{ id: 'display' as const, label: t('reader.rail.display'), icon: 'display' as const }]
			: [])
	]);
	// A stored tab the book does not have (Display on a plain-text book) shows Contents.
	readonly activeTab = $derived.by(() =>
		this.railTabs.some((tab) => tab.id === this.rail.railState.tab) ? this.rail.railState.tab : 'contents'
	);
	readonly railAlert = $derived.by(() => this.railTabs.some((tab) => tab.alert));
	readonly contentsTitles = $derived.by(() =>
		Array.from({ length: this.chapterCount }, (_, n) => this.chapterTitles[n])
	);
	// Heard even while the rail is collapsed or the drawer closed (a `b`
	// press that failed, a list that could not load).
	readonly bookmarkAlert = $derived.by(
		() => this.bookmarks.error || (this.bookmarksFailed ? this.bookmarks.loadError : '')
	);

	constructor(opts: BookReaderOptions) {
		this.session = opts.session;
		this.app = opts.app;
		this.shortcuts = opts.shortcuts;
		this.#props = { id: opts.id, chapter: opts.chapter, at: opts.at };
		const session = this.session;

		$effect(() => saveVariant(browserStorage(), this.prefs.variant));
		$effect(() => {
			const wanted = this.wantedVariant;
			this.variantError = '';
			prepareVariant(wanted).then(
				() => {
					if (wanted === this.wantedVariant) this.variant = wanted;
				},
				() => {
					if (wanted === this.wantedVariant) this.variantError = t('reader.book.converterFailed');
				}
			);
		});

		// --- side rail ---
		this.rail = new ReaderRailState();

		// --- display settings, generated readings (per workspace) and the writing direction (#150) ---
		this.display = new ReaderDisplay(this);

		$effect(() => {
			const wsId = this.studyWorkspaceId;
			if (!this.wantsIndex || wsId === null) return;
			untrack(() => {
				if (this.#indexWs !== wsId) {
					// Another workspace: nothing of the previous one's cards may count here.
					this.#indexWs = wsId;
					this.index = EMPTY_KNOWN_INDEX;
					this.studyDecks = [];
					this.indexState = 'loading';
				}
			});
			const loader = createLatestLoad(
				async () => {
					const data = await loadStudyHistory(session.study, wsId);
					const schedules = scheduleIndex(
						data.cards,
						data.reviews,
						activeWeights(data),
						contextForData(session.zone, data, wsId).clock
					);
					return {
						index: knownIndex(data.cards, (cardId) => schedules.get(cardId) ?? null, data.known),
						decks: data.decks
					};
				},
				(v) => {
					this.index = v.index;
					this.studyDecks = v.decks;
					this.indexState = 'ready';
				},
				() => {
					// Without the index nothing counts as known: every reading stays shown,
					// and the Words panel says it could not load the cards.
					if (this.indexState !== 'ready') this.indexState = 'error';
				}
			);
			this.#indexLoad = loader;
			void loader.reload();
			const off = onStudyChange(session.study, (changed) => {
				if (changed === wsId) void loader.reload();
			});
			return () => {
				loader.dispose();
				if (this.#indexLoad === loader) this.#indexLoad = null;
				off();
			};
		});

		$effect(() => {
			if (!this.wantsMatches || !this.book || !this.content || this.content.n !== this.chapter) {
				untrack(() => this.readings.stop());
				return;
			}
			const runs = this.paragraphs;
			const key = `${this.id}:${this.content.n}:${this.variant}`;
			untrack(
				() =>
					void this.readings.run({
						key,
						lang: this.book!.language,
						runs,
						start: this.topParagraph ?? 0,
						display: this.display.settings,
						index: this.index,
						want: this.wantOf()
					})
			);
		});
		$effect(() => {
			const next = this.display.settings;
			const idx = this.index;
			const w = this.wantOf();
			untrack(() => this.readings.update(next, idx, w));
		});
		// As onDestroy (Svelte compiles it to this effect).
		$effect(() => () => untrack(() => this.readings.stop()));

		// The reader's keys come from the shortcut registry (#306, scope reader): the learner's own keys.
		useShortcutScope('reader', this.shortcuts);

		// `R` shows or hides every concealed reading (smart mode, outside fields).
		$effect(() => {
			const onKey = (e: KeyboardEvent): void => {
				if (this.display.settings.readings !== 'smart') return;
				const target = e.target instanceof HTMLElement ? e.target : null;
				const busy = highlightKeyBusy(target, document, inPopup(e.target));
				if (!revealKey(e, { busy, matches: (ev) => this.shortcuts.matches('reader.reveal', ev, false) }))
					return;
				e.preventDefault();
				this.reveal.toggleAll();
			};
			window.addEventListener('keydown', onKey);
			return () => window.removeEventListener('keydown', onKey);
		});

		$effect(() => this.lookup.attach());
		// One read of the history for the popup's "looked up N times" hint.
		$effect(() => {
			const ws = this.studyWorkspaceId;
			if (ws !== null) void session.lookups.recorder.load(ws).catch(() => undefined);
		});
		// The text under a popup is re-rendered (chapter, script or furigana
		// change): drop the popup rather than leave it pointing at nothing.
		$effect(() => {
			void this.paragraphs;
			void this.display.settings.bookRuby;
			this.lookup.close();
		});

		$effect(() => void this.loadBook(this.openBookId));
		$effect(() => void this.loadChapter(this.id, this.chapter));

		$effect(() => {
			void this.content;
			untrack(() => this.markSource(null));
		});
		$effect(() => {
			if (this.lookup.info !== null) untrack(() => this.markSource(null));
		});
		// As onDestroy (Svelte compiles it to this effect).
		$effect(() => () => untrack(() => this.markSource(null)));

		$effect(() => {
			const target = this.restoreTo;
			if (!target) return;
			const decision = restoreDecision({
				target,
				urlChapter: this.chapter,
				loadedChapter: this.content?.n ?? null,
				loadFailed: this.chapterError !== ''
			});
			if (decision === 'wait') return;
			this.restoreTo = null;
			const focus = this.#focusAfterRestore;
			const mark = this.focusMark;
			const word = this.#sourceMark;
			this.#focusAfterRestore = false;
			this.focusMark = null;
			this.#sourceMark = null;
			if (decision === 'skip') {
				this.tracking = true;
				return;
			}
			void tick().then(() => {
				const container = this.container;
				const el = container && paragraphElement(container, target.paragraph);
				el?.scrollIntoView({ block: 'start' });
				// A bookmark jump moves keyboard focus to the paragraph, so the
				// next Tab continues from the text rather than the panel above.
				// A highlight jump focuses the highlight itself (Enter edits it).
				const markEl = mark !== null && el ? el.querySelector<HTMLElement>(`mark[data-h="${mark}"]`) : null;
				if (el && focus) focusQuietly(markEl ?? el);
				if (word) this.markSource(word);
				this.tracking = true;
			});
		});

		// Leaving the reading view saves a still-pending position at once, and
		// invalidates a book load still in flight so its restore jump (goto)
		// cannot pull the reader back into the book. (As onMount with a cleanup.)
		$effect(() =>
			untrack(() => () => {
				this.#bookSeq++;
				this.#saver.flush();
			})
		);

		// The first paragraph in view is the position. The <p> elements are
		// keyed by index, so script and furigana toggles keep them observed.
		$effect(() => {
			const el = this.container;
			const n = this.content?.n;
			const bookId = this.book?.id;
			if (!this.tracking || !el || n === undefined || bookId === undefined) return;
			const visible = new Set<number>();
			const observer = new IntersectionObserver((records) => {
				const top = firstInView(visible, records);
				if (top !== null) this.#saver.schedule(bookId, formatPosition(n, top));
			});
			for (const p of el.querySelectorAll('[data-p]')) observer.observe(p);
			return () => observer.disconnect();
		});

		$effect(() => {
			const current = this.openBookId;
			untrack(() => void this.bookmarks.load(current));
		});
		$effect(() => {
			void this.openBookId;
			this.chapterTitles = {};
		});
		$effect(() => {
			const loaded = this.content;
			if (loaded) untrack(() => (this.chapterTitles = { ...this.chapterTitles, [loaded.n]: loaded.data.title }));
		});
		$effect(() => {
			const el = this.container;
			const n = this.content?.n;
			this.topParagraph = null;
			if (!el || n === undefined) return;
			const visible = new Set<number>();
			const observer = new IntersectionObserver((records) => {
				const top = firstInView(visible, records);
				if (top !== null) this.topParagraph = top;
			});
			for (const p of el.querySelectorAll('[data-p]')) observer.observe(p);
			return () => observer.disconnect();
		});

		$effect(() => {
			const onKey = (e: KeyboardEvent): void => {
				const popupOpen = this.lookup.info !== null || inPopup(e.target);
				const target = e.target instanceof HTMLElement ? e.target : null;
				// A focused or open listbox, menu or dialog owns the keys too.
				const busy = isTextEntry(target) || inWidget(target, document);
				if (
					!bookmarkKey(e, {
						typing: busy,
						popupOpen,
						matches: (ev) => this.shortcuts.matches('reader.bookmark', ev, false)
					})
				)
					return;
				e.preventDefault();
				this.toggleBookmark();
			};
			window.addEventListener('keydown', onKey);
			return () => window.removeEventListener('keydown', onKey);
		});

		// --- highlights ---
		this.marks = new ReaderHighlights(this);

		// --- words panel: coverage and unknown words (#68) ---
		this.words = new ReaderWords(this);

		// --- read aloud (#232) ---
		this.aloud = new ReaderAloud(this);

		// --- reading time ---
		trackReadingTime(session, () => this.book);
	}

	/** The open book's id (the route's prop). */
	get id(): number {
		return this.#props.id();
	}

	/** The chapter in the URL (the route's prop). */
	get chapter(): number {
		return this.#props.chapter();
	}

	settingsOf = (wsId: number) => this.session.workspaces.list.find((w) => w.id === wsId)?.settings ?? null;

	retryIndex = (): void => {
		this.indexState = 'loading';
		void this.#indexLoad?.reload();
	};

	// A bulk write notifies once per pushed chunk: reload the index once, after it.
	batched = <R>(run: () => Promise<R>): Promise<R> => {
		return this.#indexLoad ? this.#indexLoad.batch(run) : run();
	};

	/** retryReadings runs the readings of the open chapter again (the "Try again" of a failed load). */
	retryReadings = (key: string): void => {
		untrack(
			() =>
				void this.readings.run({
					key,
					lang: this.book?.language ?? '',
					runs: this.paragraphs,
					start: this.topParagraph ?? 0,
					display: this.display.settings,
					index: this.index,
					want: this.wantOf()
				})
		);
	};

	loadBook = async (bookId: number): Promise<void> => {
		const seq = ++this.#bookSeq;
		this.#saver.flush();
		this.tracking = false;
		this.book = null;
		this.bookError = '';
		try {
			const loaded = await getBook(bookId);
			if (seq !== this.#bookSeq) return;
			this.book = loaded;
			this.planRestore(loaded);
		} catch (err) {
			if (seq === this.#bookSeq) this.bookError = apiErrorMessage(err, 'book');
		}
	};

	loadChapter = async (bookId: number, n: number): Promise<void> => {
		const seq = ++this.#chapterSeq;
		this.content = null;
		this.chapterError = '';
		try {
			const data = await getChapter(bookId, n);
			if (seq === this.#chapterSeq) this.content = { n, data };
		} catch (err) {
			if (seq === this.#chapterSeq) this.chapterError = apiErrorMessage(err, 'chapter');
		}
	};

	markSource = (place: SourcePlace | null): void => {
		if (typeof CSS === 'undefined' || !('highlights' in CSS)) return;
		const runs = place ? this.paragraphs[place.paragraph] : undefined;
		const container = this.container;
		const range =
			place && runs && container ? rangeForSpan(container, place.paragraph, runs, place.start, place.end) : null;
		if (range) CSS.highlights.set(SOURCE_HIGHLIGHT, new Highlight(range));
		else CSS.highlights.delete(SOURCE_HIGHLIGHT);
	};

	planRestore = (loaded: Book): void => {
		if (this.#restoredBook === loaded.id) return;
		this.#restoredBook = loaded.id;
		this.#saver.reset(loaded.position);
		const at = this.#props.at();
		const chapter = this.chapter;
		// The link names the chapter in the URL: go to the word there instead
		// of the saved position (like a bookmark jump, the position follows).
		if (at && chapter < loaded.chapterCount) {
			this.#sourceMark = at;
			this.#focusAfterRestore = true;
			this.restoreTo = { chapter, paragraph: at.paragraph };
			return;
		}
		const plan = restorePlan(loaded.position, loaded.chapterCount, chapter);
		if (plan.kind === 'none') {
			this.tracking = true;
		} else if (plan.kind === 'scroll') {
			this.restoreTo = plan.target;
		} else {
			// Arm the restore only once the jump has landed; the decision
			// below drops it if the reader has meanwhile gone elsewhere.
			goto(bookHref(loaded.id, plan.target.chapter), { replace: true, reset: false })
				.then(tick)
				.then(
					() => (this.restoreTo = plan.target),
					() => (this.tracking = true)
				);
		}
	};

	toggleBookmark = (): void => {
		if (this.bookmarksFailed) {
			void this.bookmarks.toggle('', '');
			return;
		}
		const here = this.here;
		const herePosition = this.herePosition;
		const content = this.content;
		if (!this.canToggle || !here || !herePosition || !content) return;
		const label =
			snippetAt(paragraphString(this.paragraphs[here.paragraph] ?? [])) ||
			snippetAt(chapterTitle(content.data.title, content.n));
		void this.bookmarks.toggle(herePosition, label);
	};

	jumpToBookmark = (b: Bookmark): void => {
		if (!this.jumpTo(b.position)) this.bookmarks.error = t('reader.book.bookmarkMissing');
	};

	// An explicit jump (bookmark or highlight): scroll there, through the
	// other chapter when needed, and move focus there. False when the book
	// has no such place.
	jumpTo = (position: string): boolean => {
		const plan = jumpPlan(position, this.chapterCount, this.chapter);
		if (plan.kind === 'none') return false;
		this.#focusAfterRestore = true;
		if (plan.kind === 'scroll') {
			this.restoreTo = plan.target;
			return true;
		}
		// Like the restore on opening: stop saving positions while the other
		// chapter loads, so its top is not saved on the way to the bookmark.
		this.tracking = false;
		goto(bookHref(this.id, plan.target.chapter), { reset: false })
			.then(tick)
			.then(
				() => (this.restoreTo = plan.target),
				() => {
					this.#focusAfterRestore = false;
					this.focusMark = null;
					this.tracking = true;
				}
			);
		return true;
	};

	jumpFromRail = (b: Bookmark): void => {
		this.rail.closeSheet();
		this.jumpToBookmark(b);
	};
}
