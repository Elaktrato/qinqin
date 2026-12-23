<script lang="ts">
	// Settings → AI, the AI the administrator provides (#342, docs/contracts/ai-server/README.md): the provider and
	// model, this month's budget as rows (used of the limit), the day it starts again, a notice when it is nearly or
	// wholly used, and what is sent where. The person needs no key of their own.
	import { t } from '#lib/i18n/index.ts';
	import { BUDGET_KEY_LABELS } from '#lib/admin/aiBudgetView.ts';
	import { Row, Section } from '#lib/ui/index.ts';
	import type { ServerPanel } from './aiSettingsView';

	let { panel }: { panel: ServerPanel } = $props();
</script>

<Section title={t('settings.ai.server.title')}>
	<p class="lede">{t('settings.ai.server.lede')}</p>
	{#if panel.notice}
		<p
			class="notice {panel.notice.level}"
			role={panel.notice.level === 'full' ? 'alert' : 'status'}
			data-testid="ai-budget-notice"
		>
			{panel.notice.text}
		</p>
	{/if}
	<ul class="rows" data-testid="ai-server-panel">
		<li>
			<Row label={panel.name} sub={panel.vision ? t('settings.ai.readsPhotos') : undefined} value={panel.model} />
		</li>
		{#each panel.meters as m (m.key)}
			<li class="meter {m.level}">
				<Row label={BUDGET_KEY_LABELS[m.key]} value={m.text} />
			</li>
		{/each}
	</ul>
	{#if panel.resets}<p class="hint">{panel.resets}</p>{/if}
	<p class="hint">{panel.privacy}</p>
</Section>

<style>
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.lede {
		margin: 0 0 var(--space-2);
	}

	.notice {
		margin: 0 0 var(--space-2);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--warn);
	}

	.notice.full {
		border-inline-start-color: var(--bad);
	}

	.hint {
		margin: var(--space-2) 0 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
</style>
