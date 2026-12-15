<script lang="ts">
	// The "Keep on this device" switch of one dictionary (#455), for the dictionary screens and Settings → App: on
	// downloads it now, off deletes it from this device. The sub line names the size (the download and about how much
	// it takes on this device) or the progress; when the browser's free quota is smaller, a calm note says so, and
	// keeping stays possible. On a metered connection a waiting update shows as "Update available (size)" (owner
	// ruling 3). Hidden where the browser has no IndexedDB or the catalogue does not list the dictionary (the person
	// may not see it).
	import { onMount } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { useApp, useSession } from '#lib/context/context.ts';
	import { dictionaryKey } from '#lib/offline/offline.svelte.ts';
	import { Button, SwitchRow } from '#lib/ui/index.ts';
	import { formatApproxBytes, formatBytes } from './install';
	import { keepView } from './keepOfflineView';

	let { id, label }: { id: number; label?: string } = $props();

	const app = useApp();
	const offline = useSession().offlineDictionaries;
	const row = $derived(offline.row(id));
	const kept = $derived(offline.keptRecord(id));
	const view = $derived(keepView(kept, row, offline.progress[dictionaryKey(id)], offline.free));
	const userId = $derived(app.auth.user?.id ?? null);

	onMount(() => {
		void offline.load();
		if (offline.catalogue === null) void offline.refreshCatalogue();
	});

	function toggle(on: boolean): void {
		if (userId === null) return;
		if (on && row !== undefined) void offline.keep(row, userId);
		else if (!on) void offline.remove(id);
	}
</script>

{#if offline.supported && (row !== undefined || kept !== undefined)}
	<SwitchRow
		label={label ?? t('pwa.dictionaries.keep')}
		sub={view.sub}
		checked={view.checked}
		disabled={userId === null}
		onchange={toggle}
	/>
	{#if view.low && offline.free !== null}
		<p class="low">{t('pwa.dictionaries.lowSpace', { free: formatApproxBytes(offline.free) })}</p>
	{/if}
	{#if view.update !== null}
		<p class="update">
			<Button variant="plain" onclick={() => userId !== null && void offline.updateNow(userId)}>
				{t('pwa.dictionaries.updateAvailable', { size: formatBytes(view.update) })}
			</Button>
		</p>
	{/if}
{/if}

<style>
	.update {
		margin: var(--space-1) 0 0;
	}

	.low {
		margin: var(--space-1) 0 0;
		color: var(--readable-muted);
	}
</style>
