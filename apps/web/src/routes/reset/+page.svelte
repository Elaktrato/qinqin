<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { t } from '#lib/i18n/index.ts';
	import { authErrorMessage } from '#lib/api/authErrors.ts';
	import { checkReset, getAuthOptions, useReset } from '#lib/api/account.ts';
	import { resetRequest } from '#lib/api/mfa.ts';
	import { readFragment } from '#lib/account/fragment.ts';
	import { stepFor } from '#lib/account/loginFlow.ts';
	import {
		DEFAULT_POLICY,
		confirmProblem,
		loadPasswordPolicy,
		passwordProblem,
		type PasswordPolicy
	} from '#lib/account/passwordRules.ts';
	import PasswordRules from '#lib/account/PasswordRules.svelte';
	import { Button, Field, Icon, PasswordField } from '#lib/ui/index.ts';
	import AuthScreen from '#lib/account/AuthScreen.svelte';
	import { useApp } from '#lib/context/context.ts';
	const app = useApp();

	let token = $state('');
	let username = $state('');
	let loaded = $state(false);
	let problem = $state('');
	let password = $state('');
	let confirm = $state('');
	let error = $state('');
	let busy = $state(false);
	let mailReset = $state<boolean | null>(null);
	let login = $state('');
	let requested = $state(false);
	let passwordChanged = $state(false);
	let policy = $state<PasswordPolicy>(DEFAULT_POLICY);

	onMount(async () => {
		void loadPasswordPolicy().then((p) => (policy = p));
		const read = readFragment(location.hash, 't', location.pathname + location.search);
		if (read.value) {
			history.replaceState(null, '', read.cleaned);
			token = read.value;
			try {
				username = (await checkReset(token)).username;
			} catch (err) {
				problem = authErrorMessage(err, t('auth.reset.linkInvalid'), 'reset');
			}
		}
		// Whether mail can send a link: the request form, and "Send a new link" when a link no longer works.
		try {
			mailReset = (await getAuthOptions()).passwordReset;
		} catch {
			mailReset = false;
		}
		loaded = true;
	});

	/** A dead link: ask for a new one (the request form), without the old token. */
	function askAgain() {
		token = '';
		problem = '';
		error = '';
	}

	async function request(event: SubmitEvent) {
		event.preventDefault();
		if (busy) return;
		error = '';
		busy = true;
		try {
			await resetRequest(login.trim());
			requested = true;
		} catch (err) {
			error = authErrorMessage(err, t('auth.reset.requestFailed'), 'reset');
		} finally {
			busy = false;
		}
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (busy) return;
		error = passwordProblem(username, password, policy) ?? confirmProblem(password, confirm) ?? '';
		if (error) return;
		busy = true;
		try {
			const res = await useReset(token, password);
			const step = stepFor(res.status, res);
			if (step.kind === 'mfa' || res.status === 'password_changed') {
				// The password is changed, but two-step sign-in still applies: finish on the sign-in page.
				passwordChanged = true;
				return;
			}
			// A successful reset replaces whatever session this browser had: the cookie's key (#377), or a bearer.
			await app.auth.completeLogin(res);
			await goto('/');
		} catch (err) {
			error = authErrorMessage(err, t('auth.reset.failed'), 'reset');
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head>
	<title>{pageTitle(t('auth.reset.title'))}</title>
</svelte:head>

{#if !loaded}
	<AuthScreen title={t('auth.reset.title')} back={{ href: '/login', label: t('auth.mfa.backToSignIn') }}>
		<p class="hint" role="status">{t('auth.reset.checking')}</p>
	</AuthScreen>
{:else if problem}
	<AuthScreen title={t('auth.reset.linkGone')} back={{ href: '/login', label: t('auth.mfa.backToSignIn') }}>
		<p class="error" role="alert">{problem}</p>
		{#if mailReset}
			<Button variant="primary" wide onclick={askAgain}>{t('auth.reset.sendNew')}</Button>
		{:else}
			<p class="hint">{t('auth.reset.askAdmin')}</p>
		{/if}
	</AuthScreen>
{:else if passwordChanged}
	<AuthScreen title={t('auth.reset.title')} back={{ href: '/login', label: t('auth.mfa.backToSignIn') }}>
		<p role="status">{t('auth.reset.changed')}</p>
		<Button variant="primary" wide href="/login">{t('auth.reset.goToSignIn')}</Button>
	</AuthScreen>
{:else if token}
	<AuthScreen title={t('auth.forced.passwordTitle')} sub={t('auth.reset.forUser', { username })}>
		<form onsubmit={submit}>
			<div class="password">
				<PasswordField
					label={t('auth.reset.newPassword')}
					autocomplete="new-password"
					aria-describedby="reset-password-rules"
					bind:value={password}
					required
				/>
				<PasswordRules id="reset-password-rules" {password} {username} {policy} />
			</div>
			<PasswordField label={t('auth.reset.repeat')} autocomplete="new-password" bind:value={confirm} required />
			<p class="hint">{t('auth.reset.signsOut')}</p>
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<Button type="submit" variant="primary" wide {busy}>
				{busy ? t('auth.reset.saving') : t('auth.reset.submit')}
			</Button>
		</form>
	</AuthScreen>
{:else if mailReset}
	<AuthScreen
		title={t('auth.reset.forgotTitle')}
		sub={requested ? undefined : t('auth.reset.requestIntro')}
		back={{ href: '/login', label: t('auth.mfa.backToSignIn') }}
	>
		{#if requested}
			<div class="sent" role="status">
				<Icon name="mail" size="l" />
				<p>
					<strong>{t('auth.reset.sentTitle')}</strong>
					<span>{t('auth.reset.requested')}</span>
				</p>
			</div>
		{:else}
			<form onsubmit={request}>
				<Field
					label={t('auth.emailLogin.login')}
					name="login"
					autocomplete="username"
					autocapitalize="off"
					spellcheck="false"
					bind:value={login}
					required
				/>
				{#if error}<p class="error" role="alert">{error}</p>{/if}
				<Button type="submit" variant="primary" wide {busy}>
					{busy ? t('auth.emailLogin.sending') : t('auth.reset.send')}
				</Button>
			</form>
		{/if}
	</AuthScreen>
{:else}
	<AuthScreen title={t('auth.reset.forgotTitle')} back={{ href: '/login', label: t('auth.mfa.backToSignIn') }}>
		<p>{t('auth.reset.askAdmin')}</p>
	</AuthScreen>
{/if}

<style>
	.password {
		display: grid;
		gap: var(--space-2);
	}
	.hint {
		font-size: var(--font-size-s);
	}
	.sent {
		display: flex;
		gap: var(--space-3);
		padding-top: var(--space-4);
		border-top: 1px solid var(--hair);
		color: var(--readable-grade-good);
	}
	.sent p {
		display: grid;
		gap: var(--space-1);
		color: var(--text);
	}
	.sent span {
		font-size: var(--font-size-s);
		line-height: var(--line-body);
		color: var(--readable-muted);
	}
</style>
