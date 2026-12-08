<script lang="ts">
	// A meter row (v0.11.0 design §5, §6, §9; CharStats board, #399): a label, a thin bar filled to a 0–100 value in
	// its stage colour over a --hair track, and the value as text at the end (with the stage name when given): the
	// words say it, the bar repeats it. A link row when it opens something (a word's entry).
	//
	// API: <MeterRow label value stage valueText href? lang? />
	//   stage      from lib/stages (charStage, wordStage), never computed here
	//   valueText  what the end says ("88%", "88% · Mature")
	//   lang       the label's language (a word in the studied language)
	import type { Stage } from '#lib/stages/stages.ts';

	let {
		label,
		value,
		stage,
		valueText,
		href,
		lang
	}: { label: string; value: number; stage: Stage; valueText: string; href?: string; lang?: string } = $props();

	const pct = $derived(Math.max(0, Math.min(100, Math.round(Number.isFinite(value) ? value : 0))));
</script>

{#snippet inner()}
	<span class="label" {lang}>{label}</span>
	<span class="track" aria-hidden="true"><span class="fill st-{stage}" style:width="{pct}%"></span></span>
	<span class="value">{valueText}</span>
{/snippet}

{#if href}
	<a class="meter-row" {href}>{@render inner()}</a>
{:else}
	<div class="meter-row">{@render inner()}</div>
{/if}

<style>
	.meter-row {
		display: grid;
		grid-template-columns: minmax(4.5rem, auto) minmax(3rem, 1fr) auto;
		align-items: center;
		gap: var(--space-3);
		min-height: var(--row-min);
		border-bottom: 1px solid var(--hair);
		color: var(--text);
		text-decoration: none;
	}
	a.meter-row:focus-visible {
		outline: var(--focus-ring);
		outline-offset: calc(-1 * var(--focus-ring-offset));
	}
	.label {
		font-size: var(--font-size-m);
		font-weight: var(--weight-medium);
	}
	.track {
		height: 6px;
		border-radius: 999px;
		background: var(--hair);
		overflow: hidden;
	}
	.fill {
		display: block;
		height: 100%;
		border-radius: 999px;
	}
	.st-none {
		background: var(--stage-none);
	}
	.st-new {
		background: var(--stage-learning);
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
	.value {
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
		white-space: nowrap;
	}
	@media (forced-colors: active) {
		.fill {
			background: CanvasText;
		}
	}
</style>
