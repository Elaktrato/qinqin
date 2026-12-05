<script lang="ts">
	// Admin → Storage (#318): the group and personal dictionaries, metadata only — scope, owner, name, language,
	// size and date. Their content is their owners' alone: no glosses, no licence texts, no remove action here.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { listAdminScopedDictionaries, type AdminScopedDictionary } from '#lib/api/dictionaries.ts';
	import { formatSize } from './storageView';
	import { formatDate } from '#lib/i18n/format.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Section } from '#lib/ui/index.ts';

	let list = $state<AdminScopedDictionary[] | null>(null);
	let error = $state('');

	onMount(async () => {
		try {
			list = await listAdminScopedDictionaries();
		} catch (err) {
			error = errorText(err, t('packs.scoped.loadError'));
		}
	});

	function owner(d: AdminScopedDictionary): string {
		return d.scope === 'group'
			? t('admin.storage.dictionaries.ownerGroup', { name: d.groupName ?? '' })
			: t('admin.storage.dictionaries.ownerUser', { name: d.username ?? '' });
	}
</script>

<Section title={t('admin.storage.dictionaries.title')}>
	<p class="hint">{t('admin.storage.dictionaries.hint')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if list}
		{#if list.length === 0}
			<p class="hint">{t('admin.storage.dictionaries.empty')}</p>
		{:else}
			<ul data-testid="admin-scoped-dictionaries">
				{#each list as d (d.id)}
					<li>
						<span>{d.name} · {owner(d)}</span>
						<span class="size">{languageLabel(d.language)} · {formatSize(d.bytes)} · {formatDate(d.updatedAt)}</span>
					</li>
				{/each}
			</ul>
		{/if}
	{/if}
</Section>

<style>
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	li {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--space-2);
		padding: var(--space-1) 0;
		overflow-wrap: anywhere;
	}
	.size {
		font-variant-numeric: tabular-nums;
	}
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
</style>
