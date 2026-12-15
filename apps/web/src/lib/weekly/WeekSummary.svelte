<script lang="ts">
	// One week's summary on Home (the weekly widget): today's rows with their comparison and the seven-day strip.
	// Progress → Your week lays the same rows out itself (#363, routes/stats/week). Every word and number comes from
	// weekText.ts (summaryLines); this component only lays them out.
	import { t } from '#lib/i18n/index.ts';
	import Button from '#lib/ui/Button.svelte';
	import Tag from '#lib/ui/Tag.svelte';
	import type { WeekView } from './loadWeek';
	import WeekStrip from './WeekStrip.svelte';
	import { compareWindowText, offlineText, summaryLines } from './weekText';

	interface Props {
		view: WeekView;
		/** Retry the activity request (offline). */
		onretry?: () => void;
		locale?: string;
	}

	let { view, onretry, locale }: Props = $props();

	const lines = $derived(summaryLines(view.summary, view.sources, null, true));
	const offline = $derived(offlineText(view.activityError !== null, false));
	const ARROW = { up: '▲', down: '▼', same: '=' } as const;
</script>

<div class="week-summary compact">
	{#if view.summary.inProgress || view.summary.allVacation}
		<p class="labels">
			{#if view.summary.inProgress}<Tag>{t('weekly.badge.inProgress')}</Tag>{/if}
			{#if view.summary.allVacation}<Tag>{t('weekly.badge.allVacation')}</Tag>{/if}
		</p>
	{/if}
	{#if offline !== null}
		<p class="offline" role="status">
			{offline}
			{#if onretry}<Button variant="secondary" type="button" onclick={onretry}>{t('weekly.retry')}</Button>{/if}
		</p>
	{/if}
	<p class="window">{compareWindowText(view.summary, locale)}</p>

	<dl>
		{#each lines as line (line.id)}
			<div class="row">
				<dt>{line.term}</dt>
				<dd>
					<span class="value">{line.value}</span>
					{#if line.comparison !== null}
						<span class="cmp">
							{#if line.trend !== null}<span class="arrow" aria-hidden="true">
									{ARROW[line.trend]}
								</span>{/if}
							{line.comparison}
						</span>
					{/if}
				</dd>
			</div>
		{/each}
	</dl>
	<WeekStrip days={view.summary.days} {locale} />
</div>

<style>
	.week-summary {
		display: grid;
		gap: var(--space-2);
	}

	.labels {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		margin: var(--space-2) 0 0;
	}

	.window {
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}

	.offline {
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-s);
	}

	.offline {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}

	dl {
		display: grid;
		gap: 0.45rem;
		margin: 0.75rem 0 0;
	}

	.row {
		display: grid;
		grid-template-columns: minmax(8rem, 1fr) 2fr;
		gap: 0.75rem;
	}

	.compact .row {
		grid-template-columns: minmax(6rem, 1fr) 2fr;
	}

	dt {
		font-weight: var(--weight-medium);
	}

	dd {
		margin: 0;
		display: flex;
		flex-wrap: wrap;
		gap: 0.2rem 0.75rem;
	}

	.value {
		font-variant-numeric: tabular-nums;
	}

	.cmp {
		font-size: var(--font-size-s);
	}

	.arrow {
		margin-right: 0.2rem;
	}
</style>
