<script lang="ts">
	// Server admin → Storage (#310, #317, #318; AdminStorage and AdminData boards, #367): where the disk space goes —
	// the total, the categories, by person, the packs, the largest items, the file browser, then "Clean up" (orphaned
	// files, the older safety copies) and the quotas. Sizes, counts and owners only, never a file's content or name.
	// Clearing a person's AI voice clips, removing orphaned files and pruning the safety copies remove data: each goes
	// through the confirm sheet with the administrator's re-authentication (admin-reauth.json, contract 149).
	import { onDestroy, onMount } from 'svelte';
	import { formatBytes } from '#lib/i18n/format.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		clearUserAIAudio,
		getStorage,
		getStorageUsers,
		pruneSafetyExports,
		refreshStorage,
		removeOrphans,
		type StorageAnswer,
		type StorageUser
	} from '#lib/api/adminStorage.ts';
	import { useApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { PACK_TYPE_LABELS } from '#lib/settings/packsView.ts';
	import { Button, Row, SectionHeading } from '#lib/ui/index.ts';
	import AdminConfirmSheet from './AdminConfirmSheet.svelte';
	import { AdminConfirm, type AdminAction } from './adminConfirm.svelte.ts';
	import { adminSectionHref } from './sections';
	import StorageFiles from './StorageFiles.svelte';
	import StorageOrphans from './StorageOrphans.svelte';
	import StorageQuotas from './StorageQuotas.svelte';
	import ScopedDictionariesAdmin from './ScopedDictionariesAdmin.svelte';
	import {
		canClearAIAudio,
		categoryRows,
		groupRows,
		itemLine,
		packTitle,
		pollDelay,
		scanLine,
		userParts
	} from './storageView';

	const PAGE = 50;
	const app = useApp();

	let answer = $state<StorageAnswer | null>(null);
	let error = $state('');
	let busy = $state(false);
	let allUsers = $state<StorageUser[] | null>(null);
	let allTotal = $state(0);
	let notice = $state('');
	let orphansKey = $state(0);
	let timer: ReturnType<typeof setTimeout> | undefined;
	let polls = 0;
	let gone = false;

	const report = $derived(answer?.report ?? null);
	const users = $derived(allUsers ?? report?.users ?? []);
	const confirm = new AdminConfirm({ here: () => adminSectionHref('storage'), mfa: () => app.auth.user?.mfa });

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

	/** Every confirmed action of this page by its id (also for the way back from a linked-account sign-in). */
	function actionFor(id: string): AdminAction | null {
		if (id === 'prune') {
			return {
				id,
				title: t('admin.storage.prune.title'),
				text: t('admin.storage.backupsHint'),
				confirmLabel: t('admin.storage.prune'),
				reauth: true,
				failed: t('admin.storage.actionError'),
				run: async (proof) => {
					const r = await pruneSafetyExports(proof ?? { currentPassword: '' });
					notice =
						r.files > 0
							? t('admin.storage.pruned', { count: r.files, size: formatBytes(r.bytes) })
							: t('admin.storage.prunedNone');
					await load();
				}
			};
		}
		if (id === 'orphans') {
			// Back from a linked-account sign-in: the list is measured again when the removal runs.
			return {
				id,
				title: t('admin.storage.orphanFiles.removeTitle'),
				text: t('admin.storage.orphanFiles.intro'),
				confirmLabel: t('admin.storage.orphanFiles.remove'),
				reauth: true,
				failed: t('admin.storage.actionError'),
				run: async (proof) => {
					const r = await removeOrphans(proof ?? { currentPassword: '' });
					notice = t('admin.storage.orphanFiles.removed', { count: r.files, size: formatBytes(r.bytes) });
					orphansKey++;
					await refresh();
				}
			};
		}
		const m = /^clear:(\d+)$/.exec(id);
		const u = m ? users.find((x) => x.id === Number(m[1])) : undefined;
		if (!u) return null;
		return {
			id,
			title: t('admin.storage.clear.title', { name: u.username }),
			text: t('admin.storage.clearConfirm', { name: u.username, size: formatBytes(u.aiAudio.bytes) }),
			confirmLabel: t('admin.storage.clear'),
			reauth: true,
			failed: t('admin.storage.actionError'),
			run: async (proof) => {
				const r = await clearUserAIAudio(u.id, proof ?? { currentPassword: '' });
				notice = t('admin.storage.cleared', { name: u.username, size: formatBytes(r.bytes) });
				await load();
			}
		};
	}

	function ask(id: string): void {
		notice = '';
		const a = actionFor(id);
		if (a) confirm.ask(a);
	}

	onMount(() => {
		void load().then(() => confirm.resume(actionFor));
	});
	onDestroy(() => {
		gone = true;
		if (timer) clearTimeout(timer);
	});
</script>

{#if error}<p class="error" role="alert">{error}</p>{/if}
{#if answer}
	<div class="status">
		<p aria-live="polite" data-testid="storage-scan">{scanLine(answer)}</p>
		<Button variant="plain" disabled={busy || answer.scan.running} onclick={refresh}>
			{t('admin.storage.refresh')}
		</Button>
	</div>
{/if}
<p role="status" class="notice">{notice}</p>

{#if report}
	<div class="total">
		<strong data-testid="storage-total">{formatBytes(report.totalBytes)}</strong>
		{#if report.disk}
			<span>
				{t('admin.storage.diskFreeOf', {
					free: formatBytes(report.disk.freeBytes),
					total: formatBytes(report.disk.totalBytes)
				})}
			</span>
		{/if}
	</div>
	<ul class="bars" data-testid="storage-categories">
		{#each categoryRows(report.categories, report.totalBytes) as row (row.id)}
			<li>
				<span class="name">{row.label}</span>
				<span class="size">{row.size}</span>
				<span class="bar" aria-hidden="true">
					<span style:width="{Math.max(row.share * 100, 0.5)}%"></span>
				</span>
			</li>
		{/each}
	</ul>

	<section aria-labelledby="storage-people">
		<SectionHeading text={t('admin.storage.users')} id="storage-people" />
		<ul class="rows" data-testid="storage-users">
			{#each users as u (u.id)}
				<li>
					<Row
						label={u.username}
						sub={userParts(u)
							.map((p) => `${p.label} ${p.size}`)
							.join(' · ')}
						value={formatBytes(u.totalBytes)}
					/>
					{#if canClearAIAudio(u)}
						<Button
							variant="plain"
							tone="danger"
							aria-label={t('admin.storage.clearNamed', { name: u.username })}
							disabled={busy}
							onclick={() => ask(`clear:${u.id}`)}
						>
							{t('admin.storage.clearAIAudio')}
						</Button>
					{/if}
				</li>
			{/each}
		</ul>
		{#if allUsers === null && report.userCount > report.users.length}
			<Button variant="plain" disabled={busy} onclick={showAll}>
				{t('admin.storage.showAll', { count: report.userCount })}
			</Button>
		{:else if allUsers !== null && allUsers.length < allTotal}
			<Button variant="plain" disabled={busy} onclick={showAll}>{t('admin.storage.more')}</Button>
		{/if}
	</section>

	<section aria-labelledby="storage-packs">
		<SectionHeading text={t('admin.storage.packs')} id="storage-packs" />
		<ul class="rows" data-testid="storage-packs">
			{#each report.packs as p (p.type + '/' + p.packId)}
				<li>
					<Row
						label={packTitle(p)}
						sub={[
							PACK_TYPE_LABELS[p.type as keyof typeof PACK_TYPE_LABELS] ?? p.type,
							p.local ? t('admin.storage.pack.local') : '',
							p.installed ? '' : t('admin.storage.pack.notInstalled')
						]
							.filter(Boolean)
							.join(' · ')}
						value={formatBytes(p.totalBytes)}
					/>
				</li>
			{/each}
		</ul>
		<Row label={t('admin.storage.openPacks')} href={adminSectionHref('packs')} />
	</section>

	{#if report.largest.length > 0}
		<section aria-labelledby="storage-largest">
			<SectionHeading text={t('admin.storage.largest')} id="storage-largest" />
			<ul class="rows" data-testid="storage-largest">
				{#each report.largest as it, i (i)}
					<li><Row label={itemLine(it)} value={formatBytes(it.bytes)} /></li>
				{/each}
			</ul>
		</section>
	{/if}

	<section aria-labelledby="storage-database">
		<SectionHeading text={t('admin.storage.database')} id="storage-database" />
		<p class="hint">
			{t('admin.storage.databaseFiles', {
				file: formatBytes(report.database.fileBytes),
				wal: formatBytes(report.database.walBytes)
			})}
		</p>
		<ul class="bars">
			{#each groupRows(report.database.groups, report.database.pageBytes) as row (row.id)}
				<li>
					<span class="name">{row.label}</span>
					<span class="size">{row.size}</span>
					<span class="bar" aria-hidden="true">
						<span style:width="{Math.max(row.share * 100, 0.5)}%"></span>
					</span>
				</li>
			{/each}
		</ul>
		{#if report.database.tables.length > 0}
			<details>
				<summary>{t('admin.storage.tables')}</summary>
				<ul class="rows">
					{#each report.database.tables as tb (tb.name)}
						<li>
							<Row
								label={tb.name}
								value={`${formatBytes(tb.bytes)} · ${t('admin.storage.rows', { count: tb.rows })}`}
							/>
						</li>
					{/each}
				</ul>
			</details>
		{/if}
	</section>

	<StorageFiles computedAt={report.computedAt} />
{/if}

<section aria-labelledby="storage-cleanup">
	<SectionHeading text={t('admin.storage.cleanup')} id="storage-cleanup" />
	{#key orphansKey}<StorageOrphans {confirm} onchange={refresh} />{/key}
	<Row label={t('admin.storage.prune')} sub={t('admin.storage.backups')} onclick={() => ask('prune')} />
</section>

<StorageQuotas />
<ScopedDictionariesAdmin />
<p class="hint">{t('admin.storage.intro')}</p>

<AdminConfirmSheet {confirm} />

<style>
	.status,
	.total {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: baseline;
		justify-content: space-between;
	}
	.status p {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.total strong {
		font-size: var(--font-size-xl);
		font-weight: var(--weight-heavy);
	}
	.total span {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	section {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
		margin-top: var(--space-4);
	}
	/* The gap and the heading's margin make its 1rem step to the content. */
	section > :global(.section-heading) {
		margin-bottom: var(--space-2);
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.rows > li {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		justify-items: start;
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
		background: var(--hair);
		overflow: hidden;
	}
	.bar span {
		display: block;
		height: 100%;
		background: var(--accent);
	}
	.size {
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.hint,
	.notice {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.notice {
		color: inherit;
	}
	.notice:empty {
		display: none;
	}
	summary {
		min-height: var(--hit);
		display: flex;
		align-items: center;
		cursor: pointer;
		color: var(--reading-accent);
		font-weight: var(--weight-bold);
	}
</style>
