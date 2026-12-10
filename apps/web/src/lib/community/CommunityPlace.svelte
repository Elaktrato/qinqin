<script lang="ts">
	// The Community place (#364, Community, CommunityGroups, CommunityFriends and CommunityShared boards; design §8):
	// underline tabs Activity, Groups, Friends and Shared under the place's title. The tab is in the address
	// (`/community?tab=friends`); `/groups` and `/friends` open the place on their tab, so every old link and the
	// invite link `/groups#join=…` keep working. Friends shows while the person's groups allow `social` (#319).
	//
	// API: <CommunityPlace tab? />  (tab: the tab to show; the address's ?tab= wins on /community)
	import { goto } from '$app/navigation';
	import { useSession } from '#lib/context/context.ts';
	import FriendsTab from '#lib/friends/FriendsTab.svelte';
	import MyGroups from '#lib/groups/MyGroups.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { Tabs } from '#lib/ui/index.ts';
	import ActivityTab from './ActivityTab.svelte';
	import SharedTab from './SharedTab.svelte';

	type TabId = 'activity' | 'groups' | 'friends' | 'shared';
	let { tab = 'activity' }: { tab?: string } = $props();

	const session = useSession();
	const social = $derived(session.permissions.can('social'));
	const tabs = $derived(
		[
			{ id: 'activity', label: t('nav.community.activity') },
			{ id: 'groups', label: t('nav.community.groups') },
			social ? { id: 'friends', label: t('nav.community.friends') } : null,
			{ id: 'shared', label: t('nav.community.shared') }
		].filter((x): x is { id: TabId; label: string } => x !== null)
	);
	let selected = $state<string>('activity');
	$effect(() => {
		selected = tabs.some((x) => x.id === tab) ? tab : 'activity';
	});

	function select(id: string): void {
		void goto(`/community?tab=${id}${location.hash}`, { replace: true, reset: false });
	}
</script>

<div class="page-body community">
	<h1>{t('nav.community')}</h1>
	<Tabs label={t('nav.community.tabs')} {tabs} bind:selected onselect={select} scroll>
		{#snippet panel(id)}
			<div class="panel">
				{#if id === 'groups'}
					<MyGroups />
				{:else if id === 'friends'}
					<FriendsTab />
				{:else if id === 'shared'}
					<SharedTab />
				{:else}
					<ActivityTab />
				{/if}
			</div>
		{/snippet}
	</Tabs>
</div>

<style>
	.community {
		display: grid;
		/* One column that never grows past the screen (minmax(0, …): 200 % text, #369). */
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
	}
	h1 {
		margin: 0;
	}
	.panel {
		padding-block-start: var(--space-4);
	}
</style>
