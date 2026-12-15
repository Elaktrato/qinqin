<script lang="ts">
	// Import your own text (#69, docs/contracts/library/README.md "Importing your own text"): paste, a file or a web
	// address; Next asks the server for a preview (title, language, format, chapters), the confirm step lets the
	// title be changed and imports. The input is sent again for the import: the server keeps nothing in between.
	// A PDF chosen in the File tab (#469) is read on this device first (pdf/PdfImport); its pages' text then goes
	// through the same check step, and the PDF itself is kept on this device beside the book (pdf/bookPdfs).
	import { tick } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, Row, SectionHeading, Tabs } from '#lib/ui/index.ts';
	import { importText, previewImport, type ImportKind, type ImportPreview } from '#lib/api/library.ts';
	import type { Book } from '#lib/api/types.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { apiErrorMessage } from './errors';
	import { bookHref } from './route';
	import { IMPORT_ACCEPT, formatLabel, importProblem, languageConflict } from './textImport';
	import { useSession } from '#lib/context/context.ts';
	import { deviceIndexedDB } from './deviceFiles';
	import { bookPdfStore } from './pdf/bookPdfs';
	import { PDF_ACCEPT, isPdfFile, type PdfPayload } from './pdf/pdfText';

	let {
		workspaceId,
		language,
		onimported
	}: {
		workspaceId: number;
		/** The workspace's language: imported books must be in it. */
		language: string;
		onimported: (book: Book) => void;
	} = $props();

	/** How many chapter titles the confirm step lists. */
	const SHOWN = 5;

	let tab = $state('paste');
	const kind = $derived(tab as ImportKind);
	let text = $state('');
	let file = $state<File | undefined>(undefined);
	let url = $state('');
	let title = $state('');
	let preview = $state<ImportPreview | null>(null);
	let busy = $state(false);
	let error = $state('');
	let added = $state<Book | null>(null);
	let fileInput = $state<HTMLInputElement | undefined>(undefined);
	let confirmHeading = $state<HTMLElement | undefined>(undefined);
	const session = useSession();
	/** The PDF being added, and its pages' text once read (#469). */
	let pdfFile = $state.raw<File | null>(null);
	let pdfPages = $state.raw<PdfPayload | null>(null);

	const tabs = $derived([
		{ id: 'paste', label: t('reader.import.tab.paste') },
		{ id: 'file', label: t('reader.import.tab.file') },
		{ id: 'url', label: t('reader.import.tab.url') }
	]);
	const conflict = $derived(preview ? languageConflict(preview, language) : '');
	const format = $derived.by(() => {
		if (!preview) return '';
		const name = formatLabel(preview.format);
		return preview.encoding && preview.encoding !== 'UTF-8'
			? t('reader.import.withEncoding', { format: name, encoding: preview.encoding })
			: name;
	});

	function input() {
		if (pdfFile && pdfPages) return { kind: 'pdf' as const, workspaceId, file: pdfFile, pages: pdfPages };
		return { kind, workspaceId, text, file, url: url.trim() };
	}

	async function next(): Promise<void> {
		error = '';
		added = null;
		const problem = importProblem({ kind, text, file, url });
		if (problem) {
			error = problem;
			return;
		}
		if (kind === 'file' && file && isPdfFile(file)) {
			pdfPages = null;
			pdfFile = file;
			return;
		}
		await showPreview();
	}

	/** The check step of what the panel holds (a PDF's pages once read). */
	async function showPreview(): Promise<void> {
		error = '';
		busy = true;
		try {
			const p = await previewImport(input());
			preview = p;
			title = p.title;
			await tick();
			confirmHeading?.focus();
		} catch (err) {
			error = apiErrorMessage(err, kind === 'file' ? 'fileImport' : 'textImport');
		} finally {
			busy = false;
		}
	}

	function pdfReady(pages: PdfPayload): void {
		pdfPages = pages;
		void showPreview();
	}

	function pdfBack(): void {
		pdfFile = null;
		pdfPages = null;
		error = '';
	}

	async function commit(): Promise<void> {
		error = '';
		busy = true;
		try {
			const book = await importText({ ...input(), title: title.trim() });
			// The PDF stays on this device beside its book, to show its pages (never uploaded).
			if (pdfFile && session.user !== null)
				await bookPdfStore({ indexedDB: deviceIndexedDB(), user: session.user }).put(
					book.id,
					pdfFile,
					new Date()
				);
			pdfFile = null;
			pdfPages = null;
			added = book;
			preview = null;
			text = '';
			file = undefined;
			url = '';
			if (fileInput) fileInput.value = '';
			onimported(book);
		} catch (err) {
			error = apiErrorMessage(err, kind === 'file' ? 'fileImport' : 'textImport');
		} finally {
			busy = false;
		}
	}

	function back(): void {
		preview = null;
		error = '';
	}

	function onFile(event: Event): void {
		file = (event.currentTarget as HTMLInputElement).files?.[0];
		error = '';
	}
</script>

<div class="import">
	{#if preview}
		<!-- The check step (ImportConfirm board): the title to keep, what was read as info rows, the chapters under
		     their count, one primary that adds the text. -->
		<section class="confirm" aria-labelledby="import-confirm-heading">
			<h3 id="import-confirm-heading" class="visually-hidden" tabindex="-1" bind:this={confirmHeading}>
				{t('reader.import.confirmHeading')}
			</h3>
			<Field label={t('reader.import.titleLabel')} bind:value={title} lang={preview.language} maxlength={200} />
			<div role="list" aria-label={t('reader.import.facts')}>
				<div role="listitem">
					<Row label={t('reader.import.languageTerm')} value={languageLabel(preview.language)} />
				</div>
				<div role="listitem"><Row label={t('reader.import.formatTerm')} value={format} /></div>
				<div role="listitem">
					<Row
						label={t('reader.import.sizeTerm')}
						value={t('reader.import.characters', { count: preview.characters })}
					/>
				</div>
			</div>
			<SectionHeading
				id="import-chapters-heading"
				text={t('reader.library.chapters', { count: preview.chapterCount })}
				level={4}
			/>
			<ol class="chapters" lang={preview.language} aria-labelledby="import-chapters-heading">
				{#each preview.chapters.slice(0, SHOWN) as chapter, i (i)}
					<li>{chapter.title || t('reader.chapter', { n: i + 1 })}</li>
				{/each}
			</ol>
			{#if preview.chapterCount > SHOWN}
				<p class="more">{t('reader.import.moreChapters', { count: preview.chapterCount - SHOWN })}</p>
			{/if}
			{#if conflict}
				<p class="error" role="alert">{conflict}</p>
			{/if}
			<Button variant="primary" wide {busy} disabled={busy || !!conflict} onclick={commit}>
				{t('reader.import.import')}
			</Button>
			<Button variant="plain" disabled={busy} onclick={back}>{t('common.action.back')}</Button>
		</section>
	{/if}
	{#if pdfFile}
		<!-- Loaded only for a PDF, so the panel's own code stays small (pdf.js itself loads later, from its folder). -->
		<div hidden={!!preview}>
			{#await import('./pdf/PdfImport.svelte') then { default: PdfImport }}
				<PdfImport file={pdfFile} {workspaceId} {language} onready={pdfReady} onback={pdfBack} />
			{/await}
		</div>
	{:else if !preview}
		<Tabs label={t('reader.import.tabs')} {tabs} bind:selected={tab} onselect={() => (error = '')}>
			{#snippet panel(id: string)}
				<div class="panel">
					{#if id === 'paste'}
						<Field
							label={t('reader.import.textLabel')}
							hint={t('reader.import.textHint')}
							multiline
							bind:value={text}
							lang={language}
						/>
					{:else if id === 'file'}
						<input
							bind:this={fileInput}
							class="visually-hidden"
							type="file"
							accept={`${IMPORT_ACCEPT},${PDF_ACCEPT}`}
							aria-label={t('reader.import.fileLabel')}
							onchange={onFile}
							disabled={busy}
						/>
						<div class="row">
							<Button disabled={busy} onclick={() => fileInput?.click()}>
								{t('reader.import.chooseFile')}
							</Button>
							{#if file}<span class="chosen">
									{t('reader.import.chosenFile', { name: file.name })}
								</span>{/if}
						</div>
						<p class="hint">{t('reader.import.fileHint')}</p>
					{:else}
						<Field
							label={t('reader.import.urlLabel')}
							hint={t('reader.import.urlHint')}
							type="url"
							inputmode="url"
							autocomplete="url"
							bind:value={url}
						/>
					{/if}
				</div>
			{/snippet}
		</Tabs>
		<Button variant="primary" wide {busy} disabled={busy} onclick={next}>{t('reader.import.next')}</Button>
	{/if}

	<p class="status" role="status" aria-live="polite">
		{#if busy}{preview ? t('reader.import.importing') : t('reader.import.reading')}{:else if added}{t(
				'reader.library.added',
				{ title: added.title }
			)}
			<a href={bookHref(added.id, 0)}>{t('reader.import.read')}</a>{/if}
	</p>
	{#if error && !conflict}
		<p class="error" role="alert">{error}</p>
	{/if}
</div>

<style>
	.import {
		display: grid;
		gap: var(--space-3);
		min-width: 0;
	}

	.panel {
		display: grid;
		gap: var(--space-2);
		padding-block: var(--space-3);
		min-width: 0;
	}

	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}

	.chosen {
		overflow-wrap: anywhere;
		min-width: 0;
	}

	.hint,
	.more {
		margin: 0;
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.confirm {
		display: grid;
		gap: var(--space-3);
		min-width: 0;
	}
	/* The gap and the heading's margin make its 1rem step to the chapters. */
	.confirm > :global(.section-heading) {
		margin-bottom: var(--space-1);
	}

	/* The chapters as hairline rows (no numbers: their titles are the book's). */
	.chapters {
		margin: 0;
		padding: 0;
		list-style: none;
		overflow-wrap: anywhere;
	}
	.chapters li {
		padding-block: var(--space-2);
		border-bottom: 1px solid var(--hair);
		font-weight: var(--weight-strong);
	}

	.error {
		margin: 0;
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
