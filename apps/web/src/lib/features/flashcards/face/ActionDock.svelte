<script lang="ts">
	// The actions docked at the bottom (#101; v0.11.0 Session board): before the answer the card's one 52px primary
	// across the width, after it the grade row; the key map under them on a wide screen. Sticky at the viewport's
	// bottom; a --hair line shows only while content scrolls under it.
	import type { Snippet } from 'svelte';
	import Button from '#lib/ui/Button.svelte';
	import { useCardFace } from './cardFace.svelte';

	// `aux` (#131): the session's Back controls, beside the actions.
	let { done, grades, aux, keys }: { done: boolean; grades?: Snippet; aux?: Snippet; keys: string } = $props();

	const face = useCardFace();
	let sentinel = $state<HTMLElement>();
	let under = $state(false);
	let primaryElement = $state<HTMLElement>();

	// The card's own keyboard focus fallback (WordSaladBoard): the docked
	// Check is where Enter should land once the last tile is placed.
	$effect(() => {
		face.primaryElement = primaryElement ?? null;
	});

	// The sentinel sits just above the dock: out of view = content is under the dock.
	$effect(() => {
		if (sentinel === undefined || typeof IntersectionObserver === 'undefined') return;
		const observer = new IntersectionObserver(([entry]) => (under = !entry.isIntersecting), {
			rootMargin: '0px 0px -1px 0px'
		});
		observer.observe(sentinel);
		return () => observer.disconnect();
	});
</script>

<div class="sentinel" bind:this={sentinel} aria-hidden="true"></div>
<div class="dock" class:under data-action-dock>
	{#if done}
		{@render grades?.()}
	{:else if face.primary !== null}
		{@const primary = face.primary}
		<div class="main">
			<Button
				variant="primary"
				wide
				disabled={primary?.disabled ?? false}
				bind:element={primaryElement}
				onclick={() => primary?.run()}
			>
				{primary?.label}
			</Button>
		</div>
	{/if}
	{#if aux}<div class="aux">{@render aux()}</div>{/if}
	<p class="keys">{keys}</p>
</div>

<style>
	/* The Back row keeps a plain button's height even while it is empty (the first card has nothing to go back to),
	   so the main action does not jump up once it appears. */
	.aux {
		min-height: var(--hit);
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.sentinel {
		height: 1px;
	}
	.dock {
		position: sticky;
		bottom: var(--bottom-bar-space, 0px);
		display: grid;
		gap: var(--space-2);
		width: 100%;
		padding-top: var(--space-3);
		padding-bottom: calc(var(--space-5) + var(--bottom-safe-pad));
		background: var(--panel);
		border-top: 1px solid transparent;
	}
	.dock.under {
		border-top-color: var(--hair);
	}
	.keys {
		margin: 0;
		text-align: center;
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}
	@media (max-width: 30rem) {
		.keys {
			display: none;
		}
	}
</style>
