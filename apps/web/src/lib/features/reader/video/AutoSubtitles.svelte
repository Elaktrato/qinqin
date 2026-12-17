<script lang="ts">
	// Automatic subtitles on the new-video page (docs/contracts/hearing/README.md "Automatic subtitles"): for a video
	// or audio file without a subtitle file, the learner's speech recogniser writes the lines. The page names the
	// provider and says what is sent before anything is (GET /api/hearing); Write the subtitles and start decodes the
	// file here, sends it in pieces of up to 30 s and imports the lines as the video text (`open`). Stop and a failure
	// keep what was written: Go on picks up at the piece where it stopped. A file that got its subtitles before (the
	// same name and length in the library) opens that text without writing again.
	import { untrack } from 'svelte';
	import { errorText, apiErrorText } from '#lib/api/apiErrors.ts';
	import { listBooks } from '#lib/api/library.ts';
	import { writeDownPiece } from '#lib/api/subtitlePieces.ts';
	import type { Book } from '#lib/api/types.ts';
	import { t } from '#lib/i18n/index.ts';
	import { getHearing, type HearingCapabilities } from '#lib/speaking/hearing.ts';
	import { Button, ProgressLine } from '#lib/ui/index.ts';
	import { TooLongError, autoTooLong, browserDecode } from './autoDecode';
	import { makeSubtitles, newAutoState, type AutoProgress, type AutoState } from './autoSubtitles';
	import { formatClock, lengthMatches, vttOf } from './video';

	let {
		workspaceId,
		language,
		video,
		length,
		probing = false,
		open
	}: {
		workspaceId: number;
		language: string;
		video: File | null;
		/** The file's length (ms); null while it is read or when the browser cannot play it. */
		length: number | null;
		/** The file's length is still being read. */
		probing?: boolean;
		/** Opens the player: with the text made before, or with the written subtitles to import (throws a refusal). */
		open: (made: { book: Book } | { subtitles: File }) => Promise<void>;
	} = $props();

	const uid = $props.id();
	let caps = $state.raw<HearingCapabilities | null>(null);
	let capsFailed = $state(false);
	let before = $state.raw<Book | null>(null);
	/** Whether the library was looked through for a text made before (a failed look counts: nothing found). */
	let looked = $state(false);
	/** The subtitles once all of them are written: a failed import is tried again with these, not written again. */
	let written = $state.raw<File | null>(null);
	/** Writing is over and the import runs: there is nothing left to stop. */
	let importing = $state(false);
	let run = $state.raw<AutoState>(newAutoState());
	let progress = $state.raw<AutoProgress | null>(null);
	let busy = $state(false);
	let note = $state('');
	let controller: AbortController | null = null;
	let lookSeq = 0;
	/** The current run; a run left behind by another file (or a later run) changes nothing on the page. */
	let runSeq = 0;

	$effect(() => {
		const ws = workspaceId;
		caps = null;
		capsFailed = false;
		getHearing(ws).then(
			(c) => {
				if (ws === workspaceId) caps = c;
			},
			() => {
				if (ws === workspaceId) capsFailed = true;
			}
		);
	});

	// Another file: nothing written for the last one carries over; a text made before for this one is looked up.
	$effect(() => {
		const file = video;
		const ms = length;
		untrack(() => {
			runSeq++;
			controller?.abort();
			controller = null;
			run = newAutoState();
			progress = null;
			note = '';
			busy = false;
			importing = false;
			written = null;
			before = null;
			looked = false;
		});
		if (!file || ms === null) return;
		const seq = ++lookSeq;
		listBooks(workspaceId).then(
			(books) => {
				if (seq !== lookSeq) return;
				looked = true;
				// A run already started writes its own text; a lookup that answers late does not turn it around.
				if (busy) return;
				before =
					books.find(
						(b) =>
							b.source === 'video' && b.video?.name === file.name && lengthMatches(b.video.durationMs, ms)
					) ?? null;
			},
			() => {
				if (seq === lookSeq) looked = true;
			}
		);
	});

	const tooLong = $derived(video !== null && length !== null && autoTooLong(video, length));
	const why = $derived.by(() => {
		if (!video) return t('reader.video.needVideo');
		if (probing) return t('reader.video.auto.checking');
		if (length === null) return t('reader.video.unplayable');
		if (!looked) return t('reader.video.auto.checking');
		if (before) return t('reader.video.auto.madeBefore');
		if (tooLong) return t('reader.video.auto.tooLong');
		if (capsFailed) return t('common.state.error.text');
		if (!caps) return t('reader.video.auto.checking');
		if (!caps.available) return apiErrorText(caps.reason);
		return '';
	});
	const ready = $derived(
		video !== null &&
			!probing &&
			length !== null &&
			looked &&
			(before !== null || written !== null || (!tooLong && caps?.available === true))
	);

	function subtitleName(name: string): string {
		return `${name.replace(/\.[^.]+$/, '') || name}.vtt`;
	}

	async function start(): Promise<void> {
		if (!ready || busy || !video || length === null) return;
		const seq = ++runSeq;
		const state = run;
		const file = video;
		const ms = length;
		const current = (): boolean => seq === runSeq;
		busy = true;
		note = '';
		const ctl = new AbortController();
		controller = ctl;
		try {
			if (before) {
				await open({ book: before });
				return;
			}
			if (written) {
				importing = true;
				await open({ subtitles: written });
				return;
			}
			progress = { doneMs: state.doneMs, lines: state.cues.length };
			const cues = await makeSubtitles(
				file,
				language,
				state,
				{ decode: browserDecode, send: (wav, signal) => writeDownPiece(workspaceId, wav, signal) },
				(p) => {
					if (current()) progress = p;
				},
				ctl.signal,
				ms
			);
			if (!current()) return;
			if (cues.length === 0) {
				note = t('reader.video.auto.nothing');
				run = newAutoState();
				progress = null;
				return;
			}
			written = new File([vttOf(cues)], subtitleName(file.name), { type: 'text/vtt' });
			importing = true;
			await open({ subtitles: written });
		} catch (err) {
			if (!current()) return;
			const done = formatClock(state.doneMs);
			if (ctl.signal.aborted) note = t('reader.video.auto.stopped', { done });
			else if (err instanceof TooLongError) note = t('reader.video.auto.tooLong');
			else if (err instanceof DOMException && err.name !== 'AbortError')
				note = t('reader.video.auto.unreadable'); // the browser's decoder refused the file
			else note = t('reader.video.auto.failed', { done, reason: errorText(err, t('common.state.error.text')) });
		} finally {
			if (current()) {
				controller = null;
				busy = false;
				importing = false;
			}
		}
	}

	function stop(): void {
		controller?.abort();
	}

	$effect(() => () => controller?.abort());
</script>

<div class="auto">
	{#if caps?.available && !before && !tooLong}
		<p class="sends" role="note">
			{t('reader.video.auto.sends', { provider: caps.providerName, model: caps.model })}
		</p>
	{/if}

	{#if busy && !importing && progress && length !== null}
		<div class="progress" role="status">
			<ProgressLine
				label={t('reader.video.auto.progress', {
					done: formatClock(progress.doneMs),
					length: formatClock(length)
				})}
				value={Math.min(progress.doneMs, length)}
				max={length}
				text={formatClock(progress.doneMs)}
			/>
			<p>
				{t('reader.video.auto.progress', { done: formatClock(progress.doneMs), length: formatClock(length) })}
			</p>
			<p class="hint">{t('reader.video.auto.lines', { count: progress.lines })}</p>
		</div>
		<Button variant="secondary" wide onclick={stop}>{t('reader.video.auto.stop')}</Button>
	{:else}
		<Button variant="primary" wide disabled={!ready} {busy} aria-describedby={`${uid}-why`} onclick={start}>
			{before
				? t('reader.video.start')
				: progress && progress.doneMs > 0
					? t('reader.video.auto.goOn')
					: t('reader.video.auto.start')}
		</Button>
		{#if note}
			<p class="error" role="alert">{note}</p>
		{/if}
		<p class="hint" id={`${uid}-why`}>{why}</p>
	{/if}
</div>

<style>
	.auto {
		display: grid;
		gap: var(--space-2);
	}

	p {
		margin: 0;
	}

	.sends,
	.hint {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.progress {
		display: grid;
		gap: var(--space-1);
	}

	.error {
		color: var(--readable-bad);
	}
</style>
