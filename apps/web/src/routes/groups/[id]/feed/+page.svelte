<script lang="ts">
	// A group's milestones (#364 GroupFeed board), for its members while shareActivity is allowed (#319).
	import { page } from '$app/state';
	import GroupFeed from '#lib/activityfeed/GroupFeed.svelte';
	import { useOptionalSession } from '#lib/context/context.ts';
	import GroupSubpage from '#lib/groups/GroupSubpage.svelte';
	import { groupIdOf } from '#lib/groups/routeId.ts';
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { StateNote } from '#lib/ui/index.ts';

	const session = useOptionalSession();
	const id = $derived(groupIdOf(page.params.id));
	const allowed = $derived(session?.permissions.can('shareActivity') ?? false);
	const start = $derived(page.url.searchParams.get('tab') === 'mine' ? 'mine' : 'feed');
	let name = $state('');
</script>

<svelte:head>
	<title>{pageTitle(t('groups.admin.feed'), name || t('groups.title'))}</title>
</svelte:head>

<div class="page-body">
	{#if id === null}
		<StateNote kind="not-found" title={t('groups.title')} text={t('groups.page.gone')} />
	{:else if !allowed}
		<StateNote kind="off" title={t('groups.feed.title')} text={t('groups.feed.off')} />
	{:else}
		{#key `${id}:${start}`}
			<GroupSubpage onname={(n) => (name = n)} {id} title={t('groups.sub.feed')}>
				{#snippet content()}<GroupFeed groupId={id} {start} />{/snippet}
			</GroupSubpage>
		{/key}
	{/if}
</div>
