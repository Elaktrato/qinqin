<script lang="ts">
	// Home's widgets and their edit mode (#493: edit Home in place, like a dashboard editor; before, Settings → Home
	// and navigation). Out of edit mode: the user's widgets in the grid (one column on phones, two from ~900px; wide
	// widgets and a normal one without a partner span the row, placeWidgets), then "Edit Home" at the end.
	//
	// In edit mode every change shows at once and saves as it happens (HomeLayout); a removal offers Undo. Opening it
	// (and coming back to the tab) reads the layout again, and changes wait for that read ("Loading…"; a failed read
	// says so with Retry), so a save never builds on an old copy. Done waits for a save under way and stays open after a
	// failed one; a save that fails out of edit mode (an Undo after Done) keeps its alert on Home.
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
	import { ActionPair, Button, ConfirmSheet, Icon, IconButton, Tabs, UndoStrip } from '#lib/ui/index.ts';
	import { PHONE_MEDIA_QUERY, followPhoneFrame } from '#lib/frame/breakpoint.ts';
	import NavLayoutEditor, { type NavSaveStatus } from '#lib/frame/NavLayoutEditor.svelte';
	import { useSession } from '#lib/context/context.ts';
	import { allWidgets } from '../registry';
	import { DEFAULT_LAYOUT, homeEmptyReason, placeWidgets, resolveLayout } from '../layout';
	import { addWidgetAt, editableLayout, moveWidgetTo, resetLayout, toggleWidget } from '../editor';
	import { DEFAULT_HEATMAP_LAYOUT } from '../options';
	import { heldOptions, refreshOptions } from '../homeData';
	import type { WidgetDef } from '../types';
	import AddWidgetSheet from './AddWidgetSheet.svelte';
	import HeatmapOption from './HeatmapOption.svelte';
	import HiddenWidgetList from './HiddenWidgetList.svelte';
	import { HomeDrag } from './homeDrag.svelte.ts';
	import HomeEditStatus from './HomeEditStatus.svelte';
	import HomeEmpty from './HomeEmpty.svelte';
	import { SaveWaiters, clampSlot, focusAfterMove, restoreAt, type UndoEntry } from './homeEdits';
	import { HeatmapChoice, type HomeLayout } from './homeLayout.svelte.ts';
	import type { HomeEditPart } from './editRequest.svelte.ts';
	import type { HomeSection } from './homeSection.ts';
	import { defaultLayoutTitles, parkedWidgets, previewWidgets } from './homeWidgetsView';

	let {
		layout,
		editing = $bindable(false),
		open = null,
		sections = []
	}: {
		layout: HomeLayout;
		/** Edit mode is on (Home hides its head meanwhile). */
		editing?: boolean;
		/** A request to open edit mode at a part (the address `?edit`, a link from elsewhere): a new object each time. */
		open?: { part: HomeEditPart } | null;
		/**
		 * Parts of Home outside the grid that edit mode still lists (the start offer, homeSection.ts): a card with × above
		 * the widgets while one shows, an entry of the hidden list while it is off. They keep their place on Home.
		 */
		sections?: readonly HomeSection[];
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
	const hidden = $derived(
		available.filter((widget) => widget.surfaces.includes('home') && !listed.includes(widget.id))
	);
	const shownSections = $derived(sections.filter((section) => section.state === 'shown'));
	const hiddenSections = $derived(sections.filter((section) => section.state === 'hidden'));
	const emptyReason = $derived(homeEmptyReason(layout.stored, onHome.length));
	const isDefault = $derived(JSON.stringify(editableLayout(layout.stored)) === JSON.stringify([...DEFAULT_LAYOUT]));

	// Widgets parked by a switched-off feature (homeWidgetsView.ts): a quiet note in the list of hidden widgets.
	const parked = $derived(session.features.status === 'ready' ? parkedWidgets(states, layout.stored) : []);

	// The default layout's titles, for the reset confirmation.
	const defaultTitles = $derived(defaultLayoutTitles());

	// ---- The drag (homeDrag.svelte.ts) -------------------------------------------------------------------------
	const pointerDrag = new HomeDrag(
		{
			// Changes wait while the layout is read again (HomeLayout.canEdit).
			locked: () => !layout.canEdit,
			listed: () => listed,
			onmove: (id, to) => {
				// The dragged widget by its id: the layout may have changed under the drag.
				const widget = onHome.find((w) => w.id === id);
				if (widget) void move(widget, to);
			},
			onadd: (widget, to) => void add(widget, to)
		},
		session.deps.timers
	);
	const drag = $derived(pointerDrag.drag);

	const shown = $derived(previewWidgets(onHome, drag));
	const placed = $derived(placeWidgets(shown));

	onMount(() => {
		const stopPhone = followPhoneFrame((matches) => (phone = matches));
		// While a widget is dragged by touch the page does not scroll (a non-passive listener: Svelte's are passive).
		const noScroll = (e: TouchEvent): void => {
			if (drag) e.preventDefault();
		};
		document.addEventListener('touchmove', noScroll, { passive: false });
		// Back in the tab while editing: another device may have changed the layout meanwhile.
		const back = (): void => {
			if (editing && document.visibilityState === 'visible') void syncFresh();
		};
		document.addEventListener('visibilitychange', back);
		return () => {
			stopPhone();
			document.removeEventListener('touchmove', noScroll);
			document.removeEventListener('visibilitychange', back);
			pointerDrag.dispose();
		};
	});

	// ---- Changes ---------------------------------------------------------------------------------------------
	let announcement = $state('');
	// What Undo brings back (homeEdits.ts): a widget into its slot of the whole stored layout, or a part outside the grid.
	let undo = $state<UndoEntry | null>(null);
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
		return pointerDrag.grid?.querySelector<HTMLElement>(`:scope > [data-widget="${id}"]`) ?? null;
	}

	function focusAction(id: string, action: 'up' | 'down' | 'remove' | 'name'): void {
		const selector = action === 'name' ? '[data-name]' : `[data-action="${action}"]`;
		widgetEl(id)?.querySelector<HTMLElement>(selector)?.focus();
	}

	async function move(widget: WidgetDef, index: number, viaButton?: -1 | 1): Promise<void> {
		const count = listed.length;
		const at = clampSlot(index, count);
		if (!layout.set(moveWidgetTo(layout.stored, widget.id, at, listed))) return;
		say(t('common.sort.moved', { item: widget.title, position: at + 1, count }));
		if (viaButton === undefined) return;
		await tick();
		focusAction(widget.id, focusAfterMove(viaButton, at, count));
	}

	// Where focus goes when no widget is left to take it: Add widget (phone), the panel's first Add while its widget
	// list shows, else the edit mode's heading.
	function focusAfterLast(): void {
		const panelAdd =
			panelTab === 'widgets'
				? document.querySelector<HTMLElement>('[data-home-edit-panel] [data-action="add"]')
				: null;
		const target = phone ? addButton : panelAdd;
		if (target) target.focus();
		else document.getElementById('home-edit-heading')?.focus();
	}

	async function remove(widget: WidgetDef): Promise<void> {
		const index = listed.indexOf(widget.id);
		const next = listed[index + 1] ?? listed[index - 1] ?? null;
		const slot = editableLayout(layout.stored).indexOf(widget.id);
		if (!layout.set(toggleWidget(layout.stored, widget.id, false))) return;
		// The strip is a polite status: it says what happened.
		undo = {
			message: t('settings.home.removed', { widget: widget.title }),
			id: widget.id,
			title: widget.title,
			index: slot
		};
		await tick();
		if (next !== null) focusAction(next, 'remove');
		else focusAfterLast();
	}

	function focusSection(id: string): void {
		document.querySelector<HTMLElement>(`[data-home-section="${id}"] [data-name]`)?.focus();
	}

	// A part outside the grid (the start offer): its owner keeps the choice; focus goes on to the first widget's ×.
	async function removeSection(section: HomeSection): Promise<void> {
		section.remove();
		undo = {
			message: t('settings.home.removed', { widget: section.title }),
			id: section.id,
			title: section.title,
			index: -1,
			section
		};
		await tick();
		if (listed.length > 0) focusAction(listed[0], 'remove');
		else focusAfterLast();
	}

	async function restoreSection(section: HomeSection): Promise<void> {
		section.restore();
		say(t('app.home.edit.restored', { widget: section.title }));
		await tick();
		if (editing) focusSection(section.id);
		else editButton?.focus();
	}

	async function restoreSectionFromSheet(section: HomeSection): Promise<void> {
		sheetOpen = false;
		await tick();
		await Promise.resolve();
		await restoreSection(section);
	}

	async function undoRemove(): Promise<void> {
		const last = undo;
		undo = null;
		if (!last) return;
		if (last.section) {
			await restoreSection(last.section);
			return;
		}
		// Back into its exact slot of the stored layout; anything changed since keeps its place.
		if (!layout.set(restoreAt(layout.stored, last.id, last.index))) return;
		say(t('app.home.edit.restored', { widget: last.title }));
		await tick();
		// Out of edit mode the widget has nothing to focus: the Edit home page button stays the place to be.
		if (editing) focusAction(last.id, 'name');
		else editButton?.focus();
	}

	async function add(widget: WidgetDef, index?: number): Promise<void> {
		const count = listed.length + 1;
		const at = index === undefined ? count - 1 : clampSlot(index, count);
		if (!layout.set(addWidgetAt(layout.stored, widget.id, index, listed))) return;
		say(t('settings.home.added', { widget: widget.title, position: at + 1, count }));
		await tick();
		focusAction(widget.id, 'name');
	}

	// The sheet gives focus back to Add widget as it closes; the widget just added takes it right after.
	async function addFromSheet(widget: WidgetDef): Promise<void> {
		sheetOpen = false;
		const count = listed.length + 1;
		if (!layout.set(addWidgetAt(layout.stored, widget.id, undefined, listed))) return;
		say(t('settings.home.added', { widget: widget.title, position: count, count }));
		await tick();
		await Promise.resolve();
		focusAction(widget.id, 'name');
	}

	function confirmReset(): void {
		confirmingReset = false;
		if (layout.set(resetLayout())) say(t('settings.home.wasReset'));
	}

	// ---- The heatmap's layout (a widget option) ---------------------------------------------------------------
	const heatmap = new HeatmapChoice(session, heldOptions(session)?.heatmapLayout ?? DEFAULT_HEATMAP_LAYOUT);
	// The heatmap on Home reads the saved layout when it mounts: a saved choice mounts it again (HeatmapOption).
	let heatmapVersion = $state(0);

	// ---- Entering and leaving -------------------------------------------------------------------------------
	// The bottom bar editor's save state (NavLayoutEditor): Done waits for its save as for the layout's.
	let barStatus = $state<NavSaveStatus>('idle');
	let closing = $state(false);

	// The layout (and the heatmap's layout) fresh from the server before changes build on them.
	async function syncFresh(): Promise<void> {
		refreshOptions(session).then(
			(options) => heatmap.loaded(options.heatmapLayout),
			() => {}
		);
		await layout.refresh();
	}

	async function start(part: HomeEditPart = 'widgets'): Promise<void> {
		// Asked for the widgets while open: nothing to do (the panel and focus stay where they are).
		if (editing && part === 'widgets') return;
		if (!editing) {
			const options = heldOptions(session);
			if (options) heatmap.loaded(options.heatmapLayout);
			void syncFresh();
		}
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

	// The failed save's strip goes away with Retry (once saved) or Discard: focus moves on to where the person was
	// working (the heading in edit mode, Edit home page out of it) instead of falling to the page.
	async function afterStrip(): Promise<void> {
		await tick();
		if (document.activeElement !== document.body && document.activeElement !== null) return;
		if (editing) document.getElementById('home-edit-heading')?.focus();
		else editButton?.focus();
	}

	async function retrySave(): Promise<void> {
		await layout.persist();
		if (layout.saveStatus !== 'error') await afterStrip();
	}

	async function discardSave(): Promise<void> {
		layout.discard();
		say(t('settings.home.discarded'));
		await afterStrip();
	}

	// Saves still under way: resolved once neither the layout nor the bar is saving.
	const waiters = new SaveWaiters();
	$effect(() => {
		if (layout.saveStatus === 'saving' || barStatus === 'saving') return;
		waiters.release();
	});

	function settled(): Promise<void> {
		return waiters.wait(layout.saveStatus === 'saving' || barStatus === 'saving');
	}

	// Done waits for a save under way ("Saving…" shows meanwhile); a failed one keeps edit mode open with its
	// Retry / Discard, so Home never shows a layout that is not saved without saying so.
	async function done(): Promise<void> {
		pointerDrag.cancel();
		sheetOpen = false;
		closing = true;
		await settled();
		closing = false;
		if (!editing) return;
		if (layout.saveStatus === 'error') {
			document.querySelector<HTMLElement>('[data-home-save-error] button')?.focus();
			return;
		}
		if (barStatus === 'error') {
			if (!phone) panelTab = 'bar';
			await tick();
			document.querySelector<HTMLElement>('[data-home-edit-bar] .save-error button')?.focus();
			return;
		}
		editing = false;
		await tick();
		editButton?.focus();
	}

	$effect(() => {
		const request = open;
		if (request !== null) untrack(() => void start(request.part));
	});
</script>

<svelte:window
	onpointermove={(event) => pointerDrag.pointerMove(event)}
	onpointerup={(event) => pointerDrag.pointerUp(event)}
	onpointercancel={() => pointerDrag.pointerCancel()}
	onkeydown={(event) => pointerDrag.keydown(event)}
/>

<p class="visually-hidden" role="status">{announcement}</p>

<HomeEditStatus
	{layout}
	{editing}
	{closing}
	ondone={done}
	onsync={() => void syncFresh()}
	onretry={() => void retrySave()}
	ondiscard={() => void discardSave()}
/>

<div class="edit-layout" class:editing class:wide={editing && !phone}>
	<div class="main">
		{#if editing && shownSections.length > 0}
			<!-- Parts above the head (the start offer): they keep their place, so only × (no handle, no moving). -->
			<div class="widgets editing compact sections">
				{#each shownSections as section (section.id)}
					<div class="widget" role="group" aria-label={section.title} data-home-section={section.id}>
						<div class="tools">
							<span class="grip-space" aria-hidden="true"></span>
							<span class="name" tabindex="-1" data-name>{section.title}</span>
							<IconButton
								icon="close"
								size="s"
								label={t('app.home.edit.remove', { widget: section.title })}
								data-action="remove"
								onclick={() => void removeSection(section)}
							/>
						</div>
						{#if section.description}<p class="description">{section.description}</p>{/if}
					</div>
				{/each}
			</div>
		{/if}
		{#if placed.length > 0 || editing}
			<div
				class="widgets"
				class:editing
				class:compact={editing && phone}
				class:empty-grid={editing && placed.length === 0}
				data-widget-slot="home"
				role={editing ? 'list' : undefined}
				aria-label={editing ? t('app.home.edit.listLabel') : undefined}
				bind:this={pointerDrag.grid}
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
							onpointerdown={editing && phone
								? (event) => pointerDrag.pressStart(event, widget.id)
								: undefined}
							oncontextmenu={editing && phone ? (event) => event.preventDefault() : undefined}
						>
							{#if editing}
								<div class="tools">
									<span
										class="grip"
										aria-hidden="true"
										onpointerdown={(event) => pointerDrag.grab(event, widget.id)}
									>
										<Icon name="grip" />
									</span>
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
									<HeatmapOption {heatmap} onsaved={() => (heatmapVersion += 1)} onsay={say} />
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
			<HomeEmpty reason={emptyReason} onedit={() => void start()} />
		{/if}

		{#if editing && phone}
			<div class="add-row">
				<Button icon="add" wide bind:element={addButton} onclick={() => (sheetOpen = true)}>
					{t('app.home.edit.add')}
				</Button>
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
				<!-- Both parts stay mounted, the other one hidden: switching tabs never reloads the bar editor (its read
				     could land on top of a pin still saving) nor drops a change that failed to save. -->
				{#snippet panel(id)}
					<div hidden={id !== 'widgets'}>
						<HiddenWidgetList
							{hidden}
							sections={hiddenSections}
							{parked}
							ongrab={(event, widget) => pointerDrag.grabHidden(event, widget)}
							onadd={(widget) => void add(widget)}
							onrestore={(section) => void restoreSection(section)}
						/>
					</div>
					<div hidden={id !== 'bar'} data-home-edit-bar>
						<NavLayoutEditor level={3} bind:status={barStatus} />
					</div>
				{/snippet}
			</Tabs>
		</aside>
	{/if}
</div>

{#if editing && phone}
	<!-- The bottom bar's part: its own sections are named by their headings; focus lands here for `?edit=bar`. -->
	<div id="home-edit-bar" class="bar-part" tabindex="-1" data-home-edit-bar>
		<NavLayoutEditor level={2} bind:status={barStatus} />
	</div>
	<div class="done-row">
		<!-- The second Done, at the end of a long phone page; the primary one is at the top (one primary per view). -->
		<Button wide onclick={done}>{t('common.action.done')}</Button>
	</div>
{/if}

{#if !editing && (placed.length > 0 || switchesSettled)}
	<div class="edit-entry">
		<Button variant="plain" icon="edit" bind:element={editButton} onclick={() => void start()}>
			{t('app.home.edit.title')}
		</Button>
	</div>
{/if}

<AddWidgetSheet
	bind:open={sheetOpen}
	{hidden}
	sections={hiddenSections}
	{parked}
	returnFocus={() => addButton ?? null}
	onadd={(widget) => void addFromSheet(widget)}
	onrestore={(section) => void restoreSectionFromSheet(section)}
/>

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

	.edit-entry {
		display: flex;
		justify-content: center;
		margin-top: var(--space-6);
	}

	/* ---- Edit mode ---- */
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

	/* The handle's room where nothing can be dragged (a part above the head): names line up with the widgets'. */
	.grip-space {
		flex: none;
		inline-size: var(--hit);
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
