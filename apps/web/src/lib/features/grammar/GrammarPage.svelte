<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import GrammarBrowse from './GrammarBrowse.svelte';
	import LessonPage from './LessonView.svelte';
	import PracticeRun from './PracticeRun.svelte';
	import ReviewRound from './review/ReviewRound.svelte';
	import { parseGrammarRoute } from './route';

	let { rest }: { rest: string } = $props();

	const route = $derived(parseGrammarRoute(rest));
	// The tab title in the interface language: the review round names itself
	// ("Grammar review"), practice sits under the grammar title.
	const titleParts = $derived(
		route.view === 'review'
			? [t('grammar.review.title')]
			: [route.view === 'practice' ? t('grammar.lesson.practice') : '', t('grammar.title')]
	);
</script>

<svelte:head>
	<title>{pageTitle(...titleParts)}</title>
</svelte:head>

<!-- A new route is a fresh view: no state leaks between lessons. -->
{#key rest}
	{#if route.view === 'review'}
		<ReviewRound />
	{:else if route.view === 'practice'}
		<PracticeRun pack={route.pack} lessonId={route.lesson} />
	{:else if route.view === 'lesson'}
		<LessonPage pack={route.pack} lessonId={route.lesson} />
	{:else}
		<GrammarBrowse />
	{/if}
{/key}
