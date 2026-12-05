<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { placeWidgets } from '#lib/widgets/layout.ts';
	import { allWidgets } from '#lib/widgets/registry.ts';
	import { statsOrder } from '#lib/stats/order.ts';
	import { useSession } from '#lib/context/context.ts';

	const session = useSession();
	// The design's default arrangement first, then every other available
	// widget in registry order (core, then the features'); only the home
	// page is arranged by the user. Feature widgets join once the feature
	// switches are loaded, as on home.
	const states = $derived(session.features.status === 'ready' ? session.features.list : []);
	const placed = $derived(
		placeWidgets(
			statsOrder(
				allWidgets(states, session.workspaces.language).filter((widget) =>
					widget.surfaces.includes('stats')
				)
			)
		)
	);
</script>

{#if placed.length > 0}
	<div class="widgets" data-widget-slot="stats">
		{#each placed as { widget, span } (widget.id)}
			{@const Widget = widget.component}
			<div class="widget" class:span data-widget={widget.id}>
				<Widget />
			</div>
		{/each}
	</div>
{:else}
	<p class="empty">{t('stats.empty')}</p>
{/if}

<style>
	/* One column on phones, two from ~900 px; wide widgets and a normal
	   one without a partner span the row (placeWidgets). No box: space
	   groups the widgets (design §5). */
	.widgets {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-6) var(--space-5);
	}

	@media (min-width: 900px) {
		.widgets {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}

		.widget.span {
			grid-column: 1 / -1;
		}
	}

	.widget {
		min-width: 0;
	}

	.empty {
		color: var(--readable-muted);
	}
</style>
