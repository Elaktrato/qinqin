<script lang="ts">
	// Home's widgets and their edit mode (#493: edit Home in place, like a dashboard editor; before, Settings → Home
	// and navigation). Out of edit mode: the user's widgets in the grid (one column on phones, two from ~900px; wide
	// widgets and a normal one without a partner span the row, placeWidgets), then "Edit Home" at the end.
	//
	// In edit mode every change shows at once and saves as it happens (HomeLayout); a removal offers Undo.
	//   Wide screen: each widget keeps its content (inert, so a click does not open it) under a bar with a drag handle,
	//     Move up, Move down and Remove (×). A side panel has two tabs: the widgets that are not shown (a short
	//     description each; drag one into the grid at a place, or Add puts it at the end) and the bottom bar.
	//   Phone: each widget is a compact card (its name and the same buttons); a long press, or the handle, drags it.
	//     "Add widget" opens a sheet of the hidden widgets; the bottom bar's section follows.
	// The buttons are the way that needs no drag (keyboard, screen readers, switch access). Focus stays on the button
	// that moved a widget (or goes to the other one at an end); after a removal it goes to the next widget's ×; an added
	// or restored widget takes focus itself; every change is announced. A drag is a pointer drag (pointer events, so a
	// finger works too), Escape cancels it; nothing animates, so reduced motion needs nothing.
	//
	// The same `home-layout` row as before (layout.ts). Edit mode works on the widgets that can show in this workspace;
	// stored ids of other languages or of a switched-off feature keep their places (editor.ts).
	import { onMount, tick, untrack } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import type { MessageKey } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import {
		ActionPair,
		Button,
		ConfirmSheet,
		Icon,
		IconButton,
		InlineChoice,
		Row,
		Sheet,
		Tabs,
		UndoStrip
	} from '#lib/ui/index.ts';
	import { LONG_PRESS_MS, LONG_PRESS_SLOP } from '#lib/ui/longPress.ts';
	import { previewOrder } from '#lib/ui/sortList.ts';
	import { PHONE_MEDIA_QUERY } from '#lib/frame/breakpoint.ts';
	import NavLayoutEditor from '#lib/frame/NavLayoutEditor.svelte';
	import { useSession } from '#lib/context/context.ts';
	import { coreFeatures, widgetOffFeature } from '#lib/features/index.ts';
	import { allWidgets } from '../registry';
	import { coreWidgets } from '../core';
	import { DEFAULT_LAYOUT, homeEmptyReason, placeWidgets, resolveLayout } from '../layout';
	import { addWidgetAt, editableLayout, moveWidgetTo, resetLayout, toggleWidget } from '../editor';
	import { DEFAULT_HEATMAP_LAYOUT, HEATMAP_LAYOUTS, type HeatmapLayout } from '../options';
	import { heldOptions } from '../homeData';
	import type { WidgetDef } from '../types';
	import { insertIndex, nearestIndex, type Box } from './gridDrag';
	import { HeatmapChoice, type HomeLayout } from './homeLayout.svelte.ts';
	import type { HomeEditPart } from './editRequest.svelte.ts';

	let {
		layout,
		editing = $bindable(false),
		open = null
	}: {
		layout: HomeLayout;
		/** Edit mode is on (Home hides its head meanwhile). */
		editing?: boolean;
		/** A request to open edit mode at a part (the address `?edit`, a link from elsewhere): a new object each time. */
		open?: { part: HomeEditPart } | null;
	} = $props();

	const session = useSession();

	// The phone frame (lib/frame/breakpoint.ts): compact cards, the sheet and the bottom bar's section.
	let phone = $state(typeof matchMedia === 'function' && matchMedia(PHONE_MEDIA_QUERY).matches);

	const states = $derived(session.features.status === 'ready' ? session.features.list : []);
	const switchesSettled = $derived(session.features.status === 'ready' || session.features.status === 'error');
	// The widgets that can show in this workspace (its language, the features that are on).
	const available = $derived(allWidgets(states, session.workspaces.language));
	const onHome = $derived(resolveLayout(layout.stored, available, 'home'));
	const listed = $derived(onHome.map((widget) => widget.id));
	const hidden = $derived(available.filter((widget) => widget.surfaces.includes('home') && !listed.includes(widget.id)));
	const emptyReason = $derived(homeEmptyReason(layout.stored, onHome.length));
	const isDefault = $derived(JSON.stringify(editableLayout(layout.stored)) === JSON.stringify([...DEFAULT_LAYOUT]));

	// Stored ids of widgets this build knows whose feature is switched off: they stay in the layout and come back
	// with it (a quiet note in the list of hidden widgets).
	const parked = $derived.by(() => {
		if (session.features.status !== 'ready') return [];
		const shown = new Set(allWidgets(states, null).filter((w) => w.surfaces.includes('home')).map((w) => w.id));
		return editableLayout(layout.stored).flatMap((id) => {
			if (shown.has(id)) return [];
			for (const feature of coreFeatures) {
				const widget = feature.def.widgets?.find((w) => w.id === id);
				if (!widget) continue;
				const off = widgetOffFeature(widget, states) ?? feature.id;
				return [{ id, title: widget.title, feature: ownerLabel(off) }];
			}
			return [];
		});
	});

	function ownerLabel(owner: string): string {
		if (owner === 'core') return t('settings.home.core');
		return coreFeatures.find((f) => f.id === owner)?.title ?? owner;
	}

	// The default layout's titles, for the reset confirmation.
	const defaultTitles = $derived.by(() => {
		const known = [...coreWidgets, ...coreFeatures.flatMap((f) => f.def.widgets ?? [])];
		return DEFAULT_LAYOUT.map((id) => known.find((w) => w.id === id)?.title ?? id).reduce((before, after) =>
			t('settings.home.thenJoin', { before, after })
		);
	});

	// ---- The drag ----------------------------------------------------------------------------------------------
	// 'move': a widget of the grid; 'add': a hidden widget from the side panel. The boxes are measured once, when the
	// drag begins.
	type Drag =
		| { kind: 'move'; id: string; from: number; to: number; pointer: number; boxes: Box[] }
		| { kind: 'add'; widget: WidgetDef; to: number | null; pointer: number; boxes: Box[]; area: Box | null; x: number; y: number };
	let drag = $state<Drag | null>(null);
	let grid = $state<HTMLElement | null>(null);

	const shown = $derived.by((): WidgetDef[] => {
		if (drag?.kind === 'move') return previewOrder(onHome, drag.from, drag.to);
		if (drag?.kind === 'add' && drag.to !== null) {
			const out = [...onHome];
			out.splice(drag.to, 0, drag.widget);
			return out;
		}
		return onHome;
	});
	const placed = $derived(placeWidgets(shown));

	function box(el: Element): Box {
		const r = el.getBoundingClientRect();
		return { left: r.left, top: r.top, width: r.width, height: r.height };
	}

	function measure(): { boxes: Box[]; area: Box | null } {
		if (!grid) return { boxes: [], area: null };
		return { boxes: [...grid.querySelectorAll(':scope > [data-widget]')].map(box), area: box(grid) };
	}

	function beginMove(id: string, pointer: number): void {
		const from = listed.indexOf(id);
		if (from < 0 || listed.length < 2) return;
		drag = { kind: 'move', id, from, to: from, pointer, boxes: measure().boxes };
	}

	// The handle: a drag at once, with any pointer (a finger too: the handle takes no scroll).
	function grab(event: PointerEvent, id: string): void {
		if (event.button !== 0) return;
		event.preventDefault();
		event.stopPropagation();
		beginMove(id, event.pointerId);
	}

	// A hidden widget in the side panel: dragged into the grid at a place.
	function grabHidden(event: PointerEvent, widget: WidgetDef): void {
		if (event.button !== 0 || (event.target as Element).closest('button')) return;
		event.preventDefault();
		const { boxes, area } = measure();
		drag = { kind: 'add', widget, to: null, pointer: event.pointerId, boxes, area, x: event.clientX, y: event.clientY };
	}

	// A long press on a phone card starts the drag; moving first is a scroll.
	let press: { id: string; pointer: number; x: number; y: number; timer: ReturnType<typeof setTimeout> } | null = null;

	function pressStart(event: PointerEvent, id: string): void {
		if (event.pointerType === 'mouse' || (event.target as Element).closest('button, a, input, [role="radio"]')) return;
		clearPress();
		const timer = setTimeout(() => {
			const held = press;
			press = null;
			if (held) beginMove(held.id, held.pointer);
		}, LONG_PRESS_MS);
		press = { id, pointer: event.pointerId, x: event.clientX, y: event.clientY, timer };
	}

	function clearPress(): void {
		if (press) clearTimeout(press.timer);
		press = null;
	}

	const NEAR = 32; // px around the grid that still drops into it

	function pointerMove(event: PointerEvent): void {
		if (press && event.pointerId === press.pointer) {
			if (Math.hypot(event.clientX - press.x, event.clientY - press.y) > LONG_PRESS_SLOP) clearPress();
			return;
		}
		if (!drag || event.pointerId !== drag.pointer) return;
		if (drag.kind === 'move') {
			const to = nearestIndex(event.clientX, event.clientY, drag.boxes);
			if (to >= 0 && to !== drag.to) drag = { ...drag, to };
			return;
		}
		const { area } = drag;
		const inside =
			area !== null &&
			event.clientX >= area.left - NEAR &&
			event.clientX <= area.left + area.width + NEAR &&
			event.clientY >= area.top - NEAR &&
			event.clientY <= area.top + Math.max(area.height, 1) + NEAR;
		drag = { ...drag, x: event.clientX, y: event.clientY, to: inside ? insertIndex(event.clientX, event.clientY, drag.boxes) : null };
	}

	function pointerUp(event: PointerEvent): void {
		if (press && event.pointerId === press.pointer) clearPress();
		if (!drag || event.pointerId !== drag.pointer) return;
		const done = drag;
		drag = null;
		if (done.kind === 'move') {
			if (done.to !== done.from) void move(onHome[done.from], done.to);
		} else if (done.to !== null) {
			void add(done.widget, done.to);
		}
	}

	function pointerCancel(): void {
		clearPress();
		drag = null;
	}

	function keydown(event: KeyboardEvent): void {
		if (drag && event.key === 'Escape') {
			event.preventDefault();
			drag = null;
		}
	}

	onMount(() => {
		const query = typeof matchMedia === 'function' ? matchMedia(PHONE_MEDIA_QUERY) : null;
		const follow = (e: { matches: boolean }): void => {
			phone = e.matches;
		};
		query?.addEventListener('change', follow);
		// While a widget is dragged by touch the page does not scroll (a non-passive listener: Svelte's are passive).
		const noScroll = (e: TouchEvent): void => {
			if (drag) e.preventDefault();
		};
		document.addEventListener('touchmove', noScroll, { passive: false });
		return () => {
			query?.removeEventListener('change', follow);
			document.removeEventListener('touchmove', noScroll);
			clearPress();
		};
	});

	// ---- Changes ---------------------------------------------------------------------------------------------
	let announcement = $state('');
	let undo = $state<{ message: string; id: string; title: string; index: number } | null>(null);
	let confirmingReset = $state(false);
	let sheetOpen = $state(false);
	let panelTab = $state<string>('widgets');
	let addButton = $state<HTMLElement | undefined>();
	let editButton = $state<HTMLElement | undefined>();

	function say(text: string): void {
		announcement = text;
	}

	function widgetEl(id: string): HTMLElement | null {
		// Widget ids are plain words with dashes ('activity-heatmap').
		return grid?.querySelector<HTMLElement>(`:scope > [data-widget="${id}"]`) ?? null;
	}

	function focusAction(id: string, action: 'up' | 'down' | 'remove' | 'name'): void {
		const selector = action === 'name' ? '[data-name]' : `[data-action="${action}"]`;
		widgetEl(id)?.querySelector<HTMLElement>(selector)?.focus();
	}

	async function move(widget: WidgetDef, index: number, viaButton?: -1 | 1): Promise<void> {
		const count = listed.length;
		const at = Math.max(0, Math.min(count - 1, index));
		layout.set(moveWidgetTo(layout.stored, widget.id, at, listed));
		say(t('common.sort.moved', { item: widget.title, position: at + 1, count }));
		if (viaButton === undefined) return;
		await tick();
		const atEnd = viaButton === -1 ? at === 0 : at === count - 1;
		focusAction(widget.id, (viaButton === -1) !== atEnd ? 'up' : 'down');
	}

	async function remove(widget: WidgetDef): Promise<void> {
		const index = listed.indexOf(widget.id);
		const next = listed[index + 1] ?? listed[index - 1] ?? null;
		layout.set(toggleWidget(layout.stored, widget.id, false));
		// The strip is a polite status: it says what happened.
		undo = { message: t('settings.home.removed', { widget: widget.title }), id: widget.id, title: widget.title, index };
		await tick();
		if (next !== null) focusAction(next, 'remove');
		else if (phone) addButton?.focus();
		else document.querySelector<HTMLElement>('[data-home-edit-panel] [data-action="add"]')?.focus();
	}

	async function undoRemove(): Promise<void> {
		const last = undo;
		undo = null;
		if (!last) return;
		layout.set(addWidgetAt(layout.stored, last.id, last.index, listed));
		say(t('app.home.edit.restored', { widget: last.title }));
		await tick();
		if (editing) focusAction(last.id, 'name');
	}

	async function add(widget: WidgetDef, index?: number): Promise<void> {
		const count = listed.length + 1;
		const at = index === undefined ? count - 1 : Math.max(0, Math.min(count - 1, index));
		layout.set(addWidgetAt(layout.stored, widget.id, index, listed));
		say(t('settings.home.added', { widget: widget.title, position: at + 1, count }));
		await tick();
		focusAction(widget.id, 'name');
	}

	// The sheet gives focus back to Add widget as it closes; the widget just added takes it right after.
	async function addFromSheet(widget: WidgetDef): Promise<void> {
		sheetOpen = false;
		const count = listed.length + 1;
		layout.set(addWidgetAt(layout.stored, widget.id, undefined, listed));
		say(t('settings.home.added', { widget: widget.title, position: count, count }));
		await tick();
		await Promise.resolve();
		focusAction(widget.id, 'name');
	}

	function confirmReset(): void {
		confirmingReset = false;
		layout.set(resetLayout());
		say(t('settings.home.wasReset'));
	}

	// ---- The heatmap's layout (a widget option) ---------------------------------------------------------------
	const LAYOUT_TEXT: Record<HeatmapLayout, MessageKey> = {
		garden: 'settings.home.layout.garden',
		month: 'settings.home.layout.month',
		week: 'settings.home.layout.week'
	};
	const heatmap = new HeatmapChoice(session, heldOptions(session)?.heatmapLayout ?? DEFAULT_HEATMAP_LAYOUT);
	// The heatmap on Home reads the saved layout when it mounts: a saved choice mounts it again.
	let heatmapVersion = $state(0);

	async function chooseHeatmap(next: HeatmapLayout): Promise<void> {
		const saved = await heatmap.choose(next);
		if (saved) {
			heatmapVersion += 1;
			say(t('settings.home.layoutSaved', { layout: t(LAYOUT_TEXT[heatmap.saved]) }));
		} else if (heatmap.error) {
			say(heatmap.error);
		}
	}

	// ---- Entering and leaving -------------------------------------------------------------------------------
	async function start(part: HomeEditPart = 'widgets'): Promise<void> {
		const options = heldOptions(session);
		if (options) heatmap.loaded(options.heatmapLayout);
		editing = true;
		if (!phone) panelTab = part;
		await tick();
		if (part === 'bar' && phone) {
			const bar = document.getElementById('home-edit-bar');
			bar?.focus();
			bar?.scrollIntoView?.({ block: 'start' });
		} else if (part === 'bar') {
			document.querySelector<HTMLElement>('[data-home-edit-panel] [role="tab"][aria-selected="true"]')?.focus();
		} else {
			document.getElementById('home-edit-heading')?.focus();
		}
	}

	async function done(): Promise<void> {
		drag = null;
		sheetOpen = false;
		editing = false;
		await tick();
		editButton?.focus();
	}

	$effect(() => {
		const request = open;
		if (request !== null) untrack(() => void start(request.part));
	});
</script>

<svelte:window onpointermove={pointerMove} onpointerup={pointerUp} onpointercancel={pointerCancel} onkeydown={keydown} />

<p class="visually-hidden" role="status">{announcement}</p>

{#if editing}
	<div class="edit-head">
		<h2 id="home-edit-heading" class="edit-title" tabindex="-1">{t('app.home.edit.title')}</h2>
		<Button variant="primary" onclick={done}>{t('common.action.done')}</Button>
		<p class="hint">{t('app.home.edit.hint')}</p>
		<p class="save-status" class:failed={layout.saveStatus === 'error'}>
			{#if layout.saveStatus === 'saving'}{t('common.state.saving')}{:else if layout.saveStatus === 'saved'}{t('settings.home.saved')}{/if}
		</p>
		{#if layout.saveStatus === 'error'}
			<div class="save-error" role="alert">
				<p>{t('settings.home.saveFailed', { reason: layout.saveError })}</p>
				<Button onclick={() => void layout.persist()}>{t('settings.home.retry')}</Button>
				<Button
					variant="plain"
					onclick={() => {
						layout.discard();
						say(t('settings.home.discarded'));
					}}>{t('settings.home.discard')}</Button
				>
			</div>
		{/if}
	</div>
{/if}

<div class="edit-layout" class:editing class:wide={editing && !phone}>
	<div class="main">
		{#if placed.length > 0 || editing}
			<div
				class="widgets"
				class:editing
				class:compact={editing && phone}
				class:empty-grid={editing && placed.length === 0}
				data-widget-slot="home"
				role={editing ? 'list' : undefined}
				aria-label={editing ? t('app.home.edit.listLabel') : undefined}
				bind:this={grid}
			>
				{#each placed as { widget, span }, index (widget.id)}
					{@const Widget = widget.homeComponent ?? widget.component}
					{#if drag?.kind === 'add' && drag.widget.id === widget.id}
						<div class="widget drop" class:span role="listitem" aria-hidden="true">{widget.title}</div>
					{:else}
						<div
							class="widget"
							class:span
							class:dragging={drag?.kind === 'move' && drag.id === widget.id}
							data-widget={widget.id}
							role={editing ? 'listitem' : undefined}
							aria-label={editing ? widget.title : undefined}
							onpointerdown={editing && phone ? (event) => pressStart(event, widget.id) : undefined}
							oncontextmenu={editing && phone ? (event) => event.preventDefault() : undefined}
						>
							{#if editing}
								<div class="tools">
									<span class="grip" aria-hidden="true" onpointerdown={(event) => grab(event, widget.id)}><Icon name="grip" /></span>
									<!-- Takes focus when the widget was just added or brought back (script focus only). -->
									<span class="name" tabindex="-1" data-name>{widget.title}</span>
									<IconButton
										icon="arrow-up"
										size="s"
										label={t('common.sort.moveUp', { item: widget.title })}
										disabled={index === 0}
										data-action="up"
										onclick={() => void move(widget, index - 1, -1)}
									/>
									<IconButton
										icon="arrow-down"
										size="s"
										label={t('common.sort.moveDown', { item: widget.title })}
										disabled={index === placed.length - 1}
										data-action="down"
										onclick={() => void move(widget, index + 1, 1)}
									/>
									<IconButton
										icon="close"
										size="s"
										label={t('app.home.edit.remove', { widget: widget.title })}
										data-action="remove"
										onclick={() => void remove(widget)}
									/>
								</div>
								{#if phone}<p class="description">{widget.description}</p>{/if}
								{#if widget.id === 'activity-heatmap'}
									<div class="option">
										<InlineChoice
											label={t('settings.home.heatmapLayout')}
											sub={t('settings.home.layoutStats')}
											value={heatmap.value}
											options={HEATMAP_LAYOUTS.map((option) => ({ value: option, label: t(LAYOUT_TEXT[option]) }))}
											onchange={(value) => void chooseHeatmap(value as HeatmapLayout)}
										/>
										{#if heatmap.error}<p class="error">{heatmap.error}</p>{/if}
									</div>
								{/if}
							{/if}
							<div class="content" inert={editing} hidden={editing && phone}>
								{#if widget.id === 'activity-heatmap'}
									{#key heatmapVersion}<Widget />{/key}
								{:else}
									<Widget />
								{/if}
							</div>
						</div>
					{/if}
				{/each}
			</div>
			{#if editing && placed.length === 0}
				<p class="hint empty-edit">{t('app.home.edit.empty')}</p>
			{/if}
		{:else if switchesSettled}
			<p class="empty">
				{emptyReason === 'none-chosen' ? t('app.home.noWidgets') : t('app.home.noWidgetsHere')}
				<Msg key="app.home.edit.emptyLink"
					>{#snippet link(text: string)}<button type="button" class="link" onclick={() => void start()}>{text}</button>{/snippet}</Msg
				>
			</p>
		{/if}

		{#if editing && phone}
			<div class="add-row">
				<Button icon="add" wide bind:element={addButton} onclick={() => (sheetOpen = true)}>{t('app.home.edit.add')}</Button>
			</div>
		{/if}
		{#if editing && !isDefault}
			<ActionPair quiet={{ label: t('settings.home.resetLabel'), onclick: () => (confirmingReset = true) }} />
		{/if}
	</div>

	{#if editing && !phone}
		<aside class="side" aria-label={t('app.home.edit.title')} data-home-edit-panel>
			<Tabs
				label={t('app.home.edit.title')}
				tabs={[
					{ id: 'widgets', label: t('app.home.edit.tabWidgets') },
					{ id: 'bar', label: t('settings.navLayout.barTitle') }
				]}
				bind:selected={panelTab}
			>
				{#snippet panel(id)}
					{#if id === 'bar'}
						<NavLayoutEditor level={3} />
					{:else}
						{@render hiddenList()}
					{/if}
				{/snippet}
			</Tabs>
		</aside>
	{/if}
</div>

{#if editing && phone}
	<!-- The bottom bar's part: its own sections are named by their headings; focus lands here for `?edit=bar`. -->
	<div id="home-edit-bar" class="bar-part" tabindex="-1">
		<NavLayoutEditor level={2} />
	</div>
	<div class="done-row">
		<!-- The second Done, at the end of a long phone page; the primary one is at the top (one primary per view). -->
		<Button wide onclick={done}>{t('common.action.done')}</Button>
	</div>
{/if}

{#if !editing && (placed.length > 0 || switchesSettled)}
	<div class="edit-entry">
		<Button variant="plain" icon="edit" bind:element={editButton} onclick={() => void start()}>{t('app.home.edit.title')}</Button>
	</div>
{/if}

<Sheet
	bind:open={sheetOpen}
	label={t('app.home.edit.add')}
	title={t('app.home.edit.add')}
	returnFocus={() => addButton ?? null}
>
	{#if hidden.length === 0}
		<p class="hint">{t('app.home.edit.allShown')}</p>
	{:else}
		<ul class="sheet-list">
			{#each hidden as widget (widget.id)}
				<li>
					<Row label={widget.title} sub={widget.description} onclick={() => addFromSheet(widget)}>
						{#snippet lead()}<Icon name="add" />{/snippet}
					</Row>
				</li>
			{/each}
		</ul>
	{/if}
	{@render parkedNote()}
</Sheet>

<ConfirmSheet
	bind:open={confirmingReset}
	title={t('settings.home.resetLabel')}
	text={t('settings.home.resetConfirm', { widgets: defaultTitles })}
	confirmLabel={t('settings.home.reset')}
	onconfirm={confirmReset}
/>

{#if undo}
	<UndoStrip message={undo.message} onaction={() => void undoRemove()} ondismiss={() => (undo = null)} />
{/if}

{#if drag?.kind === 'add'}
	<div class="chip" aria-hidden="true" style:left="{drag.x}px" style:top="{drag.y}px">{drag.widget.title}</div>
{/if}

{#snippet hiddenList()}
	<h3 class="list-title">{t('settings.home.off')}</h3>
	{#if session.features.status === 'loading' || session.features.status === 'idle'}
		<p class="hint">{t('settings.home.loadingFeatures')}</p>
	{:else if session.features.status === 'error'}
		<p class="hint">
			{t('settings.home.featuresFailed')}
			<Button variant="plain" onclick={() => session.features.load()}>{t('settings.home.retry')}</Button>
		</p>
	{/if}
	{#if hidden.length === 0}
		<p class="hint">{t('app.home.edit.allShown')}</p>
	{:else}
		<ul class="hidden-list">
			{#each hidden as widget (widget.id)}
				<li data-hidden-widget={widget.id} onpointerdown={(event) => grabHidden(event, widget)}>
					<span class="grip" aria-hidden="true"><Icon name="grip" /></span>
					<span class="text">
						<span class="title">{widget.title}</span>
						<span class="description">{widget.description}</span>
					</span>
					<Button
						variant="plain"
						icon="add"
						data-action="add"
						aria-label={t('app.home.edit.addNamed', { widget: widget.title })}
						onclick={() => void add(widget)}>{t('app.home.edit.addShort')}</Button
					>
				</li>
			{/each}
		</ul>
	{/if}
	{@render parkedNote()}
{/snippet}

{#snippet parkedNote()}
	{#if parked.length > 0}
		<p class="hint parked">
			{#each parked as widget, index (widget.id)}{index > 0 ? ', ' : ''}<strong>{widget.title}</strong
				> ({widget.feature}){/each}
			{t('settings.home.parked', { count: parked.length })}
		</p>
	{/if}
{/snippet}

<style>
	/* One column on phones, two from ~900 px; wide widgets and a normal
	   one without a partner span the row (placeWidgets). */
	.widgets {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-6) var(--space-5);
		margin-top: var(--space-6);
	}

	@media (min-width: 900px) {
		.widgets:not(.compact) {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}

		.widgets:not(.compact) .widget.span {
			grid-column: 1 / -1;
		}
	}

	.widget {
		min-width: 0;
	}

	/* A widget with nothing to show renders nothing (Continue course without a course, #225): no empty grid cell. */
	.widgets:not(.editing) .widget:has(> .content:empty) {
		display: none;
	}

	.hint {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.empty {
		margin-top: var(--space-6);
		color: var(--readable-muted);
	}

	.link {
		padding: 0;
		border: 0;
		background: none;
		color: var(--accent);
		font: inherit;
		text-decoration: underline;
		cursor: pointer;
	}

	.edit-entry {
		display: flex;
		justify-content: center;
		margin-top: var(--space-6);
	}

	/* ---- Edit mode ---- */
	.edit-head {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		align-items: center;
		gap: var(--space-1) var(--space-3);
	}

	.edit-head .hint,
	.edit-head .save-status,
	.edit-head .save-error {
		grid-column: 1 / -1;
	}

	.edit-title {
		margin: 0;
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
	}

	.edit-title:focus {
		outline: none;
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
		margin: var(--space-1) 0 0;
		color: var(--readable-bad);
		font-size: var(--font-size-s);
	}

	.widgets.editing {
		gap: var(--space-4);
	}

	.widgets.editing .widget {
		box-sizing: border-box;
		padding: var(--space-2) var(--space-3) var(--space-3);
		border: 1px solid var(--line);
		border-radius: var(--radius-large);
		background: var(--panel);
	}

	/* A widget whose name took focus (added or brought back) shows it on the whole card. */
	.widgets.editing .widget:has(.name:focus) {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}

	.name:focus {
		outline: none;
	}

	.widgets.editing .widget.dragging {
		background: var(--selected-wash);
		border-color: var(--accent);
	}

	.widget.drop {
		display: grid;
		place-items: center;
		min-height: 5rem;
		border: 1px dashed var(--accent);
		background: var(--selected-wash);
		border-radius: var(--radius-large);
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.widgets.empty-grid {
		min-height: 6rem;
		border: 1px dashed var(--line);
		border-radius: var(--radius-large);
	}

	.empty-edit {
		margin-top: var(--space-2);
	}

	.tools {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		min-height: var(--hit);
	}

	.grip {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		flex: none;
		inline-size: var(--hit);
		block-size: var(--hit);
		color: var(--readable-muted);
		cursor: grab;
		touch-action: none;
	}

	.widget.dragging .grip {
		cursor: grabbing;
	}

	/* The name is the card on a phone; a wide screen shows the widget's own heading under the bar. */
	.name {
		flex: 1 1 auto;
		min-width: 0;
		font-weight: var(--weight-heavy);
		overflow-wrap: anywhere;
	}

	.widgets:not(.compact) .name {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
		font-weight: var(--weight-medium);
	}

	.description {
		margin: 0 0 0 calc(var(--hit) + var(--space-1));
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.option {
		margin-block: var(--space-2);
	}

	/* A phone card is pressed and held to drag it: no text selection or system menu meanwhile. */
	.widgets.compact .widget {
		user-select: none;
		-webkit-user-select: none;
		-webkit-touch-callout: none;
	}

	.add-row,
	.done-row {
		margin-top: var(--space-4);
	}

	.bar-part {
		margin-top: var(--space-6);
	}

	.bar-part:focus {
		outline: none;
	}

	/* A wide screen: the side panel beside the grid once both fit, under it before. */
	.edit-layout.wide {
		display: grid;
		gap: var(--space-6);
	}

	@media (min-width: 1100px) {
		.edit-layout.wide {
			grid-template-columns: minmax(0, 1fr) 20rem;
			align-items: start;
		}

		.side {
			position: sticky;
			top: calc(var(--safe-top) + var(--space-4));
			margin-top: var(--space-6);
			max-height: calc(100dvh - 2 * var(--space-6));
			overflow-y: auto;
		}
	}

	.side {
		box-sizing: border-box;
		padding: var(--space-3) var(--space-4) var(--space-4);
		border: 1px solid var(--line);
		border-radius: var(--radius-large);
		background: var(--panel);
	}

	.list-title {
		margin: var(--space-3) 0 var(--space-2);
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.hidden-list,
	.sheet-list {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.hidden-list li {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		min-height: var(--row-min);
		border-bottom: 1px solid var(--hair);
		cursor: grab;
		touch-action: none;
		user-select: none;
	}

	.hidden-list .text {
		display: grid;
		flex: 1 1 auto;
		min-width: 0;
		padding-block: var(--space-2);
	}

	.hidden-list .title {
		font-weight: var(--weight-heavy);
		font-size: var(--font-size-s);
	}

	.hidden-list .description {
		margin: 0;
		font-size: var(--font-size-xs);
	}

	.parked {
		margin-top: var(--space-3);
	}

	/* The hidden widget under the pointer while it is dragged in (placed at the pointer by its style). */
	.chip {
		position: fixed;
		z-index: var(--layer-float);
		margin: var(--space-2) 0 0 var(--space-2);
		padding: var(--space-1) var(--space-3);
		border-radius: 999px;
		background: var(--text);
		color: var(--panel);
		font-size: var(--font-size-s);
		font-weight: var(--weight-heavy);
		box-shadow: var(--shadow-float);
		pointer-events: none;
		white-space: nowrap;
	}

	@media (forced-colors: active) {
		.chip,
		.side,
		.widgets.editing .widget {
			border: 1px solid CanvasText;
		}
	}
</style>
