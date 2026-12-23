<script lang="ts">
	// The lotus (v0.11.0 design §7; the owner's drawings, #107): a study day as a lotus that opens with the day's
	// progress — the pad alone, a small closed flower, a bud, opening, in bloom; a vacation day is the moon. Petals in
	// the accent, the pad in the theme's green, the seed pod and the moon in the warning yellow, the water in the line
	// colour; depth by opacity, no outlines. Decorative unless it has a label. It does not move.
	//
	// API: <LotusMark stage? size? label? plain? />
	//   stage  the day's stage (default bloom)
	//   size   px (default 34), or a CSS length ("100%")
	//   label  the accessible name ("Today, …"); none: hidden from screen readers
	//   plain  without the soft circle behind it, which marks today
	import { LOTUS_SHAPES, lotusViewBox, type LotusStage } from './lotus';

	let {
		stage = 'bloom',
		size = 34,
		label,
		plain = false
	}: { stage?: LotusStage; size?: number | string; label?: string; plain?: boolean } = $props();

	const length = $derived(typeof size === 'number' ? `${size}px` : size);
</script>

<span
	class="lotus-mark"
	class:pool={!plain}
	style:width={length}
	style:height={length}
	data-stage={stage}
	role={label ? 'img' : undefined}
	aria-label={label}
	aria-hidden={label ? undefined : 'true'}
>
	<svg viewBox={lotusViewBox(stage)}>
		{#each LOTUS_SHAPES[stage] as shape, i (i)}
			<path class={shape.area} d={shape.d} opacity={shape.opacity} />
		{/each}
	</svg>
</span>

<style>
	.lotus-mark {
		display: inline-block;
		flex-shrink: 0;
		line-height: 0;
	}
	.pool {
		border-radius: 50%;
		background: var(--raised);
	}
	svg {
		display: block;
		width: 100%;
		height: 100%;
	}
	.petal {
		fill: var(--accent);
	}
	.pad {
		fill: var(--good);
	}
	.pod,
	.moon {
		fill: var(--warn);
	}
	.water {
		fill: var(--line);
	}
</style>
