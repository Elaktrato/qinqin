<script lang="ts">
	// All exam reports (#659): per level, the totals over time against the estimated pass mark, then every report,
	// newest first.
	import { t } from '#lib/i18n/index.ts';
	import { PageHead, Row, Section, Stat, StateNote, TrendLine } from '#lib/ui/index.ts';
	import { practiceHref } from '../route';
	import { minutesOf, reportDate } from './dates';
	import type { ExamHistory } from './exam';
	import { examTitle, levelLabel } from './labels';
	import { PASS_BOTH, scoreExam } from './report';

	let { history }: { history: ExamHistory } = $props();

	const scored = $derived(history.exams.map((r) => ({ r, s: scoreExam(r) })));
	// The trend counts full and short exams (both parts, out of 120), oldest first, per level.
	const levels = $derived([...new Set(history.exams.map((r) => r.level))]);
	const trendOf = (level: string) =>
		scored
			.filter(({ r, s }) => r.level === level && !s.partOnly)
			.reverse()
			.map(({ r, s }) => ({
				value: s.total,
				tip: t('practice.exam.reports.tip', { date: reportDate(r.ts), score: s.total, max: s.max })
			}));
	const best = $derived(scored.filter(({ s }) => !s.partOnly).reduce((m, { s }) => Math.max(m, s.total), 0));
	const both = $derived(scored.filter(({ s }) => !s.partOnly));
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
				<Stat value={String(best)} label={t('practice.exam.reports.best')} />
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
			{#if points.length > 1}
				<Section title={t('practice.exam.reports.trend', { level: levelLabel(level) })}>
					<TrendLine
						{points}
						label={t('practice.exam.reports.trendLabel', { level: levelLabel(level) })}
						average={PASS_BOTH}
					/>
					<p class="note">{t('practice.exam.reports.trendNote', { mark: PASS_BOTH })}</p>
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
							value={s.passed
								? t('practice.exam.score.valuePass', { score: s.total, max: s.max })
								: t('practice.exam.score.value', { score: s.total, max: s.max })}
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
