<script lang="ts">
	// The terms of use a restricted session must accept (#339, lib/routing/routeAccess.ts RESTRICTED_HOME).
	import TermsAcceptScreen from '#lib/branding/TermsAcceptScreen.svelte';
	import { legalLabel } from '#lib/branding/legal.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
</script>

<svelte:head>
	<title>{pageTitle(legalLabel('terms'))}</title>
</svelte:head>

<TermsAcceptScreen />
