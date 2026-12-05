<script lang="ts">
	// Settings -> Admin -> Storage (#310, docs/contracts/storage/): where the disk space goes. Sizes and counts only.
	import { onDestroy, onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		clearUserAIAudio,
		getStorage,
		getStorageUsers,
		pruneSafetyExports,
		refreshStorage,
		type StorageAnswer,
		type StorageUser
	} from '#lib/api/adminStorage.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { PACK_TYPE_LABELS } from '#lib/settings/packsView.ts';
	import { Button, Section, Tag } from '#lib/ui/index.ts';
	import StorageFiles from './StorageFiles.svelte';
	import StorageOrphans from './StorageOrphans.svelte';
	import StorageQuotas from './StorageQuotas.svelte';
	import ScopedDictionariesAdmin from './ScopedDictionariesAdmin.svelte';
	import {
		canClearAIAudio,
		categoryRows,
		formatSize,
		groupRows,
		itemLine,
		packTitle,
		pollDelay,
		scanLine,
		userParts
	} from './storageView';

	const PAGE = 50;

	let answer = $state<StorageAnswer | null>(null);
	let error = $state('');
	let busy = $state(false);
	let allUsers = $state<StorageUser[] | null>(null);
	let allTotal = $state(0);
	let confirming = $state<number | null>(null);
	let notice = $state('');
	let timer: ReturnType<typeof setTimeout> | undefined;
	let polls = 0;
	let gone = false;

	const report = $derived(answer?.report ?? null);
	const users = $derived(allUsers ?? report?.users ?? []);

	function schedule(): void {
		if (timer) clearTimeout(timer);
		timer = undefined;
		if (gone || !answer?.scan.running) return;
		timer = setTimeout(() => void load(), pollDelay(polls++));
	}

	async function load(): Promise<void> {
		try {
			answer = await getStorage();
			error = '';
			if (!answer.scan.running) {
				polls = 0;
				allUsers = null;
			}
		} catch (err) {
			error = errorText(err, t('admin.storage.loadError'));
		}
		schedule();
	}

	async function refresh(): Promise<void> {
		busy = true;
		notice = '';
		try {
			const r = await refreshStorage();
			if (answer) answer = { ...answer, scan: r.scan };
			polls = 0;
			schedule();
		} catch (err) {
			error = errorText(err, t('admin.storage.actionError'));
		} finally {
			busy = false;
		}
	}

	async function showAll(): Promise<void> {
		busy = true;
		try {
			const page = await getStorageUsers(allUsers?.length ?? 0, PAGE);
			allUsers = [...(allUsers ?? []), ...page.users];
			allTotal = page.total;
		} catch (err) {
			error = errorText(err, t('admin.storage.loadError'));
		} finally {
			busy = false;
		}
	}

	async function clearAudio(u: StorageUser): Promise<void> {
		busy = true;
		notice = '';
		try {
			const r = await clearUserAIAudio(u.id);
			confirming = null;
			notice = t('admin.storage.cleared', { name: u.username, size: formatSize(r.bytes) });
			await load();
		} catch (err) {
			error = errorText(err, t('admin.storage.actionError'));
		} finally {
			busy = false;
		}
	}

	async function prune(): Promise<void> {
		busy = true;
		notice = '';
		try {
			const r = await pruneSafetyExports();
			notice = r.files > 0 ? t('admin.storage.pruned', { count: r.files, size: formatSize(r.bytes) }) : t('admin.storage.prunedNone');
			await load();
		} catch (err) {
			error = errorText(err, t('admin.storage.actionError'));
		} finally {
			busy = false;
		}
	}

	onMount(() => void load());
	onDestroy(() => {
		gone = true;
		if (timer) clearTimeout(timer);
	});
</script>

<Section title={t('admin.storage.title')}>
	<p class="hint">{t('admin.storage.intro')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if answer}
		<div class="status">
			<p aria-live="polite" data-testid="storage-scan">{scanLine(answer)}</p>
			<Button disabled={busy || answer.scan.running} onclick={refresh}>{t('admin.storage.refresh')}</Button>
		</div>
	{/if}
	{#if notice}<p role="status" class="notice">{notice}</p>{/if}

	{#if report}
		<dl class="facts">
			<dt>{t('admin.storage.total')}</dt>
			<dd data-testid="storage-total">{formatSize(report.totalBytes)}</dd>
			{#if report.disk}
				<dt>{t('admin.storage.diskFree')}</dt>
				<dd>{t('admin.storage.diskFreeOf', { free: formatSize(report.disk.freeBytes), total: formatSize(report.disk.totalBytes) })}</dd>
			{/if}
		</dl>

		<h3>{t('admin.storage.categories')}</h3>
		<ul class="bars" data-testid="storage-categories">
			{#each categoryRows(report.categories, report.totalBytes) as row (row.id)}
				<li>
					<span class="name">{row.label}</span>
					<span class="size">{row.size}</span>
					<span class="bar" aria-hidden="true"><span style:width="{Math.max(row.share * 100, 0.5)}%"></span></span>
				</li>
			{/each}
		</ul>

		<h3>{t('admin.storage.database')}</h3>
		<p class="hint">{t('admin.storage.databaseFiles', { file: formatSize(report.database.fileBytes), wal: formatSize(report.database.walBytes) })}</p>
		<ul class="bars">
			{#each groupRows(report.database.groups, report.database.pageBytes) as row (row.id)}
				<li>
					<span class="name">{row.label}</span>
					<span class="size">{row.size}</span>
					<span class="bar" aria-hidden="true"><span style:width="{Math.max(row.share * 100, 0.5)}%"></span></span>
				</li>
			{/each}
		</ul>
		{#if report.database.tables.length > 0}
			<details>
				<summary>{t('admin.storage.tables')}</summary>
				<ul class="plain">
					{#each report.database.tables as tb (tb.name)}
						<li><code>{tb.name}</code> <span class="size">{formatSize(tb.bytes)} · {t('admin.storage.rows', { count: tb.rows })}</span></li>
					{/each}
				</ul>
			</details>
		{/if}

		<h3>{t('admin.storage.users')}</h3>
		<p class="hint">{t('admin.storage.usersHint')}</p>
		<ul class="cards" data-testid="storage-users">
			{#each users as u (u.id)}
				<li>
					<div class="head"><strong>{u.username}</strong> <span class="size">{formatSize(u.totalBytes)}</span></div>
					<p class="parts">{userParts(u).map((p) => `${p.label} ${p.size}`).join(' · ')}</p>
					{#if canClearAIAudio(u)}
						{#if confirming === u.id}
							<p>{t('admin.storage.clearConfirm', { name: u.username, size: formatSize(u.aiAudio.bytes) })}</p>
							<div class="actions">
								<Button tone="danger" disabled={busy} onclick={() => clearAudio(u)}>{t('admin.storage.clear')}</Button>
								<Button disabled={busy} onclick={() => (confirming = null)}>{t('admin.storage.cancel')}</Button>
							</div>
						{:else}
							<Button disabled={busy} onclick={() => (confirming = u.id)}>{t('admin.storage.clearAIAudio')}</Button>
						{/if}
					{/if}
				</li>
			{/each}
		</ul>
		{#if allUsers === null && report.userCount > report.users.length}
			<Button disabled={busy} onclick={showAll}>{t('admin.storage.showAll', { count: report.userCount })}</Button>
		{:else if allUsers !== null && allUsers.length < allTotal}
			<Button disabled={busy} onclick={showAll}>{t('admin.storage.more')}</Button>
		{/if}

		<h3>{t('admin.storage.packs')}</h3>
		<p><a href="/settings?tab=data">{t('admin.storage.openPacks')}</a></p>
		<ul class="cards" data-testid="storage-packs">
			{#each report.packs as p (p.type + '/' + p.packId)}
				<li>
					<div class="head">
						<strong>{packTitle(p)}</strong>
						<span class="size">{formatSize(p.totalBytes)}</span>
					</div>
					<p class="parts">
						{PACK_TYPE_LABELS[p.type as keyof typeof PACK_TYPE_LABELS] ?? p.type}
						{#if p.local}<Tag>{t('admin.storage.pack.local')}</Tag>{/if}
						{#if !p.installed}<Tag>{t('admin.storage.pack.notInstalled')}</Tag>{/if}
					</p>
				</li>
			{/each}
		</ul>

		{#if report.largest.length > 0}
			<h3>{t('admin.storage.largest')}</h3>
			<ul class="plain" data-testid="storage-largest">
				{#each report.largest as it, i (i)}
					<li>{itemLine(it)} <span class="size">{formatSize(it.bytes)}</span></li>
				{/each}
			</ul>
		{/if}

		<StorageFiles computedAt={report.computedAt} />

		<h3>{t('admin.storage.backups')}</h3>
		<p class="hint">{t('admin.storage.backupsHint')}</p>
		<Button disabled={busy} onclick={prune}>{t('admin.storage.prune')}</Button>
		<p class="hint">{t('admin.storage.took', { seconds: formatNumber(report.durationMs / 1000, { maximumFractionDigits: 1 }) })}</p>
	{/if}
	<StorageOrphans onchange={refresh} />
	<StorageQuotas />
	<ScopedDictionariesAdmin />
</Section>

<style>
	.status {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
		justify-content: space-between;
	}
	.facts {
		display: grid;
		grid-template-columns: max-content 1fr;
		gap: var(--space-1) var(--space-3);
	}
	dd {
		margin: 0;
	}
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
	.bars li {
		display: grid;
		grid-template-columns: 1fr auto;
		gap: var(--space-1) var(--space-2);
		padding: var(--space-1) 0;
	}
	.bar {
		grid-column: 1 / -1;
		display: block;
		height: 0.375rem;
		border-radius: 999px;
		background: var(--line);
		overflow: hidden;
	}
	.bar span {
		display: block;
		height: 100%;
		background: var(--accent);
	}
	.cards li {
		padding: var(--space-2) 0;
		border-bottom: 1px solid var(--hair);
	}
	.head {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--space-2);
	}
	.parts {
		margin: var(--space-1) 0;
		color: var(--readable-muted);
		font-size: var(--font-size-label);
		overflow-wrap: anywhere;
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
	code {
		overflow-wrap: anywhere;
	}
</style>
