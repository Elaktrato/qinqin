<script lang="ts">
	// Your year's habits: when you study (study moments by the hour of the learner's day, and whether you are a morning
	// or an evening learner) and how you answered (the grades, recall by month, the card types).
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber, formatPercent } from '#lib/i18n/format.ts';
	import { kindLabel } from '#lib/features/flashcards/browse/browseView.ts';
	import type { StudyCardKind } from '#lib/studycore/types.ts';
	import ColumnChart from '#lib/ui/ColumnChart.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import ShareBar from '#lib/ui/ShareBar.svelte';
	import TrendLine from '#lib/ui/TrendLine.svelte';
	import type { YearReview } from './yearReview';
	import { hourName, monthName } from './yearText';
	import { dayPart, recallByMonth } from './yearHabits';

	let { review }: { review: YearReview } = $props();

	const moments = $derived(review.hours.reduce((n, v) => n + v, 0));
	const peak = $derived(review.hours.reduce((top, v, i) => (v > review.hours[top] ? i : top), 0));
	const hourColumns = $derived(
		review.hours.map((value, hour) => ({
			key: String(hour),
			value,
			tip: t('stats.year.hours.tip', { hour: hourName(hour), count: value, n: formatNumber(value) }),
			axis: hour % 6 === 0 ? hourName(hour) : ''
		}))
	);
	const part = $derived(dayPart(review.hours));

	const reviews = $derived(review.grades.reduce((n, v) => n + v, 0));
	const recall = $derived(recallByMonth(review.months));
	const kinds = $derived(review.kinds);
	const kindParts = $derived.by(() => {
		const top = kinds.slice(0, 3).map((k) => ({
			label: kindLabel(k.kind as StudyCardKind),
			value: k.count,
			text: t('stats.year.value.reviews', { count: k.count, n: formatNumber(k.count) })
		}));
		const rest = kinds.slice(3).reduce((n, k) => n + k.count, 0);
		return rest > 0
			? [
					...top,
					{
						label: t('stats.year.other'),
						value: rest,
						text: t('stats.year.value.reviews', { count: rest, n: formatNumber(rest) })
					}
				]
			: top;
	});
	const gradeNames = $derived([
		t('study.grade.again'),
		t('study.grade.hard'),
		t('study.grade.good'),
		t('study.grade.easy')
	]);
	// The grades in their own colours, as on the grade buttons and the hardest words below (Again red, not chart blue).
	const GRADE_COLOURS = ['var(--grade-again)', 'var(--grade-hard)', 'var(--grade-good)', 'var(--grade-easy)'];
</script>

{#if moments > 0}
	<section aria-labelledby="year-hours-heading">
		<SectionHeading id="year-hours-heading" text={t('stats.year.hours.heading')} />
		<ColumnChart
			columns={hourColumns}
			label={t('stats.year.hours.label')}
			caption={t('stats.year.hours.caption', { hour: hourName(peak) })}
			format={(v) => formatNumber(v)}
			height={110}
		/>
		{#if part !== null}
			<p class="quiet">
				{t(
					part.part === 'morning'
						? 'stats.year.hours.morning'
						: part.part === 'evening'
							? 'stats.year.hours.evening'
							: 'stats.year.hours.allDay',
					{ percent: formatPercent(part.share) }
				)}
			</p>
		{/if}
	</section>
{/if}

{#if reviews > 0}
	<section aria-labelledby="year-answers-heading">
		<SectionHeading id="year-answers-heading" text={t('stats.year.answers.heading')}>
			{#snippet actions()}<span class="quiet">
					{t('stats.year.answers.meta', {
						percent: formatPercent((reviews - review.grades[0]) / reviews)
					})}
				</span>{/snippet}
		</SectionHeading>
		<ShareBar
			label={t('stats.year.answers.label')}
			parts={review.grades.map((count, i) => ({
				label: gradeNames[i],
				value: count,
				text: formatPercent(count / reviews),
				colour: GRADE_COLOURS[i]
			}))}
		/>
		{#if recall.length > 1}
			<h4>{t('stats.year.answers.recall')}</h4>
			<TrendLine
				label={t('stats.year.answers.recallLabel', {
					min: formatPercent(Math.min(...recall.map((m) => m.share))),
					max: formatPercent(Math.max(...recall.map((m) => m.share)))
				})}
				points={recall.map((m) => ({
					value: Math.round(m.share * 100),
					tip: t('stats.year.answers.recallTip', {
						month: monthName(m.month),
						percent: formatPercent(m.share),
						count: m.reviews,
						n: formatNumber(m.reviews)
					})
				}))}
			/>
		{/if}
		{#if kindParts.length > 1}
			<h4>{t('stats.year.answers.kinds')}</h4>
			<ShareBar label={t('stats.year.answers.kindsLabel')} parts={kindParts} />
		{/if}
	</section>
{/if}

<style>
	section {
		display: grid;
		gap: var(--space-2);
	}
	h4 {
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-label);
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
	}
	.quiet {
		margin: 0;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
</style>
