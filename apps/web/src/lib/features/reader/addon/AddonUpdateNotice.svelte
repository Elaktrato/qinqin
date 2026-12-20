<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { Button } from '#lib/ui/index.ts';
	import type { UpdateModel } from './updateModel.svelte';

	// "Version X is available" (#754): one line, the two update steps of an unpacked add-on, the release page and
	// Later. Open style, no box; the toolbar panel and the options page show it the same way.
	let { model }: { model: UpdateModel } = $props();
</script>

{#if model.notice}
	<section class="update" aria-labelledby="addon-update-title">
		<p class="headline" id="addon-update-title">
			{t('reader.addon.update.available', { version: model.notice.version })}
		</p>
		<p class="steps">{t('reader.addon.update.steps')}</p>
		<div class="actions">
			<Button variant="plain" onclick={() => void model.openRelease()}>{t('reader.addon.update.page')}</Button>
			<Button variant="plain" tone="muted" onclick={() => void model.later()}>
				{t('reader.addon.update.later')}
			</Button>
		</div>
	</section>
{/if}

<style>
	.update {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		margin-block: var(--space-2);
	}
	p {
		margin: 0;
	}
	.headline {
		font-size: var(--font-size-m);
		font-weight: var(--weight-strong);
	}
	.steps {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.actions {
		display: flex;
		gap: var(--space-2);
	}
</style>
