<script lang="ts">
	// The translation pages of the Practice area (#307): the exercise page and one past exercise. Loads what both
	// need: whether the learner's AI can be used (and why not), the journal's explanation language, and the exercise.
	import { t } from '#lib/i18n/index.ts';
	import { getAiStatus } from '#lib/api/ai.ts';
	import { aiBanner as bannerOf } from '#lib/settings/aiSettingsView.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { getJournalSettings } from '#lib/features/journal/store.ts';
	import type { Workspace } from '#lib/api/types.ts';
	import { practiceHref } from '../route';
	import { getExercise } from './api';
	import type { Exercise } from './exercise';
	import ExerciseView from './ExerciseView.svelte';
	import TranslatePage from './TranslatePage.svelte';

	let { workspace, exerciseId }: { workspace: Workspace; exerciseId: string | null } = $props();

	let aiAvailable = $state<boolean | null>(null);
	let aiBanner = $state<string | null>(null);
	let explanationLang = $state('en');
	let exercise = $state<Exercise | null>(null);
	let status = $state<'loading' | 'ready' | 'gone' | 'error'>('loading');

	$effect(() => {
		getAiStatus().then(
			(s) => {
				aiAvailable = s.available;
				aiBanner = bannerOf(s);
			},
			() => (aiAvailable = false)
		);
	});

	$effect(() => {
		getJournalSettings(workspace.id).then(
			(s) => (explanationLang = s.explanationLanguage),
			() => {}
		);
	});

	$effect(() => {
		const id = exerciseId;
		const ws = workspace.id;
		exercise = null;
		status = 'loading';
		if (id === null) return;
		getExercise(ws, id).then(
			(ex) => {
				exercise = ex;
				status = ex === null ? 'gone' : 'ready';
			},
			() => (status = 'error')
		);
	});

	const lang = $derived(studyLang(workspace.language));
</script>

{#if exerciseId === null}
	<TranslatePage workspaceId={workspace.id} studyLang={lang} {aiAvailable} {aiBanner} />
{:else}
	<h1>{t('practice.translation.exerciseTitle')}</h1>
	{#if status === 'loading'}
		<p role="status">{t('common.loading')}</p>
	{:else if status === 'gone'}
		<p>{t('practice.translation.gone')}</p>
		<p><a href={practiceHref({ view: 'translate' })}>{t('practice.translation.pageTitle')}</a></p>
	{:else if status === 'error' || exercise === null}
		<p role="alert">{t('practice.translation.loadFailed')}</p>
	{:else}
		{#key exercise.id}
			<ExerciseView workspaceId={workspace.id} {exercise} studyLang={lang} {explanationLang} {aiAvailable} {aiBanner} />
		{/key}
	{/if}
{/if}
<p class="back"><a href={practiceHref({ view: 'list' })}>{t('practice.translation.backToPractice')}</a></p>

<style>
	.back {
		margin-top: var(--space-4);
	}
</style>
