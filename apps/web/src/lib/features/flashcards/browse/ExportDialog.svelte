<script lang="ts">
	// The card export sheet (#141, docs/contracts/export/; #360 DeckExport board): CSV or an Anki
	// package of the given rows, with or without the schedule and review
	// history. The server builds the file; this asks for the single-use link
	// and starts the download. It says which cards an Anki file leaves out,
	// that audio and pictures stay out, and what happens to the credits. Its third choice, Print or save as PDF,
	// opens the print view of the same rows instead (../print: a word list or a writing sheet); the sheet then
	// gives way to it, and closing the print view closes the export too.
	import { downloadCardExport } from '#lib/api/cardExport.ts';
	import { useSession } from '#lib/context/context.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatList } from '#lib/i18n/format.ts';
	import { Button, RadioList, Sheet, SwitchRow } from '#lib/ui/index.ts';
	import type { BrowseRow } from './browseRows';
	import { kindLabel } from './browseView';
	import PrintPortal from '../print/PrintPortal.svelte';
	import { writingSheetFits } from '../print/printSheet';
	import { MAX_EXPORT_CARDS, csvOnlyKinds, exportBody, type ExportFormat } from './exportRequest';

	let {
		open = $bindable(false),
		rows,
		workspaceId,
		generalDeck,
		onstarted
	}: {
		open?: boolean;
		rows: readonly BrowseRow[];
		workspaceId: number;
		generalDeck: string;
		onstarted?: () => void;
	} = $props();

	const session = useSession();
	let format = $state<ExportFormat | 'print'>('csv');
	let printing = $state(false);
	// The button that opened the export (focused as the sheet mounts): the print view gives focus back to it.
	const opener = document.activeElement instanceof HTMLElement ? document.activeElement : null;
	let scheduling = $state(false);
	let busy = $state(false);
	let error = $state('');

	const left = $derived(csvOnlyKinds(rows));
	const ankiEmpty = $derived(format === 'apkg' && left.count === rows.length);
	const tooMany = $derived(format !== 'print' && rows.length > MAX_EXPORT_CARDS);
	const language = $derived(session.workspaces.list.find((w) => w.id === workspaceId)?.language ?? '');
	const title = $derived(t('flashcards.browse.export.title', { count: rows.length }));

	async function start(): Promise<void> {
		if (busy || ankiEmpty || tooMany || rows.length === 0) return;
		if (format === 'print') {
			printing = true;
			return;
		}
		const fileFormat = format;
		busy = true;
		error = '';
		try {
			await downloadCardExport(exportBody(rows, { workspaceId, format: fileFormat, scheduling, generalDeck }));
			open = false;
			onstarted?.();
		} catch (err) {
			error = errorText(err, t('flashcards.browse.export.failed'));
		} finally {
			busy = false;
		}
	}
</script>

{#if printing}
	<PrintPortal
		{rows}
		{language}
		returnFocus={opener}
		onclose={() => {
			printing = false;
			open = false;
		}}
	/>
{:else}<Sheet bind:open label={title} {title}>
		<form
			class="export"
			onsubmit={(e) => {
				e.preventDefault();
				void start();
			}}
		>
			<RadioList
				label={t('flashcards.browse.export.format')}
				bind:value={format}
				options={[
					{
						value: 'csv',
						label: t('flashcards.browse.export.csv'),
						sub: t('flashcards.browse.export.csvHint')
					},
					{
						value: 'apkg',
						label: t('flashcards.browse.export.apkg'),
						sub: t('flashcards.browse.export.apkgHint')
					},
					{
						value: 'print',
						label: t('flashcards.browse.export.print'),
						sub: writingSheetFits(language)
							? t('flashcards.browse.export.printHint')
							: t('flashcards.browse.export.printHintWords')
					}
				]}
			/>
			{#if format !== 'print'}
				<SwitchRow
					label={t('flashcards.browse.export.scheduling')}
					sub={t('flashcards.browse.export.schedulingHint')}
					bind:checked={scheduling}
				/>
			{/if}

			{#if format === 'apkg' && ankiEmpty}
				<p class="note warn" data-export-note>{t('flashcards.browse.export.noAnki')}</p>
			{:else if format === 'apkg' && left.count > 0}
				<p class="note warn" data-export-note>
					{t('flashcards.browse.export.csvOnly', {
						count: left.count,
						kinds: formatList(left.kinds.map(kindLabel))
					})}
				</p>
			{/if}
			{#if tooMany}
				<p class="note warn">{t('flashcards.browse.export.tooMany', { count: MAX_EXPORT_CARDS })}</p>
			{/if}
			{#if format !== 'print'}
				<p class="note">{t('flashcards.browse.export.media')}</p>
				<p class="note">{t('flashcards.browse.export.sources')}</p>
			{/if}
			{#if busy}
				<p class="note" role="status">{t('flashcards.browse.export.working')}</p>
			{/if}
			{#if error}
				<p class="error" role="alert">{error}</p>
			{/if}
			<Button
				variant="primary"
				wide
				type="submit"
				{busy}
				disabled={busy || ankiEmpty || tooMany || rows.length === 0}
				data-export-confirm
			>
				{format === 'print'
					? t('flashcards.browse.export.printConfirm')
					: t('flashcards.browse.export.confirm')}
			</Button>
		</form>
	</Sheet>{/if}

<style>
	.export {
		display: grid;
		gap: var(--space-3);
		min-width: 0;
	}
	.note {
		margin: 0;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.warn {
		color: var(--text);
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
		font-weight: var(--weight-strong);
		overflow-wrap: anywhere;
	}
</style>
