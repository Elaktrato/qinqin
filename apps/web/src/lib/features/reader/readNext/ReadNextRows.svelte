<script lang="ts">
	// The rows of a "read next" list (#183): title (in the text's language), where it is from, "94 % known · 23 new
	// words", a band chip on a fallback row, and a link — or, for a graded reader not in the library yet, Read (added,
	// then opened). No reading is printed (plan, Ruling 19).
	import { t } from '#lib/i18n/index.ts';
	import { Button, Chip } from '#lib/ui/index.ts';
	import type { ReadNextCandidate } from './api';
	import type { Ranked } from './suggest';
	import { bandText, candidateHref, figuresText, whereText } from './display';

	let {
		items,
		busy = null,
		onread
	}: {
		items: Ranked<ReadNextCandidate>[];
		/** The key of the graded reader being added, or null. */
		busy?: string | null;
		onread: (candidate: ReadNextCandidate) => void;
	} = $props();
</script>

<ul class="rows" data-testid="read-next-rows">
	{#each items as { candidate, band } (candidate.key)}
		{@const href = candidateHref(candidate)}
		<li>
			<div class="info">
				{#if href}
					<a class="title" {href} lang={candidate.language}>{candidate.title}</a>
				{:else}
					<span class="title" lang={candidate.language}>{candidate.title}</span>
				{/if}
				<span class="where">{whereText(candidate)}</span>
				<span class="figures">
					{figuresText(candidate)}
					{#if band !== 'right'}<Chip>{bandText(band)}</Chip>{/if}
				</span>
				{#if candidate.sampled}<span class="where">{t('reader.readNext.sampled')}</span>{/if}
			</div>
			{#if href === null}
				<Button disabled={busy !== null} onclick={() => onread(candidate)}>
					{busy === candidate.key ? t('reader.readNext.adding') : t('reader.readNext.read')}
				</Button>
			{/if}
		</li>
	{/each}
</ul>

<style>
	.rows {
		list-style: none;
		padding: 0;
		margin: 0;
	}

	.rows > li {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: center;
		gap: var(--space-2);
		padding-block: var(--space-2);
		border-bottom: 1px solid var(--hair);
	}

	.info {
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 0;
		overflow-wrap: anywhere;
	}

	.title {
		font-weight: var(--weight-strong);
	}

	.where,
	.figures {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.figures {
		display: inline-flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1);
	}
</style>
