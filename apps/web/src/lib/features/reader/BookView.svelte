<script lang="ts">
	import { useShortcutScope } from '$lib/shortcuts/store.svelte';
	import { hasReadings } from '$lib/languages/profiles';
	import { profileOf } from '$lib/languages/profiles';
	import { UserError } from '$lib/api/userError';
	import { studyLang } from '$lib/i18n/lang';
	import { t } from '$lib/i18n';
	import { onDestroy, onMount, tick, untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { readPayload } from '$lib/events/eventPayloads';
	import { segmentWithReadings } from '$lib/api/segment';
	import { scheduleIndex } from '../flashcards/decks/deckStats';
	import { onStudyChange, loadRawStudyData, loadStudyHistory, withStudy } from '$lib/studycore/data';
	import { activeWeights } from '$lib/studycore/readModel';
	import { contextForData } from '$lib/studycore/currentContext';
	import { createReadingTimer } from './readingTimer';
	import { workspaceForBook } from './readingWorkspace';
	import {
		addBookmark,
		addHighlight,
		deleteBookmark,
		deleteHighlight,
		getBook,
		getChapter,
		listBookmarks,
		listHighlights,
		renameBookmark,
		setPosition,
		updateHighlight,
		type NewHighlight
	} from '$lib/api/library';
	import type { Book, Chapter } from '$lib/api/types';
	import BookmarksPanel from './BookmarksPanel.svelte';
	import ChapterText from './ChapterText.svelte';
	import ReadingRuler from './ReadingRuler.svelte';
	import DisplayPanel from './DisplayPanel.svelte';
	import { createDisplayController, type DisplayController } from './displayController';
	import { DEFAULT_DISPLAY } from './displaySettings';
	import { ReadingsController } from './readings.svelte';
	import { createReveal, revealKey } from './reveal';
	import { EMPTY_KNOWN_INDEX, familiarity, knownIndex, type KnownIndex } from '$lib/studycore/known';
	import { loadEntryBases } from '$lib/api/entryBases';
	import { pushStudy } from '$lib/studycore/commands/write';
	import { setKnownMarks } from '$lib/studycore/commands/keyed';
	import type { Deck } from '$lib/studycore/types';
	import WordsPanel from './WordsPanel.svelte';
	import { stateLineText, wordCountsSupported } from './wordsPanel';
	import { createLatestLoad, type LatestLoad } from './latestLoad';
	import { coverageOf, mergeTallies, tallyChapter, unknownList, type ChapterTally } from './coverage';
	import { createBookCounter, type BookCounter } from './bookCounter';
	import { addWords, markWords } from './wordActions';
	import HighlightEditor from './HighlightEditor.svelte';
	import HighlightsPanel from './HighlightsPanel.svelte';
	import GroupHighlights from './GroupHighlights.svelte';
	import { HighlightList } from './highlightList.svelte';
	import { visibleHighlights, type Highlight, type HighlightColor } from './highlights';
	import {
		clampNotice,
		elsewhereNotice,
		overlapNotice,
		addFailure,
		neighbourAfter,
		tooLongNotice,
		highlightKey,
		highlightKeyBusy,
		loadLastColor,
		actionSpan,
		highlightMark,
		planHighlight,
		saveLastColor,
		type HighlightActions,
		type ParagraphSpan
	} from './highlightUi';
	import PopupStackView from './PopupStackView.svelte';
	import ReaderRail from './ReaderRail.svelte';
	import ContentsPanel from './ContentsPanel.svelte';
	import { Button, Icon, IconButton } from '$lib/ui';
	import { setPageActions } from '$lib/frame/pageFrame.svelte';
	import { FRAME_PHONE_BREAKPOINT } from '$lib/frame/breakpoint';
	import {
		loadRailState,
		railMode,
		saveRailState,
		type RailTab
	} from './railState';
	import { topParagraph as firstInView } from './visibility';
	import { BookmarkList, bookmarkKey, inWidget, isTextEntry } from './bookmarkList.svelte';
	import { bookmarkedParagraphs, snippetAt, type Bookmark } from './bookmarks';
	import { paragraphElement, rangeForSpan, selectionPlaces } from './dom';
	import { apiErrorMessage } from './errors';
	import { displayRuns, paragraphString } from './paragraphText';
	import { inPopup } from './popupPointer.svelte';
	import { chapterTitle, formatPosition, type Position } from './position';
	import { jumpPlan, restoreDecision, restorePlan } from './restore';
	import { PositionSaver } from './positionSaver';
	import { columnDelta, parseWritingModes, verticalSupported, writingModeOf, writingModePatch, type WritingMode } from './vertical';
	import { browserStorage, loadPrefs, saveFurigana, saveVariant } from './prefs';
	import { LIBRARY_HREF, bookHref, safeHttpUrl, type SourcePlace } from './route';
	import { LookupController } from './useLookup.svelte';
	import { recordLookup } from '$lib/lookups/sink';
	import { prepareVariant, type Variant } from './variants';
	import { useApp, useSession } from '$lib/context/context';
	import { aiVoiceSource, deviceVoice, withFallback, type VoiceSource } from '$lib/audio/voice';
	import { keepAwake } from '$lib/native/awake';
	import { languageLabel } from '$lib/languages';
	import ReadAloudBar from './ReadAloudBar.svelte';
	import { ReadAloudPlayer } from './readAloudPlayer.svelte';
	import { liveText } from './readAloudText';
	import {
		DEFAULT_RATE,
		planRange,
		readAloudPatch,
		readAloudSettings,
		type Place,
		type PlannedUtterance,
		type ReadAloudSettings
	} from './readAloud';

	const session = useSession();
	const app = useApp();

	let { id, chapter, at = null }: { id: number; chapter: number; at?: SourcePlace | null } = $props();

	const SAVE_DELAY_MS = 1000;
	const ACTIVITY_THROTTLE_MS = 1000;
	const FLUSH_EVERY_MS = 5 * 60 * 1000;

	let book = $state<Book | null>(null);
	let bookError = $state('');
	let content = $state<{ n: number; data: Chapter } | null>(null);
	let chapterError = $state('');
	let container = $state<HTMLElement | null>(null);
	let prefs = $state(loadPrefs(browserStorage()));

	$effect(() => saveVariant(browserStorage(), prefs.variant));

	// The chosen script applies once its converter has loaded; until then
	// (or if loading fails) the text stays as it is.
	const wantedVariant = $derived<Variant>(profileOf(book?.language ?? '').variants ? prefs.variant : 'original');
	let variant = $state<Variant>('original');
	let variantError = $state('');
	$effect(() => {
		const wanted = wantedVariant;
		variantError = '';
		prepareVariant(wanted).then(
			() => {
				if (wanted === wantedVariant) variant = wanted;
			},
			() => {
				if (wanted === wantedVariant) variantError = t('reader.book.converterFailed');
			}
		);
	});
	const paragraphs = $derived(content ? content.data.paragraphs.map((p) => displayRuns(p, variant)) : []);
	const hasRuby = $derived(content?.data.paragraphs.some((p) => p.some((run) => run.ruby)) ?? false);
	// zh-Hans/zh-Hant pick the right glyph forms in fonts covering both.
	const textLang = $derived(studyLang(book?.language, { variant }) ?? '');
	const chapterCount = $derived(book?.chapterCount ?? 0);
	const sourceUrl = $derived(safeHttpUrl(book?.sourceUrl ?? ''));
	// Words looked up in the book are added to study in the book's workspace.
	const studyWorkspaceId = $derived(
		book ? workspaceForBook(book, session.workspaces.list, session.workspaces.current) : null
	);

	// --- side rail ---

	// Wide screens: icons at the right edge with the open tab's panel beside
	// the text (expanded or collapsed, remembered). Narrow ones: one button
	// (the frame's phone bar, or a row above the text between the phone
	// frame and 1000px) opens the rail as a bottom sheet that always starts
	// closed. The column is sticky, so using it never scrolls the text.
	let railState = $state(loadRailState(browserStorage()));
	$effect(() => saveRailState(browserStorage(), { open: railState.open, tab: railState.tab }));
	let viewportWidth = $state(typeof window === 'undefined' ? 0 : window.innerWidth);
	$effect(() => {
		const onResize = (): void => void (viewportWidth = window.innerWidth);
		window.addEventListener('resize', onResize, { passive: true });
		return () => window.removeEventListener('resize', onResize);
	});
	const mode = $derived(railMode(viewportWidth));
	let drawerOpen = $state(false);
	// The frame's phone breakpoint swaps the two sheet openers (the page row's
	// button and the phone bar's): a sheet open across it would return focus to
	// the now hidden one, so it closes instead.
	const phoneFrame = $derived(viewportWidth < FRAME_PHONE_BREAKPOINT);
	$effect(() => {
		void phoneFrame;
		untrack(() => (drawerOpen = false));
	});
	// Back to a wide window: the drawer is gone; coming back starts closed.
	$effect(() => {
		if (mode === 'column') drawerOpen = false;
	});
	const railOpen = $derived(mode === 'column' ? railState.open : drawerOpen);
	// The buttons that open the sheet: the phone bar's and the in-page one.
	let barButton = $state<HTMLElement | undefined>(undefined);
	let pageButton = $state<HTMLElement | undefined>(undefined);
	function sheetOpener(): HTMLElement | null {
		for (const b of [barButton, pageButton]) if (b?.isConnected && b.getClientRects().length > 0) return b;
		return barButton?.isConnected ? barButton : (pageButton ?? null);
	}
	setPageActions(railButtonBar);
	// The Words tab is shown: it needs the matches and the known index.
	const wordsPanelOpen = $derived(railOpen && railState.tab === 'words');

	// --- display settings and generated readings (per workspace) ---

	let display = $state(DEFAULT_DISPLAY);
	let displayNotice = $state('');
	let displayController: DisplayController | null = null;
	const settingsOf = (wsId: number) => session.workspaces.list.find((w) => w.id === wsId)?.settings ?? null;

	$effect(() => {
		const wsId = studyWorkspaceId;
		untrack(() => {
			void displayController?.flush();
			displayController?.destroy();
			displayController = null;
			if (wsId === null) {
				display = { ...DEFAULT_DISPLAY, bookRuby: prefs.furigana };
				return;
			}
			displayController = createDisplayController({
				settings: () => settingsOf(wsId),
				localFurigana: () => prefs.furigana,
				save: (patch) => session.workspaces.setSettings(wsId, patch),
				onError: (err) => (displayNotice = apiErrorMessage(err, 'display')),
				onChange: (next) => (display = next)
			});
			display = displayController.display;
		});
	});
	// Settings changed elsewhere (another tab, the server's copy of our own save).
	$effect(() => {
		void session.workspaces.list;
		void session.workspaces.current;
		untrack(() => displayController?.adopt());
	});
	onDestroy(() => {
		void displayController?.flush();
		displayController?.destroy();
	});

	function changeDisplay(change: Partial<typeof display>): void {
		displayNotice = '';
		displayController?.change(change);
		if (!displayController) {
			// No workspace to hold the setting: remember book ruby in this browser.
			display = { ...display, ...change };
			if (change.bookRuby !== undefined) {
				prefs.furigana = change.bookRuby;
				saveFurigana(browserStorage(), change.bookRuby);
			}
		}
	}

	// --- writing direction (#150, vertical.ts) ---

	// The book declares vertical text (every chapter of it carries the flag);
	// the learner's choice per book lives in the workspace's reader settings.
	const declaredVertical = $derived(content?.data.vertical === true);
	// The choice just made, shown at once while it is saved (and kept when the save fails).
	let chosenMode = $state<{ bookId: number; mode: WritingMode } | null>(null);
	const storedMode = $derived.by((): WritingMode | null => {
		if (!book) return null;
		if (chosenMode?.bookId === book.id) return chosenMode.mode;
		return studyWorkspaceId === null ? null : (parseWritingModes(settingsOf(studyWorkspaceId))[String(book.id)] ?? null);
	});
	const writingMode = $derived(writingModeOf(book?.language ?? '', declaredVertical, storedMode));
	const vertical = $derived(writingMode === 'vertical');

	function changeWritingMode(mode: WritingMode): void {
		const current = book;
		if (!current) return;
		displayNotice = '';
		chosenMode = { bookId: current.id, mode };
		const wsId = studyWorkspaceId;
		if (wsId === null) return;
		session.workspaces
			.setSettings(wsId, writingModePatch(current.id, mode, settingsOf(wsId)))
			.catch((err: unknown) => (displayNotice = apiErrorMessage(err, 'display')));
	}

	// The column (the chapter's <article>) scrolls sideways in vertical text.
	let column = $state<HTMLElement | null>(null);
	const chapterTitleId = $props.id();

	// Turning the direction keeps the first paragraph in view in view.
	let shownVertical: boolean | null = null;
	$effect(() => {
		const now = vertical;
		const ready = content !== null && container !== null;
		untrack(() => {
			if (!ready) return;
			const before = shownVertical;
			shownVertical = now;
			if (before === null || before === now) return;
			lookup.close();
			const p = topParagraph;
			if (p === null) return;
			void tick().then(() => {
				const el = container && paragraphElement(container, p);
				el?.scrollIntoView({ block: 'start' });
			});
		});
	});

	// A vertical wheel turns the column's lines (towards later lines); Page
	// Down/Up, Space, Home and End move it a screen at a time while it (or a
	// paragraph in it, after a jump) has focus. Arrow keys scroll it natively.
	$effect(() => {
		const el = column;
		if (!el || !vertical) return;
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

	let showAll = $state(false);
	const reveal = createReveal({ onAll: (v) => (showAll = v) });

	// The known index (studycore/known.ts: cards, scores and manual marks) is only
	// needed to hide readings (smart): one replay of the workspace's review
	// log per open, again after study writes.
	let index = $state.raw<KnownIndex>(EMPTY_KNOWN_INDEX);
	// Smart readings, word states and the Words panel need it (zh and ja only).
	const wantsIndex = $derived(
		wordCountsSupported(book?.language ?? '') && (display.readings === 'smart' || display.highlightWords || wordsPanelOpen)
	);
	let studyDecks = $state.raw<Deck[]>([]);
	// Whose index `index` is, and whether it is loaded: the Words panel waits for it.
	let indexWs: number | null = null;
	let indexState = $state<'loading' | 'ready' | 'error'>('loading');
	let indexLoad: LatestLoad | null = null;
	$effect(() => {
		const wsId = studyWorkspaceId;
		if (!wantsIndex || wsId === null) return;
		untrack(() => {
			if (indexWs !== wsId) {
				// Another workspace: nothing of the previous one's cards may count here.
				indexWs = wsId;
				index = EMPTY_KNOWN_INDEX;
				studyDecks = [];
				indexState = 'loading';
			}
		});
		const loader = createLatestLoad(
			async () => {
				const data = await loadStudyHistory(session.study, wsId);
				const schedules = scheduleIndex(data.cards, data.reviews, activeWeights(data), contextForData(session.zone, data, wsId).clock);
				return { index: knownIndex(data.cards, (cardId) => schedules.get(cardId) ?? null, data.known), decks: data.decks };
			},
			(v) => {
				index = v.index;
				studyDecks = v.decks;
				indexState = 'ready';
			},
			() => {
				// Without the index nothing counts as known: every reading stays shown,
				// and the Words panel says it could not load the cards.
				if (indexState !== 'ready') indexState = 'error';
			}
		);
		indexLoad = loader;
		void loader.reload();
		const off = onStudyChange(session.study, (changed) => {
			if (changed === wsId) void loader.reload();
		});
		return () => {
			loader.dispose();
			if (indexLoad === loader) indexLoad = null;
			off();
		};
	});
	function retryIndex(): void {
		indexState = 'loading';
		void indexLoad?.reload();
	}
	// A bulk write notifies once per pushed chunk: reload the index once, after it.
	function batched<R>(run: () => Promise<R>): Promise<R> {
		return indexLoad ? indexLoad.batch(run) : run();
	}

	const readings = new ReadingsController((text, signal) => segmentWithReadings(book?.language ?? '', text, signal));
	// One match source for readings, word states and coverage.
	// Primitives, so a display change that keeps both does not restart a load.
	const wantReadings = $derived(display.readings !== 'never');
	const wantWords = $derived(display.highlightWords || wordsPanelOpen);
	const wantsMatches = $derived(wantReadings || wantWords);
	const wantOf = (): { readings: boolean; words: boolean } => ({ readings: wantReadings, words: wantWords });
	$effect(() => {
		if (!wantsMatches || !book || !content || content.n !== chapter) {
			untrack(() => readings.stop());
			return;
		}
		const runs = paragraphs;
		const key = `${id}:${content.n}:${variant}`;
		untrack(() =>
			void readings.run({ key, lang: book!.language, runs, start: topParagraph ?? 0, display, index, want: wantOf() })
		);
	});
	$effect(() => {
		const next = display;
		const idx = index;
		const w = wantOf();
		untrack(() => readings.update(next, idx, w));
	});
	onDestroy(() => readings.stop());

	// The reader's keys come from the shortcut registry (#306, scope reader): the learner's own keys.
	const shortcuts = useShortcutScope('reader');

	// `R` shows or hides every concealed reading (smart mode, outside fields).
	$effect(() => {
		const onKey = (e: KeyboardEvent): void => {
			if (display.readings !== 'smart') return;
			const target = e.target instanceof HTMLElement ? e.target : null;
			const busy = highlightKeyBusy(target, document, inPopup(e.target));
			if (!revealKey(e, { busy, matches: (ev) => shortcuts.matches('reader.reveal', ev, false) })) return;
			e.preventDefault();
			reveal.toggleAll();
		};
		window.addEventListener('keydown', onKey);
		return () => window.removeEventListener('keydown', onKey);
	});

	const lookup = new LookupController({
		container: () => container,
		lang: () => book?.language ?? '',
		textLang: () => textLang,
		runsOf: (p) => paragraphs[p],
		// The lookup history (#72), in the book's workspace like "+".
		onLookup: (entryId) => recordLookup(session.lookups.recorder, studyWorkspaceId, { entryId, source: 'reader', bookId: book?.id }),
		// A tap on a highlighted character that is no word (punctuation, Latin) edits the highlight.
		onTapNoWord: (target) => {
			const hit = highlightMark(target);
			if (hit) editFromText(hit.id, hit.el);
		},
		// A sentence saved from a popup keeps the book, chapter and place (#280).
		book: () => (book && content && content.n === chapter ? { bookId: book.id, chapter: content.n } : null)
	});
	$effect(() => lookup.attach());
	// One read of the history for the popup's "looked up N times" hint.
	$effect(() => {
		const ws = studyWorkspaceId;
		if (ws !== null) void session.lookups.recorder.load(ws).catch(() => undefined);
	});
	// The text under a popup is re-rendered (chapter, script or furigana
	// change): drop the popup rather than leave it pointing at nothing.
	$effect(() => {
		void paragraphs;
		void display.bookRuby;
		lookup.close();
	});

	// --- loading ---

	let bookSeq = 0;
	let chapterSeq = 0;

	async function loadBook(bookId: number): Promise<void> {
		const seq = ++bookSeq;
		saver.flush();
		tracking = false;
		book = null;
		bookError = '';
		try {
			const loaded = await getBook(bookId);
			if (seq !== bookSeq) return;
			book = loaded;
			planRestore(loaded);
		} catch (err) {
			if (seq === bookSeq) bookError = apiErrorMessage(err, 'book');
		}
	}

	async function loadChapter(bookId: number, n: number): Promise<void> {
		const seq = ++chapterSeq;
		content = null;
		chapterError = '';
		try {
			const data = await getChapter(bookId, n);
			if (seq === chapterSeq) content = { n, data };
		} catch (err) {
			if (seq === chapterSeq) chapterError = apiErrorMessage(err, 'chapter');
		}
	}

	// The props are getters on the page's parsed route, a new object on
	// every navigation: read through a derived number, the book (and its
	// bookmarks) reload only when the book changes, not on every chapter
	// change (which also left position tracking off after the first one).
	const openBookId = $derived(id);
	$effect(() => void loadBook(openBookId));
	$effect(() => void loadChapter(id, chapter));

	// --- reading position ---

	// The restore rule lives in restore.ts. It is applied once per opened
	// book; chapter navigation inside the book never restores again, and a
	// restore that cannot happen (the reader went elsewhere, the chapter
	// failed, the jump failed) is dropped rather than blocking reading.
	let restoredBook = 0;
	let restoreTo = $state<Position | null>(null);
	// Set with restoreTo by a bookmark jump (not by the automatic restore).
	let focusAfterRestore = false;
	// A highlight jump: the highlight to focus once there.
	let focusMark: number | null = null;

	// Focus an element that is not a tab stop (a paragraph, a highlight):
	// focusable only until focus leaves it again.
	function focusQuietly(el: HTMLElement): void {
		if (!el.hasAttribute('tabindex')) {
			el.tabIndex = -1;
			el.addEventListener('blur', () => el.removeAttribute('tabindex'), { once: true });
		}
		el.focus({ preventScroll: true });
	}
	// Positions are saved only once the restore settled, so opening a book
	// never overwrites the saved place with the top of chapter 0.
	let tracking = $state(false);
	const saver = new PositionSaver(setPosition, SAVE_DELAY_MS);

	// --- a saved sentence's link (#280): ?at=paragraph:start-end ---

	// The word to mark once its paragraph is scrolled to; the mark is a CSS
	// highlight, gone when the chapter changes or another word is looked up.
	const SOURCE_HIGHLIGHT = 'reader-source';
	let sourceMark: SourcePlace | null = null;
	function markSource(place: SourcePlace | null): void {
		if (typeof CSS === 'undefined' || !('highlights' in CSS)) return;
		const runs = place ? paragraphs[place.paragraph] : undefined;
		const range = place && runs && container ? rangeForSpan(container, place.paragraph, runs, place.start, place.end) : null;
		if (range) CSS.highlights.set(SOURCE_HIGHLIGHT, new Highlight(range));
		else CSS.highlights.delete(SOURCE_HIGHLIGHT);
	}
	$effect(() => {
		void content;
		untrack(() => markSource(null));
	});
	$effect(() => {
		if (lookup.info !== null) untrack(() => markSource(null));
	});
	onDestroy(() => markSource(null));

	function planRestore(loaded: Book): void {
		if (restoredBook === loaded.id) return;
		restoredBook = loaded.id;
		saver.reset(loaded.position);
		// The link names the chapter in the URL: go to the word there instead
		// of the saved position (like a bookmark jump, the position follows).
		if (at && chapter < loaded.chapterCount) {
			sourceMark = at;
			focusAfterRestore = true;
			restoreTo = { chapter, paragraph: at.paragraph };
			return;
		}
		const plan = restorePlan(loaded.position, loaded.chapterCount, chapter);
		if (plan.kind === 'none') {
			tracking = true;
		} else if (plan.kind === 'scroll') {
			restoreTo = plan.target;
		} else {
			// Arm the restore only once the jump has landed; the decision
			// below drops it if the reader has meanwhile gone elsewhere.
			goto(bookHref(loaded.id, plan.target.chapter), { replaceState: true, noScroll: true })
				.then(tick)
				.then(
					() => (restoreTo = plan.target),
					() => (tracking = true)
				);
		}
	}

	$effect(() => {
		const target = restoreTo;
		if (!target) return;
		const decision = restoreDecision({
			target,
			urlChapter: chapter,
			loadedChapter: content?.n ?? null,
			loadFailed: chapterError !== ''
		});
		if (decision === 'wait') return;
		restoreTo = null;
		const focus = focusAfterRestore;
		const mark = focusMark;
		const word = sourceMark;
		focusAfterRestore = false;
		focusMark = null;
		sourceMark = null;
		if (decision === 'skip') {
			tracking = true;
			return;
		}
		void tick().then(() => {
			const el = container && paragraphElement(container, target.paragraph);
			el?.scrollIntoView({ block: 'start' });
			// A bookmark jump moves keyboard focus to the paragraph, so the
			// next Tab continues from the text rather than the panel above.
			// A highlight jump focuses the highlight itself (Enter edits it).
			const markEl = mark !== null && el ? el.querySelector<HTMLElement>(`mark[data-h="${mark}"]`) : null;
			if (el && focus) focusQuietly(markEl ?? el);
			if (word) markSource(word);
			tracking = true;
		});
	});

	// Leaving the reading view saves a still-pending position at once, and
	// invalidates a book load still in flight so its restore jump (goto)
	// cannot pull the reader back into the book.
	onMount(() => () => {
		bookSeq++;
		saver.flush();
	});

	// The first paragraph in view is the position. The <p> elements are
	// keyed by index, so script and furigana toggles keep them observed.
	$effect(() => {
		const el = container;
		const n = content?.n;
		const bookId = book?.id;
		if (!tracking || !el || n === undefined || bookId === undefined) return;
		const visible = new Set<number>();
		const observer = new IntersectionObserver((records) => {
			const top = firstInView(visible, records);
			if (top !== null) saver.schedule(bookId, formatPosition(n, top));
		});
		for (const p of el.querySelectorAll('[data-p]')) observer.observe(p);
		return () => observer.disconnect();
	});

	// --- bookmarks ---

	const bookmarks = new BookmarkList({
		list: listBookmarks,
		add: addBookmark,
		rename: renameBookmark,
		remove: deleteBookmark
	});
	$effect(() => {
		const current = openBookId;
		untrack(() => void bookmarks.load(current));
	});

	// Chapter titles seen in this visit, for the panel (the book itself
	// only knows how many chapters it has).
	let chapterTitles = $state<Record<number, string>>({});
	$effect(() => {
		void openBookId;
		chapterTitles = {};
	});
	$effect(() => {
		const loaded = content;
		if (loaded) untrack(() => (chapterTitles = { ...chapterTitles, [loaded.n]: loaded.data.title }));
	});

	// The bookmark spot is the reading position: the first paragraph in
	// view. Watched on its own (also before the restore settled) so the
	// position saving above stays exactly as it was.
	let topParagraph = $state<number | null>(null);
	$effect(() => {
		const el = container;
		const n = content?.n;
		topParagraph = null;
		if (!el || n === undefined) return;
		const visible = new Set<number>();
		const observer = new IntersectionObserver((records) => {
			const top = firstInView(visible, records);
			if (top !== null) topParagraph = top;
		});
		for (const p of el.querySelectorAll('[data-p]')) observer.observe(p);
		return () => observer.disconnect();
	});

	const here = $derived(
		content && content.n === chapter && topParagraph !== null && topParagraph < paragraphs.length
			? { chapter: content.n, paragraph: topParagraph }
			: null
	);
	const herePosition = $derived(here ? formatPosition(here.chapter, here.paragraph) : null);
	const hereBookmark = $derived(herePosition ? bookmarks.at(herePosition) : null);
	const canToggle = $derived(herePosition !== null && bookmarks.ready && !bookmarks.saving);
	// A failed load leaves the button live: pressing it (or `b`) retries.
	const bookmarksFailed = $derived(bookmarks.loadError !== '' && !bookmarks.loading);
	const marked = $derived(content ? bookmarkedParagraphs(bookmarks.items, content.n) : new Set<number>());

	function toggleBookmark(): void {
		if (bookmarksFailed) {
			void bookmarks.toggle('', '');
			return;
		}
		if (!canToggle || !here || !herePosition || !content) return;
		const label =
			snippetAt(paragraphString(paragraphs[here.paragraph] ?? [])) ||
			snippetAt(chapterTitle(content.data.title, content.n));
		void bookmarks.toggle(herePosition, label);
	}

	$effect(() => {
		const onKey = (e: KeyboardEvent): void => {
			const popupOpen = lookup.info !== null || inPopup(e.target);
			const target = e.target instanceof HTMLElement ? e.target : null;
			// A focused or open listbox, menu or dialog owns the keys too.
			const busy = isTextEntry(target) || inWidget(target, document);
			if (!bookmarkKey(e, { typing: busy, popupOpen, matches: (ev) => shortcuts.matches('reader.bookmark', ev, false) })) return;
			e.preventDefault();
			toggleBookmark();
		};
		window.addEventListener('keydown', onKey);
		return () => window.removeEventListener('keydown', onKey);
	});

	function jumpToBookmark(b: Bookmark): void {
		if (!jumpTo(b.position)) bookmarks.error = t('reader.book.bookmarkMissing');
	}

	// An explicit jump (bookmark or highlight): scroll there, through the
	// other chapter when needed, and move focus there. False when the book
	// has no such place.
	function jumpTo(position: string): boolean {
		const plan = jumpPlan(position, chapterCount, chapter);
		if (plan.kind === 'none') return false;
		focusAfterRestore = true;
		if (plan.kind === 'scroll') {
			restoreTo = plan.target;
			return true;
		}
		// Like the restore on opening: stop saving positions while the other
		// chapter loads, so its top is not saved on the way to the bookmark.
		tracking = false;
		goto(bookHref(id, plan.target.chapter), { noScroll: true })
			.then(tick)
			.then(
				() => (restoreTo = plan.target),
				() => {
					focusAfterRestore = false;
					focusMark = null;
					tracking = true;
				}
			);
		return true;
	}

	// --- highlights ---

	const highlights = new HighlightList({
		list: listHighlights,
		add: addHighlight,
		update: updateHighlight,
		remove: deleteHighlight
	});
	$effect(() => {
		const current = openBookId;
		untrack(() => void highlights.load(current));
	});
	const highlightsFailed = $derived(highlights.loadError !== '' && !highlights.loading);

	// Drawn on the open chapter when their snapshot still matches its
	// displayed text; the others are listed as "text changed".
	const visible = $derived(
		content
			? visibleHighlights(highlights.items, content.n, (p) =>
					paragraphs[p] ? paragraphString(paragraphs[p]) : null
				)
			: { drawn: new Map<number, Highlight[]>(), changed: [] as Highlight[] }
	);
	const changedIds = $derived(new Set(visible.changed.map((h) => h.id)));

	let lastColor = $state<HighlightColor>(loadLastColor(browserStorage()));
	function rememberColor(color: HighlightColor): void {
		lastColor = color;
		saveLastColor(browserStorage(), color);
	}

	// A short message about the last highlight attempt (shown in the
	// popup's bar) and what the polite live region says.
	let highlightNotice = $state('');
	let highlightLive = $state('');
	function tell(message: string): void {
		highlightNotice = message;
		if (message) highlightLive = message;
	}
	$effect(() => {
		const said = highlights.announcement;
		if (said) highlightLive = said;
	});
	// A new selection popup starts without the last one's notice.
	$effect(() => {
		void lookup.stack.frames[0]?.id;
		untrack(() => (highlightNotice = ''));
	});

	interface EditorState {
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
	// Raw: replaced as a whole, never mutated (and `body` keeps its identity).
	let editor = $state.raw<EditorState | null>(null);
	let editorKey = 0;
	// The open editor's note as typed (kept when its add fails).
	let editorDraft = '';

	function markOf(hid: number): HTMLElement | null {
		return container?.querySelector<HTMLElement>(`mark[data-h="${hid}"]`) ?? null;
	}

	async function openEditor(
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
	): Promise<void> {
		await tick();
		const h = highlights.get(hid);
		if (!h) return;
		const mark = markOf(h.id) ?? markOf(hid);
		const anchor = opts.anchor ?? mark ?? (container && paragraphElement(container, h.paragraph));
		if (!anchor) return;
		editorDraft = '';
		editor = {
			key: ++editorKey,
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
	}

	async function closeEditor(how: { deleted: boolean; refocus: boolean }): Promise<void> {
		const closing = editor;
		editor = null;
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
			const next = how.deleted ? neighbourAfter(highlights.items, closing.place) : highlights.get(closing.id);
			const row = next && document.getElementById(`hl-jump-${next.id}`);
			const target = row ?? document.getElementById('rail-tab-highlights');
			if (target && target.getClientRects().length > 0) {
				target.focus({ preventScroll: true });
				return;
			}
		}
		const paragraph =
			container && content?.n === closing.place.chapter ? paragraphElement(container, closing.place.paragraph) : null;
		if (paragraph) focusQuietly(paragraph);
	}

	// Another chapter or book: the editor's highlight is not on screen.
	$effect(() => {
		void content?.n;
		void openBookId;
		untrack(() => (editor = null));
	});

	// An add was refused. Overlapping a highlight known here: open it (the
	// note typed for the failed one comes along, not yet saved). Otherwise
	// say why; an editor waiting on this add keeps the note and can retry.
	async function addRefused(
		result: { ok: false; existingId?: number; available?: boolean },
		waitingKey: number | null,
		withNote: boolean
	): Promise<void> {
		const failure = addFailure(result, highlights.error);
		const waiting = editor && waitingKey !== null && editor.key === waitingKey ? editor : null;
		const draft = waiting ? editorDraft : '';
		if (failure.kind === 'existing') {
			tell(overlapNotice());
			lookup.close();
			const existing = highlights.get(failure.id);
			const carried = draft.trim() && existing ? (existing.note ? `${existing.note}\n${draft}` : draft) : undefined;
			await openEditor(failure.id, { focusNote: withNote, notice: overlapNotice(), initialNote: carried });
			return;
		}
		// The store announces its own errors on the page; repeat it here too:
		// behind the phone sheet that page region is inert.
		tell(failure.text);
		if (waiting) editor = { ...waiting, failure: failure.text };
	}

	async function retryAdd(draft: string): Promise<void> {
		const open = editor;
		if (!open?.body) return;
		const body: NewHighlight = { ...open.body, note: draft.trim() ? draft : undefined };
		editor = { ...open, body, failure: t('reader.book.tryingAgain') };
		const result = await highlights.add(body);
		if (editor?.key !== open.key) return;
		if (result.ok) {
			editor = null;
			await openEditor(result.highlight.id, { from: 'text' });
			return;
		}
		await addRefused(result, open.key, true);
	}

	/**
	 * highlightSelection highlights a selection in `color`; with `withNote`
	 * it also opens the editor on the note. A selection over an existing
	 * highlight recolours it when it is the same span, otherwise opens it.
	 */
	async function highlightSelection(
		span: ParagraphSpan | null,
		color: HighlightColor,
		withNote: boolean
	): Promise<void> {
		if (!content) return;
		if (!highlights.ready) {
			tell(highlightsFailed ? highlights.loadError : t('reader.book.highlightsLoading'));
			return;
		}
		const runs = span ? paragraphs[span.p] : undefined;
		const plan = planHighlight(span, runs ? paragraphString(runs) : null, content.n, color, highlights.items);
		if (plan.kind === 'none') {
			tell(t('reader.book.selectFirst'));
			return;
		}
		if (plan.kind === 'tooLong') {
			tell(tooLongNotice());
			return;
		}
		// The new colour shows on the text, not under the selection.
		window.getSelection()?.removeAllRanges();
		if (plan.kind === 'existing') {
			if (plan.exact && !withNote) {
				rememberColor(color);
				tell(plan.clamped ? clampNotice() : '');
				void highlights.update(plan.highlight.id, { color }).then((ok) => {
					if (ok) tell(plan.clamped ? clampNotice() : t('reader.highlights.updated'));
					else tell(highlights.error);
				});
				return;
			}
			tell(plan.exact ? '' : overlapNotice());
			lookup.close();
			await openEditor(plan.highlight.id, { focusNote: withNote, notice: plan.exact ? '' : overlapNotice() });
			return;
		}
		rememberColor(color);
		tell(plan.clamped ? clampNotice() : '');
		const body = plan.body;
		const adding = highlights.add(body);
		let waitingKey: number | null = null;
		if (withNote) {
			// The editor replaces the popup. The new highlight shows at once
			// (a temporary id until it is saved; the editor follows it).
			lookup.close();
			const temp = highlights.items.find(
				(h) => h.id < 0 && h.chapter === body.chapter && h.paragraph === body.paragraph && h.start === body.start
			);
			if (temp) await openEditor(temp.id, { focusNote: true, notice: plan.clamped ? clampNotice() : '', body });
			waitingKey = editor?.body === body ? editor.key : null;
		}
		const result = await adding;
		if (!result.ok) await addRefused(result, waitingKey, withNote);
		else if (!withNote) tell(plan.clamped ? clampNotice() : t('reader.highlights.added', { text: snippetAt(body.text, 30) }));
	}

	// The popup's action bar acts on the selection the popup was opened for,
	// or for a tapped word inside a highlight on that highlight.
	const actionTarget = (): ParagraphSpan | null =>
		actionSpan(lookup.selectedSpan, lookup.tapped, highlights.items, content?.n ?? -1);
	const highlighter: HighlightActions = {
		get color() {
			return lastColor;
		},
		get ready() {
			return highlights.ready;
		},
		get notice() {
			return highlightNotice;
		},
		pick: (color) => void highlightSelection(actionTarget(), color, false),
		note: () => void highlightSelection(actionTarget(), lastColor, true),
		readAloud: () => readSelectionAloud()
	};

	// `h` highlights the current selection in the last colour.
	$effect(() => {
		const onKey = (e: KeyboardEvent): void => {
			const target = e.target instanceof HTMLElement ? e.target : null;
			const busy = highlightKeyBusy(target, document, inPopup(e.target));
			if (!highlightKey(e, { busy, matches: (ev) => shortcuts.matches('reader.highlight', ev, false) })) return;
			const span =
				lookup.currentSelection() ?? (lookup.info?.mode === 'selection' ? actionTarget() : null);
			if (!span) return;
			e.preventDefault();
			void highlightSelection(span, lastColor, false);
		};
		window.addEventListener('keydown', onKey);
		return () => window.removeEventListener('keydown', onKey);
	});

	function editFromText(hid: number, mark: HTMLElement): void {
		void openEditor(hid, { anchor: mark, returnTo: mark, from: 'text' });
	}

	function editFromPanel(h: Highlight, opener: HTMLElement): void {
		if (mode === 'sheet') {
			// The modal sheet makes the page inert: close it first, then edit
			// at the highlight in the text (focus returns there).
			closeSheet();
			void openEditor(h.id, { from: 'text' });
			return;
		}
		void openEditor(h.id, { anchor: opener, returnTo: opener, from: 'panel' });
	}

	function jumpToHighlight(h: Highlight): void {
		closeSheet();
		focusMark = h.id;
		if (!jumpTo(formatPosition(h.chapter, h.paragraph))) {
			focusMark = null;
			highlights.error = t('reader.book.highlightMissing');
		}
	}


	function toggleRail(open: boolean): void {
		if (mode === 'column') railState.open = open;
		else drawerOpen = open;
	}

	function selectTab(tab: RailTab): void {
		railState.tab = tab;
	}

	// The modal sheet covers the text: a jump closes it so the place shows
	// (focus goes to the paragraph, as with every jump).
	function closeSheet(): void {
		if (mode === 'sheet') drawerOpen = false;
	}
	function jumpFromRail(b: Bookmark): void {
		closeSheet();
		jumpToBookmark(b);
	}

	// Display holds the readings, ruby and font settings: books of a language
	// with readings (its profile), or any book with ruby of its own.
	const hasDisplay = $derived(hasReadings(book?.language ?? '') || hasRuby);
	const railTabs = $derived([
		{ id: 'contents' as const, label: t('reader.rail.contents'), icon: 'contents' as const },
		{ id: 'bookmarks' as const, label: t('reader.bookmarks.title'), icon: 'bookmark' as const, alert: bookmarksFailed || bookmarks.error !== '' },
		{ id: 'highlights' as const, label: t('reader.highlights.title'), icon: 'highlight' as const, alert: highlightsFailed || highlights.error !== '' },
		{ id: 'words' as const, label: t('reader.words.title'), icon: 'words' as const },
		...(hasDisplay ? [{ id: 'display' as const, label: t('reader.rail.display'), icon: 'display' as const }] : [])
	]);
	// A stored tab the book does not have (Display on a plain-text book) shows Contents.
	const activeTab = $derived(railTabs.some((tab) => tab.id === railState.tab) ? railState.tab : 'contents');
	const railAlert = $derived(railTabs.some((tab) => tab.alert));
	const contentsTitles = $derived(Array.from({ length: chapterCount }, (_, n) => chapterTitles[n]));

	// --- words panel: coverage and unknown words (#68) ---

	const stateOf = (entryId: number) => familiarity(entryId, index, display.smartThreshold);
	// The popup's state line, only while words are highlighted.
	const wordStateLine = $derived.by(() => {
		if (!display.highlightWords) return null;
		const idx = index;
		const threshold = display.smartThreshold;
		return (entryId: number) => stateLineText(entryId, idx, threshold);
	});
	const chapterKey = $derived(content ? `${id}:${content.n}:${variant}` : '');
	// The open chapter's tally, once every paragraph of it has its matches.
	const chapterTally = $derived.by<ChapterTally | null>(() => {
		if (!wordsPanelOpen || !book || !content || readings.key !== chapterKey) return null;
		if (readings.progress.done < readings.progress.total) return null;
		return tallyChapter(content.n, book.language, paragraphs.map((p) => paragraphString(p)), readings.matches);
	});
	const chapterCounted = $derived(
		chapterTally === null ? null : { coverage: coverageOf(chapterTally, stateOf), list: unknownList(chapterTally, stateOf) }
	);

	// The whole-book count: on demand, per book and variant, memory only.
	let counter: BookCounter | null = null;
	let bookVersion = $state(0);
	let bookProgress = $state.raw<{ done: number; total: number } | null>(null);
	let bookFailed = $state(0);
	$effect(() => {
		void id;
		void variant;
		untrack(() => {
			counter?.abort();
			counter = null;
			bookProgress = null;
			bookFailed = 0;
			bookVersion++;
		});
	});
	function bookCounter(): BookCounter | null {
		const b = book;
		if (!b) return null;
		const v = variant;
		counter ??= createBookCounter({
			getChapter: (n) => getChapter(id, n),
			segment: (text, signal) => segmentWithReadings(b.language, text, signal),
			displayRuns: (p) => displayRuns(p, v),
			lang: b.language
		});
		return counter;
	}
	$effect(() => {
		const t = chapterTally;
		const n = content?.n;
		if (t === null || n === undefined) return;
		untrack(() => {
			bookCounter()?.put(n, t);
			bookVersion++;
		});
	});
	const bookCounted = $derived.by(() => {
		void bookVersion;
		if (counter === null || chapterCount === 0 || counter.tallies.size < chapterCount) return null;
		const t = mergeTallies(counter.tallies.values());
		return { coverage: coverageOf(t, stateOf), list: unknownList(t, stateOf) };
	});
	async function countBook(): Promise<void> {
		const c = bookCounter();
		if (!c) return;
		bookProgress = { done: 0, total: chapterCount };
		const { failed } = await c.count(chapterCount, (done, total) => (bookProgress = { done, total }));
		if (counter !== c) return;
		bookFailed = failed.length;
		bookProgress = null;
		bookVersion++;
	}
	function cancelBook(): void {
		counter?.abort();
		bookProgress = null;
	}
	function bookWorkspace(): number {
		const wsId = studyWorkspaceId;
		if (wsId === null) throw new UserError('reader.error.noWorkspace');
		return wsId;
	}
	function addFromPanel(ids: number[], target: { id: string; name: string }) {
		const wsId = bookWorkspace();
		return batched(() => addWords({
			workspaceId: wsId,
			entryIds: ids,
			target,
			now: new Date(),
			bases: (x) => loadEntryBases(session.caches.entryBases, x),
			raw: () => loadRawStudyData(session.study, wsId),
			push: withStudy(session.study, pushStudy)
		}));
	}
	function markFromPanel(ids: number[]) {
		const wsId = bookWorkspace();
		return batched(async () => {
			const res = await markWords({ workspaceId: wsId, entryIds: ids, marked: index.marks, on: true, set: withStudy(session.study, setKnownMarks) });
			return { written: res.written, undo: () => batched(res.undo) };
		});
	}
	// Heard even while the rail is collapsed or the drawer closed (a `b`
	// press that failed, a list that could not load).
	const bookmarkAlert = $derived(bookmarks.error || (bookmarksFailed ? bookmarks.loadError : ''));
	const highlightAlert = $derived(highlights.error || (highlightsFailed ? highlights.loadError : ''));

	// --- read aloud (#232) ---

	// The device voice reads from the paragraph in view (or the selection) to the chapter's end and on into the next
	// chapter; the sentence being spoken is a CSS highlight. The player is readAloudPlayer.svelte.ts, the rules
	// readAloud.ts (contract reader/read-aloud.json); speed and shadowing are the workspace setting `readAloud`.
	const ALOUD_HIGHLIGHT = 'reader-aloud';
	let voiceSource: VoiceSource | null = null;
	let aloudMark = $state.raw<PlannedUtterance | null>(null);
	// The chapter the plan was made for, and the one a turn is on its way to.
	let aloudChapter: number | null = null;
	let aloudTurnTo: number | null = null;
	let aloudButton = $state<HTMLElement | undefined>(undefined);
	let aloudPause = $state<HTMLElement | undefined>(undefined);
	let aloudBar = $state<HTMLElement | undefined>(undefined);
	const aloud = new ReadAloudPlayer({
		// The AI voice first when it is on (#301), the device voice behind it; asked again at each start.
		voice: () => {
			const device = (voiceSource ??= deviceVoice());
			return session.aiVoice.on ? withFallback(aiVoiceSource(session.aiVoice, session.player), device) : device;
		},
		keepAwake,
		onSentence: (u) => {
			aloudMark = u;
			drawAloud(u, true);
		},
		onChapterEnd: turnAloudChapter
	});
	const bookLanguage = $derived(book ? languageLabel(book.language) : '');
	const aloudLive = $derived(liveText(aloud, bookLanguage));
	// The voice of the book's script: traditional characters read best with a Taiwanese voice.
	const speechLang = $derived(book?.language === 'zh' && variant === 'traditional' ? 'zh-TW' : (book?.language ?? ''));
	const canReadAloud = $derived(book !== null && content !== null && content.n === chapter && paragraphs.length > 0);

	// Speed and shadowing: the workspace's setting (another device's change arrives with the next pull), a change
	// shown at once while it saves; without a workspace they last for this visit.
	let aloudLocal = $state<ReadAloudSettings>({ rate: DEFAULT_RATE, shadowing: false });
	let aloudPending = $state<Partial<ReadAloudSettings>>({});
	const aloudPrefs = $derived<ReadAloudSettings>({
		...(studyWorkspaceId === null ? aloudLocal : readAloudSettings(settingsOf(studyWorkspaceId))),
		...aloudPending
	});
	$effect(() => {
		const p = aloudPrefs;
		untrack(() => {
			aloud.setRate(p.rate);
			if (aloud.shadowing !== p.shadowing) aloud.setShadowing(p.shadowing);
		});
	});
	async function changeAloud(change: Partial<ReadAloudSettings>): Promise<void> {
		const wsId = studyWorkspaceId;
		if (wsId === null) {
			aloudLocal = { ...aloudLocal, ...change };
			return;
		}
		aloudPending = { ...aloudPending, ...change };
		displayNotice = '';
		try {
			await session.workspaces.setSettings(wsId, readAloudPatch(change));
		} catch (err) {
			displayNotice = apiErrorMessage(err, 'display');
		} finally {
			const rest = { ...aloudPending };
			for (const k of Object.keys(change) as (keyof ReadAloudSettings)[]) if (rest[k] === change[k]) delete rest[k];
			aloudPending = rest;
		}
	}

	function reducedMotion(): boolean {
		return typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches;
	}

	// The sentence's start goes to the middle of the screen when the sentence is not wholly in view above the bar.
	// Vertical text: a sentence outside the column's left or right edge is brought to its middle first.
	function scrollAlong(range: Range): void {
		if (typeof range.getBoundingClientRect !== 'function') return;
		const rect = range.getBoundingClientRect();
		const barTop = aloudBar?.getBoundingClientRect().top ?? window.innerHeight;
		if (vertical && column) {
			const sideways = columnDelta(rect, column.getBoundingClientRect());
			if (sideways !== 0) column.scrollBy({ left: sideways, behavior: reducedMotion() ? 'instant' : 'smooth' });
			if (rect.top >= 0 && rect.bottom <= Math.min(window.innerHeight, barTop)) return;
			// Only the page's own (up and down) scroll is left to do.
			const middle = (rect.top + Math.min(rect.bottom, rect.top + window.innerHeight / 2)) / 2;
			window.scrollBy({ top: middle - window.innerHeight / 2, behavior: reducedMotion() ? 'instant' : 'smooth' });
			return;
		}
		if (rect.top >= 0 && rect.bottom <= Math.min(window.innerHeight, barTop)) return;
		const start = range.startContainer;
		const el = start instanceof Element ? start : start.parentElement;
		el?.scrollIntoView({ block: 'center', behavior: reducedMotion() ? 'auto' : 'smooth' });
	}

	function drawAloud(u: PlannedUtterance | null, scroll: boolean): void {
		const runs = u ? paragraphs[u.p] : undefined;
		const range = u && runs && container ? rangeForSpan(container, u.p, runs, u.start, u.end) : null;
		if (typeof CSS !== 'undefined' && 'highlights' in CSS) {
			if (range) CSS.highlights.set(ALOUD_HIGHLIGHT, new Highlight(range));
			else CSS.highlights.delete(ALOUD_HIGHLIGHT);
		}
		if (scroll && range) scrollAlong(range);
	}
	// The paragraph re-rendered under the highlight (readings arriving, a highlight, the display): draw it again.
	$effect(() => {
		void readings.pieces;
		void readings.words;
		void visible.drawn;
		void display;
		void paragraphs;
		const u = aloudMark;
		void tick().then(() => {
			if (aloudMark === u) drawAloud(u, false);
		});
	});

	/** The selection in the chapter text right now, as places; null without one. */
	function selectionNow(): { from: Place; to: Place } | null {
		const selection = typeof window === 'undefined' ? null : window.getSelection();
		if (!container || !selection || selection.rangeCount === 0 || selection.isCollapsed) return null;
		return selectionPlaces(container, selection.getRangeAt(0), (p) => paragraphs[p]);
	}

	function startAloud(range: { from: Place; to: Place } | null): void {
		if (!canReadAloud || !content) return;
		const texts = paragraphs.map((p) => paragraphString(p));
		const from = range?.from ?? { p: topParagraph ?? 0, offset: 0 };
		aloudChapter = content.n;
		aloudTurnTo = null;
		// A word or recording playing now would talk over the voice.
		session.player.stop();
		void aloud.start(planRange(texts, from, range?.to ?? null), { lang: speechLang, openEnded: range === null });
		void tick().then(() => aloudPause?.focus());
	}

	function readSelectionAloud(): void {
		const span = actionTarget();
		const range = selectionNow() ?? (span ? { from: { p: span.p, offset: span.start }, to: { p: span.p, offset: span.end } } : null);
		lookup.close();
		window.getSelection()?.removeAllRanges();
		startAloud(range);
	}

	// The chapter ran out: on to the next one (the URL changes as with the chapter link); false at the book's end.
	function turnAloudChapter(): boolean {
		if (!content || content.n + 1 >= chapterCount) return false;
		const next = content.n + 1;
		aloudTurnTo = next;
		goto(bookHref(id, next)).catch(() => {
			if (aloudTurnTo === next) aloud.close();
		});
		return true;
	}
	// A turn lands: go on from the first paragraph. Any other chapter change (a link, the contents, a bookmark
	// elsewhere) or a chapter that fails to load ends read aloud.
	$effect(() => {
		const loaded = content;
		const n = chapter;
		const failed = chapterError !== '';
		untrack(() => {
			if (!aloud.open) return;
			if (aloud.state === 'turning') {
				if (n !== aloudTurnTo || failed) {
					aloud.close();
				} else if (loaded && loaded.n === n) {
					aloudChapter = n;
					aloudTurnTo = null;
					void tick().then(() => aloud.continueWith(planRange(paragraphs.map((p) => paragraphString(p)), { p: 0, offset: 0 }, null)));
				}
				return;
			}
			if (n !== aloudChapter) aloud.close();
		});
	});
	// Another book, or the script changed under the plan's offsets: stop.
	$effect(() => {
		void openBookId;
		void variant;
		untrack(() => aloud.close());
	});

	// The page out of sight (the screen locked, another app or tab): pause where it is.
	$effect(() => {
		const onVisibility = (): void => {
			if (document.visibilityState === 'hidden') aloud.hidden();
		};
		document.addEventListener('visibilitychange', onVisibility);
		return () => document.removeEventListener('visibilitychange', onVisibility);
	});
	onDestroy(() => {
		aloud.close();
		drawAloud(null, false);
	});

	// Focus: a problem replacing the controls takes focus into the bar; the bar closing gives it back to Read aloud.
	let aloudWasOpen = false;
	$effect(() => {
		const state = aloud.state;
		untrack(() => {
			const active = document.activeElement;
			const lost = active === null || active === document.body || !active.isConnected;
			if (state === 'problem') {
				void tick().then(() => {
					if (aloudBar && (lost || aloudBar.contains(document.activeElement) || document.activeElement === document.body))
						aloudBar.querySelector<HTMLElement>('button')?.focus();
				});
			} else if (state === 'idle' && aloudWasOpen) {
				void tick().then(() => {
					const now = document.activeElement;
					if (now === null || now === document.body) aloudButton?.focus();
				});
			}
			aloudWasOpen = state !== 'idle';
		});
	});

	// The keys (#306 registry): P reads aloud, pauses and resumes; S stops; `,` and `.` move by sentence.
	$effect(() => {
		const onKey = (e: KeyboardEvent): void => {
			const target = e.target instanceof HTMLElement ? e.target : null;
			if (highlightKeyBusy(target, document, inPopup(e.target))) return;
			let act: (() => void) | null = null;
			if (shortcuts.matches('reader.aloud', e, false)) act = () => (aloud.open ? aloud.toggle() : startAloud(selectionNow()));
			else if (!aloud.open) return;
			else if (shortcuts.matches('reader.aloud.stop', e, false)) act = () => aloud.stop();
			else if (shortcuts.matches('reader.aloud.previous', e, false)) act = () => aloud.previous();
			else if (shortcuts.matches('reader.aloud.next', e, false)) act = () => aloud.next();
			if (!act) return;
			e.preventDefault();
			act();
		};
		window.addEventListener('keydown', onKey);
		return () => window.removeEventListener('keydown', onKey);
	});

	// --- reading time ---

	// One timer per opened book. The effect re-runs (cleanup first) when
	// the book changes or unmounts, so the flush there always carries the
	// id of the book that was actually read. flush() mutates synchronously,
	// so two quick flushes cannot report the same seconds twice.
	//
	// Reading is credited to the book's workspace (workspaceForBook; an
	// older server's book without one falls back to its language's). The
	// timer only ever holds time for one workspace: when that choice
	// changes (only possible on that fallback), the running burst is
	// flushed to the workspace it was read for and a fresh timer starts
	// (a carry under 30 s is dropped, as on a book switch). Without a
	// workspace nothing accrues and nothing is posted.
	$effect(() => {
		const bookId = book?.id;
		if (bookId === undefined) return;
		const ref = { workspaceId: book?.workspaceId, language: book?.language };

		let workspaceId: number | null = null;
		let timer = createReadingTimer();
		let lastFeed = -Infinity;

		const send = (): void => {
			const seconds = timer.flush(Date.now());
			if (seconds > 0 && workspaceId !== null) {
				void session.events.record('read', workspaceId, readPayload(bookId, seconds));
			}
		};
		// The book's workspace now, and again whenever the selection changes
		// (a root of its own, so this effect does not re-run on a change).
		const pick = (): number | null => workspaceForBook(ref, session.workspaces.list, session.workspaces.current);
		workspaceId = untrack(pick);
		const unsubscribe = $effect.root(() => {
			$effect(() => {
				const next = pick();
				untrack(() => {
					if (next === workspaceId) return;
					send();
					workspaceId = next;
					timer = createReadingTimer();
					if (document.visibilityState === 'hidden') timer.hidden(Date.now());
				});
			});
		});
		const feed = (): void => {
			if (workspaceId === null) return;
			const now = Date.now();
			if (now - lastFeed < ACTIVITY_THROTTLE_MS) return;
			lastFeed = now;
			timer.activity(now);
			if (timer.accrued() >= FLUSH_EVERY_MS) send();
		};
		const onVisibility = (): void => {
			if (document.visibilityState === 'hidden') {
				timer.hidden(Date.now());
				send();
			} else {
				timer.visible(Date.now());
			}
		};

		if (document.visibilityState === 'hidden') timer.hidden(Date.now());
		const passive = { passive: true, capture: true } as const;
		const events = ['scroll', 'pointermove', 'keydown', 'touchstart'] as const;
		for (const name of events) window.addEventListener(name, feed, passive);
		document.addEventListener('visibilitychange', onVisibility);
		window.addEventListener('pagehide', send);

		return () => {
			unsubscribe();
			for (const name of events) window.removeEventListener(name, feed, passive);
			document.removeEventListener('visibilitychange', onVisibility);
			window.removeEventListener('pagehide', send);
			send();
		};
	});

</script>

<!-- The one button for the rail below 1000px: in the frame's phone bar, and
     in a row above the text between the phone frame and 1000px. -->
{#snippet railButton(bind: (el: HTMLElement | undefined) => void)}
	{#if book && mode === 'sheet'}
		<span class="rail-button">
			<IconButton
				label={railAlert ? `${t('reader.rail.open')} ${t('reader.rail.attention')}` : t('reader.rail.open')}
				icon="contents"
				placement="below-end"
				aria-haspopup="dialog"
				aria-expanded={drawerOpen}
				aria-controls="reader-rail-sheet"
				bind:element={() => undefined, bind}
				onclick={() => (drawerOpen = true)}
			/>
			{#if railAlert}<span class="dot" aria-hidden="true"></span>{/if}
		</span>
	{/if}
{/snippet}
{#snippet railButtonBar()}{@render railButton((el) => (barButton = el))}{/snippet}

{#snippet chapterNav()}
	{#if chapterCount > 1}
		<nav class="chapters" aria-label={t('reader.book.chaptersEnd')}>
			{#if chapter > 0}
				<IconButton href={bookHref(id, chapter - 1)} label={t('reader.book.previousChapter')} icon="back" placement="above" />
			{/if}
			{#if chapter < chapterCount - 1}
				<span class="next"
					><IconButton href={bookHref(id, chapter + 1)} label={t('reader.book.nextChapter')} icon="forward" placement="above" /></span
				>
			{/if}
		</nav>
	{/if}
	{#if chapter === chapterCount - 1 && wordCountsSupported(book?.language ?? '')}
		<!-- The end of the book (#183): what to read next, on the library page. -->
		<p class="read-next-link"><a href={`${LIBRARY_HREF}#read-next`}>{t('reader.readNext.endLink')}</a></p>
	{/if}
{/snippet}

<div class="page-body book" class:column={book !== null && mode === 'column'}>
	<div class="reading">
		<div class="top-row">
			<a class="back" href={LIBRARY_HREF}>{t('reader.sources.back')}</a>
			<span class="top-actions">
				{#if canReadAloud && !aloud.open}
					<Button variant="plain" icon="sound" bind:element={aloudButton} onclick={() => startAloud(selectionNow())}
						>{t('reader.aloud.start')}</Button
					>
				{/if}
				<span class="page-rail-button">{@render railButton((el) => (pageButton = el))}</span>
			</span>
		</div>

		{#if bookError}
			<p class="error" role="alert">{bookError}</p>
			<button type="button" onclick={() => loadBook(id)}>{t('reader.library.retry')}</button>
		{:else if !book}
			<p aria-live="polite">{t('reader.book.loading')}</p>
		{:else}
			<!-- The book line (design §9): title · author in the book's script, and
			     whether the paragraph in view is bookmarked. -->
			<header class="book-line">
				<h1 lang={book.language}>{book.title}</h1>
				{#if book.author}<span class="sep" aria-hidden="true">·</span><span class="author" lang={book.language}
						>{book.author}</span
					>{/if}
				{#if hereBookmark}
					<span class="here-mark" role="img" aria-label={t('reader.book.bookmarkedHere')}><Icon name="bookmark" size="s" /></span>
				{/if}
			</header>

			{#if variantError}<p class="error" role="alert">{variantError}</p>{/if}

			{#if displayNotice}<p class="error" role="alert">{displayNotice}</p>{/if}
			{#if readings.failed > 0}
				<p role="status">
					{t('reader.book.readingsFailed')}
					<button type="button" onclick={() => untrack(() => void readings.run({ key: `${id}:${chapter}:${variant}`, lang: book?.language ?? '', runs: paragraphs, start: topParagraph ?? 0, display, index, want: wantOf() }))}>{t('reader.words.tryAgain')}</button>
				</p>
			{/if}

			{#if chapterError}
				<p class="error" role="alert">{chapterError}</p>
				<button type="button" onclick={() => loadChapter(id, chapter)}>{t('reader.library.retry')}</button>
			{:else if !content || content.n !== chapter}
				<p aria-live="polite">{t('reader.book.loadingChapter')}</p>
			{:else}
				<!-- Vertical text (#150): the article is the one column, scrolling sideways; a labelled, focusable region
				     so the keyboard can scroll it (the page itself never scrolls sideways). -->
				<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
				<article
					class:vertical
					bind:this={column}
					tabindex={vertical ? 0 : undefined}
					role={vertical ? 'region' : undefined}
					aria-labelledby={vertical ? chapterTitleId : undefined}
				>
					<h2 id={chapterTitleId} class="chapter-title" lang={content.data.title.trim() ? textLang : undefined}>
						{chapterTitle(content.data.title, content.n)}
					</h2>
					<ChapterText
						{paragraphs}
						{display}
						pieces={readings.pieces}
						words={readings.words}
						{reveal}
						{showAll}
						lang={textLang}
						{lookup}
						{marked}
						highlights={visible.drawn}
						onhighlight={editFromText}
						{vertical}
						bind:container
					/>
					<ReadingRuler column={container} enabled={(app.theme.preview ?? app.theme.appearance).readingRuler} />
				</article>
				{@render chapterNav()}
				{#if vertical && lookup.info !== null}
					<!-- Room under the column, so the phone sheet can lift a word at its foot (keepWordAbove). -->
					<div class="sheet-room" aria-hidden="true"></div>
				{/if}
			{/if}
			{#if aloud.open}
				<ReadAloudBar
					player={aloud}
					language={bookLanguage}
					onrate={(rate) => void changeAloud({ rate })}
					onshadowing={(shadowing) => void changeAloud({ shadowing })}
					bind:pauseButton={aloudPause}
					bind:element={aloudBar}
				/>
			{/if}

			<footer class="credits">
				{#if book.attribution}<p class="attribution">{book.attribution}</p>{/if}
				{#if book.licenseNote}<p>{book.licenseNote}</p>{/if}
				{#if sourceUrl}
					<p>
						{t('reader.book.source')}
						<a href={sourceUrl} target="_blank" rel="noopener noreferrer">{book.source || sourceUrl}</a>
					</p>
				{:else if book.source}
					<p>{t('reader.book.sourceNamed', { source: book.source })}</p>
				{/if}
			</footer>

			<PopupStackView {lookup} {studyWorkspaceId} {highlighter} stateLine={wordStateLine} />
			<!-- An each over at most one item: a new key is a fresh editor, and
			     the closing one keeps its own values while it is torn down. -->
			{#each editor ? [editor] : [] as open (open.key)}
				<HighlightEditor
					list={highlights}
					id={open.id}
					anchor={open.anchor}
					lang={textLang}
					focusNote={open.focusNote}
					notice={open.notice}
					initialNote={open.initialNote}
					pending={open.body !== undefined}
					failure={open.failure}
					oncolor={rememberColor}
					ondraft={(d) => (editorDraft = d)}
					onretry={(d) => void retryAdd(d)}
					onclose={(how) => void closeEditor(how)}
				/>
			{/each}
		{/if}
	</div>

	{#if book}
		<ReaderRail
			tabs={railTabs}
			active={activeTab}
			onSelect={selectTab}
			open={railOpen}
			onToggle={toggleRail}
			{mode}
			opener={sheetOpener}
			bookmarkStatus={bookmarks.announcement}
			highlightStatus={highlightLive}
		>
			{#snippet panel(tab: RailTab)}
				{#if tab === 'contents'}
					<ContentsPanel
						titles={contentsTitles}
						current={chapter}
						hrefOf={(n) => bookHref(id, n)}
						lang={textLang}
						onjump={closeSheet}
					/>
				{:else if tab === 'display'}
					<DisplayPanel
						{display}
						hasBookRuby={hasRuby}
						{showAll}
						onchange={changeDisplay}
						ontoggleAll={() => reveal.toggleAll()}
						script={book?.language === 'zh'
							? { value: prefs.variant, onchange: (v) => (prefs.variant = v), error: variantError || undefined }
							: undefined}
						writing={verticalSupported(book?.language ?? '')
							? { mode: writingMode, declared: declaredVertical, onchange: changeWritingMode }
							: undefined}
						error={displayNotice}
						notice={readings.failed > 0 ? t('reader.book.readingsFailed') : ''}
					/>
				{:else if tab === 'bookmarks'}
					<BookmarksPanel
						list={bookmarks}
						lang={textLang}
						titles={chapterTitles}
						onjump={jumpFromRail}
						here={hereBookmark}
						{canToggle}
						failed={bookmarksFailed}
						ontoggle={toggleBookmark}
					/>
				{:else if tab === 'words'}
					<WordsPanel
						resetKey={`${chapterKey}:${studyWorkspaceId ?? ''}`}
						cards={indexState}
						oncardsretry={retryIndex}
						lang={book?.language ?? ''}
						chapter={chapterCounted}
						progress={readings.progress}
						failed={readings.failed}
						onretry={() => untrack(() => void readings.run({ key: chapterKey, lang: book?.language ?? '', runs: paragraphs, start: topParagraph ?? 0, display, index, want: wantOf() }))}
						book={bookCounted}
						{bookProgress}
						{bookFailed}
						oncountbook={() => void countBook()}
						oncancelbook={cancelBook}
						decks={studyDecks}
						onadd={addFromPanel}
						onmark={markFromPanel}
					/>
				{:else}
					<HighlightsPanel
						list={highlights}
						lang={textLang}
						titles={chapterTitles}
						changed={changedIds}
						onjump={jumpToHighlight}
						onedit={editFromPanel}
						onretry={() => void highlights.load(id)}
					/>
					{#if session.permissions.can('shareTexts')}
						{#key id}<GroupHighlights
								bookId={id}
								lang={textLang}
								titles={chapterTitles}
								onjump={(h) => {
									closeSheet();
									if (!jumpTo(formatPosition(h.chapter, h.paragraph))) highlights.error = t('reader.book.highlightMissing');
								}}
							/>{/key}
					{/if}
				{/if}
			{/snippet}
		</ReaderRail>
	{/if}

	<!-- Outside the rail, so they are heard while it is collapsed or closed. -->
	<p class="visually-hidden" role="status" aria-live="polite">{bookmarks.announcement}</p>
	<p class="visually-hidden" role="alert">{bookmarkAlert}</p>
	<p class="visually-hidden" role="status" aria-live="polite">{highlightLive}</p>
	<p class="visually-hidden" role="alert">{highlightAlert}</p>
	<!-- Read aloud: state changes only (readAloudText.ts), never each sentence. -->
	<p class="visually-hidden" role="status" aria-live="polite">{aloudLive}</p>
</div>

<style>
	/* The reading ruler (#234) is drawn behind the text: the article is its positioned, isolated host. */
	article {
		position: relative;
		isolation: isolate;
	}

	/* The reading page (design §9 "Reader"): the text column gets the width,
	   centred in the space left of the rail; the rail sits at the right edge. */
	.book {
		max-width: none;
		padding-block: var(--space-5) var(--space-6);
	}

	.book.column {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		align-items: start;
		padding-inline-end: 0;
		padding-block-start: 0;
	}

	.reading {
		min-width: 0;
		/* 40em of the reader text (1.25rem): the line length the design gives it. */
		max-width: 50rem;
		margin-inline: auto;
	}

	/* The padding sits outside the 50rem text width. */
	.book.column .reading {
		padding: var(--space-5) var(--space-6) 0;
		box-sizing: content-box;
	}

	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}

	.top-row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3);
		margin-bottom: var(--space-3);
		font-size: var(--font-size-s);
	}

	.back {
		color: var(--readable-muted);
	}

	.top-actions {
		display: inline-flex;
		align-items: center;
		gap: var(--space-2);
		margin-inline-start: auto;
	}

	/* The book line: small, the title and author in the book's script. */
	.book-line {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-2);
		margin-bottom: var(--space-2);
		font-size: var(--font-size-s);
	}

	.book-line h1 {
		margin: 0;
		font-size: inherit;
		font-weight: var(--weight-strong);
		font-family: var(--font-hanzi);
	}

	.sep,
	.author {
		color: var(--readable-muted);
	}

	.author {
		font-family: var(--font-hanzi);
	}

	.here-mark {
		display: inline-flex;
		margin-inline-start: auto;
		color: var(--accent);
	}

	.chapter-title {
		margin: 0 0 var(--space-4);
		font-size: var(--font-size-m);
		font-weight: var(--weight-medium);
		color: var(--readable-muted);
	}

	/* Vertical text (#150): one column of the window's height less the reader's chrome (between 16em and 40em of
	   the reader text), its lines right to left, scrolling sideways inside the page. */
	article.vertical {
		writing-mode: vertical-rl;
		/* An orthogonal flow sizes its block axis (the width) to its content: hold it to the reading column. */
		width: 100%;
		max-width: 100%;
		inline-size: clamp(20rem, calc(100svh - 11rem - var(--bottom-bar-space, 0px)), 50rem);
		max-inline-size: none;
		overflow-x: auto;
		overflow-y: hidden;
		overscroll-behavior-x: contain;
	}

	article.vertical:focus-visible {
		outline: 2px solid var(--focus-colour);
		outline-offset: 2px;
	}

	article.vertical .chapter-title {
		margin: 0 0 0 var(--space-4);
	}

	.sheet-room {
		display: none;
	}

	@media (max-width: 719.98px) {
		.sheet-room {
			display: block;
			block-size: 70svh;
		}
	}

	.chapters {
		display: flex;
		justify-content: space-between;
		gap: var(--space-3);
		margin: var(--space-4) 0;
	}

	.read-next-link {
		margin: var(--space-2) 0 var(--space-4);
		text-align: end;
	}

	.chapters .next {
		margin-inline-start: auto;
	}

	.rail-button {
		position: relative;
		display: inline-flex;
	}

	.dot {
		position: absolute;
		top: 0.2rem;
		inset-inline-end: 0.2rem;
		width: 0.5rem;
		height: 0.5rem;
		border-radius: 50%;
		background: var(--bad);
		border: 2px solid var(--panel);
		pointer-events: none;
	}

	/* The phone frame has the button in its bar (lib/frame/breakpoint.ts). */
	@media (max-width: 719.98px) {
		.page-rail-button {
			display: none;
		}
	}

	.credits {
		margin-top: var(--space-6);
		padding-top: var(--space-3);
		border-top: 1px solid var(--hair);
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}

	.credits p {
		margin: var(--space-1) 0;
	}

	/* Aozora attributions are several lines (底本, 入力, 校正...). */
	.attribution {
		white-space: pre-line;
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}

	@media (forced-colors: active) {
		.dot {
			background: Highlight;
		}
	}
</style>
