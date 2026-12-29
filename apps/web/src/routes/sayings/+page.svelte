<script lang="ts">
	// The Sayings page (docs/contracts/sayings/): the workspace language's sayings and idioms; ?q= starts a search.
	import { page } from '$app/state';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { t } from '#lib/i18n/index.ts';
	import SayingsPage from '#lib/sayings/SayingsPage.svelte';
</script>

<svelte:head>
	<title>{pageTitle(t('search.sayings.title'))}</title>
</svelte:head>

<div class="page-body">
	<SayingsPage initialQuery={page.url.searchParams.get('q') ?? ''} />
</div>
