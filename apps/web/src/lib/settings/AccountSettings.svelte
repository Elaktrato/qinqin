<script lang="ts">
	import { onMount } from 'svelte';
	import { apiErrorBody } from '#lib/api/client.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { putInterfaceLanguage } from '#lib/api/interfaceLanguage.ts';
	import { SUPPORTED_LANGUAGES } from '#lib/i18n/negotiate.ts';
	import { resolveInterfaceLanguage, switchInterfaceLanguage } from '#lib/i18n/interfaceLanguage.ts';
	import { languageName } from '#lib/i18n/format.ts';
	import { reloadPage } from '#lib/i18n/reloadPage.ts';
	import {
		changePassword,
		getAuthOptions,
		getEmailChange,
		listSessions,
		putEmail,
		revokeSession,
		revokeSessions,
		type AuthOptions,
		type EmailChange
	} from '#lib/api/account.ts';
	import EmailBanner from '#lib/account/EmailBanner.svelte';
	import { emailSection } from '#lib/account/emailView.ts';
	import DeleteAccountDialog from './DeleteAccountDialog.svelte';
	import YourData from '#lib/account/YourData.svelte';
	import AccountStorage from './AccountStorage.svelte';
	import ProfilePicture from '#lib/account/ProfilePicture.svelte';
	import TwoFactorManage from '#lib/account/TwoFactorManage.svelte';
	import Passkeys from '#lib/account/Passkeys.svelte';
	import LinkedAccounts from '#lib/account/LinkedAccounts.svelte';
	import EmailVerify from '#lib/account/EmailVerify.svelte';
	import EmailChangePending from '#lib/account/EmailChangePending.svelte';
	import PasskeyConfirm from '#lib/account/PasskeyConfirm.svelte';
	import { mailAvailable } from '#lib/account/mfaView.ts';
	import { DEFAULT_POLICY, confirmProblem, passwordProblem, type PasswordPolicy } from '#lib/account/passwordRules.ts';
	import PasswordRules from '#lib/account/PasswordRules.svelte';
	import {
		logoutEverywhereConfirm,
		sessionRows,
		type SessionDto
	} from '#lib/account/sessionsView.ts';
	import AppSection from '#lib/pwa/AppSection.svelte';
	import AccessTokens from './AccessTokens.svelte';
	import { containmentNote } from '#lib/account/tokensView.ts';
	import { Button, Field, Section, Select } from '#lib/ui/index.ts';
	import { useApp, useOptionalSession } from '#lib/context/context.ts';
	const app = useApp();
	// #319: the caller's groups may fix the interface language (the server refuses a change).
	const optionalSession = useOptionalSession();
	const languageAllowed = $derived(optionalSession?.permissions.can('changeLanguage') ?? true);
	const friendsAllowed = $derived(optionalSession?.permissions.can('social') ?? true);

	let current = $state('');
	let next = $state('');
	let confirm = $state('');
	let signOutOthers = $state(true);
	let pwError = $state('');
	let pwDone = $state('');
	let pwBusy = $state(false);

	let sessions = $state<SessionDto[]>([]);
	let sessionsError = $state('');
	let sessionsLoaded = $state(false);
	let confirmingAll = $state(false);
	let busy = $state(false);

	const rows = $derived(sessionRows(sessions, new Date()));
	// How many access tokens exist (AccessTokens reports it): a password
	// change and the log-out actions revoke them, and say so.
	let tokenCount = $state(0);
	let tokensKey = $state(0); // bumped after a server-side revocation reloads the list
	const tokenNote = $derived(containmentNote(tokenCount));
	const hasOthers = $derived(rows.some((r) => r.canRevoke));

	async function loadSessions(): Promise<void> {
		try {
			sessions = await listSessions();
			sessionsError = '';
		} catch (err) {
			sessionsError = errorText(err, t('settings.account.sessions.error.load'));
		} finally {
			sessionsLoaded = true;
		}
	}

	// Profile: the email field follows the instance policy.
	let emailPolicy = $state<AuthOptions['emailPolicy'] | null>(null);
	let emailDraft = $state('');
	let emailPassword = $state('');
	let emailCode = $state('');
	let emailError = $state('');
	let emailDone = $state('');
	let emailBusy = $state(false);
	let optionsAll = $state<AuthOptions | null>(null);
	let verifying = $state(false);
	// A pending change of a confirmed address (#378): it waits for the old address's link and the new one's code.
	let emailChange = $state<EmailChange | null>(null);
	let deleting = $state(false);
	const emailView = $derived(emailSection(emailPolicy, app.auth.user?.email ?? null));

	// The address is the recovery channel: a full session gives the second step too, whatever it is (#330 review):
	// an authenticator or recovery code, a recovery code when it is a passkey, or a passkey confirmation instead.
	const emailMfa = $derived(app.auth.user?.mfa);
	const emailNeedsCode = $derived(!!emailMfa?.totp || (emailMfa?.passkeys ?? 0) > 0);

	async function saveEmail(next: string | null, passkeyConfirmation?: string): Promise<void> {
		if (emailBusy) return;
		emailError = emailDone = '';
		emailBusy = true;
		try {
			const res = passkeyConfirmation
				? await putEmail(next, undefined, undefined, passkeyConfirmation)
				: await putEmail(next, emailPassword, emailCode.trim() || undefined);
			emailChange = res.emailChange ?? null;
			verifying = !emailChange && res.verification === 'sent';
			emailDone = emailChange
				? emailChange.newEmail === null
					? t('account.emailChange.removeStarted')
					: t('account.emailChange.started')
				: next === null
					? t('settings.account.email.removed')
					: verifying
						? t('settings.account.email.savedConfirm')
						: t('settings.account.email.saved');
			emailPassword = emailDraft = emailCode = '';
			await app.auth.loadMe();
		} catch (err) {
			emailError = errorText(err, t('settings.account.email.error'));
		} finally {
			emailBusy = false;
		}
	}

	// Interface language: '' follows the browser; each supported language is named in itself.
	const browserLanguages = typeof navigator === 'undefined' ? [] : (navigator.languages ?? [navigator.language]);
	const languageChoices = SUPPORTED_LANGUAGES.map((code) => ({ code, label: languageName(code, code) }));
	const browserDefault = languageName(resolveInterfaceLanguage('', browserLanguages), resolveInterfaceLanguage('', browserLanguages));
	let languageDraft = $state(app.auth.user?.interfaceLanguage ?? '');
	let languageBusy = $state(false);
	let languageError = $state('');
	let languageNotice = $state('');

	async function saveLanguage(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (languageBusy) return;
		languageBusy = true;
		languageError = '';
		languageNotice = '';
		try {
			const res = await putInterfaceLanguage(languageDraft);
			let storage: Storage | null = null;
			try {
				storage = localStorage;
			} catch {
				storage = null;
			}
			const resolved = resolveInterfaceLanguage(res.language, browserLanguages);
			if (!switchInterfaceLanguage(resolved, { storage, reload: reloadPage })) {
				languageNotice = t('settings.account.interfaceLanguage.storageBlocked');
				languageBusy = false;
			}
		} catch (err) {
			languageError = errorText(err, t('settings.account.interfaceLanguage.error'));
			languageBusy = false;
		}
	}

	let policy = $state<PasswordPolicy>(DEFAULT_POLICY);

	onMount(() => {
		void loadSessions();
		getEmailChange().then(
			(s) => (emailChange = s.emailChange),
			() => undefined
		);
		getAuthOptions().then(
			(o) => ((emailPolicy = o.emailPolicy), (optionsAll = o), (policy = o.passwordPolicy ?? DEFAULT_POLICY)),
			() => undefined
		);
	});

	async function submitPassword(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (pwBusy) return;
		pwError = '';
		pwDone = '';
		const problem =
			passwordProblem(app.auth.user?.username ?? '', next, policy) ?? confirmProblem(next, confirm);
		if (problem) {
			pwError = problem;
			return;
		}
		pwBusy = true;
		try {
			await changePassword({ currentPassword: current, newPassword: next, signOutOthers });
			pwDone =
				(signOutOthers ? t('settings.account.password.changedOthersOut') : t('settings.account.password.changed')) +
				(tokenNote ? ` ${t('settings.account.password.tokensRevoked')}` : '');
			current = next = confirm = '';
			tokensKey++;
			await loadSessions();
		} catch (err) {
			// A wrong current password is a 403, so the session stays signed in.
			const body = apiErrorBody(err);
			pwError =
				body?.error === 'wrong_password'
					? t('settings.account.password.currentWrong')
					: errorText(err, t('settings.account.password.error'));
		} finally {
			pwBusy = false;
		}
	}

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
			tokensKey++;
			await loadSessions();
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

<Section title={t('settings.account.profile.title')}>
	<p>
		<Msg key="settings.account.profile.username" args={{ name: app.auth.user?.username ?? '' }}
			>{#snippet strong(text: string)}<strong>{text}</strong>{/snippet}</Msg
		>
	</p>
	<ProfilePicture />
	<EmailBanner link={false} />
	{#if emailView.visible}
		<form
			onsubmit={(event) => {
				event.preventDefault();
				void saveEmail(emailDraft.trim() === '' ? null : emailDraft.trim());
			}}
			class="stack"
		>
			<p class="hint">
				{#if app.auth.user?.email}{t('settings.account.email.current', { email: app.auth.user.email })}{:else}{t(
						'settings.account.email.none'
					)}{/if}
			</p>
			<Field label={emailView.label} type="email" autocomplete="email" bind:value={emailDraft} />
			<Field
				label={t('account.field.yourPassword')}
				type="password"
				autocomplete="current-password"
				bind:value={emailPassword}
				required
			/>
			{#if emailNeedsCode}
				<label>
					{t(emailMfa?.totp ? 'settings.account.email.code' : 'settings.account.email.recoveryCode')}
					<input name="email-code" autocomplete="one-time-code" bind:value={emailCode} required />
				</label>
			{/if}
			<PasskeyConfirm
				disabled={emailBusy || emailDraft.trim() === ''}
				onconfirmed={(c) => saveEmail(emailDraft.trim() === '' ? null : emailDraft.trim(), c)}
			/>
			{#if emailError}<p class="error" role="alert">{emailError}</p>{/if}
			<p class="ok" role="status">{emailDone}</p>
			<div class="actions">
				<Button type="submit" variant="primary" disabled={emailBusy || emailDraft.trim() === ''}
					>{t('settings.account.email.save')}</Button
				>
				{#if emailView.canClear}
					<Button tone="danger" disabled={emailBusy || emailPassword === ''} onclick={() => saveEmail(null)}
						>{t('settings.account.email.remove')}</Button
					>
				{/if}
			</div>
		</form>
		{#if emailChange && app.auth.user?.email}
			<EmailChangePending
				change={emailChange}
				current={app.auth.user.email}
				onchanged={async (next, status) => {
					emailChange = next;
					if (status) emailDone = status;
					await app.auth.loadMe();
				}}
			/>
		{/if}
		{#if app.auth.user?.email && !app.auth.user.emailVerified && mailAvailable(optionsAll)}
			{#if verifying}
				<EmailVerify address={app.auth.user.email} onverified={async () => { verifying = false; await app.auth.loadMe(); }} />
			{:else}
				<p class="hint">{t('settings.account.email.unconfirmed')}
					<Button variant="plain" onclick={() => (verifying = true)}>{t('settings.account.email.confirm')}</Button></p>
			{/if}
		{/if}
	{/if}
</Section>

<Section title={t('settings.account.groups.title')}>
	<p class="hint">{t('settings.account.groups.hint')}</p>
	<p><a href="/groups">{t('settings.account.groups.open')}</a></p>
</Section>

{#if friendsAllowed}
	<Section title={t('settings.account.friends.title')}>
		<p class="hint">{t('settings.account.friends.hint')}</p>
		<p><a href="/friends">{t('settings.account.friends.open')}</a></p>
	</Section>
	<Section title={t('settings.account.challenges.title')}>
		<p class="hint">{t('settings.account.challenges.hint')}</p>
		<p><a href="/challenges">{t('settings.account.challenges.open')}</a></p>
	</Section>
{/if}

<Section title={t('settings.account.interfaceLanguage.title')}>
	{#if !languageAllowed}
		<p class="hint">{t('groups.permissions.off.changeLanguage')}</p>
	{:else}
	<form onsubmit={saveLanguage} class="stack">
		<Select
			label={t('settings.account.interfaceLanguage.label')}
			bind:value={languageDraft}
			aria-describedby="account-language-hint"
			options={[
				{ value: '', label: t('settings.account.interfaceLanguage.browser', { language: browserDefault }) },
				...languageChoices.map((choice) => ({ value: choice.code, label: choice.label }))
			]}
		/>
		<p class="hint" id="account-language-hint">{t('settings.account.interfaceLanguage.hintDefault')}</p>
		{#if languageError}<p class="error" role="alert">{languageError}</p>{/if}
		{#if languageNotice}<p class="hint" role="status">{languageNotice}</p>{/if}
		<Button type="submit" variant="primary" disabled={languageBusy}
			>{languageBusy ? t('settings.account.interfaceLanguage.saving') : t('settings.account.interfaceLanguage.save')}</Button
		>
	</form>
	{/if}
</Section>

<TwoFactorManage options={optionsAll} />
<Passkeys />
<LinkedAccounts />

<!-- An account made through a sign-in provider sets its first password under Linked accounts (#337). -->
{#if app.auth.user?.hasPassword !== false}
<Section title={t('settings.account.password.title')}>
	<form onsubmit={submitPassword} class="stack">
		<Field
			label={t('settings.account.password.current')}
			type="password"
			autocomplete="current-password"
			bind:value={current}
			required
		/>
		<Field
			label={t('settings.account.password.new')}
			type="password"
			autocomplete="new-password"
			aria-describedby="account-password-rules"
			bind:value={next}
			required
		/>
		<PasswordRules id="account-password-rules" password={next} username={app.auth.user?.username ?? ''} {policy} />
		<Field
			label={t('settings.account.password.repeat')}
			type="password"
			autocomplete="new-password"
			bind:value={confirm}
			required
		/>
		<label class="check">
			<input type="checkbox" bind:checked={signOutOthers} />
			{t('settings.account.password.signOutOthers')}
		</label>
		{#if tokenNote}<p class="hint">{tokenNote}</p>{/if}
		{#if pwError}<p class="error" role="alert">{pwError}</p>{/if}
		<p class="ok" role="status">{pwDone}</p>
		<Button type="submit" variant="primary" disabled={pwBusy}
			>{pwBusy ? t('settings.account.password.changing') : t('settings.account.password.change')}</Button
		>
	</form>
</Section>
{/if}

<Section title={t('settings.account.sessions.title')}>
	<p class="hint">{t('settings.account.sessions.intro')}</p>
	{#if sessionsError}<p class="error" role="alert">{sessionsError}</p>{/if}
	{#if sessionsLoaded && rows.length > 0}
		<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrolling region is keyboard reachable, WCAG 2.1.1) -->
		<div class="ui-table-scroll" tabindex="0" role="region" aria-label={t('settings.account.sessions.table')}>
			<table class="ui-table" aria-label={t('settings.account.sessions.table')}>
				<thead>
					<tr>
						<th scope="col">{t('settings.account.sessions.colDevice')}</th>
						<th scope="col">{t('settings.account.sessions.colSignedIn')}</th>
						<th scope="col">{t('settings.account.sessions.colLastActive')}</th>
						<th scope="col"><span class="visually-hidden">{t('settings.tokens.colActions')}</span></th>
					</tr>
				</thead>
				<tbody>
					{#each rows as row (row.id)}
						<tr>
							<th scope="row">
								{row.deviceLabel}
								{#if row.badge}<span class="badge">{row.badge}</span>{/if}
							</th>
							<td>{row.signedIn}</td>
							<td>{row.lastActive}</td>
							<td>
								{#if row.canRevoke}
									<Button
										disabled={busy}
										aria-label={t('settings.account.sessions.revokeNamed', { device: row.deviceLabel })}
										onclick={() => revokeOne(row.id)}>{t('settings.tokens.revoke')}</Button
									>
								{/if}
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
	<div class="actions">
		<Button disabled={busy || !hasOthers} onclick={revokeOthers}>{t('settings.account.sessions.logoutOthers')}</Button>
		<Button disabled={busy} onclick={() => (confirmingAll = true)}>{t('settings.account.sessions.logoutAll')}</Button>
	</div>
	{#if tokenNote}<p class="hint">{t('settings.account.sessions.tokenNote', { note: tokenNote })}</p>{/if}
	{#if confirmingAll}
		<div class="confirm" role="group" aria-label={t('settings.account.sessions.confirmAll')}>
			<p>{logoutEverywhereConfirm()}{#if tokenNote}{' '}{tokenNote}{/if}</p>
			<Button tone="danger" disabled={busy} onclick={revokeAll}>{t('settings.account.sessions.confirmAllYes')}</Button>
			<Button disabled={busy} onclick={() => (confirmingAll = false)}>{t('common.action.cancel')}</Button>
		</div>
	{/if}
</Section>

{#key tokensKey}
	<AccessTokens oncount={(n) => (tokenCount = n)} />
{/key}

<AccountStorage />

<YourData />

<AppSection />

<Section title={t('settings.account.delete.title')}>
	<p class="hint">{t('settings.account.delete.intro')}</p>
	<Button tone="danger" onclick={() => (deleting = true)}>{t('settings.account.delete.open')}</Button>
</Section>

{#if deleting && app.auth.user}
	<DeleteAccountDialog
		username={app.auth.user.username}
		onclose={() => (deleting = false)}
		ondone={() => {
			deleting = false;
			// The account is gone: its unsent reviews can never be sent.
			if (app.auth.user) app.session?.outbox.clearPending(app.auth.user.id);
			app.auth.logout();
		}}
	/>
{/if}

<style>
	.stack {
		display: grid;
		gap: var(--space-3);
		max-width: 24rem;
	}

	label.check {
		display: flex;
		gap: var(--space-2);
		align-items: center;
		min-height: var(--hit);
	}

	.hint {
		margin: 0;
		color: var(--readable-muted);
	}

	.error {
		margin: 0;
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}

	.ok {
		margin: 0;
		min-height: 1.2em;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.confirm {
		margin-top: var(--space-3);
		padding-block: var(--space-3);
		border-top: 1px solid var(--hair);
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}

	.confirm p {
		flex-basis: 100%;
		margin: 0;
	}
</style>
