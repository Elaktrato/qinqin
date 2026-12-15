<script lang="ts">
	// The group's dashboard (#382) and member activity (#364 MemberActivity board), for a group's admins.
	import { page } from '$app/state';
	import GroupActivity from '#lib/groups/GroupActivity.svelte';
	import GroupDashboard from '#lib/groups/GroupDashboard.svelte';
	import GroupSubpage from '#lib/groups/GroupSubpage.svelte';
	import { groupIdOf } from '#lib/groups/routeId.ts';
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { StateNote } from '#lib/ui/index.ts';

	const id = $derived(groupIdOf(page.params.id));
	let name = $state('');
</script>

<svelte:head>
	<title>{pageTitle(t('groups.admin.activity'), name || t('groups.title'))}</title>
</svelte:head>

<div class="page-body">
	{#if id === null}
		<StateNote kind="not-found" title={t('groups.title')} text={t('groups.page.gone')} />
	{:else}
		{#key id}
			<GroupSubpage
				onname={(n) => (name = n)}
				{id}
				admin
				title={t('groups.sub.activity')}
				back={`/groups/${id}/admin`}
			>
				{#snippet content()}<GroupDashboard groupId={id} /><GroupActivity groupId={id} />{/snippet}
			</GroupSubpage>
		{/key}
	{/if}
</div>
