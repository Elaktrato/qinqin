<script lang="ts" module>
	export type NavSaveStatus = 'idle' | 'saving' | 'saved' | 'error';
</script>

<script lang="ts">
	// The bottom bar in Home's edit mode (#493: the "Bottom bar" section on a phone, a tab of the side panel on a wide
	// screen; before, Settings → Home and navigation, #366): "On a phone" as an underline choice, the bar's places as
	// switch rows (the pins in a SortList), the preview of the bar, Reset to default as quiet text. `level` is the
	// first heading's level (the side panel's tab puts it under its own heading). The phone navigation
	// (bottom bar or side menu) and the bottom bar's items: Home, the five places
	// and the Study members (#356; any of them can be pinned). The value is
	// the person's `nav-layout` row (lib/frame/navLayout.ts), one per account,
	// so it can be prepared on any device. Like the home widgets editor:
	// switches "In the bar", Move up / Move down (and drag for pointers), a
	// live preview of the bar, Reset to default. Changes show at once (the
	// frame follows navLayoutStore); saves queue one at a time and a failed
	// save says so and offers Retry / Discard.
	import { onDestroy, onMount, tick } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { barItems, MORE } from '#lib/frame/barItems.ts';
	import {
		BAR_MAX_ITEMS,
		DEFAULT_BAR,
		PHONE_MODES,
		loadNavLayout,
		moveInBarTo,
		saveNavLayout,
		toggleInBar,
		type NavLayoutChange,
		type PhoneMode
	} from '#lib/frame/navLayout.ts';
	import { type NavLayoutStore } from '#lib/frame/navLayoutStore.svelte.ts';
	import { frameSections, homeSection, type FrameSection } from '#lib/frame/sections.ts';
	import type { MessageKey } from '#lib/i18n/index.ts';
	import Icon from '#lib/ui/Icon.svelte';
	import { ActionPair, Button, InlineChoice, Section, SortList, SwitchRow } from '#lib/ui/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { useApp } from '#lib/context/context.ts';
	const app = useApp();
	const session = useSession();

	let {
		store = app.navLayout,
		load = loadNavLayout,
		save = saveNavLayout,
		level = 2,
		status = $bindable('idle')
	}: {
		store?: NavLayoutStore;
		load?: typeof loadNavLayout;
		save?: typeof saveNavLayout;
		level?: 2 | 3;
		/** The save state, for Home's Done (it waits for a save under way and stays open after a failed one). */
		status?: NavSaveStatus;
	} = $props();
	const sub = $derived((level + 1) as 3 | 4);

	const MODE_TEXT: Record<PhoneMode, { label: MessageKey; description: MessageKey }> = {
		bar: { label: 'settings.navLayout.mode.bar', description: 'settings.navLayout.mode.barDescription' },
		drawer: { label: 'settings.navLayout.mode.drawer', description: 'settings.navLayout.mode.drawerDescription' }
	};

	const ready = $derived(session.features.status === 'ready');
	const sections = $derived<FrameSection[]>([homeSection(), ...frameSections(session.features, session.workspaces.current?.language ?? null)]);
	const visibleIds = $derived(sections.map((s) => s.id));
	const phone = $derived(store.phone);
	const bar = $derived(store.bar);
	const preview = $derived(barItems(sections, bar, null));
	// Everything the bar shows fits without More (the places, any plugin section, the pins).
	const fits = $derived(!preview.items.includes(MORE));
	// The editor's rows: the visible pins in bar order, then the others in frame order.
	const pins = $derived(bar.flatMap((id) => sections.filter((s) => s.id === id)));
	const others = $derived(sections.filter((s) => !pins.includes(s)));
	const isDefault = $derived(JSON.stringify(bar) === JSON.stringify(DEFAULT_BAR));

	let announcement = $state('');
	let saveStatus = $state<NavSaveStatus>('idle');
	$effect(() => {
		status = saveStatus;
	});

	// Set by the first change: the mount read below never overwrites it.
	let touched = false;

	onMount(() => {
		if (session.features.status === 'idle') void session.features.load();
		// Fresh from the server: another device may have changed it. The store drops the read when anything set the
		// layout or a save began meanwhile, or one is still under way (an editor mounted again while the last one's
		// save is in flight must not paint the old row over it).
		const read = store.beginRead();
		load().then(
			(fresh) => {
				if (!touched) store.acceptRead(read, fresh);
			},
			() => {}
		);
	});

	// Leaving with a change that did not save: the frame goes back to what
	// the server has, instead of showing the unsaved value until a reload.
	onDestroy(() => {
		if (unsaved !== null || pending !== null) void store.reload();
	});

	// One save at a time; changes made meanwhile are merged and sent next.
	let pending: NavLayoutChange | null = null;
	let unsaved: NavLayoutChange | null = null;
	let inFlight = false;

	async function persist(change: NavLayoutChange): Promise<void> {
		pending = { ...pending, ...change };
		saveStatus = 'saving';
		if (inFlight) return;
		inFlight = true;
		store.beginSave();
		try {
			while (pending !== null) {
				const next: NavLayoutChange = { ...unsaved, ...pending };
				pending = null;
				try {
					await save(next);
					unsaved = null;
				} catch {
					unsaved = next;
				}
			}
		} finally {
			inFlight = false;
			store.endSave();
		}
		// Saved: keep it on the device too (an optimistic value is not cached).
		if (unsaved === null) store.set(store.layout);
		saveStatus = unsaved === null ? 'saved' : 'error';
		if (unsaved !== null) announcement = t('settings.navLayout.saveFailed');
	}

	function apply(change: NavLayoutChange, said: string): void {
		touched = true;
		store.set({ phone: change.phone ?? store.phone, bar: change.bar ? [...change.bar] : [...store.bar] }, false);
		announcement = said;
		void persist(change);
	}

	function retry(): void {
		if (unsaved) void persist({});
	}

	async function discard(): Promise<void> {
		unsaved = null;
		saveStatus = 'idle';
		announcement = t('settings.navLayout.discarded');
		try {
			const fresh = await load();
			if (unsaved === null && pending === null && !inFlight) store.set(fresh);
		} catch {
			// Offline: what shows stays; the next change saves it all again.
		}
	}

	function chooseMode(mode: PhoneMode): void {
		apply({ phone: mode }, t('settings.navLayout.modeSaved', { mode: t(MODE_TEXT[mode].label) }));
	}

	function positionOf(id: string, list: readonly string[]): { position: number; count: number } {
		const shown = new Set(visibleIds);
		const order = list.filter((other) => shown.has(other));
		return { position: order.indexOf(id) + 1, count: order.length };
	}

	async function toggle(section: FrameSection, on: boolean): Promise<void> {
		apply(
			{ bar: toggleInBar(bar, section.id, on) },
			t(on ? 'settings.navLayout.added' : 'settings.navLayout.removed', { section: section.label })
		);
		await tick();
		document.querySelector<HTMLElement>(`[data-section="${section.id}"] [role="switch"]`)?.focus();
	}

	// SortList moves a pin (drag, or Move up / Move down with focus kept) and announces the new place itself.
	function moveTo(id: string, index: number): void {
		apply({ bar: moveInBarTo(bar, id, index, visibleIds) }, '');
	}

	function reset(): void {
		apply({ bar: [...DEFAULT_BAR] }, t('settings.navLayout.wasReset'));
	}
</script>

<p class="sr-only" aria-live="polite">{announcement}</p>

<Section title={t('settings.navLayout.title')} {level} headingId="phone-navigation">
	<InlineChoice
		label={t('settings.navLayout.onPhone')}
		value={phone}
		options={PHONE_MODES.map((mode) => ({ value: mode, label: t(MODE_TEXT[mode].label) }))}
		onchange={(mode) => chooseMode(mode as PhoneMode)}
	/>
	<p class="hint">{t(MODE_TEXT[phone].description)}</p>
	<p class="hint">{t('settings.navLayout.hint')}</p>
	<p class="save-status">
		{#if saveStatus === 'saving'}{t('common.state.saving')}{:else if saveStatus === 'saved'}{t('settings.navLayout.saved')}{/if}
	</p>
	{#if saveStatus === 'error'}
		<div class="save-error" role="alert">
			<p>{t('settings.navLayout.saveFailed')}</p>
			<Button onclick={retry}>{t('settings.navLayout.retry')}</Button>
			<Button variant="plain" onclick={discard}>{t('settings.navLayout.discard')}</Button>
		</div>
	{/if}
</Section>

<Section title={t('settings.navLayout.barTitle')} level={sub} headingId="bottom-bar">
	<p class="hint" id="bar-rule">{fits ? t('settings.navLayout.ruleFits') : t('settings.navLayout.ruleMore')}</p>
	{#if phone === 'drawer'}<p class="hint">{t('settings.navLayout.drawerNote')}</p>{/if}

	{#if !ready}
		<p class="hint">{t('settings.navLayout.loading')}</p>
	{:else}
		{#if pins.length > 0}
			<SortList
				items={pins}
				key={(section) => section.id}
				name={(section) => section.label}
				label={t('settings.navLayout.inBar')}
				keepSlot={others.length > 0}
				onmove={(id, index) => moveTo(String(id), index)}
			>
				{#snippet row(section, index)}
					{@render placeSwitch(section, index)}
				{/snippet}
			</SortList>
		{/if}
		{#if others.length > 0}
			<!-- The pins carry Move up, Move down and the grip at the end; these rows keep that space empty
			     (--sort-controls), so every switch sits at the same place and the hairline still runs the full width. -->
			<ul class="items">
				{#each others as section (section.id)}
					<li>
						<div class="content">{@render placeSwitch(section, -1)}</div>
						{#if pins.length > 0}<span class="slot" aria-hidden="true" data-sort-slot></span>{/if}
					</li>
				{/each}
			</ul>
		{/if}

		<svelte:element this={`h${sub + 1}`} class="preview-title">{t('settings.navLayout.preview')}</svelte:element>
		<ol class="preview" aria-label={t('settings.navLayout.previewLabel')} style:--items={preview.items.length}>
			{#each preview.items as item (item === MORE ? '#more' : item.id)}
				<li>
					<Icon name={item === MORE ? 'more' : item.icon} />
					<span>{item === MORE ? t('nav.more') : item.label}</span>
				</li>
			{/each}
		</ol>
		{#if !isDefault}
			<ActionPair quiet={{ label: t('settings.navLayout.reset'), onclick: reset }} />
		{/if}
	{/if}
</Section>

{#snippet placeSwitch(section: FrameSection, index: number)}
	<div class="place" data-section={section.id}>
		<SwitchRow
			label={section.label}
			value={index < 0
				? undefined
				: !fits && index >= BAR_MAX_ITEMS - 1
					? t('settings.navLayout.underMore')
					: t('settings.navLayout.position', { position: index + 1, count: pins.length })}
			checked={index >= 0}
			onchange={(on) => void toggle(section, on)}
		/>
	</div>
{/snippet}

<style>
	.hint {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.items {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	/* Drawn like a SortList row: the hairline under the whole row, not under the switch alone. */
	.items li {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		min-height: var(--row-min);
		border-bottom: 1px solid var(--hair);
	}
	.items .content {
		flex: 1 1 auto;
		min-width: 0;
	}
	.items .content :global(.switch-row) {
		border-bottom: 0;
	}
	.slot {
		flex: none;
		inline-size: var(--sort-controls);
	}
	.save-status {
		margin: 0;
		min-height: 1.2em;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.save-error {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}
	.save-error p {
		flex-basis: 100%;
		margin: 0;
		color: var(--readable-bad);
	}
	.preview-title {
		margin: var(--space-4) 0 var(--space-2);
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}
	/* The bar as it will look: its places side by side above a hairline, as the frame draws it. */
	.preview {
		display: grid;
		grid-template-columns: repeat(var(--items), minmax(0, 1fr));
		margin: 0;
		padding: var(--space-2) 0 0;
		list-style: none;
		border-top: 1px solid var(--hair);
	}
	.preview li {
		display: grid;
		justify-items: center;
		gap: var(--space-1);
		min-width: 0;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	.preview li span {
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.sr-only {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}
</style>
