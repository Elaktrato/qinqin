<script lang="ts">
	// One group (#313): what its members see (description, member count, group admins, the lock), the request
	// or leave step, and for its group admins the description and lock, the members (ask an account to join by
	// its username, remove plain members), their activity numbers (#315) and the invite links. Nothing here shows
	// anyone's study data.
	import { tick } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { ApiError } from '#lib/api/client.ts';
	import {
		acceptGroup,
		askToJoin,
		editGroup,
		getGroup,
		groupMembers,
		leaveGroup,
		removeGroupMember,
		type GroupMember,
		type GroupView
	} from '#lib/api/groups.ts';
	import { useApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import { Button, Chip, Field, Section } from '#lib/ui/index.ts';
	import GroupActivity from './GroupActivity.svelte';
	import GroupInvites from './GroupInvites.svelte';
	import AnnouncementsManager from '#lib/announcements/AnnouncementsManager.svelte';
	import GroupPermissionsNarrow from './GroupPermissionsNarrow.svelte';
	import ScopedDictionaries from '#lib/settings/ScopedDictionaries.svelte';
	import PersonSafety from '#lib/safety/PersonSafety.svelte';
	import ReportsQueue from '#lib/safety/ReportsQueue.svelte';
	import CorrectionQueue from '#lib/corrections/CorrectionQueue.svelte';
	import DefaultsEditor from '#lib/groups/defaults/DefaultsEditor.svelte';
	import GroupAssignments from '#lib/classes/GroupAssignments.svelte';
	import GroupFeed from '#lib/activityfeed/GroupFeed.svelte';
	import { adminNames, groupCan, leaveOffered, removable, roleLabel, standingOf, statusLabel } from './rules';

	let { id, onname }: { id: number; onname?: (name: string) => void } = $props();
	const app = useApp();

	let group = $state<GroupView | null>(null);
	let phase = $state<'loading' | 'ready' | 'gone' | 'error'>('loading');
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	let members = $state<GroupMember[]>([]);
	let username = $state('');
	let description = $state('');
	let locked = $state(false);
	let confirmLeave = $state(false);
	let left = $state(false);
	let usernameInput = $state<HTMLInputElement | HTMLTextAreaElement | undefined>(undefined);

	const standing = $derived(group ? standingOf(group.role, group.status) : null);
	const isGroupAdmin = $derived(standing !== null && groupCan(standing, 'members'));

	function show(g: GroupView): void {
		group = g;
		description = g.description;
		locked = g.locked;
		onname?.(g.name);
	}

	async function load(): Promise<void> {
		try {
			show((await getGroup(id)).group);
			phase = 'ready';
			if (groupCan(standingOf(group!.role, group!.status), 'members')) members = await groupMembers(id);
		} catch (err) {
			if (err instanceof ApiError && err.status === 404) phase = 'gone';
			else {
				phase = 'error';
				error = errorText(err, t('groups.error.load'));
			}
		}
	}
	$effect(() => {
		void id;
		phase = 'loading';
		void load();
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

	const accept = () => act(async () => show((await acceptGroup(id)).group), t('groups.request.accepted', { name: group?.name ?? '' }));

	const leave = () =>
		act(async () => {
			await leaveGroup(id);
			confirmLeave = false;
			left = true;
		}, t('groups.leave.done', { name: group?.name ?? '' }));

	const save = (event: SubmitEvent) => {
		event.preventDefault();
		return act(async () => show((await editGroup(id, { description, locked })).group), t('groups.settings.saved'));
	};

	const ask = (event: SubmitEvent) => {
		event.preventDefault();
		const name = username.trim();
		if (name === '') return;
		return act(async () => {
			await askToJoin(id, name);
			username = '';
			members = await groupMembers(id);
			await tick();
			usernameInput?.focus();
		}, t('groups.members.asked', { name }));
	};

	const remove = (m: GroupMember) =>
		act(
			async () => {
				await removeGroupMember(id, m.id);
				members = await groupMembers(id);
			},
			m.status === 'pending' ? t('groups.members.withdrawn', { name: m.username }) : t('groups.members.removed', { name: m.username })
		);
</script>

{#if phase === 'gone' || left}
	<h1>{t('groups.title')}</h1>
	<p role="status">{left ? notice : t('groups.page.gone')}</p>
	<p><a href="/groups">{t('groups.page.back')}</a></p>
{:else if phase === 'error'}
	<h1>{t('groups.title')}</h1>
	<p class="error" role="alert">{error}</p>
{:else if group && standing}
	<div class="group">
		<p class="back"><a href="/groups">{t('groups.page.back')}</a></p>
		<h1>{group.name}</h1>
		{#if group.description}<p class="description">{group.description}</p>{/if}
		<div class="tags">
			<Chip>{roleLabel(group.role)}</Chip>
			{#if group.status === 'pending'}<Chip>{statusLabel(group.status)}</Chip>{/if}
			{#if group.locked}<Chip>{t('groups.locked')}</Chip>{/if}
		</div>
		<p class="muted">{t('groups.memberCount', { count: group.memberCount })}</p>
		{#if group.admins.length > 0}
			<p class="muted">{t('groups.admins', { names: adminNames(group.admins) })}</p>
			{#if !isGroupAdmin}
				<!-- #329: report or block a group admin of this group (the people a member can see). -->
				<ul class="rows people" aria-label={t('safety.person.groupAdmins')}>
					{#each group.admins.filter((a) => a.id !== app.auth.user?.id) as a (a.id)}
						<li><span class="name">{a.name}</span><PersonSafety userId={a.id} name={a.name} groupId={standing === 'pending' ? undefined : id} /></li>
					{/each}
				</ul>
			{/if}
		{:else}
			<p class="muted">{t('groups.noAdmins')}</p>
		{/if}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<p class="notice" role="status">{notice}</p>

		{#if standing === 'pending'}
			<p>{t('groups.request.intro')}</p>
			<p class="muted">{t('groups.join.privacy')}</p>
			<div class="actions">
				<Button variant="primary" disabled={busy} onclick={accept}>{t('groups.request.accept')}</Button>
			</div>
		{/if}

		{#if standing !== 'pending'}
			<!-- #187: a class's assignments; the group admins are its teachers. -->
			<GroupAssignments groupId={id} teacher={isGroupAdmin} />
			<!-- #335: members' shared milestones and what the learner shares. -->
			{#if app.session?.permissions.can('shareActivity') ?? true}
				<GroupFeed groupId={id} />
			{/if}
		{/if}

		{#if isGroupAdmin}
			<Section title={t('groups.settings.title')} level={2}>
				<form class="stack" onsubmit={save}>
					<Field label={t('groups.field.description')} multiline bind:value={description} maxlength={500} />
					<label class="check">
						<input type="checkbox" bind:checked={locked} />
						<span>{t('groups.field.locked')}</span>
					</label>
					<p class="muted">{t('groups.field.lockedHint')}</p>
					<Button type="submit" disabled={busy}>{t('groups.settings.save')}</Button>
				</form>
			</Section>

			<Section title={t('groups.members.title')} level={2}>
				<form class="stack" onsubmit={ask}>
					<Field label={t('groups.members.username')} hint={t('groups.members.askHint')} bind:value={username}
						bind:element={usernameInput} autocomplete="off" autocapitalize="off" spellcheck="false" />
					<Button type="submit" disabled={busy || username.trim() === ''}>{t('groups.members.ask')}</Button>
				</form>
				<ul class="rows" aria-label={t('groups.members.title')}>
					{#each members as m (m.id)}
						<li>
							<span class="name">{m.username}</span>
							<Chip>{roleLabel(m.role)}</Chip>
							{#if m.status === 'pending'}<Chip>{statusLabel(m.status)}</Chip>{/if}
							{#if m.joinedAt}<span class="muted">{t('groups.members.joined', { date: formatDate(m.joinedAt) })}</span>{/if}
							{#if removable(m, app.auth.user?.id)}
								<Button disabled={busy} tone="danger" aria-label={t('groups.members.removeNamed', { name: m.username })}
									onclick={() => remove(m)}>{m.status === 'pending' ? t('groups.members.withdraw') : t('groups.members.remove')}</Button
								>
							{/if}
							{#if m.id !== app.auth.user?.id}
								<PersonSafety userId={m.id} name={m.username} groupId={m.status === 'active' ? id : undefined} />
							{/if}
						</li>
					{/each}
				</ul>
			</Section>

			<GroupActivity groupId={id} />

			<GroupInvites groupId={id} />
			<AnnouncementsManager scope={{ kind: 'group', groupId: id }} />

			<GroupPermissionsNarrow groupId={id} />
			<ScopedDictionaries groupId={id} />

			<ReportsQueue scope={{ kind: 'group', groupId: id }} />
			<CorrectionQueue scope={{ kind: 'group', groupId: id }} />
			<DefaultsEditor scope={{ kind: 'group', groupId: id }} />
		{/if}

		{#if standing !== 'pending' && leaveOffered(standing, group.locked)}
			<div class="leave">
				{#if confirmLeave}
					<p>{t('groups.leave.confirm', { name: group.name })}</p>
					<div class="actions">
						<Button tone="danger" disabled={busy} onclick={leave}>{t('groups.leave.submit')}</Button>
						<Button disabled={busy} onclick={() => (confirmLeave = false)}>{t('common.action.cancel')}</Button>
					</div>
				{:else}
					<Button tone="danger" disabled={busy} onclick={() => (confirmLeave = true)}>{t('groups.leave.submit')}</Button>
				{/if}
			</div>
		{:else if standing === 'member' && group.locked}
			<p class="muted leave">{t('groups.leave.locked')}</p>
		{:else if standing === 'pending'}
			<div class="leave">
				<Button tone="danger" disabled={busy} onclick={leave}>{t('groups.request.decline')}</Button>
			</div>
		{/if}
	</div>
{:else}
	<p role="status">{t('groups.loading')}</p>
{/if}

<style>
	.group {
		max-width: 40rem;
	}

	h1 {
		margin: 0 0 var(--space-2);
		overflow-wrap: anywhere;
	}

	.back {
		margin: 0 0 var(--space-2);
	}

	.description {
		white-space: pre-line;
		overflow-wrap: anywhere;
	}

	.tags,
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}

	.stack {
		display: grid;
		gap: var(--space-3);
		max-width: 26rem;
		margin-bottom: var(--space-4);
	}

	.check {
		display: flex;
		gap: var(--space-2);
		align-items: center;
		min-height: 44px;
	}

	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-2);
	}

	.rows li {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}

	.people {
		margin-bottom: var(--space-3);
	}

	.name {
		font-weight: var(--weight-strong);
		overflow-wrap: anywhere;
	}

	.leave {
		margin-top: var(--space-6);
	}

	.muted {
		color: var(--readable-muted);
	}

	.notice:empty {
		display: none;
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
