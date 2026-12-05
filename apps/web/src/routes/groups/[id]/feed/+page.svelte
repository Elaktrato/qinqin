<script lang="ts">
	// A group's milestones (#364 GroupFeed board), for its members while shareActivity is allowed (#319).
	import { page } from '$app/state';
	import GroupFeed from '#lib/activityfeed/GroupFeed.svelte';
	import { useOptionalSession } from '#lib/context/context.ts';
	import GroupSubpage from '#lib/groups/GroupSubpage.svelte';
	import { groupIdOf } from '#lib/groups/routeId.ts';
	import { t } from '#lib/i18n/index.ts';
	import { StateNote } from '#lib/ui/index.ts';

	const session = useOptionalSession();
	const id = $derived(groupIdOf(page.params.id));
	const allowed = $derived(session?.permissions.can('shareActivity') ?? false);
</script>

<div class="page-body">
	{#if id === null}
		<StateNote kind="not-found" title={t('groups.title')} text={t('groups.page.gone')} />
	{:else if !allowed}
		<StateNote kind="off" title={t('groups.feed.title')} text={t('groups.feed.off')} />
	{:else}
		{#key id}
			<GroupSubpage {id} title={t('groups.sub.feed')}>
				{#snippet content()}<GroupFeed groupId={id} />{/snippet}
			</GroupSubpage>
		{/key}
	{/if}
</div>
