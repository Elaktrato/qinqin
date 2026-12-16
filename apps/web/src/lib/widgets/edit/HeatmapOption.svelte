<script lang="ts">
	// The heatmap's layout, a widget option, on its card in Home's edit mode (HomeWidgets, #493): the choice saves at
	// once and is announced; a saved choice tells HomeWidgets to mount the heatmap again (it reads its layout as it
	// mounts).
	import { t } from '#lib/i18n/index.ts';
	import { InlineChoice } from '#lib/ui/index.ts';
	import { HEATMAP_LAYOUTS, type HeatmapLayout } from '../options';
	import { HEATMAP_LAYOUT_TEXT } from './homeEdits';
	import type { HeatmapChoice } from './homeLayout.svelte.ts';

	let {
		heatmap,
		onsaved,
		onsay
	}: {
		heatmap: HeatmapChoice;
		onsaved: () => void;
		/** Announces a saved choice or a failure. */
		onsay: (text: string) => void;
	} = $props();

	async function choose(next: HeatmapLayout): Promise<void> {
		const saved = await heatmap.choose(next);
		if (saved) {
			onsaved();
			onsay(t('settings.home.layoutSaved', { layout: t(HEATMAP_LAYOUT_TEXT[heatmap.saved]) }));
		} else if (heatmap.error) {
			onsay(heatmap.error);
		}
	}
</script>

<div class="option">
	<InlineChoice
		label={t('settings.home.heatmapLayout')}
		sub={t('settings.home.layoutStats')}
		value={heatmap.value}
		options={HEATMAP_LAYOUTS.map((option) => ({
			value: option,
			label: t(HEATMAP_LAYOUT_TEXT[option])
		}))}
		onchange={(value) => void choose(value as HeatmapLayout)}
	/>
	{#if heatmap.error}<p class="error">{heatmap.error}</p>{/if}
</div>

<style>
	.option {
		margin-block: var(--space-2);
	}

	.error {
		margin: var(--space-1) 0 0;
		color: var(--readable-bad);
		font-size: var(--font-size-s);
	}
</style>
