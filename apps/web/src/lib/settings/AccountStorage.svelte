<script lang="ts">
	// Settings -> Account -> Storage (#317): the user's own files by kind, the limits that apply (quotas are off by
	// default) and a notice near or at one, with links to where each kind is managed.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { getMyStorage, type MyStorage } from '#lib/api/adminStorage.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Row, Section } from '#lib/ui/index.ts';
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

<!-- Settings → Account → Your files (#366, the AccountFiles board): the total in large, then "What uses it" as rows
     (each kind's size, a link where it is managed). -->
{#if error}<p class="error" role="alert">{error}</p>{/if}
{#if mine}
	<p class="total" data-testid="my-storage-total">{usageLine(mine.totalBytes, mine.totalLimitBytes)}</p>
	{#if notice}
		<p
			class="notice {notice.level}"
			role={notice.level === 'full' ? 'alert' : 'status'}
			data-testid="storage-notice"
		>
			{notice.text}
		</p>
	{/if}
	<Section title={t('settings.account.storage.uses')}>
		{#each mine.categories as c (c.id)}
			{@const label =
				c.id === 'dictionaries' ? t('settings.account.storage.dictionaries') : CATEGORY_LABELS[c.id]}
			<Row
				{label}
				sub={c.counted ? undefined : t('settings.account.storage.notCounted')}
				value={usageLine(c.bytes, c.limitBytes)}
				href={manageLink(c.id) ?? undefined}
			/>
		{/each}
	</Section>
	<p class="hint">{t('settings.account.storage.hint')}</p>
{/if}

<style>
	.total {
		margin: 0 0 var(--space-3);
		font-size: var(--font-size-xl);
		font-weight: var(--weight-heavy);
	}

	.notice {
		margin: 0 0 var(--space-3);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--warn);
	}

	.notice.full {
		border-inline-start-color: var(--bad);
	}

	.hint {
		margin: var(--space-3) 0 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.error {
		margin: 0;
		color: var(--readable-bad);
	}
</style>
