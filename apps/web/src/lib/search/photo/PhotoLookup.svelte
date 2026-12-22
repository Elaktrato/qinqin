<script lang="ts">
	// Look up from a photo (#467): take or choose a photo, draw a box around its text (or read all of it), read it
	// with the server's text recognition (the default) or the person's AI (the journal's consent line), then tap the
	// words. The page says which engine read the text and that it can misread. The photo stays on the device until a
	// read: only the boxed part goes, re-encoded without its metadata (lib/recognize/image), and the server reads it and
	// keeps nothing. Send to Reader keeps the text as a Reader text and the read photo on this device only.
	// Steps: pick → frame (box, engine) → reading → result; an error shows where the result would be.
	import { onDestroy } from 'svelte';
	import { goto } from '$app/navigation';
	import { importText } from '#lib/api/library.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { useApp, useSession } from '#lib/context/context.ts';
	import { aiOn } from '#lib/features/index.ts';
	import { bookPhotoStore, deviceIndexedDB } from '#lib/features/reader/bookPhotos.ts';
	import { bookHref } from '#lib/features/reader/route.ts';
	import { t } from '#lib/i18n/index.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import type { Box } from '#lib/recognize/box.ts';
	import { preparePhoto } from '#lib/recognize/image.ts';
	import {
		getReadingCapabilities,
		recognizePhoto,
		type Engine,
		type ReadingCapabilities,
		type RecognizeAnswer
	} from '#lib/recognize/recognize.ts';
	import { Button, InlineChoice, Notice, Skeleton, StateNote, SwitchRow } from '#lib/ui/index.ts';
	import PhotoBox from './PhotoBox.svelte';
	import PhotoWords from './PhotoWords.svelte';
	import { defaultEngine, readError, readNote, readSource, readerTitle, verticalChoice } from './photoLookup';

	let { workspaceId, language }: { workspaceId: number; language: string } = $props();

	const app = useApp();
	const session = useSession();
	const uid = $props.id();

	type Step = 'pick' | 'frame' | 'reading' | 'result';
	let step = $state<Step>('pick');
	let photo = $state.raw<Blob | null>(null);
	let photoUrl = $state<string | null>(null);
	let box = $state<Box | null>(null);
	let pickError = $state('');
	let error = $state<{ offline: boolean; text: string } | null>(null);
	let answer = $state.raw<RecognizeAnswer | null>(null);
	/** The photo as it was read (the boxed part), shown beside the words and kept by Send to Reader. */
	let readPhoto = $state.raw<Blob | null>(null);
	let readUrl = $state<string | null>(null);
	let sending = $state(false);
	let sendError = $state('');
	let readSeq = 0;

	let engine = $state<Engine>('offline');
	// With the learner's AI switch off (Settings → Features) only the offline reader is offered.
	const ai = $derived(aiOn(session.features.list));
	$effect(() => {
		if (!ai) engine = 'offline';
	});
	let vertical = $state(false);
	let caps = $state.raw<ReadingCapabilities | null>(null);
	/** Why the capabilities could not be read (the server out of reach, say); asked again once the app is back online. */
	let capsError = $state<{ offline: boolean; text: string } | null>(null);
	const online = $derived(app.offline.online);
	// The request in flight. Going offline does not cancel it (#765): an answer already on its way is kept, so a page
	// that learnt what the server reads just as the connection went still offers the read, and the read says it needs
	// the server. A newer request (back online) or leaving the page does.
	let capsRequest: AbortController | null = null;
	$effect(() => {
		const ws = workspaceId;
		if (!online) {
			if (caps === null) capsError = { offline: true, text: t('search.photo.offlineText') };
			return;
		}
		capsRequest?.abort();
		const abort = new AbortController();
		capsRequest = abort;
		getReadingCapabilities(ws, abort.signal).then(
			(found) => {
				if (abort.signal.aborted) return;
				if (caps === null) engine = ai ? defaultEngine(found) : 'offline';
				caps = found;
				capsError = null;
			},
			(err: unknown) => {
				if (!abort.signal.aborted && caps === null) capsError = readError(err);
			}
		);
	});

	const engineOptions = [
		{ value: 'offline', label: t('search.photo.engineOffline') },
		{ value: 'ai', label: t('search.photo.engineAi') }
	];
	const note = $derived(
		caps === null && capsError !== null
			? { ok: false, text: capsError.text }
			: readNote(caps, engine, languageLabel(language))
	);
	const verticalUi = $derived(verticalChoice(language, engine, caps));

	function setUrl(blob: Blob | null, old: string | null): string | null {
		if (old) URL.revokeObjectURL(old);
		return blob ? URL.createObjectURL(blob) : null;
	}

	function onPick(e: Event): void {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		input.value = '';
		if (!file) return;
		pickError = '';
		error = null;
		photo = file;
		photoUrl = setUrl(file, photoUrl);
		box = null;
		step = 'frame';
	}

	async function read(): Promise<void> {
		if (!photo || !note.ok) return;
		const seq = ++readSeq;
		error = null;
		step = 'reading';
		let prepared: Blob;
		try {
			prepared = await preparePhoto(photo, box);
		} catch {
			if (seq !== readSeq) return;
			pickError = t('apiError.unsupportedImage');
			step = 'pick';
			return;
		}
		const layout = verticalUi.shown && !verticalUi.disabled && vertical ? 'vertical' : undefined;
		try {
			const got = await recognizePhoto(workspaceId, prepared, { engine, layout });
			if (seq !== readSeq) return;
			answer = got;
			readPhoto = prepared;
			readUrl = setUrl(prepared, readUrl);
			step = 'result';
		} catch (err) {
			if (seq !== readSeq) return;
			error = readError(err);
			step = 'frame';
		}
	}

	function startOver(): void {
		readSeq++;
		step = 'pick';
		photo = null;
		photoUrl = setUrl(null, photoUrl);
		readPhoto = null;
		readUrl = setUrl(null, readUrl);
		answer = null;
		box = null;
		error = null;
		sendError = '';
	}

	function backToFrame(): void {
		answer = null;
		readPhoto = null;
		readUrl = setUrl(null, readUrl);
		step = 'frame';
	}

	async function sendToReader(): Promise<void> {
		if (!answer || sending) return;
		sending = true;
		sendError = '';
		try {
			const book = await importText({
				workspaceId,
				kind: 'paste',
				text: answer.text,
				title: readerTitle(answer.text)
			});
			const user = session.user;
			// The photo stays on this device only, beside the book's text (lib/features/reader/bookPhotos).
			if (readPhoto && user !== null)
				await bookPhotoStore({ indexedDB: deviceIndexedDB(), user }).put(book.id, readPhoto, new Date());
			await goto(bookHref(book.id));
		} catch (err) {
			sendError = errorText(err, t('search.photo.sendFailed'));
			sending = false;
		}
	}

	onDestroy(() => {
		capsRequest?.abort();
		readSeq++;
		setUrl(null, photoUrl);
		setUrl(null, readUrl);
	});
</script>

<div class="photo-lookup">
	{#if step === 'pick'}
		<p class="intro">{t('search.photo.intro')}</p>
		{#if !online}
			<Notice title={t('search.photo.offlineTitle')} text={t('search.photo.offlineText')} />
		{/if}
		{#if pickError}<p class="error" role="alert">{pickError}</p>{/if}
		<!-- Two inputs: with `capture` a phone's chooser opens the camera only, so the picker is its own button. In the
	     Android app both go through the WebView's file chooser (the system camera app, the system picker): no camera
	     permission of the app's own. A desktop browser ignores `capture`. -->
		<div class="picks">
			<label class="pick primary">
				<span class="face">{t('search.photo.take')}</span>
				<input type="file" accept="image/jpeg,image/png,image/webp" capture="environment" onchange={onPick} />
			</label>
			<label class="pick">
				<span class="face">{t('search.photo.choose')}</span>
				<input type="file" accept="image/jpeg,image/png,image/webp" onchange={onPick} />
			</label>
		</div>
		<p class="hint">{t('search.photo.privacy')}</p>
	{:else if step === 'frame' || step === 'reading'}
		{#if photoUrl}
			<div class="frame">
				{#if step === 'frame'}
					<PhotoBox
						src={photoUrl}
						alt={t('search.photo.photoChosenAlt')}
						label={t('search.photo.boxLabel')}
						hintId={`${uid}-box-hint`}
						bind:box
					/>
				{:else}
					<img class="chosen" src={photoUrl} alt={t('search.photo.photoChosenAlt')} />
				{/if}
			</div>
		{/if}
		{#if step === 'reading'}
			<Skeleton count={3} label={t('search.photo.reading')} />
		{:else}
			<p class="hint" id={`${uid}-box-hint`}>{t('search.photo.boxHint')}</p>
			{#if box}
				<div class="quiet">
					<Button variant="plain" onclick={() => (box = null)}>{t('search.photo.clearBox')}</Button>
				</div>
			{/if}
			{#if error?.offline}
				<Notice title={t('search.photo.offlineTitle')} text={error.text} />
			{:else if error}
				<p class="error" role="alert">{error.text}</p>
			{/if}
			<div class="read">
				{#if ai}
					<InlineChoice label={t('search.photo.readWith')} bind:value={engine} options={engineOptions} />
				{/if}
				{#if verticalUi.shown}
					<SwitchRow
						label={t('search.photo.vertical')}
						bind:checked={vertical}
						disabled={verticalUi.disabled}
					/>
					<p class="hint">{verticalUi.note}</p>
				{/if}
				<Button variant="primary" wide disabled={!note.ok} aria-describedby={`${uid}-read-note`} onclick={read}>
					{t('search.photo.read')}
				</Button>
				<p class="hint" id={`${uid}-read-note`}>{note.text}</p>
			</div>
			<div class="quiet"><Button variant="plain" onclick={startOver}>{t('search.photo.another')}</Button></div>
		{/if}
	{:else if step === 'result' && answer}
		<div class="result">
			{#if readUrl}
				<img class="read-photo" src={readUrl} alt={t('search.photo.photoAlt')} />
			{/if}
			<div class="words">
				<p class="source" role="note">{readSource(answer)}</p>
				{#if answer.unreadable}
					<StateNote
						kind="empty"
						layout="inline"
						title={t('search.photo.noTextTitle')}
						text={t('search.photo.noText')}
						action={{ label: t('search.photo.tryAgain'), onclick: backToFrame }}
					/>
				{:else}
					{#if answer.truncated}<p class="hint">{t('search.photo.truncated')}</p>{/if}
					<PhotoWords text={answer.text} {language} {workspaceId} />
					<div class="send">
						<Button variant="secondary" disabled={sending} onclick={sendToReader}>
							{t('search.photo.sendToReader')}
						</Button>
						<p class="hint">{t('search.photo.sendNote')}</p>
						{#if sendError}<p class="error" role="alert">{sendError}</p>{/if}
					</div>
				{/if}
			</div>
		</div>
		<div class="quiet"><Button variant="plain" onclick={startOver}>{t('search.photo.readAnother')}</Button></div>
	{/if}
</div>

<style>
	.photo-lookup {
		display: grid;
		gap: var(--space-4);
		min-width: 0;
	}

	p {
		margin: 0;
	}

	.intro {
		color: var(--text);
	}

	.hint {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.error {
		color: var(--readable-bad);
	}

	/* The two photo buttons look like the library's (Take a photo the one primary); the native input stays
	   reachable for keyboards and screen readers. */
	.picks {
		display: grid;
		gap: var(--space-2);
		max-width: 26rem;
	}

	.pick {
		position: relative;
		display: block;
	}

	.pick .face {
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

	.pick.primary .face {
		min-height: var(--control-primary);
		border-color: transparent;
		background: var(--accent);
		color: var(--on-accent);
	}

	.pick input {
		position: absolute;
		width: 1px;
		height: 1px;
		opacity: 0;
		overflow: hidden;
	}

	.pick:focus-within .face {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}

	.frame {
		min-width: 0;
	}

	.chosen,
	.read-photo {
		display: block;
		max-width: 100%;
		max-height: 55vh;
		border-radius: var(--radius);
	}

	.read-photo {
		max-height: 30vh;
	}

	.read {
		display: grid;
		gap: var(--space-2);
		max-width: 26rem;
	}

	.quiet {
		justify-self: start;
	}

	.result {
		display: grid;
		gap: var(--space-4);
		align-items: start;
	}

	.words {
		display: grid;
		gap: var(--space-3);
		min-width: 0;
	}

	.source {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.send {
		display: grid;
		gap: var(--space-1);
		justify-items: start;
		margin-top: var(--space-2);
	}

	@media (min-width: 720px) {
		.result {
			grid-template-columns: minmax(12rem, 22rem) minmax(0, 1fr);
		}

		.read-photo {
			max-height: 60vh;
		}
	}
</style>
