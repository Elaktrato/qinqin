<script lang="ts">
	// The end of a run in the lesson player (#222, #224; v0.11.0 LessonDone, CourseResult, CoursePlacement boards,
	// #360). A lesson: "Lesson done" with its title and first-try score, WORDS YOU MET (reading through the
	// romanisation setting, meaning), where its cards went, Next lesson. A unit test or section exam: the test as the
	// kicker, "Passed · 85 %" or "Not passed yet · 60 %", the score and what it means, WHAT TO REVIEW (TestReview), the
	// next step. A placement exam: the same, then where it leaves the learner — the next exam, or the section they
	// start at — and the course's sections with their state. One primary; the rest are text links.
	import type { Course } from '#lib/api/courses.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { formatPercent } from '#lib/i18n/format.ts';
	import { studyLang, type ScriptVariant } from '#lib/i18n/lang.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import type { CourseState } from '#lib/studycore/courseProgress.ts';
	import { Button, ResultHead, Row, SectionHeading } from '#lib/ui/index.ts';
	import type { WordInfo } from './flow';
	import { roadmap } from './roadmap';
	import { pinyinOf, taiwanFirst } from './taiwan';
	import { courseHref } from './route';
	import type { GapItem, PlacementStep, Review } from './tests';
	import TestReview from './TestReview.svelte';

	type Summary = {
		score: number;
		total: number;
		passed: boolean | null;
		added: number;
		error: string;
		skipped: boolean;
	};

	let {
		kind,
		title,
		summary,
		passPercent,
		stoppedEarly,
		placement,
		review,
		course,
		state,
		info,
		grammar,
		words,
		deck,
		next,
		saving,
		back,
		onretry,
		onstarthere,
		heading = $bindable(),
		variant
	}: {
		kind: 'lesson' | 'test' | 'exam' | 'placement';
		title: string;
		summary: Summary;
		passPercent: number;
		stoppedEarly: boolean;
		placement: PlacementStep | null;
		review: Review | null;
		course: Course | null;
		state: CourseState | null;
		info: ReadonlyMap<string, WordInfo>;
		grammar: ReadonlyMap<string, readonly GapItem[]>;
		words: readonly string[];
		deck: { href: string; name: string } | null;
		next: { href: string; label: string } | null;
		saving: boolean;
		back: string;
		onretry: () => void;
		onstarthere: (section: string) => void;
		heading?: HTMLElement | null;
		variant?: ScriptVariant;
	} = $props();

	const roman = useRomanisation();
	const language = $derived(course?.language ?? '');
	const lang = $derived(studyLang(language, { variant }) ?? language);
	// A Taiwan learner sees each word's Taiwan reading, as on its card (#567).
	const taiwan = $derived(taiwanFirst(language, variant, roman.prefs));
	const percent = $derived(
		summary.total > 0 ? formatPercent(summary.score / summary.total, { maximumFractionDigits: 0 }) : ''
	);
	const sectionTitle = (id: string | null): string =>
		course && state
			? (roadmap(course, state, getLanguage()).sections.find((s) => s.id === id)?.title ?? id ?? '')
			: (id ?? '');
	const sections = $derived(
		kind === 'placement' && course && state ? roadmap(course, state, getLanguage()).sections : []
	);
	const STATUS = {
		done: 'courses.status.done',
		current: 'courses.status.current',
		unlocked: 'courses.status.unlocked',
		locked: 'courses.status.locked'
	} as const;
	const TONE = { done: 'good', current: 'accent', unlocked: 'muted', locked: 'muted' } as const;

	const headTitle = $derived.by(() => {
		if (kind === 'lesson') return t('courses.summary.done');
		if (placement && 'place' in placement)
			return t('courses.placement.startAt', { section: sectionTitle(placement.place) });
		const verdict = summary.passed ? t('courses.summary.passed') : t('courses.summary.notPassed');
		return percent ? `${verdict} · ${percent}` : verdict;
	});
	const headLine = $derived.by(() => {
		if (summary.total === 0) return kind === 'lesson' ? title : undefined;
		if (kind === 'lesson')
			return `${title} · ${t('courses.summary.score', { score: summary.score, total: summary.total })}`;
		return t('courses.summary.testScore', { score: summary.score, total: summary.total });
	});
	// The next exam of a placement run, when the one just taken was passed.
	const nextExam = $derived(placement && 'next' in placement && placement.next !== null ? placement.next : null);
</script>

<div class="result">
	<ResultHead
		bind:heading
		title={headTitle}
		kicker={kind === 'lesson' ? undefined : kind === 'placement' ? t('courses.placement.kicker') : title}
		line={headLine}
		align={kind === 'lesson' ? 'center' : 'start'}
	/>

	<div class="notes">
		{#if stoppedEarly}<p>{t('courses.summary.stoppedEarly')}</p>{/if}
		{#if summary.passed === false && kind !== 'placement'}
			<p>{t('courses.summary.passMark', { percent: passPercent })} {t('courses.summary.kept')}</p>
		{/if}
		{#if summary.skipped && nextExam === null}<p>{t('courses.summary.skipped')}</p>{/if}
		{#if placement && 'next' in placement && placement.next === null}<p>{t('courses.placement.allPassed')}</p>{/if}
	</div>

	{#if kind === 'lesson' && words.length > 0}
		<section aria-labelledby="result-words">
			<SectionHeading id="result-words" text={t('courses.summary.met')} />
			<ul class="rows">
				{#each words as key (key)}
					{@const w = info.get(key)}
					{@const reading = w
						? [roman.text(pinyinOf(w, taiwan), language), roman.text(w.bopomofo ?? '', language)]
								.filter(Boolean)
								.join(' ')
						: ''}
					<li>
						<Row
							label={w?.form ?? key}
							{lang}
							sub={[reading, w?.gloss ?? ''].filter(Boolean).join(' · ') || undefined}
							href={w && w.entryId > 0 ? `/entry/${w.entryId}` : undefined}
						/>
					</li>
				{/each}
			</ul>
			{#if summary.added > 0 && deck}
				<p class="cards">
					{t('courses.summary.cards', { count: summary.added })} <a href={deck.href}>{deck.name}</a>
				</p>
			{/if}
		</section>
	{/if}

	{#if review && course && state}
		<TestReview {review} {course} {state} {info} {grammar} {variant} />
	{/if}

	{#if sections.length > 0}
		<section aria-labelledby="result-sections">
			<SectionHeading id="result-sections" text={t('courses.placement.sections')} />
			<ul class="rows">
				{#each sections as section (section.id)}
					<li>
						<Row
							label={section.levelName ? `${section.title} · ${section.levelName}` : section.title}
							sub={t('courses.placement.unitCount', { count: section.units.length })}
							value={t(STATUS[section.status])}
							tone={TONE[section.status]}
						/>
					</li>
				{/each}
			</ul>
		</section>
	{/if}

	{#if summary.error}<p class="error" role="alert">{summary.error}</p>{/if}

	<div class="actions">
		{#if nextExam !== null && course}
			<Button
				variant="primary"
				wide
				href={courseHref({ view: 'placement', course: course.id, section: nextExam })}
			>
				{t('courses.placement.next', { section: sectionTitle(nextExam) })}
			</Button>
			{#if placement && 'start' in placement && placement.start}
				{@const start = placement.start}
				<Button variant="plain" busy={saving} disabled={saving} onclick={() => onstarthere(start)}>
					{t('courses.placement.startAtInstead', { section: sectionTitle(start) })}
				</Button>
			{/if}
		{:else if next}
			<Button variant="primary" wide href={next.href}>
				{t('courses.roadmap.continue', { lesson: next.label })}
			</Button>
		{/if}
		{#if summary.passed === false && kind !== 'placement'}
			<Button variant="plain" onclick={onretry}>{t('courses.summary.tryAgain')}</Button>
		{/if}
		<Button variant="plain" href={back}>{t('courses.player.backToCourse')}</Button>
	</div>
</div>

<style>
	.result {
		display: flex;
		flex: 1;
		flex-direction: column;
	}
	.notes p {
		margin: 0 0 var(--space-2);
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	section {
		margin-top: var(--space-3);
	}
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.cards {
		margin: var(--space-2) 0 0;
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.error {
		color: var(--readable-bad);
	}
	.actions {
		display: grid;
		justify-items: center;
		gap: var(--space-1);
		margin-top: auto;
		/* The actions end the full-screen player: clear of the phone's navigation bar (#483). */
		padding-block: var(--space-4) calc(var(--space-3) + var(--bottom-safe-pad));
	}
</style>
