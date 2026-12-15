<script lang="ts">
	// The grammar core feature; FeaturePage shows it or its switched-off notice.
	import { page } from '$app/state';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import FeaturePage from '#lib/features/FeaturePage.svelte';
	import GrammarPage from '#lib/features/grammar/GrammarPage.svelte';
	import { GRAMMAR_ID, featureById } from '#lib/features/index.ts';

	const feature = featureById(GRAMMAR_ID);
</script>

<!-- The feature's own views set their titles; this one shows until they do. -->
<svelte:head>
	<title>{pageTitle(feature.title)}</title>
</svelte:head>

<FeaturePage {feature} page={GrammarPage} rest={page.params.rest ?? ''} />
