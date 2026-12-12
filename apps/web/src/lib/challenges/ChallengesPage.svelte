<script lang="ts">
	// Group challenges (#334, docs/contracts/challenges/; #364 Challenges board): underline tabs Running · n and
	// Finished, each challenge a row (its group, how many take part, your part, the days left) opening its page, and
	// Start a challenge where the person may (a sheet). Who may start them in a group is the group admins' switch on
	// the group's manage page. The server computes every number.
	import { goto } from '$app/navigation';
	import { loadErrorText } from '#lib/api/apiErrors.ts';
	import { loadChallenges, type Challenge, type ChallengesView } from '#lib/api/challenges.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, LoadState, PageHead, Row, StateNote, Tabs, resource } from '#lib/ui/index.ts';
	import ChallengeNew from './ChallengeNew.svelte';
	import { isoDate, leftText, progressLine, splitChallenges, stateOn } from './view';

	const view = resource<ChallengesView>(() => loadChallenges(), { empty: () => false });
	const today = isoDate(new Date());
	let tab = $state('running');
	let starting = $state(false);

	const creatable = $derived(view.value?.groups.filter((g) => g.canCreate) ?? []);
	const parts = $derived(splitChallenges(view.value?.challenges ?? [], today));

	function sub(c: Challenge): string {
		return [
			c.groupName,
			t('challenges.list.participants', { count: c.participants }),
			c.me ? t('challenges.list.yourPart', { part: progressLine(c.me.kind, c.me.amount, c.me.target) }) : ''
		]
			.filter(Boolean)
			.join(' · ');
	}

	const emptyTitle = (tab: string): string =>
		tab === 'finished' ? t('challenges.list.noneFinished') : t('challenges.list.none');

	function when(c: Challenge): string {
		const s = stateOn(c, today);
		return s === 'upcoming'
			? t('challenges.state.upcoming')
			: s === 'ended'
				? c.me?.met
					? t('challenges.card.done')
					: t('challenges.card.ended')
				: leftText(c.end, today);
	}
</script>

<div class="challenges">
	<PageHead title={t('challenges.title')} back="/community" />
	<LoadState resource={view} errorText={loadErrorText}>
		{#snippet children(v)}
			<Tabs
				label={t('challenges.title')}
				tabs={[
					{ id: 'running', label: t('challenges.tab.running', { count: parts.running.length }) },
					{ id: 'finished', label: t('challenges.tab.finished') }
				]}
				bind:selected={tab}
			>
				{#snippet panel(which)}
					{@const list = which === 'running' ? parts.running : parts.finished}
					<div class="panel">
						{#each list as c (c.id)}
							<Row label={c.name} sub={sub(c)} value={when(c)} href={`/challenges/${c.id}`} />
						{:else}
							<StateNote kind="empty" layout="inline" title={emptyTitle(which)} />
						{/each}
					</div>
				{/snippet}
			</Tabs>
			{#if creatable.length > 0}
				<Button icon="add" onclick={() => (starting = true)}>{t('challenges.create.title')}</Button>
				<ChallengeNew
					bind:open={starting}
					groups={creatable}
					oncreated={(id) => void goto(`/challenges/${id}`)}
				/>
			{/if}
			<p class="quiet">{t('challenges.list.how')}</p>
			{#if v.groups.length === 0}<p class="quiet">{t('challenges.list.noGroups')}</p>{/if}
		{/snippet}
	</LoadState>
</div>

<style>
	.challenges {
		display: grid;
		gap: var(--space-4);
	}
	.panel {
		padding-block-start: var(--space-2);
	}
	.quiet {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
</style>
