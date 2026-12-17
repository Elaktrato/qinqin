<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { onDestroy, onMount, untrack } from 'svelte';
	import { beforeNavigate, goto } from '$app/navigation';
	import { ApiError } from '#lib/api/client.ts';
	import { aiErrorView } from './aiErrors';
	import { deletePhoto, keepPhotoAlive, photoObjectUrl, transcribe, uploadPhoto } from './api';
	import { clearDraft, loadDraft, saveDraft } from './photoDraftStore';
	import {
		DOWNSCALE_EDGE,
		KEEPALIVE_MS,
		keepaliveTarget,
		aiReadable,
		defaultEngine,
		noVisionText,
		needsDownscale,
		offlineButtonLabel,
		offlineBlockReason,
		photoReducer,
		photoToDelete,
		scaledSize,
		transcribeErrorView,
		verticalChoice,
		type Engine,
		type PhotoEvent,
		type PhotoState
	} from './photoFlow';
	import { journalHref } from './route';
	import { newEntry, recordJournalEvent, saveEntry } from './store';
	import type { Capabilities } from './types';
	import { useSession } from '#lib/context/context.ts';
	import { aiOn } from '#lib/features/index.ts';
	import { Button, Field, InlineChoice, PageHead, SwitchRow } from '#lib/ui/index.ts';

	const session = useSession();

	let {
		workspaceId,
		language,
		capabilities
	}: { workspaceId: number; language: string; capabilities: Capabilities | null } = $props();

	// The workspace this instance works in, fixed at creation: a late save,
	// poll or read must never land in a workspace picked afterwards.
	const ws = untrack(() => workspaceId);

	let flow = $state<PhotoState>({ step: 'pick' });
	let lastEngine = $state<Engine | null>(null);
	let destroyed = false;
	let photoUrl = $state<string | null>(null);
	let showPhoto = $state(true);
	let pickError = $state('');
	let saveError = $state('');
	let saving = $state(false);
	let resumed = $state(false);
	let originalText = '';
	let finished = false;
	let keepTimer: ReturnType<typeof setInterval> | undefined;
	let saveTimer: ReturnType<typeof setTimeout> | undefined;

	const aiAvailable = $derived(aiReadable(capabilities?.ai ?? null));
	const noVision = $derived(noVisionText(capabilities?.ai ?? null));
	const offlineReason = $derived(
		capabilities ? offlineBlockReason(capabilities.ocr, language) : t('journal.photo.checking')
	);
	// Vertical Japanese (#152): the learner says the page is written top to bottom; offline reading only.
	let vertical = $state(false);
	const verticalUi = $derived(verticalChoice(language, capabilities?.ocr ?? null));
	// The default engine follows whether AI is set up; choosing one overrides it until that changes.
	// With the learner's AI switch off (Settings → Features) only the offline reader is offered.
	const ai = $derived(aiOn(session.features.list));
	let engine = $derived<Engine>(ai ? defaultEngine(aiAvailable) : 'offline');
	const engineOptions = [
		{ value: 'offline', label: t('journal.photo.engineOffline') },
		{ value: 'ai', label: t('journal.photo.engineAi') }
	];
	// The primary reads with the chosen engine; when that engine cannot read, the note under it says why.
	const canRead = $derived(engine === 'ai' ? aiAvailable && !noVision : offlineReason === null);
	const readNote = $derived(
		engine === 'ai'
			? capabilities === null
				? t('journal.photo.checking')
				: noVision
					? `${noVision} ${t('journal.photo.pickVision')}`
					: aiAvailable
						? t('journal.photo.aiNote')
						: t('journal.photo.aiMissing')
			: (offlineReason ?? t('journal.photo.offlineNote'))
	);

	const photoId = $derived('photoId' in flow ? flow.photoId : null);
	// A string: it only changes with the photo, not with every keystroke.
	const keepId = $derived(keepaliveTarget(flow));

	function dispatch(event: PhotoEvent): void {
		const prev = flow;
		const next = photoReducer(prev, event);
		flow = next;
		const gone = photoToDelete(prev, next);
		if (gone) {
			finished = true;
			void deletePhoto(gone).catch(() => undefined); // the janitor covers a failure
			clearDraft();
			releaseUrl();
		}
	}

	function releaseUrl(): void {
		if (photoUrl) URL.revokeObjectURL(photoUrl);
		photoUrl = null;
	}

	async function showPhotoFor(id: string): Promise<boolean> {
		try {
			const url = await photoObjectUrl(id);
			if (destroyed) {
				URL.revokeObjectURL(url);
				return false;
			}
			releaseUrl();
			photoUrl = url;
			return true;
		} catch {
			return false;
		}
	}

	onMount(async () => {
		const draft = loadDraft(ws);
		if (!draft) return;
		if (await showPhotoFor(draft.photoId)) {
			resumed = true;
			originalText = draft.text;
			flow = {
				step: 'draft',
				photoId: draft.photoId,
				text: draft.text,
				engine: draft.engine === 'offline' ? 'offline' : 'ai',
				unreadable: false
			};
		} else {
			clearDraft(); // the photo expired: nothing to resume
		}
	});

	// Keep an open draft alive; the janitor drops photos not seen for an hour.
	$effect(() => {
		clearInterval(keepTimer);
		const id = keepId;
		if (!id) return;
		keepTimer = setInterval(() => {
			keepPhotoAlive(id).catch((err) => {
				if (err instanceof ApiError && err.status === 404) {
					// A draft keeps its text; only the photo is gone.
					dispatch({
						type: 'photoExpired',
						view: {
							text: t('journal.ai.draftExpired'),
							settingsLink: false,
							offlineInstead: false,
							poll: false
						}
					});
				}
			});
		}, KEEPALIVE_MS);
		return () => clearInterval(keepTimer);
	});

	// Debounced copy of the draft text for a reload.
	$effect(() => {
		if (flow.step !== 'draft') return;
		const d = { photoId: flow.photoId, workspaceId: ws, text: flow.text, engine: flow.engine };
		clearTimeout(saveTimer);
		saveTimer = setTimeout(() => saveDraft(d), 500);
		return () => clearTimeout(saveTimer);
	});

	beforeNavigate((nav) => {
		// A reload or closing the tab keeps the draft; only in-app moves ask.
		if (finished || !photoId || nav.type === 'leave') return;
		if (!confirm(t('journal.photo.discardDraft'))) {
			nav.cancel();
			return;
		}
		finished = true;
		void deletePhoto(photoId).catch(() => undefined);
		clearDraft();
	});

	onDestroy(() => {
		destroyed = true;
		clearInterval(keepTimer);
		clearTimeout(saveTimer);
		releaseUrl();
	});

	async function downscale(file: File): Promise<Blob> {
		const bitmap = await createImageBitmap(file, { imageOrientation: 'from-image' });
		const { width, height } = scaledSize(bitmap.width, bitmap.height, DOWNSCALE_EDGE);
		const canvas = document.createElement('canvas');
		canvas.width = width;
		canvas.height = height;
		const ctx = canvas.getContext('2d');
		if (!ctx) throw new Error('no canvas');
		ctx.drawImage(bitmap, 0, 0, width, height);
		bitmap.close();
		const blob = await new Promise<Blob | null>((ok) => canvas.toBlob(ok, 'image/jpeg', 0.9));
		if (!blob) throw new Error('encode failed');
		return blob;
	}

	async function onPick(e: Event): Promise<void> {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		input.value = '';
		if (!file) return;
		pickError = '';
		let body: Blob = file;
		if (needsDownscale(file)) {
			try {
				body = await downscale(file);
			} catch {
				pickError = t('apiError.unsupportedImage');
				return;
			}
		}
		dispatch({ type: 'picked' });
		try {
			const { photoId: id } = await uploadPhoto(ws, body);
			dispatch({ type: 'uploaded', photoId: id });
			await showPhotoFor(id);
		} catch (err) {
			dispatch({ type: 'failed', view: aiErrorView(err, 'transcribe') });
		}
	}

	async function read(which: Engine): Promise<void> {
		const id = photoId;
		if (!id) return;
		engine = which;
		lastEngine = which;
		dispatch({ type: 'read', engine: which });
		const asVertical = which === 'offline' && vertical && !verticalUi.disabled;
		try {
			const res = await transcribe(ws, id, which, asVertical ? 'vertical' : undefined);
			originalText = res.text;
			dispatch({ type: 'readDone', text: res.text, unreadable: res.unreadable });
		} catch (err) {
			const view = transcribeErrorView(err, asVertical);
			dispatch({ type: 'failed', view });
			// "Read offline instead": the choice moves to offline, so the primary offers it.
			if (which === 'ai' && view.offlineInstead && offlineReason === null) engine = 'offline';
		}
	}

	async function save(): Promise<void> {
		if (flow.step !== 'draft' || saving) return;
		saving = true;
		saveError = '';
		const id = flow.photoId;
		try {
			const entry = newEntry('photo', session.zone.day());
			entry.text = flow.text;
			const saved = await saveEntry(ws, entry);
			const now = new Date();
			await recordJournalEvent(session.events, ws, saved.id, now).catch(() => undefined);
			dispatch({ type: 'saved' });
			if (destroyed) return;
			await goto(journalHref({ view: 'entry', id: saved.id }), { replace: true });
		} catch {
			saveError = t('journal.photo.saveFailed');
			saving = false;
			void id;
		}
	}

	function discard(): void {
		if (flow.step === 'draft' && flow.text !== originalText) {
			if (!confirm(t('journal.photo.discardChanges'))) return;
		}
		dispatch({ type: 'discarded' });
		void goto(journalHref({ view: 'list' }));
	}
</script>

<!-- #362 part 2 (JournalPhoto board): the head; the photo; "Read with" as an underline choice (Offline / AI) and one
     primary that reads with the chosen engine, its note under it; then the transcription as an underline field and
     Save as the one primary, Discard as red text. -->
<PageHead title={t('journal.photo.title')} back={journalHref({ view: 'list' })} backLabel={t('journal.photo.back')} />

{#if flow.step === 'pick' || (flow.step === 'error' && flow.photoId === null)}
	{#if flow.step === 'error'}
		<p class="error" role="alert">{flow.view.text}</p>
	{/if}
	<p class="hint">
		{t('journal.photo.intro')}
	</p>
	<!-- Two inputs: with `capture` a phone's chooser opens the camera only (no gallery), so the picker is its own
	     button. In the Android app both go through the WebView file chooser (system camera app / system picker);
	     a desktop browser ignores `capture` and opens its file dialog either way. -->
	<div class="picks">
		<label class="pick primary">
			<span class="face">{t('journal.photo.take')}</span>
			<input type="file" accept="image/jpeg,image/png,image/webp" capture="environment" onchange={onPick} />
		</label>
		<label class="pick">
			<span class="face">{t('journal.photo.choose')}</span>
			<input type="file" accept="image/jpeg,image/png,image/webp" onchange={onPick} />
		</label>
	</div>
	{#if pickError}<p class="error" role="alert">{pickError}</p>{/if}
{:else if flow.step === 'uploading'}
	<p role="status">{t('journal.photo.uploading')}</p>
{:else if flow.step === 'choose' || flow.step === 'reading' || flow.step === 'error'}
	{#if photoUrl}
		<img class="preview" src={photoUrl} alt={t('journal.photo.chosenAlt')} />
	{/if}
	{#if flow.step === 'reading'}
		<p role="status">{t('journal.photo.reading')}</p>
	{:else}
		{#if flow.step === 'error'}
			<p class="error" role="alert">{flow.view.text}</p>
			{#if flow.view.settingsLink}<p><a href="/settings?tab=ai">{t('journal.openAiSettings')}</a></p>{/if}
		{/if}
		<div class="read">
			{#if ai}
				<InlineChoice label={t('journal.photo.readWith')} bind:value={engine} options={engineOptions} />
			{/if}
			{#if verticalUi.shown && engine === 'offline'}
				<SwitchRow label={t('journal.photo.vertical')} bind:checked={vertical} disabled={verticalUi.disabled} />
				<p class="hint">{verticalUi.note}</p>
			{/if}
			<Button
				variant="primary"
				wide
				disabled={!canRead}
				aria-describedby="read-note"
				onclick={() => void read(engine)}
			>
				{engine === 'ai'
					? t('journal.photo.readAi')
					: offlineButtonLabel({
							failedEngine: lastEngine,
							offlineInstead: flow.step === 'error' && flow.view.offlineInstead
						})}
			</Button>
			<p id="read-note" class="hint">{readNote}</p>
		</div>
		<div class="foot">
			<Button variant="plain" tone="danger" onclick={discard}>{t('journal.photo.discardPhoto')}</Button>
		</div>
	{/if}
{:else if flow.step === 'draft'}
	<p class="notice" role="note">{t('journal.photo.draftNotice')}</p>
	{#if flow.expired}
		<p class="error" role="alert">
			{t('journal.photo.expired')}
		</p>
	{/if}
	{#if resumed}<p class="hint">{t('journal.photo.resumed')}</p>{/if}
	{#if flow.unreadable}<p class="hint" role="status">{t('journal.photo.noText')}</p>{/if}
	<div class="side">
		<div class="photo">
			<span class="toggle">
				<Button variant="plain" onclick={() => (showPhoto = !showPhoto)}>
					{showPhoto ? t('journal.photo.hide') : t('journal.photo.show')}
				</Button>
			</span>
			{#if showPhoto && photoUrl}
				<img class="preview" src={photoUrl} alt={t('journal.photo.checkAlt')} />
			{/if}
		</div>
		<div class="text">
			<Field
				label={t('journal.photo.transcription')}
				multiline
				lang={language}
				value={flow.text}
				oninput={(e) => dispatch({ type: 'edit', text: e.currentTarget.value })}
			/>
		</div>
	</div>
	{#if saveError}<p class="error" role="alert">{saveError}</p>{/if}
	<Button variant="primary" wide disabled={saving} onclick={save}>{t('journal.photo.save')}</Button>
	<div class="foot">
		<Button variant="plain" tone="danger" onclick={discard}>{t('journal.photo.discard')}</Button>
	</div>
{/if}

<style>
	p {
		margin: var(--space-2) 0;
	}

	.hint {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.error {
		color: var(--readable-bad);
	}

	/* The native input stays reachable for keyboards and screen readers; the label looks like the library's
	   buttons (Take a photo the one primary, Choose a photo the secondary). */
	.picks {
		display: grid;
		gap: var(--space-2);
		margin-top: var(--space-4);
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

	.preview {
		display: block;
		max-width: 100%;
		max-height: 50vh;
		object-fit: contain;
		border-radius: var(--radius);
	}

	.read {
		display: grid;
		gap: var(--space-2);
		margin-top: var(--space-3);
	}

	.notice {
		padding-inline-start: var(--space-3);
		border-inline-start: 3px solid var(--warn);
		font-weight: var(--weight-strong);
	}

	.side {
		display: grid;
		gap: var(--space-4);
		grid-template-columns: 1fr 1fr;
		align-items: start;
		margin-bottom: var(--space-4);
	}

	.text :global(textarea) {
		min-height: 14rem;
	}

	.toggle {
		display: none;
	}

	.foot {
		display: flex;
		justify-content: flex-end;
		margin-top: var(--space-4);
	}

	@media (max-width: 45rem) {
		.side {
			grid-template-columns: 1fr;
		}

		.toggle {
			display: block;
		}
	}
</style>
