<script lang="ts">
	// The lotus on today (v0.11.0 design §7, Main board): today's mark in a week of ripples — three petals in the
	// accent (back petals lighter, #107's rule: depth by opacity, no outlines) over a pad line in the theme's green, on
	// a soft circle. The owner's drawings (#107) replace the canvas lotus when they exist: `art` is the drawing's URL.
	// Decorative unless it has a label. It does not move.
	//
	// API: <LotusMark size? label? art? />
	//   size   px (default 34)
	//   label  the accessible name ("Today, …"); none: hidden from screen readers
	//   art    a lotus drawing (an SVG URL) instead of the canvas lotus
	let { size = 34, label, art }: { size?: number; label?: string; art?: string } = $props();
</script>

<span
	class="lotus-mark"
	style:width="{size}px"
	style:height="{size}px"
	role={label ? 'img' : undefined}
	aria-label={label}
	aria-hidden={label ? undefined : 'true'}
>
	{#if art}
		<img src={art} alt="" width={size} height={size} />
	{:else}
		<svg width={size} height={size} viewBox="0 0 34 34">
			<circle class="pool" cx="17" cy="17" r="16" />
			<path class="petal" opacity="0.95" d="M17 7C20 11 21 16 17 23C13 16 14 11 17 7Z" />
			<path class="petal" opacity="0.7" d="M8 13C12 13 15 17 17 23C12 23 8 19 8 13Z" />
			<path class="petal" opacity="0.7" d="M26 13C22 13 19 17 17 23C22 23 26 19 26 13Z" />
			<path class="pad" d="M9 25.5C14 23.5 20 23.5 25 25.5" stroke-width="2.2" stroke-linecap="round" />
		</svg>
	{/if}
</span>

<style>
	.lotus-mark {
		display: inline-block;
		flex-shrink: 0;
		line-height: 0;
	}
	.pool {
		fill: var(--raised);
	}
	.petal {
		fill: var(--accent);
	}
	.pad {
		fill: none;
		stroke: var(--good);
	}
	img {
		display: block;
	}
</style>
