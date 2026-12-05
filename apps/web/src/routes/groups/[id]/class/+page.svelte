<script lang="ts">
	// A class's progress (#364 ClassProgress and AssignForm boards), for its group admins (the teachers).
	import { page } from '$app/state';
	import ClassProgress from '#lib/classes/ClassProgress.svelte';
	import { groupIdOf } from '#lib/groups/routeId.ts';
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { StateNote } from '#lib/ui/index.ts';

	const id = $derived(groupIdOf(page.params.id));
</script>

<svelte:head>
	<title>{pageTitle(t('groups.class.progress.title'))}</title>
</svelte:head>

<div class="page-body">
	{#if id === null}
		<StateNote kind="not-found" title={t('groups.title')} text={t('groups.page.gone')} />
	{:else}
		{#key id}<ClassProgress groupId={id} />{/key}
	{/if}
</div>
