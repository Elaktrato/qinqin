<script lang="ts">
	// The stage totals (v0.11.0 design §9, Main board "What you're studying"; #358): the five study stages side by
	// side, each a short bar in its stage colour over its total (17px, 800) and its name (11px, muted). The names are
	// always there, so the colour is never alone. The counts come from the shared stage module's callers.
	//
	// API: <StageTotals counts label />
	//   counts  Record<StudiedStage, number>
	//   label   the list's accessible name
	import { formatNumber } from '#lib/i18n/format.ts';
	import { STUDIED_STAGES, stageLabel, type StudiedStage } from '#lib/stages/stages.ts';

	let { counts, label }: { counts: Readonly<Record<StudiedStage, number>>; label: string } = $props();
</script>

<ul class="stage-totals" aria-label={label}>
	{#each STUDIED_STAGES as stage (stage)}
		<li>
			<span class="bar st-{stage}" aria-hidden="true"></span>
			<span class="total">{formatNumber(counts[stage] ?? 0)}</span>
			<span class="name">{stageLabel(stage)}</span>
		</li>
	{/each}
</ul>

<style>
	.stage-totals {
		display: grid;
		grid-template-columns: repeat(5, minmax(0, 1fr));
		margin: 0;
		padding: var(--space-3) 0 var(--space-1);
		list-style: none;
	}
	li {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-1);
		min-width: 0;
	}
	.bar {
		width: 1.125rem;
		height: 6px;
		border-radius: 999px;
	}
	.total {
		font-size: var(--font-size-m);
		font-weight: var(--weight-heavy);
		font-variant-numeric: tabular-nums;
	}
	.name {
		max-width: 100%;
		overflow-wrap: anywhere;
		text-align: center;
		font-size: var(--font-size-xs);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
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
