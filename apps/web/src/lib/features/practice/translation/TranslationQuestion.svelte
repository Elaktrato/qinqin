<script lang="ts">
	// The translation drill's own question (#307, mode `recall`): the prompt, a field for the learner's translation
	// (optional: thinking it is enough), "Show translations" shows the model translations and the original of the
	// prompt's latest exercise, and the learner grades it: "I had it" (Good) or "Not yet" (Again). No AI call; "Ask
	// the AI" opens a new exercise of the prompt. The component stays mounted across items and keeps the field's focus.
	import { tick } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { useSession } from '#lib/context/context.ts';
	import { Button, Field } from '#lib/ui/index.ts';
	import type { DrillQuestionProps } from '../types';
	import { submitsAnswer } from '../conjugation/ime';
	import { practiceHref } from '../route';
	import PromptSourceLine from './PromptSourceLine.svelte';
	import StressedText from '#lib/components/StressedText.svelte';
	import { useSentenceStress } from '#lib/languages/useSentenceStress.svelte.ts';
	import type { TranslationItemData } from './translationDrill';

	let { item, answered, onAnswer, onNext }: DrillQuestionProps = $props();
	const session = useSession();
	const lang = $derived(studyLang(session.workspaces.current?.language));
	// Russian (#728): the translations show their stress, drawn from the dictionaries.
	const language = $derived(session.workspaces.current?.language ?? '');
	const stress = useSentenceStress();
	const data = $derived(item.data as TranslationItemData | undefined);
	const ex = $derived(data?.exercise);

	let typed = $state('');
	let composing = $state(false);
	let shown = $state(false);
	let grade = $state<1 | 3 | null>(null);
	let field = $state<HTMLInputElement | HTMLTextAreaElement | undefined>();

	$effect(() => {
		void item.key;
		typed = '';
		composing = false;
		shown = false;
		grade = null;
		void tick().then(() => field?.focus());
	});

	function show(): void {
		shown = true;
	}

	function choose(g: 1 | 3): void {
		if (answered) return;
		grade = g;
		onAnswer({ mode: 'recall', grade: g });
	}

	function onkeydown(event: KeyboardEvent): void {
		if (!submitsAnswer(event, composing)) return;
		event.preventDefault();
		if (answered) onNext();
		else show();
	}

	const askHref = $derived(`${practiceHref({ view: 'translate' })}?prompt=${encodeURIComponent(item.key)}`);
</script>

<p class="ask">{t('practice.translation.drill.ask')}</p>
{#if ex}
	<p class="prompt" lang={ex.prompt.language || undefined}>{ex.prompt.text}</p>
	<PromptSourceLine prompt={{ ...ex.prompt, original: undefined }} />
{:else}
	<p class="prompt">{item.key}</p>
{/if}
<Field
	label={t('practice.translation.answerLabel')}
	hint={t('practice.translation.drill.hint')}
	bind:value={typed}
	bind:element={field}
	readonly={answered}
	{lang}
	autocomplete="off"
	autocapitalize="off"
	spellcheck={false}
	enterkeyhint={answered ? 'next' : 'done'}
	{onkeydown}
	oncompositionstart={() => (composing = true)}
	oncompositionend={() => (composing = false)}
/>
{#if !shown}
	<div class="actions">
		<Button variant="primary" onclick={show}>{t('practice.translation.drill.show')}</Button>
	</div>
{:else}
	<section class="answers" aria-label={t('practice.translation.translations')}>
		<h3>{t('practice.translation.translations')}</h3>
		<ul>
			{#each ex?.translations ?? [] as tr, i (i)}
				<li {lang}><StressedText text={tr} marks={stress.marks(language, tr)} /></li>
			{/each}
			{#if ex?.prompt.original && !(ex?.translations ?? []).includes(ex.prompt.original)}
				<li {lang}>
					<StressedText text={ex.prompt.original} marks={stress.marks(language, ex.prompt.original)} />
				</li>
			{/if}
		</ul>
	</section>
	{#if answered}
		<p role="status">
			{grade === 1 ? t('practice.translation.drill.notYetDone') : t('practice.translation.drill.hadItDone')}
		</p>
	{:else}
		<div class="actions" role="group" aria-label={t('practice.translation.drill.gradeLabel')}>
			<Button variant="primary" onclick={() => choose(3)}>{t('practice.translation.drill.hadIt')}</Button>
			<Button onclick={() => choose(1)}>{t('practice.translation.drill.notYet')}</Button>
		</div>
	{/if}
{/if}
<p><a href={askHref}>{t('practice.translation.drill.askAi')}</a></p>

<style>
	.ask {
		margin: 0;
		color: var(--readable-muted);
	}
	.prompt {
		margin: var(--space-1) 0 0;
		font-size: var(--font-size-l);
		overflow-wrap: anywhere;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		margin-block: var(--space-2);
	}
	.answers h3 {
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-m);
	}
	.answers ul {
		margin: var(--space-1) 0;
		padding-inline-start: var(--space-4);
	}
	.answers li {
		overflow-wrap: anywhere;
	}
</style>
