<script lang="ts">
	// Home with no widget to show, out of edit mode (HomeWidgets, #493): why (none chosen, or none that can show in
	// this workspace), with a link into edit mode.
	import { t } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import type { homeEmptyReason } from '../layout';

	let { reason, onedit }: { reason: ReturnType<typeof homeEmptyReason>; onedit: () => void } = $props();
</script>

<p class="empty">
	{reason === 'none-chosen' ? t('app.home.noWidgets') : t('app.home.noWidgetsHere')}
	<Msg key="app.home.edit.emptyLink">
		{#snippet link(text: string)}<button type="button" class="link" onclick={onedit}>
				{text}
			</button>{/snippet}
	</Msg>
</p>

<style>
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
</style>
