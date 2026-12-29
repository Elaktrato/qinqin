<script lang="ts">
	// A share bar (v0.11.0 design §6, §9; the Progress board's "Time this week"): one 12px bar split into up to four
	// series in the chart colours (--chart-1…4, fixed order), 2px between the parts, and its legend under it: each
	// series' swatch, name and value in words. The legend is the text; the bar repeats it (never colour alone).
	//
	// As a pie (shape 'pie', a toggle on the Progress board): the same parts as slices of a 96px pie, clockwise
	// from 12 o'clock with a 2px panel-coloured gap between them (a small part keeps about 3 % of the circle, as a
	// bar part keeps 2px), and the legend beside it in one column.
	//
	// API: <ShareBar parts label shape? />
	//   parts  { label, value, text, colour? }[] — value sizes the part, text is what the legend says ("1 h 58 min");
	//          in order, the first in --chart-1; colour (a CSS colour, such as var(--grade-again)) instead where the
	//          parts have colours of their own (the four grades); parts with no value take no room and stay out of
	//          the legend
	//   label  the legend list's accessible name ("Time this week by area")
	//   shape  'bar' (default) or 'pie'
	import { PIE_RADIUS, pieShares, slicePath } from './pieSlice.ts';

	type Part = { label: string; value: number; text: string; colour?: string };
	let { parts, label, shape = 'bar' }: { parts: Part[]; label: string; shape?: 'bar' | 'pie' } = $props();

	const shown = $derived(
		parts
			.slice(0, 4)
			.map((p, i) => ({ ...p, tone: i + 1 }))
			.filter((p) => p.value > 0)
	);
	const total = $derived(shown.reduce((n, p) => n + p.value, 0));

	// The pie's slices (pieSlice.ts): a small part keeps a visible slice; a single part is a whole circle.
	const slices = $derived.by(() => {
		const shares = pieShares(shown.map((p) => p.value));
		let at = 0;
		return shown.map((part, i) => {
			const from = at;
			at += shares[i];
			return { ...part, d: shown.length === 1 ? null : slicePath(from, at) };
		});
	});
</script>

<div class="share" class:pie={shape === 'pie'}>
	{#if shape === 'pie'}
		<svg class="disc" viewBox="0 0 100 100" aria-hidden="true">
			{#each slices as slice (slice.tone)}
				{#if slice.d === null}
					<circle class="slice c{slice.tone}" style:fill={slice.colour} cx="50" cy="50" r={PIE_RADIUS}>
						<title>{slice.label}: {slice.text}</title>
					</circle>
				{:else}
					<path class="slice c{slice.tone}" style:fill={slice.colour} d={slice.d}>
						<title>{slice.label}: {slice.text}</title>
					</path>
				{/if}
			{/each}
		</svg>
	{:else}
		<div class="bar" aria-hidden="true">
			{#each shown as part (part.tone)}
				<span
					class="part c{part.tone}"
					style:flex-grow={part.value / total}
					style:background={part.colour}
					title="{part.label}: {part.text}"
				></span>
			{/each}
		</div>
	{/if}
	<ul class="legend" aria-label={label}>
		{#each shown as part (part.tone)}
			<li>
				<span class="swatch c{part.tone}" style:background={part.colour} aria-hidden="true"></span>
				<span class="name">{part.label}</span>
				<span class="text">{part.text}</span>
			</li>
		{/each}
	</ul>
</div>

<style>
	.pie {
		display: flex;
		align-items: center;
		gap: var(--space-4);
	}
	.disc {
		flex: none;
		display: block;
		width: 96px;
		height: 96px;
	}
	.slice {
		stroke: var(--panel);
		stroke-width: 2;
		stroke-linejoin: round;
	}
	.slice.c1 {
		fill: var(--chart-1);
	}
	.slice.c2 {
		fill: var(--chart-2);
	}
	.slice.c3 {
		fill: var(--chart-3);
	}
	.slice.c4 {
		fill: var(--chart-4);
	}
	.pie .legend {
		flex: 1 1 auto;
		grid-template-columns: minmax(0, 1fr);
		margin: 0;
	}
	.bar {
		display: flex;
		gap: calc(var(--space-1) / 2);
		height: 12px;
		border-radius: calc(var(--radius) * 0.6);
		overflow: hidden;
	}
	.part {
		flex-basis: 0;
		min-width: 2px;
	}
	.c1 {
		background: var(--chart-1);
	}
	.c2 {
		background: var(--chart-2);
	}
	.c3 {
		background: var(--chart-3);
	}
	.c4 {
		background: var(--chart-4);
	}
	.legend {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--space-1) var(--space-4);
		margin: var(--space-2) 0 0;
		padding: 0;
		list-style: none;
		font-size: var(--font-size-label);
	}
	.legend li {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-width: 0;
	}
	.swatch {
		flex: none;
		width: 10px;
		height: 10px;
		border-radius: calc(var(--radius) * 0.3);
	}
	.name {
		flex: 1 1 auto;
		min-width: 0;
		font-weight: var(--weight-strong);
		overflow-wrap: anywhere;
	}
	.text {
		flex: none;
		color: var(--readable-muted);
	}
	@media (forced-colors: active) {
		.part,
		.swatch {
			background: CanvasText;
			border: 1px solid Canvas;
		}
		.slice {
			fill: CanvasText;
			stroke: Canvas;
		}
	}
</style>
