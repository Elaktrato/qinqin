<script lang="ts">
	// Ripples on a day (v0.11.0 design §7, Main board): a small water drop in the accent with up to three rings
	// around it — one for a light day, two from a half, three for a full one; a vacation day is one dashed ring. With
	// `animate` the drop falls (0.55 s) and the rings spread from the middle out, 1.6 s each with a soft ease, after
	// `delay` (Home gives each day a random start within 3.2 s, lib/ui/water.ts rippleDelays); without it the rings
	// are still. Reduced motion: never animated, the rings drawn faintly. Decorative unless it has a label.
	//
	// API: <RippleMark strength vacation? animate? delay? size? label? />
	//   strength  0–1, how much of the day's study (0: a faint drop)
	//   delay     ms before this day starts (with animate)
	//   size      px (default 34)
	//   label     the accessible name (a day's words); none: hidden from screen readers
	import { prefersReducedMotion, rippleRings } from './water';

	let {
		strength,
		vacation = false,
		animate = false,
		delay = 0,
		size = 34,
		label
	}: {
		strength: number;
		vacation?: boolean;
		animate?: boolean;
		delay?: number;
		size?: number;
		label?: string;
	} = $props();

	const look = $derived(rippleRings(strength, vacation));
	// Read once: a mark that started still stays still.
	const reduced = prefersReducedMotion();
	const play = $derived(animate && !reduced);
	const RADII = [7.5, 11.5, 15.5] as const;
	const WIDTHS = [1.8, 1.4, 1] as const;
</script>

<svg
	class="ripple-mark"
	class:play
	class:vacation
	width={size}
	height={size}
	viewBox="0 0 34 34"
	style:--d="{Math.max(0, delay)}ms"
	role={label ? 'img' : undefined}
	aria-label={label}
	aria-hidden={label ? undefined : 'true'}
	data-animated={play ? 'true' : undefined}
>
	<circle class="drop" cx="17" cy="17" r={look.dot.r} opacity={look.dot.opacity} />
	<g class="rings">
		{#each RADII as r, i (r)}
			{#if look.rings[i] > 0}
				<circle
					class="rip rip{i + 1}"
					cx="17"
					cy="17"
					{r}
					stroke-width={WIDTHS[i]}
					opacity={look.rings[i]}
					stroke-dasharray={i === 0 && look.dashed ? '2 3' : undefined}
				/>
			{/if}
		{/each}
	</g>
</svg>

<style>
	.ripple-mark {
		display: block;
		overflow: visible;
	}
	.drop {
		fill: var(--accent);
		transform-origin: 17px 17px;
	}
	.vacation .drop {
		fill: var(--muted);
	}
	.rip {
		fill: none;
		stroke: var(--accent);
		transform-origin: 17px 17px;
	}
	.vacation .rip {
		stroke: var(--muted);
	}
	.play .drop {
		animation: water-drop 0.55s ease-out both;
		animation-delay: var(--d);
	}
	.play .rip {
		animation: water-ripple 1.6s cubic-bezier(0.1, 0.6, 0.3, 1) both;
	}
	.play .rip1 {
		animation-delay: calc(var(--d) + 0.22s);
	}
	.play .rip2 {
		animation-delay: calc(var(--d) + 0.52s);
	}
	.play .rip3 {
		animation-delay: calc(var(--d) + 0.82s);
	}
	@keyframes water-ripple {
		from {
			transform: scale(0);
		}
		to {
			transform: scale(1);
		}
	}
	@keyframes water-drop {
		0% {
			transform: scale(0);
		}
		60% {
			transform: scale(1.35);
		}
		100% {
			transform: scale(1);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.play .drop,
		.play .rip {
			animation: none;
		}
		.rings {
			opacity: 0.6;
		}
	}
</style>
