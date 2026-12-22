<script lang="ts">
	// The video player of a video text (#470, stage 1): the video from this device (an object URL; nothing of it is
	// sent anywhere) with the subtitle bar under it. The bar shows the line that has started last: its words open the
	// Reader's lookup (a tap pauses the video first), with Add to deck saving the line as the card's example sentence
	// together with its time; readings follow the Reader's setting. Replay line plays the line again and stops at its
	// end; Full screen takes the video and the bar together (a phone turned sideways). The line on screen is the
	// text's reading position (the Reader opens there), and watched time counts as reading this text.
	// The study tools (#554): previous and next line beside Replay line; behind the tools button (StudyTools) pause
	// after each line, the speed, the A–B loop by lines and a second subtitle, hidden under the line until shown. The
	// keys are the shortcut registry's scope `video`.
	// Clips on cards (#554 stage 3): a card made in the lookup here hands its line to the clip maker, which cuts the
	// line's sound from this video on the device and keeps it there for the word's page and the study cards.
	// Links (#554 stage 4): a sentence's source link names its line (`at`); the player opens there, paused, instead of
	// at the saved position, and goes there again when another link is followed on this page.
	import { onDestroy, untrack } from 'svelte';
	import { setPosition } from '#lib/api/library.ts';
	import { segmentWithReadings } from '#lib/api/segment.ts';
	import type { Book } from '#lib/api/types.ts';
	import { useSession } from '#lib/context/context.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { recordLookup } from '#lib/lookups/sink.ts';
	import { EMPTY_KNOWN_INDEX, type KnownIndex } from '#lib/studycore/known.ts';
	import { ariaKeys } from '#lib/shortcuts/labels.ts';
	import { useShortcutScope } from '#lib/shortcuts/store.svelte.ts';
	import { IconButton, InlineChoice } from '#lib/ui/index.ts';
	import { deviceIndexedDB } from '../deviceFiles';
	import { apiErrorMessage } from '../errors';
	import PopupStackView from '../PopupStackView.svelte';
	import { displayPatch, parseDisplay, type ReadingsMode } from '../displaySettings';
	import { loadKnownIndex } from '#lib/studycore/knownHistory.ts';
	import { formatPosition } from '../position';
	import { PositionSaver } from '../positionSaver';
	import { browserStorage, loadPrefs } from '../prefs';
	import { ReadingsController } from '../readings.svelte';
	import { trackReadingTime } from '../readingTime.svelte';
	import { bookHref, type VideoLinePlace } from '../route';
	import { LookupController } from '../useLookup.svelte';
	import StudyTools from './StudyTools.svelte';
	import { provideClipMaker } from './clipContext';
	import { ClipMaker } from './clipMaker';
	import { browserCutDeps, cutClip } from './cutClip';
	import { lineClipStore } from './lineClips';
	import SubtitleLine from './SubtitleLine.svelte';
	import { lineParts } from './lineParts';
	import { readSecondSubtitle, secondSubtitleStore, type SecondSubtitle } from './secondSubtitle';
	import { loopSpan, nextSpeed, nextStop, secondFor, stepLine, stepLoop, type Loop, type Speed } from './studyTools';
	import { lineAt, openingLine, replayEnd, vttOf, type VideoLine } from './video';
	import { videoKeyAction, type VideoAction } from './videoKeys';
	import { loadVideoPrefs, saveVideoPrefs } from './videoPrefs';

	let {
		book,
		lines,
		src,
		workspaceId,
		clips = true,
		audio = false,
		at = null
	}: {
		book: Book;
		lines: VideoLine[];
		/** The line a sentence's link opens at (#554 stage 4); null: the saved position. */
		at?: VideoLinePlace | null;
		/** The video's object URL (the file on this device). */
		src: string;
		/** The workspace the text belongs to: cards and lookups go there. */
		workspaceId: number | null;
		/** Whether a new card's line clip may be cut (not from a video of another length, whose lines may not match). */
		clips?: boolean;
		/** An audio file (a podcast): no picture, so the player is only its controls above the subtitles. */
		audio?: boolean;
	} = $props();

	const session = useSession();
	const POSITION_DELAY_MS = 1500;

	let video = $state<HTMLVideoElement | null>(null);
	let stage = $state<HTMLElement | null>(null);
	let lineBox = $state<HTMLElement | null>(null);
	/** The video's time in milliseconds, as the bar follows it. */
	let now = $state(0);
	let playing = $state(false);
	let full = $state(false);
	/** Where the video pauses next (Replay line, or pause after each line); null: it plays on. */
	let stopAt: number | null = null;
	const prefs = loadVideoPrefs(browserStorage());
	let speed = $state<Speed>(prefs.speed);
	let pauseAfter = $state(prefs.pauseAfter);
	let alwaysSecond = $state(prefs.showSecond);
	/** The second subtitle is shown for the line on screen (hidden again on the next line). */
	let peek = $state(false);
	let loop = $state.raw<Loop | null>(null);
	let toolsOpen = $state(false);
	let toolsButton = $state<HTMLElement | null>(null);

	const current = $derived(lineAt(lines, now));
	const line = $derived<VideoLine | null>(lines[current] ?? null);
	const ended = $derived(line !== null && now > replayEnd(lines, current));
	const span = $derived(loopSpan(lines, loop));
	const previous = $derived(stepLine(lines, current, -1));
	const next = $derived(stepLine(lines, current, 1));

	// --- readings and words (the Reader's: matches from the segmenter, readings by its display setting) ---
	const settings = $derived(
		workspaceId === null ? null : (session.workspaces.list.find((w) => w.id === workspaceId)?.settings ?? null)
	);
	const display = $derived(parseDisplay(settings, loadPrefs(browserStorage()).furigana));
	let index = $state.raw<KnownIndex>(EMPTY_KNOWN_INDEX);
	const readings = new ReadingsController((text, signal) => segmentWithReadings(book.language, text, signal));
	const want = $derived({ readings: display.readings !== 'never', words: true });
	$effect(() => {
		const runs = lines.map((l) => l.runs);
		const key = `video:${book.id}`;
		untrack(() => {
			const start = Math.max(0, current);
			void readings.run({ key, lang: book.language, runs, start, display, index, want });
		});
		return () => readings.stop();
	});
	$effect(() => {
		const d = display;
		const w = want;
		const idx = index;
		untrack(() => readings.update(d, idx, w));
	});
	// Smart readings hide the readings of known words: the known index is loaded only then.
	$effect(() => {
		if (display.readings !== 'smart' || workspaceId === null) return;
		const ws = workspaceId;
		let alive = true;
		loadKnownIndex(session, ws).then(
			(v) => alive && (index = v.index),
			() => {}
		);
		return () => (alive = false);
	});
	const parts = $derived(
		line ? lineParts(line.text, readings.matches.get(current) ?? [], readings.pieces.get(current) ?? []) : []
	);
	const readingsOptions = [
		{ value: 'never', label: t('reader.display.never') },
		{ value: 'always', label: t('reader.display.always') },
		{ value: 'smart', label: t('reader.display.smart') }
	];
	function setReadings(mode: string): void {
		if (workspaceId === null) return;
		void session.workspaces
			.setSettings(workspaceId, displayPatch({ readings: mode as ReadingsMode }, settings))
			.catch(() => {});
	}

	// --- the lookup: the Reader's popups (a sheet on a phone), over the line on screen ---
	const lookup = new LookupController({
		container: () => lineBox,
		lang: () => book.language,
		textLang: () => studyLang(book.language) ?? '',
		runsOf: (p) => (line && p === line.paragraph ? parts.map((x) => ({ text: x.text })) : undefined),
		onLookup: (entryId) =>
			recordLookup(session.lookups.recorder, workspaceId, { entryId, source: 'reader', bookId: book.id }),
		book: () => (line ? { bookId: book.id, chapter: line.chapter } : null),
		timeOf: (p) => (line && p === line.paragraph ? line.start : undefined),
		offline: session.offlineDictionaries.lookupFor(() => session.user)
	});
	$effect(() => lookup.attach());
	$effect(() => {
		const el = lineBox;
		if (!el) return;
		return lookup.listen(el);
	});
	// Another line: the lookup of the last one closes (its word is no longer on screen).
	$effect(() => {
		void current;
		untrack(() => lookup.close());
	});

	function openWord(offset: number): void {
		const p = line?.paragraph;
		if (p === undefined) return;
		video?.pause();
		void lookup.openAt(p, offset);
	}

	// --- clips on cards: cut on this device, kept on this device (lineClips.ts) ---
	const clipStore = untrack(() =>
		session.user === null ? null : lineClipStore({ indexedDB: deviceIndexedDB(), user: session.user })
	);
	if (clipStore) {
		const maker = new ClipMaker({
			bookId: untrack(() => book.id),
			lines: () => lines,
			src: () => src,
			store: clipStore,
			cut: (from, span) => cutClip(from, span, browserCutDeps()),
			now: () => new Date(),
			allowed: () => clips
		});
		provideClipMaker((place) => void maker.want(place));
	}

	// --- time, replay, the saved position ---
	const saver = new PositionSaver(setPosition, POSITION_DELAY_MS);
	// The player is keyed by its video, and a book's position only changes through this saver while it is open.
	saver.reset(untrack(() => book.position));
	$effect(() => {
		const l = line;
		if (l) untrack(() => saver.schedule(book.id, formatPosition(l.chapter, l.paragraph)));
	});
	onDestroy(() => saver.flush());
	trackReadingTime(session, () => book, { media: true });

	let frame = 0;
	/** The video's time at the last tick (unrounded): the loop starts again only when playing crosses its end. */
	let lastMs = 0;
	function tick(): void {
		frame = 0;
		const el = video;
		if (!el) return;
		const ms = el.currentTime * 1000;
		const before = lastMs;
		lastMs = ms;
		now = Math.round(ms);
		if (stopAt !== null && ms >= stopAt) {
			stopAt = null;
			el.pause();
		} else if (!el.paused && span && before >= span.start && before < span.end && ms >= span.end) {
			// Playing reached the loop's end from inside it: back to its start, playing on.
			jump(span.start);
			stopAt = pauseAfter ? nextStop(lines, span.start) : null;
		}
		if (!el.paused) frame = requestAnimationFrame(tick);
	}
	function follow(): void {
		if (frame === 0) frame = requestAnimationFrame(tick);
	}
	onDestroy(() => cancelAnimationFrame(frame));

	/**
	 * The opening line once the video can seek: a link's line, else the text's reading position, where the Reader
	 * would open it too. The video stays paused there with the line on screen.
	 */
	function resume(): void {
		const i = openingLine(lines, at, book.position);
		if (video && i !== null) jump(lines[i].start);
	}

	// Another link followed while this video plays here (a later `at`): paused at its line, as on opening. A new URL
	// with the same line (a popup's history entry) leaves the video where it is.
	const atKey = (a: VideoLinePlace | null): string => (a ? `${a.chapter}:${a.paragraph}` : '');
	let openedAt = untrack(() => atKey(at));
	$effect(() => {
		const k = atKey(at);
		if (k === openedAt) return;
		openedAt = k;
		const el = untrack(() => video);
		if (!el || el.readyState < 1 || at === null) return;
		el.pause();
		untrack(() => {
			lookup.close();
			stopAt = null;
			resume();
		});
	});

	/** jump: the video to `ms` (playing or not), the bar with it. */
	function jump(ms: number): void {
		const el = video;
		if (!el) return;
		el.currentTime = ms / 1000;
		now = ms;
		lastMs = ms;
	}

	function replay(): void {
		const el = video;
		const i = current >= 0 ? current : 0;
		if (!el || lines.length === 0) return;
		lookup.close();
		jump(lines[i].start);
		stopAt = replayEnd(lines, i);
		void el.play().catch(() => {});
	}

	/** Previous or next line: the video goes to its start and keeps playing or pausing as it was. */
	function goLine(to: number | null): void {
		if (to === null) return;
		lookup.close();
		jump(lines[to].start);
		stopAt = pauseAfter ? replayEnd(lines, to) : null;
	}

	/** How far past a loop's end a pause may have stopped for Play to start the loop again (one frame and more). */
	const LOOP_SLACK_MS = 250;

	/** Play: at a loop's end (paused there) it starts the loop again; pause after each line stops at the next end. */
	function started(): void {
		const el = video;
		if (!el) return;
		const ms = el.currentTime * 1000;
		if (span && ms >= span.end && ms <= span.end + LOOP_SLACK_MS) jump(span.start);
		else now = Math.round(ms);
		lastMs = now;
		if (stopAt === null || stopAt <= now) stopAt = pauseAfter ? nextStop(lines, now) : null;
	}

	function togglePlay(): void {
		const el = video;
		if (!el) return;
		if (el.paused) void el.play().catch(() => {});
		else el.pause();
	}

	// --- the study tools: the speed, pause after each line, the loop, the second subtitle ---
	$effect(() => {
		const el = video;
		const rate = speed;
		if (!el) return;
		el.defaultPlaybackRate = rate;
		el.playbackRate = rate;
	});
	function setSpeed(s: Speed): void {
		speed = s;
		saveVideoPrefs(browserStorage(), { speed: s });
	}
	function setPauseAfter(on: boolean): void {
		pauseAfter = on;
		saveVideoPrefs(browserStorage(), { pauseAfter: on });
		stopAt = on && video && !video.paused ? nextStop(lines, now) : null;
	}
	function loopStep(s: 'line' | 'start' | 'end' | 'stop'): void {
		if (s === 'stop') loop = null;
		else if (s === 'line') loop = stepLoop(stepLoop(null, current), current);
		else if (s === 'start') loop = stepLoop(null, current);
		else loop = stepLoop(loop, current);
	}

	let second = $state.raw<SecondSubtitle | null>(null);
	let secondBusy = $state(false);
	let secondError = $state('');
	const secondStore = untrack(() =>
		session.user === null ? null : secondSubtitleStore({ indexedDB: deviceIndexedDB(), user: session.user })
	);
	void secondStore?.get(untrack(() => book.id)).then((s) => {
		if (second === null && s) second = s;
	});
	const secondText = $derived(second && line ? secondFor(second.lines, line) : '');
	const showSecond = $derived(alwaysSecond || peek);
	// Another line: a second subtitle shown for the last one is hidden again.
	$effect(() => {
		void current;
		untrack(() => (peek = false));
	});
	async function chooseSecond(file: File): Promise<void> {
		secondBusy = true;
		secondError = '';
		try {
			const s = await readSecondSubtitle(book.workspaceId, file);
			second = s;
			await secondStore?.put(book.id, s, new Date());
		} catch (err) {
			secondError = apiErrorMessage(err, 'fileImport');
		} finally {
			secondBusy = false;
		}
	}
	function removeSecond(): void {
		second = null;
		peek = false;
		void secondStore?.delete(book.id);
	}
	function setAlways(on: boolean): void {
		alwaysSecond = on;
		saveVideoPrefs(browserStorage(), { showSecond: on });
	}
	function toggleSecond(): void {
		if (!second || secondText === '') return;
		if (alwaysSecond) setAlways(false);
		else peek = !peek;
	}

	// --- the keys (scope video): none while the tools, a lookup or the `?` list are open ---
	const shortcuts = useShortcutScope('video');
	const act: Record<VideoAction, () => void> = {
		play: togglePlay,
		previous: () => goLine(previous),
		next: () => goLine(next),
		replay,
		pauseAfter: () => setPauseAfter(!pauseAfter),
		second: toggleSecond,
		loop: () => (loop = stepLoop(loop, current)),
		speed: () => setSpeed(nextSpeed(speed)),
		fullScreen: () => void toggleFull()
	};
	$effect(() => {
		const onKey = (e: KeyboardEvent): void => {
			if (toolsOpen || lookup.info !== null || lines.length === 0) return;
			const action = videoKeyAction(e, (id, ev) => shortcuts.matches(id, ev));
			if (action === null) return;
			e.preventDefault();
			act[action]();
		};
		window.addEventListener('keydown', onKey);
		return () => window.removeEventListener('keydown', onKey);
	});

	// The same lines as the video's own captions track (off until chosen in the browser's controls): the bar is the
	// page's subtitles, the track is there for the browser and assistive technology that read captions.
	const captions = $derived(URL.createObjectURL(new Blob([vttOf(lines)], { type: 'text/vtt' })));
	$effect(() => {
		const url = captions;
		return () => URL.revokeObjectURL(url);
	});

	// --- full screen: the stage (video and bar), not the video alone, so the subtitles stay ---
	const canFull = typeof document !== 'undefined' && document.fullscreenEnabled === true;
	async function toggleFull(): Promise<void> {
		if (!stage) return;
		if (document.fullscreenElement) {
			await document.exitFullscreen().catch(() => {});
			return;
		}
		await stage.requestFullscreen({ navigationUI: 'hide' }).catch(() => {});
		// A phone turns to landscape where the browser lets a full-screen page lock it (Android); elsewhere nothing.
		const orientation = screen.orientation as ScreenOrientation & { lock?: (o: string) => Promise<void> };
		await orientation.lock?.('landscape').catch(() => {});
	}
	$effect(() => {
		const change = (): void => void (full = document.fullscreenElement === stage && stage !== null);
		document.addEventListener('fullscreenchange', change);
		return () => document.removeEventListener('fullscreenchange', change);
	});
</script>

<div class="player">
	<div class="stage" class:full class:audio bind:this={stage}>
		<video
			bind:this={video}
			{src}
			controls
			playsinline
			preload="metadata"
			controlslist="nofullscreen noremoteplayback"
			disablepictureinpicture
			onloadedmetadata={resume}
			onplay={() => {
				playing = true;
				started();
				follow();
			}}
			onpause={() => {
				playing = false;
				tick();
			}}
			onseeked={tick}
			ontimeupdate={follow}
		>
			<track kind="captions" src={captions} srclang={book.language} label={t('reader.video.subtitles')} />
		</video>
		<div class="bar" bind:this={lineBox} role="group" aria-label={t('reader.video.subtitles')}>
			{#if line}
				<div lang={studyLang(book.language)}>
					<SubtitleLine
						lang={book.language}
						paragraph={line.paragraph}
						{parts}
						muted={ended}
						onword={openWord}
					/>
				</div>
			{:else}
				<p class="waiting">{t('reader.video.beforeFirst')}</p>
			{/if}
			{#if second}
				<!-- The second subtitle is not in the study language: it keeps the page's own (often the person's). -->
				<div class="second">
					{#if secondText !== '' && showSecond}
						<p class="second-text">{secondText}</p>
						<button type="button" class="peek" onclick={toggleSecond}>
							{t('reader.video.secondHide')}
						</button>
					{:else if secondText !== ''}
						<button type="button" class="peek" onclick={toggleSecond}>
							{t('reader.video.secondShow')}
						</button>
					{/if}
				</div>
			{/if}
		</div>
		<div class="controls">
			<IconButton
				icon="back"
				label={t('reader.video.previous')}
				disabled={previous === null}
				aria-keyshortcuts={ariaKeys(shortcuts.keysOf('video.previous'))}
				onclick={() => goLine(previous)}
			/>
			<IconButton
				icon="replay"
				label={t('reader.video.replay')}
				disabled={lines.length === 0}
				aria-keyshortcuts={ariaKeys(shortcuts.keysOf('video.replay'))}
				onclick={replay}
			/>
			<IconButton
				icon="forward"
				label={t('reader.video.next')}
				disabled={next === null}
				aria-keyshortcuts={ariaKeys(shortcuts.keysOf('video.next'))}
				onclick={() => goLine(next)}
			/>
			<span class="gap"></span>
			<span bind:this={toolsButton}>
				<IconButton
					icon="sliders"
					label={t('reader.video.tools')}
					aria-haspopup="dialog"
					aria-expanded={toolsOpen ? 'true' : 'false'}
					onclick={() => (toolsOpen = true)}
				/>
			</span>
			{#if canFull}
				<IconButton
					icon={full ? 'full-screen-exit' : 'full-screen'}
					label={full ? t('reader.video.exitFullScreen') : t('reader.video.fullScreen')}
					aria-keyshortcuts={ariaKeys(shortcuts.keysOf('video.fullScreen'))}
					onclick={() => void toggleFull()}
				/>
			{/if}
		</div>
		<div class="status">
			{#if line}<span>{t('reader.video.lineOf', { n: current + 1, count: lines.length })}</span>{/if}
			{#if speed !== 1}<span>{t('reader.video.speedRate', { rate: formatNumber(speed) })}</span>{/if}
			{#if pauseAfter}<span>{t('reader.video.pausesAfter')}</span>{/if}
			{#if loop}
				<span>
					{#if loop.to === null}
						{t('reader.video.loopFrom', { n: loop.from + 1 })}
					{:else if loop.to === loop.from}
						{t('reader.video.loopingLine', { n: loop.from + 1 })}
					{:else}
						{t('reader.video.loopingLines', { from: loop.from + 1, to: loop.to + 1 })}
					{/if}
				</span>
				{#if loop.to === null}
					<button type="button" class="peek" onclick={() => loopStep('end')}>
						{t('reader.video.loopEnd')}
					</button>
				{/if}
				<button type="button" class="peek" onclick={() => loopStep('stop')}>
					{t('reader.video.loopStop')}
				</button>
			{/if}
		</div>
		<PopupStackView {lookup} studyWorkspaceId={workspaceId} />
		<StudyTools
			bind:open={toolsOpen}
			{speed}
			{pauseAfter}
			loop={loop === null ? 'off' : loop.to === null ? 'a' : 'on'}
			{second}
			{alwaysSecond}
			{secondBusy}
			{secondError}
			onspeed={setSpeed}
			onpauseafter={setPauseAfter}
			onloop={loopStep}
			onsecondfile={(f) => void chooseSecond(f)}
			onsecondremove={removeSecond}
			onalways={setAlways}
			onshortcuts={() => {
				toolsOpen = false;
				shortcuts.overlayOpen = true;
			}}
			returnFocus={() => toolsButton?.querySelector('button') ?? null}
		/>
	</div>

	{#if !full}
		<div class="below">
			{#if workspaceId !== null}
				<InlineChoice
					label={t('reader.display.readings')}
					value={display.readings}
					options={readingsOptions}
					onchange={setReadings}
				/>
			{/if}
			<p class="hint">{playing ? t('reader.video.tapWhilePlaying') : t('reader.video.tapWord')}</p>
			<p class="hint" role="note">{t('reader.video.stays')}</p>
			<a class="as-text" href={bookHref(book.id, line?.chapter ?? 0)}>{t('reader.video.readText')}</a>
		</div>
	{/if}
</div>

<style>
	.player {
		display: grid;
		gap: var(--space-4);
		min-width: 0;
	}

	p {
		margin: 0;
	}

	.stage {
		display: grid;
		gap: var(--space-2);
		min-width: 0;
		background: var(--panel);
		border-radius: var(--radius);
		padding-bottom: var(--space-2);
	}

	video {
		display: block;
		width: 100%;
		max-height: 60vh;
		border-radius: var(--radius) var(--radius) 0 0;
		background: var(--panel);
	}

	/* An audio file has no picture: the element is only its controls bar. */
	.stage.audio video {
		height: 3.5rem;
	}

	.bar {
		min-height: 5.5rem;
		padding: 0 var(--space-3);
		display: grid;
		align-items: center;
	}

	.waiting,
	.hint,
	.status {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.waiting {
		text-align: center;
	}

	.controls {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		padding: 0 var(--space-2);
	}

	.gap {
		flex: 1;
	}

	/* The line's place and the tools that are on, in one quiet line under the controls. */
	.status {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		align-items: center;
		gap: var(--space-1) var(--space-3);
		min-height: 1.5rem;
		padding: 0 var(--space-3);
		font-variant-numeric: tabular-nums;
	}

	/* The second subtitle under the line: smaller, muted, its own row so the line does not move. */
	.second {
		display: grid;
		justify-items: center;
		gap: var(--space-1);
		min-height: 2.75rem;
		align-content: start;
		text-align: center;
	}

	.second-text {
		font-size: var(--font-size-m);
		color: var(--readable-muted);
		white-space: pre-line;
		overflow-wrap: anywhere;
	}

	/* A quiet text action in the bar and the status line. */
	.peek {
		min-height: var(--hit);
		padding: 0 var(--space-2);
		border: 0;
		background: none;
		color: var(--accent);
		font: inherit;
		font-size: var(--font-size-label);
		font-weight: var(--weight-strong);
		cursor: pointer;
	}

	.peek:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}

	/* Full screen: the video fills what the bar and the controls leave, the bar under it as in a cinema. */
	.stage.full {
		grid-template-rows: minmax(0, 1fr) auto auto auto;
		height: 100%;
		border-radius: 0;
		padding: 0 var(--safe-right) calc(var(--space-2) + var(--safe-bottom)) var(--safe-left);
	}

	.stage.full video {
		height: 100%;
		max-height: none;
		border-radius: 0;
	}

	.below {
		display: grid;
		gap: var(--space-2);
		justify-items: start;
	}

	.as-text {
		color: var(--accent);
		font-weight: var(--weight-strong);
	}
</style>
