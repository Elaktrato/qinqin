<script lang="ts">
	// The key of the stage colours (v0.11.0 design §5 "stages have names in a key"; the character map, Progress): each
	// stage's short bar beside its name, from the shared stage module. A list; the bars are decoration.
	//
	// API: <StageKey stages? label? />
	//   stages  which to show (default: the five studied stages)
	//   label   the list's accessible name
	import { STUDIED_STAGES, stageLabel, type Stage } from '#lib/stages/stages.ts';

	let { stages = STUDIED_STAGES, label }: { stages?: readonly Stage[]; label?: string } = $props();
</script>

<ul class="stage-key" aria-label={label}>
	{#each stages as stage (stage)}
		<li><span class="bar st-{stage}" aria-hidden="true"></span>{stageLabel(stage)}</li>
	{/each}
</ul>

<style>
	.stage-key {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-3);
		margin: 0;
		padding: 0;
		list-style: none;
		font-size: var(--font-size-xs);
		font-weight: var(--weight-strong);
	}
	li {
		display: inline-flex;
		align-items: center;
		gap: 0.375rem;
	}
	.bar {
		box-sizing: border-box;
		width: 0.875rem;
		height: 3px;
		border-radius: 2px;
	}
	.st-none {
		border: 1px solid var(--line);
	}
	.st-new {
		background: var(--stage-new);
	}
	.st-learning {
		background: var(--stage-learning);
	}
	.st-young {
		background: var(--stage-young);
	}
	.st-mature {
		background: var(--stage-mature);
	}
	.st-mastered {
		background: var(--stage-mastered);
	}
	@media (forced-colors: active) {
		.bar {
			background: CanvasText;
		}
	}
</style>
