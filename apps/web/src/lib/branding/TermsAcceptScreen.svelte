<script lang="ts">
	// The terms of use to accept (#339): a session the server holds at its terms (restriction terms_acceptance) sees
	// only this screen and the open pages. Accepting the version shown frees it; terms changed meanwhile are loaded
	// again; signing out is the way out.
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { apiErrorBody } from '#lib/api/client.ts';
	import { acceptTerms, getLegalPage, type LegalPage } from '#lib/api/branding.ts';
	import AuthScreen from '#lib/account/AuthScreen.svelte';
	import { useApp } from '#lib/context/context.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { Button } from '#lib/ui/index.ts';
	import Markdown from './Markdown.svelte';

	const app = useApp();
	let terms = $state<LegalPage | null>(null);
	let error = $state('');
	let busy = $state(false);
	let screenRef: AuthScreen | undefined = $state();

	async function load(): Promise<void> {
		try {
			terms = await getLegalPage('terms', getLanguage());
		} catch (err) {
			error = errorText(err, t('auth.legal.loadError'));
		}
	}

	onMount(() => {
		void screenRef?.focusTitle();
		void load();
	});

	async function accept(): Promise<void> {
		if (busy || terms === null) return;
		busy = true;
		error = '';
		try {
			await acceptTerms(terms.version);
			// The session is a full one now; the layout guard lets it in.
			await app.auth.loadMe();
			await goto('/', { replace: true });
		} catch (err) {
			if (apiErrorBody(err)?.error === 'terms_changed') {
				error = t('auth.terms.changed');
				await load();
			} else {
				error = errorText(err, t('auth.terms.failed'));
			}
		} finally {
			busy = false;
		}
	}
</script>

<AuthScreen bind:this={screenRef} title={t('auth.terms.title')} sub={t('auth.terms.intro')} logo>
	{#if terms}
		<div class="terms" lang={terms.lang}>
			<Markdown source={terms.body} />
		</div>
	{:else if !error}
		<p role="status">{t('app.loading')}</p>
	{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<Button variant="primary" wide {busy} disabled={terms === null} onclick={() => void accept()}>
		{t('auth.terms.accept')}
	</Button>
	<div class="out">
		<Button variant="plain" tone="muted" onclick={() => app.auth.logout()}>
			{t('auth.forced.signOutInstead')}
		</Button>
	</div>
</AuthScreen>

<style>
	.terms {
		padding: var(--space-3);
		border: 1px solid var(--line);
		border-radius: var(--radius);
	}
	.out {
		display: flex;
		justify-content: center;
	}
	.error {
		color: var(--readable-bad);
	}
</style>
