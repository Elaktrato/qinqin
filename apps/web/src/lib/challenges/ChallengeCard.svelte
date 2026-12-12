<script lang="ts">
	// A running challenge as a card without a box (#334; #364 Community board's "Reach your unit" and the group page's
	// Now): its name as the heading (opening the challenge), the group and the days left, then the people's progress —
	// the participants and the group admins see each other's numbers (the server decides; others see their own only),
	// at most four, yours first.
	//
	// API: <ChallengeCard challenge />
	import { loadChallenge, type Challenge, type ChallengeDetail } from '#lib/api/challenges.ts';
	import Avatar from '#lib/frame/Avatar.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { ProgressRow, Row, SectionHeading } from '#lib/ui/index.ts';
	import { isoDate, leftText, progressLine } from './view';

	let { challenge: c }: { challenge: Challenge } = $props();
	let detail = $state<ChallengeDetail | null>(null);
	const uid = $props.id();

	$effect(() => {
		const id = c.id;
		loadChallenge(id).then(
			(d) => (detail = d),
			() => (detail = null)
		);
	});

	const people = $derived(
		detail?.canSeePeople
			? [...detail.people]
					.sort((a, b) =>
						a.me === b.me
							? b.amount / Math.max(1, b.target) - a.amount / Math.max(1, a.target)
							: a.me
								? -1
								: 1
					)
					.slice(0, 4)
			: []
	);
	const today = isoDate(new Date());
</script>

<section class="card" aria-labelledby="{uid}-h">
	<SectionHeading id="{uid}-h" text={c.name} />
	<Row
		label={c.groupName}
		sub={leftText(c.end, today)}
		href={`/challenges/${c.id}`}
		value={t('challenges.card.open')}
	/>
	{#each people as p (p.userId)}
		<ProgressRow
			label={p.me ? t('challenges.people.me', { name: p.username }) : p.username}
			sub={progressLine(p.kind, p.amount, p.target)}
			value={p.amount}
			max={p.target}
			done={p.met}
			valueText={p.met
				? t('challenges.card.done')
				: `${Math.min(100, Math.round((p.amount / Math.max(1, p.target)) * 100))}%`}
		>
			{#snippet lead()}<Avatar name={p.username} size="s" />{/snippet}
		</ProgressRow>
	{:else}
		{#if c.me}
			<ProgressRow
				label={t('challenges.card.yours')}
				sub={progressLine(c.me.kind, c.me.amount, c.me.target)}
				value={c.me.amount}
				max={c.me.target}
				done={c.me.met}
				valueText={c.me.met ? t('challenges.card.done') : progressLine(c.me.kind, c.me.amount, c.me.target)}
			/>
		{/if}
	{/each}
</section>

<style>
	.card {
		display: grid;
		gap: 0;
	}
</style>
