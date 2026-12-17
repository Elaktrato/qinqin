<script lang="ts">
	// One group (#313; #364 GroupPage and GroupInvite boards): the name, how many members and your role, the group
	// admins' faces, Invite and Manage for its group admins, an invitation's Accept / No thanks, and underline tabs:
	//   Now      the group's running challenge, what the class assigned you, the latest shared milestones
	//   Board    the weekly board of the members who opt in (GroupBoard; with the social permission)
	//   Shared   the decks shared with the group
	//   Members  every member for its group admins; the group admins for anyone else (#313 shows members no more)
	// Leave is muted text at the bottom with a confirm sheet. Only the Board tab shows study numbers (days, reviews, minutes) of the members who joined it; nothing shows what anyone studied.
	//
	// API: <GroupPage id onname? />
	import { goto } from '$app/navigation';
	import { errorText, loadErrorText } from '#lib/api/apiErrors.ts';
	import {
		acceptGroup,
		getGroup,
		groupMembers,
		leaveGroup,
		type GroupMember,
		type GroupView
	} from '#lib/api/groups.ts';
	import { loadChallenges, type ChallengesView } from '#lib/api/challenges.ts';
	import { listSharedDecks, type SharedDeck } from '#lib/api/sharedDecks.ts';
	import ChallengeCard from '#lib/challenges/ChallengeCard.svelte';
	import ChallengeNew from '#lib/challenges/ChallengeNew.svelte';
	import { isoDate } from '#lib/challenges/view.ts';
	import { liveChallenge } from '#lib/community/lately.ts';
	import GroupAssignments from '#lib/classes/GroupAssignments.svelte';
	import GroupFeed from '#lib/activityfeed/GroupFeed.svelte';
	import GroupBoard from './GroupBoard.svelte';
	import { useApp, useOptionalSession } from '#lib/context/context.ts';
	import Avatar from '#lib/frame/Avatar.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { formatRating } from '#lib/features/flashcards/shared/feedback.ts';
	import PersonMenu from '#lib/safety/PersonMenu.svelte';
	import {
		ActionPair,
		Button,
		ConfirmSheet,
		FaceStack,
		LoadState,
		PageHead,
		Row,
		Section,
		StateNote,
		Tabs,
		resource
	} from '#lib/ui/index.ts';
	import { adminNames, groupCan, leaveOffered, roleLabel, standingOf, statusLabel } from './rules';

	let { id, onname }: { id: number; onname?: (name: string) => void } = $props();
	const app = useApp();
	const session = useOptionalSession();
	const me = $derived(app.auth.user?.id ?? null);
	const social = $derived(session?.permissions.can('social') ?? false);
	const shareActivity = $derived(session?.permissions.can('shareActivity') ?? false);

	const group = resource<GroupView>(async () => {
		const g = (await getGroup(id)).group;
		onname?.(g.name);
		return g;
	});
	const standing = $derived(group.value ? standingOf(group.value.role, group.value.status) : null);
	const isAdmin = $derived(standing !== null && groupCan(standing, 'members'));

	let tab = $state('now');
	let busy = $state(false);
	let error = $state('');
	let leaving = $state(false);
	let starting = $state(false);
	let members = $state<GroupMember[] | null>(null);
	let decks = $state<SharedDeck[] | null>(null);
	let challenges = $state<ChallengesView | null>(null);
	const today = isoDate(new Date());

	const live = $derived(
		challenges
			? liveChallenge(
					challenges.challenges.filter((c) => c.groupId === id),
					today
				)
			: null
	);
	const canStart = $derived(challenges?.groups.some((g) => g.id === id && g.canCreate) ?? false);

	$effect(() => {
		if (standing === null || standing === 'pending') return;
		if (social)
			loadChallenges().then(
				(v) => (challenges = v),
				() => (challenges = null)
			);
	});
	$effect(() => {
		if (tab === 'members' && isAdmin && members === null)
			groupMembers(id).then(
				(m) => (members = m),
				() => (members = [])
			);
		if (tab === 'shared' && decks === null)
			listSharedDecks().then(
				(d) => (decks = d.filter((x) => x.group?.id === id)),
				() => (decks = [])
			);
	});

	async function run(fn: () => Promise<void>): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await fn();
		} catch (err) {
			error = errorText(err, t('groups.error.action'));
		} finally {
			busy = false;
		}
	}

	const accept = () => run(async () => group.set((await acceptGroup(id)).group));
	const decline = () =>
		run(async () => {
			await leaveGroup(id);
			await goto('/community?tab=groups');
		});
	const leave = () =>
		run(async () => {
			await leaveGroup(id);
			leaving = false;
			await goto('/community?tab=groups');
		});

	function subLine(g: GroupView): string {
		const parts = [t('groups.memberCount', { count: g.memberCount })];
		if (g.role === 'groupAdmin' && g.status === 'active') parts.push(t('groups.page.youAdmin'));
		if (g.locked) parts.push(t('groups.locked'));
		return parts.join(' · ');
	}
</script>

<LoadState
	resource={group}
	errorText={loadErrorText}
	notFound={{
		title: t('groups.title'),
		text: t('groups.page.gone'),
		action: { label: t('groups.page.back'), href: '/community?tab=groups' }
	}}
>
	{#snippet children(g)}
		<div class="group">
			<PageHead
				title={g.name}
				back="/community?tab=groups"
				backLabel={t('groups.page.back')}
				big
				sub={subLine(g)}
			>
				{#snippet actions()}
					{#if isAdmin}<Button variant="plain" href={`/groups/${id}/admin`}>
							{t('groups.page.manage')}
						</Button>{/if}
				{/snippet}
			</PageHead>
			{#if g.description}<p class="description">{g.description}</p>{/if}
			<div class="faces">
				{#if g.admins.length > 0}
					<FaceStack
						people={g.admins.map((a) => ({ name: a.name }))}
						label={t('groups.admins', { names: adminNames(g.admins) })}
					/>
					<span class="muted">{t('groups.admins', { names: adminNames(g.admins) })}</span>
				{:else}
					<span class="muted">{t('groups.noAdmins')}</span>
				{/if}
				{#if isAdmin}<span class="push">
						<Button href={`/groups/${id}/invites`}>{t('groups.page.invite')}</Button>
					</span>{/if}
			</div>
			{#if error}<p class="error" role="alert">{error}</p>{/if}

			{#if standing === 'pending'}
				<Section title={t('groups.request.intro')}>
					<p class="muted">{t('groups.join.privacy')}</p>
					<Button variant="primary" wide disabled={busy} onclick={accept}>
						{t('groups.request.accept')}
					</Button>
					<ActionPair quiet={{ label: t('groups.invite.noThanks'), onclick: decline, disabled: busy }} />
				</Section>
			{:else}
				<Tabs
					label={g.name}
					tabs={[
						{ id: 'now', label: t('groups.page.tab.now') },
						...(social ? [{ id: 'board', label: t('groups.page.tab.board') }] : []),
						{ id: 'shared', label: t('groups.page.tab.shared') },
						{ id: 'members', label: t('groups.page.tab.members') }
					]}
					bind:selected={tab}
				>
					{#snippet panel(which)}
						<div class="panel">
							{#if which === 'now'}
								{#if live}<ChallengeCard challenge={live} />{/if}
								<GroupAssignments groupId={id} />
								{#if isAdmin}<Row
										label={t('groups.admin.class')}
										sub={t('groups.admin.classSub')}
										href={`/groups/${id}/class`}
									/>{/if}
								{#if shareActivity}<GroupFeed groupId={id} latest />{/if}
								{#if canStart}
									<Button icon="add" onclick={() => (starting = true)}>
										{t('challenges.create.title')}
									</Button>
								{/if}
							{:else if which === 'board'}
								<GroupBoard groupId={id} />
							{:else if which === 'shared'}
								{#if decks === null}
									<p class="muted" role="status">{t('groups.loading')}</p>
								{:else if decks.length === 0}
									<StateNote
										kind="empty"
										layout="inline"
										title={t('groups.page.sharedNone')}
										text={t('groups.page.sharedNoneText')}
									/>
								{:else}
									{#each decks as d (d.id)}
										<Row
											label={d.name}
											sub={[
												d.author,
												t('community.shared.words', { count: d.wordCount }),
												d.rating && d.rating.count > 0
													? `★ ${formatRating(d.rating.average)}`
													: ''
											]
												.filter(Boolean)
												.join(' · ')}
											href={`/flashcards/shared/${d.id}`}
										/>
									{/each}
								{/if}
							{:else if isAdmin}
								{#if members === null}
									<p class="muted" role="status">{t('groups.loading')}</p>
								{:else}
									{#each members as m (m.id)}
										<Row
											label={m.id === me
												? t('groups.members.you', { name: m.username })
												: m.username}
											value={m.status === 'pending' ? statusLabel(m.status) : roleLabel(m.role)}
										>
											{#snippet lead()}<Avatar name={m.username} />{/snippet}
											{#snippet trail()}
												{#if m.id !== me}<PersonMenu
														userId={m.id}
														name={m.username}
														groupId={m.status === 'active' ? id : undefined}
													/>{/if}
											{/snippet}
										</Row>
									{/each}
									<Row
										label={t('groups.admin.manage')}
										sub={t('groups.admin.manageSub')}
										href={`/groups/${id}/manage`}
									/>
								{/if}
							{:else}
								<p class="muted">{t('groups.page.membersHidden')}</p>
								{#each g.admins as a (a.id)}
									<Row
										label={a.id === me ? t('groups.members.you', { name: a.name }) : a.name}
										value={roleLabel('groupAdmin')}
									>
										{#snippet lead()}<Avatar name={a.name} />{/snippet}
										{#snippet trail()}
											{#if a.id !== me}<PersonMenu
													userId={a.id}
													name={a.name}
													groupId={id}
												/>{/if}
										{/snippet}
									</Row>
								{/each}
							{/if}
						</div>
					{/snippet}
				</Tabs>

				{#if leaveOffered(standing!, g.locked)}
					<ActionPair
						quiet={{ label: t('groups.leave.submit'), onclick: () => (leaving = true), disabled: busy }}
					/>
				{:else if standing === 'member' && g.locked}
					<p class="muted">{t('groups.leave.locked')}</p>
				{/if}
			{/if}
		</div>
		<ConfirmSheet
			bind:open={leaving}
			title={t('groups.leave.title', { name: g.name })}
			text={t('groups.leave.confirm', { name: g.name })}
			confirmLabel={t('groups.leave.submit')}
			{busy}
			{error}
			onconfirm={() => void leave()}
		/>
		{#if starting}
			<ChallengeNew
				bind:open={starting}
				groups={challenges?.groups.filter((x) => x.canCreate) ?? []}
				groupId={id}
				oncreated={(cid) => void goto(`/challenges/${cid}`)}
			/>
		{/if}
	{/snippet}
</LoadState>

<style>
	.group {
		display: grid;
		gap: var(--space-4);
	}
	.description {
		margin: 0;
		white-space: pre-line;
		overflow-wrap: anywhere;
	}
	.faces {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-3);
	}
	.push {
		margin-inline-start: auto;
	}
	.panel {
		display: grid;
		gap: var(--space-3);
		padding-block-start: var(--space-3);
	}
	.muted {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
	}
</style>
