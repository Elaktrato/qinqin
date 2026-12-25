<script lang="ts">
	// The Practice list (v0.11.0 Practice board, #360): "Practise my weakest · n" across the drills as the one primary,
	// then each drill as a row (its icon, name and description, what is due or new) to its round, then the drills'
	// own overviews (the tone-pair grid). Without an AI key a row to the translation exercises made before, if any.
	import { t } from '#lib/i18n/index.ts';
	import { Button, Icon, PageHead, Row, SectionHeading, StateNote } from '#lib/ui/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { practiceHref } from './route';
	import type { DrillAnswer, DrillStates } from '#lib/studycore/drills.ts';
	import type { DrillSummary } from './overview';
	import type { DrillDef, DrillItem } from './types';

	let {
		summaries,
		language = '',
		allHidden = false,
		weakestCount,
		states,
		now,
		exams = [],
		pastExercises = 0
	}: {
		summaries: readonly {
			drill: DrillDef;
			summary: DrillSummary;
			items: readonly DrillItem[];
			answers: readonly DrillAnswer[];
		}[];
		/** The workspace language: a drill's description may name its choices in it (o or a). */
		language?: string;
		/** Every drill of the language is hidden in this workspace (`practiceDrills`). */
		allHidden?: boolean;
		weakestCount: number;
		states: DrillStates;
		now: number;
		/** The levels of the language's practice exams (#659), "N1"; none hides the row. */
		exams?: readonly string[];
		/**
		 * The translation exercises made before, offered while the translation drill is left out (no AI key): a row to
		 * the translation page, where they stay readable. 0 hides the row.
		 */
		pastExercises?: number;
	} = $props();

	function countOf(summary: DrillSummary): { text: string; tone: 'accent' | 'muted' } | null {
		if (summary.due > 0) return { text: t('practice.drill.due', { n: formatNumber(summary.due) }), tone: 'accent' };
		if (summary.fresh > 0)
			return { text: t('practice.drill.fresh', { n: formatNumber(summary.fresh) }), tone: 'muted' };
		return null;
	}
</script>

{#snippet pastRow()}
	<li>
		<Row
			href={practiceHref({ view: 'translate' })}
			label={t('practice.translation.title')}
			sub={t('practice.translation.history')}
			value={formatNumber(pastExercises)}
			tone="muted"
		>
			{#snippet lead()}<span class="icon"><Icon name="sentence" size={22} /></span>{/snippet}
		</Row>
	</li>
{/snippet}

<PageHead title={t('practice.title')} back="/study" />
{#if summaries.length === 0 && allHidden}
	<StateNote kind="empty" title={t('practice.allHiddenTitle')} text={t('practice.allHidden')} />
{:else if summaries.length === 0}
	<StateNote kind="empty" title={t('practice.noneTitle')} text={t('practice.none')} />
{/if}
{#if summaries.length === 0 && pastExercises > 0}
	<ul class="drills">{@render pastRow()}</ul>
{:else if summaries.length > 0}
	<div class="weakest">
		{#if weakestCount > 0}
			<Button variant="primary" wide href={practiceHref({ view: 'weakest' })}>
				{t('practice.weakest.button', { count: weakestCount })}
			</Button>
			<p class="line">{t('practice.weakest.line')}</p>
		{:else}
			<p class="line">{t('practice.weakest.empty')}</p>
		{/if}
	</div>

	<section aria-labelledby="practice-drills">
		<SectionHeading id="practice-drills" text={t('practice.drills')} />
		<ul class="drills">
			{#each summaries as { drill, summary } (drill.id)}
				{@const count = countOf(summary)}
				<li>
					<Row
						href={drill.href ?? practiceHref({ view: 'drill', drill: drill.id })}
						label={drill.title}
						sub={summary.total === 0 && drill.href === undefined
							? t('practice.drill.noItems')
							: (drill.describe?.(language) ?? drill.description)}
						value={count?.text}
						tone={count?.tone}
					>
						{#snippet lead()}<span class="icon">
								<Icon name={drill.icon ?? 'study'} size={22} />
							</span>{/snippet}
					</Row>
				</li>
			{/each}
			{#if pastExercises > 0}{@render pastRow()}{/if}
		</ul>
	</section>

	{#if exams.length > 0}
		<section aria-labelledby="practice-exams">
			<SectionHeading id="practice-exams" text={t('practice.exam.title')} />
			<ul class="drills">
				<li>
					<Row
						href={practiceHref({ view: 'exam' })}
						label={t('practice.exam.listLabel')}
						sub={t('practice.exam.listSub', { levels: exams.join(', ') })}
					>
						{#snippet lead()}<span class="icon"><Icon name="test" size={22} /></span>{/snippet}
					</Row>
				</li>
			</ul>
		</section>
	{/if}

	{#each summaries as { drill, items, answers } (drill.id)}
		{#if drill.overview !== undefined}
			{@const Overview = drill.overview}
			<Overview {drill} {items} {answers} {states} {now} />
		{/if}
	{/each}
{/if}

<style>
	.weakest {
		display: grid;
		gap: var(--space-1);
		margin-bottom: var(--space-4);
	}
	.line {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-label);
		text-align: center;
		overflow-wrap: anywhere;
	}
	.drills {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.icon {
		display: flex;
		color: var(--reading-accent);
	}
</style>
