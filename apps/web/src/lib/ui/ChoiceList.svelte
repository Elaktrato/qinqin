<script lang="ts">
	// A list of answer choices (v0.11.0 design §5, §9; LessonStep "Which one is right?"): full-width rows with a small
	// dot, the choice (17px; in the study font with `lang`), a 1px --hair line under each, no box. After the answer the
	// right choice's dot turns --good with "Right" at the end and a wrong pick's --bad with "Not quite" in red — the words say it, never
	// the colour alone; the others stay plain. A list of buttons, disabled once answered.
	//
	// API: <ChoiceList label choices answered right? picked? lang? onpick rightLabel? wrongLabel? />
	//   choices   string[] (each is its own value and text)
	//   answered  the question is over: buttons disabled, the right and the picked marked
	//   lang      the choices' language (a sentence or word in the studied language)
	import { t } from '#lib/i18n/index.ts';

	let {
		label,
		choices,
		answered = false,
		right = null,
		picked = null,
		lang,
		onpick,
		rightLabel,
		wrongLabel
	}: {
		label: string;
		choices: readonly string[];
		answered?: boolean;
		right?: string | null;
		picked?: string | null;
		lang?: string;
		onpick: (choice: string) => void;
		rightLabel?: string;
		wrongLabel?: string;
	} = $props();

	const yes = $derived(rightLabel ?? t('common.answer.right'));
	const no = $derived(wrongLabel ?? t('common.answer.notQuite'));
</script>

<ul class="choice-list" aria-label={label}>
	{#each choices as choice (choice)}
		{@const isRight = answered && choice === right}
		{@const isWrong = answered && choice === picked && choice !== right}
		<li>
			<button
				type="button"
				class="choice"
				class:right={isRight}
				class:wrong={isWrong}
				disabled={answered}
				aria-pressed={choice === picked}
				onclick={() => onpick(choice)}
			>
				<span class="dot" aria-hidden="true"></span>
				<span class="text" {lang}>{choice}</span>
				{#if isRight}<span class="verdict">{yes}</span>{:else if isWrong}<span class="verdict">{no}</span>{/if}
			</button>
		</li>
	{/each}
</ul>

<style>
	.choice-list {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.choice {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		width: 100%;
		min-height: 3.5rem;
		padding: var(--space-2) 0;
		border: 0;
		border-bottom: 1px solid var(--hair);
		background: none;
		color: var(--text);
		font: inherit;
		text-align: start;
		cursor: pointer;
	}
	.choice:disabled {
		cursor: default;
	}
	.choice:focus-visible {
		outline: var(--focus-ring);
		outline-offset: calc(-1 * var(--outline-width));
	}
	.choice:not(:disabled):hover .text {
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}
	.dot {
		flex: none;
		width: 0.5rem;
		height: 0.5rem;
		border-radius: 50%;
		background: var(--line);
	}
	.text {
		flex: 1;
		min-width: 0;
		font-size: var(--font-size-l);
		overflow-wrap: anywhere;
	}
	.verdict {
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
	}
	.right .dot {
		background: var(--good);
	}
	.wrong .verdict {
		color: var(--readable-bad);
	}
	.wrong .dot {
		background: var(--bad);
	}
	@media (forced-colors: active) {
		.dot {
			background: CanvasText;
		}
	}
</style>
