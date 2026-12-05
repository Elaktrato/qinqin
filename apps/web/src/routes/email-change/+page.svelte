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
	import { Button } from '#lib/ui/index.ts';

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
			error =
				apiErrorBody(err)?.error === 'token_invalid'
					? t('account.emailChange.invalid')
					: errorText(err, t('account.emailChange.failed'));
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head>
	<title>{pageTitle(t('account.emailChange.title'))}</title>
</svelte:head>

<div class="page-body auth">
	<h1>{t('account.emailChange.title')}</h1>
	{#if loaded && !token}
		<p class="error" role="alert">{t('account.emailChange.noLink')}</p>
	{:else if outcome}
		<p role="status">{outcome}</p>
	{:else if loaded}
		<p>{t('account.emailChange.intro')}</p>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<Button variant="primary" wide busy={busy} onclick={() => answer('confirm')}>{t('account.emailChange.agree')}</Button>
		<Button variant="secondary" tone="danger" wide disabled={busy} onclick={() => answer('cancel')}>{t('account.emailChange.cancel')}</Button>
	{/if}
</div>
