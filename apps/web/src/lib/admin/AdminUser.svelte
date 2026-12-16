<script lang="ts">
	import { serverOrigin } from '#lib/api/origin.ts';
	// One account (#367; AdminUser board): who it is, then every account action the server has — the server role,
	// the groups, a new password at the next sign-in, a reset link, the two-step reset, signing out everywhere, the
	// profile picture, the storage limit (in Storage), disabling — and deleting the account and its data as red text
	// at the bottom. Every destructive action goes through the confirm sheet (AdminConfirm); the ones the server
	// re-authenticates ask the administrator to confirm it's them (admin-reauth.json, contract 146) and say that it is
	// noted in the activity log. A reset link is shown once, on this page only.
	//
	// API: <AdminUser id />
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { errorText, loadErrorText } from '#lib/api/apiErrors.ts';
	import {
		deleteUser,
		deletionPreview,
		issueResetLink,
		listUsers,
		patchUser,
		resetUserMfa,
		revokeResetLink,
		revokeUserSessions,
		type AdminUserDto,
		type DeletionPreview
	} from '#lib/api/adminUsers.ts';
	import { removeUserAvatar } from '#lib/api/avatar.ts';
	import {
		adminGroups,
		adminRemoveMember,
		adminSetMember,
		adminUserGroups,
		type AdminGroup,
		type UserGroup
	} from '#lib/api/groups.ts';
	import { useApp } from '#lib/context/context.ts';
	import Avatar from '#lib/frame/Avatar.svelte';
	import { roleLabel, statusLabel } from '#lib/groups/rules.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDate, formatDateTime } from '#lib/i18n/format.ts';
	import {
		Button,
		ConfirmSheet,
		Field,
		IconButton,
		InlineChoice,
		LoadState,
		PageHead,
		Row,
		SectionHeading,
		Select,
		StateNote,
		resource
	} from '#lib/ui/index.ts';
	import { AdminConfirm, type AdminAction } from './adminConfirm.svelte.ts';
	import { previewLines } from './deleteView';
	import { resetLines, resetNotice } from './mfaResetView';
	import { adminSectionHref, adminUserHref } from './sections';
	import { accountView, actionNeedsReauth, lastSeenLabel, type UserActionId } from './usersView';

	let { id }: { id: number } = $props();
	const app = useApp();
	const users = resource<AdminUserDto[]>(() => listUsers());
	const user = $derived(users.value?.find((u) => u.id === id) ?? null);
	const view = $derived(user && users.value ? accountView(user, users.value, app.auth.user?.id ?? 0) : null);

	const confirm = new AdminConfirm({ here: () => adminUserHref(id), mfa: () => app.auth.user?.mfa });
	let notice = $state('');
	let resetLink = $state<{ url: string; expiresAt: string } | null>(null);
	let copied = $state(false);

	// Groups (#313): theirs, and the others to add them to (as a member; a group admin is made in the group).
	let groups = $state<UserGroup[] | null>(null);
	let allGroups = $state<AdminGroup[]>([]);
	let pick = $state('');
	let groupsError = $state('');
	const others = $derived(
		allGroups.filter((g) => !(groups ?? []).some((m) => m.id === g.id && m.status === 'active'))
	);

	// Deleting: what goes (the server's preview) and the user name typed to confirm.
	let preview = $state<DeletionPreview | null>(null);
	let typed = $state('');

	async function loadGroups(): Promise<void> {
		try {
			[groups, allGroups] = await Promise.all([adminUserGroups(id), adminGroups()]);
			groupsError = '';
		} catch (err) {
			groupsError = errorText(err, t('groups.error.load'));
		}
	}

	onMount(() => {
		void loadGroups();
		confirm.resume(actionFor);
	});

	const target = (u: AdminUserDto) => ({ admin: u.admin, self: u.id === app.auth.user?.id });

	/** Runs an action and reloads; the notice says what happened. */
	function action(
		id: UserActionId | string,
		title: string,
		text: string,
		confirmLabel: string,
		reauth: boolean,
		run: (r: Parameters<AdminAction['run']>[0]) => Promise<string | void>
	): AdminAction {
		return {
			id,
			title,
			text,
			confirmLabel,
			reauth,
			failed: t('admin.users.error.action'),
			run: async (proof) => {
				const done = await run(proof);
				notice = done ?? '';
				users.reload();
			}
		};
	}

	/** Every action of this page by its id (also for the way back from a linked-account sign-in). */
	function actionFor(which: string): AdminAction | null {
		const u = user;
		if (!u) return null;
		const name = u.username;
		const r = (a: UserActionId) => actionNeedsReauth(a, target(u));
		const proof = (p: Parameters<AdminAction['run']>[0]) => p ?? { currentPassword: '' };
		switch (which) {
			case 'makeAdmin':
				return action(
					which,
					t('admin.user.makeAdmin.title', { name }),
					t('admin.user.makeAdmin.text'),
					t('admin.user.makeAdmin.confirm'),
					r('makeAdmin'),
					async (p) => {
						await patchUser(u.id, { admin: true, ...p });
						return t('admin.user.madeAdmin', { name });
					}
				);
			case 'removeAdmin':
				return action(
					which,
					t('admin.user.removeAdmin.title', { name }),
					t('admin.user.removeAdmin.text'),
					t('admin.user.removeAdmin.confirm'),
					r('removeAdmin'),
					async (p) => {
						await patchUser(u.id, { admin: false, ...p });
						return t('admin.user.madeMember', { name });
					}
				);
			case 'requirePasswordChange':
				return action(
					which,
					t('admin.user.newPassword.title', { name }),
					t('admin.user.newPassword.text'),
					t('admin.user.confirm'),
					r('requirePasswordChange'),
					async (p) => {
						await patchUser(u.id, { mustChangePassword: true, ...p });
						return t('admin.users.notice.passwordChange', { name });
					}
				);
			case 'resetLink':
				return action(
					which,
					t('admin.user.resetLink.title', { name }),
					t('admin.user.resetLink.text'),
					t('admin.user.resetLink.confirm'),
					true,
					async (p) => {
						const out = await issueResetLink(u.id, proof(p));
						resetLink = { url: serverOrigin() + out.path, expiresAt: out.expiresAt };
						copied = false;
					}
				);
			case 'resetMfa':
				return action(
					which,
					t('admin.user.resetMfa.title', { name }),
					resetLines(u.mfa ?? { totp: false, email: false }).join(' '),
					t('admin.user.resetMfa.confirm'),
					true,
					async (p) => {
						await resetUserMfa(u.id, proof(p));
						return resetNotice(name);
					}
				);
			case 'signOutEverywhere':
				return action(
					which,
					t('admin.user.signOut.title', { name }),
					t('admin.user.signOut.text'),
					t('admin.user.signOut.confirm'),
					true,
					async (p) => {
						const out = await revokeUserSessions(u.id, proof(p));
						return t('admin.users.notice.signedOut', { name, count: out.revoked });
					}
				);
			case 'removePicture':
				return action(
					which,
					t('admin.user.removePicture.title', { name }),
					t('admin.user.removePicture.text'),
					t('admin.user.removePicture.confirm'),
					true,
					async (p) => {
						await removeUserAvatar(u.id, proof(p));
						return t('admin.users.notice.pictureRemoved', { name });
					}
				);
			case 'disable':
				return action(
					which,
					t('admin.user.disable.title', { name }),
					t('admin.user.disable.text'),
					t('admin.user.disable.confirm'),
					r('disable'),
					async (p) => {
						await patchUser(u.id, { disabled: true, ...p });
						return t('admin.user.disabled', { name });
					}
				);
			case 'delete':
				return action(
					which,
					t('admin.user.delete.title', { name }),
					'',
					t('admin.user.delete.confirm'),
					true,
					async (p) => {
						await deleteUser(u.id, typed, proof(p));
						await goto(adminSectionHref('users'));
					}
				);
			default: {
				const group = /^group:(\d+)$/.exec(which);
				const g = group ? groups?.find((x) => x.id === Number(group[1])) : null;
				if (!g) return null;
				return action(
					which,
					t('admin.user.removeGroup.title', { name, group: g.name }),
					t('admin.user.removeGroup.text'),
					t('admin.user.removeGroup.confirm'),
					true,
					async (p) => {
						await adminRemoveMember(g.id, u.id, proof(p));
						await loadGroups();
						return t('admin.users.groups.removed', { name, group: g.name });
					}
				);
			}
		}
	}

	function ask(which: string): void {
		notice = '';
		const a = actionFor(which);
		if (a) confirm.ask(a);
	}

	async function openDelete(): Promise<void> {
		typed = '';
		preview = null;
		ask('delete');
		try {
			preview = await deletionPreview(id);
		} catch {
			preview = null; // the sheet still deletes; the summary just stays away
		}
	}

	async function simple(run: () => Promise<unknown>, done: string): Promise<void> {
		notice = '';
		try {
			await run();
			notice = done;
			users.reload();
		} catch (err) {
			notice = errorText(err, t('admin.users.error.action'));
		}
	}

	function setRole(role: string): void {
		if (!user) return;
		if (role === 'admin' && !user.admin) ask('makeAdmin');
		if (role === 'member' && user.admin) ask('removeAdmin');
	}

	function addToGroup(event: SubmitEvent): void {
		event.preventDefault();
		const g = allGroups.find((x) => String(x.id) === pick);
		if (!g || !user) return;
		pick = '';
		void simple(
			async () => {
				await adminSetMember(g.id, id, 'member');
				await loadGroups();
			},
			t('admin.users.groups.added', { name: user.username, group: g.name })
		);
	}

	async function copy(): Promise<void> {
		if (!resetLink) return;
		try {
			await navigator.clipboard.writeText(resetLink.url);
			copied = true;
		} catch {
			notice = t('admin.users.error.copy');
		}
	}

	function twoStep(u: AdminUserDto): string {
		const parts: string[] = [];
		if (u.mfa?.totp) parts.push(t('admin.user.twoStep.app'));
		if (u.mfa?.passkeys) parts.push(t('admin.user.twoStep.passkeys', { count: u.mfa.passkeys }));
		if (u.mfa?.email) parts.push(t('admin.user.twoStep.email'));
		return parts.length > 0 ? parts.join(', ') : t('admin.user.twoStep.none');
	}
</script>

<LoadState resource={users} errorText={loadErrorText}>
	{#if !user || !view}
		<PageHead
			title={t('admin.section.user')}
			back={adminSectionHref('users')}
			backLabel={t('admin.section.users')}
		/>
		<StateNote
			kind="not-found"
			title={t('admin.user.notFound')}
			action={{ label: t('admin.section.users'), href: adminSectionHref('users') }}
		/>
	{:else}
		{@const u = user}
		<PageHead
			title={view.self ? t('admin.users.you', { name: u.username }) : u.username}
			back={adminSectionHref('users')}
			backLabel={t('admin.section.users')}
		/>
		<div class="who">
			<Avatar name={u.username} src={u.avatarUrl ?? null} size="xl" />
			<p>
				{[u.email ?? '', t('admin.user.since', { date: formatDate(u.createdAt) })].filter(Boolean).join(' · ')}
			</p>
		</div>

		<p class="notice" role="status">{notice}</p>

		<ul class="rows">
			<li><Row label={t('admin.user.lastSeen')} value={lastSeenLabel(u.lastSeenAt, new Date())} /></li>
			<li><Row label={t('admin.user.twoStep')} value={twoStep(u)} /></li>
			{#if u.disabled}<li>
					<Row label={t('admin.user.status')} value={t('admin.users.flag.disabled')} tone="bad" />
				</li>{/if}
			{#if u.mustChangePassword}<li>
					<Row label={t('admin.user.status')} value={t('admin.users.flag.mustChangePassword')} />
				</li>{/if}
		</ul>

		<section aria-labelledby="admin-user-role">
			<SectionHeading text={t('admin.user.role')} id="admin-user-role" />
			<InlineChoice
				label={t('admin.user.serverRole')}
				value={u.admin ? 'admin' : 'member'}
				options={[
					{ value: 'member', label: t('admin.users.role.member') },
					{ value: 'admin', label: t('admin.users.role.admin') }
				]}
				onchange={(v) => setRole(v)}
			/>
			{#if view.lastAdmin}<p class="hint">{view.lastAdminReason}</p>{/if}
		</section>

		<section aria-labelledby="admin-user-groups">
			<SectionHeading text={t('admin.user.groups')} id="admin-user-groups" />
			{#if groupsError}<p class="hint" role="alert">{groupsError}</p>{/if}
			{#if groups && groups.length > 0}
				<ul class="rows">
					{#each groups as g (g.id)}
						<li class="group">
							<Row
								label={g.name}
								value={g.status === 'pending'
									? `${roleLabel(g.role)} · ${statusLabel(g.status)}`
									: roleLabel(g.role)}
							/>
							<Button
								variant="plain"
								tone="danger"
								aria-label={t('admin.users.groups.removeNamed', { group: g.name })}
								onclick={() => ask(`group:${g.id}`)}
							>
								{t('groups.members.remove')}
							</Button>
						</li>
					{/each}
				</ul>
			{:else if groups}
				<p class="hint">{t('admin.users.groups.none')}</p>
			{/if}
			{#if others.length > 0}
				<form class="add" onsubmit={addToGroup}>
					<Select
						label={t('admin.users.groups.add')}
						bind:value={pick}
						options={[
							{ value: '', label: t('admin.groups.add.choose') },
							...others.map((g) => ({ value: String(g.id), label: g.name }))
						]}
					/>
					<Button type="submit" disabled={pick === ''}>{t('admin.groups.add.submit')}</Button>
				</form>
			{/if}
		</section>

		<section aria-labelledby="admin-user-signin">
			<SectionHeading text={t('admin.user.signIn')} id="admin-user-signin" />
			<ul class="rows">
				<li>
					<Row
						label={t('admin.user.newPassword')}
						sub={t('admin.user.newPassword.sub')}
						onclick={() => ask('requirePasswordChange')}
					/>
				</li>
				<li>
					<Row
						label={t('admin.user.resetLink')}
						sub={t('admin.user.resetLink.sub')}
						onclick={() => ask('resetLink')}
					/>
				</li>
				<li>
					<Row
						label={t('admin.user.revokeLink')}
						onclick={() =>
							void simple(
								() => revokeResetLink(u.id),
								t('admin.users.notice.resetLinkRevoked', { name: u.username })
							)}
					/>
				</li>
				{#if view.canResetMfa}<li>
						<Row
							label={t('admin.user.resetMfa')}
							sub={t('admin.user.resetMfa.sub')}
							onclick={() => ask('resetMfa')}
						/>
					</li>{/if}
				<li>
					<Row
						label={t('admin.user.signOut')}
						sub={t('admin.user.signOut.sub')}
						onclick={() => ask('signOutEverywhere')}
					/>
				</li>
			</ul>
			{#if resetLink}
				<div class="link" role="group" aria-label={t('admin.users.resetLink.label')}>
					<p class="hint">
						{t('admin.user.resetLink.shown', { until: formatDateTime(resetLink.expiresAt) })}
					</p>
					<Field
						label={t('admin.users.resetLink.address')}
						readonly
						value={resetLink.url}
						onfocus={(e) => e.currentTarget.select()}
					/>
					<div class="link-actions">
						<IconButton icon="copy" label={t('common.action.copy')} onclick={copy} />
						<Button variant="plain" onclick={() => (resetLink = null)}>
							{t('admin.users.resetLink.close')}
						</Button>
						<span role="status">{copied ? t('common.action.copied') : ''}</span>
					</div>
				</div>
			{/if}
		</section>

		<section aria-labelledby="admin-user-account">
			<SectionHeading text={t('admin.user.account')} id="admin-user-account" />
			<ul class="rows">
				{#if view.hasPicture}<li>
						<Row label={t('admin.user.removePicture')} onclick={() => ask('removePicture')} />
					</li>{/if}
				<li>
					<Row
						label={t('admin.user.storage')}
						sub={t('admin.user.storage.sub')}
						href={adminSectionHref('storage')}
					/>
				</li>
				{#if u.disabled}
					<li>
						<Row
							label={t('admin.user.enable')}
							onclick={() =>
								void simple(
									() => patchUser(u.id, { disabled: false }),
									t('admin.user.enabled', { name: u.username })
								)}
						/>
					</li>
				{:else if view.canDisable}
					<li>
						<Row
							label={t('admin.user.disable')}
							sub={t('admin.user.disable.sub')}
							onclick={() => ask('disable')}
						/>
					</li>
				{/if}
			</ul>
		</section>

		{#if view.canDelete}
			<div class="end">
				<Button variant="plain" tone="danger" onclick={() => void openDelete()}>
					{t('admin.user.delete')}
				</Button>
			</div>
		{/if}
	{/if}
</LoadState>

<ConfirmSheet
	bind:this={confirm.sheet}
	bind:open={confirm.open}
	title={confirm.action?.title ?? ''}
	text={confirm.action?.text || undefined}
	confirmLabel={confirm.action?.confirmLabel ?? ''}
	offer={confirm.offer}
	providerConfirmed={confirm.providerConfirmed}
	note={t('admin.user.logged')}
	busy={confirm.busy}
	error={confirm.error}
	canConfirm={confirm.action?.id !== 'delete' || typed === user?.username}
	onconfirm={(proof) => void confirm.confirm(proof)}
	oncancel={() => confirm.cancel()}
	onprovider={(slug) => void confirm.provider(slug)}
	confirmPasskey={confirm.confirmPasskey}
>
	{#if confirm.action?.id === 'delete' && user}
		{#if preview}
			<ul class="preview">
				{#each previewLines(preview) as line (line)}<li>{line}</li>{/each}
			</ul>
		{/if}
		<Field
			label={t('admin.user.delete.type', { name: user.username })}
			bind:value={typed}
			autocomplete="off"
			spellcheck="false"
			autocapitalize="off"
		/>
	{/if}
</ConfirmSheet>

<style>
	.who {
		display: flex;
		align-items: center;
		gap: var(--space-3);
	}
	.who p {
		margin: 0;
		min-width: 0;
		overflow-wrap: anywhere;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	section {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
		margin-top: var(--space-5);
	}
	/* The gap and the heading's margin make its 1rem step to the content. */
	section > :global(.section-heading) {
		margin-bottom: var(--space-2);
	}
	.rows,
	.preview {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.preview {
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.group {
		display: flex;
		align-items: center;
		gap: var(--space-2);
	}
	.group > :global(:first-child) {
		flex: 1;
	}
	.add {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: var(--space-2);
	}
	.link {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
	}
	.link-actions {
		display: flex;
		align-items: center;
		gap: var(--space-2);
	}
	.hint,
	.notice {
		margin: 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.notice {
		color: inherit;
	}
	.end {
		margin-top: var(--space-6);
		padding-bottom: var(--space-4);
	}
</style>
