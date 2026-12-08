<script lang="ts">
	// A group's invite links (#364 GroupInvite board), for its group admins.
	import { page } from '$app/state';
	import GroupInvites from '#lib/groups/GroupInvites.svelte';
	import GroupSubpage from '#lib/groups/GroupSubpage.svelte';
	import { groupIdOf } from '#lib/groups/routeId.ts';
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { StateNote } from '#lib/ui/index.ts';

	const id = $derived(groupIdOf(page.params.id));
	let name = $state('');
</script>

<svelte:head>
	<title>{pageTitle(t('groups.admin.invites'), name || t('groups.title'))}</title>
</svelte:head>

<div class="page-body">
	{#if id === null}
		<StateNote kind="not-found" title={t('groups.title')} text={t('groups.page.gone')} />
	{:else}
		{#key id}
			<GroupSubpage onname={(n) => (name = n)} {id} admin title={t('groups.sub.invites')}>
				{#snippet content()}<GroupInvites groupId={id} />{/snippet}
			</GroupSubpage>
		{/key}
	{/if}
</div>
