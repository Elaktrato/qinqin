<script lang="ts">
	// Widgets parked by a switched-off feature (homeWidgetsView.ts): a quiet note under the hidden widgets of Home's
	// edit mode (the side panel and the phone's sheet).
	import { t } from '#lib/i18n/index.ts';
	import type { ParkedWidget } from './homeWidgetsView';

	let { parked }: { parked: readonly ParkedWidget[] } = $props();
</script>

{#if parked.length > 0}
	<p class="hint parked">
		{#each parked as widget, index (widget.id)}{index > 0 ? ', ' : ''}<strong>{widget.title}</strong>
			({widget.feature}){/each}
		{t('settings.home.parked', { count: parked.length })}
	</p>
{/if}

<style>
	.hint {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.parked {
		margin-top: var(--space-3);
	}
</style>
