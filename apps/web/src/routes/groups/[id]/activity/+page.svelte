<script lang="ts">
	// Member activity (#364 MemberActivity board), for a group's admins.
	import { page } from '$app/state';
	import GroupActivity from '#lib/groups/GroupActivity.svelte';
	import GroupSubpage from '#lib/groups/GroupSubpage.svelte';
	import { groupIdOf } from '#lib/groups/routeId.ts';
	import { t } from '#lib/i18n/index.ts';
	import { StateNote } from '#lib/ui/index.ts';

	const id = $derived(groupIdOf(page.params.id));
</script>

<div class="page-body">
	{#if id === null}
		<StateNote kind="not-found" title={t('groups.title')} text={t('groups.page.gone')} />
	{:else}
		{#key id}
			<GroupSubpage {id} admin title={t('groups.sub.activity')} back={`/groups/${id}/admin`}>
				{#snippet content()}<GroupActivity groupId={id} />{/snippet}
			</GroupSubpage>
		{/key}
	{/if}
</div>
