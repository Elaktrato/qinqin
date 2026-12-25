<script lang="ts">
	// The translation pages of the Practice area (#307): the exercise page and one past exercise. Loads what both
	// need: whether the learner has AI (aiReady: the switch on and a key), the journal's explanation language, and the
	// exercise.
	import { t } from '#lib/i18n/index.ts';
	import { IconButton, Skeleton, StateNote } from '#lib/ui/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { aiReady } from '#lib/features/aiReady.svelte.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { getJournalSettings } from '#lib/features/journal/store.ts';
	import type { Workspace } from '#lib/api/types.ts';
	import { practiceHref } from '../route';
	import { getExercise } from './api';
	import type { Exercise } from './exercise';
	import ExerciseView from './ExerciseView.svelte';
	import TranslatePage from './TranslatePage.svelte';

	let { workspace, exerciseId }: { workspace: Workspace; exerciseId: string | null } = $props();

	const session = useSession();
	// null until the AI status is in.
	const aiAvailable = $derived(session.ai.settled ? aiReady(session) : null);
	let explanationLang = $state('en');
	let exercise = $state<Exercise | null>(null);
	let status = $state<'loading' | 'ready' | 'gone' | 'error'>('loading');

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
	<TranslatePage workspaceId={workspace.id} studyLang={lang} {aiAvailable} />
{:else}
	<div class="back">
		<IconButton
			icon="back"
			label={t('practice.translation.pageTitle')}
			href={practiceHref({ view: 'translate' })}
			tooltip={false}
		/>
	</div>
	{#if status === 'loading'}
		<h1 class="visually-hidden">{t('practice.translation.exerciseTitle')}</h1>
		<Skeleton shape="text" count={4} />
	{:else if status === 'gone'}
		<StateNote
			kind="not-found"
			level={1}
			text={t('practice.translation.gone')}
			action={{ label: t('practice.translation.pageTitle'), href: practiceHref({ view: 'translate' }) }}
		/>
	{:else if status === 'error' || exercise === null}
		<StateNote kind="error" level={1} text={t('practice.translation.loadFailed')} />
	{:else}
		{#key exercise.id}
			<ExerciseView workspaceId={workspace.id} {exercise} studyLang={lang} {explanationLang} {aiAvailable} />
		{/key}
	{/if}
{/if}

<style>
	.back {
		margin-inline-start: calc(-1 * var(--space-2));
	}
</style>
