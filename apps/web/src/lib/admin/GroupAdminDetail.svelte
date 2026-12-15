<script lang="ts">
	// One group, as the server administrator manages it (#313; AdminGroups board, #367), at
	// `/settings?tab=admin&section=groups&id=N`: name, description, lock and whether its group admins' invites may
	// create accounts; the members as rows with their role and Remove as red text; adding any account at once; what
	// members can do and the group's defaults; signing the group out; deleting the group as red text at the end.
	// Making a group admin, removing a member, allowing new accounts and deleting the group go through the confirm
	// sheet with the administrator's re-authentication (docs/contracts/groups/reauth.json, admin-reauth.json).
	//
	// API: <GroupAdminDetail id />
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { listUsers, type AdminUserDto } from '#lib/api/adminUsers.ts';
	import {
		adminDeleteGroup,
		adminGetGroup,
		adminPatchGroup,
		adminRemoveMember,
		adminSetMember,
		type AdminGroup,
		type GroupMember,
		type GroupRole
	} from '#lib/api/groups.ts';
	import { useApp } from '#lib/context/context.ts';
	import { groupPatchNeedsReauth, memberRoleNeedsReauth, roleLabel, statusLabel } from '#lib/groups/rules.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, PageHead, Row, SectionHeading, Select, StateNote, SwitchRow } from '#lib/ui/index.ts';
	import DefaultsEditor from '#lib/groups/defaults/DefaultsEditor.svelte';
	import AdminConfirmSheet from './AdminConfirmSheet.svelte';
	import { AdminConfirm, type AdminAction } from './adminConfirm.svelte.ts';
	import BulkActionsDialog from './BulkActionsDialog.svelte';
	import { doneText } from './bulkView';
	import GroupPermissionsAdmin from './GroupPermissionsAdmin.svelte';
	import type { Reauth } from './reauth';
	import { adminGroupHref, adminSectionHref } from './sections';

	let { id }: { id: number } = $props();
	const app = useApp();
	// svelte-ignore state_referenced_locally (the page is keyed by the group's id)
	const here = adminGroupHref(id);
	const confirm = new AdminConfirm({ here: () => here, mfa: () => app.auth.user?.mfa });

	let group = $state<AdminGroup | null>(null);
	let members = $state<GroupMember[]>([]);
	let users = $state<AdminUserDto[]>([]);
	let loadError = $state('');
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	let name = $state('');
	let description = $state('');
	let locked = $state(false);
	let allowNewAccounts = $state(false);
	let addUser = $state('');
	let addRole = $state<GroupRole>('member');
	let typed = $state('');
	let bulkOpen = $state(false);
	// Bumped after a refused or cancelled change: the controls show the stored values again.
	let shown = $state(0);

	const candidates = $derived(
		users.filter((u) => !u.disabled && !members.some((m) => m.id === u.id && m.status === 'active'))
	);
	const roleOptions = $derived([
		{ value: 'member', label: roleLabel('member') },
		{ value: 'groupAdmin', label: roleLabel('groupAdmin') }
	]);

	function show(g: AdminGroup): void {
		group = g;
		name = g.name;
		description = g.description;
		locked = g.locked;
		allowNewAccounts = g.allowNewAccounts;
	}

	async function load(): Promise<void> {
		try {
			const out = await adminGetGroup(id);
			show(out.group);
			members = out.members;
			loadError = '';
		} catch (err) {
			loadError = errorText(err, t('groups.error.load'));
		}
	}

	onMount(() => {
		void load().then(() => confirm.resume(actionFor));
		listUsers().then(
			(list) => (users = list),
			() => {}
		);
	});

	function action(
		which: string,
		title: string,
		text: string,
		confirmLabel: string,
		run: (r: Reauth) => Promise<void>,
		done: string
	): AdminAction {
		return {
			id: which,
			title,
			text,
			confirmLabel,
			reauth: true,
			failed: t('groups.error.action'),
			oncancel: () => shown++,
			run: async (proof) => {
				await run(proof ?? { currentPassword: '' });
				notice = done;
				await load();
			}
		};
	}

	/** Every re-authenticated action of this page by its id (also for the way back from a linked-account sign-in). */
	function actionFor(which: string): AdminAction | null {
		const g = group;
		if (!g) return null;
		if (which === 'delete') {
			return action(
				which,
				t('admin.groups.delete.title', { name: g.name }),
				t('admin.groups.delete.what', { count: g.memberCount }),
				t('admin.groups.delete.submit'),
				async (r) => {
					await adminDeleteGroup(id, typed, r);
					await goto(adminSectionHref('groups'));
				},
				''
			);
		}
		if (which.startsWith('patch:')) {
			let patch: { name: string; description: string; locked: boolean; allowNewAccounts: boolean };
			try {
				patch = JSON.parse(which.slice('patch:'.length));
			} catch {
				return null;
			}
			if (typeof patch?.name !== 'string' || typeof patch.allowNewAccounts !== 'boolean') return null;
			return action(
				which,
				t('admin.groups.confirm.title'),
				t('admin.groups.confirm.newAccounts'),
				t('admin.groups.confirm.submit'),
				async (r) => {
					show((await adminPatchGroup(id, { ...patch, ...r })).group);
				},
				t('groups.settings.saved')
			);
		}
		const role = /^role:(\d+):(member|groupAdmin)$/.exec(which);
		if (role) {
			const u = users.find((x) => x.id === Number(role[1])) ?? members.find((x) => x.id === Number(role[1]));
			if (!u) return null;
			const to = role[2] as GroupRole;
			return action(
				which,
				t('admin.groups.confirm.title'),
				t('admin.groups.confirm.groupAdmin', { name: u.username }),
				t('admin.groups.confirm.submit'),
				async (r) => {
					await adminSetMember(id, u.id, to, r);
				},
				t('admin.groups.roleSet', { name: u.username, role: roleLabel(to) })
			);
		}
		const out = /^remove:(\d+)$/.exec(which);
		const m = out ? members.find((x) => x.id === Number(out[1])) : undefined;
		if (!m) return null;
		return action(
			which,
			t('admin.groups.confirm.remove', { name: m.username }),
			t('admin.user.removeGroup.text'),
			t('admin.user.removeGroup.confirm'),
			async (r) => {
				await adminRemoveMember(id, m.id, r);
			},
			t('groups.members.removed', { name: m.username })
		);
	}

	function ask(which: string): void {
		notice = error = '';
		typed = '';
		const a = actionFor(which);
		if (a) confirm.ask(a);
	}

	async function plain(run: () => Promise<unknown>, done: string): Promise<void> {
		busy = true;
		error = notice = '';
		try {
			await run();
			notice = done;
			await load();
		} catch (err) {
			error = errorText(err, t('groups.error.action'));
			shown++;
		} finally {
			busy = false;
		}
	}

	function save(event: SubmitEvent): void {
		event.preventDefault();
		if (!group || busy) return;
		const patch = { name, description, locked, allowNewAccounts };
		if (groupPatchNeedsReauth(group, patch)) ask(`patch:${JSON.stringify(patch)}`);
		else void plain(async () => show((await adminPatchGroup(id, patch)).group), t('groups.settings.saved'));
	}

	function setRole(u: { id: number; username: string }, role: GroupRole): void {
		if (memberRoleNeedsReauth(role)) {
			// The person may not be a member yet: keep them findable for the action.
			if (!users.some((x) => x.id === u.id) && !members.some((x) => x.id === u.id)) return;
			ask(`role:${u.id}:${role}`);
		} else {
			void plain(
				() => adminSetMember(id, u.id, role),
				t('admin.groups.roleSet', { name: u.username, role: roleLabel(role) })
			);
		}
	}

	function add(event: SubmitEvent): void {
		event.preventDefault();
		const u = users.find((x) => String(x.id) === addUser);
		if (!u) return;
		setRole(u, addRole);
		addUser = '';
	}
</script>

<PageHead
	title={group?.name ?? t('admin.section.groups')}
	back={adminSectionHref('groups')}
	backLabel={t('admin.groups.back')}
/>
{#if loadError && !group}
	<StateNote kind="error" text={loadError} action={{ label: t('common.action.retry'), onclick: () => void load() }} />
{:else if group}
	{@const g = group}
	{#if g.adminCount === 0}<p class="muted">{t('admin.groups.noAdminsHint')}</p>{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="notice" role="status">{notice}</p>

	{#key shown}
		<section aria-labelledby="group-settings">
			<SectionHeading text={t('admin.groups.settings')} id="group-settings" />
			<form class="stack" onsubmit={save}>
				<Field label={t('groups.field.name')} bind:value={name} maxlength={80} required autocomplete="off" />
				<Field label={t('groups.field.description')} multiline bind:value={description} maxlength={500} />
				<SwitchRow label={t('groups.field.locked')} bind:checked={locked} />
				<SwitchRow
					label={t('admin.groups.field.newAccounts')}
					sub={t('admin.groups.field.newAccountsHint')}
					bind:checked={allowNewAccounts}
				/>
				<div><Button type="submit" disabled={busy}>{t('groups.settings.save')}</Button></div>
			</form>
		</section>

		<section aria-labelledby="group-members">
			<SectionHeading text={t('groups.members.title')} id="group-members" />
			<ul class="rows" aria-label={t('groups.members.title')}>
				{#each members as m (m.id)}
					<li>
						<Row label={m.username} sub={m.status === 'pending' ? statusLabel(m.status) : undefined} />
						<div class="member-actions">
							<Select
								label={t('admin.groups.roleOf', { name: m.username })}
								hideLabel
								value={m.role}
								options={roleOptions}
								disabled={busy}
								onchange={(e) => setRole(m, (e.currentTarget as HTMLSelectElement).value as GroupRole)}
							/>
							<Button
								variant="plain"
								tone="danger"
								disabled={busy}
								aria-label={t('groups.members.removeNamed', { name: m.username })}
								onclick={() => ask(`remove:${m.id}`)}
							>
								{t('groups.members.remove')}
							</Button>
						</div>
					</li>
				{:else}
					<li class="muted">{t('admin.groups.noMembers')}</li>
				{/each}
			</ul>
			<form class="stack" onsubmit={add}>
				<Select
					label={t('admin.groups.add.user')}
					bind:value={addUser}
					options={[
						{ value: '', label: t('admin.groups.add.choose') },
						...candidates.map((u) => ({ value: String(u.id), label: u.username }))
					]}
				/>
				<Select label={t('admin.groups.add.role')} bind:value={addRole} options={roleOptions} />
				<div>
					<Button type="submit" disabled={busy || addUser === ''}>{t('admin.groups.add.submit')}</Button>
				</div>
			</form>
		</section>
	{/key}

	<GroupPermissionsAdmin groupId={id} />

	<DefaultsEditor scope={{ kind: 'adminGroup', groupId: id }} />

	<section aria-labelledby="group-everyone">
		<SectionHeading text={t('admin.bulk.everyone.heading')} id="group-everyone" />
		<Row label={t('admin.bulk.group.open')} onclick={() => (bulkOpen = true)} />
	</section>
	{#if bulkOpen}
		<BulkActionsDialog
			scope={{ groupId: id }}
			{here}
			groupName={g.name}
			onclose={(result) => {
				bulkOpen = false;
				if (result) notice = doneText(result);
			}}
		/>
	{/if}

	<div class="end">
		<Button variant="plain" tone="danger" disabled={busy} onclick={() => ask('delete')}>
			{t('admin.groups.delete.open')}
		</Button>
	</div>
{/if}

<AdminConfirmSheet {confirm} canConfirm={confirm.action?.id !== 'delete' || typed === group?.name}>
	{#if confirm.action?.id === 'delete' && group}
		<p class="muted">{t('admin.groups.delete.keeps')} {t('admin.groups.delete.cannotUndo')}</p>
		<Field
			label={t('admin.groups.delete.typeToConfirm', { name: group.name })}
			bind:value={typed}
			autocomplete="off"
			spellcheck="false"
			autocapitalize="off"
		/>
	{/if}
</AdminConfirmSheet>

<style>
	section {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
		margin-top: var(--space-5);
	}

	.stack {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
		max-width: 28rem;
	}

	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.member-actions {
		display: flex;
		flex-wrap: wrap;
		justify-content: flex-end;
		align-items: center;
		gap: var(--space-2);
	}

	.end {
		margin-top: var(--space-6);
		padding-bottom: var(--space-4);
	}

	p {
		margin: 0;
	}

	.muted {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.notice:empty {
		display: none;
	}

	.error {
		color: var(--readable-bad);
	}
</style>
