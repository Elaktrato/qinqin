<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { apiErrorBody } from '#lib/api/client.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { formatDateTime } from '#lib/i18n/format.ts';
	import { getAuthOptions, type AuthOptions } from '#lib/api/account.ts';
	import {
		createUser,
		issueResetLink,
		revokeResetLink,
		listUsers,
		patchUser,
		revokeUserSessions,
		type AdminUserDto
	} from '#lib/api/adminUsers.ts';
	import { DEFAULT_POLICY, type PasswordPolicy } from '#lib/account/passwordRules.ts';
	import PasswordRules from '#lib/account/PasswordRules.svelte';
	import { removeUserAvatar } from '#lib/api/avatar.ts';
	import Avatar from '#lib/frame/Avatar.svelte';
	import DeleteUserDialog from './DeleteUserDialog.svelte';
	import ResetMfaDialog from './ResetMfaDialog.svelte';
	import UserGroupsDialog from './UserGroupsDialog.svelte';
	import { resetNotice, type MfaFactors } from './mfaResetView';
	import ReauthFields from './ReauthFields.svelte';
	import BulkActionsDialog from './BulkActionsDialog.svelte';
	import { doneText } from './bulkView';
	import type { BulkResult } from '#lib/api/adminUsers.ts';
	import { reauthBody, reauthError, reauthFocus, reauthNeedsCode, reauthReady, type Reauth } from './reauth';
	import { actionNeedsReauth, generateTempPassword, userRows, type UserActionId } from './usersView';
	import { Button, Chip, Field, IconButton, Panel, Section } from '#lib/ui/index.ts';
	import { useApp } from '#lib/context/context.ts';
	const app = useApp();

	let users = $state<AdminUserDto[]>([]);
	let loaded = $state(false);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	let emailPolicy = $state<AuthOptions['emailPolicy']>('off');
	let policy = $state<PasswordPolicy>(DEFAULT_POLICY);

	let username = $state('');
	let password = $state('');
	let email = $state('');
	let makeAdmin = $state(false);
	let createNote = $state('');

	// The reset link is shown once, in full; closing it forgets it.
	let resetLink = $state<{ username: string; url: string; expiresAt: string } | null>(null);
	let copied = $state(false);
	let deleting = $state<{ id: number; username: string } | null>(null);
	// The user's groups (#313): which they are in, add to one, remove from one.
	let groupsOf = $state<{ id: number; username: string } | null>(null);
	let resettingMfa = $state<{ id: number; username: string; mfa: MfaFactors } | null>(null);
	// An action waiting for the acting administrator's own password.
	let askPassword = $state<{ id: number; username: string; action: UserActionId } | null>(null);
	// Removing a picture asks once (no password: moderation, audited).
	let confirmPicture = $state<{ id: number; username: string } | null>(null);
	let confirmPictureFirst = $state<HTMLElement>();
	let ownPassword = $state('');
	let ownCode = $state('');
	let ownPasskey = $state('');
	// Creating an administrator re-authenticates too.
	let createPassword = $state('');
	let createCode = $state('');
	let createPasskey = $state('');
	// The server asked for a code although "me" says no authenticator (a stale copy).
	let sawCodeInvalid = $state(false);
	const needsCode = $derived(reauthNeedsCode(app.auth.user?.mfa, sawCodeInvalid));
	let askFields = $state<ReturnType<typeof ReauthFields> | null>(null);
	let createFields = $state<ReturnType<typeof ReauthFields> | null>(null);

	const rows = $derived(userRows(users, app.auth.user?.id ?? 0, new Date()));

	// The selection for a bulk action (#316): ids of listed people.
	let selected = $state<number[]>([]);
	let bulkOpen = $state(false);
	let bulkOpener = $state<HTMLElement>();
	const allSelected = $derived(rows.length > 0 && rows.every((r) => selected.includes(r.id)));

	function toggle(id: number, on: boolean): void {
		selected = on ? [...new Set([...selected, id])] : selected.filter((s) => s !== id);
	}

	async function closeBulk(result: BulkResult | null): Promise<void> {
		bulkOpen = false;
		if (result) {
			notice = doneText(result);
			selected = [];
			await load();
		}
		await tick();
		bulkOpener?.focus();
	}

	const message = errorText;
	const emailRequired = $derived(emailPolicy === 'required');

	/** A re-authentication refusal: fixed sentence, clear and focus the field to fix. True if it was one. */
	async function reauthRefused(err: unknown, which: 'ask' | 'create'): Promise<boolean> {
		const kind = apiErrorBody(err)?.error;
		if (which === 'ask') ownPasskey = '';
		else createPasskey = ''; // a confirmation is spent by the attempt
		if (!kind || !['wrong_password', 'password_required', 'code_invalid', 'rate_limited', 'busy', 'confirmation_invalid'].includes(kind)) return false;
		error = reauthError(kind);
		if (kind === 'code_invalid') sawCodeInvalid = true;
		const f = reauthFocus(kind);
		if (which === 'ask') {
			if (f.clear === 'code') ownCode = '';
			if (f.clear === 'password') ownPassword = '';
		} else {
			if (f.clear === 'code') createCode = '';
			if (f.clear === 'password') createPassword = '';
		}
		await tick();
		(which === 'ask' ? askFields : createFields)?.focusField(f.focus);
		return true;
	}

	async function load(): Promise<void> {
		try {
			users = await listUsers();
			selected = selected.filter((id) => users.some((u) => u.id === id));
			error = '';
		} catch (err) {
			error = message(err, t('admin.users.error.load'));
		} finally {
			loaded = true;
		}
	}

	onMount(() => {
		void load();
		getAuthOptions().then(
			(o) => ((emailPolicy = o.emailPolicy), (policy = o.passwordPolicy ?? DEFAULT_POLICY)),
			() => undefined
		);
	});

	async function create(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (busy) return;
		if (makeAdmin && !reauthReady(createPassword, needsCode, createCode, createPasskey)) return;
		busy = true;
		error = createNote = '';
		let refused: unknown = null;
		try {
			const created = await createUser({
				username: username.trim(),
				password,
				...(emailPolicy !== 'off' && email.trim() ? { email: email.trim() } : {}),
				admin: makeAdmin,
				...(makeAdmin ? reauthBody(createPassword, needsCode, createCode, createPasskey) : {})
			});
			createNote = t('admin.users.created', { name: created.username });
			username = password = email = createPassword = createCode = createPasskey = '';
			makeAdmin = false;
			await load();
		} catch (err) {
			refused = err;
			error = message(err, t('admin.users.error.create'));
		} finally {
			busy = false;
		}
		if (refused) await reauthRefused(refused, 'create');
	}

	async function run(row: { id: number; username: string }, id: UserActionId, reauth?: Reauth, confirmed = false): Promise<void> {
		if (busy) return;
		if (id === 'delete') {
			deleting = { id: row.id, username: row.username };
			return;
		}
		if (id === 'groups') {
			groupsOf = { id: row.id, username: row.username };
			return;
		}
		if (id === 'resetMfa') {
			const mfa = users.find((u) => u.id === row.id)?.mfa ?? { totp: false, email: false, passkeys: 0 };
			error = notice = '';
			resettingMfa = { id: row.id, username: row.username, mfa };
			return;
		}
		if (id === 'removePicture' && !confirmed) {
			error = notice = '';
			confirmPicture = { id: row.id, username: row.username };
			await tick();
			confirmPictureFirst?.focus();
			return;
		}
		confirmPicture = null;
		const target = users.find((u) => u.id === row.id);
		if (actionNeedsReauth(id, { admin: !!target?.admin, self: row.id === app.auth.user?.id }) && !reauth) {
			askPassword = { id: row.id, username: row.username, action: id };
			ownPassword = ownCode = ownPasskey = '';
			error = '';
			await tick();
			askFields?.focusField('password');
			return;
		}
		busy = true;
		error = notice = '';
		let refused: unknown = null;
		try {
			switch (id) {
				case 'makeAdmin':
					await patchUser(row.id, { admin: true, ...reauth });
					break;
				case 'removeAdmin':
					await patchUser(row.id, { admin: false, ...reauth });
					break;
				case 'disable':
					await patchUser(row.id, { disabled: true, ...reauth });
					break;
				case 'enable':
					await patchUser(row.id, { disabled: false });
					break;
				case 'requirePasswordChange':
					await patchUser(row.id, { mustChangePassword: true });
					notice = t('admin.users.notice.passwordChange', { name: row.username });
					break;
				case 'signOutEverywhere': {
					const out = await revokeUserSessions(row.id);
					notice = t('admin.users.notice.signedOut', { name: row.username, count: out.revoked });
					break;
				}
				case 'removePicture':
					await removeUserAvatar(row.id);
					notice = t('admin.users.notice.pictureRemoved', { name: row.username });
					break;
				case 'revokeResetLink':
					await revokeResetLink(row.id);
					notice = t('admin.users.notice.resetLinkRevoked', { name: row.username });
					break;
				case 'resetLink': {
					const out = await issueResetLink(row.id, reauth ?? { currentPassword: '' });
					resetLink = { username: row.username, url: location.origin + out.path, expiresAt: out.expiresAt };
					copied = false;
					break;
				}
			}
			if (reauth) {
				askPassword = null;
				ownPassword = ownCode = ownPasskey = '';
			}
			await load();
		} catch (err) {
			refused = err;
			error = message(err, t('admin.users.error.action'));
		} finally {
			busy = false;
		}
		// a refused re-authentication keeps the form open on the field to fix
		if (refused && reauth && !(await reauthRefused(refused, 'ask'))) askPassword = null;
	}

	async function copy(): Promise<void> {
		if (!resetLink) return;
		try {
			await navigator.clipboard.writeText(resetLink.url);
			copied = true;
		} catch {
			error = t('admin.users.error.copy');
		}
	}

	async function closeResetMfa(reset: boolean): Promise<void> {
		const who = resettingMfa?.username ?? '';
		resettingMfa = null;
		if (reset) {
			notice = resetNotice(who);
			await load();
		}
		await tick();
		document.getElementById('admin-users-heading')?.focus();
	}

	async function closeDelete(deleted: boolean): Promise<void> {
		deleting = null;
		if (deleted) await load();
		await tick();
		document.getElementById('admin-users-heading')?.focus();
	}
</script>

<Section title={t('admin.users.title')} headingId="admin-users-heading" focusable>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="ok" role="status">{notice}</p>

	{#if confirmPicture}
		{@const who = confirmPicture}
		<Panel class="link" role="group" aria-label={t('admin.users.confirm.removePicture', { name: who.username })}>
			<p>{t('admin.users.confirm.removePicture', { name: who.username })}</p>
			<Button bind:element={confirmPictureFirst} tone="danger" disabled={busy} onclick={() => run(who, 'removePicture', undefined, true)}
				>{t('settings.account.avatar.remove')}</Button
			>
			<Button onclick={() => (confirmPicture = null)}>{t('common.action.cancel')}</Button>
		</Panel>
	{/if}

	{#if askPassword}
		<form
			class="link"
			aria-label={t('admin.users.confirm.label')}
			onsubmit={(event) => {
				event.preventDefault();
				const a = askPassword;
				if (a && reauthReady(ownPassword, needsCode, ownCode, ownPasskey))
					void run({ id: a.id, username: a.username }, a.action, reauthBody(ownPassword, needsCode, ownCode, ownPasskey));
			}}
		>
			<ReauthFields
				bind:this={askFields}
				bind:password={ownPassword}
				bind:code={ownCode} bind:passkey={ownPasskey}
				{needsCode}
				passwordLabel={t('admin.users.confirm.ownPassword', { name: askPassword.username })}
			/>
			<Button type="submit" variant="primary" disabled={busy || !reauthReady(ownPassword, needsCode, ownCode, ownPasskey)}
				>{t('admin.users.confirm.submit')}</Button
			>
			<Button onclick={() => (askPassword = null)}>{t('common.action.cancel')}</Button>
		</form>
	{/if}

	{#if resetLink}
		<Panel class="link" role="group" aria-label={t('admin.users.resetLink.label')}>
			<p>
				<Msg
					key="admin.users.resetLink.text"
					args={{ name: resetLink.username, until: formatDateTime(resetLink.expiresAt) }}
					>{#snippet strong(text: string)}<strong>{text}</strong>{/snippet}</Msg
				>
			</p>
			<Field
				label={t('admin.users.resetLink.address')}
				readonly
				value={resetLink.url}
				onfocus={(e) => e.currentTarget.select()}
			/>
			<div class="row-actions">
				<IconButton icon="copy" label={t('common.action.copy')} onclick={copy} />
				<Button onclick={() => (resetLink = null)}>{t('admin.users.resetLink.close')}</Button>
				<span role="status">{copied ? t('common.action.copied') : ''}</span>
			</div>
		</Panel>
	{/if}

	{#if loaded && selected.length > 0}
		<Button bind:element={bulkOpener} tone="danger" disabled={busy} onclick={() => (bulkOpen = true)}
			>{t('admin.bulk.selected.open', { count: selected.length })}</Button
		>
	{/if}
	{#if bulkOpen}<BulkActionsDialog scope={{ userIds: selected }} onclose={closeBulk} />{/if}

	{#if loaded}
		<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrolling region is keyboard reachable, WCAG 2.1.1) -->
		<div class="ui-table-scroll" tabindex="0" role="region" aria-label={t('admin.users.title')}>
			<table class="ui-table" aria-label={t('admin.users.title')}>
				<thead>
					<tr>
						<th scope="col" class="pick">
							<input
								type="checkbox"
								aria-label={t('admin.users.selectAll')}
								checked={allSelected}
								onchange={(e) => (selected = e.currentTarget.checked ? rows.map((r) => r.id) : [])}
							/>
						</th>
						<th scope="col">{t('admin.users.col.username')}</th>
						{#if emailPolicy !== 'off'}<th scope="col">{t('admin.users.col.email')}</th>{/if}
						<th scope="col">{t('admin.users.col.role')}</th>
						<th scope="col">{t('admin.users.col.status')}</th>
						<th scope="col">{t('admin.users.col.lastSeen')}</th>
						<th scope="col">{t('admin.users.col.actions')}</th>
					</tr>
				</thead>
				<tbody>
					{#each rows as row (row.id)}
						<tr>
							<td class="pick">
								<input
									type="checkbox"
									aria-label={t('admin.users.select', { name: row.username })}
									checked={selected.includes(row.id)}
									onchange={(e) => toggle(row.id, e.currentTarget.checked)}
								/>
							</td>
							<th scope="row"><span class="who"><Avatar name={row.username} src={row.avatarUrl} />{row.username}</span>{#if row.self} <Chip>{t('admin.users.you')}</Chip>{/if}</th>
							{#if emailPolicy !== 'off'}<td>{row.email}</td>{/if}
							<td>{row.role}</td>
							<td>{#each row.status as s (s)}<Chip>{s}</Chip>{/each}</td>
							<td>{row.lastSeen}</td>
							<td>
								<details>
									<summary>{t('admin.users.actionsFor', { name: row.username })}</summary>
									<ul class="actions">
										{#each row.actions as action (action.id)}
											<li>
												<Button
													tone={/delete|disable|removeAdmin|resetMfa|removePicture/i.test(action.id) ? 'danger' : 'default'}
													disabled={busy || action.disabled}
													aria-describedby={action.reason ? `why-${row.id}-${action.id}` : undefined}
													onclick={() => run(row, action.id)}>{action.label}</Button
												>
												{#if action.reason}<span class="hint" id="why-{row.id}-{action.id}">{action.reason}</span>{/if}
											</li>
										{/each}
									</ul>
								</details>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}

	<Section title={t('admin.users.create.title')} level={3}>
	<form onsubmit={create} class="stack">
		<Field label={t('admin.users.create.username')} bind:value={username} autocomplete="off" required />
		<div class="row">
			<Field
				label={t('admin.users.create.tempPassword')}
				bind:value={password}
				autocomplete="off"
				required
				aria-describedby="admin-user-pw-rules"
			/>
			<Button onclick={() => (password = generateTempPassword())}>{t('admin.users.create.generate')}</Button>
		</div>
		<PasswordRules id="admin-user-pw-rules" {password} {username} {policy} />
		{#if emailPolicy !== 'off'}
			<Field
				label={emailRequired ? t('admin.users.create.email') : t('admin.users.create.emailOptional')}
				type="email"
				bind:value={email}
				required={emailRequired}
			/>
		{/if}
		<label class="check"><input type="checkbox" bind:checked={makeAdmin} /> {t('admin.users.create.admin')}</label>
		{#if makeAdmin}
			<div class="reauth">
				<ReauthFields
					bind:this={createFields}
					bind:password={createPassword}
					bind:code={createCode} bind:passkey={createPasskey}
					{needsCode}
					passwordLabel={t('admin.users.create.ownPassword')}
				/>
			</div>
		{/if}
		<p class="ok" role="status">{createNote}</p>
		<Button type="submit" variant="primary" disabled={busy || (makeAdmin && !reauthReady(createPassword, needsCode, createCode, createPasskey))}
			>{t('admin.users.create.submit')}</Button
		>
	</form>
	</Section>
</Section>

{#if deleting}
	<DeleteUserDialog id={deleting.id} username={deleting.username} onclose={closeDelete} />
{/if}

{#if groupsOf}
	<UserGroupsDialog id={groupsOf.id} username={groupsOf.username} onclose={() => (groupsOf = null)} />
{/if}

{#if resettingMfa}
	<ResetMfaDialog
		id={resettingMfa.id}
		username={resettingMfa.username}
		mfa={resettingMfa.mfa}
		onclose={closeResetMfa}
		ongone={() => void load()}
	/>
{/if}

<style>
	.pick input {
		inline-size: 1.25rem;
		block-size: 1.25rem;
	}

	.who {
		display: inline-flex;
		align-items: center;
		gap: var(--space-2);
	}
	.stack {
		display: grid;
		gap: var(--space-3);
		max-width: 26rem;
	}

	label.check {
		display: flex;
		gap: var(--space-2);
		align-items: center;
		min-height: var(--hit);
	}

	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: end;
	}

	.row :global(.field) {
		flex: 1 1 14rem;
	}

	.link {
		display: grid;
		gap: var(--space-2);
		margin-block: var(--space-3);
	}

	.row-actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}

	.actions {
		list-style: none;
		margin: var(--space-1) 0 0;
		padding: 0;
		display: grid;
		gap: var(--space-1);
	}

	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
		margin: 0;
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}

	.ok {
		min-height: 1.2em;
		margin-block: var(--space-1);
	}
</style>
