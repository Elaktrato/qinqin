<script lang="ts">
	// /groups opens the Community place on its Groups tab (#364); the server's invite link `/groups#join=…` keeps
	// working (MyGroups reads the fragment).
	import CommunityPlace from '#lib/community/CommunityPlace.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
</script>

<svelte:head>
	<title>{pageTitle(t('groups.title'))}</title>
</svelte:head>

<CommunityPlace tab="groups" />
