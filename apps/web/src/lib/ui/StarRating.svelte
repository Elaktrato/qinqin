<script lang="ts">
	// Stars (v0.11.0 design §5, §9; DeckShared board, #364): a rating out of five. Two forms from one part:
	//   a choice (`onchange`): a radio group of five 44px stars — the chosen one and those before it filled in the
	//     accent, the rest an outline (the shape says it, not only the colour); arrow keys move and choose (WAI-ARIA
	//     radio group), each star named ("4 stars");
	//   a display (no `onchange`): the stars filled to `value` (rounded to a half), one image named by `label`.
	//
	// API: <StarRating label value starLabel? onchange? disabled? />
	//   value      the stars (0: none chosen); a display reads a fraction ("4.6")
	//   starLabel  (n) => a star's accessible name, for the choice (t(…) "{count} stars")
	//   onchange   called with the chosen stars; makes it a choice
	import Icon from './Icon.svelte';

	let {
		label,
		value,
		starLabel,
		onchange,
		disabled = false
	}: {
		label: string;
		value: number;
		starLabel?: (n: number) => string;
		onchange?: (n: number) => void;
		disabled?: boolean;
	} = $props();

	const STARS = [1, 2, 3, 4, 5];
	const shown = $derived(Math.round(Math.max(0, Math.min(5, Number.isFinite(value) ? value : 0)) * 2) / 2);
	let group = $state<HTMLElement | undefined>(undefined);

	function key(e: KeyboardEvent, n: number): void {
		if (!onchange || disabled) return;
		const rtl = group ? getComputedStyle(group).direction === 'rtl' : false;
		let next: number;
		if (e.key === 'ArrowRight' || e.key === 'ArrowUp') next = rtl && e.key === 'ArrowRight' ? n - 1 : n + 1;
		else if (e.key === 'ArrowLeft' || e.key === 'ArrowDown') next = rtl && e.key === 'ArrowLeft' ? n + 1 : n - 1;
		else if (e.key === 'Home') next = 1;
		else if (e.key === 'End') next = 5;
		else return;
		e.preventDefault();
		next = next < 1 ? 5 : next > 5 ? 1 : next;
		onchange(next);
		(group?.querySelector(`[data-star="${next}"]`) as HTMLElement | null)?.focus();
	}
</script>

{#if onchange}
	<div class="stars choice" role="radiogroup" aria-label={label} bind:this={group}>
		{#each STARS as n (n)}
			<button
				type="button"
				class="star"
				class:on={n <= value}
				role="radio"
				data-star={n}
				aria-checked={value === n}
				aria-label={starLabel ? starLabel(n) : String(n)}
				tabindex={value === n || (value < 1 && n === 1) ? 0 : -1}
				{disabled}
				onclick={() => onchange(n)}
				onkeydown={(e) => key(e, n)}
			>
				<Icon name="star" size={24} />
			</button>
		{/each}
	</div>
{:else}
	<span class="stars display" role="img" aria-label={label}>
		{#each STARS as n (n)}
			<span class="mark" class:on={n <= shown} class:half={n - 0.5 === shown} aria-hidden="true">
				<Icon name="star" size={14} />
			</span>
		{/each}
	</span>
{/if}

<style>
	.stars {
		display: inline-flex;
		align-items: center;
	}
	.choice {
		gap: 0;
	}
	.star {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 44px;
		height: 44px;
		padding: 0;
		border: 0;
		border-radius: 50%;
		background: transparent;
		color: var(--readable-muted);
		cursor: pointer;
	}
	.star:focus-visible {
		outline: var(--focus-ring);
		outline-offset: calc(-1 * var(--focus-ring-offset));
	}
	.star:disabled {
		cursor: default;
	}
	.star.on,
	.mark.on {
		color: var(--reading-accent);
	}
	.star.on :global(svg),
	.mark.on :global(svg) {
		fill: currentColor;
	}
	.display {
		gap: 0;
		color: var(--readable-muted);
	}
	.mark {
		display: inline-flex;
	}
	.mark.half {
		color: var(--reading-accent);
	}
	.mark.half :global(svg) {
		fill: color-mix(in srgb, currentColor 50%, transparent);
	}
</style>
