<script lang="ts">
	// One group challenge (#334): the total, each participant's progress, the caller's own target.
	import { page } from '$app/state';
	import { t } from '$lib/i18n';
	import { pageTitle } from '$lib/routing/pageTitle';
	import ChallengePage from '$lib/challenges/ChallengePage.svelte';

	const id = $derived(Number(page.params.id));
</script>

<svelte:head>
	<title>{pageTitle(t('challenges.title'))}</title>
</svelte:head>

{#key id}<ChallengePage {id} />{/key}
