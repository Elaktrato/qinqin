<script lang="ts">
	// Before the exam: what it holds, the help it may show, how it works, Start. An exam already open is dropped by a
	// new one, so Start asks first.
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { Button, ConfirmSheet, PageHead, Row, Section, SwitchRow } from '#lib/ui/index.ts';
	import { practiceHref, type ExamPlanId } from '../route';
	import { planMinutes, planQuestions, planSectionQuestions, type ExamPlan } from './exam';
	import { examTitle, sectionLabel, speaksPackLanguage, typeLabel } from './labels';
	import { sectionsOf, type ExamPack } from './pack';
	import type { RunningExam } from './running';

	let {
		pack,
		plan: planId,
		running,
		onstart,
		ondiscard
	}: {
		pack: ExamPack;
		plan: ExamPlanId;
		running: RunningExam | null;
		onstart: (plan: ExamPlan, translated: boolean) => void;
		ondiscard: () => void;
	} = $props();

	const plan = $derived<ExamPlan>(
		planId === 'full' || planId === 'short' ? { mode: planId } : { mode: 'part', part: planId }
	);
	const sections = $derived(sectionsOf(pack.types).filter((s) => plan.mode !== 'part' || s === plan.part));
	const minutes = $derived(planMinutes(pack, plan));
	const questions = $derived(planQuestions(pack, plan));
	const typesOf = (s: string) =>
		pack.types
			.filter((x) => x.section === s)
			.map((x) => typeLabel(x.type))
			.join(', ');
	// The switch shows only when the pack has instructions in a language the learner may read better.
	const ui = getLanguage();
	const canTranslate = $derived(
		!speaksPackLanguage(ui, pack.language) && pack.types.some((x) => Boolean(x.instruction[ui] || x.instruction.en))
	);
	let translated = $state(true);
	let confirmOpen = $state(false);

	function begin() {
		if (running !== null) confirmOpen = true;
		else onstart(plan, canTranslate && translated);
	}
</script>

<div class="page-body">
	<PageHead
		big
		title={examTitle(pack.level, plan.mode, plan.part)}
		sub={t(plan.mode === 'part' ? 'practice.exam.start.subPart' : 'practice.exam.start.sub', {
			questions,
			minutes
		})}
		back={practiceHref({ view: 'exam' })}
		backLabel={t('practice.exam.title')}
	/>

	<Section title={t('practice.exam.start.contents')}>
		<ul class="rows">
			{#each sections as s (s)}
				<li>
					<Row label={sectionLabel(s)} sub={typesOf(s)} value={String(planSectionQuestions(pack, plan, s))} />
				</li>
			{/each}
		</ul>
		<!-- One shared block is the JLPT's way; the HSK and CEFR papers time their sections apart. -->
		{#if plan.mode !== 'part' && sections.length > 1 && pack.scoring === 'jlpt'}
			<p class="note">{t('practice.exam.start.oneBlock', { minutes })}</p>
		{/if}
	</Section>

	{#if canTranslate}
		<Section title={t('practice.exam.start.help')}>
			<SwitchRow label={t('practice.exam.start.translated')} bind:checked={translated} />
		</Section>
	{/if}

	<Section title={t('practice.exam.start.how')}>
		<ul class="rules">
			<li>{t('practice.exam.start.rule.timer')}</li>
			<li>{t('practice.exam.start.rule.answers')}</li>
			<li>{t('practice.exam.start.rule.flag')}</li>
			<li>{t('practice.exam.start.rule.leave')}</li>
		</ul>
	</Section>

	<div class="dock">
		<Button variant="primary" wide onclick={begin}>{t('practice.exam.start.start', { minutes })}</Button>
	</div>
</div>

<ConfirmSheet
	bind:open={confirmOpen}
	title={t('practice.exam.start.replaceTitle')}
	text={t('practice.exam.start.replace', {
		exam: running === null ? '' : examTitle(running.level, running.mode, running.part)
	})}
	confirmLabel={t('practice.exam.start.replaceConfirm')}
	onconfirm={() => onstart(plan, canTranslate && translated)}
/>
<!-- The open exam can also be dropped from here without starting a new one. -->
{#if running !== null}
	<div class="drop">
		<Button variant="plain" onclick={ondiscard}>{t('practice.exam.start.drop')}</Button>
	</div>
{/if}

<style>
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.note {
		margin: var(--space-3) 0 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
		line-height: var(--line-body);
	}
	.rules {
		margin: 0;
		padding-inline-start: var(--space-5);
		display: grid;
		gap: var(--space-2);
		line-height: var(--line-body);
	}
	.dock {
		margin-top: var(--space-5);
	}
	.drop {
		display: flex;
		justify-content: center;
		margin-top: var(--space-2);
	}
</style>
