<script lang="ts">
	// The frame of a group's own pages (#364: admin tools, manage, invites, member activity, milestones, the class):
	// the head "<group> · <what>" with the way back, the group loaded once (a group the caller is not in, or one they
	// may not manage, is "not found", the same answer the server gives), and the page's content with the group.
	//
	// API: <GroupSubpage id title back? admin? onname?>{#snippet content(group)}…{/snippet}</GroupSubpage>
	//   onname  called with the group's name once it is loaded (the route's document title)
	//   title  what the page is ("admin", "milestones"); the head says "<group> · <title>"
	//   back   where the back link goes (default the group page)
	//   admin  only for the group's admins: anyone else sees "not found"
	import type { Snippet } from 'svelte';
	import { loadErrorText } from '#lib/api/apiErrors.ts';
	import { getGroup, type GroupView } from '#lib/api/groups.ts';
	import { t } from '#lib/i18n/index.ts';
	import { LoadState, PageHead, StateNote, resource } from '#lib/ui/index.ts';
	import { groupCan, standingOf } from './rules';

	let {
		id,
		title,
		back,
		admin = false,
		onname,
		content
	}: {
		id: number;
		title: string;
		back?: string;
		admin?: boolean;
		onname?: (name: string) => void;
		content: Snippet<[GroupView]>;
	} = $props();

	const group = resource<GroupView>(async () => {
		const g = (await getGroup(id)).group;
		onname?.(g.name);
		return g;
	});
	const allowed = (g: GroupView) => !admin || groupCan(standingOf(g.role, g.status), 'members');
</script>

<div class="sub">
	<LoadState
		resource={group}
		errorText={loadErrorText}
		level={1}
		notFound={{
			title: t('groups.title'),
			text: t('groups.page.gone'),
			action: { label: t('groups.page.back'), href: '/community?tab=groups' }
		}}
	>
		{#snippet children(g)}
			{#if allowed(g)}
				<PageHead title={t('groups.sub.title', { name: g.name, what: title })} back={back ?? `/groups/${id}`} />
				{@render content(g)}
			{:else}
				<StateNote
					kind="not-found"
					level={1}
					title={t('groups.title')}
					text={t('groups.page.gone')}
					action={{ label: t('groups.page.back'), href: `/groups/${id}` }}
				/>
			{/if}
		{/snippet}
	</LoadState>
</div>

<style>
	.sub {
		display: grid;
		gap: var(--space-4);
	}
</style>
