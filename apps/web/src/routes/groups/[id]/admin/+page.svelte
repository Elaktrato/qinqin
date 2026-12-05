<script lang="ts">
	// A group's admin page (#364 GroupAdmin board), for its group admins.
	import { page } from '$app/state';
	import GroupAdmin from '#lib/groups/GroupAdmin.svelte';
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
			<GroupSubpage {id} admin title={t('groups.sub.admin')}>
				{#snippet content(g)}<GroupAdmin group={g} />{/snippet}
			</GroupSubpage>
		{/key}
	{/if}
</div>
