<script lang="ts">
	// The video player of a video text (#470, stage 1): the video from this device (an object URL; nothing of it is
	// sent anywhere) with the subtitle bar under it. The bar shows the line that has started last: its words open the
	// Reader's lookup (a tap pauses the video first), with Add to deck saving the line as the card's example sentence
	// together with its time; readings follow the Reader's setting. Replay line plays the line again and stops at its
	// end; Full screen takes the video and the bar together (a phone turned sideways). The line on screen is the
	// text's reading position (the Reader opens there), and watched time counts as reading this text.
	import { onDestroy, untrack } from 'svelte';
	import { setPosition } from '#lib/api/library.ts';
	import { segmentWithReadings } from '#lib/api/segment.ts';
	import type { Book } from '#lib/api/types.ts';
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { recordLookup } from '#lib/lookups/sink.ts';
	import { EMPTY_KNOWN_INDEX, type KnownIndex } from '#lib/studycore/known.ts';
	import { Button, IconButton, InlineChoice } from '#lib/ui/index.ts';
	import PopupStackView from '../PopupStackView.svelte';
	import { displayPatch, parseDisplay, type ReadingsMode } from '../displaySettings';
	import { loadKnownIndex } from '../knownIndexLoad';
	import { formatPosition } from '../position';
	import { PositionSaver } from '../positionSaver';
	import { browserStorage, loadPrefs } from '../prefs';
	import { ReadingsController } from '../readings.svelte';
	import { trackReadingTime } from '../readingTime.svelte';
	import { bookHref } from '../route';
	import { LookupController } from '../useLookup.svelte';
	import SubtitleLine from './SubtitleLine.svelte';
	import { lineParts } from './lineParts';
	import { lineAt, lineOfPosition, replayEnd, vttOf, type VideoLine } from './video';

	let {
		book,
		lines,
		src,
		workspaceId
	}: {
		book: Book;
		lines: VideoLine[];
		/** The video's object URL (the file on this device). */
		src: string;
		/** The workspace the text belongs to: cards and lookups go there. */
		workspaceId: number | null;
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
	/** Replay line: where to stop (null when not replaying). */
	let replayUntil: number | null = null;

	const current = $derived(lineAt(lines, now));
	const line = $derived<VideoLine | null>(lines[current] ?? null);
	const ended = $derived(line !== null && now > replayEnd(lines, current));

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
	function tick(): void {
		frame = 0;
		const el = video;
		if (!el) return;
		now = Math.round(el.currentTime * 1000);
		if (replayUntil !== null && now >= replayUntil) {
			replayUntil = null;
			el.pause();
		}
		if (!el.paused) frame = requestAnimationFrame(tick);
	}
	function follow(): void {
		if (frame === 0) frame = requestAnimationFrame(tick);
	}
	onDestroy(() => cancelAnimationFrame(frame));

	/** The saved line once the video can seek: the text's reading position, where the Reader would open it too. */
	function resume(): void {
		const el = video;
		const i = lineOfPosition(lines, book.position);
		if (!el || i <= 0 || book.position === '') return;
		el.currentTime = lines[i].start / 1000;
		now = lines[i].start;
	}

	function replay(): void {
		const el = video;
		const i = current >= 0 ? current : 0;
		if (!el || lines.length === 0) return;
		lookup.close();
		el.currentTime = lines[i].start / 1000;
		now = lines[i].start;
		replayUntil = replayEnd(lines, i);
		void el.play().catch(() => {});
	}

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
	<div class="stage" class:full bind:this={stage}>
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
		<div
			class="bar"
			bind:this={lineBox}
			lang={studyLang(book.language)}
			role="group"
			aria-label={t('reader.video.subtitles')}
		>
			{#if line}
				<SubtitleLine lang={book.language} paragraph={line.paragraph} {parts} muted={ended} onword={openWord} />
			{:else}
				<p class="waiting">{t('reader.video.beforeFirst')}</p>
			{/if}
		</div>
		<div class="controls">
			<Button icon="replay" disabled={lines.length === 0} onclick={replay}>{t('reader.video.replay')}</Button>
			<span class="where">
				{#if line}{t('reader.video.lineOf', { n: current + 1, count: lines.length })}{/if}
			</span>
			{#if canFull}
				<IconButton
					icon={full ? 'full-screen-exit' : 'full-screen'}
					label={full ? t('reader.video.exitFullScreen') : t('reader.video.fullScreen')}
					onclick={() => void toggleFull()}
				/>
			{/if}
		</div>
		<PopupStackView {lookup} studyWorkspaceId={workspaceId} />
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

	.bar {
		min-height: 5.5rem;
		padding: 0 var(--space-3);
		display: grid;
		align-items: center;
	}

	.waiting,
	.hint,
	.where {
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

	.where {
		flex: 1;
		min-width: 0;
		text-align: center;
		font-variant-numeric: tabular-nums;
	}

	/* Full screen: the video fills what the bar and the controls leave, the bar under it as in a cinema. */
	.stage.full {
		grid-template-rows: minmax(0, 1fr) auto auto;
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
