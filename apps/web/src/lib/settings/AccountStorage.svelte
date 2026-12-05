<script lang="ts">
	// Settings -> Account -> Storage (#317): the user's own files by kind, the limits that apply (quotas are off by
	// default) and a notice near or at one, with links to where each kind is managed.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { getMyStorage, type MyStorage } from '#lib/api/adminStorage.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Section } from '#lib/ui/index.ts';
	import { CATEGORY_LABELS } from '#lib/admin/storageView.ts';
	import { manageLink, usageLine, usageNotice } from '#lib/admin/quotaView.ts';

	let mine = $state<MyStorage | null>(null);
	let error = $state('');
	const notice = $derived(mine ? usageNotice(mine) : null);

	onMount(async () => {
		try {
			const r = await getMyStorage();
			// An answer without the lists (an older server) shows nothing.
			if (Array.isArray(r?.categories) && Array.isArray(r.near) && Array.isArray(r.full)) mine = r;
		} catch (err) {
			error = errorText(err, t('settings.account.storage.loadError'));
		}
	});
</script>

<Section title={t('settings.account.storage.title')}>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if mine}
		{#if notice}
			<p class={notice.level} role={notice.level === 'full' ? 'alert' : 'status'} data-testid="storage-notice">{notice.text}</p>
		{/if}
		<p data-testid="my-storage-total">{t('settings.account.storage.total', { size: usageLine(mine.totalBytes, mine.totalLimitBytes) })}</p>
		<ul>
			{#each mine.categories as c (c.id)}
				{@const label = c.id === 'dictionaries' ? t('settings.account.storage.dictionaries') : CATEGORY_LABELS[c.id]}
				<li>
					<span>
						{#if manageLink(c.id)}<a href={manageLink(c.id)}>{label}</a>{:else}{label}{/if}
						{#if !c.counted}<span class="muted">{t('settings.account.storage.notCounted')}</span>{/if}
					</span>
					<span class="size">{usageLine(c.bytes, c.limitBytes)}</span>
				</li>
			{/each}
		</ul>
		<p class="muted">{t('settings.account.storage.hint')}</p>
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
	.muted {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	.near,
	.full {
		font-weight: var(--weight-strong);
	}
</style>
