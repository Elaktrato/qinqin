<script lang="ts">
	import { isImeKey } from '#lib/ui/ime.ts';
	import type { ClozePart } from '#lib/exercises/cloze.ts';
	import { t } from '#lib/i18n/index.ts';
	import { choiceKey, choiceOfKey } from '#lib/shortcuts/choices.ts';
	import { useShortcutScope } from '#lib/shortcuts/store.svelte.ts';
	import ChoiceGrid from '#lib/ui/ChoiceGrid.svelte';

	interface Props {
		/** A plain string, or parts where `{ gap: true }` is an extra gap. */
		before: string | ClozePart[];
		after: string | ClozePart[];
		choices: string[];
		answer: string;
		onResult: (r: { correct: boolean }) => void;
		language?: string;
		/** The visually hidden text inside each gap. */
		gapLabel?: string;
	}

	let { before, after, choices, answer, onResult, language, gapLabel = 'blank' }: Props = $props();

	// The choice keys from the shortcut registry (#306, scope choice).
	const shortcuts = useShortcutScope('choice');

	const beforeParts = $derived(typeof before === 'string' ? [before] : before);
	const afterParts = $derived(typeof after === 'string' ? [after] : after);

	// The picked choice, or null while the question is open. Choosing
	// finishes the question; a wrong pick is marked and the answer revealed.
	let picked = $state<string | null>(null);

	const finished = $derived(picked !== null);
	const correct = $derived(picked === answer);

	function pick(choice: string): void {
		if (finished) return;
		picked = choice;
		onResult({ correct: choice === answer });
	}

	function onKeydown(event: KeyboardEvent): void {
		// Once answered the digits belong to whoever grades (the session runner).
		if (finished) return;
		const index = isImeKey(event) ? null : choiceOfKey(shortcuts, event, choices.length);
		if (index === null) return;
		event.preventDefault();
		pick(choices[index]);
	}
</script>

<svelte:window onkeydown={onKeydown} />

{#snippet gap(surface: string | undefined)}
	<span class="gap extra" class:right={finished && correct} class:wrong={finished && !correct}>
		<span class="sr-only">{gapLabel}</span>{finished ? (surface ?? answer) : '＿＿'}
	</span>
{/snippet}

<div class="cloze">
	<p class="sentence" lang={language}>
		{#each beforeParts as part, i (i)}{#if typeof part === 'string'}{part}{:else}{@render gap(
					part.answer
				)}{/if}{/each}<span class="gap" class:right={finished && correct} class:wrong={finished && !correct}>
			<span class="sr-only">{gapLabel}</span>{finished ? answer : '＿＿'}
		</span>{#each afterParts as part, i (i)}{#if typeof part === 'string'}{part}{:else}{@render gap(
					part.answer
				)}{/if}{/each}
	</p>

	<ChoiceGrid
		label={t('entry.cloze.choices')}
		choices={choices.map((choice, i) => ({ value: choice, key: choiceKey(shortcuts, i) ?? undefined }))}
		answered={finished}
		right={answer}
		{picked}
		big
		lang={language}
		onpick={pick}
	/>

	<p class="feedback" class:bad={finished && !correct} role="status" aria-live="polite">
		{#if !finished}
			&nbsp;
		{:else if correct}
			{t('entry.cloze.correct')}
		{:else}
			{t('entry.cloze.wrong', { answer })}
		{/if}
	</p>
</div>

<style>
	.cloze {
		display: grid;
		gap: var(--space-4);
	}

	.sentence {
		margin: 0;
		font-family: var(--font-hanzi);
		font-size: var(--font-size-xl);
		line-height: 1.6;
	}

	.gap {
		position: relative;
		display: inline-block;
		min-width: 2em;
		margin: 0 calc(var(--space-1) / 2);
		box-shadow: inset 0 -2px 0 var(--accent);
		color: var(--reading-accent);
		text-align: center;
	}

	.sr-only {
		position: absolute;
		width: 1px;
		height: 1px;
		margin: -1px;
		padding: 0;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
		border: 0;
	}

	.gap.right {
		box-shadow: inset 0 -2px 0 var(--good);
	}

	.gap.wrong {
		color: var(--readable-bad);
		box-shadow: inset 0 -2px 0 var(--bad);
	}

	.feedback {
		min-height: 1.4rem;
		margin: 0;
		font-weight: var(--weight-bold);
		color: var(--text);
	}

	.feedback.bad {
		color: var(--readable-bad);
	}
</style>
