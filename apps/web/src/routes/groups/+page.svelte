<script lang="ts">
	// The caller's groups (#313): requests, the groups they are in, joining with an invite.
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import MyGroups from '#lib/groups/MyGroups.svelte';
</script>

<svelte:head>
	<title>{pageTitle(t('groups.title'))}</title>
</svelte:head>

<MyGroups />
