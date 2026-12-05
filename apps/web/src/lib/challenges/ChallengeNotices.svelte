<script lang="ts">
	// Challenge notices (#334) as a banner at the top of the page: "you met your target" and "ends soon", each until
	// closed (which tells the server). Loads once when the session may use challenges (#319 social); a failed load
	// shows nothing.
	import { onMount } from 'svelte';
	import { loadChallenges, seeChallengeNotice, type Challenge } from '#lib/api/challenges.ts';
	import type { Session } from '#lib/context/session.svelte.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Banner } from '#lib/ui/index.ts';
	import { noticeText } from './view';

	let { session }: { session: Session } = $props();
	let list = $state<Challenge[]>([]);

	onMount(() => {
		if (!session.permissions.can('social')) return;
		loadChallenges()
			.then((v) => (list = v.challenges.filter((c) => c.notice !== null)))
			.catch(() => undefined);
	});

	function close(c: Challenge): void {
		const before = list;
		list = list.filter((x) => x.id !== c.id);
		if (c.notice) seeChallengeNotice(c.id, c.notice).catch(() => (list = before));
	}
</script>

{#if list.length > 0}
	<div class="challenge-notices">
		{#each list as c (c.id)}
			<Banner heading={t('challenges.notice.heading')} dismissLabel={t('challenges.notice.dismiss')} ondismiss={() => close(c)}>
				<p class="line">{noticeText(c)}</p>
				<p class="line"><a href={`/challenges/${c.id}`}>{t('challenges.notice.open')}</a></p>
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
