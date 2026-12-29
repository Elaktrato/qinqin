<script lang="ts">
	// A new account (#367; AdminUserNew board): user name, the address when the server keeps them, a temporary
	// password (or "New" to make one) which they must change at their first sign-in, the role and the groups to add
	// them to (as members). A server admin asks the administrator to confirm it's them first (the confirm sheet;
	// a password or a passkey — not the linked-account way, which would keep the new account's temporary password in
	// the tab while the browser is away: plan Ruling). Then a result card gives the way in: the user name and the
	// temporary password to hand over, copied in one go, and a link to the account's page (the designer review: the
	// account's page opened at once and the temporary password was gone).
	//
	// API: <AdminUserNew />
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { getAuthOptions, type AuthOptions } from '#lib/api/account.ts';
	import { createUser } from '#lib/api/adminUsers.ts';
	import { adminGroups, adminSetMember, type AdminGroup } from '#lib/api/groups.ts';
	import { DEFAULT_POLICY, type PasswordPolicy } from '#lib/account/passwordRules.ts';
	import PasswordRules from '#lib/account/PasswordRules.svelte';
	import { browserPasskeys } from '#lib/account/passkeyFlow.ts';
	import { adminReauthBody, passkeyConfirmer, reauthOffer } from '#lib/account/reauthOffer.ts';
	import { useApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, CheckGrid, ConfirmSheet, Field, PageHead, RadioList, SectionHeading } from '#lib/ui/index.ts';
	import type { ReauthProof } from '#lib/ui/reauth.ts';
	import { confirmRefusal } from './adminConfirm.svelte.ts';
	import { adminSectionHref, adminUserHref } from './sections';
	import { generateTempPassword } from './usersView';

	const app = useApp();
	let username = $state('');
	let email = $state('');
	let password = $state('');
	let role = $state<'member' | 'admin'>('member');
	let groups = $state<AdminGroup[]>([]);
	let inGroups = $state<string[]>([]);
	let emailPolicy = $state<AuthOptions['emailPolicy']>('off');
	let policy = $state<PasswordPolicy>(DEFAULT_POLICY);
	let busy = $state(false);
	let error = $state('');
	let sheetOpen = $state(false);
	let sheetError = $state('');
	let sheet = $state<{ focusField(which: 'password' | 'code'): Promise<void> } | null>(null);
	/** The account just made, with the temporary password to hand over (shown once, on this page only). */
	let made = $state<{ id: number; username: string; password: string } | null>(null);
	let copied = $state(false);

	async function copyWayIn(): Promise<void> {
		if (!made) return;
		const text = `${t('admin.user.new.done.username')}: ${made.username}\n${t('admin.user.new.done.password')}: ${made.password}`;
		try {
			await navigator.clipboard.writeText(text);
			copied = true;
		} catch {
			copied = false;
		}
	}

	function another(): void {
		made = null;
		copied = false;
		username = email = password = '';
		inGroups = [];
		role = 'member';
	}

	const passkeys = typeof window !== 'undefined' && browserPasskeys(window) !== null;
	// No provider way here (see above): the route takes it, this sheet does not offer it.
	const offer = $derived(
		reauthOffer(
			{ hasPassword: true, mfa: app.auth.user?.mfa, linked: [] },
			{ password: true, passkey: true, provider: false },
			{ passkeysSupported: passkeys, inShell: false }
		)
	);
	const emailShown = $derived(emailPolicy !== 'off');
	const emailRequired = $derived(emailPolicy === 'required');
	const ready = $derived(username.trim() !== '' && password !== '' && (!emailRequired || email.trim() !== ''));

	onMount(() => {
		getAuthOptions().then(
			(o) => ((emailPolicy = o.emailPolicy), (policy = o.passwordPolicy ?? DEFAULT_POLICY)),
			() => undefined
		);
		adminGroups().then(
			(list) => (groups = list),
			() => undefined
		);
	});

	function submit(event: SubmitEvent): void {
		event.preventDefault();
		if (!ready || busy) return;
		error = '';
		if (role === 'admin') {
			sheetError = '';
			sheetOpen = true;
			return;
		}
		void create(null);
	}

	async function create(proof: ReauthProof | null): Promise<void> {
		busy = true;
		sheetError = '';
		try {
			const created = await createUser({
				username: username.trim(),
				password,
				...(emailShown && email.trim() ? { email: email.trim() } : {}),
				admin: role === 'admin',
				...(proof ? adminReauthBody(proof) : {})
			});
			sheetOpen = false;
			for (const id of inGroups) await adminSetMember(Number(id), created.id, 'member').catch(() => undefined);
			made = { id: created.id, username: username.trim(), password };
			password = '';
		} catch (err) {
			const refused = confirmRefusal(err);
			if (refused.reauth) {
				sheetError = refused.text;
				if (refused.focus) void sheet?.focusField(refused.focus);
			} else {
				sheetOpen = false;
				error = errorText(err, t('admin.users.error.create'));
			}
		} finally {
			busy = false;
		}
	}
</script>

<PageHead title={t('admin.section.userNew')} back={adminSectionHref('users')} backLabel={t('admin.section.users')} />

{#if made}
	<section class="made" aria-labelledby="admin-new-made">
		<h2 id="admin-new-made">{t('admin.user.new.done.title', { name: made.username })}</h2>
		<p class="hint">{t('admin.user.new.done.text')}</p>
		<dl>
			<dt>{t('admin.user.new.done.username')}</dt>
			<dd>{made.username}</dd>
			<dt>{t('admin.user.new.done.password')}</dt>
			<dd class="secret">{made.password}</dd>
		</dl>
		<div class="actions">
			<Button variant="primary" onclick={() => void copyWayIn()}>{t('admin.user.new.done.copy')}</Button>
			<Button href={adminUserHref(made.id)}>{t('admin.user.new.done.open')}</Button>
			<Button variant="plain" onclick={another}>{t('admin.user.new.done.another')}</Button>
		</div>
		<p class="hint" role="status">{copied ? t('admin.user.new.done.copied') : ''}</p>
	</section>
{:else}
	<form class="new" onsubmit={submit}>
		<Field
			label={t('admin.users.create.username')}
			bind:value={username}
			autocomplete="off"
			autocapitalize="off"
			spellcheck="false"
			required
		/>
		{#if emailShown}
			<Field
				label={emailRequired ? t('admin.users.create.email') : t('admin.users.create.emailOptional')}
				type="email"
				bind:value={email}
				required={emailRequired}
			/>
		{/if}
		<div class="password">
			<Field
				label={t('admin.users.create.tempPassword')}
				bind:value={password}
				autocomplete="off"
				spellcheck="false"
				required
				aria-describedby="admin-new-pw-rules"
			/>
			<Button variant="plain" onclick={() => (password = generateTempPassword())}>
				{t('admin.users.create.generate')}
			</Button>
		</div>
		<p class="hint">{t('admin.user.new.firstSignIn')}</p>
		<PasswordRules id="admin-new-pw-rules" {password} {username} {policy} />

		<SectionHeading text={t('admin.user.role')} />
		<RadioList
			label={t('admin.user.serverRole')}
			bind:value={role}
			options={[
				{ value: 'member', label: t('admin.users.role.member') },
				{ value: 'admin', label: t('admin.users.role.admin'), sub: t('admin.user.new.adminSub') }
			]}
		/>

		{#if groups.length > 0}
			<SectionHeading text={t('admin.user.new.groups')} />
			<CheckGrid
				label={t('admin.user.new.groups')}
				bind:values={inGroups}
				options={groups.map((g) => ({ value: String(g.id), label: g.name }))}
				columns={1}
			/>
		{/if}

		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<Button type="submit" variant="primary" wide {busy} disabled={!ready}>{t('admin.users.create.submit')}</Button>
	</form>
{/if}

<ConfirmSheet
	bind:this={sheet}
	bind:open={sheetOpen}
	title={t('admin.user.new.confirmTitle', { name: username.trim() })}
	text={t('admin.user.makeAdmin.text')}
	confirmLabel={t('admin.users.create.submit')}
	{offer}
	note={t('admin.user.logged')}
	{busy}
	error={sheetError}
	onconfirm={(proof) => void create(proof)}
	confirmPasskey={passkeys ? passkeyConfirmer(window) : undefined}
/>

<style>
	.new {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
		max-width: 32rem;
	}
	/* The gap and the heading's margin make its 1rem step to the choice below. */
	.new > :global(.section-heading) {
		margin-bottom: var(--space-1);
	}
	.password {
		display: flex;
		align-items: end;
		gap: var(--space-2);
	}
	.password > :global(:first-child) {
		flex: 1;
	}
	.hint {
		margin: 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
		font-size: var(--font-size-s);
	}
	.made {
		display: grid;
		gap: var(--space-3);
		max-width: 32rem;
	}
	.made h2 {
		margin: 0;
		font-size: var(--font-size-section);
		font-weight: var(--weight-heavy);
	}
	.made dl {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr);
		gap: var(--space-2) var(--space-4);
		margin: 0;
		padding: var(--space-3);
		border: 1px solid var(--line);
		border-radius: var(--radius);
		background: var(--raised);
	}
	.made dt {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.made dd {
		margin: 0;
		font-weight: var(--weight-strong);
		overflow-wrap: anywhere;
	}
	.secret {
		font-family: monospace;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
</style>
