<script lang="ts">
	// Manage a group (#313, #334; #364 GroupManage board), for its group admins: the description, whether members may
	// leave on their own (the lock), whether members may start challenges (#334, while the person may use social),
	// and the members — ask someone by their exact user name (they get an invitation and decide), withdraw an
	// invitation, remove a plain member (never a group admin: that is the server admin's, Admin → Groups). The invite
	// links are their own page. Leave is muted text at the bottom.
	//
	// API: <GroupManage group onchange />
	import { goto } from '$app/navigation';
	import { tick } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { loadChallenges, setMembersCreate } from '#lib/api/challenges.ts';
	import {
		askToJoin,
		editGroup,
		groupMembers,
		leaveGroup,
		removeGroupMember,
		type GroupMember,
		type GroupView
	} from '#lib/api/groups.ts';
	import { useApp, useOptionalSession } from '#lib/context/context.ts';
	import Avatar from '#lib/frame/Avatar.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { ActionPair, Button, ConfirmSheet, Field, Row, Section, SwitchRow } from '#lib/ui/index.ts';
	import { leaveOffered, removable, roleLabel, standingOf, statusLabel } from './rules';

	let { group, onchange }: { group: GroupView; onchange: (g: GroupView) => void } = $props();
	const app = useApp();
	const session = useOptionalSession();
	const me = $derived(app.auth.user?.id);

	let description = $state('');
	let canLeave = $state(true);
	let membersCreate = $state<boolean | null>(null);
	let members = $state<GroupMember[]>([]);
	let username = $state('');
	let usernameInput = $state<HTMLInputElement | HTMLTextAreaElement | undefined>(undefined);
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');
	let removing = $state<GroupMember | null>(null);
	let leaving = $state(false);

	$effect(() => {
		description = group.description;
		canLeave = !group.locked;
	});
	$effect(() => {
		groupMembers(group.id).then(
			(m) => (members = m),
			() => (members = [])
		);
		if (session?.permissions.can('social'))
			loadChallenges().then(
				(v) => (membersCreate = v.groups.find((g) => g.id === group.id)?.membersCreate ?? null),
				() => (membersCreate = null)
			);
	});

	async function act(fn: () => Promise<void>, done: string): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		notice = '';
		try {
			await fn();
			notice = done;
		} catch (err) {
			error = errorText(err, t('groups.error.action'));
		} finally {
			busy = false;
		}
	}

	const save = (e: SubmitEvent) => {
		e.preventDefault();
		return act(
			async () => onchange((await editGroup(group.id, { description, locked: !canLeave })).group),
			t('groups.settings.saved')
		);
	};

	const ask = (e: SubmitEvent) => {
		e.preventDefault();
		const name = username.trim();
		if (name === '') return;
		return act(
			async () => {
				await askToJoin(group.id, name);
				username = '';
				members = await groupMembers(group.id);
				await tick();
				usernameInput?.focus();
			},
			t('groups.members.asked', { name })
		);
	};

	const isInvitation = (m: GroupMember): boolean => m.status === 'pending';

	const remove = (m: GroupMember) =>
		act(
			async () => {
				await removeGroupMember(group.id, m.id);
				members = await groupMembers(group.id);
				removing = null;
			},
			m.status === 'pending'
				? t('groups.members.withdrawn', { name: m.username })
				: t('groups.members.removed', { name: m.username })
		);
</script>

<form class="settings" onsubmit={save}>
	<Field label={t('groups.field.description')} multiline bind:value={description} maxlength={500} />
	<SwitchRow label={t('groups.manage.canLeave')} sub={t('groups.manage.canLeaveSub')} bind:checked={canLeave} />
	<Button type="submit" disabled={busy}>{t('groups.settings.save')}</Button>
</form>

{#if membersCreate !== null}
	<Section title={t('groups.manage.membersCan')}>
		<SwitchRow
			label={t('groups.manage.startChallenges')}
			sub={t('groups.manage.startChallengesSub')}
			checked={membersCreate}
			disabled={busy}
			onchange={(on) =>
				void act(
					async () => {
						await setMembersCreate(group.id, on);
						membersCreate = on;
					},
					t(on ? 'challenges.settings.on' : 'challenges.settings.off')
				)}
		/>
	</Section>
{/if}

<Section title={t('groups.members.title')}>
	<form class="ask" onsubmit={ask}>
		<Field
			label={t('groups.members.username')}
			hint={t('groups.members.askHint')}
			bind:value={username}
			bind:element={usernameInput}
			autocomplete="off"
			autocapitalize="off"
			spellcheck="false"
		/>
		<Button type="submit" disabled={busy || username.trim() === ''}>{t('groups.members.ask')}</Button>
	</form>
	{#each members as m (m.id)}
		<Row
			label={m.id === me ? t('groups.members.you', { name: m.username }) : m.username}
			value={m.status === 'pending' ? statusLabel(m.status) : roleLabel(m.role)}
		>
			{#snippet lead()}<Avatar name={m.username} />{/snippet}
			{#snippet trail()}
				{#if removable(m, me)}
					<Button
						variant="plain"
						tone="muted"
						disabled={busy}
						aria-label={t('groups.members.removeNamed', { name: m.username })}
						onclick={() => (removing = m)}
					>
						{m.status === 'pending' ? t('groups.members.withdraw') : t('groups.members.remove')}
					</Button>
				{/if}
			{/snippet}
		</Row>
	{/each}
	<p class="quiet">
		{t('groups.memberCount', { count: members.filter((m) => m.status === 'active').length })} · {t(
			'groups.manage.admins',
			{ count: members.filter((m) => m.role === 'groupAdmin' && m.status === 'active').length }
		)}
	</p>
</Section>

<p class="status" role="status">{notice}</p>
{#if error}<p class="error" role="alert">{error}</p>{/if}

{#if leaveOffered(standingOf(group.role, group.status), group.locked)}
	<ActionPair quiet={{ label: t('groups.leave.submit'), onclick: () => (leaving = true), disabled: busy }} />
{/if}

{#if removing}
	{@const m = removing}
	{@const invited = isInvitation(m)}
	<ConfirmSheet
		open
		title={invited
			? t('groups.members.withdrawTitle', { name: m.username })
			: t('groups.members.removeTitle', { name: m.username })}
		text={invited ? undefined : t('groups.members.removeText')}
		confirmLabel={invited ? t('groups.members.withdraw') : t('groups.members.remove')}
		{busy}
		{error}
		onconfirm={() => void remove(m)}
		oncancel={() => (removing = null)}
	/>
{/if}
<ConfirmSheet
	bind:open={leaving}
	title={t('groups.leave.title', { name: group.name })}
	text={t('groups.leave.confirm', { name: group.name })}
	confirmLabel={t('groups.leave.submit')}
	{busy}
	{error}
	onconfirm={() =>
		void act(
			async () => {
				await leaveGroup(group.id);
				leaving = false;
				await goto('/community?tab=groups');
			},
			t('groups.leave.done', { name: group.name })
		)}
/>

<style>
	.settings,
	.ask {
		display: grid;
		gap: var(--space-3);
	}
	.quiet,
	.status,
	.error {
		margin: 0;
		font-size: var(--font-size-s);
	}
	.quiet,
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
