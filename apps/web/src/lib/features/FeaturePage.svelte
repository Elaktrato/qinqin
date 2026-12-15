<script lang="ts">
	// The page of a core feature at /flashcards or /reader: the feature itself
	// while the user's switch is on, a notice when it is off (FeatureGate).
	// The route sets the fallback title; the feature's own views set theirs.
	// The route passes the feature's page in, so the page loads with its route only (lib/features/index.ts).
	import type { Component } from 'svelte';
	import FeatureGate from './FeatureGate.svelte';
	import type { CoreFeature } from './index';

	let {
		feature,
		page: Page,
		rest
	}: { feature: Pick<CoreFeature, 'id'>; page: Component<{ rest: string }>; rest: string } = $props();
</script>

<FeatureGate id={feature.id}>
	<Page {rest} />
</FeatureGate>
