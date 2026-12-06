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
	// API: <Tabs label tabs bind:selected? onselect? panel? fill? />
	//   label     the tablist's / nav's accessible name (t(…))
	//   tabs      { id, label, href? }[]
	//   selected  bindable id of the selected tab
	//   onselect  called with the id when the person selects a tab
	//   panel     Snippet<[id]> rendered in the tabpanel (in-page form only)
	//   fill      the tabs share the width equally (a view switch such as Progress's four views)
	import { tick, type Snippet } from 'svelte';

	type Tab = { id: string; label: string; href?: string };
	let {
		label,
		tabs,
		selected = $bindable(tabs[0]?.id ?? ''),
		onselect,
		panel,
		fill = false
	}: {
		label: string;
		tabs: Tab[];
		selected?: string;
		onselect?: (id: string) => void;
		panel?: Snippet<[string]>;
		fill?: boolean;
	} = $props();

	const uid = $props.id();
	const routes = $derived(tabs.length > 0 && tabs.every((tab) => tab.href));
	const tabId = (id: string) => `${uid}-tab-${id}`;
	const panelId = `${uid}-panel`;
	let list = $state<HTMLElement>();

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
	<nav class="tabs" class:fill aria-label={label}>
		{#each tabs as tab (tab.id)}
			<a
				class="tab"
				href={tab.href}
				aria-current={tab.id === selected ? 'page' : undefined}
				data-sveltekit-keepfocus
				data-sveltekit-noscroll>{tab.label}</a
			>
		{/each}
	</nav>
{:else}
	<div class="tabs" class:fill role="tablist" aria-label={label} bind:this={list}>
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
				{onkeydown}>{tab.label}</button
			>
		{/each}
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
