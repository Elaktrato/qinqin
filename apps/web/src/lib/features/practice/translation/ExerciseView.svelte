<script lang="ts">
	// One translation exercise (#307; v0.11.0 CardTranslate board, #360): the tags (Translate, the source's level),
	// the prompt and where it comes from, the learner's answer, FEEDBACK (the verdict with its shape, the AI's
	// corrections each with its follow-up questions #298, the summary with a thread about the whole review), ALSO FINE
	// (the model translations and the prompt's original with its credit), Translate another as the primary, Delete as
	// text at the bottom. Model text is rendered as text only; the kind is a word and a shape, never colour alone. No
	// grade row: the exercise's drill answer is recorded when it is stored (Ruling).
	import { onDestroy, untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { t } from '#lib/i18n/index.ts';
	import { Button, SectionHeading, Tag } from '#lib/ui/index.ts';
	import { levelLabel } from '#lib/features/journal/conversation/talk.ts';
	import { LEVELS } from '#lib/features/journal/conversation/conversations.ts';
	import type { Level } from '#lib/features/journal/conversation/types.ts';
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
	import StressedText from '#lib/components/StressedText.svelte';
	import { useSentenceStress } from '#lib/languages/useSentenceStress.svelte.ts';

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
	// Russian (#728): the corrections, model translations and original show their stress, drawn from the dictionaries
	// (the server drops a model's own marks); the learner's answer stays as typed.
	const stress = useSentenceStress();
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

<ul class="tags" aria-label={t('practice.translation.tags')}>
	<li><Tag tone="accent">{t('practice.translation.tag')}</Tag></li>
	{#if (LEVELS as readonly string[]).includes(exercise.prompt.ai?.level ?? '')}<li>
			<Tag>{levelLabel(exercise.prompt.ai!.level as Level)}</Tag>
		</li>{/if}
</ul>
<h1 class="prompt" lang={exercise.prompt.language || undefined}>{exercise.prompt.text}</h1>
<PromptSourceLine prompt={exercise.prompt} />
<p class="answer" lang={studyLang}>
	<span class="visually-hidden">{t('practice.translation.yourAnswer')}: </span>{exercise.answer}
</p>

<section aria-labelledby="ex-feedback">
	<SectionHeading id="ex-feedback" text={t('practice.translation.feedback')} />
	<p class="verdict" class:clean={count === 0} role="status">
		<span class="dot" data-shape={count === 0 ? 'ring' : 'filled'} aria-hidden="true"></span>
		{count === 0 ? t('practice.translation.noMistakes') : t('practice.translation.mistakes', { count })}
	</p>
	{#if exercise.annotations.length > 0}
		<ol class="corrections" aria-label={t('practice.translation.corrections')}>
			{#each exercise.annotations as a (a.id)}
				{@const off = a.kind === 'mistake' && followups.isNotMistake(a.id)}
				<li class="correction">
					<p class="kind">
						<span
							class="dot"
							data-shape={off ? 'dashed' : a.kind === 'suggestion' ? 'ring' : 'filled'}
							aria-hidden="true"
						></span>
						{off
							? t('journal.kind.notMistake')
							: a.kind === 'suggestion'
								? t('journal.kind.suggestion')
								: t('journal.kind.mistake')}
						· {categoryLabel(a.category)}
					</p>
					<p class="fix">
						<span class="visually-hidden">{t('journal.review.youWrote')} </span><s lang={studyLang}>
							{a.quote}
						</s>
						<span aria-hidden="true">→</span>
						<span class="visually-hidden">{t('journal.review.correction')} </span><b lang={studyLang}>
							<StressedText text={a.correction} marks={stress.marks(language, a.correction)} />
						</b>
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

<section aria-labelledby="ex-translations">
	<SectionHeading id="ex-translations" text={t('practice.translation.translations')} />
	<ul class="translations">
		{#each exercise.translations as tr, i (i)}
			<li lang={studyLang}><StressedText text={tr} marks={stress.marks(language, tr)} /></li>
		{/each}
	</ul>
	{#if exercise.prompt.original}
		<p class="original">
			<span class="muted">{t('practice.translation.original')}:</span>
			<span lang={studyLang}>
				<StressedText
					text={exercise.prompt.original}
					marks={stress.marks(language, exercise.prompt.original)}
				/>
			</span>
		</p>
	{/if}
</section>

<div class="actions">
	<Button variant="primary" wide href={practiceHref({ view: 'translate' })}>
		{t('practice.translation.another')}
	</Button>
	<Button variant="plain" tone="danger" onclick={remove} disabled={deleting}>
		{t('practice.translation.delete')}
	</Button>
</div>
{#if deleteError}<p role="alert">{deleteError}</p>{/if}

<style>
	p,
	li {
		overflow-wrap: anywhere;
	}
	.tags {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.prompt {
		margin: var(--space-3) 0 var(--space-1);
		font-size: var(--font-size-l);
		font-weight: var(--weight-bold);
		line-height: 1.4;
	}
	.answer {
		margin: var(--space-3) 0 0;
		padding-bottom: var(--space-2);
		border-bottom: 1px solid var(--line);
		font-family: var(--font-hanzi);
		font-size: var(--font-size-l);
	}
	section {
		margin-top: var(--space-5);
	}
	.verdict {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		margin: 0;
		font-weight: var(--weight-heavy);
	}
	.verdict.clean {
		color: var(--readable-grade-good);
	}
	.by,
	.kind,
	.muted {
		color: var(--readable-muted);
	}
	.by {
		font-size: var(--font-size-label);
	}
	.corrections,
	.translations {
		margin: var(--space-2) 0 0;
		padding: 0;
		list-style: none;
	}
	.correction {
		padding-block: var(--space-2);
		border-bottom: 1px solid var(--hair);
	}
	.translations li {
		padding-block: var(--space-2);
		border-bottom: 1px solid var(--hair);
		font-family: var(--font-hanzi);
		font-size: var(--font-size-m);
	}
	.kind,
	.fix,
	.why,
	.summary {
		margin: 0;
	}
	.summary {
		margin-top: var(--space-2);
	}
	.fix b {
		color: var(--reading-accent);
	}
	/* The kind as a shape, as the journal's notes (CorrectionNote): filled, ring, dashed. */
	.dot {
		display: inline-block;
		flex: none;
		width: 0.5rem;
		height: 0.5rem;
		border-radius: 50%;
		margin-inline-end: var(--space-1);
	}
	.dot[data-shape='filled'] {
		background: var(--grade-again);
	}
	.dot[data-shape='ring'] {
		border: 1px solid var(--grade-good);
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
		display: grid;
		justify-items: center;
		gap: var(--space-2);
		margin-top: var(--space-5);
	}
</style>
