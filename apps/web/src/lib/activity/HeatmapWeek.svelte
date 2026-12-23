<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { formatWeekday } from '#lib/i18n/format.ts';
	import { LotusMark, RippleMark } from '#lib/ui/index.ts';
	import { rippleDelays } from '#lib/ui/water.ts';
	import { strengthStage } from '#lib/goals/stage.ts';
	import type { HeatCell } from './cells';
	import HeatmapDayList from './HeatmapDayList.svelte';

	// This week: Monday..Sunday of the learner's week as seven water marks
	// with the amount under each (design §9 "Home"; the water, v0.11.0 design
	// §7, #357): a studied day ripples (one to three rings by its tint level),
	// a vacation day is a dashed ring, today is the lotus at
	// its goal stage (without a goal: by its tint level, #107), a day to come a
	// faint outline. The whole block is one link to Stats → Week; the marks
	// inside are decorative (the day list names each day).
	interface Props {
		/** Seven cells, Monday first; days after today are `future`. */
		cells: readonly HeatCell[];
		/** "29 flashcard reviews to go today", "Goal reached", "84 points this week". */
		summary: string;
		/** Play the ripples (the first Home open of the day, with "Ripples and movement" on); else they are still. */
		animate?: boolean;
	}
	let { cells, summary, animate = false }: Props = $props();

	// Each day starts at random within 3.2 s, so they don't run left to right; drawn once per open.
	const delays = rippleDelays(7);
</script>

<p class="summary">{summary}</p>
<a class="week" href="/stats/week" aria-label={t('widgets.activity.week.link')}>
	<span class="week-days" aria-hidden="true">
		{#each cells as cell, i (cell.day)}
			<span class="day">
				<span class="wd">{formatWeekday(cell.day, 'short')}</span>
				<span
					class="mark"
					class:future={cell.future}
					class:vacation={cell.vacation}
					class:today={cell.today}
					data-day={cell.day}
					data-level={cell.future ? undefined : cell.level}
					title={cell.future ? undefined : cell.label}
				>
					{#if cell.today}
						<LotusMark
							size={40}
							stage={cell.stage?.stage ?? strengthStage(cell.level / 4, cell.vacation)}
						/>
					{:else if !cell.future}
						<RippleMark
							strength={cell.level / 4}
							vacation={cell.vacation}
							{animate}
							delay={delays[i] ?? 0}
							size={40}
						/>
					{/if}
				</span>
				<span class="amount">{cell.future ? '' : cell.amountText}</span>
			</span>
		{/each}
	</span>
</a>
<HeatmapDayList {cells} />

<style>
	.summary {
		margin: var(--space-3) 0 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}

	.week {
		display: block;
		max-width: 38.75rem;
		margin-top: var(--space-3);
		padding: var(--space-1);
		border-radius: var(--radius);
		color: inherit;
		text-decoration: none;
	}

	.week:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}

	.week-days {
		display: grid;
		grid-template-columns: repeat(7, minmax(0, 1fr));
		gap: var(--space-2);
	}

	.day {
		display: grid;
		gap: var(--space-1);
		justify-items: center;
		min-width: 0;
		text-align: center;
	}

	/* A seventh of the row at most: at 200 % text a weekday's short name is clipped, not pushed out (#369; the link's
	   name says the week). */
	.wd {
		max-width: 100%;
		overflow: hidden;
	}

	.wd,
	.amount {
		font-size: var(--font-size-xs);
		font-variant-numeric: tabular-nums;
	}

	.wd {
		color: var(--readable-muted);
	}

	.mark {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 2.75rem;
		height: 2.75rem;
	}

	/* A day still to come: a faint dashed circle, so it never reads as an empty past day. */
	.mark.future::before {
		content: '';
		width: 0.75rem;
		height: 0.75rem;
		box-sizing: border-box;
		border: 1px dashed var(--line);
		border-radius: 50%;
	}

	/* The amount line keeps its height on future days. */
	.amount {
		min-height: 1.2em;
	}
</style>
