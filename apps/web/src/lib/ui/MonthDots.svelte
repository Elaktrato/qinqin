<script lang="ts">
	// The month as dots (v0.11.0 design §6, §9; the Progress board's month): seven columns, Monday first, a dot per
	// day in one hue, its size and depth by the day's share (of the goal, or its activity); a day with nothing is a
	// small --hair dot, a vacation day an outline, today has a ring; days to come and the blanks are empty. One image
	// whose name the caller gives in words ("December: goal met on 22 of 27 days"); each day has a title (hover).
	//
	// API: <MonthDots cells weekdays label />
	//   cells     { day, future, today, vacation, share (0–1), tip }[] — whole weeks, Monday first (lib/stats/overview)
	//   weekdays  the seven short weekday names, Monday first
	type Cell = { day: string | null; future: boolean; today: boolean; vacation: boolean; share: number; tip: string };
	let { cells, weekdays, label }: { cells: Cell[]; weekdays: string[]; label: string } = $props();

	const size = (share: number): number => (share <= 0 ? 6 : Math.round(10 + Math.min(1, share) * 12));
	const depth = (share: number): number => Math.round(25 + Math.min(1, share) * 75);
</script>

<div class="month" role="img" aria-label={label}>
	{#each weekdays as name, i (i)}
		<span class="weekday" aria-hidden="true">{name}</span>
	{/each}
	{#each cells as cell, i (cell.day ?? `blank-${i}`)}
		<span class="slot" aria-hidden="true" title={cell.day === null || cell.future ? undefined : cell.tip}>
			{#if cell.day !== null && !cell.future}
				{#if cell.vacation}
					<span class="dot vacation" class:today={cell.today}></span>
				{:else}
					<span
						class="dot"
						class:none={cell.share <= 0}
						class:today={cell.today}
						style:width="{size(cell.share)}px"
						style:height="{size(cell.share)}px"
						style:--depth="{depth(cell.share)}%"
					></span>
				{/if}
			{/if}
		</span>
	{/each}
</div>

<style>
	.month {
		display: grid;
		grid-template-columns: repeat(7, minmax(0, 1fr));
		gap: var(--space-1);
		justify-items: center;
	}
	.weekday {
		font-size: var(--font-size-xs);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
	}
	.slot {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 26px;
		height: 26px;
	}
	.dot {
		border-radius: 50%;
		background: color-mix(in srgb, var(--accent) var(--depth), transparent);
	}
	.dot.none {
		background: var(--hair);
	}
	.dot.vacation {
		box-sizing: border-box;
		width: 14px;
		height: 14px;
		background: transparent;
		border: var(--outline-width) solid var(--muted);
	}
	.dot.today {
		outline: var(--outline-width) solid var(--accent);
		outline-offset: 2px;
	}
	@media (forced-colors: active) {
		.dot {
			background: CanvasText;
		}
		.dot.vacation,
		.dot.none {
			background: transparent;
			border: 1px solid CanvasText;
		}
	}
</style>
