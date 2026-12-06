<script lang="ts">
	// Assigned to me (#187): the caller's class assignments.
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import AssignedToMe from '#lib/classes/AssignedToMe.svelte';
</script>

<svelte:head>
	<title>{pageTitle(t('groups.class.mine.title'))}</title>
</svelte:head>

<div class="page-body"><AssignedToMe /></div>
