<script lang="ts">
	// Practice exams (#659): the place to start one, under Practice. A level per tab (one per exam pack); the full exam
	// as the main action, the short exam and each part as link rows, listening shown as not there yet; the latest
	// reports with the way to all of them.
	import { t } from '#lib/i18n/index.ts';
	import { Banner, Button, Icon, PageHead, Row, Section, Skeleton, StateNote, Tabs, Tag } from '#lib/ui/index.ts';
	import type { IconName } from '#lib/ui/icons/lucide.ts';
	import { practiceHref } from '../route';
	import { planMinutes, planQuestions, type ExamHistory } from './exam';
	import { examTitle, levelLabel, levelRank, scoreValue, sectionLabel, typeLabel } from './labels';
	import { sectionsOf, type ExamPack, type ExamPackInfo, type Section as ExamSection } from './pack';
	import { scoreExam } from './report';
	import type { RunningExam } from './running';
	import { reportDate } from './dates';

	let {
		packs,
		selected,
		onselect,
		pack,
		packError,
		history,
		running,
		onresume
	}: {
		packs: readonly ExamPackInfo[];
		selected: string;
		onselect: (id: string) => void;
		/** The selected pack with its items; null while it loads. */
		pack: ExamPack | null;
		packError: string;
		history: ExamHistory;
		running: RunningExam | null;
		onresume: () => void;
	} = $props();

	const info = $derived(packs.find((p) => p.packId === selected) ?? packs[0]);
	// Easiest level first (N5 before N1), the order a learner climbs.
	const tabs = $derived(
		[...packs]
			.sort((a, b) => levelRank(a.level) - levelRank(b.level))
			.map((p) => ({ id: p.packId, label: levelLabel(p.level) }))
	);
	const latest = $derived(history.exams.filter((e) => e.pack === info?.packId).slice(0, 3));
	const ICONS: Record<ExamSection, IconName> = {
		vocab: 'words',
		grammar: 'grammar',
		reading: 'reader',
		writing: 'edit'
	};
	const typesOf = (s: ExamSection) =>
		(info?.types ?? [])
			.filter((x) => x.section === s)
			.map((x) => typeLabel(x.type))
			.join(', ');
	const questions = $derived(pack === null ? 0 : pack.items.reduce((n, it) => n + it.questions.length, 0));
</script>

<div class="exam-home">
	<PageHead title={t('practice.exam.title')} back={practiceHref({ view: 'list' })} />
	<p class="intro">{t('practice.exam.home.intro')}</p>

	{#if info === undefined}
		<StateNote
			kind="empty"
			layout="inline"
			icon="test"
			title={t('practice.exam.home.noneTitle')}
			text={t('practice.exam.home.none')}
		/>
	{:else}
		{#if tabs.length > 1}
			<Tabs label={t('practice.exam.home.level')} {tabs} {selected} {onselect} scroll />
		{/if}

		{#if running !== null}
			<div class="banner">
				<Banner
					heading={t('practice.exam.home.openTitle')}
					actionLabel={t('practice.exam.home.resume')}
					onaction={onresume}
				>
					{t('practice.exam.home.open', { exam: examTitle(running.level, running.mode, running.part) })}
				</Banner>
			</div>
		{/if}

		{#if packError}
			<StateNote kind="error" text={packError} />
		{:else if pack === null}
			<Skeleton count={4} />
		{:else}
			<div class="start">
				<Button
					variant="primary"
					wide
					href={practiceHref({ view: 'examStart', pack: pack.packId, plan: 'full' })}
				>
					{t('practice.exam.home.startFull', { level: levelLabel(pack.level) })}
				</Button>
				<p class="line">
					{t('practice.exam.home.fullLine', {
						parts: sectionsOf(pack.types).map(sectionLabel).join(' · '),
						questions: planQuestions(pack, { mode: 'full' }),
						minutes: planMinutes(pack, { mode: 'full' })
					})}
				</p>
			</div>

			<Section title={t('practice.exam.home.other')}>
				<ul class="rows">
					<li>
						<Row
							label={t('practice.exam.home.short')}
							sub={t('practice.exam.home.shortSub', {
								questions: planQuestions(pack, { mode: 'short' }),
								minutes: planMinutes(pack, { mode: 'short' })
							})}
							href={practiceHref({ view: 'examStart', pack: pack.packId, plan: 'short' })}
							chevron
						>
							{#snippet lead()}<span class="icon"><Icon name="test" size={22} /></span>{/snippet}
						</Row>
					</li>
					{#each sectionsOf(pack.types) as s (s)}
						<li>
							<Row
								label={t('practice.exam.home.partOnly', { part: sectionLabel(s) })}
								sub={t('practice.exam.home.partSub', {
									types: typesOf(s),
									questions: planQuestions(pack, { mode: 'part', part: s })
								})}
								href={practiceHref({ view: 'examStart', pack: pack.packId, plan: s })}
								chevron
							>
								{#snippet lead()}<span class="icon"><Icon name={ICONS[s]} size={22} /></span>{/snippet}
							</Row>
						</li>
					{/each}
					<li>
						<Row
							label={t('practice.exam.home.listening')}
							sub={t('practice.exam.home.listeningSub')}
							disabled
						>
							{#snippet lead()}<span class="icon off"><Icon name="sound" size={22} /></span>{/snippet}
							{#snippet trail()}<Tag>{t('practice.exam.home.later')}</Tag>{/snippet}
						</Row>
					</li>
				</ul>
			</Section>
		{/if}

		<Section title={t('practice.exam.home.reports')}>
			{#snippet actions()}
				{#if history.exams.length > 0}
					<a class="quiet" href={practiceHref({ view: 'examReports' })}>
						{t('practice.exam.home.allReports')}
					</a>
				{/if}
			{/snippet}
			{#if latest.length === 0}
				<p class="muted">{t('practice.exam.home.noReports')}</p>
			{:else}
				<ul class="rows">
					{#each latest as r (r.id)}
						{@const s = scoreExam(r)}
						<li>
							<Row
								href={practiceHref({ view: 'examReport', id: r.id })}
								label={examTitle(r.level, r.mode, r.part)}
								sub={t('practice.exam.home.reportSub', {
									date: reportDate(r.ts),
									right: s.right,
									questions: s.questions
								})}
								value={scoreValue(s)}
								tone={s.passed ? 'good' : 'muted'}
							/>
						</li>
					{/each}
				</ul>
			{/if}
		</Section>
		{#if pack !== null}
			<p class="foot">
				{t('practice.exam.home.foot', { questions, level: levelLabel(pack.level) })}
			</p>
		{/if}
	{/if}
</div>

<style>
	.intro {
		margin: 0 0 var(--space-4);
		color: var(--readable-muted);
		line-height: var(--line-body);
	}
	.banner {
		margin-top: var(--space-4);
	}
	.start {
		display: grid;
		gap: var(--space-1);
		margin: var(--space-5) 0 var(--space-5);
	}
	.line,
	.foot {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
		text-align: center;
	}
	.foot {
		margin-top: var(--space-5);
		text-align: start;
	}
	.muted {
		margin: 0;
		color: var(--readable-muted);
	}
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.icon {
		display: flex;
		color: var(--reading-accent);
	}
	.icon.off {
		color: var(--readable-muted);
	}
	.quiet {
		color: var(--accent);
		font-weight: var(--weight-strong);
		font-size: var(--font-size-s);
		text-decoration: none;
	}
</style>
