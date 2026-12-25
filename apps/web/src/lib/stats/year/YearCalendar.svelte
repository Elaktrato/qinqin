<script lang="ts">
	// The year day by day (Progress → Your year): one column a week, Monday on top, each day shaded by the picked
	// measure relative to the year's best day (yearSeries.ts yearCalendar), a vacation day hatched, a day still to come
	// empty. Pointing at or tapping a day says it in the line above; the grid is a slider over the days (Up and Down
	// a day, Left and Right a week, Escape clears) whose value text is that line.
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

	function move(days: number): void {
		const list = cells;
		if (list.length === 0) return;
		const from = picked === null ? null : list.findIndex((c) => c.date === picked);
		if (from === null || from < 0) {
			const counted = list.filter((c) => c.level !== null);
			picked = (counted[counted.length - 1] ?? list[0]).date;
			return;
		}
		picked = list[Math.max(0, Math.min(list.length - 1, from + days))].date;
	}

	function onkeydown(event: KeyboardEvent): void {
		const steps: Record<string, number> = { ArrowDown: 1, ArrowUp: -1, ArrowRight: 7, ArrowLeft: -7 };
		if (event.key in steps) {
			event.preventDefault();
			move(steps[event.key]);
		} else if (event.key === 'Escape' && picked !== null) {
			event.preventDefault();
			picked = null;
		}
	}

	function pointAt(event: PointerEvent): void {
		const target = (event.target as HTMLElement | null)?.closest('[data-date]');
		const date = target?.getAttribute('data-date');
		if (date) picked = date;
	}
</script>

<div class="year-calendar">
	<p class="readout" aria-hidden="true">{line}</p>
	<div class="scroll">
		<div
			class="grid"
			role="slider"
			aria-label={label}
			aria-valuemin={cells.length === 0 ? 0 : 1}
			aria-valuemax={cells.length}
			aria-valuenow={current === null ? undefined : cells.indexOf(current) + 1}
			aria-valuetext={line}
			tabindex="0"
			style:--weeks={weeks.length}
			onpointerdown={pointAt}
			onpointermove={(e) => {
				if (e.pointerType === 'mouse') pointAt(e);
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
							data-date={cell.date}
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
		touch-action: pan-x pan-y;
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
