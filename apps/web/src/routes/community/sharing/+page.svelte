<script lang="ts">
	// Friends: shared goals, nudges and what friends see (#364 FriendSharing board).
	import { useOptionalSession } from '#lib/context/context.ts';
	import FriendSharing from '#lib/friends/FriendSharing.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { StateNote } from '#lib/ui/index.ts';

	const session = useOptionalSession();
	const social = $derived(session?.permissions.can('social') ?? false);
</script>

<svelte:head>
	<title>{pageTitle(t('friends.sharing.heading'))}</title>
</svelte:head>

<div class="page-body">
	{#if social}
		<FriendSharing />
	{:else}
		<StateNote kind="off" title={t('friends.sharing.heading')} text={t('friends.off')} />
	{/if}
</div>
