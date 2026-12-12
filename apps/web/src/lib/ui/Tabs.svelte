<script lang="ts">
	// Underline tabs (v0.11.0 design §5, §9; #355): the selected tab in the
	// accent with a 2.5px accent underline and weight 700, the rest muted at
	// 600, 44px high over a 1px --line rule; never pills. Two forms:
	//   in-page tabs (no href): the APG tabs pattern — role tablist/tab/tabpanel,
	//     automatic activation, roving tabindex, Left/Right (wrapping, mirrored
	//     in right-to-left text), Home/End;
	//   route tabs (every tab has href): a <nav> of links, the current one
	//     aria-current="page" — links that navigate are not ARIA tabs.
	//
	// API: <Tabs label tabs bind:selected? onselect? panel? fill? scroll? />
	//   label     the tablist's / nav's accessible name (t(…))
	//   tabs      { id, label, href? }[]
	//   selected  bindable id of the selected tab
	//   onselect  called with the id when the person selects a tab
	//   panel     Snippet<[id]> rendered in the tabpanel (in-page form only)
	//   fill      the tabs share the width equally (a view switch such as Progress's four views)
	//   scroll    one row that scrolls sideways instead of wrapping (#487), for a row that can be wider than a
	//             phone: the selected tab is brought into view on mount and on every change (smoothly only when
	//             motion is allowed), and a fade on the side where more lies says there is more (scrollRow.ts)
	import { tick, untrack, type Snippet } from 'svelte';
	import { revealIn, watchEdges } from './scrollRow';
	import { prefersReducedMotion } from './water';

	type Tab = { id: string; label: string; href?: string };
	let {
		label,
		tabs,
		selected = $bindable(tabs[0]?.id ?? ''),
		onselect,
		panel,
		fill = false,
		scroll = false
	}: {
		label: string;
		tabs: Tab[];
		selected?: string;
		onselect?: (id: string) => void;
		panel?: Snippet<[string]>;
		fill?: boolean;
		scroll?: boolean;
	} = $props();

	const uid = $props.id();
	const routes = $derived(tabs.length > 0 && tabs.every((tab) => tab.href));
	const tabId = (id: string) => `${uid}-tab-${id}`;
	const panelId = `${uid}-panel`;
	let list = $state<HTMLElement>();

	// The scrollable mode: the fade follows the row; the selected tab comes into view, at once on the first paint.
	$effect(() => {
		void tabs.length;
		if (!scroll || !list) return;
		return watchEdges(list);
	});
	let painted = false;
	$effect(() => {
		void selected;
		if (!scroll || !list) return;
		const item = list.querySelector<HTMLElement>('[aria-selected="true"], [aria-current="page"]');
		untrack(() => {
			if (item && list) revealIn(list, item, painted && !prefersReducedMotion());
			painted = true;
		});
	});

	async function choose(id: string, focus: boolean): Promise<void> {
		if (id !== selected) {
			selected = id;
			onselect?.(id);
		}
		if (!focus) return;
		await tick();
		document.getElementById(tabId(id))?.focus();
	}

	function onkeydown(e: KeyboardEvent): void {
		const at = tabs.findIndex((tab) => tab.id === selected);
		const rtl = list ? getComputedStyle(list).direction === 'rtl' : false;
		const step = { ArrowRight: rtl ? -1 : 1, ArrowLeft: rtl ? 1 : -1 }[e.key];
		let next = -1;
		if (step !== undefined) next = (at + step + tabs.length) % tabs.length;
		else if (e.key === 'Home') next = 0;
		else if (e.key === 'End') next = tabs.length - 1;
		if (next < 0) return;
		e.preventDefault();
		void choose(tabs[next].id, true);
	}
</script>

{#if routes}
	<div class="rail" class:scroll>
		<nav class="tabs" class:fill class:scroll aria-label={label} bind:this={list}>
			{#each tabs as tab (tab.id)}
				<a
					class="tab"
					href={tab.href}
					aria-current={tab.id === selected ? 'page' : undefined}
					data-sveltekit-keepfocus
					data-sveltekit-noscroll
				>
					{tab.label}
				</a>
			{/each}
		</nav>
	</div>
{:else}
	<div class="rail" class:scroll>
		<div class="tabs" class:fill class:scroll role="tablist" aria-label={label} bind:this={list}>
			{#each tabs as tab (tab.id)}
				{@const on = tab.id === selected}
				<button
					type="button"
					class="tab"
					role="tab"
					id={tabId(tab.id)}
					aria-selected={on ? 'true' : 'false'}
					aria-controls={on && panel ? panelId : undefined}
					tabindex={on ? 0 : -1}
					onclick={() => choose(tab.id, false)}
					{onkeydown}
				>
					{tab.label}
				</button>
			{/each}
		</div>
	</div>
	{#if panel}
		<div class="panel" role="tabpanel" id={panelId} aria-labelledby={tabId(selected)} tabindex="0">
			{@render panel(selected)}
		</div>
	{/if}
{/if}

<style>
	.tabs {
		display: flex;
		flex-wrap: wrap;
		gap: 0 var(--space-5);
		border-bottom: 1px solid var(--line);
	}
	.fill {
		gap: 0;
	}
	/* The scrollable mode (#487): one row that scrolls sideways. The rule moves to the rail, so the row can clip
	   (overflow) and still have the selected tab's underline sit on the rule: the row's 1px bottom padding reaches
	   over the rule (a negative margin), so every pixel is where the wrapping row has it. The cue for more is a fade
	   (a mask: alpha only, no colour) on the side where more lies, and the cut-off tab. */
	.rail.scroll {
		border-bottom: 1px solid var(--line);
	}
	.tabs.scroll {
		flex-wrap: nowrap;
		overflow-x: auto;
		overflow-y: hidden;
		overscroll-behavior-x: contain;
		padding-bottom: 1px;
		margin-bottom: -1px;
		border-bottom: 0;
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
	.tabs.scroll:global([data-more-left]) {
		--fade-left: var(--space-6);
	}
	.tabs.scroll:global([data-more-right]) {
		--fade-right: var(--space-6);
	}
	.scroll .tab {
		flex: none;
		white-space: nowrap;
	}
	/* The row clips: the focus ring goes inside the tab. */
	.scroll .tab:focus-visible {
		outline-offset: calc(-1 * var(--focus-ring-offset) - 2px);
	}
	/* A mouse cannot swipe: a thin scrollbar where the pointer is fine. */
	@media (hover: hover) and (pointer: fine) {
		.tabs.scroll {
			scrollbar-width: thin;
			scrollbar-color: var(--line) transparent;
		}
	}
	.fill .tab {
		flex: 1 1 0;
		text-align: center;
	}
	.tab {
		position: relative;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-height: var(--hit);
		padding: 0;
		border: 0;
		background: none;
		color: var(--readable-muted);
		font: inherit;
		font-size: 0.9375rem;
		font-weight: var(--weight-strong);
		text-decoration: none;
		cursor: pointer;
		transition: color var(--motion-fast) var(--ease-standard);
	}
	.tab:hover {
		color: var(--text);
	}
	.tab[aria-selected='true'],
	.tab[aria-current='page'] {
		color: var(--reading-accent);
		font-weight: var(--weight-bold);
	}
	/* The selected tab's underline sits on the row's rule. */
	.tab[aria-selected='true']::after,
	.tab[aria-current='page']::after {
		content: '';
		position: absolute;
		inset-inline: 0;
		bottom: -1px;
		height: 2.5px;
		background: var(--accent);
	}
	.tab:focus-visible,
	.panel:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.panel {
		padding-top: var(--space-4);
	}
	/* High contrast: no fade; the cut-off tab says there is more. */
	@media (forced-colors: active), (prefers-contrast: more) {
		.tabs.scroll {
			mask-image: none;
		}
	}
	@media (forced-colors: active) {
		.tab[aria-selected='true']::after,
		.tab[aria-current='page']::after {
			background: Highlight;
		}
		.tab:focus-visible,
		.panel:focus-visible {
			outline-color: Highlight;
		}
	}
</style>
