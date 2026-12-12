<script lang="ts">
	// The phone top bar (v0.11.0 design §8, TopBar board; #356): the logo (46px, the Home link) on the left; on the
	// right the bell (an accent dot while something is new), the workspace flag (opens the switcher sheet) and the
	// avatar (the account menu: the profile's place until #364 builds the profile page). No page title (v0.9.0: just
	// the logo); a page's own title is its h1.
	//
	// Side-menu mode (the person's `nav-layout`, chosen in Home's edit mode, #493): a menu button before the logo
	// opens the side menu (NavDrawer in lib/ui Drawer), which closes itself when the page changes.
	import { page } from '$app/state';
	import { t } from '#lib/i18n/index.ts';
	import Drawer from '#lib/ui/Drawer.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import { onLeavePhoneFrame } from './breakpoint';
	import NavDrawer from './NavDrawer.svelte';
	import AccountMenu from './AccountMenu.svelte';
	import Bell from './Bell.svelte';
	import BrandLink from './BrandLink.svelte';
	import type { PhoneMode } from './navLayout';
	import type { FrameSection } from './sections';
	import WorkspaceSwitch from './WorkspaceSwitch.svelte';

	let {
		sections,
		current,
		mode = 'bar'
	}: { sections: readonly FrameSection[]; current: string | null; mode?: PhoneMode } = $props();

	const uid = $props.id();
	const drawerId = `${uid}-drawer`;
	let open = $state(false);

	// A navigation (a link, Back, a redirect) closes the side menu.
	let lastPath: string | undefined;
	$effect(() => {
		const path = page.url?.pathname;
		if (lastPath !== undefined && path !== lastPath) open = false;
		lastPath = path;
	});

	// Switching to the bottom bar (Settings, another device) closes the side menu; its button goes with it, so
	// focus goes to the page.
	$effect(() => {
		if (mode === 'bar' && open) {
			open = false;
			setTimeout(() => document.getElementById('main-content')?.focus());
		}
	});

	// Leaving the phone frame with the side menu open closes it (the button is hidden with the bar then).
	$effect(() => {
		if (!open) return;
		return onLeavePhoneFrame(() => {
			open = false;
			setTimeout(() => document.getElementById('main-content')?.focus());
		});
	});
</script>

<div class="phone-bar">
	{#if mode === 'drawer'}
		<IconButton
			label={t('nav.drawer.open')}
			icon="menu"
			aria-expanded={open}
			aria-controls={open ? drawerId : undefined}
			placement="end"
			onclick={() => (open = true)}
		/>
	{/if}
	<BrandLink current={current === 'home'} />
	<span class="end">
		<Bell placement="below-end" />
		<WorkspaceSwitch />
		<AccountMenu />
	</span>
</div>

{#if mode === 'drawer'}
	<Drawer bind:open id={drawerId} label={t('nav.drawer')} initialFocus="[data-current-workspace]">
		<NavDrawer {sections} {current} onnavigate={() => (open = false)} />
	</Drawer>
{/if}

<style>
	.phone-bar {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		min-height: 4rem;
		padding: 0 var(--space-3) 0 var(--space-3);
	}
	.end {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		margin-inline-start: auto;
	}
</style>
