<script lang="ts">
	// The answer choices (v0.11.0 design §5, §9; CardCloze, CardGrammar, CardMeasure, CardLookalike): two or three
	// columns of 52px underline buttons, no box — a 2px --hair underline, the text in the study font when `big`.
	// After the answer the right choice is drawn in --good with a tick and a wrong pick in --bad with a cross, and each
	// says it in its accessible name ("故乡, right"): never colour alone. A list, so a screen reader counts them. The
	// caller owns the keys (the `choice` shortcut scope) and passes each one's key to show and announce.
	//
	// API: <ChoiceGrid label choices answered right? picked? columns? big? lang? text? onpick />
	//   choices   { value, label?, lang?, key? }[] — key { key, text }: aria-keyshortcuts and the small key shown
	//   answered  the question is over: buttons disabled, the right and the picked marked
	//   right     the right value, or several (marked once answered); picked the person's pick
	//   columns   2 (default) | 3
	//   big       the choices are words in the studied language (20px)
	//   text      optional snippet that draws a choice's text (a Russian word with its stress marks); the
	//             accessible name stays its label or value
	import type { Snippet } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import Icon from './Icon.svelte';

	type Choice = { value: string; label?: string; lang?: string; key?: { key: string; text: string } };
	let {
		label,
		choices,
		answered = false,
		right = null,
		picked = null,
		columns = 2,
		big = false,
		lang,
		text,
		onpick
	}: {
		label: string;
		choices: Choice[];
		answered?: boolean;
		right?: string | readonly string[] | null;
		picked?: string | null;
		columns?: 2 | 3;
		big?: boolean;
		lang?: string;
		text?: Snippet<[Choice]>;
		onpick: (value: string) => void;
	} = $props();

	function stateOf(value: string): 'right' | 'wrong' | 'idle' {
		if (!answered) return 'idle';
		if (typeof right === 'string' ? value === right : right?.includes(value)) return 'right';
		return value === picked ? 'wrong' : 'idle';
	}

	function nameOf(choice: Choice): string | undefined {
		const text = choice.label ?? choice.value;
		const state = stateOf(choice.value);
		if (state === 'right') return t('common.choice.right', { choice: text });
		if (state === 'wrong') return t('common.choice.wrong', { choice: text });
		return undefined;
	}
</script>

<ul class="choice-grid" class:three={columns === 3} class:big aria-label={label}>
	{#each choices as choice (choice.value)}
		{@const state = stateOf(choice.value)}
		<li>
			<button
				type="button"
				class="choice {state}"
				class:mine={answered && choice.value === picked}
				disabled={answered}
				lang={choice.lang ?? lang}
				aria-label={nameOf(choice)}
				aria-keyshortcuts={answered ? undefined : choice.key?.key}
				onclick={() => onpick(choice.value)}
			>
				{#if choice.key && !answered}<kbd aria-hidden="true">{choice.key.text}</kbd>{/if}
				<span class="text">
					{#if text}{@render text(choice)}{:else}{choice.label ?? choice.value}{/if}
				</span>
				{#if state === 'right'}<Icon name="check" size="s" />{:else if state === 'wrong'}<Icon
						name="close"
						size="s"
					/>{/if}
			</button>
		</li>
	{/each}
</ul>

<style>
	.choice-grid {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--space-2);
		width: 100%;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.choice-grid.three {
		grid-template-columns: repeat(3, minmax(0, 1fr));
	}
	.choice {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-2);
		width: 100%;
		min-height: 3.25rem;
		padding: 0 var(--space-2);
		border: 0;
		border-radius: 0;
		box-shadow: inset 0 -2px 0 var(--choice-line, var(--hair));
		background: transparent;
		color: var(--text);
		font: inherit;
		font-size: var(--font-size-m);
		cursor: pointer;
		overflow-wrap: anywhere;
	}
	.big .choice {
		font-family: var(--font-hanzi);
		font-size: var(--font-size-l);
	}
	.choice:hover:not(:disabled) {
		--choice-line: var(--accent);
	}
	.choice:focus-visible {
		outline: var(--focus-ring);
		outline-offset: calc(-1 * var(--focus-ring-offset));
	}
	.choice:disabled {
		cursor: default;
	}
	.choice.right {
		--choice-line: var(--good);
		color: var(--readable-grade-good);
	}
	.choice.wrong {
		--choice-line: var(--bad);
		color: var(--readable-bad);
	}
	.choice.mine .text {
		font-weight: var(--weight-bold);
	}
	kbd {
		font: inherit;
		font-family: var(--font-ui, inherit);
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	@media (forced-colors: active) {
		.choice.right,
		.choice.wrong {
			--choice-line: Highlight;
		}
	}
</style>
