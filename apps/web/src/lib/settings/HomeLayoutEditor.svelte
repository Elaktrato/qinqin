<script lang="ts">
	// Settings → Home and navigation → Home (#366, the SettingsLayout board): the widgets on the home page as switch
	// rows in a SortList (drag, or Move up / Move down), the ones off below, the activity calendar's layout, and
	// Reset to default as quiet text behind a confirmation.
	// Which widgets the home page shows, and in what
	// order. The layout is one list per user (every workspace and device
	// shares it), so widgets that do not apply to the active workspace's
	// language are still listed and can be switched; the editor changes
	// the stored list, keeping the ids of widgets that are unavailable
	// right now (lib/widgets/editor.ts). Saves are optimistic: the change
	// shows at once, a failed save says so and offers Retry.
	import { onMount, tick } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { coreFeatures, widgetOffFeature } from '#lib/features/index.ts';
	import {
		displayItems,
		editableLayout,
		moveWidgetTo,
		resetLayout,
		toggleWidget,
		type EditorItem
	} from '#lib/widgets/editor.ts';
	import { DEFAULT_LAYOUT, loadLayout, placeWidgets, resolveLayout, saveLayout } from '#lib/widgets/layout.ts';
	import { coreWidgets } from '#lib/widgets/core.ts';
	import {
		DEFAULT_HEATMAP_LAYOUT,
		HEATMAP_LAYOUTS,
		loadWidgetOptions,
		saveHeatmapLayout,
		type HeatmapLayout
	} from '#lib/widgets/options.ts';
	import type { MessageKey } from '#lib/i18n/index.ts';
	import { allWidgets } from '#lib/widgets/registry.ts';
	import { ActionPair, Button, ConfirmSheet, RadioList, Section, SortList, SwitchRow } from '#lib/ui/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { rememberHeatmapLayout, rememberLayout } from '#lib/widgets/homeData.ts';

	const session = useSession();

	// The layout as the editor shows it (null = nothing stored, so the
	// default) and the last one the server confirmed, for Discard.
	let stored = $state<string[] | null>(null);
	let confirmed = $state<string[] | null>(null);
	let loadStatus = $state<'loading' | 'ready' | 'error'>('loading');
	let loadError = $state('');

	let saveStatus = $state<'idle' | 'saving' | 'saved' | 'error'>('idle');
	let saveError = $state('');
	let announcement = $state('');
	let confirmingReset = $state(false);

	// The home heatmap's layout (the `widget-options` row, separate from the
	// layout): saved on change, re-read before the write so other keys survive.
	let heatmapLayout = $state<HeatmapLayout>(DEFAULT_HEATMAP_LAYOUT);
	let layoutError = $state('');
	const LAYOUT_TEXT: Record<HeatmapLayout, { label: MessageKey; description: MessageKey }> = {
		garden: { label: 'settings.home.layout.garden', description: 'settings.home.layout.gardenDescription' },
		month: { label: 'settings.home.layout.month', description: 'settings.home.layout.monthDescription' },
		week: { label: 'settings.home.layout.week', description: 'settings.home.layout.weekDescription' }
	};

	// The layout the server last confirmed: where a failed newest save goes back to.
	let savedLayout: HeatmapLayout = DEFAULT_HEATMAP_LAYOUT;

	async function loadOptions(): Promise<void> {
		try {
			heatmapLayout = savedLayout = (await loadWidgetOptions()).heatmapLayout;
		} catch (err) {
			// The garden stays checked; a save still re-reads the row first.
			console.warn('widget options not loaded', err);
		}
	}

	// Layout saves queue like the widget layout's (persist below): one at a
	// time, always of the newest choice. A failed earlier save is superseded by
	// the newer one; only a failed newest save resets the radio, to the last
	// layout the server confirmed (#100 review).
	let layoutInFlight = false;
	let layoutPending = false;

	async function chooseLayout(next: HeatmapLayout): Promise<void> {
		heatmapLayout = next;
		layoutError = '';
		if (layoutInFlight) {
			layoutPending = true;
			return;
		}
		layoutInFlight = true;
		let failure: unknown = null;
		try {
			do {
				layoutPending = false;
				const value = heatmapLayout;
				try {
					await saveHeatmapLayout(value);
					rememberHeatmapLayout(session, value);
					savedLayout = value;
					failure = null;
				} catch (err) {
					failure = err;
				}
			} while (layoutPending);
		} finally {
			layoutInFlight = false;
		}
		if (failure === null) {
			announcement = t('settings.home.layoutSaved', { layout: t(LAYOUT_TEXT[heatmapLayout].label) });
		} else {
			heatmapLayout = savedLayout;
			layoutError = t('settings.home.layoutSaveFailed', { reason: errorText(failure, t('settings.home.noAnswer')) });
			announcement = layoutError;
		}
	}

	// Every widget owner this build knows: the core features.
	const owners = coreFeatures;
	const states = $derived(session.features.status === 'ready' ? session.features.list : []);
	// Every widget of a feature that is on, whatever the language: the layout
	// is global, so a Chinese-only widget can be placed from a Spanish
	// workspace too.
	const all = $derived(allWidgets(states, null));
	const listed = $derived(all.filter((widget) => widget.surfaces.includes('home')).map((w) => w.id));
	const items = $derived(displayItems(stored, all, session.workspaces.language));
	const onItems = $derived(items.filter((item) => item.on));
	const offItems = $derived(items.filter((item) => !item.on));
	const language = $derived(session.workspaces.language ? languageLabel(session.workspaces.language) : '');
	const preview = $derived(
		placeWidgets(
			resolveLayout(stored, allWidgets(states, session.workspaces.language), 'home')
		)
	);
	const isDefault = $derived(
		JSON.stringify(editableLayout(stored)) === JSON.stringify([...DEFAULT_LAYOUT])
	);

	// Stored ids of widgets this build knows but whose feature is switched
	// off: they stay in the layout and come back with it.
	const parked = $derived.by(() => {
		if (session.features.status !== 'ready') return [];
		const shown = new Set(listed);
		return editableLayout(stored).flatMap((id) => {
			if (shown.has(id)) return [];
			for (const feature of owners) {
				const widget = feature.def.widgets?.find((w) => w.id === id);
				if (!widget) continue;
				// The feature that keeps it away: its own, or one it requires (word states needs Stats, #295).
				const off = widgetOffFeature(widget, states) ?? feature.id;
				return [{ id, title: widget.title, feature: ownerLabel(off) }];
			}
			return [];
		});
	});

	// The default layout's titles, from every widget this build knows.
	const defaultTitles = $derived.by(() => {
		const known = [...coreWidgets, ...owners.flatMap((f) => f.def.widgets ?? [])];
		return DEFAULT_LAYOUT.map((id) => known.find((w) => w.id === id)?.title ?? id).reduce((before, after) =>
			t('settings.home.thenJoin', { before, after })
		);
	});

	function ownerLabel(owner: string): string {
		if (owner === 'core') return t('settings.home.core');
		return owners.find((f) => f.id === owner)?.title ?? owner;
	}

	async function load(): Promise<void> {
		loadStatus = 'loading';
		loadError = '';
		try {
			stored = await loadLayout();
			confirmed = stored;
			loadStatus = 'ready';
		} catch (err) {
			loadError = errorText(err, t('settings.home.loadFailed'));
			loadStatus = 'error';
		}
	}

	onMount(() => {
		if (session.features.status === 'idle') void session.features.load();
		void load();
		void loadOptions();
	});

	// One save at a time, and always of the newest layout: changes made
	// while a save is in flight are sent right after it, so the last
	// change is the one the server keeps.
	let inFlight = false;
	let pending = false;

	async function persist(): Promise<void> {
		saveStatus = 'saving';
		saveError = '';
		if (inFlight) {
			pending = true;
			return;
		}
		inFlight = true;
		try {
			do {
				pending = false;
				const value = editableLayout(stored);
				await saveLayout(value);
				rememberLayout(session, value);
				confirmed = value;
			} while (pending);
			saveStatus = 'saved';
		} catch (err) {
			pending = false;
			saveError = errorText(err, t('settings.home.noAnswer'));
			saveStatus = 'error';
		} finally {
			inFlight = false;
		}
	}

	function apply(next: string[], said: string): void {
		stored = next;
		announcement = said;
		void persist();
	}

	function discard(): void {
		stored = confirmed;
		saveStatus = 'idle';
		saveError = '';
		announcement = t('settings.home.discarded');
	}

	function positionOf(id: string, layout: string[]): { position: number; count: number } {
		const onIds = displayItems(layout, all, null)
			.filter((item) => item.on)
			.map((item) => item.widget.id);
		return { position: onIds.indexOf(id) + 1, count: onIds.length };
	}

	async function toggle(item: EditorItem, on: boolean): Promise<void> {
		const next = toggleWidget(stored, item.widget.id, on);
		const { position, count } = positionOf(item.widget.id, next);
		apply(
			next,
			on
				? t('settings.home.added', { widget: item.widget.title, position, count })
				: t('settings.home.removed', { widget: item.widget.title })
		);
		// The row moved between the groups: keep focus on its switch.
		await tick();
		document.querySelector<HTMLElement>(`[data-widget="${item.widget.id}"] [role="switch"]`)?.focus();
	}

	// SortList moves a row (drag, or Move up / Move down with focus kept) and announces the new place itself.
	function moveTo(id: string, index: number): void {
		apply(moveWidgetTo(stored, id, index, listed), '');
	}

	function confirmReset(): void {
		confirmingReset = false;
		apply(resetLayout(), t('settings.home.wasReset'));
	}
</script>

<Section title={t('settings.home.title')}>
	<p class="hint">{t('settings.home.hint')}</p>
	<p class="sr-only" aria-live="polite">{announcement}</p>

	{#if loadStatus === 'loading'}
		<p>{t('settings.home.loading')}</p>
	{:else if loadStatus === 'error'}
		<p class="error" role="alert">{loadError}</p>
		<Button onclick={load}>{t('settings.home.retry')}</Button>
	{:else}
		<p class="save-status" class:failed={saveStatus === 'error'}>
			{#if saveStatus === 'saving'}
				{t('common.state.saving')}
			{:else if saveStatus === 'saved'}
				{t('settings.home.saved')}
			{/if}
		</p>

		{#if saveStatus === 'error'}
			<div class="save-error" role="alert">
				<p>{t('settings.home.saveFailed', { reason: saveError })}</p>
				<Button onclick={persist}>{t('settings.home.retry')}</Button>
				<Button variant="plain" onclick={discard}>{t('settings.home.discard')}</Button>
			</div>
		{/if}

		{#if session.features.status === 'loading' || session.features.status === 'idle'}
			<p class="hint">{t('settings.home.loadingFeatures')}</p>
		{:else if session.features.status === 'error'}
			<p class="error">
				{t('settings.home.featuresFailed')}
				<Button variant="plain" onclick={() => session.features.load()}>{t('settings.home.retry')}</Button>
			</p>
		{/if}
	{/if}
</Section>

{#if loadStatus === 'ready'}
	<Section title={t('settings.home.on')} level={3}>
		{#if onItems.length === 0}
			<p class="hint">{t('settings.home.noWidgets')}</p>
		{:else}
			<div class="items">
				<SortList
					items={onItems}
					key={(item) => item.widget.id}
					name={(item) => item.widget.title}
					label={t('settings.home.on')}
					onmove={(id, index) => moveTo(String(id), index)}
				>
					{#snippet row(item)}
						{@render widgetSwitch(item)}
					{/snippet}
				</SortList>
			</div>
		{/if}
	</Section>

	{#if offItems.length > 0}
		<Section title={t('settings.home.off')} level={3}>
			<ul class="items off">
				{#each offItems as item (item.widget.id)}
					<li>{@render widgetSwitch(item)}</li>
				{/each}
			</ul>
		</Section>
	{/if}

	{#if parked.length > 0}
		<p class="hint parked">
			{#each parked as widget, index (widget.id)}{index > 0 ? ', ' : ''}<strong>{widget.title}</strong
				> ({widget.feature}){/each}
			{t('settings.home.parked', { count: parked.length })}
		</p>
	{/if}

	{#if onItems.some((item) => item.widget.id === 'activity-heatmap')}
		<Section title={t('settings.home.heatmapLayout')} level={3}>
			<RadioList
				label={t('settings.home.heatmapLayout')}
				value={heatmapLayout}
				options={HEATMAP_LAYOUTS.map((option) => ({ value: option, label: t(LAYOUT_TEXT[option].label), sub: t(LAYOUT_TEXT[option].description) }))}
				onchange={(v) => void chooseLayout(v as HeatmapLayout)}
			/>
			<p class="hint">{t('settings.home.layoutStats')}</p>
			{#if layoutError}<p class="error">{layoutError}</p>{/if}
		</Section>
	{/if}

	<Section title={t('settings.home.preview')} level={3}>
		<p class="hint">
			{language ? t('settings.home.previewHintLanguage', { language }) : t('settings.home.previewHint')}
		</p>
		{#if preview.length === 0}
			<p class="preview-empty">{t('settings.home.previewEmpty')}</p>
		{:else}
			<ol class="preview">
				{#each preview as { widget, span } (widget.id)}
					<li class:span>{widget.title}</li>
				{/each}
			</ol>
		{/if}
	</Section>

	{#if !isDefault}
		<ActionPair quiet={{ label: t('settings.home.resetLabel'), onclick: () => (confirmingReset = true) }} />
	{/if}
	<ConfirmSheet
		bind:open={confirmingReset}
		title={t('settings.home.resetLabel')}
		text={t('settings.home.resetConfirm', { widgets: defaultTitles })}
		confirmLabel={t('settings.home.reset')}
		onconfirm={confirmReset}
	/>
{/if}

{#snippet widgetSwitch(item: EditorItem)}
	<div class="widget" data-widget={item.widget.id}>
		<SwitchRow
			label={item.widget.title}
			sub={item.applies ? item.widget.description : `${item.widget.description} ${t('settings.home.notFor', { language })} ${item.on ? t('settings.home.hiddenHere') : t('settings.home.ifAdded')}`}
			checked={item.on}
			onchange={(on) => void toggle(item, on)}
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
	.save-status {
		margin: 0;
		min-height: 1.2em;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.save-status.failed {
		color: var(--readable-bad);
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
	.error {
		margin: 0;
		color: var(--readable-bad);
	}
	.parked {
		margin-top: var(--space-2);
	}
	.preview {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.preview li {
		padding-block: var(--space-2);
		border-bottom: 1px solid var(--hair);
		font-size: var(--font-size-s);
	}
	.preview li.span {
		grid-column: 1 / -1;
	}
	.preview-empty {
		margin: 0;
		color: var(--readable-muted);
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
