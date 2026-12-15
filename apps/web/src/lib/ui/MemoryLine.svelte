<script lang="ts">
	// Memory over time (v0.11.0 design §6, §9; CharStats board, #399): one series, 0–100, drawn as an accent line
	// over a soft area, oldest first, evenly spaced; a lapse (an Again) is a ring on the line in --bad. One image with
	// the caller's summary as its name ("Memory rose from 20 to 86 percent, 2 lapses"); the shape is decoration.
	//
	// API: <MemoryLine points label />
	//   points  { value: 0–100, lapse? }[], oldest first (one point draws a dot)
	//   label   the accessible summary in words
	let { points, label }: { points: { value: number; lapse?: boolean }[]; label: string } = $props();

	const W = 326;
	const H = 96;
	const PAD = 8;
	const xy = $derived(
		points.map((p, i) => {
			const v = Math.max(0, Math.min(100, p.value)) / 100;
			const x = points.length === 1 ? W / 2 : Math.round((i / (points.length - 1)) * W);
			return { x, y: Math.round(H - PAD - v * (H - 2 * PAD)), lapse: p.lapse === true };
		})
	);
	const line = $derived(xy.map((p, i) => `${i ? 'L' : 'M'}${p.x} ${p.y}`).join(' '));
	const area = $derived(xy.length > 1 ? `${line} L${W} ${H} L0 ${H} Z` : '');
</script>

<svg class="memory-line" viewBox="0 0 {W} {H}" role="img" aria-label={label}>
	{#if area}<path class="area" d={area} />{/if}
	{#if xy.length > 1}<path class="line" d={line} />{/if}
	{#each xy as p, i (i)}
		{#if p.lapse}<circle class="lapse" cx={p.x} cy={p.y} r="4" />{:else if xy.length === 1}<circle
				class="dot"
				cx={p.x}
				cy={p.y}
				r="4"
			/>{/if}
	{/each}
</svg>

<style>
	.memory-line {
		display: block;
		width: 100%;
		height: auto;
		overflow: visible;
	}
	.area {
		fill: var(--selected-wash);
	}
	.line {
		fill: none;
		stroke: var(--accent);
		stroke-width: 2.5;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	.lapse {
		fill: var(--panel);
		stroke: var(--bad);
		stroke-width: 2;
	}
	.dot {
		fill: var(--accent);
	}
	@media (forced-colors: active) {
		.line,
		.lapse {
			stroke: CanvasText;
		}
		.area {
			fill: none;
		}
	}
</style>
