<script lang="ts">
	// A new video (#470): choose a video on this device and its subtitle file, then Start watching. The video never
	// leaves the device: only its name and length go with the subtitles, which the import reads into a video text
	// (library/README.md "Video texts"); the player then follows that text. The length comes from the browser opening
	// the file (a video it cannot play is said so here, before anything is sent). The same video and subtitles again
	// open the text made before (the import's 409 book_exists, found by the subtitles' SHA-256).
	import { importText, listBooks } from '#lib/api/library.ts';
	import { ApiError } from '#lib/api/client.ts';
	import type { Book } from '#lib/api/types.ts';
	import { t } from '#lib/i18n/index.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { Button } from '#lib/ui/index.ts';
	import { apiErrorMessage } from '../errors';
	import { SUBTITLE_ACCEPT, durationOf, formatClock, videoProblem } from './video';
	import { probeDuration, sha256Hex } from './videoFile';

	let {
		workspaceId,
		language,
		onstart
	}: {
		workspaceId: number;
		language: string;
		/** The video text is ready: watch `file` (its length `durationMs`) with it. */
		onstart: (book: Book, file: File, durationMs: number) => void;
	} = $props();

	const uid = $props.id();
	let video = $state.raw<File | null>(null);
	let length = $state<number | null>(null);
	let probing = $state(false);
	let subtitles = $state.raw<File | null>(null);
	let busy = $state(false);
	let error = $state('');
	let probeSeq = 0;

	const problem = $derived(probing ? 'probing' : videoProblem({ video, length, subtitles: subtitles ?? null }));
	const problemText = $derived.by(() => {
		switch (problem) {
			case 'needVideo':
				return t('reader.video.needVideo');
			case 'unplayable':
				return t('reader.video.unplayable');
			case 'needSubtitles':
				return t('reader.video.needSubtitles');
			case 'tooLarge':
				return t('reader.error.fileTooLarge');
		}
		return '';
	});

	async function pickVideo(e: Event): Promise<void> {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0] ?? null;
		input.value = '';
		if (!file) return;
		const seq = ++probeSeq;
		video = file;
		length = null;
		error = '';
		probing = true;
		const seconds = await probeDuration(file);
		if (seq !== probeSeq) return;
		length = durationOf(seconds);
		probing = false;
	}

	function pickSubtitles(e: Event): void {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0] ?? null;
		input.value = '';
		if (!file) return;
		subtitles = file;
		error = '';
	}

	/** The video text made before from these subtitles for a video (the import answered 409 book_exists). */
	async function madeBefore(file: File): Promise<Book | null> {
		const sum = await sha256Hex(file);
		if (sum === null) return null;
		const books = await listBooks(workspaceId);
		return books.find((b) => b.source === 'video' && b.sourceId === sum) ?? null;
	}

	async function start(): Promise<void> {
		if (problem !== '' || !video || length === null || !subtitles || busy) return;
		busy = true;
		error = '';
		try {
			let book: Book;
			try {
				book = await importText({
					kind: 'file',
					workspaceId,
					file: subtitles,
					video: { name: video.name, durationMs: length }
				});
			} catch (err) {
				const before = err instanceof ApiError && err.status === 409 ? await madeBefore(subtitles) : null;
				if (!before) throw err;
				book = before;
			}
			onstart(book, video, length);
		} catch (err) {
			error = apiErrorMessage(err, 'fileImport');
			busy = false;
		}
	}
</script>

<div class="pick">
	<p class="intro">{t('reader.video.intro')}</p>
	<p class="privacy" role="note">{t('reader.video.privacy')}</p>

	<div class="files">
		<label class="file">
			<span class="face">{video ? t('reader.video.otherVideo') : t('reader.video.chooseVideo')}</span>
			<input type="file" accept="video/*" onchange={pickVideo} aria-describedby={`${uid}-video`} />
		</label>
		<p class="chosen" id={`${uid}-video`}>
			{#if video}
				{length === null
					? video.name
					: t('reader.video.chosenVideo', { name: video.name, length: formatClock(length) })}
			{:else}
				{t('reader.video.videoHint')}
			{/if}
		</p>

		<label class="file">
			<span class="face">{subtitles ? t('reader.video.otherSubtitles') : t('reader.video.chooseSubtitles')}</span>
			<input type="file" accept={SUBTITLE_ACCEPT} onchange={pickSubtitles} aria-describedby={`${uid}-subs`} />
		</label>
		<p class="chosen" id={`${uid}-subs`}>
			{subtitles ? subtitles.name : t('reader.video.subtitlesHint', { language: languageLabel(language) })}
		</p>
	</div>

	<div class="go">
		<Button variant="primary" wide disabled={problem !== ''} {busy} aria-describedby={`${uid}-why`} onclick={start}>
			{t('reader.video.start')}
		</Button>
		{#if error}
			<p class="error" role="alert">{error}</p>
		{:else}
			<p class="hint" id={`${uid}-why`}>{problemText}</p>
		{/if}
	</div>
</div>

<style>
	.pick {
		display: grid;
		gap: var(--space-4);
		max-width: 32rem;
	}

	p {
		margin: 0;
	}

	.privacy,
	.hint,
	.chosen {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.chosen {
		overflow-wrap: anywhere;
		margin-bottom: var(--space-2);
	}

	.error {
		color: var(--readable-bad);
	}

	.files {
		display: grid;
		gap: var(--space-1);
	}

	/* A file picker drawn as a secondary button; the native input stays reachable for keyboards and screen readers. */
	.file {
		position: relative;
		display: block;
	}

	.file .face {
		display: flex;
		align-items: center;
		justify-content: center;
		min-height: var(--control-secondary);
		padding: 0 var(--space-4);
		border: var(--outline-width) solid var(--line);
		border-radius: var(--radius-button);
		color: var(--text);
		font-weight: var(--weight-strong);
		cursor: pointer;
	}

	.file input {
		position: absolute;
		width: 1px;
		height: 1px;
		opacity: 0;
		overflow: hidden;
	}

	.file:focus-within .face {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}

	.go {
		display: grid;
		gap: var(--space-2);
	}
</style>
