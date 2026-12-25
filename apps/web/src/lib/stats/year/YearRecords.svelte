<script lang="ts">
	// Your year's records and what filled it: the busiest day, the longest day, the best week and month, the longest
	// streak; the activity points by kind (a bar or a pie); the most read books.
	import { t } from '#lib/i18n/index.ts';
	import { formatDayRange, formatNumber } from '#lib/i18n/format.ts';
	import { activityLabel } from '#lib/activity/sources.ts';
	import { formatDuration, topBooks } from '#lib/stats/readingTime.ts';
	import InlineChoice from '#lib/ui/InlineChoice.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import ShareBar from '#lib/ui/ShareBar.svelte';
	import BarRow from '#lib/ui/BarRow.svelte';
	import { addDays } from '#lib/time/studyDay.ts';
	import type { YearReview } from './yearReview';
	import { dayName, metricText, monthName } from './yearText';

	let { review, titles }: { review: YearReview; titles: Map<number, string> | null } = $props();

	let shape = $state<'bar' | 'pie'>('bar');

	// The counted days of a week: never before Jan 1 or after the last counted date.
	const weekFrom = (monday: string): string => (monday < review.from ? review.from : monday);
	const weekTo = (monday: string): string => {
		const sunday = addDays(monday, 6);
		return sunday > review.last ? review.last : sunday;
	};

	const rows = $derived.by(() => {
		const r = review.records;
		const out: { key: string; label: string; value: string }[] = [];
		const value = (when: string, what: string): string => t('stats.year.records.value', { when, value: what });
		if (r.mostReviews !== null)
			out.push({
				key: 'reviews',
				label: t('stats.year.records.mostReviews'),
				value: value(dayName(r.mostReviews.key), metricText('reviews', r.mostReviews.value))
			});
		if (r.longestDay !== null)
			out.push({
				key: 'day',
				label: t('stats.year.records.longestDay'),
				value: value(dayName(r.longestDay.key), formatDuration(r.longestDay.value))
			});
		if (r.bestWeek !== null)
			out.push({
				key: 'week',
				label: t('stats.year.records.bestWeek'),
				value: value(
					formatDayRange(weekFrom(r.bestWeek.key), weekTo(r.bestWeek.key), {
						day: 'numeric',
						month: 'short'
					}),
					formatDuration(r.bestWeek.value)
				)
			});
		if (r.bestMonth !== null)
			out.push({
				key: 'month',
				label: t('stats.year.records.bestMonth'),
				value: value(monthName(r.bestMonth.key), formatDuration(r.bestMonth.value))
			});
		if (review.streak !== null)
			out.push({
				key: 'streak',
				label: t('stats.year.records.streak'),
				value: value(
					formatDayRange(review.streak.start, review.streak.end, { day: 'numeric', month: 'short' }),
					t('stats.overview.streakDays', { count: review.streak.days })
				)
			});
		return out;
	});

	const mixParts = $derived.by(() => {
		const top = review.mix.slice(0, 3).map((m) => ({
			label: activityLabel({ type: m.type }),
			value: m.points,
			text: metricText('points', m.points)
		}));
		const rest = review.mix.slice(3).reduce((n, m) => n + m.points, 0);
		return rest > 0
			? [...top, { label: t('stats.year.other'), value: rest, text: metricText('points', rest) }]
			: top;
	});

	const books = $derived(topBooks(review.books, titles));
	const mostRead = $derived(books[0]?.seconds ?? 0);
</script>

{#if rows.length > 0}
	<section aria-labelledby="year-records-heading">
		<SectionHeading id="year-records-heading" text={t('stats.year.records.heading')} />
		<dl class="records">
			{#each rows as row (row.key)}
				<div>
					<dt>{row.label}</dt>
					<dd>{row.value}</dd>
				</div>
			{/each}
		</dl>
	</section>
{/if}

{#if mixParts.length > 1}
	<section aria-labelledby="year-mix-heading">
		<SectionHeading id="year-mix-heading" text={t('stats.year.mix.heading')}>
			{#snippet actions()}<span class="meta">
					{t('stats.year.mix.meta', {
						count: review.totals.points ?? 0,
						n: formatNumber(review.totals.points ?? 0)
					})}
				</span>{/snippet}
		</SectionHeading>
		<div class="shape">
			<InlineChoice
				label={t('stats.overview.weekShape')}
				hideLabel
				value={shape}
				options={[
					{ value: 'bar', label: t('stats.overview.weekShapeBar') },
					{ value: 'pie', label: t('stats.overview.weekShapePie') }
				]}
				onchange={(value: string) => (shape = value === 'pie' ? 'pie' : 'bar')}
			/>
		</div>
		<ShareBar {shape} label={t('stats.year.mix.label')} parts={mixParts} />
	</section>
{/if}

{#if books.length > 0}
	<section aria-labelledby="year-books-heading">
		<SectionHeading id="year-books-heading" text={t('stats.year.books.heading')} />
		<div>
			{#each books as book (book.key)}
				<BarRow
					label={book.title}
					value={formatDuration(book.seconds)}
					share={mostRead > 0 ? book.seconds / mostRead : 0}
				/>
			{/each}
		</div>
	</section>
{/if}

<style>
	section {
		display: grid;
		gap: var(--space-2);
	}
	.meta {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	.records {
		display: grid;
		margin: 0;
	}
	.records div {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: baseline;
		gap: var(--space-1) var(--space-3);
		padding: var(--space-2) 0;
		border-bottom: 1px solid var(--hair);
	}
	dt {
		font-size: var(--font-size-label);
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
	}
	dd {
		margin: 0;
		font-weight: var(--weight-heavy);
	}
	.shape {
		display: flex;
		justify-content: flex-end;
	}
</style>
