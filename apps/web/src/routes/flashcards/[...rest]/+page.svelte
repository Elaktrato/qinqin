<script lang="ts">
	// The flashcards core feature; FeaturePage shows it or its switched-off notice.
	import { page } from '$app/state';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import FeaturePage from '#lib/features/FeaturePage.svelte';
	import FlashcardsPage from '#lib/features/flashcards/FlashcardsPage.svelte';
	import { FLASHCARDS_ID, featureById } from '#lib/features/index.ts';

	const feature = featureById(FLASHCARDS_ID);
</script>

<!-- The feature's own views set their titles; this one shows until they do. -->
<svelte:head>
	<title>{pageTitle(feature.title)}</title>
</svelte:head>

<FeaturePage {feature} page={FlashcardsPage} rest={page.params.rest ?? ''} />
