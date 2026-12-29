<script lang="ts">
	// Settings → Account (#366, the SettingsAccount board): a list of rows, each opening the account's own screen
	// (Name and profile, Email under Ways to sign in, Password, Two-step sign-in, Access tokens, Your files, Privacy,
	// Ways to sign in), Your data, then the devices signed in ("Signed in on"). The interface language has its own
	// screen, Settings → Language. The address shows shortened (maskEmail: the more private choice); no secret or code
	// is ever shown here.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import {
		getAuthOptions,
		getEmailChange,
		listSessions,
		revokeSession,
		revokeSessions,
		type AuthOptions
	} from '#lib/api/account.ts';
	import { listTokens } from '#lib/api/tokens.ts';
	import EmailBanner from '#lib/account/EmailBanner.svelte';
	import { emailSection, maskEmail } from '#lib/account/emailView.ts';
	import { logoutEverywhereConfirm, sessionRows, type SessionDto } from '#lib/account/sessionsView.ts';
	import { containmentNote } from '#lib/account/tokensView.ts';
	import { Button, ConfirmSheet, Row, Section } from '#lib/ui/index.ts';
	import { useApp } from '#lib/context/context.ts';
	import { settingsHref } from './tabs.ts';

	const app = useApp();
	const user = $derived(app.auth.user);

	let emailPolicy = $state<AuthOptions['emailPolicy'] | null>(null);
	let emailPending = $state(false);
	const emailView = $derived(emailSection(emailPolicy, user?.email ?? null));
	const emailValue = $derived(
		emailPending
			? t('settings.account.rows.emailPending')
			: user?.email
				? maskEmail(user.email)
				: t('settings.account.rows.emailNone')
	);
	const twoStepOn = $derived(!!user?.mfa?.totp || !!user?.mfa?.email);

	let sessions = $state<SessionDto[]>([]);
	let sessionsError = $state('');
	let confirmingAll = $state(false);
	let busy = $state(false);
	const rows = $derived(sessionRows(sessions, new Date()));
	const hasOthers = $derived(rows.some((r) => r.canRevoke));
	// Signing devices out revokes the access tokens too: say so when there are any.
	let tokenCount = $state(0);
	const tokenNote = $derived(containmentNote(tokenCount));

	async function loadSessions(): Promise<void> {
		try {
			sessions = await listSessions();
			sessionsError = '';
		} catch (err) {
			sessionsError = errorText(err, t('settings.account.sessions.error.load'));
		}
	}

	async function loadTokens(): Promise<void> {
		try {
			tokenCount = (await listTokens()).tokens.length;
		} catch {
			tokenCount = 0;
		}
	}

	onMount(() => {
		void loadSessions();
		void loadTokens();
		getEmailChange().then(
			(s) => (emailPending = s.emailChange !== null),
			() => undefined
		);
		getAuthOptions().then(
			(o) => (emailPolicy = o.emailPolicy),
			() => undefined
		);
	});

	async function revokeOne(id: number): Promise<void> {
		if (busy) return;
		busy = true;
		try {
			await revokeSession(id);
			sessions = sessions.filter((s) => s.id !== id);
			sessionsError = '';
		} catch (err) {
			sessionsError = errorText(err, t('settings.account.sessions.error.revoke'));
		} finally {
			busy = false;
		}
	}

	async function revokeOthers(): Promise<void> {
		if (busy) return;
		busy = true;
		try {
			await revokeSessions('others');
			await Promise.all([loadSessions(), loadTokens()]);
		} catch (err) {
			sessionsError = errorText(err, t('settings.account.sessions.error.others'));
		} finally {
			busy = false;
		}
	}

	async function revokeAll(): Promise<void> {
		if (busy) return;
		busy = true;
		try {
			await revokeSessions('all');
			// Every session is gone, this one too: clear the local state.
			app.auth.logout();
		} catch (err) {
			sessionsError = errorText(err, t('settings.account.sessions.error.all'));
			confirmingAll = false;
		} finally {
			busy = false;
		}
	}
</script>

<EmailBanner link={false} />

<Section>
	<Row
		label={t('settings.account.rows.profile')}
		value={user ? `@${user.username}` : undefined}
		href="/profile/edit"
	/>
	{#if emailView.visible}
		<Row
			label={t('settings.account.rows.email')}
			sub={t('settings.account.rows.emailSub')}
			value={emailValue}
			tone={user?.email && !user.emailVerified ? 'bad' : 'muted'}
			href={`${settingsHref('signin')}#email`}
		/>
	{/if}
	{#if user?.hasPassword !== false}
		<Row label={t('settings.screens.password')} href={settingsHref('password')} />
	{/if}
	<Row
		label={t('settings.screens.twostep')}
		value={twoStepOn ? t('settings.account.rows.on') : t('settings.account.rows.off')}
		href={settingsHref('twostep')}
	/>
	<Row
		label={t('settings.screens.tokens')}
		value={tokenCount > 0 ? String(tokenCount) : undefined}
		href={settingsHref('tokens')}
	/>
	<Row label={t('settings.screens.files')} href={settingsHref('files')} />
	<Row label={t('settings.screens.privacy')} href={settingsHref('privacy')} />
	<Row
		label={t('settings.screens.signin')}
		sub={t('settings.account.rows.signinSub')}
		href={settingsHref('signin')}
	/>
	<!-- Your data with the other rows, above the devices list, which loads late and would push it down. -->
	<Row
		label={t('settings.screens.yourdata')}
		sub={t('settings.account.rows.yourdataSub')}
		href={settingsHref('yourdata')}
	/>
</Section>

<Section title={t('settings.account.sessions.title')}>
	{#if sessionsError}<p class="error" role="alert">{sessionsError}</p>{/if}
	<ul class="sessions" aria-label={t('settings.account.sessions.title')}>
		{#each rows as row (row.id)}
			<li>
				<Row
					label={row.deviceLabel}
					sub={t('settings.account.sessions.sub', { signedIn: row.signedIn, lastActive: row.lastActive })}
					value={row.badge ?? undefined}
					tone={row.badge ? 'accent' : 'muted'}
				>
					{#snippet trail()}
						{#if row.canRevoke}
							<Button
								variant="plain"
								disabled={busy}
								aria-label={t('settings.account.sessions.signOutNamed', { device: row.deviceLabel })}
								onclick={() => revokeOne(row.id)}
							>
								{t('settings.account.sessions.signOut')}
							</Button>
						{/if}
					{/snippet}
				</Row>
			</li>
		{/each}
	</ul>
	{#if hasOthers}
		<Row
			label={t('settings.account.sessions.logoutOthers')}
			sub={tokenNote ?? undefined}
			onclick={revokeOthers}
			disabled={busy}
		/>
	{/if}
	<Row label={t('settings.account.sessions.logoutAll')} onclick={() => (confirmingAll = true)} disabled={busy} />
</Section>

<ConfirmSheet
	bind:open={confirmingAll}
	title={t('settings.account.sessions.confirmAll')}
	text={`${logoutEverywhereConfirm()}${tokenNote ? ` ${tokenNote}` : ''}`}
	confirmLabel={t('settings.account.sessions.confirmAllYes')}
	{busy}
	onconfirm={revokeAll}
/>

<style>
	.sessions {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.error {
		margin: 0;
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
