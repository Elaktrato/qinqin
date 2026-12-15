<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { getAuthOptions, type AuthOptions } from '#lib/api/account.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { t } from '#lib/i18n/index.ts';
	import TwoFactorSetup from '#lib/account/TwoFactorSetup.svelte';
	import { Button } from '#lib/ui/index.ts';
	import AuthScreen from '#lib/account/AuthScreen.svelte';
	import { useApp } from '#lib/context/context.ts';
	const app = useApp();

	// Where a session that must enrol a second factor lands (the layout guard
	// sends it here). Finishing makes the session a full one.
	let options = $state<AuthOptions | null>(null);

	onMount(() => {
		getAuthOptions().then(
			(o) => (options = o),
			() => undefined
		);
	});

	async function finished() {
		await goto('/', { replace: true });
	}
</script>

<svelte:head>
	<title>{pageTitle(t('account.mfa.setUp'))}</title>
</svelte:head>

<!-- TwoStepSetup board (#368): the enrolment a restricted session must finish; "Sign out instead" is its way out. -->
<AuthScreen title={t('auth.forced.mfaTitle')} sub={t('auth.forced.mfaIntro')} logo>
	<TwoFactorSetup {options} forced onfinished={finished} />
	<div class="out">
		<Button variant="plain" tone="muted" onclick={() => app.auth.logout()}>
			{t('auth.forced.signOutInstead')}
		</Button>
	</div>
</AuthScreen>

<style>
	.out {
		display: flex;
		justify-content: center;
	}
</style>
