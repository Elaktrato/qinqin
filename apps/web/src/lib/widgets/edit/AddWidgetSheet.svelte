<script lang="ts">
	// The phone's "Add widget" sheet in Home's edit mode (HomeWidgets, #493): the parts outside the grid that are off
	// and the hidden widgets; a tap brings one back (HomeWidgets closes the sheet and moves focus on).
	import { t } from '#lib/i18n/index.ts';
	import { Icon, Row, Sheet } from '#lib/ui/index.ts';
	import type { WidgetDef } from '../types';
	import type { HomeSection } from './homeSection.ts';
	import type { ParkedWidget } from './homeWidgetsView';
	import ParkedNote from './ParkedNote.svelte';

	let {
		open = $bindable(false),
		hidden,
		sections,
		parked,
		returnFocus,
		onadd,
		onrestore
	}: {
		open?: boolean;
		hidden: readonly WidgetDef[];
		/** The parts outside the grid that are off (homeSection.ts). */
		sections: readonly HomeSection[];
		parked: readonly ParkedWidget[];
		returnFocus: () => HTMLElement | null;
		onadd: (widget: WidgetDef) => void;
		onrestore: (section: HomeSection) => void;
	} = $props();
</script>

<Sheet bind:open label={t('app.home.edit.add')} title={t('app.home.edit.add')} {returnFocus}>
	{#if hidden.length === 0 && sections.length === 0}
		<p class="hint">{t('app.home.edit.allShown')}</p>
	{:else}
		<ul class="sheet-list">
			{#each sections as section (section.id)}
				<li data-hidden-section={section.id}>
					<Row label={section.title} sub={section.description} onclick={() => onrestore(section)}>
						{#snippet lead()}<Icon name="add" />{/snippet}
					</Row>
				</li>
			{/each}
			{#each hidden as widget (widget.id)}
				<li>
					<Row label={widget.title} sub={widget.description} onclick={() => onadd(widget)}>
						{#snippet lead()}<Icon name="add" />{/snippet}
					</Row>
				</li>
			{/each}
		</ul>
	{/if}
	<ParkedNote {parked} />
</Sheet>

<style>
	.hint {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.sheet-list {
		list-style: none;
		margin: 0;
		padding: 0;
	}
</style>
