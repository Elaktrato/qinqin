<script lang="ts">
	// A column chart to play with (Progress → Your year): one series of columns, from a handful (weekdays) to a whole
	// year of days, scaled to a nice top value with its top and middle ticks, an optional dashed average, the best
	// column in the accent and the current one outlined. Pointing at, tapping or arrowing through the chart picks a
	// column; the line above the chart says the picked column in words (its `tip`), so touch screens read values too.
	// Without a pick it says `caption`. The chart is a slider over its columns: ArrowRight/ArrowUp and ArrowLeft/
	// ArrowDown move the pick (Page Up and Page Down by 7), Home and End jump, Escape clears it; its value text is the line, so a screen reader reads
	// each column (unpicked, its value is the best column). A pick follows its column's key, not its place. Under the
	// chart, the columns' `axis` texts (give one every few columns; '' for none).
	//
	// API: <ColumnChart columns label caption format average? height? step? />
	//   columns  { key, value, tip, axis?, current? }[] — oldest first; tip says the column in words ("March: 4 h")
	//   label    the group's accessible name ("Study time by month")
	//   caption  the line's words while nothing is picked ("Best month: March, 4 h")
	//   format   writes a tick value (a count or a duration)
	//   average  draws the dashed average line
	//   height   the plot's height in px (default 160)
	//   step     the unit the scale's top is a round number of (60 for seconds shown in minutes; default 1)

	/** niceTop: the smallest 1, 2 or 5 × 10ⁿ steps at or above the largest value (one step for nothing). */
	function niceTop(value: number, step: number): number {
		const v = value / step;
		if (!Number.isFinite(v) || v <= 1) return step;
		const power = 10 ** Math.floor(Math.log10(v));
		for (const m of [1, 2, 5, 10]) if (m * power >= v) return m * power * step;
		return 10 * power * step;
	}

	type Column = { key: string; value: number; tip: string; axis?: string; current?: boolean };
	let {
		columns,
		label,
		caption,
		format,
		average,
		height = 160,
		step = 1
	}: {
		columns: Column[];
		label: string;
		caption: string;
		format: (value: number) => string;
		average?: number;
		height?: number;
		step?: number;
	} = $props();

	// The picked column's key, so a pick never moves to another column when the columns change.
	let pickedKey = $state<string | null>(null);
	let plot: HTMLElement | undefined = $state();

	const top = $derived(niceTop(Math.max(0, ...columns.map((c) => c.value)), step));
	const bestIndex = $derived.by(() => {
		let best = -1;
		columns.forEach((c, i) => {
			if (c.value > 0 && (best < 0 || c.value > columns[best].value)) best = i;
		});
		return best;
	});
	const pick = $derived.by(() => {
		if (pickedKey === null) return null;
		const i = columns.findIndex((c) => c.key === pickedKey);
		return i < 0 ? null : i;
	});
	const setPick = (i: number | null): void => {
		pickedKey = i === null ? null : (columns[i]?.key ?? null);
	};
	const line = $derived(pick === null ? caption : columns[pick].tip);
	const dense = $derived(columns.length > 60);
	const pct = (v: number): number => (Math.max(0, Math.min(v, top)) / top) * 90;

	function indexAt(clientX: number): number | null {
		if (plot === undefined || columns.length === 0) return null;
		const box = plot.getBoundingClientRect();
		if (box.width <= 0) return null;
		const i = Math.floor(((clientX - box.left) / box.width) * columns.length);
		return Math.max(0, Math.min(columns.length - 1, i));
	}

	function onpointer(event: PointerEvent): void {
		const i = indexAt(event.clientX);
		if (i !== null) setPick(i);
	}

	function onkeydown(event: KeyboardEvent): void {
		const n = columns.length;
		if (n === 0) return;
		// Unpicked, the slider reports the best column: the keys move from there.
		const from = pick ?? (bestIndex >= 0 ? bestIndex : n - 1);
		const steps: Record<string, number> = {
			ArrowRight: 1,
			ArrowUp: 1,
			ArrowLeft: -1,
			ArrowDown: -1,
			PageUp: 7,
			PageDown: -7
		};
		let next: number | null = null;
		if (event.key in steps) next = Math.max(0, Math.min(n - 1, from + steps[event.key]));
		else if (event.key === 'Home') next = 0;
		else if (event.key === 'End') next = n - 1;
		else if (event.key === 'Escape' && pick !== null) {
			setPick(null);
			event.preventDefault();
			return;
		}
		if (next === null) return;
		event.preventDefault();
		setPick(next);
	}
</script>

<div class="columns-chart">
	<p class="readout" aria-hidden="true">{line}</p>
	<div
		class="plot"
		role="slider"
		aria-label={label}
		aria-valuemin={columns.length === 0 ? 0 : 1}
		aria-valuemax={columns.length}
		aria-valuenow={(pick ?? (bestIndex >= 0 ? bestIndex : columns.length - 1)) + 1}
		aria-valuetext={line}
		tabindex="0"
		style:height="{height}px"
		bind:this={plot}
		onpointerdown={onpointer}
		onpointermove={(e) => {
			if (e.pointerType === 'mouse' || e.buttons > 0) onpointer(e);
		}}
		onpointerleave={(e) => {
			if (e.pointerType === 'mouse') setPick(null);
		}}
		{onkeydown}
	>
		<span class="grid top-line" aria-hidden="true" style:bottom="90%"></span>
		<span class="grid mid-line" aria-hidden="true" style:bottom="45%"></span>
		<span class="tick" aria-hidden="true" style:bottom="90%">{format(top)}</span>
		<span class="tick" aria-hidden="true" style:bottom="45%">{format(top / 2)}</span>
		{#if average !== undefined && average > 0}
			<span class="average" aria-hidden="true" style:bottom="{pct(average)}%"></span>
		{/if}
		<div class="bars" class:dense aria-hidden="true">
			{#each columns as column, i (column.key)}
				<span class="slot" class:picked={pick === i}>
					<span
						class="bar"
						class:none={column.value <= 0}
						class:best={i === bestIndex}
						class:current={column.current}
						style:height={column.value > 0 ? `max(2px, ${pct(column.value)}%)` : '2px'}
					></span>
				</span>
			{/each}
		</div>
	</div>
	{#if columns.some((c) => c.axis)}
		<div class="axis" aria-hidden="true" style:--n={columns.length}>
			{#each columns as column, i (column.key)}
				{#if column.axis}<span class:first={i === 0} class:last={i === columns.length - 1} style:--i={i}>
						{column.axis}
					</span>{/if}
			{/each}
		</div>
	{/if}
</div>

<style>
	.columns-chart {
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
	.plot {
		position: relative;
		border-bottom: 1px solid var(--line);
		touch-action: pan-y;
		cursor: crosshair;
		border-radius: calc(var(--radius) * 0.3);
	}
	.plot:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.grid {
		position: absolute;
		left: 0;
		right: 0;
		border-top: 1px solid var(--hair);
	}
	.tick {
		position: absolute;
		right: 0;
		font-size: var(--font-size-xs);
		line-height: 1;
		color: var(--readable-muted);
		transform: translateY(-120%);
		z-index: 1;
	}
	.average {
		position: absolute;
		left: 0;
		right: 0;
		border-top: 1px dashed color-mix(in srgb, var(--muted) 60%, transparent);
	}
	.bars {
		position: absolute;
		inset: 0;
		display: flex;
		align-items: flex-end;
		gap: calc(var(--space-1) / 2);
	}
	.bars.dense {
		gap: 0;
	}
	.slot {
		flex: 1 1 0;
		min-width: 0;
		height: 100%;
		display: flex;
		align-items: flex-end;
		justify-content: center;
	}
	.slot.picked {
		background: var(--selected-wash);
	}
	.bar {
		display: block;
		width: 100%;
		max-width: 48px;
		border-radius: calc(var(--radius) * 0.4) calc(var(--radius) * 0.4) 0 0;
		background: var(--stage-young);
	}
	.dense .bar {
		border-radius: 0;
	}
	.bar.none {
		background: var(--hair);
	}
	.bar.best {
		background: var(--accent);
	}
	.bar.current {
		outline: 1px solid var(--accent);
	}
	.axis {
		position: relative;
		height: 1.2em;
		font-size: var(--font-size-xs);
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
	}
	.axis span {
		position: absolute;
		left: calc((var(--i) + 0.5) / var(--n) * 100%);
		transform: translateX(-50%);
		white-space: nowrap;
	}
	/* The edge labels stay inside the chart. */
	.axis span.first {
		left: 0;
		transform: none;
	}
	.axis span.last {
		left: auto;
		right: 0;
		transform: none;
	}
	@media (forced-colors: active) {
		.bar {
			background: CanvasText;
		}
		.bar.none {
			background: GrayText;
		}
		.bar.best {
			background: Highlight;
		}
		.slot.picked {
			background: Highlight;
		}
	}
</style>
