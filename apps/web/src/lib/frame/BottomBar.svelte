<script lang="ts">
	// The phone bottom bar (#188; v0.11.0 design §8, TabBar board, #356): the library TabBar fixed to the bottom
	// above the safe-area inset, in `chrome` with a hairline on top. By default the five places (Study, Read,
	// Dictionary, Progress, Community); the person's pins (`nav-layout`) come first. More (when they do not fit)
	// opens the shared bottom sheet with the rest — places, then their members — and "Edit the bar". It steps
	// aside while the on-screen keyboard is open (lib/frame/keyboard.ts).
	//
	// Reading order (Ruling): the root layout renders the bar after the page,
	// so screen readers and Tab reach it after the content; it is a `nav`
	// landmark named like the desktop bar ("Main"), so landmark navigation
	// reaches it directly.
	import { page } from '$app/state';
	import { t } from '#lib/i18n/index.ts';
	import Icon from '#lib/ui/Icon.svelte';
	import Row from '#lib/ui/Row.svelte';
	import TabBar, { type TabBarItem } from '#lib/ui/TabBar.svelte';
	import Sheet from '#lib/ui/Sheet.svelte';
	import { barItems, MORE } from './barItems';
	import { onLeavePhoneFrame } from './breakpoint';
	import { watchKeyboard } from './keyboard';
	import type { FrameSection } from './sections';

	let {
		sections,
		bar,
		current
	}: {
		/** The visible sections, Home first, in frame order. */
		sections: readonly FrameSection[];
		/** The stored pins (nav-layout `bar`). */
		bar: readonly string[];
		current: string | null;
	} = $props();

	const layout = $derived(barItems(sections, bar, current));
	const items = $derived(layout.items.filter((i): i is FrameSection => i !== MORE) as TabBarItem[]);
	const hasMore = $derived(layout.items.includes(MORE));
	const uid = $props.id();
	let open = $state(false);
	let keyboard = $state(false);

	// A navigation (a row, Back) closes the sheet.
	let lastPath: string | undefined;
	$effect(() => {
		const path = page.url?.pathname;
		if (lastPath !== undefined && path !== lastPath) open = false;
		lastPath = path;
	});

	// The sheet has nothing to list once everything fits (a section switched off).
	$effect(() => {
		if (layout.more.length === 0) open = false;
	});

	// Leaving the phone frame (a rotation, a resize) hides the bar with the
	// sheet still modal: close it, and focus goes to the page.
	$effect(() => {
		if (!open) return;
		return onLeavePhoneFrame(() => {
			open = false;
			setTimeout(() => document.getElementById('main-content')?.focus());
		});
	});

	// While the keyboard is open the bar is hidden, and :root says so, so
	// --bottom-bar-space drops to 0 (app.css) and toasts do not float above nothing.
	$effect(() =>
		watchKeyboard((isOpen) => {
			keyboard = isOpen;
			document.documentElement.toggleAttribute('data-keyboard', isOpen);
		})
	);
	$effect(() => () => document.documentElement.removeAttribute('data-keyboard'));
</script>

<div class="bottom-bar" class:keyboard data-bottom-bar>
	<TabBar
		label={t('nav.main')}
		{items}
		current={layout.current}
		more={hasMore
			? { label: t('nav.more'), expanded: open, controls: `${uid}-more`, onclick: () => (open = true) }
			: undefined}
	/>
</div>

<Sheet bind:open label={t('nav.more')} title={t('nav.more')}>
	<div class="more" id="{uid}-more">
		<ul>
			{#each layout.more as row (row.id)}
				<li>
					<Row label={row.label} href={row.href} current={current === row.id} onclick={() => (open = false)}>
						{#snippet lead()}<Icon name={row.icon} />{/snippet}
					</Row>
				</li>
			{/each}
		</ul>
		<Row label={t('nav.bar.edit')} href="/settings?tab=layout#bottom-bar" onclick={() => (open = false)}>
			{#snippet lead()}<Icon name="edit" />{/snippet}
		</Row>
	</div>
</Sheet>

<style>
	.bottom-bar {
		position: fixed;
		inset-inline: 0;
		inset-block-end: 0;
		/* Under menus, popups and sheets (--layer-float and up). */
		z-index: calc(var(--layer-float) - 1);
		box-sizing: border-box;
		min-height: var(--bottom-bar-height);
		padding-block-end: env(safe-area-inset-bottom, 0px);
		padding-inline: env(safe-area-inset-left, 0px) env(safe-area-inset-right, 0px);
		border-top: 1px solid var(--hair);
		background: var(--chrome);
		/* The bar fills the band, so its edge is the screen's edge. */
		display: grid;
	}
	/* The on-screen keyboard is open: the bar stays out of the way. */
	.bottom-bar.keyboard {
		display: none;
	}
	.more ul {
		margin: 0 0 var(--space-3);
		padding: 0;
		list-style: none;
	}
	.more :global(.lead) {
		color: var(--readable-muted);
	}
	@media (forced-colors: active) {
		.bottom-bar {
			border-top-color: CanvasText;
		}
	}
</style>
