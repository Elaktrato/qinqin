<script lang="ts">
	// More ways to study (v0.11.0 StudyCustom board; #359): one view of the study modal in place of the two it had
	// (review ahead or cram, #303; focus, #76). The ways are a radio list — Review ahead, Cram, Weakest characters (with
	// a character map), Leeches — each with its line; under it the chosen way's own choices and its one wide Start
	// (PracticeView, FocusView), then Back as text. The decks or level and the card types stay the modal's.
	//
	// API: <StudyCustom cards reviews practice weights ctx scope kinds characters initial ready onstart onback />
	import { t } from '#lib/i18n/index.ts';
	import { Button, RadioList } from '#lib/ui/index.ts';
	import type { FocusSource } from '../session/focusPlan';
	import type { PracticeScope } from '../session/practicePlan';
	import type { PracticeConfig } from '../session/practiceSession';
	import type { StudyContext } from '#lib/studycore/studyContext.ts';
	import type { PracticeEvent, ReviewEvent, StudyCard, StudyCardKind } from '#lib/studycore/types.ts';
	import FocusView from './FocusView.svelte';
	import PracticeView from './PracticeView.svelte';

	export type StudyWay = 'ahead' | 'cram' | FocusSource;

	interface Props {
		cards: readonly StudyCard[];
		reviews: readonly ReviewEvent[];
		practice: readonly PracticeEvent[];
		weights: readonly number[];
		ctx: StudyContext;
		scope: PracticeScope;
		kinds: readonly StudyCardKind[];
		/** The language has a character map (Weakest characters is offered). */
		characters: boolean;
		/** The way the view opens on. */
		initial: StudyWay;
		/** The counts are known (the modal's data is loaded). */
		ready: boolean;
		/** Review ahead and cram also wait for the level's entries. */
		practiceReady: boolean;
		onstart: (practice: PracticeConfig) => void;
		onback: () => void;
	}

	let {
		cards,
		reviews,
		practice,
		weights,
		ctx,
		scope,
		kinds,
		characters,
		initial,
		ready,
		practiceReady,
		onstart,
		onback
	}: Props = $props();

	// svelte-ignore state_referenced_locally
	let chosen = $state<string>(initial === 'weak' && !characters ? 'leeches' : initial);
	const way = $derived<StudyWay>(chosen === 'weak' && !characters ? 'leeches' : (chosen as StudyWay));

	const options = $derived([
		{ value: 'ahead', label: t('study.practice.ahead'), sub: t('study.practice.aheadHint') },
		{ value: 'cram', label: t('study.practice.cram'), sub: t('study.practice.cramHint') },
		...(characters ? [{ value: 'weak', label: t('study.focus.sourceWeak'), sub: t('study.focus.weakHint') }] : []),
		{ value: 'leeches', label: t('study.focus.sourceLeeches'), sub: t('study.focus.leechesHint') }
	]);
</script>

<div class="study-custom">
	<h3 class="title">{t('study.custom.title')}</h3>
	<RadioList label={t('study.custom.way')} bind:value={chosen} {options} />
	{#if way === 'ahead' || way === 'cram'}
		{#key way}
			<PracticeView
				{cards}
				{reviews}
				{practice}
				{weights}
				{ctx}
				{scope}
				{kinds}
				type={way}
				ready={practiceReady}
				{onstart}
			/>
		{/key}
	{:else}
		{#key way}
			<FocusView {cards} {reviews} {weights} {ctx} {kinds} source={way} {ready} {onstart} />
		{/key}
	{/if}
	<div class="back"><Button variant="plain" onclick={onback}>{t('common.action.back')}</Button></div>
</div>

<style>
	.study-custom {
		display: grid;
		gap: var(--space-4);
		min-width: 0;
	}
	.title {
		margin: 0;
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
	}
	.back {
		display: flex;
		justify-content: center;
	}
</style>
