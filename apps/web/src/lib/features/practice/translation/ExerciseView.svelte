<script lang="ts">
	// One translation exercise (#307): the prompt and where it comes from, the learner's answer, the AI's corrections
	// (each with its follow-up questions, #298), the summary with a thread about the whole review, the model
	// translations and the prompt's original with its credit. Model text is rendered as text only; the kind is a word
	// and a shape, never colour alone.
	import { onDestroy, untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { t } from '#lib/i18n/index.ts';
	import { Button } from '#lib/ui/index.ts';
	import { newUlid } from '#lib/events/ulid.ts';
	import { useSession } from '#lib/context/context.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { romanisationsOf } from '#lib/languages/romanisation.ts';
	import { categoryLabel } from '#lib/features/journal/corrections.ts';
	import { answeredBy } from '#lib/features/journal/answeredBy.ts';
	import { loadProviderNames } from '#lib/features/journal/providerNames.ts';
	import FollowupThread from '#lib/features/journal/followups/FollowupThread.svelte';
	import { askFollowup, getFollowups, markNotMistake } from '#lib/features/journal/followups/api.ts';
	import { hidesRomanisation } from '#lib/features/journal/followups/followups.ts';
	import { FollowupsState } from '#lib/features/journal/followups/followupsState.svelte.ts';
	import { practiceHref } from '../route';
	import { deleteExercise } from './api';
	import { mistakes, type Exercise } from './exercise';
	import PromptSourceLine from './PromptSourceLine.svelte';

	let {
		workspaceId,
		exercise,
		studyLang,
		explanationLang,
		aiAvailable,
		aiBanner
	}: {
		workspaceId: number;
		exercise: Exercise;
		studyLang: string | undefined;
		explanationLang: string;
		aiAvailable: boolean | null;
		aiBanner: string | null;
	} = $props();

	const session = useSession();
	const romanisation = useRomanisation();
	const ws = untrack(() => workspaceId);
	const id = untrack(() => exercise.id);
	const language = untrack(() => session.workspaces.current?.language ?? '');
	const followups = new FollowupsState(
		{
			load: () => getFollowups(ws, 'exercise', id),
			ask: (body, signal) => askFollowup(ws, 'exercise', id, body, signal),
			mark: (annotationId, on) => markNotMistake(ws, 'exercise', id, annotationId, on),
			newTurnId: newUlid,
			hideRomanisation: () => hidesRomanisation(romanisationsOf(language), (type) => romanisation.shows(type))
		},
		'exercise',
		id
	);
	onDestroy(() => followups.dispose());
	void followups.load();

	let names = $state<Map<string, string> | null>(null);
	void loadProviderNames(session.caches.providerNames).then((m) => (names = m));

	const count = $derived(mistakes(exercise));
	let deleting = $state(false);
	let deleteError = $state('');

	async function remove(): Promise<void> {
		if (deleting) return;
		deleting = true;
		deleteError = '';
		try {
			await deleteExercise(workspaceId, exercise.id);
			await goto(practiceHref({ view: 'translate' }));
		} catch {
			deleteError = t('practice.translation.deleteFailed');
		} finally {
			deleting = false;
		}
	}
</script>

<section class="prompt-block" aria-labelledby="ex-prompt">
	<h2 id="ex-prompt">{t('practice.translation.prompt')}</h2>
	<p class="prompt" lang={exercise.prompt.language || undefined}>{exercise.prompt.text}</p>
	<PromptSourceLine prompt={exercise.prompt} />
</section>

<section aria-labelledby="ex-answer">
	<h2 id="ex-answer">{t('practice.translation.yourAnswer')}</h2>
	<p class="answer" lang={studyLang}>{exercise.answer}</p>
	<p class="verdict" role="status">
		{count === 0 ? t('practice.translation.noMistakes') : t('practice.translation.mistakes', { count })}
	</p>
</section>

{#if exercise.annotations.length > 0}
	<section aria-labelledby="ex-corrections">
		<h2 id="ex-corrections">{t('practice.translation.corrections')}</h2>
		<ol class="corrections">
			{#each exercise.annotations as a (a.id)}
				{@const off = a.kind === 'mistake' && followups.isNotMistake(a.id)}
				<li class="correction">
					<p class="kind">
						<span class="dot" data-shape={off ? 'dashed' : a.kind === 'suggestion' ? 'ring' : 'filled'} aria-hidden="true"></span>
						{off ? t('journal.kind.notMistake') : a.kind === 'suggestion' ? t('journal.kind.suggestion') : t('journal.kind.mistake')}
						· {categoryLabel(a.category)}
					</p>
					<p class="fix">
						<span class="visually-hidden">{t('journal.review.youWrote')} </span><s lang={studyLang}>{a.quote}</s>
						<span aria-hidden="true">→</span>
						<span class="visually-hidden">{t('journal.review.correction')} </span><b lang={studyLang}>{a.correction}</b>
					</p>
					{#if a.explanation}<p class="why" lang={explanationLang}>{a.explanation}</p>{/if}
					<FollowupThread
						state={followups}
						annotationId={a.id}
						kind={a.kind}
						currentText={exercise.answer}
						available={aiAvailable}
						banner={aiBanner}
						providerNames={names}
						studyLang={studyLang ?? ''}
						{explanationLang}
					/>
				</li>
			{/each}
		</ol>
	</section>
{/if}

<section aria-labelledby="ex-translations">
	<h2 id="ex-translations">{t('practice.translation.translations')}</h2>
	<ul class="translations">
		{#each exercise.translations as tr, i (i)}
			<li lang={studyLang}>{tr}</li>
		{/each}
	</ul>
	{#if exercise.prompt.original}
		<h3>{t('practice.translation.original')}</h3>
		<p class="original" lang={studyLang}>{exercise.prompt.original}</p>
	{/if}
	{#if exercise.summary}<p class="summary" lang={explanationLang}>{exercise.summary}</p>{/if}
	<p class="by">{answeredBy(exercise.model, names?.get(exercise.provider) ?? (exercise.provider || undefined))}</p>
	<FollowupThread
		state={followups}
		annotationId=""
		kind={null}
		currentText={exercise.answer}
		available={aiAvailable}
		banner={aiBanner}
		providerNames={names}
		studyLang={studyLang ?? ''}
		{explanationLang}
		heading={t('practice.translation.askAboutReview')}
	/>
</section>

<div class="actions">
	<Button variant="primary" href={practiceHref({ view: 'translate' })}>{t('practice.translation.another')}</Button>
	<Button variant="plain" onclick={remove} disabled={deleting}>{t('practice.translation.delete')}</Button>
</div>
{#if deleteError}<p role="alert">{deleteError}</p>{/if}

<style>
	h2 {
		margin: var(--space-3) 0 var(--space-1);
		font-size: var(--font-size-m);
	}
	h3 {
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-s);
	}
	p,
	li {
		overflow-wrap: anywhere;
	}
	.prompt,
	.answer {
		margin: 0;
		font-size: var(--font-size-l);
	}
	.verdict,
	.by,
	.kind {
		color: var(--readable-muted);
	}
	.corrections,
	.translations {
		margin: 0;
		padding-inline-start: var(--space-4);
	}
	.correction + .correction {
		margin-top: var(--space-3);
	}
	.kind,
	.fix,
	.why {
		margin: 0;
	}
	.fix b {
		color: var(--readable-good);
	}
	/* The kind as a shape, as the journal's notes (CorrectionNote): filled, ring, dashed. */
	.dot {
		display: inline-block;
		width: 0.45rem;
		height: 0.45rem;
		border-radius: 50%;
		margin-inline-end: var(--space-1);
	}
	.dot[data-shape='filled'] {
		background: var(--grade-again);
	}
	.dot[data-shape='ring'] {
		border: 1px solid var(--grade-easy);
	}
	.dot[data-shape='dashed'] {
		border: 1px dashed var(--readable-muted);
	}
	@media (forced-colors: active) {
		.dot[data-shape='filled'] {
			background: CanvasText;
		}
		.dot[data-shape='ring'],
		.dot[data-shape='dashed'] {
			border-color: CanvasText;
		}
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		margin-top: var(--space-4);
	}
</style>
