<script lang="ts">
	// Adding a PDF (#469), inside the import panel's File tab: the PDF is read on this device page by page (a progress
	// line, Cancel); its scanned pages are read one by one with this server's text recognition or the person's AI (the
	// photo lookup's engines and consent), each page's picture beside its text, which can be corrected; then the
	// pages' text goes to the panel's usual check step (onready). The PDF stays on the device (pdfImportFlow).
	import { onDestroy, onMount } from 'svelte';
	import { useApp } from '#lib/context/context.ts';
	import { aiOn } from '#lib/features/index.ts';
	import { t } from '#lib/i18n/index.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import {
		getReadingCapabilities,
		recognizePhoto,
		type Engine,
		type ReadingCapabilities
	} from '#lib/recognize/recognize.ts';
	import { defaultEngine, readError, verticalChoice } from '#lib/search/photo/photoLookup.ts';
	import { Button, InlineChoice, Notice, ProgressLine, StateNote, SwitchRow } from '#lib/ui/index.ts';
	import PdfScans from './PdfScans.svelte';
	import { PdfImportFlow } from './pdfImportFlow.svelte';
	import { problemText, scannedIntro, scanNote } from './pdfImport';
	import { openPdf, readPages, renderPage } from './pdfjs';
	import type { PdfPayload } from './pdfText';

	let {
		file,
		workspaceId,
		language,
		onready,
		onback
	}: {
		file: File;
		workspaceId: number;
		/** The workspace's language: what the text recognition reads. */
		language: string;
		/** The pages can go to the check step. */
		onready: (payload: PdfPayload) => void;
		/** Back to choosing a file. */
		onback: () => void;
	} = $props();

	const app = useApp();
	const uid = $props.id();
	const flow = new PdfImportFlow({
		open: (data) => openPdf(data),
		read: readPages,
		render: renderPage,
		recognize: (image, opts, signal) => recognizePhoto(workspaceId, image, opts, signal)
	});

	let engine = $state<Engine>('offline');
	// With the learner's AI switch off (Settings → Features) the pages are read offline only.
	const ai = $derived(aiOn(app.session?.features.list ?? []));
	$effect(() => {
		if (!ai) engine = 'offline';
	});
	let vertical = $state(false);
	let caps = $state.raw<ReadingCapabilities | null>(null);
	const online = $derived(app.offline.online);
	const note = $derived(scanNote(caps, engine, languageLabel(language)));
	const verticalUi = $derived(verticalChoice(language, engine, caps));
	const failure = $derived(flow.readError === null ? null : readError(flow.readError));
	const engineOptions = [
		{ value: 'offline', label: t('search.photo.engineOffline') },
		{ value: 'ai', label: t('search.photo.engineAi') }
	];

	onMount(() => {
		void flow.start(file).then(() => {
			if (flow.step === 'ready') onready(flow.payload());
		});
	});

	// What the text recognition can use here, once there are scanned pages to read.
	$effect(() => {
		if (flow.step !== 'scanned' || !online || caps !== null) return;
		const abort = new AbortController();
		getReadingCapabilities(workspaceId, abort.signal).then(
			(found) => {
				if (abort.signal.aborted) return;
				engine = ai ? defaultEngine(found) : 'offline';
				caps = found;
			},
			() => undefined
		);
		return () => abort.abort();
	});

	function recognise(): void {
		if (!note.ok) return;
		const layout = verticalUi.shown && !verticalUi.disabled && vertical ? 'vertical' : undefined;
		void flow.recognise({ engine, layout });
	}

	onDestroy(() => void flow.close());
</script>

<section class="pdf-import" aria-labelledby="{uid}-heading">
	<h3 id="{uid}-heading" class="visually-hidden">{t('reader.pdf.heading', { name: file.name })}</h3>
	<p class="hint">{t('reader.pdf.privacy')}</p>

	{#if flow.step === 'reading'}
		<ProgressLine
			label={t('reader.pdf.reading')}
			value={flow.done}
			max={Math.max(1, flow.total)}
			text={flow.total ? t('reader.pdf.pageOf', { page: flow.done, count: flow.total }) : ''}
			showText={flow.total > 0}
		/>
		<div class="quiet"><Button variant="plain" onclick={onback}>{t('common.action.cancel')}</Button></div>
	{:else if flow.step === 'failed'}
		<StateNote
			kind="error"
			layout="inline"
			level={4}
			text={problemText(flow.problem)}
			action={{ label: t('reader.pdf.another'), onclick: onback }}
		/>
	{:else if flow.step === 'ready'}
		<!-- Back from the check step (or after a refused preview): the pages are read; Next checks them again. -->
		<div class="next">
			<Button variant="primary" wide onclick={() => onready(flow.payload())}>{t('reader.import.next')}</Button>
			<Button variant="plain" onclick={onback}>{t('common.action.back')}</Button>
		</div>
	{:else if flow.step === 'scanned'}
		<p>{scannedIntro(flow.scanned.length, flow.pages.length)}</p>
		{#if flow.recognising}
			<ProgressLine
				label={t('reader.pdf.recognising')}
				value={flow.done}
				max={Math.max(1, flow.total)}
				text={t('reader.pdf.scanOf', { page: flow.done, count: flow.total })}
				showText
			/>
			<div class="quiet"><Button variant="plain" onclick={() => flow.stop()}>{t('reader.pdf.stop')}</Button></div>
		{:else if flow.unread.length > 0}
			{#if failure?.offline}
				<Notice title={t('search.photo.offlineTitle')} text={failure.text} />
			{:else if failure}
				<p class="error" role="alert">{failure.text}</p>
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
				<Button variant="primary" wide disabled={!note.ok} aria-describedby="{uid}-note" onclick={recognise}>
					{t('reader.pdf.readPages', { count: flow.unread.length })}
				</Button>
				<p class="hint" id="{uid}-note">{note.text}</p>
			</div>
		{/if}
		<PdfScans {flow} />
		{#if !flow.recognising}
			<div class="next">
				<Button
					variant={flow.unread.length === 0 ? 'primary' : 'plain'}
					wide={flow.unread.length === 0}
					disabled={!flow.sendable}
					onclick={() => onready(flow.payload())}
				>
					{flow.unread.length === 0 ? t('reader.import.next') : t('reader.pdf.without')}
				</Button>
				<Button variant="plain" onclick={onback}>{t('common.action.back')}</Button>
			</div>
		{/if}
	{/if}
</section>

<style>
	.pdf-import {
		display: grid;
		gap: var(--space-3);
		min-width: 0;
	}

	p {
		margin: 0;
	}

	.hint {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}

	.read {
		display: grid;
		gap: var(--space-2);
		max-width: 26rem;
	}

	.quiet {
		justify-self: start;
	}

	.next {
		display: grid;
		gap: var(--space-2);
		justify-items: start;
	}

	.next > :global(.wide) {
		justify-self: stretch;
	}
</style>
