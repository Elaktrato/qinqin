<script lang="ts">
	// The year day by day (Progress → Your year): one column a week, Monday on top, each day shaded by the picked
	// measure relative to the year's best day (yearSeries.ts yearCalendar), a vacation day hatched, a day still to come
	// empty. Pointing at, tapping or dragging across the grid picks the day under the finger and says it in the line
	// above; the grid is a slider over the days (Right and Up a day later, Left and Down a day earlier, Page Up and
	// Page Down a week, Home and End the first and the last counted day, Escape clears). The keys stay on the counted
	// days; unpicked, the slider reports the last counted day. A mouse leaving the grid clears its pick.
	import { t } from '#lib/i18n/index.ts';
	import { formatWeekday } from '#lib/i18n/format.ts';
	import type { CalendarCell } from './yearSeries';
	import { dayName, monthName } from './yearText';

	let {
		weeks,
		label,
		caption,
		valueText
	}: {
		weeks: (CalendarCell | null)[][];
		label: string;
		caption: string;
		valueText: (value: number) => string;
	} = $props();

	let picked = $state<string | null>(null);
	const cells = $derived(weeks.flat().filter((c): c is CalendarCell => c !== null));
	const byDate = $derived(new Map(cells.map((c) => [c.date, c])));
	const current = $derived(picked === null ? null : (byDate.get(picked) ?? null));
	const line = $derived(current === null ? caption : tip(current));
	/** The counted days (up to today while the year runs): the slider's range. */
	const counted = $derived(cells.filter((c) => c.level !== null));
	/** The last counted day: what the slider reports unpicked, and where the keys start. */
	const lastCounted = $derived(counted.at(-1) ?? null);
	const pickedIndex = $derived(current === null ? -1 : counted.indexOf(current));

	function tip(cell: CalendarCell): string {
		const day = `${formatWeekday(cell.date, 'short')} ${dayName(cell.date)}`;
		if (cell.level === null) return t('stats.year.calendar.later', { day });
		if (cell.vacation && cell.value <= 0) return t('stats.year.calendar.vacation', { day });
		return t('stats.year.tip', { when: day, value: valueText(cell.value) });
	}

	const months = $derived(
		weeks.map((week, i) => {
			const firstOfMonth = week.find((c) => c !== null && c.date.endsWith('-01'));
			return firstOfMonth ? { i, name: monthName(firstOfMonth!.date, 'short') } : null;
		})
	);

	/** The keys walk the counted days, from the picked one or else from the last counted day the slider reports. */
	function move(days: number): void {
		const n = counted.length;
		if (n === 0) return;
		const from = pickedIndex >= 0 ? pickedIndex : n - 1;
		picked = counted[Math.max(0, Math.min(n - 1, from + days))].date;
	}

	function onkeydown(event: KeyboardEvent): void {
		const steps: Record<string, number> = {
			ArrowRight: 1,
			ArrowUp: 1,
			ArrowLeft: -1,
			ArrowDown: -1,
			PageUp: 7,
			PageDown: -7
		};
		if (event.key in steps) {
			event.preventDefault();
			move(steps[event.key]);
		} else if (event.key === 'Home' || event.key === 'End') {
			event.preventDefault();
			const day = event.key === 'Home' ? counted[0] : lastCounted;
			if (day) picked = day.date;
		} else if (event.key === 'Escape' && picked !== null) {
			event.preventDefault();
			picked = null;
		}
	}

	let grid: HTMLElement | undefined = $state();

	/** The day under the pointer, from its place in the grid (weeks across, Monday to Sunday down), gaps included. */
	function pointAt(event: PointerEvent): void {
		if (grid === undefined || weeks.length === 0) return;
		const box = grid.getBoundingClientRect();
		if (box.width <= 0 || box.height <= 0) return;
		const w = Math.max(
			0,
			Math.min(weeks.length - 1, Math.floor(((event.clientX - box.left) / box.width) * weeks.length))
		);
		const d = Math.max(0, Math.min(6, Math.floor(((event.clientY - box.top) / box.height) * 7)));
		const cell = weeks[w][d];
		if (cell !== null) picked = cell.date;
	}
</script>

<div class="year-calendar">
	<p class="readout" aria-hidden="true">{line}</p>
	<div class="scroll">
		<div
			class="grid"
			role="slider"
			aria-label={label}
			aria-valuemin={counted.length === 0 ? 0 : 1}
			aria-valuemax={counted.length}
			aria-valuenow={pickedIndex >= 0 ? pickedIndex + 1 : counted.length}
			aria-valuetext={current === null && lastCounted !== null ? tip(lastCounted) : line}
			tabindex="0"
			style:--weeks={weeks.length}
			bind:this={grid}
			onpointerdown={pointAt}
			onpointermove={(e) => {
				if (e.pointerType === 'mouse' || e.buttons > 0) pointAt(e);
			}}
			onpointerleave={(e) => {
				if (e.pointerType === 'mouse') picked = null;
			}}
			{onkeydown}
		>
			{#each weeks as week, w (w)}
				{#each week as cell, d (d)}
					{#if cell === null}
						<span class="cell out" aria-hidden="true"></span>
					{:else}
						<span
							class="cell l{cell.level ?? 'x'}"
							class:vacation={cell.vacation}
							class:picked={cell.date === picked}
							aria-hidden="true"
						></span>
					{/if}
				{/each}
			{/each}
		</div>
		<div class="months" aria-hidden="true" style:--weeks={weeks.length}>
			{#each months as m, i (i)}
				{#if m}<span style:--i={m.i}>{m.name}</span>{/if}
			{/each}
		</div>
	</div>
	<p class="legend" aria-hidden="true">
		<span>{t('stats.activity.less')}</span>
		{#each [0, 1, 2, 3, 4] as level (level)}<span class="cell l{level}"></span>{/each}
		<span>{t('stats.activity.more')}</span>
	</p>
</div>

<style>
	.year-calendar {
		display: grid;
		gap: var(--space-2);
	}
	.readout {
		margin: 0;
		min-height: 1.4em;
		font-size: var(--font-size-label);
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
	}
	.scroll {
		padding-bottom: var(--space-1);
	}
	.grid {
		display: grid;
		grid-auto-flow: column;
		grid-template-rows: repeat(7, 1fr);
		grid-template-columns: repeat(var(--weeks), minmax(0, 1fr));
		gap: calc(var(--space-1) / 4);
		touch-action: pan-y;
		border-radius: calc(var(--radius) * 0.3);
	}
	.grid:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.cell {
		display: block;
		aspect-ratio: 1;
		border-radius: calc(var(--radius) * 0.2);
		background: var(--hair);
	}
	.cell.out,
	.cell.lx {
		background: transparent;
	}
	.cell.lx {
		outline: 1px solid var(--hair);
		outline-offset: -1px;
	}
	.cell.l1 {
		background: var(--accent-14);
	}
	.cell.l2 {
		background: var(--accent-32);
	}
	.cell.l3 {
		background: var(--accent-58);
	}
	.cell.l4 {
		background: var(--accent);
	}
	.cell.vacation.l0 {
		background: repeating-linear-gradient(45deg, var(--hair) 0 2px, transparent 2px 4px);
	}
	.cell.picked {
		outline: 2px solid var(--text);
		outline-offset: -1px;
	}
	.months {
		position: relative;
		height: 1.2em;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	.months span {
		position: absolute;
		left: calc(var(--i) / var(--weeks) * 100%);
		white-space: nowrap;
	}
	.legend {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: calc(var(--space-1) / 2);
		margin: 0;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	.legend .cell {
		width: 10px;
	}
	@media (forced-colors: active) {
		.cell {
			background: GrayText;
		}
		.cell.l1,
		.cell.l2,
		.cell.l3,
		.cell.l4 {
			background: CanvasText;
		}
		.cell.picked {
			outline-color: Highlight;
		}
	}
</style>
