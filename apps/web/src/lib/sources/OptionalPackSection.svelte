<script lang="ts">
	// A Sources page block that exists only while a pack of its kind is installed: the pack table and notes, or the
	// load error with a retry. An optional notice paragraph goes in children.
	import type { Snippet } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Section } from '#lib/ui/index.ts';
	import PackTableView from '#lib/sources/PackTableView.svelte';
	import PackNotes from '#lib/sources/PackNotes.svelte';
	import type { PackTable } from '#lib/sources/sections.ts';

	let {
		title,
		headingId,
		view,
		error,
		onretry,
		children
	}: {
		title: string;
		headingId: string;
		view: { show: boolean; table: PackTable };
		error: string;
		onretry: () => void;
		children?: Snippet;
	} = $props();
</script>

{#if view.show}
	<Section {title} {headingId}>
		{#if error}
			<p class="error" role="alert">{error}</p>
			<Button onclick={onretry}>{t('sources.retry')}</Button>
		{:else}
			<PackTableView table={view.table} labelledBy={headingId} />
			<PackNotes table={view.table} />
		{/if}
		{@render children?.()}
	</Section>
{/if}

<style>
	.error {
		margin: 0 0 var(--space-2);
		color: var(--readable-bad);
		font-weight: 600;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
