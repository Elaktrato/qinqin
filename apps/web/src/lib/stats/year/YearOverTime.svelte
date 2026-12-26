<script lang="ts">
	// Your year over time: one measure, picked by the learner (time, reviews, new words, reading, points), as columns by
	// day, week or month (the grain starts at the one that fills the chart, yearSeries.ts autoGrain), its average per
	// weekday, and the calendar of the year shaded by it. Every chart follows the same pick.
	import { t } from '#lib/i18n/index.ts';
	import { formatWeekday } from '#lib/i18n/format.ts';
	import { addDays } from '#lib/time/studyDay.ts';
	import { weekOf } from '#lib/weekly/week.ts';
	import ColumnChart from '#lib/ui/ColumnChart.svelte';
	import InlineChoice from '#lib/ui/InlineChoice.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import YearCalendar from './YearCalendar.svelte';
	import type { YearReview } from './yearReview';
	import {
		autoGrain,
		metricsOf,
		weekdayAverages,
		yearBuckets,
		yearCalendar,
		YEAR_GRAINS,
		type YearGrain,
		type YearMetric
	} from './yearSeries';
	import { axisText, bucketName, grainName, metricName, metricText, tickStep, tickText } from './yearText';

	let { review, today }: { review: YearReview; today: string } = $props();

	let metric = $state<YearMetric>('time');
	let chosenGrain = $state<YearGrain | null>(null);
	const grain = $derived(chosenGrain ?? autoGrain(review));
	const metrics = $derived(metricsOf(review));
	const shown = $derived(metrics.includes(metric) ? metric : 'time');

	const buckets = $derived(yearBuckets(review, shown, grain, today));
	const columns = $derived(
		buckets.map((b, i) => ({
			key: b.from,
			value: b.value,
			tip: t('stats.year.tip', { when: bucketName(b, grain), value: metricText(shown, b.value) }),
			axis: axisText(buckets, i, grain),
			current: b.current
		}))
	);
	const best = $derived(
		buckets.reduce<(typeof buckets)[number] | null>(
			(top, b) => (b.value > 0 && (top === null || b.value > top.value) ? b : top),
			null
		)
	);
	const average = $derived(buckets.length === 0 ? 0 : buckets.reduce((n, b) => n + b.value, 0) / buckets.length);
	const caption = $derived(
		best === null
			? t('stats.year.chart.none')
			: t(
					grain === 'day'
						? 'stats.year.chart.bestDay'
						: grain === 'week'
							? 'stats.year.chart.bestWeek'
							: 'stats.year.chart.bestMonth',
					{ when: bucketName(best, grain), value: metricText(shown, best.value) }
				)
	);
	const chartLabel = $derived(
		t(
			grain === 'day'
				? 'stats.year.chart.perDay'
				: grain === 'week'
					? 'stats.year.chart.perWeek'
					: 'stats.year.chart.perMonth',
			{ metric: metricName(shown) }
		)
	);

	const monday = $derived(weekOf(today));
	const weekdays = $derived(weekdayAverages(review, shown));
	const strongest = $derived(weekdays.reduce((top, v, i) => (v > weekdays[top] ? i : top), 0));
	const weekdayColumns = $derived(
		weekdays.map((value, i) => {
			const name = formatWeekday(addDays(monday, i), 'long');
			return {
				key: String(i),
				value,
				tip: t('stats.year.weekdays.tip', { day: name, value: metricText(shown, value, true) }),
				axis: formatWeekday(addDays(monday, i), 'short')
			};
		})
	);
	const weekdayCaption = $derived(
		weekdays[strongest] > 0
			? t('stats.year.weekdays.caption', {
					day: formatWeekday(addDays(monday, strongest), 'long'),
					value: metricText(shown, weekdays[strongest], true)
				})
			: t('stats.year.chart.none')
	);

	const calendar = $derived(yearCalendar(review, shown));
</script>

<section aria-labelledby="year-over-heading">
	<SectionHeading id="year-over-heading" text={t('stats.year.over.heading')} />
	<div class="choices">
		<InlineChoice
			label={t('stats.year.metric.label')}
			value={shown}
			options={metrics.map((m) => ({ value: m, label: metricName(m) }))}
			onchange={(value: string) => (metric = value as YearMetric)}
		/>
		<InlineChoice
			label={t('stats.year.grain.label')}
			value={grain}
			options={YEAR_GRAINS.map((g) => ({ value: g, label: grainName(g) }))}
			onchange={(value: string) => (chosenGrain = value as YearGrain)}
		/>
	</div>
	<ColumnChart
		{columns}
		label={chartLabel}
		{caption}
		{average}
		step={tickStep(shown, Math.max(0, ...buckets.map((b) => b.value)))}
		format={(v) => tickText(shown, v)}
	/>
</section>

<section aria-labelledby="year-weekdays-heading">
	<SectionHeading id="year-weekdays-heading" text={t('stats.year.weekdays.heading')}>
		{#snippet actions()}<span class="meta">
				{t('stats.year.weekdays.meta', { metric: metricName(shown) })}
			</span>{/snippet}
	</SectionHeading>
	<ColumnChart
		columns={weekdayColumns}
		label={t('stats.year.weekdays.label', { metric: metricName(shown) })}
		caption={weekdayCaption}
		step={tickStep(shown, Math.max(0, ...weekdays))}
		format={(v) => tickText(shown, v)}
		height={110}
	/>
</section>

<section aria-labelledby="year-calendar-heading">
	<SectionHeading id="year-calendar-heading" text={t('stats.year.calendar.heading')} />
	<YearCalendar
		weeks={calendar}
		label={t('stats.year.calendar.label', { metric: metricName(shown), year: String(review.year) })}
		caption={t('stats.year.calendar.caption')}
		valueText={(v) => metricText(shown, v)}
	/>
</section>

<style>
	section {
		display: grid;
		gap: var(--space-2);
	}
	.choices {
		display: grid;
		gap: var(--space-1);
	}
	.meta {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
</style>
