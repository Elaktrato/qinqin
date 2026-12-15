<script module lang="ts">
	/** niceMax: the top of the scale, the smallest 1, 2 or 5 × 10ⁿ at or above the largest value (at least 10, so the
	 *  middle value is a whole number). */
	export function niceMax(value: number): number {
		if (!Number.isFinite(value) || value <= 10) return 10;
		const power = 10 ** Math.floor(Math.log10(value));
		for (const step of [1, 2, 5, 10]) if (step * power >= value) return step * power;
		return 10 * power;
	}
</script>

<script lang="ts">
	// A trend line (v0.11.0 design §6, §9; the Progress board's "Reviews"): one series of daily counts, oldest first,
	// as an accent line over a soft area on a hair grid with its top and middle values, a dashed line at the average,
	// the last day marked. One series, so no legend: the heading names it. An image whose name the caller gives in
	// words ("Reviews a day over 30 days, from 0 to 81, 46 on average"); each day has a title (hover) with its words.
	//
	// API: <TrendLine points label average? />
	//   points   { value, tip }[] — oldest first; tip is the day's words ("3 Dec: 41 reviews")
	//   average  draws the dashed average line
	//   label    the accessible summary
	import { formatNumber } from '#lib/i18n/format.ts';

	let { points, label, average }: { points: { value: number; tip: string }[]; label: string; average?: number } =
		$props();

	const max = $derived(niceMax(Math.max(0, ...points.map((p) => p.value))));
	// The plot in a 100 × 100 box, stretched to the width; 10 % room on top for the values.
	const y = (v: number): number => 100 - (Math.max(0, Math.min(v, max)) / max) * 90;
	const x = (i: number): number => (points.length <= 1 ? 50 : (i / (points.length - 1)) * 100);
	const line = $derived(
		points.map((p, i) => `${i ? 'L' : 'M'}${x(i).toFixed(2)} ${y(p.value).toFixed(2)}`).join(' ')
	);
	const area = $derived(points.length > 1 ? `${line} L100 100 L0 100 Z` : '');
	const last = $derived(
		points.length > 0 ? { x: x(points.length - 1), y: y(points[points.length - 1].value) } : null
	);
	const width = $derived(points.length > 0 ? 100 / points.length : 100);
</script>

<div class="trend" role="img" aria-label={label}>
	<svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
		<path class="grid" d="M0 10H100M0 55H100M0 100H100" vector-effect="non-scaling-stroke" />
		{#if area}<path class="area" d={area} />{/if}
		{#if average !== undefined && average > 0}
			<path class="average" d="M0 {y(average).toFixed(2)}H100" vector-effect="non-scaling-stroke" />
		{/if}
		{#if points.length > 1}<path class="line" d={line} vector-effect="non-scaling-stroke" />{/if}
		{#each points as p, i (i)}
			<rect class="hit" x={Math.max(0, x(i) - width / 2)} y="0" {width} height="100"><title>{p.tip}</title></rect>
		{/each}
	</svg>
	<span class="tick top" aria-hidden="true">{formatNumber(max)}</span>
	<span class="tick mid" aria-hidden="true">{formatNumber(max / 2)}</span>
	{#if last !== null}
		<span class="last" aria-hidden="true" style:left="{last.x}%" style:top="{last.y}%"></span>
	{/if}
</div>

<style>
	.trend {
		position: relative;
		height: 110px;
	}
	svg {
		display: block;
		width: 100%;
		height: 100%;
		overflow: visible;
	}
	.grid {
		fill: none;
		stroke: var(--hair);
		stroke-width: 1;
	}
	.area {
		fill: var(--selected-wash);
	}
	.average {
		stroke: color-mix(in srgb, var(--muted) 60%, transparent);
		stroke-width: 1;
		stroke-dasharray: 3 4;
	}
	.line {
		fill: none;
		stroke: var(--accent);
		stroke-width: 2;
		stroke-linejoin: round;
		stroke-linecap: round;
	}
	.hit {
		fill: transparent;
	}
	.tick {
		position: absolute;
		right: 0;
		font-size: var(--font-size-xs);
		line-height: 1;
		color: var(--readable-muted);
		transform: translateY(-120%);
	}
	.top {
		top: 10%;
	}
	.mid {
		top: 55%;
	}
	.last {
		position: absolute;
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--accent);
		outline: 2px solid var(--panel);
		transform: translate(-50%, -50%);
	}
	@media (forced-colors: active) {
		.line,
		.grid,
		.average {
			stroke: CanvasText;
		}
		.area {
			fill: none;
		}
		.last {
			background: CanvasText;
		}
	}
</style>
