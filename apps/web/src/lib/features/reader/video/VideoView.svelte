<script lang="ts">
	// The video page (#470): /reader/video starts a new video (VideoPick: a video on this device and its subtitle
	// file); /reader/video/{id} watches a video text again, after choosing its video on this device (the file is
	// never stored, here or on the server; its length is checked against the one the text was made for). The text's
	// chapters are read in full (their cues are the lines) before the player starts. The page says, before anything
	// is chosen, that the video stays on the device. A sentence's source link (#554 stage 4) adds `at`, the line to
	// open at instead of the saved position: the page still asks for the video first, and says where it will open.
	import { goto } from '$app/navigation';
	import { onDestroy, untrack } from 'svelte';
	import { getBook, getChapter } from '#lib/api/library.ts';
	import type { Book, Chapter } from '#lib/api/types.ts';
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { PageHead, Skeleton, StateNote } from '#lib/ui/index.ts';
	import { apiErrorMessage } from '../errors';
	import { workspaceForBook } from '../readingWorkspace';
	import { IMPORT_HREF, LIBRARY_HREF, bookHref, videoHref, type VideoLinePlace } from '../route';
	import { initialUploadLanguage } from '../uploadLanguage';
	import VideoPick from './VideoPick.svelte';
	import VideoPlayer from './VideoPlayer.svelte';
	import { durationOf, formatClock, lengthMatches, linesOf, openingLine, type VideoLine } from './video';
	import { isAudioFile, probeDuration } from './videoFile';

	let { id, at = null }: { id: number | null; at?: VideoLinePlace | null } = $props();

	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	const language = $derived(initialUploadLanguage(workspace?.language ?? null));

	/** How many chapters are read at once. */
	const CHAPTER_READS = 4;

	let book = $state.raw<Book | null>(null);
	let lines = $state.raw<VideoLine[] | null>(null);
	let loadError = $state('');
	let notVideo = $state(false);
	/** The video chosen on this device: its object URL and length. */
	let chosen = $state.raw<{ url: string; durationMs: number; audio: boolean } | null>(null);
	let choosing = $state(false);
	let chooseError = $state('');
	let loadedFor = 0;
	let chooseSeq = 0;

	const studyWorkspaceId = $derived(
		book ? workspaceForBook(book, session.workspaces.list, session.workspaces.current) : null
	);
	const mismatch = $derived(
		book?.video && chosen && !lengthMatches(book.video.durationMs, chosen.durationMs)
			? t('reader.video.otherLength', {
					chosen: formatClock(chosen.durationMs),
					saved: formatClock(book.video.durationMs)
				})
			: ''
	);

	/** Where a sentence's link opens the video: its line's time, said before the video is chosen. */
	const opensAt = $derived.by(() => {
		if (at === null || !lines) return '';
		const i = openingLine(lines, at, '');
		return i === null ? '' : formatClock(lines[i].start);
	});

	async function readChapters(b: Book): Promise<Chapter[]> {
		const out: Chapter[] = new Array(b.chapterCount);
		let next = 0;
		const worker = async (): Promise<void> => {
			while (next < b.chapterCount) {
				const n = next++;
				out[n] = await getChapter(b.id, n);
			}
		};
		await Promise.all(Array.from({ length: Math.min(CHAPTER_READS, b.chapterCount) }, worker));
		return out;
	}

	async function load(bookId: number): Promise<void> {
		loadedFor = bookId;
		loadError = '';
		notVideo = false;
		lines = null;
		try {
			const b = book?.id === bookId ? book : await getBook(bookId);
			if (loadedFor !== bookId) return;
			book = b;
			if (!b.video) {
				notVideo = true;
				return;
			}
			const chapters = await readChapters(b);
			if (loadedFor !== bookId) return;
			const found = linesOf(chapters);
			if (found === null) notVideo = true;
			else lines = found;
		} catch (err) {
			if (loadedFor === bookId) loadError = apiErrorMessage(err, 'book');
		}
	}

	$effect(() => {
		const want = id;
		if (want === null) {
			loadedFor = 0;
			if (chosen === null) book = null;
			return;
		}
		if (loadedFor === want) return;
		// Another video text (a link followed from this page): the video chosen for the last one is not its video.
		if (loadedFor !== 0) untrack(() => setChosen(null));
		void load(want);
	});

	function setChosen(file: File | null, durationMs = 0): void {
		if (chosen) URL.revokeObjectURL(chosen.url);
		chosen = file === null ? null : { url: URL.createObjectURL(file), durationMs, audio: isAudioFile(file) };
	}

	/** VideoPick made (or found) the video text: watch the chosen file with it, at its own address. */
	function started(b: Book, file: File, durationMs: number): void {
		book = b;
		setChosen(file, durationMs);
		void goto(videoHref(b.id), { replace: true, reset: false });
	}

	/** The video of a saved video text, chosen again on this device. */
	async function chooseAgain(e: Event): Promise<void> {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0] ?? null;
		input.value = '';
		if (!file) return;
		const seq = ++chooseSeq;
		choosing = true;
		chooseError = '';
		const ms = durationOf(await probeDuration(file));
		if (seq !== chooseSeq) return;
		choosing = false;
		if (ms === null) {
			chooseError = t('reader.video.unplayable');
			return;
		}
		setChosen(file, ms);
	}

	onDestroy(() => {
		chooseSeq++;
		setChosen(null);
	});
</script>

<div class="page-body video-view">
	<PageHead
		title={book && id !== null ? book.title : t('reader.video.title')}
		lang={book && id !== null ? book.language : undefined}
		back={id === null ? IMPORT_HREF : LIBRARY_HREF}
		backLabel={id === null ? t('reader.video.backToImport') : t('reader.sources.back')}
	/>

	{#if id === null}
		{#if !workspace}
			{#if session.workspaces.loaded}
				<StateNote kind="no-workspace" />
			{/if}
		{:else if !language}
			<StateNote
				kind="empty"
				icon="video"
				title={t('reader.video.title')}
				text={t('reader.library.unsupported')}
			/>
		{:else if !session.permissions.can('uploadTexts')}
			<StateNote
				kind="empty"
				icon="video"
				title={t('reader.video.title')}
				text={t('groups.permissions.off.uploadTexts')}
			/>
		{:else}
			{#key workspace.id}<VideoPick workspaceId={workspace.id} {language} onstart={started} />{/key}
		{/if}
	{:else if loadError}
		<StateNote
			kind="error"
			text={loadError}
			action={{ label: t('reader.library.retry'), onclick: () => void load(id) }}
		/>
	{:else if notVideo && book}
		<StateNote
			kind="empty"
			icon="video"
			title={t('reader.video.notVideoTitle')}
			text={t('reader.video.notVideo')}
			action={{ label: t('reader.video.readText'), href: bookHref(book.id) }}
		/>
	{:else if !book || !lines}
		<Skeleton count={3} label={t('reader.video.loading')} />
	{:else if !chosen}
		<div class="again">
			<p>
				{#if opensAt}
					{t('reader.video.chooseAgainAt', {
						name: book.video?.name ?? '',
						length: formatClock(book.video?.durationMs ?? 0),
						time: opensAt
					})}
				{:else}
					{t('reader.video.chooseAgain', {
						name: book.video?.name ?? '',
						length: formatClock(book.video?.durationMs ?? 0)
					})}
				{/if}
			</p>
			<p class="hint" role="note">{t('reader.video.stays')}</p>
			<label class="file">
				<span class="face">{t('reader.video.chooseVideo')}</span>
				<input type="file" accept="video/*,audio/*" disabled={choosing} onchange={chooseAgain} />
			</label>
			{#if chooseError}<p class="error" role="alert">{chooseError}</p>{/if}
			<a class="as-text" href={bookHref(book.id)}>{t('reader.video.readText')}</a>
		</div>
	{:else}
		{#if mismatch}<p class="hint" role="status">{mismatch}</p>{/if}
		{#key chosen.url}
			<VideoPlayer
				{book}
				{lines}
				{at}
				src={chosen.url}
				audio={chosen.audio}
				workspaceId={studyWorkspaceId}
				clips={mismatch === ''}
			/>
		{/key}
	{/if}
</div>

<style>
	.video-view {
		display: grid;
		gap: var(--space-4);
		align-content: start;
	}

	p {
		margin: 0;
	}

	.again {
		display: grid;
		gap: var(--space-3);
		max-width: 32rem;
	}

	.hint {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.error {
		color: var(--readable-bad);
	}

	/* The one action here, drawn as the 52px primary; the native input stays reachable. */
	.file {
		position: relative;
		display: block;
	}

	.file .face {
		display: flex;
		align-items: center;
		justify-content: center;
		min-height: var(--control-primary);
		padding: 0 var(--space-4);
		border-radius: var(--radius-button);
		background: var(--accent);
		color: var(--on-accent);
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

	.as-text {
		color: var(--accent);
		font-weight: var(--weight-strong);
	}
</style>
