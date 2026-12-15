<script lang="ts">
	// The donut (v0.11.0 design §9; Progress overview): a 96px ring split into coloured parts in order, the rest of
	// the whole an empty --hair track, a big number (17px, 800) and a small caption inside. Colours are tokens only:
	// a stage (lib/stages) or a chart series (--chart-1…4). An image whose accessible name the caller gives in words
	// ("Characters: 412 of 900 at Mature or better"); each part also has a title (hover) with its label.
	//
	// API: <Donut segments total? value? caption? label href? size? />
	//   segments  { label, value, tone }[] — tone: a Stage or 'chart-1' … 'chart-4'
	//   total     the whole (default: the sum)
	//   value / caption  the text in the middle ("412", "of 900")
	//   href      the donut opens something (the character map)
	import type { Stage } from '#lib/stages/stages.ts';

	type Tone = Stage | 'chart-1' | 'chart-2' | 'chart-3' | 'chart-4';
	type Segment = { label: string; value: number; tone: Tone };
	let {
		segments,
		total,
		value,
		caption,
		label,
		href,
		size = 96
	}: {
		segments: Segment[];
		total?: number;
		value?: string;
		caption?: string;
		label: string;
		href?: string;
		size?: number;
	} = $props();

	const R = 38;
	const C = 2 * Math.PI * R;
	const sum = $derived(segments.reduce((n, s) => n + Math.max(0, s.value), 0));
	const whole = $derived(Math.max(total ?? sum, sum, 1));
	const arcs = $derived.by(() => {
		let at = 0;
		return segments
			.filter((s) => s.value > 0)
			.map((s) => {
				const len = (s.value / whole) * C;
				const arc = { ...s, dash: `${len.toFixed(2)} ${(C - len).toFixed(2)}`, offset: (-at).toFixed(2) };
				at += len;
				return arc;
			});
	});
</script>

{#snippet inner()}
	<svg width={size} height={size} viewBox="0 0 96 96" aria-hidden="true">
		<circle class="track" cx="48" cy="48" r={R} />
		{#each arcs as arc, i (i)}
			<circle
				class="arc t-{arc.tone}"
				cx="48"
				cy="48"
				r={R}
				stroke-dasharray={arc.dash}
				stroke-dashoffset={arc.offset}
				transform="rotate(-90 48 48)"
			>
				<title>{arc.label}</title>
			</circle>
		{/each}
	</svg>
	{#if value || caption}
		<span class="middle" aria-hidden="true">
			{#if value}<span class="value">{value}</span>{/if}
			{#if caption}<span class="caption">{caption}</span>{/if}
		</span>
	{/if}
{/snippet}

{#if href}
	<a class="donut" {href} aria-label={label} style:width="{size}px" style:height="{size}px">{@render inner()}</a>
{:else}
	<span class="donut" role="img" aria-label={label} style:width="{size}px" style:height="{size}px">
		{@render inner()}
	</span>
{/if}

<style>
	.donut {
		position: relative;
		display: inline-block;
		flex: none;
		color: var(--text);
		text-decoration: none;
	}
	.donut:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
		border-radius: 50%;
	}
	svg {
		display: block;
		width: 100%;
		height: 100%;
	}
	circle {
		fill: none;
		stroke-width: 12;
	}
	.track {
		stroke: var(--hair);
	}
	.t-none {
		stroke: var(--stage-none);
	}
	.t-new {
		stroke: var(--stage-new);
	}
	.t-learning {
		stroke: var(--stage-learning);
	}
	.t-young {
		stroke: var(--stage-young);
	}
	.t-mature {
		stroke: var(--stage-mature);
	}
	.t-mastered {
		stroke: var(--stage-mastered);
	}
	.t-chart-1 {
		stroke: var(--chart-1);
	}
	.t-chart-2 {
		stroke: var(--chart-2);
	}
	.t-chart-3 {
		stroke: var(--chart-3);
	}
	.t-chart-4 {
		stroke: var(--chart-4);
	}
	.middle {
		position: absolute;
		inset: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
	}
	.value {
		font-size: 1.0625rem;
		font-weight: var(--weight-heavy);
		line-height: var(--line-tight);
	}
	.caption {
		font-size: 0.625rem;
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
	}
	@media (forced-colors: active) {
		.track {
			stroke: GrayText;
		}
		.arc {
			stroke: CanvasText;
		}
	}
</style>
