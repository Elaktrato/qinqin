<script lang="ts">
	// The grade bar (#101; v0.11.0 design §9): the session's grades drawn by the
	// library's GradeRow (a dot in the grade colour, the name, the next interval
	// the same scheduler would give, `nextIntervals`; the suggested one
	// underlined). This file owns the session meaning: the names with the next
	// review and the learner's key (#306), practice for a re-show (intervals
	// null).
	//
	// Back (#131): `chosen` is the grade the card got; the buttons become
	// toggles (aria-pressed) and the chosen one says "your grade".
	//
	// API: <GradeBar intervals suggested chosen? busy ongrade bind:buttons />
	import { t } from '#lib/i18n/index.ts';
	import { longInterval, shortInterval } from '../session/intervalText';
	import type { ReviewGrade } from '#lib/studycore/types.ts';
	import { keyLabel } from '#lib/shortcuts/labels.ts';
	import { useShortcuts } from '#lib/shortcuts/store.svelte.ts';
	import GradeRow from '#lib/ui/GradeRow.svelte';

	type Source = 'click' | 'activation';

	let {
		intervals,
		suggested,
		chosen = null,
		busy,
		ongrade,
		buttons = $bindable([])
	}: {
		intervals: Record<ReviewGrade, number> | null;
		suggested: ReviewGrade | null;
		chosen?: ReviewGrade | null;
		busy: boolean;
		ongrade: (grade: ReviewGrade, source: Source) => void;
		buttons?: (HTMLButtonElement | null)[];
	} = $props();

	const GRADES: { grade: ReviewGrade; key: string; label: string }[] = [
		{ grade: 1, key: 'again', label: t('study.grade.again') },
		{ grade: 2, key: 'hard', label: t('study.grade.hard') },
		{ grade: 3, key: 'good', label: t('study.grade.good') },
		{ grade: 4, key: 'easy', label: t('study.grade.easy') }
	];

	const shortcuts = useShortcuts();
	/** The learner's key for a grade (#306), as it reads; null when the grade has no key. */
	function keyOf(grade: ReviewGrade): string | null {
		const keys = shortcuts.keysOf(`study.grade.${grade}`);
		return keys.length > 0 ? keyLabel(keys[0]).spoken : null;
	}

	function nameOf(grade: ReviewGrade, label: string): string {
		const isSuggested = suggested === grade;
		const key = keyOf(grade);
		if (intervals === null) {
			if (key === null) {
				return isSuggested
					? t('study.session.gradePracticeSuggestedNoKey', { grade: label })
					: t('study.session.gradePracticeNoKey', { grade: label });
			}
			return isSuggested
				? t('study.session.gradePracticeSuggested', { grade: label, key })
				: t('study.session.gradePractice', { grade: label, key });
		}
		const when = longInterval(intervals[grade]);
		if (key === null) {
			return isSuggested
				? t('study.session.gradeNextSuggestedNoKey', { grade: label, when })
				: t('study.session.gradeNextNoKey', { grade: label, when });
		}
		return isSuggested
			? t('study.session.gradeNextSuggested', { grade: label, when, key })
			: t('study.session.gradeNext', { grade: label, when, key });
	}

	const items = $derived(
		GRADES.map((option) => ({
			id: option.grade,
			tone: option.key as 'again' | 'hard' | 'good' | 'easy',
			label: option.label,
			detail: intervals === null ? t('study.session.practice') : shortInterval(intervals[option.grade]),
			name: nameOf(option.grade, option.label),
			note: t('study.session.regrade.yourGrade')
		}))
	);
</script>

<GradeRow
	{items}
	{suggested}
	chosen={chosen === null ? undefined : chosen}
	{busy}
	label={t('study.session.grades')}
	bind:buttons
	onpick={(id, source) => ongrade(id as ReviewGrade, source)}
/>
