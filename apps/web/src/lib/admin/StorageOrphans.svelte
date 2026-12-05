<script lang="ts">
	// Settings -> Admin -> Storage -> Orphaned files (#317): files no entry points to (folders of deleted accounts,
	// books and journal photos without their entry). Measured on request, removed in one confirmed, audited step.
	import { errorText } from '#lib/api/apiErrors.ts';
	import { getOrphans, removeOrphans, type OrphansAnswer } from '#lib/api/adminStorage.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button } from '#lib/ui/index.ts';
	import { CATEGORY_LABELS, formatSize } from './storageView';

	type Props = { onchange?: () => void };
	let { onchange }: Props = $props();

	let found = $state<OrphansAnswer | null>(null);
	let confirming = $state(false);
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');

	async function find(): Promise<void> {
		busy = true;
		notice = '';
		try {
			found = await getOrphans();
			error = '';
		} catch (err) {
			error = errorText(err, t('admin.storage.loadError'));
		} finally {
			busy = false;
		}
	}

	async function remove(): Promise<void> {
		busy = true;
		try {
			const r = await removeOrphans();
			notice = t('admin.storage.orphanFiles.removed', { count: r.files, size: formatSize(r.bytes) });
			confirming = false;
			found = null;
			onchange?.();
		} catch (err) {
			error = errorText(err, t('admin.storage.actionError'));
		} finally {
			busy = false;
		}
	}
</script>

<h3>{t('admin.storage.orphanFiles.title')}</h3>
<p class="hint">{t('admin.storage.orphanFiles.intro')}</p>
{#if error}<p class="error" role="alert">{error}</p>{/if}
{#if notice}<p role="status" class="notice">{notice}</p>{/if}
{#if found === null}
	<Button disabled={busy} onclick={find}>{t('admin.storage.orphanFiles.find')}</Button>
{:else if found.orphans.length === 0}
	<p data-testid="storage-orphans-none">{t('admin.storage.orphanFiles.none')}</p>
{:else}
	<ul class="plain" data-testid="storage-orphans">
		{#each found.orphans as o, i (i)}
			<li>
				<span>
					{CATEGORY_LABELS[o.category]} ·
					{o.userExists ? t('admin.storage.orphanFiles.strays') : t('admin.storage.orphanFiles.deletedAccount')}
				</span>
				<span class="size">{formatSize(o.bytes)} · {t('admin.storage.files', { count: o.files })}</span>
			</li>
		{/each}
	</ul>
	{#if confirming}
		<p>{t('admin.storage.orphanFiles.confirm', { count: found.files, size: formatSize(found.bytes) })}</p>
		<div class="actions">
			<Button tone="danger" disabled={busy} onclick={remove}>{t('admin.storage.orphanFiles.remove')}</Button>
			<Button disabled={busy} onclick={() => (confirming = false)}>{t('admin.storage.cancel')}</Button>
		</div>
	{:else}
		<Button disabled={busy} onclick={() => (confirming = true)}>{t('admin.storage.orphanFiles.removeAll')}</Button>
	{/if}
{/if}

<style>
	h3 {
		margin: var(--space-5) 0 var(--space-2);
		font-size: var(--font-size-l);
		font-weight: var(--weight-strong);
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.plain li {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--space-2);
		padding: var(--space-1) 0;
		overflow-wrap: anywhere;
	}
	.size {
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
</style>
