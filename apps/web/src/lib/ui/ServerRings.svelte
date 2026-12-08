<script lang="ts">
	// The server screen's rings (v0.11.0 design §7, ServerEntry board): three slow rings in the line colour that
	// spread behind the logo, 4.8 s each, a third apart, for as long as the screen is open. `still` and reduced
	// motion: the rings rest faintly. The content (the logo) sits in the middle; the rings never take room or clicks.
	//
	// API: <ServerRings size? still?>{logo}</ServerRings>
	//   size  the rings' widest diameter in px (default 300)
	import type { Snippet } from 'svelte';
	import { prefersReducedMotion } from './water';

	let { size = 300, still = false, children }: { size?: number; still?: boolean; children?: Snippet } = $props();

	const reduced = prefersReducedMotion();
	const play = $derived(!still && !reduced);
</script>

<span class="server-rings" class:play data-animated={play ? 'true' : undefined}>
	<span class="rings" aria-hidden="true" style:--rings-size="{size}px">
		<span class="ring"></span>
		<span class="ring"></span>
		<span class="ring"></span>
	</span>
	<span class="content">{@render children?.()}</span>
</span>

<style>
	.server-rings {
		position: relative;
		display: inline-flex;
		align-items: center;
		justify-content: center;
	}
	.rings {
		position: absolute;
		left: 50%;
		top: 50%;
		width: 0;
		height: 0;
		pointer-events: none;
	}
	.ring {
		position: absolute;
		left: calc(var(--rings-size) / -2);
		top: calc(var(--rings-size) / -2);
		width: var(--rings-size);
		height: var(--rings-size);
		box-sizing: border-box;
		border: var(--outline-width) solid var(--line);
		border-radius: 50%;
		opacity: 0.25;
	}
	.ring:nth-child(1) {
		transform: scale(0.5);
	}
	.ring:nth-child(2) {
		transform: scale(0.8);
	}
	.ring:nth-child(3) {
		transform: scale(1.1);
	}
	.play .ring {
		opacity: 0;
		animation: server-ring 4.8s ease-out infinite;
	}
	.play .ring:nth-child(2) {
		animation-delay: 1.6s;
	}
	.play .ring:nth-child(3) {
		animation-delay: 3.2s;
	}
	@keyframes server-ring {
		0% {
			transform: scale(0.35);
			opacity: 0.7;
		}
		100% {
			transform: scale(1.6);
			opacity: 0;
		}
	}
	.content {
		position: relative;
		display: inline-flex;
	}
	@media (prefers-reduced-motion: reduce) {
		.play .ring {
			animation: none;
			opacity: 0.25;
		}
	}
</style>
