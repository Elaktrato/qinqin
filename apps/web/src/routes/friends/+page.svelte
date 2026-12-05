<script lang="ts">
	// /friends opens the Community place on its Friends tab (#364); old links keep working.
	import CommunityPlace from '#lib/community/CommunityPlace.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
</script>

<svelte:head>
	<title>{pageTitle(t('friends.title'))}</title>
</svelte:head>

<CommunityPlace tab="friends" />
