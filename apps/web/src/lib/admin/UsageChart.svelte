<script lang="ts">
	// One bar a day of a usage window, scaled to its busiest day (the admin dashboard and a group's dashboard). A list
	// the screen reader reads day by day; the bars only repeat each item's label.
	import type { UsageBar } from './dashboardView';

	interface Props {
		bars: readonly UsageBar[];
		/** The list's accessible name: the metric shown. */
		label: string;
		testid?: string;
	}

	let { bars, label, testid }: Props = $props();
</script>

<ol class="chart" style:--days={bars.length} data-testid={testid} aria-label={label}>
	{#each bars as b (b.day)}
		<li title={b.label}>
			<span class="bar" class:some={b.value > 0} style:height="{Math.max(b.height * 100, 1)}%"></span>
			<span class="visually-hidden">{b.label}</span>
		</li>
	{/each}
</ol>

<style>
	.chart {
		list-style: none;
		margin: var(--space-2) 0 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(var(--days), minmax(0, 1fr));
		gap: 1px;
		align-items: end;
		height: 6rem;
		border-bottom: 1px solid var(--line);
	}
	.chart li {
		height: 100%;
		display: flex;
		align-items: end;
	}
	.bar {
		display: block;
		width: 100%;
		background: var(--line);
		border-radius: 2px 2px 0 0;
	}
	.bar.some {
		background: var(--accent);
	}
	@media (forced-colors: active) {
		.bar.some {
			background: CanvasText;
		}
	}
</style>
