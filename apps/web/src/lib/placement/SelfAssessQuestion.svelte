<script lang="ts">
	// One self-assessed question, shared by the placement test (#74) and the
	// level check (#82): a written form, "I know it" or "Not sure", and a way
	// out. The caller counts, stores and decides; this only asks. The LevelCheck
	// board (#368): the count in muted text, the question, the word large in the
	// study font, the two answers side by side as equals (neither is the
	// "right" one, so neither is the primary), the way out as quiet text.
	import { t } from '#lib/i18n/index.ts';
	import { Button } from '#lib/ui/index.ts';

	let {
		written,
		language,
		unit,
		progress,
		cancelLabel,
		testid = 'placement-question',
		onreply,
		oncancel
	}: {
		written: string;
		language: string;
		unit: 'word' | 'character';
		/** "Question 3" or "3 of 20". */
		progress: string;
		cancelLabel: string;
		testid?: string;
		onreply: (known: boolean) => void;
		oncancel: () => void;
	} = $props();
</script>

<div class="test" data-testid={testid}>
	<p class="meta">{progress}</p>
	<p class="prompt">
		{unit === 'character' ? t('settings.placement.promptChar') : t('settings.placement.promptWord')}
	</p>
	<p class="item" lang={language}>{written}</p>
	<p class="meta">{t('settings.placement.honest')}</p>
	<div class="answers">
		<Button wide onclick={() => onreply(true)} data-testid="placement-know">{t('settings.placement.know')}</Button>
		<Button wide onclick={() => onreply(false)} data-testid="placement-unsure">
			{t('settings.placement.unsure')}
		</Button>
	</div>
	<div class="out"><Button variant="plain" tone="muted" onclick={oncancel}>{cancelLabel}</Button></div>
</div>

<style>
	.test {
		display: grid;
		gap: var(--space-3);
		max-width: 28rem;
	}
	.meta {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.prompt {
		margin: 0;
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
		line-height: var(--line-tight);
	}
	.item {
		margin: var(--space-3) 0;
		font-size: 3rem;
		line-height: var(--line-tight);
		text-align: center;
		overflow-wrap: anywhere;
	}
	.answers {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--space-3);
	}
	.out {
		display: flex;
		justify-content: center;
	}
</style>
