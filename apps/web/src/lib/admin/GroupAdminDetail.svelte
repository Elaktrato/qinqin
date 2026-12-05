<script lang="ts">
	// One group, as the server administrator manages it (#313): name, description, lock and whether its group
	// admins' invites may create accounts; the members with their roles (making a group admin, removing a member and
	// allowing new accounts ask for the administrator's own password first: docs/contracts/groups/reauth.json); adding any
	// account at once; deleting the group.
	import { onMount, tick } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { apiErrorBody } from '#lib/api/client.ts';
	import { listUsers, type AdminUserDto } from '#lib/api/adminUsers.ts';
	import {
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
	import { Button, Chip, Field, Section, Select } from '#lib/ui/index.ts';
	import DeleteGroupDialog from './DeleteGroupDialog.svelte';
	import BulkActionsDialog from './BulkActionsDialog.svelte';
	import { doneText } from './bulkView';
	import GroupPermissionsAdmin from './GroupPermissionsAdmin.svelte';
	import DefaultsEditor from '#lib/groups/defaults/DefaultsEditor.svelte';
	import ReauthFields from './ReauthFields.svelte';
	import { reauthBody, reauthError, reauthFocus, reauthNeedsCode, reauthReady, type Reauth } from './reauth';

	let { id, onclose }: { id: number; onclose: () => void } = $props();
	const app = useApp();

	let group = $state<AdminGroup | null>(null);
	let members = $state<GroupMember[]>([]);
	let users = $state<AdminUserDto[]>([]);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	let name = $state('');
	let description = $state('');
	let locked = $state(false);
	let allowNewAccounts = $state(false);
	let addUser = $state('');
	let addRole = $state<GroupRole>('member');
	let deleting = $state(false);
	// #316: require new passwords or sign out the group's active members.
	let bulkOpen = $state(false);
	let back = $state<HTMLElement | undefined>(undefined);

	// An action waiting for the administrator's own password.
	let asking = $state<{ label: string; run: (r: Reauth) => Promise<void> } | null>(null);
	let password = $state('');
	let code = $state('');
	let passkey = $state('');
	let sawCodeInvalid = $state(false);
	let fields = $state<ReturnType<typeof ReauthFields> | null>(null);
	const needsCode = $derived(reauthNeedsCode(app.auth.user?.mfa, sawCodeInvalid));

	const candidates = $derived(users.filter((u) => !u.disabled && !members.some((m) => m.id === u.id && m.status === 'active')));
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
		} catch (err) {
			error = errorText(err, t('groups.error.load'));
		}
	}

	onMount(() => {
		void load();
		listUsers().then(
			(list) => (users = list),
			() => {}
		);
		void tick().then(() => back?.focus());
	});

	async function act(fn: (r?: Reauth) => Promise<void>, done: string, reauth?: Reauth): Promise<boolean> {
		busy = true;
		error = '';
		notice = '';
		try {
			await fn(reauth);
			notice = done;
			await load();
			return true;
		} catch (err) {
			const b = apiErrorBody(err);
			if (reauth) {
				error = reauthError(b?.error, errorText(err, t('groups.error.action')));
				if (b?.error === 'code_invalid') sawCodeInvalid = true;
				const f = reauthFocus(b?.error);
				if (f.clear === 'code') code = '';
				if (f.clear === 'password') password = '';
				await tick();
				fields?.focusField(f.focus);
			} else {
				error = errorText(err, t('groups.error.action'));
			}
			return false;
		} finally {
			busy = false;
			passkey = ''; // a confirmation is spent by the attempt
		}
	}

	/** Runs fn at once, or first asks for the password when the server's rule says so. */
	function maybeAsk(needs: boolean, label: string, fn: (r?: Reauth) => Promise<void>, done: string): void {
		if (!needs) {
			void act(fn, done);
			return;
		}
		password = '';
		code = '';
		passkey = '';
		asking = { label, run: async (r) => fn(r) };
		void tick().then(() => fields?.focusField('password'));
		pendingDone = done;
	}
	let pendingDone = '';

	async function confirmAsk(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!asking || !reauthReady(password, needsCode, code, passkey)) return;
		const ok = await act(asking.run as (r?: Reauth) => Promise<void>, pendingDone, reauthBody(password, needsCode, code, passkey));
		if (ok) asking = null;
	}

	function save(event: SubmitEvent): void {
		event.preventDefault();
		if (!group || busy) return;
		const patch = { name, description, locked, allowNewAccounts };
		maybeAsk(
			groupPatchNeedsReauth(group, patch),
			t('admin.groups.confirm.newAccounts'),
			async (r) => show((await adminPatchGroup(id, { ...patch, ...r })).group),
			t('groups.settings.saved')
		);
	}

	function setRole(m: { id: number; username: string }, role: GroupRole): void {
		maybeAsk(
			memberRoleNeedsReauth(role),
			t('admin.groups.confirm.groupAdmin', { name: m.username }),
			async (r) => void (await adminSetMember(id, m.id, role, r)),
			t('admin.groups.roleSet', { name: m.username, role: roleLabel(role) })
		);
	}

	function add(event: SubmitEvent): void {
		event.preventDefault();
		const u = users.find((x) => String(x.id) === addUser);
		if (!u) return;
		setRole(u, addRole);
		addUser = '';
	}

	// Taking someone out of a group re-authenticates (#367, contract 149).
	const remove = (m: GroupMember) =>
		maybeAsk(
			true,
			t('admin.groups.confirm.remove', { name: m.username }),
			async (r) => adminRemoveMember(id, m.id, r ?? { currentPassword: '' }),
			t('groups.members.removed', { name: m.username })
		);
</script>

<div class="detail">
	<p><Button bind:element={back} onclick={onclose}>{t('admin.groups.back')}</Button></p>
	{#if group}
		<Section title={group.name}>
			{#if group.adminCount === 0}<p class="muted">{t('admin.groups.noAdminsHint')}</p>{/if}
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<p class="notice" role="status">{notice}</p>

			{#if asking}
				<form class="ask" onsubmit={confirmAsk} aria-label={asking.label}>
					<p>{asking.label}</p>
					<ReauthFields bind:this={fields} bind:password bind:code bind:passkey {needsCode} />
					<div class="actions">
						<Button type="submit" variant="primary" disabled={busy || !reauthReady(password, needsCode, code, passkey)}>{t('admin.groups.confirm.submit')}</Button>
						<Button disabled={busy} onclick={() => (asking = null)}>{t('common.action.cancel')}</Button>
					</div>
				</form>
			{/if}

			<form class="stack" onsubmit={save}>
				<Field label={t('groups.field.name')} bind:value={name} maxlength={80} required autocomplete="off" />
				<Field label={t('groups.field.description')} multiline bind:value={description} maxlength={500} />
				<label class="check">
					<input type="checkbox" bind:checked={locked} />
					<span>{t('groups.field.locked')}</span>
				</label>
				<label class="check">
					<input type="checkbox" bind:checked={allowNewAccounts} />
					<span>{t('admin.groups.field.newAccounts')}</span>
				</label>
				<p class="muted">{t('admin.groups.field.newAccountsHint')}</p>
				<Button type="submit" disabled={busy || asking !== null}>{t('groups.settings.save')}</Button>
			</form>
		</Section>

		<Section title={t('groups.members.title')} level={3}>
			<ul class="rows" aria-label={t('groups.members.title')}>
				{#each members as m (m.id)}
					<li>
						<span class="name">{m.username}</span>
						{#if m.status === 'pending'}<Chip>{statusLabel(m.status)}</Chip>{/if}
						<Select
							label={t('admin.groups.roleOf', { name: m.username })}
							hideLabel
							value={m.role}
							options={roleOptions}
							disabled={busy || asking !== null}
							onchange={(e) => setRole(m, (e.currentTarget as HTMLSelectElement).value as GroupRole)}
						/>
						<Button tone="danger" disabled={busy} aria-label={t('groups.members.removeNamed', { name: m.username })}
							onclick={() => remove(m)}>{t('groups.members.remove')}</Button
						>
					</li>
				{:else}
					<li class="muted">{t('admin.groups.noMembers')}</li>
				{/each}
			</ul>
			<form class="stack add" onsubmit={add}>
				<Select
					label={t('admin.groups.add.user')}
					bind:value={addUser}
					options={[{ value: '', label: t('admin.groups.add.choose') }, ...candidates.map((u) => ({ value: String(u.id), label: u.username }))]}
				/>
				<Select label={t('admin.groups.add.role')} bind:value={addRole} options={roleOptions} />
				<Button type="submit" disabled={busy || addUser === '' || asking !== null}>{t('admin.groups.add.submit')}</Button>
			</form>
		</Section>

		<GroupPermissionsAdmin groupId={id} />

		<DefaultsEditor scope={{ kind: 'adminGroup', groupId: id }} />

		<div class="danger">
			<Button tone="danger" disabled={busy} onclick={() => (bulkOpen = true)}>{t('admin.bulk.group.open')}</Button>
			<Button tone="danger" disabled={busy} onclick={() => (deleting = true)}>{t('admin.groups.delete.open')}</Button>
		</div>
		{#if bulkOpen}
			<BulkActionsDialog
				scope={{ groupId: id }}
				groupName={group.name}
				onclose={(result) => {
					bulkOpen = false;
					if (result) notice = doneText(result);
				}}
			/>
		{/if}
		{#if deleting}
			<DeleteGroupDialog
				{id}
				name={group.name}
				members={group.memberCount}
				onclose={(deleted) => {
					deleting = false;
					if (deleted) onclose();
				}}
			/>
		{/if}
	{:else if error}
		<p class="error" role="alert">{error}</p>
	{/if}
</div>

<style>
	.stack {
		display: grid;
		gap: var(--space-3);
		max-width: 26rem;
	}

	.add {
		margin-top: var(--space-4);
	}

	.ask {
		display: grid;
		gap: var(--space-2);
		margin-bottom: var(--space-4);
		max-width: 26rem;
	}

	.ask p {
		margin: 0;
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

	.name {
		font-weight: var(--weight-strong);
		overflow-wrap: anywhere;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.danger {
		margin-top: var(--space-6);
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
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
