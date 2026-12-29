<script lang="ts">
	// /community, the Community place (#364; design §8): the hub with Activity, Groups, Friends and Shared. Behind
	// the Community switch (Settings → Parts of the app): off, the page says so with the way to switch it on.
	import { page } from '$app/state';
	import CommunityPlace from '#lib/community/CommunityPlace.svelte';
	import FeatureGate from '#lib/features/FeatureGate.svelte';
	import { COMMUNITY_FEATURE_ID } from '#lib/features/index.ts';
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
</script>

<svelte:head>
	<title>{pageTitle(t('nav.community'))}</title>
</svelte:head>

<FeatureGate id={COMMUNITY_FEATURE_ID}>
	<CommunityPlace tab={page.url.searchParams.get('tab') ?? 'activity'} />
</FeatureGate>
