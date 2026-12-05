<script lang="ts">
	// The study plan (#226): the workspace's exam target and the pace it needs.
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import PlanPage from '#lib/studyplan/PlanPage.svelte';
</script>

<svelte:head>
	<title>{pageTitle(t('study.plan.title'))}</title>
</svelte:head>

<PlanPage />
