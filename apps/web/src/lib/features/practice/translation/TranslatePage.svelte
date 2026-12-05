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
	import { Button, Field, Select } from '#lib/ui/index.ts';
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
	import { createExercise, generateDrafts, getExercise, listDrafts, listExercises, listPrompts, runExercise } from './api';
	import { exerciseEvent, latestByKey, mistakes, promptSource, type Exercise, type ExercisePrompt, type PromptSource } from './exercise';
	import PromptSourceLine from './PromptSourceLine.svelte';
	import { SOURCES, answerProblem, oneLine, sourceLabel } from './view';

	let {
		workspaceId,
		studyLang,
		aiAvailable,
		aiBanner
	}: { workspaceId: number; studyLang: string | undefined; aiAvailable: boolean | null; aiBanner: string | null } = $props();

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

	async function load(src: PromptSource): Promise<void> {
		const mine = ++seq;
		choices = null;
		listError = '';
		try {
			const list =
				src === 'ai'
					? (await listDrafts(workspaceId)).map((d) => ({ key: d.key, prompt: { source: 'ai' as const, text: d.text, language: d.language, ai: { provider: d.provider, model: d.model, level: d.level } } }))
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
			choices = drafts.map((d) => ({ key: d.key, prompt: { source: 'ai', text: d.text, language: d.language, ai: { provider: d.provider, model: d.model, level: d.level } } }));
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
			hideRomanisation: hidesRomanisation(romanisationsOf(session.workspaces.current?.language ?? ''), (type) => romanisation.shows(type))
		};
		const r = await runExercise(
			{ send: () => createExercise(workspaceId, body, aborter.signal), reload: () => getExercise(workspaceId, id) },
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

<h1>{t('practice.translation.pageTitle')}</h1>
<p class="intro">{t('practice.translation.intro')}</p>
{#if aiAvailable === false}
	<p class="hint" role="note">
		{aiBanner ?? t('journal.gate.noKey')}
		<a href="/settings?tab=ai">{t('journal.openAiSettings')}</a>
	</p>
{/if}

<section aria-labelledby="tr-source">
	<h2 id="tr-source">{t('practice.translation.chooseSource')}</h2>
	<div class="sources" role="group" aria-labelledby="tr-source">
		{#each SOURCES as s (s)}
			<Button variant={source === s ? 'primary' : 'secondary'} aria-pressed={source === s} onclick={() => (source = s)}>{sourceLabel(s)}</Button>
		{/each}
	</div>
	{#if source === 'ai'}
		<div class="generate">
			<Select label={t('practice.translation.level')} bind:value={level} options={levelOptions} />
			<Button onclick={generate} disabled={generating || aiAvailable !== true}>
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
		<p role="status">{t('common.loading')}</p>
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
		<ul class="choices">
			{#each choices as c (c.key)}
				<li>
					<button type="button" class="choice" aria-pressed={picked?.key === c.key} onclick={() => pick(c)} lang={c.prompt.language || undefined}>{c.prompt.text}</button>
				</li>
			{/each}
		</ul>
	{/if}
</section>

{#if picked}
	<form class="answer" onsubmit={send} aria-labelledby="tr-picked">
		<h2 id="tr-picked">{t('practice.translation.translateThis')}</h2>
		<p class="prompt" lang={picked.prompt.language || undefined}>{picked.prompt.text}</p>
		<PromptSourceLine prompt={picked.prompt} />
		<Field
			label={t('practice.translation.answerLabel')}
			hint={t('practice.translation.answerHint')}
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
		<div class="actions">
			<Button variant="primary" type="submit" disabled={sending || aiAvailable !== true}>
				{sending ? t('practice.translation.checking') : t('practice.translation.check')}
			</Button>
		</div>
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
	<h2 id="tr-history">{t('practice.translation.history')}</h2>
	{#if exercises === null}
		<p role="status">{t('common.loading')}</p>
	{:else if exercises.length === 0}
		<p class="muted">{t('practice.translation.historyEmpty')}</p>
	{:else}
		<ul class="history">
			{#each exercises.slice(0, 50) as ex (ex.id)}
				<li>
					<a href={practiceHref({ view: 'exercise', id: ex.id })} lang={ex.prompt.language || undefined}>{ex.prompt.text}</a>
					<span class="muted">
						· {mistakes(ex) === 0 ? t('practice.translation.noMistakes') : t('practice.translation.mistakes', { count: mistakes(ex) })}
						· {formatDate(ex.createdAt)}
					</span>
				</li>
			{/each}
		</ul>
	{/if}
</section>

<style>
	h2 {
		margin: var(--space-4) 0 var(--space-1);
		font-size: var(--font-size-m);
	}
	p,
	li {
		overflow-wrap: anywhere;
	}
	.intro,
	.muted {
		color: var(--readable-muted);
	}
	.sources,
	.actions,
	.generate {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: var(--space-2);
		margin-block: var(--space-2);
	}
	.choices,
	.history {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.choices li + li,
	.history li + li {
		margin-top: var(--space-1);
	}
	.choice {
		display: block;
		width: 100%;
		text-align: start;
		padding: var(--space-2);
		border: 1px solid var(--hair);
		border-radius: var(--radius-s, 6px);
		background: none;
		color: inherit;
		font: inherit;
		overflow-wrap: anywhere;
		cursor: pointer;
	}
	.choice[aria-pressed='true'] {
		border-color: currentColor;
		font-weight: 600;
	}
	.prompt {
		margin: 0;
		font-size: var(--font-size-l);
	}
</style>
