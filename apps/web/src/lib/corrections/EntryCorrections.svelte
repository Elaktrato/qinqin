<script lang="ts">
	// The corrections part of the entry page (#333): the dictionary corrections applied to the entry, each labelled
	// "corrected on this server" or "corrected in <group>" with Report (an added example shows its text), and the
	// way to suggest one; `?suggest=<kind>` (from a personal edit) opens the form with that kind.
	//
	// API: <EntryCorrections entry onsent? />
	import { page } from '$app/state';
	import { CORRECTION_KINDS, type CorrectionKind } from '#lib/api/corrections.ts';
	import type { AppliedCorrection, Entry } from '#lib/api/types.ts';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import ReportDialog from '#lib/safety/ReportDialog.svelte';
	import { Button, Section } from '#lib/ui/index.ts';
	import SuggestCorrection from './SuggestCorrection.svelte';
	import { kindLabel, scopeLabel } from './labels';

	let { entry }: { entry: Entry } = $props();

	const asked = page.url.searchParams.get('suggest');
	let open = $state<CorrectionKind | null>(
		CORRECTION_KINDS.includes(asked as CorrectionKind) ? (asked as CorrectionKind) : null
	);
	let reporting = $state<AppliedCorrection | null>(null);
	let notice = $state('');
	const applied = $derived(entry.corrections ?? []);
</script>

<Section title={t('entry.corrections.title')}>
	{#if applied.length > 0}
		<ul class="applied" aria-label={t('entry.corrections.applied')}>
			{#each applied as c (c.id)}
				<li>
					<span class="what">{kindLabel(c.kind)} · {scopeLabel(c.group)}</span>
					{#if c.example}
						<span class="example">
							<span lang={studyLang(entry.language)}>{c.example.text}</span>{#if c.example.translation}
								— {c.example.translation}{/if}
						</span>
					{/if}
					<Button variant="plain" onclick={() => (reporting = c)}>{t('entry.corrections.report')}</Button>
				</li>
			{/each}
		</ul>
	{/if}
	{#if open}
		<SuggestCorrection
			{entry}
			initialKind={open}
			onclose={(sent) => {
				open = null;
				notice = sent ? t('entry.corrections.form.sent') : '';
			}}
		/>
	{:else}
		<p class="actions">
			<Button onclick={() => (open = 'reading')}>{t('entry.corrections.suggest')}</Button>
			<a href="/corrections">{t('entry.corrections.mine')}</a>
		</p>
	{/if}
	<p class="notice" role="status">{notice}</p>
</Section>

{#if reporting}
	<ReportDialog
		target={{ kind: 'correction', id: reporting.id }}
		name={t('entry.corrections.reportName')}
		groupId={reporting.group?.id}
		onclose={(done) => {
			reporting = null;
			if (done.sent) notice = t('safety.report.sent');
		}}
	/>
{/if}

<style>
	.applied {
		list-style: none;
		margin: 0 0 var(--space-3);
		padding: 0;
		display: grid;
		gap: var(--space-2);
	}

	.applied li {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: baseline;
	}

	.what {
		color: var(--readable-muted);
	}

	.example {
		overflow-wrap: anywhere;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-3);
		align-items: center;
		margin: 0;
	}

	.notice:empty {
		display: none;
	}
</style>
