<script lang="ts">
	// Underline toggle tabs (#487): a row of filters that each show or hide one kind of thing, several on at once
	// (the activity widget's types). The tabs' look (design §5): muted at rest, the shown ones in the text colour on
	// a 2px accent underline, a count beside the label; 44px targets. One row that scrolls sideways (scrollRow.ts),
	// with a fade on the side where more lies. A toolbar with one tab stop: Left/Right move (wrapping, mirrored in
	// right-to-left text), Home/End jump, and the focused tab comes into view; Space and Enter toggle. No scrollbar: a
	// clicked tab comes into view too.
	//
	// API: <FilterTabs label items pressed ontoggle />
	//   label     the toolbar's accessible name (t(…))
	//   items     { id, label, count?, name? }[]; name is the button's accessible name when the count needs words
	//   pressed   the ids that are on
	//   ontoggle  called with the id of the tab the person toggled
	import { tick } from 'svelte';
	import { revealIn, watchEdges } from './scrollRow';
	import { prefersReducedMotion } from './water';

	type Item = { id: string; label: string; count?: string | number; name?: string };
	let {
		label,
		items,
		pressed,
		ontoggle
	}: {
		label: string;
		items: Item[];
		pressed: readonly string[];
		ontoggle: (id: string) => void;
	} = $props();

	let row = $state<HTMLElement>();
	// The tab stop: the tab last focused (the first until then).
	let stop = $state(0);
	const at = $derived(Math.min(stop, Math.max(items.length - 1, 0)));

	$effect(() => {
		void items.length;
		if (!row) return;
		return watchEdges(row);
	});

	async function move(next: number): Promise<void> {
		stop = next;
		await tick();
		const button = row?.children[next] as HTMLElement | undefined;
		if (!row || !button) return;
		button.focus({ preventScroll: true });
		revealIn(row, button, !prefersReducedMotion());
	}

	function onkeydown(e: KeyboardEvent): void {
		const n = items.length;
		const rtl = row ? getComputedStyle(row).direction === 'rtl' : false;
		const step = { ArrowRight: rtl ? -1 : 1, ArrowLeft: rtl ? 1 : -1 }[e.key];
		let next = -1;
		if (step !== undefined) next = (at + step + n) % n;
		else if (e.key === 'Home') next = 0;
		else if (e.key === 'End') next = n - 1;
		if (next < 0) return;
		e.preventDefault();
		void move(next);
	}
</script>

<div class="rail">
	<div class="row scroll" role="toolbar" aria-label={label} bind:this={row}>
		{#each items as item, i (item.id)}
			<button
				type="button"
				class="tab"
				aria-pressed={pressed.includes(item.id)}
				aria-label={item.name}
				tabindex={i === at ? 0 : -1}
				onfocus={() => (stop = i)}
				onclick={(e) => {
					stop = i;
					if (row) revealIn(row, e.currentTarget, !prefersReducedMotion());
					ontoggle(item.id);
				}}
				{onkeydown}
			>
				{item.label}
				{#if item.count !== undefined}<span class="count">{item.count}</span>{/if}
			</button>
		{/each}
	</div>
</div>

<style>
	/* The rule is on the rail, so the row can clip (overflow) and still have the underline sit on it: the row's 1px
	   bottom padding reaches over the rule (Tabs.svelte). */
	.rail {
		border-bottom: 1px solid var(--hair);
	}
	.row.scroll {
		display: flex;
		flex-wrap: nowrap;
		gap: var(--space-4);
		overflow-x: auto;
		overflow-y: hidden;
		overscroll-behavior-x: contain;
		padding-bottom: 1px;
		margin-bottom: -1px;
		scrollbar-width: none;
		--fade-left: 0px;
		--fade-right: 0px;
		mask-image: linear-gradient(
			to right,
			transparent,
			currentColor var(--fade-left),
			currentColor calc(100% - var(--fade-right)),
			transparent
		);
	}
	.row.scroll:global([data-more-left]) {
		--fade-left: var(--space-6);
	}
	.row.scroll:global([data-more-right]) {
		--fade-right: var(--space-6);
	}
	.tab {
		position: relative;
		display: inline-flex;
		flex: none;
		align-items: center;
		min-height: var(--hit);
		padding: 0;
		border: 0;
		background: none;
		color: var(--readable-muted);
		font: inherit;
		font-size: var(--font-size-s);
		font-weight: var(--weight-medium);
		white-space: nowrap;
		cursor: pointer;
		transition: color var(--motion-fast) var(--ease-standard);
	}
	.tab:hover {
		color: var(--text);
	}
	.tab[aria-pressed='true'] {
		color: var(--text);
		font-weight: var(--weight-strong);
	}
	.tab[aria-pressed='true']::after {
		content: '';
		position: absolute;
		inset-inline: 0;
		bottom: -1px;
		height: 2px;
		background: var(--accent);
	}
	/* The row clips: the focus ring goes inside the tab. */
	.tab:focus-visible {
		outline: var(--focus-ring);
		outline-offset: calc(-1 * var(--focus-ring-offset) - 2px);
	}
	.count {
		margin-inline-start: var(--space-1);
		color: var(--readable-muted);
		font-variant-numeric: tabular-nums;
		font-weight: var(--weight-regular);
	}
	/* No scrollbar, also with a mouse: a sub-pixel overflow drew one under tabs that fit. The fade says there is
	   more; a click brings a cut-off tab into view, and the arrow keys, Shift and the wheel, or a swipe scroll. */
	.row.scroll::-webkit-scrollbar {
		display: none;
	}
	/* High contrast: no fade; the cut-off tab says there is more. */
	@media (forced-colors: active), (prefers-contrast: more) {
		.row.scroll {
			mask-image: none;
		}
	}
	@media (forced-colors: active) {
		.tab[aria-pressed='true']::after {
			background: Highlight;
		}
		.tab:focus-visible {
			outline-color: Highlight;
		}
	}
</style>
