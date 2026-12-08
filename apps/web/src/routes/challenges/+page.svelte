<script lang="ts">
	// Group challenges (#334): the challenges of the caller's groups, making one, the group admins' switch.
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import ChallengesPage from '#lib/challenges/ChallengesPage.svelte';
</script>

<svelte:head>
	<title>{pageTitle(t('challenges.title'))}</title>
</svelte:head>

<div class="page-body"><ChallengesPage /></div>
