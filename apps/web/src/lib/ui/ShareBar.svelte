<script lang="ts">
	// A share bar (v0.11.0 design §6, §9; the Progress board's "Time this week"): one 12px bar split into up to four
	// series in the chart colours (--chart-1…4, fixed order), 2px between the parts, and its legend under it: each
	// series' swatch, name and value in words. The legend is the text; the bar repeats it (never colour alone).
	//
	// API: <ShareBar parts label />
	//   parts  { label, value, text }[] — value sizes the part, text is what the legend says ("1 h 58 min"); in order,
	//          the first in --chart-1; parts with no value take no room and stay out of the legend
	//   label  the legend list's accessible name ("Time this week by area")
	type Part = { label: string; value: number; text: string };
	let { parts, label }: { parts: Part[]; label: string } = $props();

	const shown = $derived(
		parts
			.slice(0, 4)
			.map((p, i) => ({ ...p, tone: i + 1 }))
			.filter((p) => p.value > 0)
	);
	const total = $derived(shown.reduce((n, p) => n + p.value, 0));
</script>

<div class="share">
	<div class="bar" aria-hidden="true">
		{#each shown as part (part.tone)}
			<span class="part c{part.tone}" style:flex-grow={part.value / total} title="{part.label}: {part.text}"
			></span>
		{/each}
	</div>
	<ul class="legend" aria-label={label}>
		{#each shown as part (part.tone)}
			<li>
				<span class="swatch c{part.tone}" aria-hidden="true"></span>
				<span class="name">{part.label}</span>
				<span class="text">{part.text}</span>
			</li>
		{/each}
	</ul>
</div>

<style>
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
	}
</style>
