<script lang="ts">
	// Community · Activity (#364, Community board): the live challenge (the one you are in that ends first, with
	// everyone's progress the server lets you see), "Lately" — the milestones the people of your groups chose to share
	// with you (#335's group feeds, merged; clap in place) — and the community pages: Challenges, Assigned to me with
	// what is still to do, the shared journal and the announcements. Challenges show while the person's groups allow
	// `social`, Lately while they allow `shareActivity` (#319).
	import { errorText } from '#lib/api/apiErrors.ts';
	import { groupFeed, reactToItem } from '#lib/api/activityFeed.ts';
	import { loadChallenges, type Challenge } from '#lib/api/challenges.ts';
	import { myAssignments } from '#lib/api/classes.ts';
	import { myGroups } from '#lib/api/groups.ts';
	import FeedRow from '#lib/activityfeed/FeedRow.svelte';
	import { itemMessage } from '#lib/activityfeed/feed.ts';
	import ChallengeCard from '#lib/challenges/ChallengeCard.svelte';
	import { isoDate } from '#lib/challenges/view.ts';
	import { splitDone } from '#lib/classes/assignments.ts';
	import { useApp, useSession } from '#lib/context/context.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { JOURNAL_ID, featureKnownOff } from '#lib/features/index.ts';
	import { Icon, Row, Section, StateNote } from '#lib/ui/index.ts';
	import type { IconName } from '#lib/ui/icons/lucide.ts';
	import { liveChallenge, mergeFeeds, type LatelyItem } from './lately.ts';

	const app = useApp();
	const session = useSession();
	const language = getLanguage();
	const me = $derived(app.auth.user?.id ?? null);
	const social = $derived(session.permissions.can('social'));
	const shareActivity = $derived(session.permissions.can('shareActivity'));

	let live = $state<Challenge | null>(null);
	let lately = $state<LatelyItem[]>([]);
	let todo = $state(0);
	let busy = $state(false);
	let error = $state('');

	$effect(() => {
		if (!social) return;
		loadChallenges().then(
			(v) => (live = liveChallenge(v.challenges, isoDate(new Date()))),
			() => (live = null)
		);
	});
	// How many groups the person is in: none makes Activity a start screen (design review 2026-12-29).
	let groupCount = $state<number | null>(null);
	$effect(() => {
		myGroups().then(
			(groups) => (groupCount = groups.filter((g) => g.status === 'active').length),
			() => (groupCount = null)
		);
	});
	$effect(() => {
		if (!shareActivity) return;
		const mine = me;
		myGroups()
			.then((groups) => {
				const active = groups.filter((g) => g.status === 'active').slice(0, 8);
				return Promise.all(
					active.map((g) =>
						groupFeed(g.id).then(
							(items) => ({ groupId: g.id, items }),
							() => ({ groupId: g.id, items: [] })
						)
					)
				);
			})
			.then((feeds) => (lately = mergeFeeds(feeds, mine)))
			.catch(() => (lately = []));
	});
	$effect(() => {
		myAssignments().then(
			(l) => (todo = splitDone(l).todo.length),
			() => (todo = 0)
		);
	});

	async function clap(x: LatelyItem): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			const r = await reactToItem(x.groupId, x.item, !x.item.reacted);
			lately = lately.map((y) => (y === x ? { ...y, item: { ...y.item, ...r } } : y));
		} catch (err) {
			error = errorText(err, t('groups.feed.reactFailed'));
		} finally {
			busy = false;
		}
	}

	const rows = $derived(
		[
			social ? { label: t('challenges.title'), href: '/challenges', icon: 'milestone' } : null,
			{
				label: t('groups.class.mine.title'),
				href: '/assignments',
				icon: 'check',
				value: todo > 0 ? String(todo) : undefined
			},
			// The shared journal goes with the journal: no row while the learner switched the journal off.
			featureKnownOff(JOURNAL_ID, session.features)
				? null
				: { label: t('journalShare.title'), href: '/shared-journal', icon: 'journal' },
			{ label: t('announcements.title'), href: '/announcements', icon: 'bell' }
		].filter((r): r is { label: string; href: string; icon: IconName; value?: string } => r !== null)
	);
</script>

<div class="activity">
	{#if live}<ChallengeCard challenge={live} />{/if}

	{#if lately.length > 0}
		<Section title={t('community.lately')}>
			{#each lately as x (`${x.item.userId}:${x.item.id}`)}
				{@const m = itemMessage(x.item, language)}
				<FeedRow
					item={x.item}
					text={t(m.key, m.args)}
					{busy}
					{me}
					groupId={x.groupId}
					menu={false}
					onclap={() => void clap(x)}
				/>
			{/each}
			{#if error}<p class="error" role="alert">{error}</p>{/if}
		</Section>
	{/if}

	{#if groupCount === 0 && !live && lately.length === 0}
		<StateNote
			kind="empty"
			icon="groups"
			title={t('community.start.title')}
			text={t('community.start.text')}
			action={{ label: t('community.start.action'), href: '/groups' }}
		/>
	{/if}

	<nav aria-label={t('nav.community.activity')}>
		{#each rows as r (r.href)}
			<Row label={r.label} href={r.href} value={r.value} tone="accent">
				{#snippet lead()}<Icon name={r.icon} />{/snippet}
			</Row>
		{/each}
	</nav>
</div>

<style>
	.activity {
		display: grid;
		gap: var(--space-4);
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
		font-size: var(--font-size-s);
	}
</style>
