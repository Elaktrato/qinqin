<script lang="ts">
	// Add a friend (#364, FriendAdd board).
	import FriendAdd from '#lib/friends/FriendAdd.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
</script>

<svelte:head>
	<title>{pageTitle(t('friends.add.title'))}</title>
</svelte:head>

<div class="page-body">
	<FriendAdd />
</div>
