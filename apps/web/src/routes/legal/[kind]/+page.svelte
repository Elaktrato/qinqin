<script lang="ts">
	// The server's legal pages (#339): /legal/terms, /legal/privacy, /legal/imprint, open to everyone
	// (lib/routing/routeAccess.ts).
	import { page } from '$app/state';
	import { isLegalKind } from '#lib/api/branding.ts';
	import LegalPageView from '#lib/branding/LegalPageView.svelte';
	import { legalLabel } from '#lib/branding/legal.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';

	const kind = $derived(page.params.kind ?? '');
</script>

<svelte:head>
	<title>{pageTitle(isLegalKind(kind) ? legalLabel(kind) : '')}</title>
</svelte:head>

{#if isLegalKind(kind)}
	<div class="page-body">
		{#key kind}<LegalPageView {kind} />{/key}
	</div>
{/if}
