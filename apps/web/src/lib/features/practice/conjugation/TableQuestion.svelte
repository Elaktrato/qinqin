<script lang="ts">
	// One conjugation question of a table language (./tables.ts) or of Korean (./korean.ts, a slot label in place of the
	// pronoun): the verb with its meaning and the tense, then either
	// the person's pronoun with a gap and the form to type (Enter checks it, "Show choices" swaps the field for up to
	// four forms, Korean's with the learner's mistakes; not offered with fewer than three) or a form shown and the persons to choose from. The component stays mounted across items: the field keeps
	// its focus, read-only after an answer, so the phone keyboard stays up and Enter moves on. Russian and Lithuanian
	// forms are shown with their stress drawn over the vowel (StressedText), as on the word page.
	import { tick } from 'svelte';
	import StressedText from '#lib/components/StressedText.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { hasInWordReadings } from '#lib/languages/profiles.ts';
	import { stripReading } from '#lib/languages/stress.ts';
	import { Button, ChoiceGrid, Field } from '#lib/ui/index.ts';
	import type { DrillQuestionProps } from '../types';
	import type { Verdict } from './check';
	import { submitsAnswer } from './ime';
	import { familyLabelOf, slotLabelOf } from './labels';
	import {
		checkTableTyped,
		foldTyped,
		formsOf,
		tableProduceChoices,
		tableRecogniseChoices,
		type TableItemData
	} from './tables';

	let { item, answered, onAnswer, onNext }: DrillQuestionProps = $props();

	const data = $derived(item.data as TableItemData);
	const word = $derived(data.word);
	const lang = $derived(studyLang(word.language));
	const stressed = $derived(hasInWordReadings(word.language));
	const forms = $derived(formsOf(word, data.tense, data.person));
	const shown = $derived(forms[0] ?? '');
	const pronoun = $derived(slotLabelOf(word.language, data.person));
	// Korean asks a speech level's tense or an ending, not a person.
	const korean = $derived(word.language === 'ko');

	let typed = $state('');
	let composing = $state(false);
	let choosing = $state(false);
	let verdict = $state<Verdict | null>(null);
	let problem = $state('');
	let picked = $state('');
	let field = $state<HTMLInputElement | HTMLTextAreaElement | undefined>();
	let produceOptions = $state<string[]>([]);
	let recognise = $state<{ options: string[]; right: string[] }>({ options: [], right: [] });

	// A new item: the component is not remounted, so it resets itself; the field keeps its focus.
	$effect(() => {
		void item.key;
		const d = item.data as TableItemData;
		typed = '';
		composing = false;
		choosing = false;
		verdict = null;
		problem = '';
		picked = '';
		produceOptions = tableProduceChoices(d.word, d.tense, d.person, Math.random);
		recognise = tableRecogniseChoices(d.word, d.tense, d.person, Math.random);
		if (d.mode === 'produce') void tick().then(() => field?.focus());
	});

	function check(): void {
		if (answered || verdict !== null) return;
		if (foldTyped(word.language, typed) === '') {
			problem = t('practice.conjugation.typeFirst');
			return;
		}
		problem = '';
		verdict = checkTableTyped(word.language, typed, forms);
		onAnswer({ mode: 'produce', grade: verdict === 'wrong' ? 1 : 3 });
	}

	function choose(choice: string): void {
		if (answered || verdict !== null) return;
		picked = choice;
		verdict = checkTableTyped(word.language, choice, forms) === 'wrong' ? 'wrong' : 'canonical';
		// Right from the choices is a right answer after a hint: Hard.
		onAnswer({ mode: 'produce', grade: verdict === 'wrong' ? 1 : 2 });
	}

	function choosePerson(person: string): void {
		if (answered || verdict !== null) return;
		picked = person;
		verdict = recognise.right.includes(person) ? 'canonical' : 'wrong';
		onAnswer({ mode: 'recognise', grade: verdict === 'wrong' ? 1 : 3 });
	}

	// A tap on Check leaves the focus in the field (the phone keyboard stays up).
	function keepFieldFocus(event: PointerEvent): void {
		if (document.activeElement === field) event.preventDefault();
	}

	function onkeydown(event: KeyboardEvent): void {
		if (!submitsAnswer(event, composing)) return;
		event.preventDefault();
		if (answered) onNext();
		else check();
	}

	const pronounLabel = (person: string) => slotLabelOf(word.language, person);
</script>

{#snippet inWord(text: string)}{#if stressed}<StressedText
			text={stripReading(word.language, text)}
			stressed={text}
		/>{:else}{text}{/if}{/snippet}

<div class="word">
	<p class="prompt" {lang} aria-label={t('practice.conjugation.dictionaryForm')}>{@render inWord(word.written)}</p>
	{#if word.gloss}<p class="gloss">{word.gloss}</p>{/if}
	<p class="tense" data-testid="conjugation-tense">{familyLabelOf(word.language, data.tense)}</p>
</div>

{#if data.mode === 'produce'}
	<!-- A Korean slot label is interface text; a table language's pronoun is a study-language word. -->
	<p class="frame" lang={korean ? undefined : lang} data-testid="conjugation-frame">
		{@render inWord(pronoun)}
		{#if answered && verdict !== null}<strong {lang}>{@render inWord(shown)}</strong>{:else}<span
				class="gap"
				aria-label={t('practice.verbForms.gap')}
			>
				___
			</span>{/if}
	</p>
	{#if choosing}
		<ChoiceGrid
			label={t('practice.conjugation.choicesLabel')}
			choices={produceOptions.map((option) => ({ value: option }))}
			{answered}
			right={verdict !== null && verdict !== 'wrong' ? picked : shown}
			{picked}
			big
			{lang}
			onpick={choose}
		/>
	{:else}
		<div class="typed">
			<Field
				label={t('practice.conjugation.answerLabel')}
				hint={stressed
					? t('practice.conjugation.answerHintStress')
					: t('practice.conjugation.answerHintTables')}
				bind:value={typed}
				bind:element={field}
				readonly={answered}
				{lang}
				autocomplete="off"
				autocapitalize="off"
				spellcheck={false}
				enterkeyhint={answered ? 'next' : 'done'}
				{onkeydown}
				oncompositionstart={() => (composing = true)}
				oncompositionend={() => (composing = false)}
			/>
			{#if !answered}
				<div class="actions">
					<Button variant="primary" onpointerdown={keepFieldFocus} onclick={check}>
						{t('practice.conjugation.check')}
					</Button>
					<!-- Two forms (a Korean slot's and its other one) would give the answer away. -->
					{#if produceOptions.length >= 3}
						<Button onclick={() => (choosing = true)}>{t('practice.conjugation.showChoices')}</Button>
					{/if}
				</div>
				<p class="problem">
					{#if problem}<span role="alert">{problem}</span>{/if}
				</p>
			{/if}
		</div>
	{/if}
{:else}
	<p class="ask">{korean ? t('practice.conjugation.recognise') : t('practice.conjugation.recognisePerson')}</p>
	<p class="form" {lang}>{@render inWord(shown)}</p>
	<ChoiceGrid
		label={korean ? t('practice.conjugation.choicesLabel') : t('practice.conjugation.personsLabel')}
		choices={recognise.options.map((option) => ({ value: option, label: pronounLabel(option) }))}
		{answered}
		right={picked !== '' && recognise.right.includes(picked) ? picked : (recognise.right[0] ?? null)}
		{picked}
		lang={korean ? undefined : lang}
		onpick={choosePerson}
	/>
{/if}

{#if answered && verdict !== null}
	<p class="verdict" class:wrong={verdict === 'wrong'} role="status">
		{#if verdict === 'wrong' && data.mode === 'recognise' && korean}
			{t('practice.conjugation.wrong', { answer: recognise.right.map(pronounLabel).join(' / ') })}
		{:else if verdict === 'wrong' && data.mode === 'recognise'}
			{t('practice.conjugation.wrongPerson', { pronoun: recognise.right.map(pronounLabel).join(' / ') })}
		{:else if verdict === 'wrong'}
			{t('practice.conjugation.wrong', { answer: stripReading(word.language, shown) })}
		{:else if verdict === 'accepted' && !korean}
			<!-- Korean's accepted spellings (보아요 for 봐요) are standard too: plain "Right." below. -->
			{t('practice.conjugation.accepted', { answer: stripReading(word.language, shown) })}
		{:else}
			{t('practice.conjugation.right')}
		{/if}
	</p>
{/if}

<style>
	.word {
		display: grid;
		gap: var(--space-1);
	}
	.prompt,
	.form {
		margin: 0;
		font-size: var(--font-size-xl);
		overflow-wrap: anywhere;
	}
	.gloss,
	.tense {
		margin: 0;
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.frame {
		margin: 0;
		font-size: var(--font-size-l);
		overflow-wrap: anywhere;
	}
	.ask {
		margin: 0;
		overflow-wrap: anywhere;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.typed {
		display: grid;
		gap: var(--space-2);
		min-width: 0;
	}
	.problem {
		margin: 0;
		min-height: 1lh;
	}
	.verdict {
		margin: 0;
		display: grid;
		gap: var(--space-1);
		overflow-wrap: anywhere;
	}
	.verdict.wrong {
		color: var(--readable-bad);
	}
</style>
