<script lang="ts">
	// The built-in questions of a graded text's chapter (stories read aloud, docs/contracts/graded/README.md): asked
	// after the learner has read or heard the chapter (listen first), in the text's language with an English meaning on
	// tap, each graded on the device when an option is picked. Nothing is sent or stored; Try again clears the picks.
	// An English text's questions are already in English: no "Show in English".
	//
	// API: <ChapterQuestions questions textLang bind:heading />
	import { tick } from 'svelte';
	import type { GradedQuestion } from '#lib/api/types.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button } from '#lib/ui/index.ts';
	import { scoreOf } from './comprehension';

	let {
		questions,
		textLang,
		heading = $bindable(undefined)
	}: {
		questions: readonly GradedQuestion[];
		/** The lang attribute of the text's language (the reader's textLang). */
		textLang: string;
		/** The section's heading: focus goes there when a listen-first reading ends. */
		heading?: HTMLElement;
	} = $props();

	/** The language of the meanings: the text files write them in English only (docs/contracts/graded/). */
	const MEANING_LANG = 'en';
	/** The text is English, so its meanings repeat it. */
	const english = $derived(textLang.toLowerCase().split('-')[0] === MEANING_LANG);

	/** Per question (by index): the option picked, and whether the English meanings show; none before a pick. */
	let picked = $state<Record<number, number>>({});
	let shown = $state<Record<number, boolean>>({});
	const score = $derived(scoreOf(questions.map((q, i) => (picked[i] === undefined ? null : picked[i] === q.answer))));

	async function again(): Promise<void> {
		picked = {};
		await tick();
		heading?.focus();
	}
</script>

<section class="questions" aria-labelledby="chapter-questions-title">
	<h3 id="chapter-questions-title" tabindex="-1" bind:this={heading}>{t('reader.questions.title')}</h3>
	<p class="hint">{t('reader.questions.intro')}</p>
	<ol>
		{#each questions as q, i (i)}
			<li>
				<p class="question" lang={textLang}>{q.question}</p>
				{#if !english}
					<button
						type="button"
						class="link"
						aria-expanded={shown[i] === true}
						onclick={() => (shown[i] = !shown[i])}
					>
						{shown[i] ? t('reader.questions.hideEnglish') : t('reader.questions.showEnglish')}
					</button>
				{/if}
				{#if shown[i]}<p class="meaning" lang={MEANING_LANG}>{q.meaning}</p>{/if}
				<div class="options" role="group" aria-label={t('reader.comprehension.options')}>
					{#each q.options as option, o (o)}
						<Button
							variant={picked[i] === o ? 'primary' : 'secondary'}
							aria-pressed={picked[i] === o}
							aria-disabled={picked[i] !== undefined}
							onclick={() => {
								if (picked[i] === undefined) picked[i] = o;
							}}
						>
							<span lang={textLang}>{option.text}</span>
							{#if shown[i]}<span class="option-meaning" lang={MEANING_LANG}>{option.meaning}</span>{/if}
						</Button>
					{/each}
				</div>
				<!-- The live region is always there and filled later, so screen readers announce it. -->
				<p role="status">
					{#if picked[i] !== undefined}
						{picked[i] === q.answer
							? t('reader.comprehension.right')
							: t('reader.comprehension.wrongChoice', { answer: q.options[q.answer]?.text ?? '' })}
					{/if}
				</p>
			</li>
		{/each}
	</ol>
	<p class="score" role="status">
		{#if score.answered === score.total && score.total > 0}
			{t('reader.comprehension.score', { right: score.right, total: score.total })}
		{/if}
	</p>
	{#if score.answered > 0}
		<Button variant="plain" onclick={again}>{t('reader.questions.again')}</Button>
	{/if}
</section>

<style>
	.questions {
		margin-block: var(--space-6);
		padding-top: var(--space-4);
		border-top: 1px solid var(--line);
	}
	h3 {
		margin: 0 0 var(--space-2);
		font-size: var(--font-size-m);
	}
	.hint,
	.meaning {
		color: var(--readable-muted);
	}
	.hint {
		margin: 0 0 var(--space-3);
	}
	ol {
		display: grid;
		gap: var(--space-5);
		padding-inline-start: var(--space-5);
	}
	.question {
		margin: 0 0 var(--space-1);
	}
	.meaning {
		margin: var(--space-1) 0;
	}
	.option-meaning {
		margin-inline-start: var(--space-1);
		font-size: var(--font-size-s);
	}
	.options {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.link {
		background: none;
		border: none;
		padding: 0;
		min-height: var(--hit);
		color: var(--accent);
		cursor: pointer;
	}
</style>
