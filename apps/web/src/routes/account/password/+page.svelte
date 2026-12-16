<script lang="ts">
	import { errorText } from '#lib/api/apiErrors.ts';
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { api, apiErrorBody } from '#lib/api/client.ts';
	import {
		DEFAULT_POLICY,
		confirmProblem,
		loadPasswordPolicy,
		passwordProblem,
		type PasswordPolicy
	} from '#lib/account/passwordRules.ts';
	import PasswordRules from '#lib/account/PasswordRules.svelte';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, PasswordField } from '#lib/ui/index.ts';
	import AuthScreen from '#lib/account/AuthScreen.svelte';
	import { useApp } from '#lib/context/context.ts';
	const app = useApp();

	let current = $state('');
	let next = $state('');
	let confirm = $state('');
	let error = $state('');
	// Ask for it up front when `me` says this session must give it.
	let needCurrent = $state(app.auth.user?.needsCurrentPassword ?? false);
	let busy = $state(false);
	let screenRef: AuthScreen | undefined = $state();

	let policy = $state<PasswordPolicy>(DEFAULT_POLICY);

	onMount(() => {
		void screenRef?.focusTitle();
		void loadPasswordPolicy().then((p) => (policy = p));
	});

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (busy) return;
		error = '';
		const problem =
			passwordProblem(app.auth.user?.username ?? '', next, policy) ??
			confirmProblem(next, confirm) ??
			(confirm === '' ? t('auth.forced.repeatMissing') : null);
		if (problem) {
			error = problem;
			return;
		}
		busy = true;
		try {
			await api<void, 'POST /api/account/password'>('/api/account/password', {
				method: 'POST',
				body: {
					newPassword: next,
					signOutOthers: true,
					...(needCurrent ? { currentPassword: current } : {})
				}
			});
			// The session is a full one now; the layout guard lets it in.
			await app.auth.loadMe();
			await goto('/', { replace: true });
		} catch (err) {
			const body = apiErrorBody(err);
			if (body?.error === 'wrong_password' || body?.error === 'current_password_required') {
				// The session predates the forced change: the server wants the
				// current password as well.
				error =
					needCurrent && body.error === 'wrong_password'
						? t('auth.forced.currentWrong')
						: t('auth.forced.currentNeeded');
				needCurrent = true;
			} else {
				error = errorText(err, t('auth.forced.failed'));
			}
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head>
	<title>{pageTitle(t('auth.forced.passwordTitle'))}</title>
</svelte:head>

<!-- ForcedPassword board (#368): no back chevron, a restricted session has nowhere to go back to; "Sign out
     instead" is the way out. -->
<AuthScreen bind:this={screenRef} title={t('auth.forced.passwordTitle')} sub={t('auth.forced.passwordIntro')} logo>
	<form onsubmit={submit}>
		{#if needCurrent}
			<PasswordField
				label={t('auth.forced.current')}
				name="current"
				autocomplete="current-password"
				bind:value={current}
				required
			/>
		{/if}

		<div class="password">
			<PasswordField
				label={t('auth.reset.newPassword')}
				name="new"
				autocomplete="new-password"
				aria-describedby="forced-password-rules"
				bind:value={next}
				required
			/>
			<PasswordRules
				id="forced-password-rules"
				password={next}
				username={app.auth.user?.username ?? ''}
				{policy}
			/>
		</div>

		<PasswordField
			label={t('auth.reset.repeat')}
			name="confirm"
			autocomplete="new-password"
			bind:value={confirm}
			required
		/>

		{#if error}
			<p class="error" role="alert">{error}</p>
		{/if}

		<Button type="submit" variant="primary" wide {busy}>
			{busy ? t('auth.forced.changing') : t('auth.forced.submit')}
		</Button>
	</form>
	<div class="out">
		<Button variant="plain" tone="muted" onclick={() => app.auth.logout()}>
			{t('auth.forced.signOutInstead')}
		</Button>
	</div>
</AuthScreen>

<style>
	.password {
		display: grid;
		gap: var(--space-2);
	}
	.out {
		display: flex;
		justify-content: center;
	}
</style>
