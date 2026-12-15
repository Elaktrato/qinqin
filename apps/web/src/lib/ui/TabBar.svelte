<script lang="ts" module>
	import type { IconName } from './icons/lucide';

	/** One place of the bar: a link with an icon and a short label. */
	export interface TabBarItem {
		id: string;
		label: string;
		href: string;
		icon: IconName;
	}

	/** The More button at the end (opens the caller's sheet). */
	export interface TabBarMore {
		label: string;
		/** Whether the sheet it opens is open (aria-expanded). */
		expanded: boolean;
		/** The id of the open sheet's content (aria-controls), when open. */
		controls?: string;
		onclick: () => void;
	}
</script>

<script lang="ts">
	// The bottom bar (v0.11.0 design §8, §9; TabBar board): up to five places, each an icon over a short label
	// (12px); the current one in the accent, weight 700, its icon on a soft pill (56×30, --raised) — a shape cue as
	// well as the colour, and aria-current="page". The rest are muted (500). An optional More button at the end
	// opens the caller's sheet. A `nav` landmark named by `label`. The frame fixes it to the bottom of the phone
	// screen (lib/frame/BottomBar); the bar itself only lays out its items.
	//
	// API: <TabBar label items current? more? />
	//   items    TabBarItem[] (id, label, href, icon)
	//   current  the id of the current item, 'more' for the More button, or null
	//   more     TabBarMore: the More button (label, expanded, controls, onclick)
	import Icon from './Icon.svelte';

	let {
		label,
		items,
		current = null,
		more
	}: { label: string; items: readonly TabBarItem[]; current?: string | null; more?: TabBarMore } = $props();

	const count = $derived(items.length + (more ? 1 : 0));
</script>

<nav class="tab-bar" aria-label={label}>
	<ul style:--items={count}>
		{#each items as item (item.id)}
			<li>
				<a class="item" href={item.href} aria-current={current === item.id ? 'page' : undefined}>
					<span class="pill"><Icon name={item.icon} size="l" /></span><span class="label">{item.label}</span>
				</a>
			</li>
		{/each}
		{#if more}
			<li>
				<button
					type="button"
					class="item"
					aria-haspopup="dialog"
					aria-expanded={more.expanded}
					aria-controls={more.expanded ? more.controls : undefined}
					aria-current={current === 'more' ? 'true' : undefined}
					onclick={more.onclick}
				>
					<span class="pill"><Icon name="more" size="l" /></span><span class="label">{more.label}</span>
				</button>
			</li>
		{/if}
	</ul>
</nav>

<style>
	.tab-bar {
		color: var(--readable-muted);
	}
	ul {
		display: grid;
		grid-template-columns: repeat(var(--items), minmax(0, 1fr));
		max-width: 32rem;
		margin: 0 auto;
		padding: 0.375rem var(--space-1) 0;
		list-style: none;
	}
	.item {
		box-sizing: border-box;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: flex-start;
		gap: 3px;
		width: 100%;
		min-width: var(--hit);
		min-height: var(--hit);
		padding: 0 0 var(--space-1);
		border: 0;
		background: none;
		color: inherit;
		font: inherit;
		font-size: var(--font-size-xs);
		font-weight: var(--weight-medium);
		text-decoration: none;
		cursor: pointer;
		-webkit-tap-highlight-color: transparent;
	}
	.pill {
		display: grid;
		place-items: center;
		/* 56px, narrower when the item is (five items at a large interface size on a 360px phone). */
		width: min(3.5rem, 100%);
		height: 1.875rem;
		border-radius: 999px;
		transition: background-color var(--motion-fast) var(--ease-standard);
	}
	.label {
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		line-height: var(--line-tight);
	}
	.item:hover {
		color: var(--text);
	}
	.item:focus-visible {
		outline: none;
	}
	.item:focus-visible .pill {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	/* The current place: accent icon and label, 700, the icon on the soft pill. */
	.item[aria-current] {
		color: var(--reading-accent);
		font-weight: var(--weight-bold);
	}
	.item[aria-current] .pill {
		background: var(--raised);
	}
	@media (forced-colors: active) {
		.item[aria-current] {
			color: Highlight;
		}
		.item[aria-current] .pill {
			outline: 2px solid Highlight;
		}
	}
</style>
