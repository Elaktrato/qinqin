<script lang="ts">
	// The card export dialog (#141, docs/contracts/export/): CSV or an Anki
	// package of the given rows, with or without the schedule and review
	// history. The server builds the file; this asks for the single-use link
	// and starts the download. It says which cards an Anki file leaves out,
	// that audio and pictures stay out, and what happens to the credits.
	import { downloadCardExport } from '#lib/api/cardExport.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatList } from '#lib/i18n/format.ts';
	import { Button, Dialog } from '#lib/ui/index.ts';
	import type { BrowseRow } from './browseRows';
	import { kindLabel } from './browseView';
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

	let format = $state<ExportFormat>('csv');
	let scheduling = $state(false);
	let busy = $state(false);
	let error = $state('');

	const left = $derived(csvOnlyKinds(rows));
	const ankiEmpty = $derived(format === 'apkg' && left.count === rows.length);
	const tooMany = $derived(rows.length > MAX_EXPORT_CARDS);

	async function start(): Promise<void> {
		if (busy || ankiEmpty || tooMany || rows.length === 0) return;
		busy = true;
		error = '';
		try {
			await downloadCardExport(exportBody(rows, { workspaceId, format, scheduling, generalDeck }));
			open = false;
			onstarted?.();
		} catch (err) {
			error = errorText(err, t('flashcards.browse.export.failed'));
		} finally {
			busy = false;
		}
	}
</script>

<Dialog bind:open title={t('flashcards.browse.export.title', { count: rows.length })} dismissible={!busy}>
	<form
		id="export-dialog"
		class="export"
		onsubmit={(e) => {
			e.preventDefault();
			void start();
		}}
	>
		<fieldset>
			<legend>{t('flashcards.browse.export.format')}</legend>
			<label class="choice">
				<input type="radio" name="export-format" value="csv" bind:group={format} data-export-format="csv" />
				<span>
					<span class="name">{t('flashcards.browse.export.csv')}</span>
					<span class="hint">{t('flashcards.browse.export.csvHint')}</span>
				</span>
			</label>
			<label class="choice">
				<input type="radio" name="export-format" value="apkg" bind:group={format} data-export-format="apkg" />
				<span>
					<span class="name">{t('flashcards.browse.export.apkg')}</span>
					<span class="hint">{t('flashcards.browse.export.apkgHint')}</span>
				</span>
			</label>
		</fieldset>

		<label class="choice">
			<input type="checkbox" bind:checked={scheduling} data-export-scheduling />
			<span>
				<span class="name">{t('flashcards.browse.export.scheduling')}</span>
				<span class="hint">{t('flashcards.browse.export.schedulingHint')}</span>
			</span>
		</label>

		{#if format === 'apkg' && ankiEmpty}
			<p class="note warn" data-export-note>{t('flashcards.browse.export.noAnki')}</p>
		{:else if format === 'apkg' && left.count > 0}
			<p class="note warn" data-export-note>
				{t('flashcards.browse.export.csvOnly', { count: left.count, kinds: formatList(left.kinds.map(kindLabel)) })}
			</p>
		{/if}
		{#if tooMany}
			<p class="note warn">{t('flashcards.browse.export.tooMany', { count: MAX_EXPORT_CARDS })}</p>
		{/if}
		<p class="note">{t('flashcards.browse.export.media')}</p>
		<p class="note">{t('flashcards.browse.export.sources')}</p>
		{#if busy}
			<p class="note" role="status">{t('flashcards.browse.export.working')}</p>
		{/if}
		{#if error}
			<p class="error" role="alert">{error}</p>
		{/if}
	</form>
	{#snippet actions()}
		<Button onclick={() => (open = false)} disabled={busy}>{t('common.action.cancel')}</Button>
		<Button variant="primary" type="submit" form="export-dialog" disabled={busy || ankiEmpty || tooMany || rows.length === 0} data-export-confirm
			>{t('flashcards.browse.export.confirm')}</Button
		>
	{/snippet}
</Dialog>

<style>
	.export {
		display: grid;
		gap: var(--space-3, 0.75rem);
		min-width: 0;
	}

	fieldset {
		display: grid;
		gap: var(--space-2, 0.5rem);
		margin: 0;
		padding: 0;
		border: 0;
		min-width: 0;
	}

	legend {
		font-weight: var(--weight-strong, 600);
		margin-bottom: var(--space-1, 0.25rem);
	}

	.choice {
		display: flex;
		align-items: flex-start;
		gap: 0.6rem;
		min-height: 2.75rem;
		cursor: pointer;
	}

	.choice input {
		flex: none;
		width: 1.25rem;
		height: 1.25rem;
		margin: 0.1rem 0 0;
	}

	.choice > span {
		display: grid;
		gap: 0.1rem;
		min-width: 0;
	}

	.name {
		overflow-wrap: anywhere;
	}

	.hint,
	.note {
		margin: 0;
		font-size: 0.85rem;
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}

	.warn {
		color: var(--text);
		padding-inline-start: var(--space-2, 0.5rem);
		border-inline-start: 3px solid var(--warn);
	}

	.error {
		margin: 0;
		color: var(--readable-bad);
		font-weight: 600;
		padding-inline-start: var(--space-2, 0.5rem);
		border-inline-start: 3px solid var(--bad);
		overflow-wrap: anywhere;
	}
</style>
