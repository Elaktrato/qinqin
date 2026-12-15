<script lang="ts">
	// The caller's groups (#313), the Groups tab of the Community place (#364 CommunityGroups, GroupInvite, GroupJoin and
	// GroupNew boards): invitations to join (Accept, No thanks), the groups they are in as rows (members, your role,
	// the group admins' faces), "Join with an invite" (a sheet) and, for a server administrator, "Start a group" (a
	// sheet; only they create groups). A link `/groups#join=<token>` opens the join sheet with the code filled in; the
	// fragment never reaches a server and is dropped from the address once read.
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { acceptGroup, leaveGroup, myGroups, type GroupView } from '#lib/api/groups.ts';
	import { useApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { adminSectionHref } from '#lib/settings/tabs.ts';
	import { Button, FaceStack, Icon, Row, Section, StateNote } from '#lib/ui/index.ts';
	import GroupJoin from './GroupJoin.svelte';
	import GroupNew from './GroupNew.svelte';
	import { adminNames, joinToken, roleLabel } from './rules';

	const app = useApp();
	const admin = $derived(app.auth.user?.admin === true);
	let groups = $state<GroupView[]>([]);
	let loaded = $state(false);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	let joining = $state(false);
	let starting = $state(false);
	let code = $state('');

	const invitations = $derived(groups.filter((g) => g.status === 'pending'));
	const mine = $derived(groups.filter((g) => g.status === 'active'));

	async function load(): Promise<void> {
		try {
			groups = await myGroups();
			error = '';
		} catch (err) {
			error = errorText(err, t('groups.error.load'));
		} finally {
			loaded = true;
		}
	}

	async function answer(group: GroupView, accept: boolean): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			if (accept) await acceptGroup(group.id);
			else await leaveGroup(group.id);
			notice = accept
				? t('groups.request.accepted', { name: group.name })
				: t('groups.request.declined', { name: group.name });
			await load();
		} catch (err) {
			error = errorText(err, t('groups.error.action'));
		} finally {
			busy = false;
		}
	}

	onMount(() => {
		const token = joinToken(location.hash);
		if (token !== '') {
			history.replaceState(history.state, '', location.pathname + location.search);
			code = token;
			joining = true;
		}
		void load();
	});
</script>

<div class="groups">
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="status" role="status">{notice}</p>

	{#if invitations.length > 0}
		<Section title={t('groups.requests.title')}>
			{#each invitations as g (g.id)}
				<Row
					label={g.name}
					sub={[
						t('groups.invite.youre'),
						g.admins.length > 0 ? t('groups.admins', { names: adminNames(g.admins) }) : '',
						t('groups.memberCount', { count: g.memberCount })
					]
						.filter(Boolean)
						.join(' · ')}
					href={`/groups/${g.id}`}
				/>
				<div class="answer">
					<Button
						variant="plain"
						tone="muted"
						disabled={busy}
						aria-label={t('groups.request.declineNamed', { name: g.name })}
						onclick={() => answer(g, false)}
					>
						{t('groups.invite.noThanks')}
					</Button>
					<Button
						variant="filled"
						disabled={busy}
						aria-label={t('groups.request.acceptNamed', { name: g.name })}
						onclick={() => answer(g, true)}
					>
						{t('groups.request.accept')}
					</Button>
				</div>
			{/each}
		</Section>
	{/if}

	<Section title={t('groups.mine.title')}>
		{#each mine as g (g.id)}
			<Row
				label={g.name}
				sub={[
					t('groups.memberCount', { count: g.memberCount }),
					g.role === 'groupAdmin' ? roleLabel(g.role) : '',
					g.locked ? t('groups.locked') : ''
				]
					.filter(Boolean)
					.join(' · ')}
				href={`/groups/${g.id}`}
			>
				{#snippet trail()}
					{#if g.admins.length > 0}<FaceStack
							people={g.admins.map((a) => ({ name: a.name }))}
							label={t('groups.admins', { names: adminNames(g.admins) })}
							max={3}
						/>{/if}
				{/snippet}
			</Row>
		{:else}
			{#if loaded}<StateNote
					kind="empty"
					layout="inline"
					title={t('groups.mine.none')}
					text={t('groups.join.how')}
				/>{/if}
		{/each}
		<Row label={t('groups.join.title')} onclick={() => (joining = true)}>
			{#snippet lead()}<Icon name="add" />{/snippet}
		</Row>
		{#if admin}
			<Row label={t('groups.start')} onclick={() => (starting = true)}>
				{#snippet lead()}<Icon name="groups" />{/snippet}
			</Row>
		{/if}
	</Section>
</div>

<GroupJoin
	bind:open={joining}
	bind:code
	onjoined={(name) => {
		notice = t('groups.join.done', { name });
		void load();
	}}
/>
{#if admin}
	<GroupNew bind:open={starting} oncreated={() => void goto(adminSectionHref('groups'))} />
{/if}

<style>
	.groups {
		display: grid;
		gap: var(--space-4);
	}
	.answer {
		display: flex;
		justify-content: flex-end;
		gap: var(--space-2);
		padding-block: var(--space-2);
		border-bottom: 1px solid var(--hair);
	}
	.status,
	.error {
		margin: 0;
		font-size: var(--font-size-s);
	}
	.status {
		color: var(--readable-muted);
	}
	.status:empty {
		display: none;
	}
	.error {
		color: var(--readable-bad);
	}
</style>
