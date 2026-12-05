<script lang="ts">
	// A group's activity for its group admins (#315, docs/contracts/user-overview/): each active member's days since
	// they last studied and their reviews in the last 7 and 30 days. Numbers only, what members agreed to on joining.
	import { errorText } from '#lib/api/apiErrors.ts';
	import { getGroupOverview, type GroupSort, type OverviewMember } from '#lib/api/overview.ts';
	import { GROUP_SORTS, PAGE_SIZE, inactiveOptions, reviewsLine, sinceLabel, sortOptions } from '#lib/admin/overviewView.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Chip, Section, Select } from '#lib/ui/index.ts';
	import { roleLabel } from './rules';

	let { groupId }: { groupId: number } = $props();

	let members = $state<OverviewMember[]>([]);
	let total = $state(0);
	let loaded = $state(false);
	let busy = $state(false);
	let error = $state('');
	let sort = $state<GroupSort>('username');
	let order = $state<'asc' | 'desc'>('asc');
	let inactive = $state('');

	async function load(more = false): Promise<void> {
		busy = true;
		try {
			const page = await getGroupOverview(groupId, {
				sort,
				order,
				inactiveDays: inactive === '' ? undefined : Number(inactive),
				offset: more ? members.length : 0,
				limit: PAGE_SIZE
			});
			members = more ? [...members, ...page.members] : page.members;
			total = page.total;
			error = '';
		} catch (err) {
			error = errorText(err, t('groups.activity.loadError'));
		} finally {
			busy = false;
			loaded = true;
		}
	}

	$effect(() => {
		void groupId;
		void sort;
		void order;
		void inactive;
		void load();
	});
</script>

<Section title={t('groups.activity.title')} level={2}>
	<p class="muted">{t('groups.activity.intro')}</p>
	<div class="filters">
		<Select label={t('admin.overview.filter.activity')} bind:value={inactive} options={inactiveOptions()} />
		<Select label={t('admin.overview.sort.label')} bind:value={sort} options={sortOptions(GROUP_SORTS)} />
		<Select
			label={t('admin.overview.order.label')}
			bind:value={order}
			options={[
				{ value: 'asc', label: t('admin.overview.order.asc') },
				{ value: 'desc', label: t('admin.overview.order.desc') }
			]}
		/>
	</div>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if loaded}
		<p class="muted" aria-live="polite">{t('admin.overview.count', { count: total })}</p>
		{#if members.length === 0}
			<p>{t('admin.overview.empty')}</p>
		{:else}
			<ul class="rows" aria-label={t('groups.activity.title')} data-testid="group-activity">
				{#each members as m (m.id)}
					<li>
						<div class="head">
							<span class="name">{m.username}</span>
							<Chip>{roleLabel(m.role)}</Chip>
						</div>
						<p>{sinceLabel(m.activity)} · {reviewsLine(m.activity)}</p>
					</li>
				{/each}
			</ul>
			{#if members.length < total}
				<Button disabled={busy} onclick={() => load(true)}>{t('admin.overview.more')}</Button>
			{/if}
		{/if}
	{/if}
</Section>

<style>
	.filters {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, 12rem), 1fr));
		gap: var(--space-3);
		margin-bottom: var(--space-3);
	}
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-2);
	}
	.rows li {
		padding: var(--space-2) 0;
		border-bottom: 1px solid var(--hair);
	}
	.rows p {
		margin: var(--space-1) 0 0;
		overflow-wrap: anywhere;
	}
	.head {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}
	.name {
		font-weight: var(--weight-strong);
		overflow-wrap: anywhere;
	}
	.muted {
		color: var(--readable-muted);
	}
	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
