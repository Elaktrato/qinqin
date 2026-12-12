<script lang="ts">
	// The old address's link of a pending address change (#378, docs/contracts/auth/email-change.json):
	// `/email-change#t=<token>`. Nothing happens on opening it (mail scanners follow links); the person agrees or
	// cancels with a button. No session needed: the token is the credential, read from the fragment and stripped.
	import { onMount } from 'svelte';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { t } from '#lib/i18n/index.ts';
	import { apiErrorBody } from '#lib/api/client.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { answerEmailChangeLink } from '#lib/api/account.ts';
	import { readFragment } from '#lib/account/fragment.ts';
	import { linkOutcomeText } from '#lib/account/emailChangeView.ts';
	import AuthScreen from '#lib/account/AuthScreen.svelte';
	import { Button, StateNote } from '#lib/ui/index.ts';

	let token = $state('');
	let loaded = $state(false);
	let busy = $state(false);
	let outcome = $state('');
	let error = $state('');

	onMount(() => {
		const read = readFragment(location.hash, 't', location.pathname + location.search);
		if (read.value) {
			history.replaceState(null, '', read.cleaned);
			token = read.value;
		}
		loaded = true;
	});

	async function answer(action: 'confirm' | 'cancel') {
		if (busy) return;
		busy = true;
		error = '';
		try {
			const res = await answerEmailChangeLink(action, token);
			outcome = linkOutcomeText(res.status);
		} catch (err) {
			// email_required: a removal the server no longer allows (addresses became required meanwhile); the
			// server cancelled it (#448).
			const code = apiErrorBody(err)?.error;
			error =
				code === 'token_invalid'
					? t('account.emailChange.invalid')
					: code === 'email_required'
						? t('account.emailChange.stillRequired')
						: errorText(err, t('account.emailChange.failed'));
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head>
	<title>{pageTitle(t('account.emailChange.title'))}</title>
</svelte:head>

<!-- Undrawn (#369): the sign-in screens' column with the logo (AuthScreen); agreeing is the one primary, cancelling
     the change is red text at the bottom (design §5). -->
<AuthScreen title={t('account.emailChange.title')} logo>
	{#if loaded && !token}
		<StateNote kind="not-found" layout="inline" text={t('account.emailChange.noLink')} />
	{:else if outcome}
		<p role="status">{outcome}</p>
	{:else if loaded}
		<p>{t('account.emailChange.intro')}</p>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<Button variant="primary" wide {busy} onclick={() => answer('confirm')}>
			{t('account.emailChange.agree')}
		</Button>
		<div class="out">
			<Button variant="plain" tone="danger" disabled={busy} onclick={() => answer('cancel')}>
				{t('account.emailChange.cancel')}
			</Button>
		</div>
	{/if}
</AuthScreen>

<style>
	.out {
		display: flex;
		justify-content: center;
		margin-top: var(--space-4);
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
