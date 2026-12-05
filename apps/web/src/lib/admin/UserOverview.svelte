<script lang="ts">
	// Settings -> Admin -> Overview (#315, docs/contracts/user-overview/): who is active and who might need help.
	// Numbers only: never anyone's decks, cards, journal, notes, books or study history.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { adminGroups, type AdminGroup } from '#lib/api/groups.ts';
	import { getUserOverview, type AdminSort, type OverviewQuery, type OverviewUser } from '#lib/api/overview.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDateTime } from '#lib/i18n/format.ts';
	import { saveFile } from '#lib/native/files.ts';
	import { adminSectionHref } from '#lib/settings/tabs.ts';
	import { Button, Chip, Field, Section, Select } from '#lib/ui/index.ts';
	import { formatSize } from './storageView';
	import UserOverviewDetail from './UserOverviewDetail.svelte';
	import {
		ADMIN_SORTS,
		PAGE_SIZE,
		allPages,
		csvFileName,
		inactiveOptions,
		overviewCsv,
		reviewsLine,
		sinceLabel,
		sortOptions,
		twoStepLabel
	} from './overviewView';

	let users = $state<OverviewUser[]>([]);
	let total = $state(0);
	let computedAt = $state<string | null>(null);
	let storageAt = $state<string | null>(null);
	let loaded = $state(false);
	let error = $state('');
	let busy = $state(false);
	let groups = $state<AdminGroup[]>([]);
	let detailId = $state<number | null>(null);

	let text = $state('');
	let group = $state('');
	let inactive = $state('');
	let noTwoStep = $state(false);
	let sort = $state<AdminSort>('username');
	let order = $state<'asc' | 'desc'>('asc');

	function query(): OverviewQuery {
		return {
			sort,
			order,
			q: text,
			group: group === '' ? undefined : Number(group),
			inactiveDays: inactive === '' ? undefined : Number(inactive),
			noTwoStep
		};
	}

	async function load(more = false): Promise<void> {
		busy = true;
		try {
			const page = await getUserOverview({ ...query(), offset: more ? users.length : 0, limit: PAGE_SIZE });
			users = more ? [...users, ...page.users] : page.users;
			total = page.total;
			computedAt = page.computedAt;
			storageAt = page.storageComputedAt;
			error = '';
		} catch (err) {
			error = errorText(err, t('admin.overview.loadError'));
		} finally {
			busy = false;
			loaded = true;
		}
	}

	function apply(event: SubmitEvent): void {
		event.preventDefault();
		void load();
	}

	async function exportCsv(): Promise<void> {
		busy = true;
		try {
			const base = query();
			const all = await allPages(async (offset, limit) => {
				const p = await getUserOverview({ ...base, offset, limit });
				return { total: p.total, rows: p.users };
			});
			const saved = await saveFile(csvFileName(new Date()), 'text/csv', new Blob([overviewCsv(all)], { type: 'text/csv;charset=utf-8' }));
			if (saved === 'failed') error = t('admin.overview.exportFailed');
		} catch (err) {
			error = errorText(err, t('admin.overview.loadError'));
		} finally {
			busy = false;
		}
	}

	onMount(() => {
		void load();
		adminGroups()
			.then((g) => (groups = g))
			.catch(() => undefined); // the group filter is optional; the list works without it
	});
</script>

<Section title={t('admin.overview.title')}>
	<p class="hint">{t('admin.overview.intro')}</p>

	<form class="filters" onsubmit={apply} aria-label={t('admin.overview.filters')}>
		<Field label={t('admin.overview.search')} bind:value={text} type="search" autocomplete="off" autocapitalize="off" spellcheck="false" />
		<Select
			label={t('admin.overview.filter.group')}
			bind:value={group}
			options={[{ value: '', label: t('admin.overview.filter.allGroups') }, ...groups.map((g) => ({ value: String(g.id), label: g.name }))]}
		/>
		<Select label={t('admin.overview.filter.activity')} bind:value={inactive} options={inactiveOptions()} />
		<Select label={t('admin.overview.sort.label')} bind:value={sort} options={sortOptions(ADMIN_SORTS)} />
		<Select
			label={t('admin.overview.order.label')}
			bind:value={order}
			options={[
				{ value: 'asc', label: t('admin.overview.order.asc') },
				{ value: 'desc', label: t('admin.overview.order.desc') }
			]}
		/>
		<label class="check">
			<input type="checkbox" bind:checked={noTwoStep} />
			<span>{t('admin.overview.filter.noTwoStep')}</span>
		</label>
		<div class="actions">
			<Button type="submit" variant="primary" disabled={busy}>{t('admin.overview.apply')}</Button>
			<Button disabled={busy || total === 0} onclick={exportCsv}>{t('admin.overview.export')}</Button>
		</div>
	</form>

	{#if error}<p class="error" role="alert">{error}</p>{/if}

	{#if loaded}
		<p class="hint" aria-live="polite" data-testid="overview-count">
			{t('admin.overview.count', { count: total })}
			{#if computedAt}· {t('admin.overview.computedAt', { time: formatDateTime(computedAt) })}{/if}
		</p>
		<p class="hint">
			{#if storageAt}
				{t('admin.overview.storageAt', { time: formatDateTime(storageAt) })}
			{:else}
				{t('admin.overview.storageNone')} <a href={adminSectionHref('storage')}>{t('admin.overview.storageOpen')}</a>
			{/if}
		</p>

		{#if users.length === 0}
			<p>{t('admin.overview.empty')}</p>
		{:else}
			<ul class="cards" data-testid="overview-users">
				{#each users as u (u.id)}
					<li>
						<div class="head">
							<strong class="name">{u.username}</strong>
							{#if u.admin}<Chip>{t('admin.users.create.admin')}</Chip>{/if}
							{#if u.disabled}<Chip>{t('admin.users.status.disabled')}</Chip>{/if}
							{#if u.mustChangePassword}<Chip>{t('admin.users.status.mustChangePassword')}</Chip>{/if}
						</div>
						{#if u.email}<p class="muted email">{u.email}</p>{/if}
						<p>{sinceLabel(u.activity)} · {reviewsLine(u.activity)}</p>
						<p class="muted">
							{twoStepLabel(u.security)} · {t('admin.overview.sessions', { count: u.security.sessions })} · {t('admin.overview.tokens', {
								count: u.security.tokens
							})}
						</p>
						<p class="muted">
							{u.storageBytes === null ? t('admin.overview.storageUnknown') : t('admin.overview.storage', { size: formatSize(u.storageBytes) })}
							{#if u.groups.length > 0}· {u.groups.map((g) => g.name).join(', ')}{/if}
						</p>
						<Button onclick={() => (detailId = u.id)} aria-label={t('admin.overview.detailsFor', { name: u.username })}>{t('admin.overview.details')}</Button>
					</li>
				{/each}
			</ul>
			{#if users.length < total}
				<Button disabled={busy} onclick={() => load(true)}>{t('admin.overview.more')}</Button>
			{/if}
		{/if}
	{/if}
</Section>

{#if detailId !== null}
	<UserOverviewDetail id={detailId} onclose={() => (detailId = null)} />
{/if}

<style>
	.filters {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, 14rem), 1fr));
		gap: var(--space-3);
		align-items: end;
		margin-bottom: var(--space-4);
	}
	.check {
		display: flex;
		gap: var(--space-2);
		align-items: center;
		min-height: 44px;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.cards li {
		display: grid;
		gap: var(--space-1);
		justify-items: start;
		padding: var(--space-3) 0;
		border-bottom: 1px solid var(--hair);
	}
	.cards p {
		margin: 0;
		overflow-wrap: anywhere;
	}
	.head {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}
	.name,
	.email {
		overflow-wrap: anywhere;
	}
	.muted,
	.hint {
		color: var(--readable-muted);
	}
	.hint {
		font-size: var(--font-size-label);
	}
	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
