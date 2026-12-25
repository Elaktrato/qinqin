<script lang="ts" generics="T">
	// One Sources page block for a pack type whose packs carry plain credits (word families, words that go together):
	// it loads the list itself and shows the table with each pack's notice. It draws nothing while no pack is
	// installed, and the error with a retry when the list fails to load.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { Button, Section } from '#lib/ui/index.ts';
	import { t } from '#lib/i18n/index.ts';
	import PackNotes from './PackNotes.svelte';
	import PackTableView from './PackTableView.svelte';
	import type { PackTable } from './sections';

	let {
		title,
		headingId,
		errorMessage,
		load,
		section
	}: {
		title: string;
		headingId: string;
		errorMessage: string;
		load: () => Promise<T[]>;
		section: (list: T[], error: string) => { show: boolean; table: PackTable };
	} = $props();

	let list = $state<T[]>([]);
	let error = $state('');
	const view = $derived(section(list, error));

	async function reload(): Promise<void> {
		error = '';
		try {
			list = await load();
		} catch (err) {
			list = [];
			error = errorText(err, errorMessage);
		}
	}

	onMount(() => {
		void reload();
	});
</script>

{#if view.show}
	<Section {title} {headingId}>
		{#if error}
			<p class="error" role="alert">{error}</p>
			<Button onclick={reload}>{t('sources.retry')}</Button>
		{:else}
			<PackTableView table={view.table} labelledBy={headingId} />
			<PackNotes table={view.table} />
		{/if}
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
