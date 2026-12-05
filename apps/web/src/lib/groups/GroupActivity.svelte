<script lang="ts">
	// Member activity for a group's admins (#315, docs/contracts/user-overview/; #364 MemberActivity board): numbers only,
	// what members agreed to on joining — each active member's last study day and their reviews in the last 7 and 30
	// days, filtered and sorted, 50 at a time.
	//
	// API: <GroupActivity groupId />
	import { errorText } from '#lib/api/apiErrors.ts';
	import { getGroupOverview, type GroupSort, type OverviewMember } from '#lib/api/overview.ts';
	import { GROUP_SORTS, PAGE_SIZE, inactiveOptions, sinceLabel, sortOptions } from '#lib/admin/overviewView.ts';
	import Avatar from '#lib/frame/Avatar.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { Button, InlineChoice, Row, Select, StateNote } from '#lib/ui/index.ts';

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

<p class="quiet">{t('groups.activity.short')}</p>
<div class="filters">
	<Select label={t('admin.overview.filter.activity')} bind:value={inactive} options={inactiveOptions()} />
	<Select label={t('admin.overview.sort.label')} bind:value={sort} options={sortOptions(GROUP_SORTS)} />
	<InlineChoice label={t('admin.overview.order.label')} bind:value={order}
		options={[{ value: 'asc', label: t('admin.overview.order.asc') }, { value: 'desc', label: t('admin.overview.order.desc') }]} />
</div>
{#if error}<p class="error" role="alert">{error}</p>{/if}
{#if loaded}
	<p class="quiet" aria-live="polite">{t('admin.overview.count', { count: total })}</p>
	{#if members.length === 0}
		<StateNote kind="empty" layout="inline" title={t('admin.overview.empty')} />
	{:else}
		<div data-testid="group-activity">
			{#each members as m (m.id)}
				<Row label={m.username} sub={sinceLabel(m.activity)}
					value={t('groups.activity.numbers', { week: formatNumber(m.activity.reviews7), month: formatNumber(m.activity.reviews30) })}>
					{#snippet lead()}<Avatar name={m.username} />{/snippet}
				</Row>
			{/each}
		</div>
		{#if members.length < total}
			<Button disabled={busy} onclick={() => load(true)}>{t('admin.overview.more')}</Button>
		{/if}
	{/if}
{/if}

<style>
	.filters {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, 12rem), 1fr));
		gap: var(--space-3);
	}
	.quiet,
	.error {
		margin: 0;
		font-size: var(--font-size-s);
	}
	.quiet {
		color: var(--readable-muted);
	}
	.error {
		color: var(--readable-bad);
	}
</style>
