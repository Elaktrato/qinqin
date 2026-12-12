<script lang="ts">
	// The koi pond (v0.11.0 design §7, KoiField board): a procedural background of a few koi and still rings, very
	// low contrast, behind Study, the course and the Study all button. The same seed always draws the same pond
	// (lib/ui/water.ts pond, the board's random sequence). The koi swim slowly; `still` (the person's "Ripples and
	// movement" off) and reduced motion keep them still. The owner may supply SVG koi later: `art` takes their URLs
	// (one per colour kind, reused in turn) instead of the procedural drawing. Never announced, never in the way: a
	// band `height` px high across its parent's width, at the parent's top or bottom, behind the parent's content (the
	// parent sets `position: relative; isolation: isolate`). The koi keep their size: a wider parent gets a wider
	// pond, drawn for its measured width (the same seed and size always draw the same pond).
	//
	// `tone="on-accent"` draws the pond in the --on-accent colour for a pond inside an accent fill (the Study all
	// button, #358): koi swim in the button's own fill, so they are never behind another control.
	//
	// API: <KoiField seed count? width? height? place? still? art? tone? />
	//   seed           any number; the same seed draws the same pond
	//   count          koi, 0–24 (default 6)
	//   width          the pond's width before it is measured (default 390, the board's phone)
	//   height         the band's height in px (default 400)
	//   place          'top' (default) | 'bottom' of the parent
	//   still          no swimming
	//   art            SVG koi URLs instead of the procedural koi
	import { pond, prefersReducedMotion } from './water';

	let {
		seed,
		count = 6,
		width = 390,
		height = 400,
		place = 'top',
		still = false,
		art,
		tone = 'pond'
	}: {
		seed: number;
		count?: number;
		width?: number;
		height?: number;
		place?: 'top' | 'bottom';
		still?: boolean;
		art?: readonly string[];
		tone?: 'pond' | 'on-accent';
	} = $props();

	let box = $state<HTMLDivElement>();
	let measured = $state(0);
	$effect(() => {
		const el = box;
		if (!el || typeof ResizeObserver !== 'function') return;
		const observer = new ResizeObserver(() => (measured = Math.round(el.clientWidth)));
		observer.observe(el);
		return () => observer.disconnect();
	});
	const w = $derived(measured > 0 ? measured : width);
	const field = $derived(pond(seed, count, w, height));
	const reduced = prefersReducedMotion();
	const swim = $derived(!still && !reduced);

	// The board's drawing (64 × 96 around the koi's middle): three tails and three spot patterns.
	const TAILS = [
		'M0 22C7 28 14 36 12 46C7 42 3 37 0 33C-3 37 -7 42 -12 46C-14 36 -7 28 0 22Z',
		'M0 22C9 28 16 34 15 44C9 41 4 37 0 32C-3 38 -6 43 -10 47C-12 37 -6 28 0 22Z',
		'M0 22C6 29 10 38 6 48C4 42 2 38 0 34C-2 38 -5 43 -9 46C-11 36 -6 28 0 22Z'
	];
	const SPOTS = [
		'M-6 -24C-2 -28 5 -27 7 -22C8 -17 2 -14 -3 -15C-7 -16 -8 -21 -6 -24Z',
		'M-3 -6C2 -10 9 -6 8 0C7 6 1 8 -4 5C-8 2 -7 -3 -3 -6Z',
		'M2 -26C6 -26 9 -22 8 -18C5 -16 1 -18 0 -22C0 -24 1 -26 2 -26Z M-8 4C-4 1 1 4 0 9C-2 13 -7 12 -9 9C-10 7 -10 5 -8 4Z'
	];
	const FINS = 'M9 -8C18 -7 23 -1 21 3C16 1 12 -3 9 -2Z M-9 -8C-18 -7 -23 -1 -21 3C-16 1 -12 -3 -9 -2Z';
	const BODY = 'M0 -32C10 -30 13 -14 11 0C9 12 5 20 0 26C-5 20 -9 12 -11 0C-13 -14 -10 -30 0 -32Z';
</script>

<div
	class="koi-field {place}"
	class:on-accent={tone === 'on-accent'}
	class:swim
	aria-hidden="true"
	data-koi-seed={seed}
	style:height="{height}px"
	bind:this={box}
>
	<svg viewBox="0 0 {w} {height}" preserveAspectRatio="xMidYMid slice" focusable="false">
		{#each field.rings as ring, i (i)}
			<circle class="pond-ring" cx={ring.x} cy={ring.y} r={ring.d / 2} opacity={ring.opacity} />
		{/each}
		{#each field.koi as k, i (i)}
			<g
				class="koi kind-{k.kind}"
				transform="translate({k.x} {k.y}) rotate({k.rotate}) scale({k.scale}) translate(0 -8)"
				opacity={k.opacity}
			>
				<g class="body" style:--swim-duration="{k.swim.duration}s" style:--swim-delay="{k.swim.delay}s">
					{#if art && art.length > 0}
						<image href={art[k.kind % art.length]} x="-32" y="-40" width="64" height="96" />
					{:else}
						<path class="fill" d={TAILS[k.tail]} />
						<path class="fill" d={FINS} />
						<path class="fill" d={BODY} />
						<path class="spot" d={SPOTS[k.spot]} />
					{/if}
				</g>
			</g>
		{/each}
	</svg>
</div>

<style>
	.koi-field {
		position: absolute;
		left: 0;
		right: 0;
		z-index: -1;
		overflow: hidden;
		pointer-events: none;
	}
	.top {
		top: 0;
	}
	.bottom {
		bottom: 0;
	}
	svg {
		display: block;
		width: 100%;
		height: 100%;
	}
	.pond-ring {
		fill: none;
		stroke: var(--accent);
		stroke-width: 1.5;
	}
	/* The koi colours come from the theme (orange, yellow, pale; the spots in red and orange), so every theme has
	   its own pond; at 18–33 % opacity they stay in the background. */
	.kind-0 .fill {
		fill: var(--chart-2);
	}
	.kind-0 .spot {
		fill: var(--grade-again);
	}
	.kind-1 .fill {
		fill: var(--warn);
	}
	.kind-1 .spot,
	.kind-2 .spot {
		fill: var(--chart-2);
	}
	.kind-2 .fill {
		fill: var(--muted);
	}
	/* Inside an accent fill: the koi and rings in the fill's text colour at half their pond strength (the board's
	   16 % logo mark), the spots cut back to the fill, so the button's text stays clear over them. */
	.on-accent svg {
		opacity: 0.5;
	}
	.on-accent .pond-ring {
		stroke: var(--on-accent);
	}
	.on-accent .koi .fill {
		fill: var(--on-accent);
	}
	.on-accent .koi .spot {
		fill: var(--accent);
	}
	.swim .body {
		animation: koi-swim var(--swim-duration) ease-in-out var(--swim-delay) infinite alternate;
	}
	@keyframes koi-swim {
		from {
			transform: translateY(0) rotate(-3deg);
		}
		to {
			transform: translateY(-10px) rotate(3deg);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.swim .body {
			animation: none;
		}
	}
</style>
