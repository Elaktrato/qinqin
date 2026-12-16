<script lang="ts">
	// The side panel's list of what Home does not show (HomeWidgets' edit mode on a wide screen, #493): the parts
	// outside the grid that are off and the hidden widgets, each with a short description and Add. A hidden widget is
	// also dragged into the grid at a place (HomeWidgets starts the drag from `ongrab`).
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Icon } from '#lib/ui/index.ts';
	import type { WidgetDef } from '../types';
	import type { HomeSection } from './homeSection.ts';
	import type { ParkedWidget } from './homeWidgetsView';
	import ParkedNote from './ParkedNote.svelte';

	let {
		hidden,
		sections,
		parked,
		ongrab,
		onadd,
		onrestore
	}: {
		hidden: readonly WidgetDef[];
		/** The parts outside the grid that are off (homeSection.ts). */
		sections: readonly HomeSection[];
		parked: readonly ParkedWidget[];
		ongrab: (event: PointerEvent, widget: WidgetDef) => void;
		onadd: (widget: WidgetDef) => void;
		onrestore: (section: HomeSection) => void;
	} = $props();

	const session = useSession();
</script>

<h3 class="list-title">{t('settings.home.off')}</h3>
{#if session.features.status === 'loading' || session.features.status === 'idle'}
	<p class="hint">{t('settings.home.loadingFeatures')}</p>
{:else if session.features.status === 'error'}
	<p class="hint">
		{t('settings.home.featuresFailed')}
		<Button variant="plain" onclick={() => session.features.load()}>{t('settings.home.retry')}</Button>
	</p>
{/if}
{#if hidden.length === 0 && sections.length === 0}
	<p class="hint">{t('app.home.edit.allShown')}</p>
{:else}
	<ul class="hidden-list">
		<!-- A part above the head comes back to its own place: Add only, no drag into the grid. -->
		{#each sections as section (section.id)}
			<li class="fixed" data-hidden-section={section.id}>
				<span class="grip-space" aria-hidden="true"></span>
				<span class="text">
					<span class="title">{section.title}</span>
					{#if section.description}<span class="description">{section.description}</span>{/if}
				</span>
				<Button
					variant="plain"
					icon="add"
					data-action="add"
					aria-label={t('app.home.edit.addNamed', { widget: section.title })}
					onclick={() => onrestore(section)}
				>
					{t('app.home.edit.addShort')}
				</Button>
			</li>
		{/each}
		{#each hidden as widget (widget.id)}
			<li data-hidden-widget={widget.id} onpointerdown={(event) => ongrab(event, widget)}>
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
					onclick={() => onadd(widget)}
				>
					{t('app.home.edit.addShort')}
				</Button>
			</li>
		{/each}
	</ul>
{/if}
<ParkedNote {parked} />

<style>
	.hint {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.list-title {
		margin: var(--space-3) 0 var(--space-2);
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.hidden-list {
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
		/* A finger scrolls the panel; it holds (or takes the handle, which takes no scroll) to drag. */
		user-select: none;
		-webkit-user-select: none;
		-webkit-touch-callout: none;
	}

	.hidden-list li.fixed {
		cursor: default;
	}

	/* The handle (HomeWidgets starts a drag from it at once, even by touch: it takes no scroll). */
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

	/* The handle's room where nothing can be dragged (a part above the head): titles line up with the widgets'. */
	.grip-space {
		flex: none;
		inline-size: var(--hit);
	}

	.text {
		display: grid;
		flex: 1 1 auto;
		min-width: 0;
		padding-block: var(--space-2);
	}

	.title {
		font-weight: var(--weight-heavy);
		font-size: var(--font-size-s);
	}

	.description {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-xs);
	}
</style>
