<script lang="ts">
	// Day bars (v0.11.0 design §6, §9; the WeekReview board): one bar a day of one series, scaled to the busiest day,
	// in the stage scale's Young (the lighter accent) with today in the accent; a day with nothing is a --hair stub, a
	// day to come has no bar. The weekday under each bar, today's in the accent and bold. A list the screen reader
	// reads day by day (each item's words are the caller's `tip`, "Monday: 32 points"); the bars only repeat them.
	//
	// API: <DayBars days label />
	//   days   { key, label, tip, value, today?, future? }[] — label is the axis text ("Mon"), tip the day in words
	//   label  the list's accessible name ("Activity this week by day")
	type Day = { key: string; label: string; tip: string; value: number; today?: boolean; future?: boolean };
	let { days, label }: { days: Day[]; label: string } = $props();

	const max = $derived(Math.max(1, ...days.map((d) => (d.future ? 0 : d.value))));
	const height = (d: Day): string => `${Math.max(3, (d.value / max) * 100)}%`;
</script>

<ol class="day-bars" aria-label={label} style:--days={days.length}>
	{#each days as day (day.key)}
		<li class:today={day.today} title={day.tip}>
			<span class="track" aria-hidden="true">
				{#if !day.future}<span class="bar" class:none={day.value <= 0} style:height={height(day)}></span>{/if}
			</span>
			<span class="name" aria-hidden="true">{day.label}</span>
			<span class="visually-hidden">{day.tip}</span>
		</li>
	{/each}
</ol>

<style>
	.day-bars {
		display: grid;
		grid-template-columns: repeat(var(--days, 7), minmax(0, 1fr));
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: flex;
		flex-direction: column;
		align-items: stretch;
		gap: var(--space-2);
		min-width: 0;
	}
	.track {
		display: flex;
		flex-direction: column;
		justify-content: flex-end;
		height: 140px;
		border-bottom: 1px solid var(--line);
	}
	.bar {
		display: block;
		border-radius: calc(var(--radius) * 0.6) calc(var(--radius) * 0.6) calc(var(--radius) * 0.2)
			calc(var(--radius) * 0.2);
		background: var(--stage-young);
	}
	.today .bar {
		background: var(--accent);
	}
	.bar.none {
		background: var(--hair);
	}
	.name {
		text-align: center;
		font-size: var(--font-size-xs);
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.today .name {
		color: var(--reading-accent);
		font-weight: var(--weight-heavy);
	}
	@media (forced-colors: active) {
		.bar {
			background: CanvasText;
		}
		.bar.none {
			background: GrayText;
		}
		.today .bar {
			background: Highlight;
		}
	}
</style>
