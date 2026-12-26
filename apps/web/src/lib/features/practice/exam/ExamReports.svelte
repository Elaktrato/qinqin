<script lang="ts">
	// All exam reports (#659): per level, the totals over time against the estimated pass mark, then every report,
	// newest first.
	import { t } from '#lib/i18n/index.ts';
	import { PageHead, Row, Section, Stat, StateNote, TrendLine } from '#lib/ui/index.ts';
	import { practiceHref } from '../route';
	import { minutesOf, reportDate } from './dates';
	import type { ExamHistory } from './exam';
	import { examTitle, levelLabel, scoreValue } from './labels';
	import { scoreExam, wholeExam } from './report';

	let { history }: { history: ExamHistory } = $props();

	const scored = $derived(history.exams.map((r) => ({ r, s: scoreExam(r) })));
	// The trend counts exams of every scored part (a JLPT exam out of 120, an HSK one out of 100 per section), oldest
	// first, per level, against the pass mark of the level's latest such exam.
	const levels = $derived([...new Set(history.exams.map((r) => r.level))]);
	// Only totals out of the same maximum compare: the newest whole exam's (a short HSK exam without writing has less).
	const wholeOf = (level: string) => {
		const whole = scored.filter(({ r, s }) => r.level === level && wholeExam(r, s));
		return whole.filter(({ s }) => s.max === whole[0]?.s.max);
	};
	const trendOf = (level: string) =>
		wholeOf(level)
			.slice()
			.reverse()
			.map(({ r, s }) => ({
				value: s.total,
				tip: t('practice.exam.reports.tip', { date: reportDate(r.ts), score: s.total, max: s.max })
			}));
	// The stats compare whole exams of the latest one's level only: levels and scorings differ in their maximum.
	const both = $derived.by(() => {
		const whole = scored.filter(({ r, s }) => wholeExam(r, s));
		return whole.length === 0 ? [] : wholeOf(whole[0].r.level);
	});
	const best = $derived(both.reduce((m, { s }) => Math.max(m, s.total), 0));
	const bestMax = $derived(both[0]?.s.max ?? 0);
	const latest = $derived(both[0]?.s.total ?? null);
	const first = $derived(both[both.length - 1]?.s.total ?? null);
</script>

<div class="page-body">
	<PageHead
		title={t('practice.exam.reports.title')}
		back={practiceHref({ view: 'exam' })}
		backLabel={t('practice.exam.title')}
	/>

	{#if scored.length === 0}
		<StateNote
			kind="empty"
			layout="inline"
			icon="test"
			title={t('practice.exam.reports.noneTitle')}
			text={t('practice.exam.home.noReports')}
		/>
	{:else}
		<div class="stats">
			<Stat value={String(scored.length)} label={t('practice.exam.reports.taken')} />
			{#if latest !== null && first !== null}
				<Stat value={String(best)} label={t('practice.exam.reports.best', { max: bestMax })} />
				<Stat
					value={String(latest)}
					label={t('practice.exam.reports.latest')}
					change={{
						text: t('practice.exam.reports.change', {
							change: `${latest - first >= 0 ? '+' : ''}${latest - first}`
						}),
						direction: latest > first ? 'up' : latest < first ? 'down' : 'same'
					}}
				/>
			{/if}
		</div>

		{#each levels as level (level)}
			{@const points = trendOf(level)}
			{@const latestWhole = wholeOf(level)[0]?.s}
			{#if points.length > 1 && latestWhole !== undefined}
				<Section title={t('practice.exam.reports.trend', { level: levelLabel(level) })}>
					<TrendLine
						{points}
						label={t('practice.exam.reports.trendLabel', {
							level: levelLabel(level),
							max: latestWhole.max
						})}
						average={latestWhole.passMark}
					/>
					<p class="note">
						{latestWhole.scoring === 'topik'
							? t('practice.exam.reports.trendNoteTopik', {
									level: latestWhole.topikMarks[0].level,
									mark: latestWhole.passMark,
									max: latestWhole.max
								})
							: t('practice.exam.reports.trendNote', {
									mark: latestWhole.passMark,
									max: latestWhole.max
								})}
					</p>
				</Section>
			{/if}
		{/each}

		<Section title={t('practice.exam.reports.all')}>
			<ul class="rows">
				{#each scored as { r, s } (r.id)}
					<li>
						<Row
							href={practiceHref({ view: 'examReport', id: r.id })}
							label={t('practice.exam.reports.rowLabel', {
								exam: examTitle(r.level, r.mode, r.part),
								date: reportDate(r.ts)
							})}
							sub={t('practice.exam.reports.rowSub', {
								right: s.right,
								questions: s.questions,
								minutes: minutesOf(r.seconds)
							})}
							value={scoreValue(s)}
							tone={s.passed ? 'good' : 'muted'}
						/>
					</li>
				{/each}
			</ul>
		</Section>
	{/if}
</div>

<style>
	.stats {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: var(--space-4);
		margin: var(--space-3) 0 var(--space-5);
	}
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.note {
		margin: var(--space-2) 0 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
</style>
