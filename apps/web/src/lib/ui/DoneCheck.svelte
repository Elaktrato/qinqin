<script lang="ts">
	// The session-done check (v0.11.0 design §7, SessionDone board): a check in the accent with two rings that ripple
	// out twice when the session ends (2.4 s each, the second 0.8 s later), then rest as a faint ring. `still` (the
	// person's "Ripples and movement" off) and reduced motion: no ripple, the faint ring only. Decorative unless it
	// has a label (the screen's title says "Done").
	//
	// API: <DoneCheck still? label? />
	import { prefersReducedMotion } from './water';

	let { still = false, label }: { still?: boolean; label?: string } = $props();

	const reduced = prefersReducedMotion();
	const play = $derived(!still && !reduced);
</script>

<span
	class="done-check"
	class:play
	role={label ? 'img' : undefined}
	aria-label={label}
	aria-hidden={label ? undefined : 'true'}
	data-animated={play ? 'true' : undefined}
>
	<span class="ring first"></span>
	<span class="ring second"></span>
	<svg
		width="44"
		height="44"
		viewBox="0 0 24 24"
		fill="none"
		stroke-width="2.2"
		stroke-linecap="round"
		stroke-linejoin="round"
	>
		<path d="M5 12.5l4.5 4.5L19 7.5" />
	</svg>
</span>

<style>
	.done-check {
		position: relative;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 5.25rem;
		height: 5.25rem;
	}
	svg {
		position: relative;
		stroke: var(--accent);
	}
	.ring {
		position: absolute;
		inset: 0;
		border: var(--outline-width) solid var(--accent);
		border-radius: 50%;
		opacity: 0.25;
	}
	.play .ring {
		animation: done-ripple 2.4s ease-out 2;
	}
	.play .second {
		animation-delay: 0.8s;
	}
	@keyframes done-ripple {
		0% {
			transform: scale(0.4);
			opacity: 0.8;
		}
		100% {
			transform: scale(1.5);
			opacity: 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.play .ring {
			animation: none;
		}
	}
</style>
