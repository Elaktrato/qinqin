<script lang="ts">
	// One group (#313; #364 GroupPage board).
	import { page } from '$app/state';
	import GroupPage from '#lib/groups/GroupPage.svelte';
	import { groupIdOf } from '#lib/groups/routeId.ts';
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { StateNote } from '#lib/ui/index.ts';

	const id = $derived(groupIdOf(page.params.id));
	let name = $state<{ id: number | null; name: string }>({ id: null, name: '' });
	const title = $derived(name.id === id && name.name ? name.name : t('groups.title'));
</script>

<svelte:head>
	<title>{pageTitle(title)}</title>
</svelte:head>

<div class="page-body">
	{#if id === null}
		<StateNote
			kind="not-found"
			title={t('groups.title')}
			text={t('groups.page.gone')}
			action={{ label: t('groups.page.back'), href: '/community?tab=groups' }}
		/>
	{:else}
		{#key id}
			<GroupPage {id} onname={(n) => (name = { id, name: n })} />
		{/key}
	{/if}
</div>
