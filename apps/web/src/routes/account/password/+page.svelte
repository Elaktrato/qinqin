<script lang="ts">
	import { errorText } from '#lib/api/apiErrors.ts';
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { api, apiErrorBody } from '#lib/api/client.ts';
	import { DEFAULT_POLICY, confirmProblem, loadPasswordPolicy, passwordProblem, type PasswordPolicy } from '#lib/account/passwordRules.ts';
	import PasswordRules from '#lib/account/PasswordRules.svelte';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field } from '#lib/ui/index.ts';
	import { useApp } from '#lib/context/context.ts';
	const app = useApp();

	let current = $state('');
	let next = $state('');
	let confirm = $state('');
	let error = $state('');
	// Ask for it up front when `me` says this session must give it.
	let needCurrent = $state(app.auth.user?.needsCurrentPassword ?? false);
	let busy = $state(false);
	let heading: HTMLHeadingElement | undefined = $state();

	let policy = $state<PasswordPolicy>(DEFAULT_POLICY);

	onMount(() => {
		heading?.focus();
		void loadPasswordPolicy().then((p) => (policy = p));
	});

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (busy) return;
		error = '';
		const problem =
			passwordProblem(app.auth.user?.username ?? '', next, policy) ?? confirmProblem(next, confirm) ??
			(confirm === '' ? t('auth.forced.repeatMissing') : null);
		if (problem) {
			error = problem;
			return;
		}
		busy = true;
		try {
			await api('/api/account/password', {
				method: 'POST',
				body: {
					newPassword: next,
					signOutOthers: true,
					...(needCurrent ? { currentPassword: current } : {})
				}
			});
			// The session is a full one now; the layout guard lets it in.
			await app.auth.loadMe();
			await goto('/', { replaceState: true });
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

<div class="page-body auth">
	<h1 tabindex="-1" bind:this={heading}>{t('auth.forced.passwordTitle')}</h1>
	<p>{t('auth.forced.passwordIntro')}</p>

	<form onsubmit={submit}>
		{#if needCurrent}
			<Field
				label={t('auth.forced.current')}
				name="current"
				type="password"
				autocomplete="current-password"
				bind:value={current}
				required
			/>
		{/if}

		<Field
			label={t('auth.reset.newPassword')}
			name="new"
			type="password"
			autocomplete="new-password"
			aria-describedby="forced-password-rules"
			bind:value={next}
			required
		/>
		<PasswordRules id="forced-password-rules" password={next} username={app.auth.user?.username ?? ''} {policy} />

		<Field
			label={t('auth.reset.repeat')}
			name="confirm"
			type="password"
			autocomplete="new-password"
			bind:value={confirm}
			required
		/>

		{#if error}
			<p class="error" role="alert">{error}</p>
		{/if}

		<Button type="submit" variant="primary" busy={busy}
			>{busy ? t('auth.forced.changing') : t('auth.forced.submit')}</Button
		>
	</form>
</div>
