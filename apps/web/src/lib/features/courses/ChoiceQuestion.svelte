<script lang="ts">
	// A check question of a lesson or test (#222, #224): the prompt (a word to give the meaning of, a meaning to give
	// the word of, a word to hear, a word to give the reading of, or a sentence with a gap to fill) and its choices. The run (run.svelte.ts) holds the answer; this shows it.
	import PlayButton from '#lib/components/PlayButton.svelte';
	import { ChoiceList } from '#lib/ui/index.ts';
	import { studyLang, type ScriptVariant } from '#lib/i18n/lang.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import type { Question, WordInfo } from './flow';
	import { pinyinOf, taiwanFirst, voiceLangOf } from './taiwan';

	let {
		question,
		word,
		language,
		deviceVoice,
		chosen,
		retry,
		onchoose,
		variant
	}: {
		question: Question;
		word: WordInfo | undefined;
		language: string;
		deviceVoice: boolean;
		chosen: string | null;
		retry: boolean;
		onchoose: (choice: string) => void;
		/** The script the course text is shown in (its lang attribute). */
		variant?: ScriptVariant;
	} = $props();

	const roman = useRomanisation();
	const lang = $derived(studyLang(language, { variant }) ?? language);
	const answered = $derived(chosen !== null);
	// A Taiwan learner sees the word's Taiwan reading and hears a Taiwan voice (#567, #568).
	const taiwan = $derived(taiwanFirst(language, variant, roman.prefs));
	const voiceLang = $derived(voiceLangOf(language, taiwan));
	const reading = $derived(
		answered && word
			? [roman.text(pinyinOf(word, taiwan), language), roman.text(word.bopomofo ?? '', language)]
					.filter((r) => r !== '')
					.join(' · ')
			: ''
	);
	const ASK = {
		meaning: 'courses.question.meaning',
		form: 'courses.question.form',
		listen: 'courses.question.listen',
		reading: 'courses.question.reading',
		grammar: 'courses.question.grammar',
		text: 'courses.question.text',
		check: 'courses.question.check',
		build: 'courses.question.build'
	} as const;
	// A note's check asks its own question (in the interface language), sometimes about a text to hear.
	const ask = $derived(question.type === 'check' ? question.prompt : t(ASK[question.type]));
	// The choices are in the study language except a meaning question's glosses.
	const choiceLang = $derived(question.type === 'meaning' || question.type === 'check' ? undefined : lang);
</script>

<section class="question" aria-labelledby="question-{question.id}">
	<p class="ask" id="question-{question.id}">
		{ask}{#if retry}<span class="again">{t('courses.question.again')}</span>{/if}
	</p>
	{#if question.type === 'check'}
		{#if question.say}<PlayButton
				clips={[]}
				speakText={question.say}
				lang={voiceLang}
				{deviceVoice}
				label={t('courses.question.play')}
			/>{/if}
	{:else if question.type === 'listen'}
		<PlayButton
			clips={[]}
			speakText={question.prompt}
			lang={voiceLang}
			reading={taiwan && word?.taiwan ? word.taiwan : undefined}
			{deviceVoice}
			label={t('courses.question.play')}
		/>
	{:else if question.gap}
		<p class="prompt gap" {lang}>
			{question.gap.before}<span class="blank" aria-label={t('courses.question.gap')}>
				{answered ? question.answer : '＿＿'}
			</span>{question.gap.after}
		</p>
		{#if question.gap.translation}<p class="translation">{question.gap.translation}</p>{/if}
	{:else}
		<p class="prompt" lang={question.type === 'form' ? undefined : lang}>{question.prompt}</p>
	{/if}
	{#if reading}<p class="reading">{word?.form} · {reading}</p>{/if}
	<ChoiceList
		label={ask}
		choices={question.choices}
		{answered}
		right={question.answer}
		picked={chosen}
		lang={choiceLang}
		onpick={onchoose}
	/>
</section>

<style>
	.question {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}

	.question p {
		margin: 0;
		overflow-wrap: anywhere;
	}

	.ask {
		font-weight: var(--weight-bold);
	}

	.reading,
	.translation {
		color: var(--readable-muted);
	}

	.again {
		color: var(--readable-muted);
		font-weight: var(--weight-regular);
		margin-inline-start: var(--space-2);
		font-size: var(--font-size-label);
	}

	.prompt {
		font-size: var(--font-size-xl);
		text-align: center;
	}

	.gap {
		text-align: start;
		font-size: var(--font-size-l);
	}

	.blank {
		display: inline-block;
		min-inline-size: 2em;
		border-block-end: 1px solid var(--accent);
		text-align: center;
	}
</style>
