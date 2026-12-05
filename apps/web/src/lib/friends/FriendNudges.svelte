<script lang="ts">
	// Nudges from friends (#236) as a banner at the top of the page, each until closed (which tells the server). Loads
	// once when the session may use friends (#319 social); a failed load shows nothing.
	import { onMount } from 'svelte';
	import { myNudges, seeNudge, type Nudge } from '#lib/api/friends.ts';
	import type { Session } from '#lib/context/session.svelte.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Banner } from '#lib/ui/index.ts';

	let { session }: { session: Session } = $props();
	let list = $state<Nudge[]>([]);

	onMount(() => {
		if (!session.permissions.can('social')) return;
		myNudges()
			.then((n) => (list = n))
			.catch(() => undefined);
	});

	function close(id: number): void {
		const before = list;
		list = list.filter((n) => n.id !== id);
		seeNudge(id).catch(() => (list = before));
	}
</script>

{#if list.length > 0}
	<div class="friend-nudges">
		{#each list as n (n.id)}
			<Banner heading={t('friends.nudges.heading')} dismissLabel={t('friends.nudges.close')} ondismiss={() => close(n.id)}>
				<p class="line">{t(n.kind === 'studyTogether' ? 'friends.nudges.studyTogether' : 'friends.nudges.keepGoing', { name: n.username })}</p>
				<p class="line"><a href="/friends">{t('friends.nudges.open')}</a></p>
			</Banner>
		{/each}
	</div>
{/if}

<style>
	.line {
		margin: 0;
		overflow-wrap: anywhere;
	}
</style>
