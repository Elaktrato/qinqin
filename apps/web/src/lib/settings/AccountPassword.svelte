<script lang="ts">
	// Settings → Account → Password (#366, the SettingsPassword board): the current password, the new one twice with
	// the server's rules, "Sign out on other devices" (on by default), Change password; "Forgot your current
	// password?" when the server can send mail. A change revokes the access tokens too, and says so.
	import { onMount } from 'svelte';
	import { apiErrorBody } from '#lib/api/client.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { changePassword, getAuthOptions } from '#lib/api/account.ts';
	import { listTokens } from '#lib/api/tokens.ts';
	import { mailAvailable } from '#lib/account/mfaView.ts';
	import {
		DEFAULT_POLICY,
		confirmProblem,
		passwordProblem,
		type PasswordPolicy
	} from '#lib/account/passwordRules.ts';
	import PasswordRules from '#lib/account/PasswordRules.svelte';
	import { containmentNote } from '#lib/account/tokensView.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, SwitchRow } from '#lib/ui/index.ts';
	import { useApp } from '#lib/context/context.ts';

	const app = useApp();
	let current = $state('');
	let next = $state('');
	let confirm = $state('');
	let signOutOthers = $state(true);
	let error = $state('');
	let done = $state('');
	let busy = $state(false);
	let policy = $state<PasswordPolicy>(DEFAULT_POLICY);
	let canReset = $state(false);
	let tokenCount = $state(0);
	const tokenNote = $derived(containmentNote(tokenCount));

	onMount(() => {
		getAuthOptions().then(
			(o) => ((policy = o.passwordPolicy ?? DEFAULT_POLICY), (canReset = mailAvailable(o))),
			() => undefined
		);
		listTokens().then(
			(l) => (tokenCount = l.tokens.length),
			() => undefined
		);
	});

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (busy) return;
		error = '';
		done = '';
		const problem = passwordProblem(app.auth.user?.username ?? '', next, policy) ?? confirmProblem(next, confirm);
		if (problem) {
			error = problem;
			return;
		}
		busy = true;
		try {
			await changePassword({ currentPassword: current, newPassword: next, signOutOthers });
			done =
				(signOutOthers
					? t('settings.account.password.changedOthersOut')
					: t('settings.account.password.changed')) +
				(tokenNote ? ` ${t('settings.account.password.tokensRevoked')}` : '');
			current = next = confirm = '';
			tokenCount = 0;
		} catch (err) {
			// A wrong current password is a 403, so the session stays signed in.
			error =
				apiErrorBody(err)?.error === 'wrong_password'
					? t('settings.account.password.currentWrong')
					: errorText(err, t('settings.account.password.error'));
		} finally {
			busy = false;
		}
	}
</script>

<form onsubmit={submit} class="password">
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
	<SwitchRow
		label={t('settings.account.password.signOutOthers')}
		sub={t('settings.account.password.signOutOthersSub')}
		bind:checked={signOutOthers}
	/>
	{#if tokenNote}<p class="hint">{tokenNote}</p>{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="ok" role="status">{done}</p>
	<Button type="submit" variant="primary" wide disabled={busy}>
		{busy ? t('settings.account.password.changing') : t('settings.account.password.change')}
	</Button>
	{#if canReset}<div class="forgot">
			<Button variant="plain" href="/reset">{t('settings.account.password.forgot')}</Button>
		</div>{/if}
</form>

<style>
	.password {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
	}

	.hint {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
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

	.forgot {
		justify-self: center;
	}
</style>
