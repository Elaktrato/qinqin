// The book reader's read aloud (#232, #418, from BookView). The device voice reads from the paragraph in view (or
// the selection) to the chapter's end and on into the next chapter; the sentence being spoken is a CSS highlight.
// The player is readAloudPlayer.svelte.ts, the rules readAloud.ts (contract reader/read-aloud.json); speed and
// shadowing are the workspace setting `readAloud`. Built by BookReader at the place its effects had in BookView
// (the settings, redrawing the sentence, chapter turns, stopping on another book or script, pausing when hidden,
// the teardown, focus, the keys). Listen first (stories read aloud) reads the chapter with its text hidden, to its end.
import { tick, untrack } from 'svelte';
import { goto } from '$app/navigation';
import { aiVoiceSource, deviceVoice, naturalVoiceSource, withFallback, type VoiceSource } from '#lib/audio/voice.ts';
import { keepAwake } from '#lib/native/awake.ts';
import { languageLabel } from '#lib/languages/index.ts';
import { t } from '#lib/i18n/index.ts';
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
import { rangeForSpan, selectionPlaces } from './dom';
import { apiErrorMessage } from './errors';
import { highlightKeyBusy } from './highlightUi';
import { paragraphString } from './paragraphText';
import { inPopup } from './popupPointer.svelte';
import { bookHref } from './route';
import { columnDelta } from './vertical';
import { reducedMotion } from './readerDisplay.svelte';
import type { BookReader } from './bookReader.svelte';
import { AUDIOBOOK_SOURCE, BookRecording } from './audiobooks/bookRecording.svelte';
import { recordingVoice } from './audiobooks/recordingVoice';

const ALOUD_HIGHLIGHT = 'reader-aloud';

/**
 * The book reader's read aloud (#232): reads from the paragraph in view on into the next chapters, marking the
 * sentence spoken.
 */
export class ReaderAloud {
	readonly #r: BookReader;
	#voiceSource: VoiceSource | null = null;
	#recordingSource: VoiceSource | null = null;
	/** The open book's recording when it is an audiobook of the shelf: read aloud plays it instead of a voice. */
	readonly recording = new BookRecording();
	/** Read aloud plays the book's own recording (its timings are there). */
	readonly recorded = $derived(this.recording.timing !== null);
	mark = $state.raw<PlannedUtterance | null>(null);
	// The chapter the plan was made for, and the one a turn is on its way to.
	#chapter: number | null = null;
	#turnTo: number | null = null;
	button = $state<HTMLElement | undefined>(undefined);
	pause = $state<HTMLElement | undefined>(undefined);
	bar = $state<HTMLElement | undefined>(undefined);
	readonly player: ReadAloudPlayer;
	readonly bookLanguage = $derived.by(() => (this.#r.book ? languageLabel(this.#r.book.language) : ''));
	// Listen first: the chapter's text is hidden while the learner listens, until they show it again (or open another
	// book); `listening` is a listen-first reading (the last one started), `listened` counts those that reached their end.
	hideText = $state(false);
	listening = $state(false);
	listened = $state(0);
	#listenDone = false;
	readonly live = $derived.by(() =>
		this.listening && this.player.state === 'idle' && this.player.ended === 'selection'
			? t('reader.listen.end')
			: liveText(this.player, this.bookLanguage)
	);
	// The voice of the book's script: traditional characters read best with a Taiwanese voice.
	readonly speechLang = $derived.by(() =>
		this.#r.book?.language === 'zh' && this.#r.variant === 'traditional' ? 'zh-TW' : (this.#r.book?.language ?? '')
	);
	readonly canReadAloud = $derived.by(
		() =>
			this.#r.book !== null &&
			this.#r.content !== null &&
			this.#r.content.n === this.#r.chapter &&
			this.#r.paragraphs.length > 0
	);

	// Speed and shadowing: the workspace's setting (another device's change arrives with the next pull), a change
	// shown at once while it saves; without a workspace they last for this visit.
	local = $state<ReadAloudSettings>({ rate: DEFAULT_RATE, shadowing: false });
	pending = $state<Partial<ReadAloudSettings>>({});
	readonly prefs = $derived.by<ReadAloudSettings>(() => ({
		...(this.#r.studyWorkspaceId === null
			? this.local
			: readAloudSettings(this.#r.settingsOf(this.#r.studyWorkspaceId))),
		...this.pending
	}));
	#wasOpen = false;

	constructor(reader: BookReader) {
		this.#r = reader;
		const r = reader;
		const session = r.session;
		this.player = new ReadAloudPlayer({
			// The AI voice first when it is on (#301), the server's natural voice when the session knows it speaks the
			// book's language (docs/contracts/speech/), the device voice behind them; asked again at each start.
			// An audiobook of the shelf plays its recording first (a sentence without timing falls to the voices).
			voice: () => {
				const device = (this.#voiceSource ??= deviceVoice());
				const behindAi = session.naturalVoice.usable(this.speechLang)
					? withFallback(naturalVoiceSource(session.naturalVoice, session.player), device)
					: device;
				const voices = session.aiVoice.on
					? withFallback(aiVoiceSource(session.aiVoice, session.player), behindAi)
					: behindAi;
				if (!this.recorded) return voices;
				const recording = (this.#recordingSource ??= recordingVoice({
					timing: () => this.recording.chapterTiming(r.chapter),
					audio: () => this.recording.audio(r.chapter)
				}));
				return withFallback(recording, voices);
			},
			keepAwake,
			onSentence: (u) => {
				this.mark = u;
				this.draw(u, true);
			},
			onChapterEnd: () => this.turnChapter()
		});
		const aloud = this.player;

		$effect(() => {
			const p = this.prefs;
			untrack(() => {
				aloud.setRate(p.rate);
				if (aloud.shadowing !== p.shadowing) aloud.setShadowing(p.shadowing);
			});
		});
		// The paragraph re-rendered under the highlight (readings arriving, a highlight, the display): draw it again.
		$effect(() => {
			void r.readings.pieces;
			void r.readings.words;
			void r.marks.visible.drawn;
			void r.display.settings;
			void r.paragraphs;
			const u = this.mark;
			void tick().then(() => {
				if (this.mark === u) this.draw(u, false);
			});
		});
		// A turn lands: go on from the first paragraph. Any other chapter change (a link, the contents, a bookmark
		// elsewhere) or a chapter that fails to load ends read aloud.
		$effect(() => {
			const loaded = r.content;
			const n = r.chapter;
			const failed = r.chapterError !== '';
			untrack(() => {
				if (!aloud.open) return;
				if (aloud.state === 'turning') {
					if (n !== this.#turnTo || failed) {
						aloud.close();
					} else if (loaded && loaded.n === n) {
						this.#chapter = n;
						this.#turnTo = null;
						void tick().then(() =>
							aloud.continueWith(
								planRange(
									r.paragraphs.map((p) => paragraphString(p)),
									{ p: 0, offset: 0 },
									null
								)
							)
						);
					}
					return;
				}
				if (n !== this.#chapter) aloud.close();
			});
		});
		// The open book's recording follows the book: a shelf audiobook's timings load, any other book has none.
		$effect(() => {
			const book = r.book;
			const id = book && book.source === AUDIOBOOK_SOURCE ? book.sourceId : null;
			untrack(() => this.recording.open(id));
		});
		// Another book, or the script changed under the plan's offsets: stop.
		$effect(() => {
			void r.openBookId;
			void r.variant;
			untrack(() => aloud.close());
		});
		// Another book or chapter shows its text (listen first never turns a chapter).
		$effect(() => {
			void r.openBookId;
			void r.chapter;
			untrack(() => (this.hideText = false));
		});
		// A listen-first reading ends: counted when it reached the chapter's end (the questions come next).
		$effect(() => {
			const state = aloud.state;
			untrack(() => {
				if (state !== 'idle' || !this.listening || this.#listenDone) return;
				this.#listenDone = true;
				if (aloud.ended === 'selection') this.listened++;
			});
		});
		// The page out of sight (the screen locked, another app or tab): pause where it is.
		$effect(() => {
			const onVisibility = (): void => {
				if (document.visibilityState === 'hidden') aloud.hidden();
			};
			document.addEventListener('visibilitychange', onVisibility);
			return () => document.removeEventListener('visibilitychange', onVisibility);
		});
		// As onDestroy (Svelte compiles it to this effect).
		$effect(
			() => () =>
				untrack(() => {
					aloud.close();
					this.draw(null, false);
					this.recording.close();
				})
		);
		// Focus: a problem replacing the controls takes focus into the bar; the bar closing gives it back to Read aloud.
		$effect(() => {
			const state = aloud.state;
			untrack(() => {
				const active = document.activeElement;
				const lost = active === null || active === document.body || !active.isConnected;
				if (state === 'problem') {
					void tick().then(() => {
						const bar = this.bar;
						if (
							bar &&
							(lost || bar.contains(document.activeElement) || document.activeElement === document.body)
						)
							bar.querySelector<HTMLElement>('button')?.focus();
					});
				} else if (state === 'idle' && this.#wasOpen && !(this.listening && aloud.ended === 'selection')) {
					// (A listen-first reading that reached its end hands focus to the questions instead.)
					void tick().then(() => {
						const now = document.activeElement;
						if (now === null || now === document.body) this.button?.focus();
					});
				}
				this.#wasOpen = state !== 'idle';
			});
		});
		// The keys (#306 registry): P reads aloud, pauses and resumes; S stops; `,` and `.` move by sentence.
		$effect(() => {
			const onKey = (e: KeyboardEvent): void => {
				const target = e.target instanceof HTMLElement ? e.target : null;
				if (highlightKeyBusy(target, document, inPopup(e.target))) return;
				let act: (() => void) | null = null;
				const shortcuts = r.shortcuts;
				if (shortcuts.matches('reader.aloud', e, false))
					act = () => (aloud.open ? aloud.toggle() : this.start(this.selectionNow()));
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
	}

	change = async (change: Partial<ReadAloudSettings>): Promise<void> => {
		const r = this.#r;
		const wsId = r.studyWorkspaceId;
		if (wsId === null) {
			this.local = { ...this.local, ...change };
			return;
		}
		this.pending = { ...this.pending, ...change };
		r.display.notice = '';
		try {
			await r.session.workspaces.setSettings(wsId, readAloudPatch(change));
		} catch (err) {
			r.display.notice = apiErrorMessage(err, 'display');
		} finally {
			const rest = { ...this.pending };
			for (const k of Object.keys(change) as (keyof ReadAloudSettings)[])
				if (rest[k] === change[k]) delete rest[k];
			this.pending = rest;
		}
	};

	// The sentence's start goes to the middle of the screen when the sentence is not wholly in view above the bar.
	// Vertical text: a sentence outside the column's left or right edge is brought to its middle first.
	scrollAlong = (range: Range): void => {
		if (typeof range.getBoundingClientRect !== 'function') return;
		const rect = range.getBoundingClientRect();
		const barTop = this.bar?.getBoundingClientRect().top ?? window.innerHeight;
		const column = this.#r.display.column;
		if (this.#r.display.vertical && column) {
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
	};

	draw = (u: PlannedUtterance | null, scroll: boolean): void => {
		const runs = u ? this.#r.paragraphs[u.p] : undefined;
		const container = this.#r.container;
		const range = u && runs && container ? rangeForSpan(container, u.p, runs, u.start, u.end) : null;
		if (typeof CSS !== 'undefined' && 'highlights' in CSS) {
			if (range) CSS.highlights.set(ALOUD_HIGHLIGHT, new Highlight(range));
			else CSS.highlights.delete(ALOUD_HIGHLIGHT);
		}
		if (scroll && range) this.scrollAlong(range);
	};

	/** The selection in the chapter text right now, as places; null without one. */
	selectionNow = (): { from: Place; to: Place } | null => {
		const selection = typeof window === 'undefined' ? null : window.getSelection();
		const container = this.#r.container;
		if (!container || !selection || selection.rangeCount === 0 || selection.isCollapsed) return null;
		return selectionPlaces(container, selection.getRangeAt(0), (p) => this.#r.paragraphs[p]);
	};

	start = (range: { from: Place; to: Place } | null): void => {
		this.listening = false;
		this.#begin(range?.from ?? { p: this.#r.topParagraph ?? 0, offset: 0 }, range?.to ?? null, range === null);
	};

	/** Listen first: the chapter read from its start to its end with the text hidden. */
	listen = (): void => {
		if (!this.canReadAloud) return;
		this.setHideText(true);
		this.listening = true;
		this.#listenDone = false;
		this.#begin({ p: 0, offset: 0 }, null, false);
	};

	/** Hides or shows the chapter's text; hiding closes a lookup and the selection, which would show its words. */
	setHideText = (on: boolean): void => {
		this.hideText = on;
		if (!on) return;
		this.#r.lookup.close();
		window.getSelection()?.removeAllRanges();
	};

	#begin = (from: Place, to: Place | null, openEnded: boolean): void => {
		const r = this.#r;
		const content = r.content;
		if (!this.canReadAloud || !content) return;
		const texts = r.paragraphs.map((p) => paragraphString(p));
		this.#chapter = content.n;
		this.#turnTo = null;
		// A word or recording playing now would talk over the voice.
		r.session.player.stop();
		void this.player.start(planRange(texts, from, to), { lang: this.speechLang, openEnded });
		void tick().then(() => this.pause?.focus());
	};

	readSelectionAloud = (): void => {
		const r = this.#r;
		const span = r.marks.actionTarget();
		const range =
			this.selectionNow() ??
			(span ? { from: { p: span.p, offset: span.start }, to: { p: span.p, offset: span.end } } : null);
		r.lookup.close();
		window.getSelection()?.removeAllRanges();
		this.start(range);
	};

	// The chapter ran out: on to the next one (the URL changes as with the chapter link); false at the book's end.
	turnChapter = (): boolean => {
		const r = this.#r;
		const content = r.content;
		if (!content || content.n + 1 >= r.chapterCount) return false;
		const next = content.n + 1;
		this.#turnTo = next;
		goto(bookHref(r.id, next)).catch(() => {
			if (this.#turnTo === next) this.player.close();
		});
		return true;
	};
}
