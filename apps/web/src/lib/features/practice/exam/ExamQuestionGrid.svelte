<script lang="ts">
	// The question list: one numbered square per question, filled when answered, a warm ring when flagged, the open
	// screen's outlined; each square says its state in its name, never colour alone.
	import { t } from '#lib/i18n/index.ts';
	import type { ExamAnswer } from './pack';

	let {
		questions,
		answers,
		flagged,
		current = [],
		onpick
	}: {
		/** The questions to show, with their number in the exam (from 0). */
		questions: readonly { id: string; n: number }[];
		answers: Readonly<Record<string, ExamAnswer>>;
		flagged: readonly string[];
		current?: readonly number[];
		onpick: (n: number) => void;
	} = $props();
</script>

<ul class="grid">
	{#each questions as { id, n } (id)}
		{@const done = Object.hasOwn(answers, id)}
		{@const flag = flagged.includes(id)}
		<li>
			<button
				type="button"
				class:done
				class:flag
				aria-current={current.includes(n) ? 'step' : undefined}
				aria-label={done
					? t(flag ? 'practice.exam.grid.answeredFlagged' : 'practice.exam.grid.answered', { n: n + 1 })
					: t(flag ? 'practice.exam.grid.openFlagged' : 'practice.exam.grid.open', { n: n + 1 })}
				onclick={() => onpick(n)}
			>
				{n + 1}
			</button>
		</li>
	{/each}
</ul>

<style>
	.grid {
		list-style: none;
		margin: var(--space-2) 0 var(--space-4);
		padding: 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(2.75rem, 1fr));
		gap: var(--space-2);
	}
	button {
		width: 100%;
		aspect-ratio: 1;
		min-height: 2.75rem;
		border: 1px solid var(--line);
		border-radius: var(--radius);
		background: transparent;
		color: var(--text);
		font: inherit;
		font-weight: var(--weight-bold);
		font-variant-numeric: tabular-nums;
		cursor: pointer;
	}
	button:hover {
		background: var(--raised);
	}
	button.done {
		background: var(--accent);
		border-color: var(--accent);
		color: var(--on-accent);
	}
	button.flag {
		outline: var(--outline-width) solid var(--warn);
		outline-offset: 1px;
	}
	button[aria-current='step'] {
		outline: 2px solid var(--text);
		outline-offset: 2px;
	}
	button:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
</style>
