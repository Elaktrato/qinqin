<script lang="ts">
	// /community, the Community place (#364; design §8): the hub with Activity, Groups, Friends and Shared.
	import { page } from '$app/state';
	import CommunityPlace from '#lib/community/CommunityPlace.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
</script>

<svelte:head>
	<title>{pageTitle(t('nav.community'))}</title>
</svelte:head>

<CommunityPlace tab={page.url.searchParams.get('tab') ?? 'activity'} />
