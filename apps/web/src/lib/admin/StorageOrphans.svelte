<script lang="ts">
	// Server admin → Storage → Clean up → Orphaned files (#317; AdminStorage board): files no entry points to (folders of
	// deleted accounts, books and journal photos without their entry). Measured on request; removing them goes through
	// the Storage page's confirm sheet with the administrator's re-authentication (#367) and is in the activity log.
	//
	// API: <StorageOrphans confirm onchange? />
	import { errorText } from '#lib/api/apiErrors.ts';
	import { formatBytes } from '#lib/i18n/format.ts';
	import { getOrphans, removeOrphans, type OrphansAnswer } from '#lib/api/adminStorage.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Row } from '#lib/ui/index.ts';
	import type { AdminConfirm } from './adminConfirm.svelte.ts';
	import { CATEGORY_LABELS } from './storageView';

	type Props = { confirm: AdminConfirm; onchange?: () => void };
	let { confirm, onchange }: Props = $props();

	let found = $state<OrphansAnswer | null>(null);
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

	function remove(): void {
		const f = found;
		if (!f) return;
		notice = '';
		confirm.ask({
			id: 'orphans',
			title: t('admin.storage.orphanFiles.removeTitle'),
			text: t('admin.storage.orphanFiles.confirm', { count: f.files, size: formatBytes(f.bytes) }),
			confirmLabel: t('admin.storage.orphanFiles.remove'),
			reauth: true,
			failed: t('admin.storage.actionError'),
			run: async (proof) => {
				const r = await removeOrphans(proof ?? { currentPassword: '' });
				notice = t('admin.storage.orphanFiles.removed', { count: r.files, size: formatBytes(r.bytes) });
				found = null;
				onchange?.();
			}
		});
	}
</script>

{#if error}<p class="error" role="alert">{error}</p>{/if}
<p role="status" class="notice">{notice}</p>
{#if found === null}
	<Row
		label={t('admin.storage.orphanFiles.title')}
		sub={t('admin.storage.orphanFiles.intro')}
		onclick={() => void find()}
		disabled={busy}
	/>
{:else if found.orphans.length === 0}
	<div data-testid="storage-orphans-none">
		<Row label={t('admin.storage.orphanFiles.title')} value={t('admin.storage.orphanFiles.none')} />
	</div>
{:else}
	<Row label={t('admin.storage.orphanFiles.title')} value={formatBytes(found.bytes)} />
	<ul data-testid="storage-orphans">
		{#each found.orphans as o, i (i)}
			<li>
				<Row
					label={CATEGORY_LABELS[o.category]}
					sub={o.userExists
						? t('admin.storage.orphanFiles.strays')
						: t('admin.storage.orphanFiles.deletedAccount')}
					value={`${formatBytes(o.bytes)} · ${t('admin.storage.files', { count: o.files })}`}
				/>
			</li>
		{/each}
	</ul>
	<div class="end">
		<Button variant="plain" tone="danger" disabled={busy} onclick={remove}>
			{t('admin.storage.orphanFiles.removeAll')}
		</Button>
	</div>
{/if}

<style>
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.notice {
		margin: 0;
	}
	.notice:empty {
		display: none;
	}
	.end {
		display: flex;
		justify-content: flex-end;
	}
</style>
