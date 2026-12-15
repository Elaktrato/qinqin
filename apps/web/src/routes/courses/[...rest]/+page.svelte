<script lang="ts">
	// The courses core feature (#222); FeaturePage shows it or its switched-off notice.
	import { page } from '$app/state';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import FeaturePage from '#lib/features/FeaturePage.svelte';
	import CoursesPage from '#lib/features/courses/CoursesPage.svelte';
	import { COURSES_ID, featureById } from '#lib/features/index.ts';

	const feature = featureById(COURSES_ID);
</script>

<!-- The feature's own views set their titles; this one shows until they do. -->
<svelte:head>
	<title>{pageTitle(feature.title)}</title>
</svelte:head>

<FeaturePage {feature} page={CoursesPage} rest={page.params.rest ?? ''} />
