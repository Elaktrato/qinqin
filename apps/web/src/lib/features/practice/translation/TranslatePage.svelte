<script lang="ts">
	// The translation exercise page (#307, /practice/translation/new): choose where the sentence comes from (Tatoeba
	// pairs, the course texts, or AI sentences at a level), pick one, type the translation and send it to the AI with
	// the learner's own key. The answer opens the exercise (/practice/translation/<id>); its drill event is recorded
	// once the exercise is stored. Below: the learner's exercises. Logic: exercise.ts, view.ts, api.ts.
	import { onDestroy, tick } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { t } from '#lib/i18n/index.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import { Button, Field, InlineChoice, PageHead, RadioList, Row, SectionHeading, Skeleton } from '#lib/ui/index.ts';
	import { newUlid } from '#lib/events/ulid.ts';
	import { useSession } from '#lib/context/context.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { romanisationsOf } from '#lib/languages/romanisation.ts';
	import { aiErrorView } from '#lib/features/journal/aiErrors.ts';
	import { hidesRomanisation } from '#lib/features/journal/followups/followups.ts';
	import { LEVELS } from '#lib/features/journal/conversation/conversations.ts';
	import { levelLabel } from '#lib/features/journal/conversation/talk.ts';
	import { submitsAnswer } from '../conjugation/ime';
	import { practiceHref } from '../route';
	import {
		createExercise,
		generateDrafts,
		getExercise,
		listDrafts,
		listExercises,
		listPrompts,
		runExercise
	} from './api';
	import {
		exerciseEvent,
		latestByKey,
		mistakes,
		promptSource,
		translationCandidates,
		type Exercise,
		type ExercisePrompt,
		type PromptSource
	} from './exercise';
	import PromptSourceLine from './PromptSourceLine.svelte';
	import { SOURCES, answerProblem, oneLine, sourceLabel } from './view';

	let {
		workspaceId,
		studyLang,
		aiAvailable
	}: { workspaceId: number; studyLang: string | undefined; aiAvailable: boolean | null } = $props();

	const session = useSession();
	const romanisation = useRomanisation();
	const aborter = new AbortController();
	onDestroy(() => aborter.abort());

	type Choice = { key: string; prompt: ExercisePrompt };

	let source = $state<PromptSource>('tatoeba');
	let choices = $state<Choice[] | null>(null);
	let listError = $state('');
	let level = $state('beginner');
	let generating = $state(false);
	let generateError = $state<{ text: string; settingsLink: boolean } | null>(null);
	let picked = $state<Choice | null>(null);
	let answer = $state('');
	let composing = $state(false);
	let problem = $state('');
	let sending = $state(false);
	let waiting = $state(false);
	let failure = $state<{ text: string; settingsLink: boolean } | null>(null);
	let exercises = $state<Exercise[] | null>(null);
	let field = $state<HTMLInputElement | HTMLTextAreaElement | undefined>();
	let seq = 0;

	const levelOptions = LEVELS.map((value) => ({ value, label: levelLabel(value) }));
	const sourceOptions = SOURCES.map((value) => ({ value, label: sourceLabel(value) }));
	// The prompts the learner got wrong before: the translation drill's round (#307).
	const again = $derived(exercises === null ? 0 : translationCandidates(exercises).length);

	async function load(src: PromptSource): Promise<void> {
		const mine = ++seq;
		choices = null;
		listError = '';
		try {
			const list =
				src === 'ai'
					? (await listDrafts(workspaceId)).map((d) => ({
							key: d.key,
							prompt: {
								source: 'ai' as const,
								text: d.text,
								language: d.language,
								ai: { provider: d.provider, model: d.model, level: d.level }
							}
						}))
					: (await listPrompts(workspaceId, src)).map(({ key, ...prompt }) => ({ key, prompt }));
			if (mine === seq) choices = list;
		} catch {
			if (mine === seq) {
				choices = [];
				listError = t('practice.translation.promptsFailed');
			}
		}
	}

	$effect(() => {
		void load(source);
	});

	// The learner's exercises; a prompt asked for in the address (the drill's "Ask the AI") is picked from them.
	$effect(() => {
		listExercises(workspaceId).then(
			(list) => {
				exercises = list;
				const key = page.url.searchParams.get('prompt') ?? '';
				const ex = promptSource(key) === '' ? undefined : latestByKey(list).get(key);
				if (ex && picked === null) pick({ key, prompt: { ...ex.prompt, original: undefined } });
			},
			() => (exercises = [])
		);
	});

	async function generate(): Promise<void> {
		if (generating) return;
		generating = true;
		generateError = null;
		try {
			const drafts = await generateDrafts(workspaceId, level, aborter.signal);
			choices = drafts.map((d) => ({
				key: d.key,
				prompt: {
					source: 'ai',
					text: d.text,
					language: d.language,
					ai: { provider: d.provider, model: d.model, level: d.level }
				}
			}));
		} catch (err) {
			const v = aiErrorView(err, 'ideas');
			generateError = { text: v.text, settingsLink: v.settingsLink };
		} finally {
			generating = false;
		}
	}

	function pick(choice: Choice): void {
		picked = choice;
		answer = '';
		problem = '';
		failure = null;
		void tick().then(() => field?.focus());
	}

	async function send(event?: SubmitEvent): Promise<void> {
		event?.preventDefault();
		if (picked === null || sending) return;
		problem = answerProblem(answer);
		if (problem) return;
		sending = true;
		failure = null;
		const id = newUlid();
		const body = {
			id,
			promptKey: picked.key,
			answer: oneLine(answer),
			hideRomanisation: hidesRomanisation(romanisationsOf(session.workspaces.current?.language ?? ''), (type) =>
				romanisation.shows(type)
			)
		};
		const r = await runExercise(
			{
				send: () => createExercise(workspaceId, body, aborter.signal),
				reload: () => getExercise(workspaceId, id)
			},
			{ signal: aborter.signal, onWaiting: () => (waiting = true) }
		);
		sending = false;
		waiting = false;
		if (r.exercise === null) {
			if (aborter.signal.aborted) return;
			const v = aiErrorView(r.error, 'review');
			failure = { text: v.text, settingsLink: v.settingsLink };
			return;
		}
		// Write-ahead in the outbox: the exercise's drill answer (its id is the exercise's: a second one is a duplicate).
		await session.outbox.recordEvent(exerciseEvent(workspaceId, r.exercise));
		await goto(practiceHref({ view: 'exercise', id: r.exercise.id }));
	}

	function onkeydown(event: KeyboardEvent): void {
		if (!submitsAnswer(event, composing)) return;
		event.preventDefault();
		void send();
	}
</script>

<PageHead title={t('practice.translation.pageTitle')} back={practiceHref({ view: 'list' })} />
<!-- Without an AI key (PracticePage opens this page then only with the AI switch on) nothing new can be checked:
     only the exercises made before show. -->
{#if aiAvailable === true}
	<section aria-labelledby="tr-source">
		<h2 id="tr-source" class="visually-hidden">{t('practice.translation.chooseSource')}</h2>
		<InlineChoice
			label={t('practice.translation.from')}
			bind:value={() => source, (v) => (source = v as PromptSource)}
			options={sourceOptions}
		/>
		{#if source === 'ai'}
			<InlineChoice label={t('practice.translation.level')} bind:value={level} options={levelOptions} />
			<div class="generate">
				<Button variant="plain" onclick={generate} disabled={generating || aiAvailable !== true}>
					{generating ? t('practice.translation.generating') : t('practice.translation.generate')}
				</Button>
			</div>
			<p class="muted">{t('practice.translation.aiNote')}</p>
			{#if generateError}
				<p role="alert">
					{generateError.text}
					{#if generateError.settingsLink}<a href="/settings?tab=ai">{t('journal.openAiSettings')}</a>{/if}
				</p>
			{/if}
		{/if}
		{#if choices === null}
			<Skeleton count={3} />
		{:else if listError}
			<p role="alert">{listError}</p>
		{:else if choices.length === 0}
			<p class="muted">
				{source === 'tatoeba'
					? t('practice.translation.noneTatoeba')
					: source === 'course'
						? t('practice.translation.noneCourse')
						: t('practice.translation.noneAi')}
			</p>
		{:else}
			<div class="choices" lang={choices[0]?.prompt.language || undefined}>
				<RadioList
					label={t('practice.translation.chooseSource')}
					value={picked?.key ?? ''}
					options={choices.map((c) => ({ value: c.key, label: c.prompt.text }))}
					onchange={(key) => {
						const c = choices?.find((x) => x.key === key);
						if (c) pick(c);
					}}
				/>
			</div>
		{/if}
	</section>
{/if}

{#if picked && aiAvailable === true}
	<form class="answer" onsubmit={send} aria-labelledby="tr-picked">
		<SectionHeading id="tr-picked" text={t('practice.translation.translateThis')} />
		<p class="prompt" lang={picked.prompt.language || undefined}>{picked.prompt.text}</p>
		<PromptSourceLine prompt={picked.prompt} />
		<Field
			label={t('practice.translation.answerLabel')}
			bind:value={answer}
			bind:element={field}
			readonly={sending}
			lang={studyLang}
			autocomplete="off"
			autocapitalize="off"
			spellcheck={false}
			enterkeyhint="send"
			error={problem || undefined}
			{onkeydown}
			oncompositionstart={() => (composing = true)}
			oncompositionend={() => (composing = false)}
		/>
		<Button variant="primary" wide type="submit" disabled={sending || aiAvailable !== true}>
			{sending ? t('practice.translation.checking') : t('practice.translation.check')}
		</Button>
		<p class="muted">{t('practice.translation.privacy')}</p>
		{#if waiting}<p role="status">{t('practice.translation.waiting')}</p>{/if}
		{#if failure}
			<p role="alert">
				{failure.text}
				{#if failure.settingsLink}<a href="/settings?tab=ai">{t('journal.openAiSettings')}</a>{/if}
			</p>
		{/if}
	</form>
{/if}

<section aria-labelledby="tr-history">
	<SectionHeading id="tr-history" text={t('practice.translation.history')} />
	{#if again > 0 && aiAvailable === true}
		<Row
			href={practiceHref({ view: 'drill', drill: 'translation' })}
			label={t('practice.translation.again')}
			value={t('practice.translation.againCount', { count: again })}
			tone="accent"
		/>
	{/if}
	{#if exercises === null}
		<Skeleton count={2} />
	{:else if exercises.length === 0}
		<p class="muted">{t('practice.translation.historyEmpty')}</p>
	{:else}
		<ul class="history">
			{#each exercises.slice(0, 50) as ex (ex.id)}
				<li>
					<Row
						href={practiceHref({ view: 'exercise', id: ex.id })}
						label={ex.prompt.text}
						lang={ex.prompt.language || undefined}
						sub={`${formatDate(ex.createdAt)} · ${mistakes(ex) === 0 ? t('practice.translation.noMistakes') : t('practice.translation.mistakes', { count: mistakes(ex) })}`}
					/>
				</li>
			{/each}
		</ul>
	{/if}
</section>

<style>
	p {
		overflow-wrap: anywhere;
	}
	.muted {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	.generate {
		display: flex;
		justify-content: flex-end;
	}
	.choices {
		margin-top: var(--space-2);
	}
	.answer {
		display: grid;
		gap: var(--space-3);
		margin-top: var(--space-5);
	}
	/* The gap and the heading's margin make its 1rem step to the prompt. */
	.answer > :global(.section-heading) {
		margin-bottom: var(--space-1);
	}
	.answer p {
		margin: 0;
	}
	.history {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.prompt {
		font-size: var(--font-size-l);
		font-weight: var(--weight-bold);
		line-height: 1.4;
	}
	section + section {
		margin-top: var(--space-5);
	}
</style>
