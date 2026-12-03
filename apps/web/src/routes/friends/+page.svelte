<script lang="ts">
	// Friends (#236): requests, friends and what they share, nudges, the shared goal, what the caller shares.
	import { t } from '$lib/i18n';
	import { pageTitle } from '$lib/routing/pageTitle';
	import FriendsPage from '$lib/friends/FriendsPage.svelte';
</script>

<svelte:head>
	<title>{pageTitle(t('friends.title'))}</title>
</svelte:head>

<FriendsPage />
