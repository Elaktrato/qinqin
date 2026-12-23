<script lang="ts">
	// What to review after a unit test or section exam (#224, Ruling 11; v0.11.0 CourseResult board, #360): one
	// section of rows — the words missed with their reading (through the romanisation setting) and meaning, the
	// grammar lessons missed (to the Grammar page), and for an exam the units with misses, each linked to its practice
	// lesson while that lesson is open.
	import type { Course } from '#lib/api/courses.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { studyLang, type ScriptVariant } from '#lib/i18n/lang.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import type { CourseState } from '#lib/studycore/courseProgress.ts';
	import { splitPoint } from '#lib/studycore/grammarRuns.ts';
	import { grammarHref } from '#lib/features/grammar/route.ts';
	import type { WordInfo } from './flow';
	import { titleText } from './roadmap';
	import { taiwanFirst, wordReadings } from './taiwan';
	import { courseHref } from './route';
	import type { GapItem, Review } from './tests';
	import { Row, SectionHeading } from '#lib/ui/index.ts';

	let {
		review,
		course,
		state,
		info,
		grammar,
		variant
	}: {
		review: Review;
		course: Course;
		state: CourseState;
		info: ReadonlyMap<string, WordInfo>;
		grammar: ReadonlyMap<string, readonly GapItem[]>;
		variant?: ScriptVariant;
	} = $props();

	const roman = useRomanisation();
	const lang = $derived(studyLang(course.language, { variant }) ?? course.language);
	// A Taiwan learner sees each word's Taiwan reading, as on its card (#567).
	const taiwan = $derived(taiwanFirst(course.language, variant, roman.prefs));
	const units = $derived(
		review.units.map((id) => {
			const unit = course.sections.flatMap((s) => s.units).find((u) => u.id === id);
			const us = state.sections.flatMap((s) => s.units).find((u) => u.id === id);
			const practice = us?.lessons.find((l) => l.id === 'practice');
			const open = practice !== undefined && practice.status !== 'locked' && us?.status !== 'locked';
			return {
				id,
				title: unit ? titleText(unit.title, getLanguage()) : id,
				href: open ? courseHref({ view: 'lesson', course: course.id, unit: id, lesson: 'practice' }) : null
			};
		})
	);

	function grammarLink(point: string): string | null {
		const ids = splitPoint(point);
		return ids === null ? null : grammarHref({ view: 'lesson', pack: ids.packId, lesson: ids.lessonId });
	}
</script>

{#if review.words.length > 0 || review.grammar.length > 0 || units.length > 0}
	<section class="review" aria-labelledby="review-title">
		<SectionHeading id="review-title" text={t('courses.review.title')} />
		<ul class="rows">
			{#each review.words as key (key)}
				{@const w = info.get(key)}
				{@const reading = w ? wordReadings(w, taiwan, (r) => roman.text(r, course.language)) : ''}
				<li>
					<Row
						label={w?.form ?? key}
						{lang}
						sub={[reading, w?.gloss ?? ''].filter(Boolean).join(' · ') || undefined}
					/>
				</li>
			{/each}
			{#each review.grammar as point (point)}
				{@const href = grammarLink(grammar.get(point)?.[0]?.from ?? point)}
				<li>
					<Row
						label={grammar.get(point)?.[0]?.title ?? point}
						sub={t('grammar.title')}
						href={href ?? undefined}
					/>
				</li>
			{/each}
			{#each units as unit (unit.id)}
				<li>
					<Row
						label={unit.href ? t('courses.review.practise', { unit: unit.title }) : unit.title}
						href={unit.href ?? undefined}
					/>
				</li>
			{/each}
		</ul>
	</section>
{/if}

<style>
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
	}
</style>
