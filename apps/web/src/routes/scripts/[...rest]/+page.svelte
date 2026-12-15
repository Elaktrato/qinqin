<script lang="ts">
	// The writing-system trainer; FeaturePage shows it or its switched-off notice.
	import { page } from '$app/state';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import FeaturePage from '#lib/features/FeaturePage.svelte';
	import ScriptsPage from '#lib/features/scripts/ScriptsPage.svelte';
	import { SCRIPTS_ID, featureById } from '#lib/features/index.ts';

	const feature = featureById(SCRIPTS_ID);
</script>

<!-- The feature's own view sets its title; this one shows until it does. -->
<svelte:head>
	<title>{pageTitle(feature.title)}</title>
</svelte:head>

<FeaturePage {feature} page={ScriptsPage} rest={page.params.rest ?? ''} />
